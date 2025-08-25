package main

import "fmt"

func main() {
	var balance int32 = 1000000

	for {
		Menu()

		var input int32
		fmt.Scan(&input)

		switch input {
		case 1:
			fmt.Printf("Your balance is Rp.%d\n", balance)
		case 2:
			var deposit int32
			fmt.Print("How much do you want to deposit: Rp. ")
			fmt.Scan(&deposit)

			if deposit > 0 {
				balance += deposit
				fmt.Printf("Your balance is Rp.%d\n", balance)
			} else {
				fmt.Println("Invalid amount! Please enter a positive number.")
			}
		case 3:
			var withdraw int32
			fmt.Print("How much do you want to withdraw: Rp. ")
			fmt.Scan(&withdraw)

			if withdraw <= 0 {
				fmt.Println("Invalid amount! Please enter a positive number.")
			} else if withdraw <= balance {
				balance -= withdraw
				fmt.Printf("Your current saving Rp.%d\n", balance)
			} else {
				fmt.Println("Insufficient balance!")
			}
		case 4:
			fmt.Println("Thanks for using us!")
			return
		default:
			fmt.Println("Invalid choice! Please select 1-4.")
		}

		fmt.Println()
	}
}

func Menu() {
	fmt.Println("==================================")
	fmt.Println("Welcome to Ray Bank!")
	fmt.Println("What do you want to do?")
	fmt.Println("1. Check balance.")
	fmt.Println("2. Deposit money.")
	fmt.Println("3. Withdraw money.")
	fmt.Println("4. Exit.")
	fmt.Print("Your choice: ")
}
