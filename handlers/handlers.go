package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"pw2/service"
)

// EmissionResponse is the JSON response for /submit.
type EmissionResponse struct {
	EmissionCoal      float64 `json:"emission_coal"`
	GrossEmissionCoal float64 `json:"gross_emission_coal"`
	EmissionOil       float64 `json:"emission_oil"`
	GrossEmissionOil  float64 `json:"gross_emission_oil"`
	EmissionGas       float64 `json:"emission_gas"`
	GrossEmissionGas  float64 `json:"gross_emission_gas"`
}

// SubmitHandler handles POST /submit with form data and returns emission calculations as JSON.
func SubmitHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// ParseForm parses both application/x-www-form-urlencoded and multipart/form-data
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	coal := parseFloat(r.PostFormValue("count_of_coal"), 0)
	oil := parseFloat(r.PostFormValue("count_of_oil"), 0)
	gas := parseFloat(r.PostFormValue("count_of_gas"), 0)

	resp := EmissionResponse{
		EmissionCoal:      service.CalculateEmissionCoal(),
		GrossEmissionCoal: service.CalculateGrossEmissionCoal(coal),
		EmissionOil:       service.CalculateEmissionOil(),
		GrossEmissionOil:  service.CalculateGrossEmissionOil(oil),
		EmissionGas:       service.CalculateEmissionGas(),
		GrossEmissionGas:  service.CalculateGrossEmissionGas(gas),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func parseFloat(s string, defaultVal float64) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return defaultVal
	}
	// Підтримка коми як десяткового роздільника та пробілів як роздільника тисяч
	s = strings.ReplaceAll(s, ",", ".")
	s = strings.ReplaceAll(s, " ", "")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return defaultVal
	}
	return v
}
