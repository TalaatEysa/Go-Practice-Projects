package main

import "fmt"

func main() {
	accountBalance := 1000.0
	// for i := 0; i < 2; i++ {
	for {
		fmt.Println("Welcome to Go Bank!")
		fmt.Println("What do you want to do?")
		fmt.Println("1. Check Balance")
		fmt.Println("2. Deposit Money")
		fmt.Println("3. Withdraw Money")
		fmt.Println("4. Exit")

		var choice int
		fmt.Print("Your choice: ")
		fmt.Scan(&choice)

		if choice == 1 {
			fmt.Println("Your balance is:", accountBalance)
		} else if choice == 2 {
			fmt.Print("Enter amount to deposit: ")
			var depositAmount float64
			fmt.Scan(&depositAmount)
			if depositAmount <= 0 {
				fmt.Println("Invalid deposit amount. Deposit must be greater than zero.")
				continue
			}
			accountBalance += depositAmount
			fmt.Println("Deposit successful! Your new balance is:", accountBalance)
		} else if choice == 3 {
			fmt.Print("Enter amount to withdraw: ")
			var withdrawAmount float64
			fmt.Scan(&withdrawAmount)
			if withdrawAmount <= 0 {
				fmt.Println("Invalid withdrawal amount. Withdrawal must be greater than zero.")
				return
			}
			if withdrawAmount > accountBalance {
				fmt.Println("Insufficient funds!")
				return
			}
			accountBalance -= withdrawAmount
			fmt.Println("Withdrawal successful! Your new balance is:", accountBalance)
		} else {
			fmt.Println("Thank you for using Go Bank. Goodbye!")
			break
		}
	}
	fmt.Println("Session ended. Thank you for using Go Bank. Goodbye!")
}
