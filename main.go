package main

import (
	"Cloudsystems/Handlers"
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/countryinfo/v1/status/", Handlers.StatusHandler)
	http.HandleFunc("/countryinfo/v1/info/", Handlers.GetCountry)
	http.HandleFunc("/countryinfo/v1/exchange/", Handlers.GetBorderExchange)

	fmt.Println("Listening on port 8080")
	http.ListenAndServe(":8080", nil)

	//Handlers.GetCountry()
	//Handlers.GetCurrency()
	//Handlers.GetBorderExchange()
}
