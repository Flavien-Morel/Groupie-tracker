package main

import (
	"fmt"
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

	ArtistInfo := utils.API()
	artistinfo := ArtistInfo[5]
	// 4. Afficher les noms des artistes
	fmt.Println("Information des Artist :")
	//for _, artistinfo := range artistsinfo {
	data := PageData{
		Artist: artistinfo.Name,
		Date:   strconv.Itoa(artistinfo.Date),
		Photo:  artistinfo.Profils,
		falbum: artistinfo.firstAlbum,
	}
	//}
	tmpl.Execute(w, data)
}

func main() {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", handler)
	http.ListenAndServe(":8080", nil)
}
