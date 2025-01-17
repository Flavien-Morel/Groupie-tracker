package main

import (
	"html/template"
	"net/http"
	"strconv"
	"time"
)

var tmpl = template.Must(template.ParseFiles("index.html"))

type PageData struct {
	Letter           string
	Tentative        string
	Phrasetext       string
	Result           string
	Category         string
	Hangman          int
	IncorrectLetters string
	TimeRemaining    int
	Score            int
	GameFinished     bool
}

func handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("newGame") == "true" {
		startNewGame(CurrentCategory)
	}

	if CurrentCategory == "" {
		startNewGame("Fruits")
	}

	category := r.URL.Query().Get("category")
	if category != "" && category != CurrentCategory {
		startNewGame(category)
	}

	// Vérifier si le temps est écoulé
	if isTimeUp(GameStartTime, GlobalTimeLimit) {
		data := PageData{
			Result:           "Temps écoulé ! Le mot était : " + string(HangMan.ToFind),
			Tentative:        strconv.Itoa(NumberpositionHangman),
			Category:         CurrentCategory,
			Hangman:          NumberpositionHangman,
			IncorrectLetters: string(HangMan.IncorrectLetters),
			TimeRemaining:    0,
			Score:            Score,
			GameFinished:     true,
		}
		tmpl.Execute(w, data)
		return
	}

	// Gestion de la lettre entrée
	letter := r.URL.Query().Get("letter")
	var result, tentative, phrasetext string
	if len(letter) == 1 {
		game(letter, &result, &tentative, &phrasetext)
	} else {
		result = string(HangMan.Word)
		tentative = strconv.Itoa(NumberpositionHangman)
	}

	// Calcul du temps restant
	timeRemaining := GlobalTimeLimit - int(time.Since(GameStartTime).Seconds())
	if timeRemaining < 0 {
		timeRemaining = 0
	}

	data := PageData{
		Letter:           letter,
		Tentative:        tentative,
		Phrasetext:       phrasetext,
		Result:           result,
		Category:         CurrentCategory,
		Hangman:          NumberpositionHangman, // Transmet correctement le niveau du pendu
		IncorrectLetters: string(HangMan.IncorrectLetters),
		TimeRemaining:    timeRemaining,
		Score:            Score,
		GameFinished:     string(HangMan.Word) == string(HangMan.ToFind),
	}

	tmpl.Execute(w, data)
}

func main() {
	fs := http.FileServer(http.Dir("css"))
	http.Handle("/css/", http.StripPrefix("/css/", fs))

	http.HandleFunc("/", handler)
	http.ListenAndServe(":8080", nil)
}
