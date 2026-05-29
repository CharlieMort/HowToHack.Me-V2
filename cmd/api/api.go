package api

import (
	"net/http"

	"example.com/models"
	"example.com/web/templates"
)

func APIHandlers(mux *http.ServeMux) {
	mux.HandleFunc("/challenge/list", ListChallengesHandler)
}

func ListChallengesHandler(w http.ResponseWriter, r *http.Request) {
	challs := make([]models.CardStruct, 0)
	challs = append(challs, models.CardStruct{
		Name: "Testing",
		Desc: "This is just a testing for the cards",
	})
	templates.ChallengeCards(challs).Render(r.Context(), w)
}
