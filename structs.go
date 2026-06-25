package main

import (
	"fmt"

	"zensengi.com/structs/user"
)

func main() {
	userFirstName := getUserData("Please enter your first name: ")
	userLastName := getUserData("Please enter your last name: ")
	userBirthdate := getUserData("Please enter your birthdate (MM/DD/YYYY): ")

	var appUser *user.User
	appUser, err := user.NewUser(userFirstName, userLastName, userBirthdate)
	if err != nil {
		fmt.Println(err)
		return
	}

	admin := user.NewAdmin("test@example.com", "test123")
	admin.OutputUserDetail()
	admin.ClearUserName()
	admin.OutputUserDetail()
	// appUser = user{ // this also possible
	// 	userFirstName,
	// 	userLastName,
	// 	userBirthdate,
	// 	time.Now(),
	// }
	// appUser = user{
	// 	firstName: userFirstName,
	// 	lastName:  userLastName,
	// 	createdAt: time.Now(),
	// }
	// appUser = user{
	// 	firstName: userFirstName,
	// 	lastName:  userLastName,
	// 	birthDate: userBirthdate,
	// 	createdAt: time.Now(),
	// }
	// outputUserDetail(&appUser)
	appUser.OutputUserDetail()
	appUser.ClearUserName()
	appUser.OutputUserDetail()
	// ... do something awesome with that gathered data!
	// add : because err is not declared
	// appUser, err := newUser(userFirstName, userLastName, userBirthdate)

	// appUser, err := &user.User{}

	// fmt.Println(firstName, lastName, birthdate)
	// outputUserDetail(firstName, lastName, birthdate)
}

func getUserData(promptText string) string {
	fmt.Print(promptText)
	var value string
	fmt.Scanln(&value)
	return value
}
