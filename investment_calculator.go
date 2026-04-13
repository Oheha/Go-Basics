package main

import (
	"fmt"
	"math"
)

func main() {
	const inflationRate = 2.5
	var investmentAmount float64
	var years float64
	expectedReturnRate := 5.5

	fmt.Print("investment amount: ")
	fmt.Scan(&investmentAmount)

	fmt.Print("expected return rate: ")
	fmt.Scan(&expectedReturnRate)

	fmt.Print("years: ")
	fmt.Scan(&years)

	futureValue := investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)

	formattedFV := fmt.Sprintf("future value: %.1f\n", futureValue)
	formattedRFV := fmt.Sprintf("future value (adjusted for inflation): %.1f\n", futureRealValue)
	// outputs information
	//fmt.Println("Future Value", futureValue)
	//fmt.Printf(`future value: %.1f\n
	//future value(adjusted for inflation): %.1f`, futureValue, futureRealValue)
	//fmt.Println("Future Value(adjusted for inflation)",futureRealValue)
	fmt.Print(formattedFV, formattedRFV)

}
