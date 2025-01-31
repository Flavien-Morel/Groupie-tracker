package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"

	utils "main.go/Utils"
)

// Artist structure to map each artist
type ArtistInfo struct {
	Name    string `json:"name"`
	Date    int    `json:"creationDate"`
	Profils string `json:"image"`
}

func main() {
	// Retrieve infos API
	response, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	utils.Error(err, "Erreur lors de la requête HTTP :")
	defer response.Body.Close()

	// Retrieving body information in response
	responseData, err := ioutil.ReadAll(response.Body)
	utils.Error(err, "Erreur lors de la lecture des données :")

	// Rewriting json information into artistinfo
	var artistsinfo []ArtistInfo
	err = json.Unmarshal(responseData, &artistsinfo)
	utils.Error(err, "Erreur lors du décodage JSON :")

	// 4. Afficher les noms des artistes
	fmt.Println("Information des Artist :")
	for _, artistinfo := range artistsinfo {
		fmt.Println(artistinfo.Name)
		fmt.Println(artistinfo.Profils)
		fmt.Println(artistinfo.Date)
	}
}
