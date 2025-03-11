package main

import (
	"html/template"
	"net/http"
	"strconv"

	utils "main.go/Utils"
)

var tmpl = template.Must(template.ParseFiles("html/template/index.html"))
var tmplArtist = template.Must(template.ParseFiles("html/template/artist.html"))

type PageData struct {
	ID         string
	Artist     string
	Date       string
	Photo      string
	Members    []string
	FirstAlbum string
}

func handler(w http.ResponseWriter, r *http.Request) {
	ArtistInfo := utils.API()

	var data []PageData
	for _, artist := range ArtistInfo {
		data = append(data, PageData{
			ID:         strconv.Itoa(artist.ID),
			Artist:     artist.Name,
			Date:       strconv.Itoa(artist.Date),
			Photo:      artist.Profils,
			Members:    artist.Members,
			FirstAlbum: artist.FirstAlbum,
		})
	}
	tmpl.Execute(w, data)
}

func artistHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/artist/"):]

	ArtistInfo := utils.API()

	for _, artist := range ArtistInfo {
		if strconv.Itoa(artist.ID) == id {
			data := PageData{
				ID:         strconv.Itoa(artist.ID),
				Artist:     artist.Name,
				Date:       strconv.Itoa(artist.Date),
				Photo:      artist.Profils,
				Members:    artist.Members,
				FirstAlbum: artist.FirstAlbum,
			}
			tmplArtist.Execute(w, data)
			return
		}
	}

	http.NotFound(w, r)
}

func main() {
	fs := http.FileServer(http.Dir("html"))
	http.Handle("/html/", http.StripPrefix("/html/", fs))

	http.HandleFunc("/", handler)
	http.HandleFunc("/artist/", artistHandler)

	http.ListenAndServe(":8080", nil)
}
