package rascet

import "alkogol/rascet/number"

func Women(weight, percent, volume, timeHours float64) float64 {
	const r = 0.55
	const beta = 0.15
	A := number.Cist(volume, percent)
	return (A / (r * weight)) - (beta * timeHours)
}
