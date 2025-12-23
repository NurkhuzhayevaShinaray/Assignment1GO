package main

import (
	"awesomeProject/Employee"
	"awesomeProject/Gym"
	"awesomeProject/Hotel"
	"awesomeProject/Wallet"
	"fmt"
)

func main() {
	for {
		fmt.Println("\nMAIN")
		fmt.Println("1. Hotel Room Reservation")
		fmt.Println("2. Employee and Interfaces")
		fmt.Println("3. Gym Membership Management")
		fmt.Println("4. Wallet Transaction Simulation")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			Hotel.RunHotel()
		case 2:
			Employee.RunEmployee()
		case 3:
			Gym.RunGym()
		case 4:
			Wallet.RunWallet()
		case 0:
			fmt.Println("Exitting..")
			return
		default:
			fmt.Println("Invalid choice!")
		}
	}
}
