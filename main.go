package main

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"

	utils "main.go/Utils"
)

var (
	tmpl       = template.Must(template.ParseFiles("html/template/index.html"))
	tmplArtist = template.Must(template.ParseFiles("html/template/artist.html"))
)

var artists []utils.ArtistInfo

type PageData struct {
	ID           string
	Artist       string
	Date         string
	Photo        string
	Members      []string
	FirstAlbum   string
	Locations    []string
	ConcertDates []string
	Relation     []string
}

// Convert artist in PageData
func convertToPageData(artist utils.ArtistInfo) PageData {
	return PageData{
		ID:           strconv.Itoa(artist.ID),
		Artist:       artist.Name,
		Date:         strconv.Itoa(artist.Date),
		Photo:        artist.Profils,
		Members:      artist.Members,
		FirstAlbum:   artist.FirstAlbum,
		Locations:    artist.Locations,
		ConcertDates: artist.ConcertDates,
		Relation:     artist.Relation,
	}
}

func handler(w http.ResponseWriter, r *http.Request) {

	//create Tableau Artist html
	data := make([]PageData, len(artists))

	//seizure value artist
	for i, artist := range artists {
		data[i] = convertToPageData(artist)
	}

	tmpl.Execute(w, data)
}

func artistHandler(w http.ResponseWriter, r *http.Request) {
	//Recup ID after /artist/
	id := r.URL.Path[8:]

	//Recup Value artist to wish
	for _, artist := range artists {
		if strconv.Itoa(artist.ID) == id {
			tmplArtist.Execute(w, convertToPageData(artist))
			return
		}
	}
	http.NotFound(w, r)
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	//Processing and retrieving the entered html value
	query := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("q")))
	if query == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	//redirects to the artist searched for
	for _, artist := range artists {
		if strings.Contains(strings.ToLower(artist.Name), query) {
			http.Redirect(w, r, "/artist/"+strconv.Itoa(artist.ID), http.StatusFound)
			return
		}
	}

	http.NotFound(w, r)
}

func main() {

	//Recup API
	artists = utils.API()

	http.Handle("/html/", http.StripPrefix("/html/", http.FileServer(http.Dir("html"))))
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", handler)
	http.HandleFunc("/artist/", artistHandler)
	http.HandleFunc("/search", searchHandler)

	http.ListenAndServe(":8080", nil)
}
