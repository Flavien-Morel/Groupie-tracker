package main

import (
	"html/template"
	"net/http"
	"strconv"

	utils "main.go/Utils"
)

var tmpl = template.Must(template.ParseFiles("template/index.html"))

type PageData struct {
	Artist string
	Date   string
	Photo  string
}

func handler(w http.ResponseWriter, r *http.Request) {
	// recup info Artist
	ArtistInfo := utils.API()

	//convert Artist / PageData
	var data []PageData
	for _, artist := range ArtistInfo {
		data = append(data, PageData{
			Artist: artist.Name,
			Date:   strconv.Itoa(artist.Date),
			Photo:  artist.Profils,
		})
	}
	tmpl.Execute(w, data)

}

func main() {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", handler)
	http.ListenAndServe(":8080", nil)
}
