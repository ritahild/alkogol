package rascet

import "alkogol/rascet/number"

func Men(weight, percent, volume, timeHours float64) float64 {
	const r = 0.68
	const beta = 0.15
	A := number.Cist(volume, percent) // г чистого спирта
	return (A / (r * weight)) - (beta * timeHours)
}
