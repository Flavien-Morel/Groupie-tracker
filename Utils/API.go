package utils

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
)

// Artist structure to map each artist
type ArtistInfo struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	Date       int      `json:"creationDate"`
	Profils    string   `json:"image"`
	Members    []string `json:"members"`
	FirstAlbum string   `json:"firstAlbum"`
}

func API() []ArtistInfo {
	// Retrieve infos API
	response, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	Error(err, "Erreur lors de la requête HTTP :")
	defer response.Body.Close()

	// Retrieving body information in response
	responseData, err := ioutil.ReadAll(response.Body)
	Error(err, "Erreur lors de la lecture des données :")

	// Rewriting json information into artistinfo
	var artistsinfo []ArtistInfo
	err = json.Unmarshal(responseData, &artistsinfo)
	Error(err, "Erreur lors du décodage JSON :")

	return artistsinfo
}
