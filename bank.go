package main

import (
	"fmt"

	"example.com/bank/fileops"
	"github.com/Pallinder/go-randomdata"
)

const accountBalanceFile = "balance.txt"

func main() {
	var accountBalance, err = fileops.GetFloatFromFile(accountBalanceFile)
	if err != nil {
		fmt.Println("ERROR")
		fmt.Println(err)
	}
	// for i := 0; i < 2; i++ {

	// }
	fmt.Println("Welcome to go bank!")
	fmt.Println("Reach us:", randomdata.PhoneNumber())
	for {
		presentOption()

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
			fileops.WriteFloatToFile(accountBalance, accountBalanceFile)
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
			fileops.WriteFloatToFile(accountBalance, accountBalanceFile)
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
	// fmt.Println("Thanks for using our bank")
}
