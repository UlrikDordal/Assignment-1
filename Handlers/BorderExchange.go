package Handlers

import (
	"Cloudsystems/Consts"
	"encoding/json"
	"fmt"
	"net/http"
)

type ExchangeResponse struct {
	Country      string                 `json:"country"`
	BaseCurrency string                 `json:"base_currency"`
	Neighbors    []NeighborExchangeInfo `json:"neighbors"`
}

type NeighborExchangeInfo struct {
	Name         string  `json:"name"`
	Currency     string  `json:"currency"`
	ExchangeRate float64 `json:"exchange_rate"`
}

func GetBorderExchange(w http.ResponseWriter, r *http.Request) {
	countryCode := r.URL.Query().Get("code")
	if countryCode == "" {
		http.Error(w, "Missing country code. Use ?code=NO", http.StatusBadRequest)
		return
	}

	client := http.Client{}

	url := fmt.Sprintf("%s/alpha/%s?fields=name,borders,currencies",
		Consts.API_URL, countryCode)

	res, err := client.Get(url)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		http.Error(w, res.Status, res.StatusCode)
		return
	}

	var mainCountry Country
	err = json.NewDecoder(res.Body).Decode(&mainCountry)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var baseCurrency string
	for code := range mainCountry.Currencies {
		baseCurrency = code
		break
	}
	
	if baseCurrency == "" {
		http.Error(w, "No currency found", http.StatusInternalServerError)
		return
	}

	if len(mainCountry.Borders) == 0 {
		http.Error(w, "No neighboring countries", http.StatusBadRequest)
		return
	}

	// Collect neighbor currencies
	currencyMap := make(map[string]string) // currencyCode -> countryName

	for _, borderCode := range mainCountry.Borders {

		borderURL := fmt.Sprintf("%s/alpha/%s?fields=name,currencies",
			Consts.API_URL, borderCode)

		borderRes, err := client.Get(borderURL)
		if err != nil || borderRes.StatusCode != http.StatusOK {
			continue
		}

		var borderCountry Country
		err = json.NewDecoder(borderRes.Body).Decode(&borderCountry)
		borderRes.Body.Close()

		if err != nil {
			continue
		}

		for currencyCode := range borderCountry.Currencies {
			if currencyCode != baseCurrency {
				currencyMap[currencyCode] = borderCountry.Name.Common
			}
		}
	}

	var codes []string
	for code := range currencyMap {
		codes = append(codes, code)
	}

	rates, err := GetCurrency(baseCurrency, codes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := ExchangeResponse{
		Country:      mainCountry.Name.Common,
		BaseCurrency: baseCurrency,
	}

	for code, countryName := range currencyMap {
		response.Neighbors = append(response.Neighbors, NeighborExchangeInfo{
			Name:         countryName,
			Currency:     code,
			ExchangeRate: rates[code],
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
