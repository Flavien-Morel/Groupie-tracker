package utils

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

// ArtistInfo structure to map each artist
type ArtistInfo struct {
	ID              int      `json:"id"`
	Name            string   `json:"name"`
	Date            int      `json:"creationDate"`
	Profils         string   `json:"image"`
	Members         []string `json:"members"`
	FirstAlbum      string   `json:"firstAlbum"`
	LocationsAPI    string   `json:"locations"`
	Locations       []string
	ConcertDatesAPI string `json:"concertDates"`
	ConcertDates    []string
	RelationsAPI    string `json:"relations"`
	Relation        []string
}

type ResultResponse struct {
	Locations    []string `json:"locations"`
	ConcertDates []string `json:"concertDates"`
	Relation     []string `json:"relations"`
}

func API() []ArtistInfo {
	API := "https://groupietrackers.herokuapp.com/api/artists"
	var result []ArtistInfo
	if err := RecupAPI(API, &result); err != nil {
		fmt.Println("Erreur lors de la récupération des artistes:", err)
	}

	for i := range result {
		// Récupération des locations
		var locResult struct {
			Locations []string `json:"locations"`
		}
		if err := RecupAPI(result[i].LocationsAPI, &locResult); err != nil {
			fmt.Println("Erreur récupération lieux pour l'artiste", result[i].Name, ":", err)
			continue
		}

		// Récupération des dates de concerts
		var datesResult struct {
			ConcertDates []string `json:"dates"`
		}
		if err := RecupAPI(result[i].ConcertDatesAPI, &datesResult); err != nil {
			fmt.Println("Erreur récupération dates pour l'artiste", result[i].Name, ":", err)
			continue
		}

		// Récupération des relations
		var relResult struct {
			Relation map[string][]string `json:"datesLocations"`
		}
		if err := RecupAPI(result[i].RelationsAPI, &relResult); err != nil {
			fmt.Println("Erreur récupération relations pour l'artiste", result[i].Name, ":", err)
			continue
		}

		// Mise à jour de l'artiste avec les nouvelles valeurs
		result[i].Locations = locResult.Locations
		result[i].ConcertDates = datesResult.ConcertDates

		// Conversion des relations en une liste de string si nécessaire
		for key, val := range relResult.Relation {
			result[i].Relation = append(result[i].Relation, key+": "+fmt.Sprint(val))
		}

	}
	return result
}

func RecupAPI(API string, result interface{}) error {
	response, err := http.Get(API)
	if err != nil {
		return fmt.Errorf("Erreur lors de la requête HTTP : %v", err)
	}
	defer response.Body.Close()

	responseData, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("Erreur lors de la lecture des données : %v", err)
	}

	return json.Unmarshal(responseData, result)
}
