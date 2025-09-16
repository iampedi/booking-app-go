package main

import "fmt"

func main() {
	workshopName := "Go Workshop!"
	const workshopTickets int = 50
	var remainingTickets int = 50

	fmt.Printf("Welcome to me %v booking app.\n", workshopName)
	fmt.Printf("We have total of %v tickets and %v are remaining.\n", workshopTickets, remainingTickets)
	fmt.Println("You can book your sit here.")

	var userName string
	var userTickets int

	userName = "Pedram"
	userTickets = 2

	fmt.Printf("User %v booked %v tickets.\n", userName, userTickets)

	remainingTickets = remainingTickets - userTickets

	fmt.Printf("We have total of %v tickets and %v are remaining.\n", workshopTickets, remainingTickets)
}
