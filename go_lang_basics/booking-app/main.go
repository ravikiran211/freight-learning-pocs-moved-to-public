package main

import (
	"fmt"
	"sync"
	"time"
)

const conferenceTickets = 50         // constant value, can't be changed later in the application
var conferenceName = "Go Conference" // using := to avoid var keyword, but can't declare type or use it for constants
var remainingTickets uint = 50       // always non-negative
var bookings = make([]UserData, 0)   // slice to hold bookings, dynamic size

type UserData struct {
	firstName   string
	lastName    string
	email       string
	userTickets uint
}

var wg = sync.WaitGroup{}

func main() {

	greetUsers()

	for {
		// get user input
		firstName, lastName, email, userTickets := getUserInput()

		// call validation function
		isValidName, isValidEmail, isValidTicketNumber := validateUserInput(firstName, lastName, email, userTickets, remainingTickets)

		// validate user input
		if isValidName && isValidEmail && isValidTicketNumber {
			bookTicket(firstName, lastName, email, userTickets)

			wg.Add(1)
			go sendTicket(userTickets, firstName, lastName, email)
			// print first names of bookings
			firstNames := getFirstNames()
			fmt.Printf("The whole firstnames array: %v, of type: %T and length: %v\n", firstNames, firstNames, len(firstNames))

			if remainingTickets == 0 {
				fmt.Println("Our confrerence is booked out. Come back next year.")
				break
			}
		} else {
			if !isValidName {
				fmt.Println("First name or last name you entered is too short")
			}
			if !isValidEmail {
				fmt.Println("Email address you entered doesn't contain @ or .")
			}
			if !isValidTicketNumber {
				fmt.Println("Number of tickets you entered is invalid")
			}
		}

	}
	wg.Wait()
}

func greetUsers() {

	fmt.Printf(`confernceName is of %T,
conferenceTickets is of %T,
remainingTickets is of %T\n`,
		conferenceName, conferenceTickets, remainingTickets) // print types of variables; use backtick for multi-line string

	fmt.Printf("Welcome to %v booking application\n", conferenceName)
	fmt.Printf("We have a total of %v tickets and %v are still available.\n", conferenceTickets, remainingTickets)
	fmt.Println("Get your tickets here!")
}

func getFirstNames() []string {
	firstNames := []string{}
	for _, booking := range bookings {
		firstNames = append(firstNames, booking.firstName)
	}
	return firstNames
}

func getUserInput() (string, string, string, uint) {
	var firstName string
	var lastName string
	var email string
	var userTickets uint

	// ask user for name and number of tickets
	fmt.Println("Enter your first name:")
	fmt.Scan(&firstName)

	fmt.Println("Enter your last name:")
	fmt.Scan(&lastName)

	fmt.Println("Enter your email address:")
	fmt.Scan(&email)

	fmt.Println("Enter number of tickets:")
	fmt.Scan(&userTickets)

	return firstName, lastName, email, userTickets
}

func bookTicket(firstName string, lastName string, email string, userTickets uint) {
	// store booking
	// bookings = append(bookings, firstName+" "+lastName)
	userData := UserData{
		firstName:   firstName,
		lastName:    lastName,
		email:       email,
		userTickets: userTickets,
	}

	bookings = append(bookings, userData)
	fmt.Printf("List of bookings is %v\n", bookings)

	// update remaining tickets
	remainingTickets = remainingTickets - userTickets
	fmt.Printf("Thank you %v %v for booking %v tickets. You'll be receiving them to you email: %v\n", firstName, lastName, userTickets, email)

	// print remaining tickets
	fmt.Printf("%v tickets out of %v remaining for %v\n", remainingTickets, conferenceTickets, conferenceName)

}

func sendTicket(userTickets uint, firstName string, lastName string, email string) {
	time.Sleep(10 * time.Second)
	ticket := fmt.Sprintf("%v tickets for %v %v", userTickets, firstName, lastName)
	fmt.Println("####################")
	fmt.Printf("Sending ticket:\n %v \nto email address %v\n", ticket, email)
	fmt.Println("####################")
	wg.Done()
}
