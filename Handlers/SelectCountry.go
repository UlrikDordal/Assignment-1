package Handlers

import (
	"Cloudsystems/Consts"
	"encoding/json"
	"fmt"
	"net/http"
)

type Country struct {
	Name       NameInfo            `json:"name"`
	Continents []string            `json:"continents"`
	Capital    []string            `json:"capital"`
	Currencies map[string]Currency `json:"currencies"`
	Population int                 `json:"population"`
	Languages  map[string]string   `json:"languages"`
	Borders    []string            `json:"borders"`
	Flags      ImgInfo             `json:"flags"`
}

type NameInfo struct {
	Common string `json:"common"`
}
type ImgInfo struct {
	Png string `json:"png"`
}
type Currency struct {
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

func GetCountry(w http.ResponseWriter, r *http.Request) {
	country := r.URL.Query().Get("code")
	if country == "" {
		http.Error(w, "Missing country code. Use ?code=NO", http.StatusBadRequest)
		return
	}
	client := http.Client{}
	url := fmt.Sprintf("%s/alpha/%s?fields=name,currencies,continents,capital,population,languages,borders,flags",
		Consts.API_URL, country)

	res, err := client.Get(url)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()

	var output Country
	err = json.NewDecoder(res.Body).Decode(&output)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(output)
}
