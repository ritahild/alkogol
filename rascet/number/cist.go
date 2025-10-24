package number

func Cist(volumeLiters, percent float64) float64 {
	const rho = 789.0 // г/л
	return volumeLiters * rho * (percent / 100.0)
}
