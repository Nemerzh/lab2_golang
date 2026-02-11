package service

import "math"

// CalculateEmissionCoal returns emission of solid particles for coal (г/ГДж).
func CalculateEmissionCoal() float64 {
	heatCoal := 20.47
	comesAshCoal := 0.8
	massContentOfAshCoal := 25.2
	massContentOfCombustibleSubstancesCoal := 1.5
	cleaningEfficiency := 0.985
	emissionOfCoal := (math.Pow(10, 6)/heatCoal)*comesAshCoal*
		(massContentOfAshCoal/(100-massContentOfCombustibleSubstancesCoal))*
		(1 - cleaningEfficiency)
	return math.Round(emissionOfCoal*100) / 100
}

// CalculateGrossEmissionCoal returns gross emission for coal (T).
func CalculateGrossEmissionCoal(numberOfCoal float64) float64 {
	heatCoal := 20.47
	emissionOfCoal := CalculateEmissionCoal()
	grossEmissionCoal := math.Pow(10, -6) * emissionOfCoal * heatCoal * numberOfCoal
	return math.Round(grossEmissionCoal*100) / 100
}

// CalculateEmissionOil returns emission of solid particles for oil (г/ГДж).
func CalculateEmissionOil() float64 {
	heatOil := 39.48
	comesAshOil := 1.0
	massContentOfAshOil := 0.15
	massContentOfCombustibleSubstancesOil := 0.0
	cleaningEfficiency := 0.985
	emissionOfOil := (math.Pow(10, 6)/heatOil)*comesAshOil*
		(massContentOfAshOil/(100-massContentOfCombustibleSubstancesOil))*
		(1 - cleaningEfficiency)
	return math.Round(emissionOfOil*100) / 100
}

// CalculateGrossEmissionOil returns gross emission for oil (T).
func CalculateGrossEmissionOil(numberOfOil float64) float64 {
	heatOil := 39.48
	emissionOfOil := CalculateEmissionOil()
	grossEmissionOil := math.Pow(10, -6) * emissionOfOil * heatOil * numberOfOil
	return math.Round(grossEmissionOil*100) / 100
}

// CalculateEmissionGas returns emission of solid particles for gas (г/ГДж).
func CalculateEmissionGas() float64 {
	heatGas := 33.08
	cleaningEfficiency := 0.985
	emissionOfGas := (math.Pow(10, 6)/heatGas)*0*(0/(100-0))*(1-cleaningEfficiency)
	return math.Round(emissionOfGas*100) / 100
}

// CalculateGrossEmissionGas returns gross emission for gas (T).
func CalculateGrossEmissionGas(numberOfGas float64) float64 {
	heatGas := 33.08
	emissionOfGas := CalculateEmissionGas()
	grossEmissionGas := math.Pow(10, -6) * emissionOfGas * heatGas * numberOfGas
	return math.Round(grossEmissionGas*100) / 100
}
