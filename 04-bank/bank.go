package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const accountBalanceFile = "balance.txt"

func writeBalanceToFile(balance float64) {
	balanceText := fmt.Sprint(balance)
	os.WriteFile(accountBalanceFile, []byte(balanceText), 0644)
}

func readBalanceFromFile() (float64, error) {
	data, err := os.ReadFile(accountBalanceFile)
	if err != nil {
		return 1000, errors.New("Failed to read balance file")
	}
	balanceText := string(data)
	balance, err := strconv.ParseFloat(balanceText, 64)
	if err != nil {
		return 1000, errors.New("Failed to parse balance")
	}
	return balance, nil
}

func main() {
	accountBalance, err := readBalanceFromFile()
	if err != nil {
		fmt.Println("Error", err)
		panic("Can't continue, Sorry.")
	}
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

		switch choice {
		case 1:
			fmt.Println("Your balance is:", accountBalance)
		case 2:
			fmt.Print("Enter amount to deposit: ")
			var depositAmount float64
			fmt.Scan(&depositAmount)
			if depositAmount <= 0 {
				fmt.Println("Invalid deposit amount. Deposit must be greater than zero.")
				continue
			}
			accountBalance += depositAmount
			fmt.Println("Deposit successful! Your new balance is:", accountBalance)
			writeBalanceToFile(accountBalance)
		case 3:
			fmt.Print("Enter amount to withdraw: ")
			var withdrawAmount float64
			fmt.Scan(&withdrawAmount)
			if withdrawAmount <= 0 {
				fmt.Println("Invalid withdrawal amount. Withdrawal must be greater than zero.")
				continue
			}
			if withdrawAmount > accountBalance {
				fmt.Println("Insufficient funds!")
				continue
			}
			accountBalance -= withdrawAmount
			fmt.Println("Withdrawal successful! Your new balance is:", accountBalance)
			writeBalanceToFile(accountBalance)

		default:
			fmt.Println("Thank you for using Go Bank. Goodbye!")
			return
		}
	}
}
