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

func handler(w http.ResponseWriter, r *http.Request) {
	artists := utils.API()

	var data []PageData
	for _, artist := range artists {
		data = append(data, PageData{
			ID:           strconv.Itoa(artist.ID),
			Artist:       artist.Name,
			Date:         strconv.Itoa(artist.Date),
			Photo:        artist.Profils,
			Members:      artist.Members,
			FirstAlbum:   artist.FirstAlbum,
			Locations:    artist.Locations,
			ConcertDates: artist.ConcertDates,
			Relation:     artist.Relation,
		})
	}
	tmpl.Execute(w, data)
}

func artistHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/artist/"):]
	artists := utils.API()

	for _, artist := range artists {
		if strconv.Itoa(artist.ID) == id {
			data := PageData{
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
			tmplArtist.Execute(w, data)
			return
		}
	}
	http.NotFound(w, r)
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("q")))
	if query == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	artists := utils.API()

	for _, artist := range artists {
		if strings.Contains(strings.ToLower(artist.Name), query) {
			http.Redirect(w, r, "/artist/"+strconv.Itoa(artist.ID), http.StatusFound)
			return
		}
	}

	http.NotFound(w, r)
}

func main() {
	fs := http.FileServer(http.Dir("html"))
	http.Handle("/html/", http.StripPrefix("/html/", fs))

	staticFs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", staticFs))

	http.HandleFunc("/", handler)
	http.HandleFunc("/artist/", artistHandler)
	http.HandleFunc("/search", searchHandler)

	http.ListenAndServe(":8080", nil)
}
