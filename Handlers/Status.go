package Handlers

import (
	"Cloudsystems/Consts"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

var startTime = time.Now()

type StatusResponse struct {
	Version        string `json:"version"`
	RestCountryAPI int    `json:"rest_country_api"`
	CurrencyAPI    int    `json:"currency_api"`
	Uptime         int    `json:"uptime"`
}

func StatusHandler(w http.ResponseWriter, r *http.Request) {

	client := http.Client{}
	url := fmt.Sprintf("%s/alpha/no/", Consts.API_URL)
	res, err := client.Get(url)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()

	client2 := &http.Client{}
	url2 := fmt.Sprintf("%s/NOK/", Consts.CURRENCIES_API_URL)
	res2, err2 := client2.Get(url2)
	if err2 != nil {
		log.Fatal(err2)
	}
	defer res2.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := StatusResponse{
		Version:        "v1",
		RestCountryAPI: res.StatusCode,
		CurrencyAPI:    res2.StatusCode,
		Uptime:         int(time.Since(startTime).Seconds()),
	}
	json.NewEncoder(w).Encode(response)
}
