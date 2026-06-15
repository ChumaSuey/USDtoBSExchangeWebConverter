package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type DolarApiResponse struct {
	Moneda    string  `json:"moneda"`
	Nombre    string  `json:"nombre"`
	Promedio  float64 `json:"promedio"`
	FechaAct  string  `json:"fechaActualizacion"`
}

type ConvertResponse struct {
	Amount       float64 `json:"amount"`
	Type         string  `json:"type"`
	OfficialRate float64 `json:"official_rate"` // USD BCV
	EuroRate     float64 `json:"euro_rate"`     // EUR BCV
	AverageRate  float64 `json:"average_rate"`  // Parallel
	ResultBCV    float64 `json:"result_bcv"`
	ResultEuro   float64 `json:"result_euro"`
	ResultAvg    float64 `json:"result_avg"`
}

func getRate(path string) (float64, error) {
	resp, err := http.Get("https://ve.dolarapi.com/v1/" + path)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("api returned status: %d", resp.StatusCode)
	}

	var data DolarApiResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, err
	}

	return data.Promedio, nil
}

func ConvertHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		return
	}

	amountStr := r.URL.Query().Get("amount")
	convType := r.URL.Query().Get("type") 

	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil || amount <= 0 {
		http.Error(w, `{"error": "Invalid or missing amount parameter"}`, http.StatusBadRequest)
		return
	}

	// 1. Fetch USD BCV
	bcvRate, err := getRate("dolares/oficial")
	if err != nil {
		http.Error(w, `{"error": "Failed to fetch official rate"}`, http.StatusInternalServerError)
		return
	}

	// 2. Fetch EUR BCV
	euroRate, err := getRate("euros/oficial")
	if err != nil {
		http.Error(w, `{"error": "Failed to fetch euro rate"}`, http.StatusInternalServerError)
		return
	}

	// 3. Fetch Parallel
	avgRate, err := getRate("dolares/paralelo")
	if err != nil {
		http.Error(w, `{"error": "Failed to fetch average rate"}`, http.StatusInternalServerError)
		return
	}

	var resultBCV, resultEuro, resultAvg float64

	if convType == "VES_TO_USD" {
		resultBCV = amount / bcvRate
		resultEuro = amount / euroRate
		resultAvg = amount / avgRate
	} else {
		convType = "USD_TO_VES"
		resultBCV = amount * bcvRate
		resultEuro = amount * euroRate
		resultAvg = amount * avgRate
	}

	response := ConvertResponse{
		Amount:       amount,
		Type:         convType,
		OfficialRate: bcvRate,
		EuroRate:     euroRate,
		AverageRate:  avgRate,
		ResultBCV:    resultBCV,
		ResultEuro:   resultEuro,
		ResultAvg:    resultAvg,
	}

	json.NewEncoder(w).Encode(response)
}