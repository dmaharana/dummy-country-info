package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type CountryList struct {
	Countries []string `json:"countries"`
}

type CountryInfo struct {
	CapitalCityName string `json:"capital_city_name"`
	MoneyUnit       string `json:"money_unit"`
	Population      int    `json:"population"`
}

var countryData = map[string]CountryInfo{
	"united states":  {CapitalCityName: "Washington D.C.", MoneyUnit: "USD", Population: 331900000},
	"canada":         {CapitalCityName: "Ottawa", MoneyUnit: "CAD", Population: 38000000},
	"united kingdom": {CapitalCityName: "London", MoneyUnit: "GBP", Population: 67000000},
	"germany":        {CapitalCityName: "Berlin", MoneyUnit: "EUR", Population: 83000000},
	"france":         {CapitalCityName: "Paris", MoneyUnit: "EUR", Population: 67000000},
	"japan":          {CapitalCityName: "Tokyo", MoneyUnit: "JPY", Population: 125000000},
	"australia":      {CapitalCityName: "Canberra", MoneyUnit: "AUD", Population: 25000000},
	"brazil":         {CapitalCityName: "Brasília", MoneyUnit: "BRL", Population: 215000000},
	"india":          {CapitalCityName: "New Delhi", MoneyUnit: "INR", Population: 1380000000},
	"china":          {CapitalCityName: "Beijing", MoneyUnit: "CNY", Population: 1400000000},
	"italy":          {CapitalCityName: "Rome", MoneyUnit: "EUR", Population: 60000000},
	"spain":          {CapitalCityName: "Madrid", MoneyUnit: "EUR", Population: 47000000},
	"mexico":         {CapitalCityName: "Mexico City", MoneyUnit: "MXN", Population: 128000000},
	"south korea":    {CapitalCityName: "Seoul", MoneyUnit: "KRW", Population: 52000000},
	"russia":         {CapitalCityName: "Moscow", MoneyUnit: "RUB", Population: 146000000},
}

var countryMutex sync.RWMutex

func toProperCase(name string) string {
	words := strings.Fields(strings.ToLower(name))
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}
	return strings.Join(words, " ")
}

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	logger := zerolog.New(zerolog.ConsoleWriter{
		Out:     os.Stdout,
		NoColor: true,
	}).With().Timestamp().Logger()
	log.Logger = logger

	log.Info().Msg("Starting country-info service")

	r := chi.NewRouter()
	r.Use(middleware)

	r.Get("/api/list/country", listCountries)
	r.Get("/api/info/country", getCountryInfo)

	http.ListenAndServe(":8080", r)
}

func listCountries(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("query")))

	countryNames := []string{}

	if query == "" {
		countryMutex.RLock()
		defer countryMutex.RUnlock()
		for name := range countryData {
			countryNames = append(countryNames, toProperCase(name))
		}
	} else {
		countryMutex.RLock()
		defer countryMutex.RUnlock()
		for name := range countryData {
			if strings.Contains(strings.ToLower(name), query) {
				countryNames = append(countryNames, toProperCase(name))
			}
		}
	}

	response := CountryList{Countries: countryNames}

	log.Info().Str("query", query).Int("results", len(countryNames)).Msg("Country list request")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(marshalJSON(response))
}

func getCountryInfo(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("query")))

	if query == "" {
		http.Error(w, `{"error": "query parameter 'query' is required"}`, http.StatusBadRequest)
		return
	}

	var countryInfo *CountryInfo
	var found bool

	countryMutex.RLock()
	defer countryMutex.RUnlock()
	for name, info := range countryData {
		if strings.ToLower(name) == query {
			countryInfo = &info
			found = true
			break
		}
	}

	if !found {
		http.Error(w, `{"error": "country not found"}`, http.StatusNotFound)
		return
	}

	log.Info().Str("query", query).Str("country", countryInfo.CapitalCityName).Msg("Country info request")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(marshalJSON(countryInfo))
}

func marshalJSON(v any) []byte {
	data, _ := json.Marshal(v)
	return data
}

func middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Info().Str("method", r.Method).Str("url", r.URL.String()).Msg("Incoming request")
		next.ServeHTTP(w, r)
	})
}
