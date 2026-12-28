package main

import (
	"booking-app-GO/helper"
	"fmt"
	"sync"
	"time"
)

const conferenceName = "GO conference"
const conferenceTickets int = 50
var remainingTickets uint = 50
// var bookings = make([]map[string]string, 0)  using map
var bookings = make([]UserData, 0) //Using struct

	//In Go arrays needs a fixed size to be declared whereas the slices are dynamic and do not need the size to be declared.
	// the array would be declared as var bookings [sizeOfArray]string

type UserData struct {
	firstName string
	lastName string
	email string
	numberOfTickets uint
}

// without the for loop the main thread that is executing the code would not wait for the second thread that is delaying ,
// The main thread would do its job and exit. Thus we need something called Waitgroup

var wg = sync.WaitGroup{}

func main() {

	greetings()

	for {
		firstName, lastName, email, userTickets := getUserInput()
		isValidName, isValidEmail, isValidTicketNumber := helper.ValidateUserInput(firstName, lastName, email, userTickets, userTickets)

		if isValidEmail && isValidName && isValidTicketNumber{
				//values of variable are stored in memory, so go compiler needs the memory address to acess it. 
			// Pointer is a variable that points to the memory address of another variable
			// Also called special variable in Go language. To print the memory location of the variabel we put & before the variable as:
			// fmt.printf(&variablename) if the value of the var is already present. But if not we can use it to get user input.

			bookTickets(userTickets, firstName, lastName, email)

			wg.Add(1)
			go sendTicket(userTickets, firstName, lastName, email)

			firstNames := getFirstName()
			fmt.Printf("The first names of bookings are: %v\n", firstNames)

			if remainingTickets == 0 {
			// end program
			fmt.Println("Our conference ticket has completed. Better luck next time")
			break
			}
		} else { 
			if !isValidEmail{
				fmt.Println("your email address is not valid.")
			}
			if !isValidName{
				fmt.Println("your name is not valid.")
			}
			if !isValidTicketNumber{
				fmt.Println("your ticket is not valid.")
			}
			fmt.Printf("Your input value is incorrect. Please try again!\n")
				// continue // Instead of breaking the loop, continue will take you to the next iteration of the loop.
		}
	
		wg.Wait()f
	}
}
func greetings() {
	fmt.Printf("Welcome to our %v. You can book your tickets here.\n", conferenceName)
	fmt.Printf("We have a total of %v tickets. Currently %v are available.\n", conferenceTickets, remainingTickets)
	fmt.Println("Get your tickets here.")
}

func getFirstName() []string {
	firstNames := []string{}
	for _ , booking := range bookings {
		firstNames = append(firstNames, booking.firstName)
		}	
		return firstNames
}

// In go we can return any number of values from a function

func getUserInput() (string, string, string, uint){
	var firstName string
		var lastName string
		var email string
		var userTickets uint
		// Ask user for information
		fmt.Println("Enter your first name: ")
		fmt.Scan(&firstName)

		fmt.Println("Enter your last name: ")
		fmt.Scan(&lastName)

		fmt.Println("Enter your email: ")
		fmt.Scan(&email)

		fmt.Println("Enter the number of tickets you want: ")
		fmt.Scan(&userTickets)

		return firstName, lastName, email, userTickets
}

func bookTickets(userTickets uint, firstName string, lastName string, email string){
	remainingTickets = remainingTickets - userTickets
	// for array bookings[0] = firstName + " " + lastName

	// create a map for a user
	// var userData = make(map[string]string)
	var userData = UserData{
		firstName: firstName,
		lastName: lastName,
		email: email,
		numberOfTickets: userTickets,
	}

	// userData["firstName"] = firstName
	// userData["lastName"] = lastName
	// userData["email"] =  email
	// userData["numberOfTickets"] = strconv.FormatUint(uint64(userTickets), 10)

	bookings = append(bookings, userData)
	// fmt.Printf("List of booking is %v\n", bookings)

	fmt.Printf("Thank you %v %v for taking %v tickets. You will receive a mail shortly at %v for the confirmation.\n", firstName, lastName, userTickets, email)
	fmt.Printf("%v tickets are remaining.\n", remainingTickets)
}
	

func sendTicket(userTickets uint, firstName string, lastName string, email string){
	time.Sleep(10* time.Second)
	// Instead of printing the output Spritnt stores it as a string variable
	var ticket = fmt.Sprintf("%v tickets for %v %v",userTickets, firstName, lastName)
	fmt.Println("------------------------")
	fmt.Printf("Sending ticket:\n %v to email address %v\n", ticket, email)
	fmt.Println("------------------------")
	wg.Done()
}