// package main

// import (
// 	"fmt"
// 	"math"
// )

// const inflationRate = 2.5

// func outputText(text string) {
// 	fmt.Print(text)
// }

// func calculatefutureValue(investmentAmount, expectedReturnRate, years float64) (float64, float64) {
// 	fv := investmentAmount * math.Pow((1+expectedReturnRate/100), years)
// 	rfv := fv / math.Pow(1+inflationRate/100, years)
// 	return fv, rfv
// }

// func

// func main() {
// 	// var investmentAmount, years = 1000, "10"
// 	// var investmentAmount, years float64 = 1000, 10
// 	// investmentAmount, years, expectedReturnRate := 1000.0, 10.0, 5.5
// 	var investmentAmount float64
// 	var years float64
// 	expectedReturnRate := 5.5
// 	// expectedReturnRate := 5.5
// 	// var years float64 = 10
// 	outputText("Investment Amount: ")
// 	fmt.Scan(&investmentAmount)
// 	outputText("Years: ")
// 	fmt.Scan(&years)
// 	outputText("Investment expected return rate: ")
// 	fmt.Scan(&expectedReturnRate)
// 	// investmentAmount = 2000

// 	// futureValue := investmentAmount * math.Pow((1+expectedReturnRate/100), years)
// 	// futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)
// 	// fmt.Printf("Future value:", futureValue)
// 	// fmt.Println(futureRealValue)
// 	futureValue, futureRealValue := calculatefutureValue(investmentAmount, expectedReturnRate, years)
// 	formatedFV := fmt.Sprintf("Future value : %.2f\n", futureValue)

// 	fmt.Print(formatedFV)
// 	fmt.Printf("Value with inflation: %.2f", futureRealValue)

// }

// package main

// import "fmt"

// func main() {
// 	fmt.Print("Hi")
// }

package main

import (
	"errors"
	"fmt"
)

func main() {
	// var revenue float64
	// var expenses float64
	// var taxRate float64

	// fmt.Print("Revenue Amount: ")
	// fmt.Scan(&revenue)
	revenue, err := getUserInput("Revenue Amount: ")
	if err != nil {
		fmt.Println(err)
		return
	}
	expenses, err := getUserInput("expenses Amount: ")
	if err != nil {
		fmt.Println(err)
		return
	}
	taxRate, err := getUserInput("tax rate: ")
	if err != nil {
		fmt.Println(err)
		return
	}
	// fmt.Print("expenses Amount: ")
	// fmt.Scan(&expenses)
	// fmt.Print("tax rate: ")
	// fmt.Scan(&taxRate)

	// totalMainRev := revenue - expenses
	// profit := totalMainRev * (1 - taxRate/100)
	// ratio := totalMainRev / profit

	ebt, profit, ratio := calculate(revenue, expenses, taxRate)
	// fmt.Println(calculate(revenue, expenses, taxRate))
	fmt.Printf("%.1f\n", ebt)
	fmt.Printf("%.1f\n", profit)
	fmt.Printf("%.3f\n", ratio)
}

func storeResult() {

}

func getUserInput(infoText string) (float64, error) {
	var userInput float64
	fmt.Print(infoText)
	fmt.Scan(&userInput)
	if userInput <= 0 {
		fmt.Println("invalid input")
		return 0, errors.New("value must be positive")
	}
	return userInput, nil
}

func calculate(revenue, expenses, taxRate float64) (float64, float64, float64) {
	totalMainRev := revenue - expenses
	profit := totalMainRev * (1 - taxRate/100)
	ratio := totalMainRev / profit
	return totalMainRev, profit, ratio
}
