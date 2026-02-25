package Handlers

import (
	"Cloudsystems/Consts"
	"encoding/json"
	"fmt"
	"net/http"
)

type Currencies struct {
	Rates map[string]float64 `json:"rates"`
}

func GetCurrency(baseCurrency string, currencyCodes []string) (map[string]float64, error) {
	client := &http.Client{}
	url := fmt.Sprintf("%s/%s", Consts.CURRENCIES_API_URL, baseCurrency)

	res, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("currency API error: %s", res.Status)
	}

	var cur Currencies
	err = json.NewDecoder(res.Body).Decode(&cur)
	if err != nil {
		return nil, err
	}

	result := make(map[string]float64)

	for _, code := range currencyCodes {
		if rate, exists := cur.Rates[code]; exists {
			result[code] = rate
		}
	}

	return result, nil
}
