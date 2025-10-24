package main

import (
	"alkogol/rascet"
	"fmt"
	"os"
	"strconv"
)

func main() {

	if len(os.Args) < 6 {
		fmt.Println("[men|women] ves grad obm timeMin")
		return
	}

	gender := os.Args[1]
	ves, _ := strconv.ParseFloat(os.Args[2], 64)
	grad, _ := strconv.ParseFloat(os.Args[3], 64)
	obm, _ := strconv.ParseFloat(os.Args[4], 64)
	timeMin, _ := strconv.ParseFloat(os.Args[5], 64)
	timeHor := timeMin / 60.0

	switch gender {
	case "men":
		fmt.Printf("Result: %f\n", rascet.Men(ves, grad, obm, timeHor))

	case "women":
		fmt.Printf("Result: %f\n", rascet.Women(ves, grad, obm, timeHor))

	default:
		fmt.Println("Invalid input: use men or women")
	}

}
