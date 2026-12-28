package helper

import "strings"

// We need to capitalize the first letter of the function to export the function to be used elsewhere in the project
func ValidateUserInput(firstName string, lastName string, email string, userTikcets uint, remainingTickets uint) (bool, bool, bool){
	isValidName := len(firstName) >= 2 && len(lastName) >= 2 
	isValidEmail := strings.Contains(email, "@")
	isValidTicketNumber := userTikcets > 0  && userTikcets <= remainingTickets
	return isValidName, isValidEmail, isValidTicketNumber 
}
