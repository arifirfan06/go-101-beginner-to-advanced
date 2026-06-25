package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func getBalanceFromFile() (float64, error) {
	data, err := os.ReadFile("balance.txt")
	if err != nil {
		return 1000, errors.New("failed to read balance")
	}
	balanceText := string(data)
	balance, err := strconv.ParseFloat(balanceText, 64)
	if err != nil {
		return 1000, errors.New("failed to parse stored balance value")
	}
	return balance, nil
}

func writeBalanceToFile(balance float64) {
	balanceText := fmt.Sprint(balance)
	os.WriteFile("balance.txt", []byte(balanceText), 0644)
}

func main() {
	var accountBalance, err = getBalanceFromFile()
	if err != nil {
		fmt.Println("ERROR")
		fmt.Println(err)
	}
	// for i := 0; i < 2; i++ {

	// }
	fmt.Println("Welcome to go bank!")

	for {
		fmt.Println("What do you want to do?")
		fmt.Println("1. Check balance")
		fmt.Println("2. Deposit money")
		fmt.Println("3. Withdraw money")
		fmt.Println("4. Exit")

		var choice int
		fmt.Scan(&choice)
		// wantscheckbalance := choice == 1
		// if choice == 1 {}

		switch choice {
		case 1:
			fmt.Println("Your balance is", accountBalance)
		case 2:
			fmt.Println("Your deposit:")
			var depositAmount float64
			fmt.Scan(&depositAmount)
			if depositAmount <= 0 {
				fmt.Println("Invalid amount. must be greater than zero")
				continue
			}
			accountBalance += depositAmount
			fmt.Println("Balance updated! new amount", accountBalance)
			writeBalanceToFile(accountBalance)
		case 3:
			fmt.Println("withdraw Amount: ")
			var withdrawAmount float64
			fmt.Scan(&withdrawAmount)
			if withdrawAmount <= 0 {
				fmt.Println("Invalid amount. must be greater than zero")
				return
			}
			if withdrawAmount > accountBalance {
				fmt.Println("you cant withdraw more than you have")
				return
			}
			accountBalance -= withdrawAmount
			fmt.Println("balance updated, your balance is ", accountBalance)
			writeBalanceToFile(accountBalance)
		default:
			fmt.Println("Good bye")
			fmt.Println("Thanks for using our bank")
			return
		}

		// if wantscheckbalance {
		// 	fmt.Println("Your balance is", accountBalance)
		// } else if choice == 2 {
		// 	fmt.Println("Your deposit:")
		// 	var depositAmount float64
		// 	fmt.Scan(&depositAmount)
		// 	if depositAmount <= 0 {
		// 		fmt.Println("Invalid amount. must be greater than zero")
		// 		continue // skip the rest of iteration
		// 	}
		// 	accountBalance += depositAmount // same with accountBalance = accountBalance + depositAmount
		// 	fmt.Println("Balance updated! new amount", accountBalance)
		// } else if choice == 3 {
		// 	fmt.Println("withdraw Amount: ")
		// 	var withdrawAmount float64
		// 	fmt.Scan(&withdrawAmount)
		// 	if withdrawAmount <= 0 {
		// 		fmt.Println("Invalid amount. must be greater than zero")
		// 		continue
		// 	}
		// 	if withdrawAmount > accountBalance {
		// 		fmt.Println("you cant withdraw more than you have")
		// 		continue
		// 	}
		// 	accountBalance -= withdrawAmount
		// 	fmt.Println("balance updated, your balance is ", accountBalance)
		// } else {
		// 	fmt.Println("Good bye")
		// 	break
		// }
		// fmt.Println("Your choice: ", choice)
	}
	fmt.Println("Thanks for using our bank")
}
