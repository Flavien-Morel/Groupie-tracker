package utils

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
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

// Result Structure
type ResultResponse struct {
	Locations    []string `json:"locations"`
	ConcertDates []string `json:"concertDates"`
	Relation     []string `json:"relations"`
}

func API() []ArtistInfo {
	//Value answer
	Response := "Erreur lors de la récupération des "
	Action := "Artistes:"

	//Recup Value Defauls
	API := "https://groupietrackers.herokuapp.com/api/artists"
	var result []ArtistInfo
	if err := RecupAPI(API, &result); err != nil {
		Error(err, Response+Action)
	}

	for i := range result {
		//Recup value API Location, Dates, Relation
		var locResult struct {
			Locations []string `json:"locations"`
		}

		//Value answer
		Name := result[i].Name + ":"

		if err := RecupAPI(result[i].LocationsAPI, &locResult); err != nil {
			Action = "Location "
			Error(err, Response+Action+Name)
			continue
		}

		var datesResult struct {
			ConcertDates []string `json:"dates"`
		}
		if err := RecupAPI(result[i].ConcertDatesAPI, &datesResult); err != nil {
			Action = "Dates "
			Error(err, Response+Action+Name)
			continue
		}

		var relResult struct {
			Relation map[string][]string `json:"datesLocations"`
		}
		if err := RecupAPI(result[i].RelationsAPI, &relResult); err != nil {
			Action = "Relation "
			Error(err, Response+Action+Name)
			continue
		}

		// Seizure value variable Result in ArtistInfo
		result[i].Locations = locResult.Locations
		result[i].ConcertDates = datesResult.ConcertDates
		for key, val := range relResult.Relation {
			result[i].Relation = append(result[i].Relation, key+": "+strings.Join(val, ", ")) //Converte value string
		}

	}
	return result
}

// Requets API
func RecupAPI(API string, result interface{}) error {
	response, err := http.Get(API)
	if err != nil {
		return fmt.Errorf("erreur lors de la requête HTTP : %v", err)
	}
	defer response.Body.Close()

	responseData, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("erreur lors de la lecture des données : %v", err)
	}

	return json.Unmarshal(responseData, result)
}
