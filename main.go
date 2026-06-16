package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func createNewUser(name string, age int) User {
	user := User{Name: name, Age: age}

	return user
}

func main() {
	user1 := createNewUser("Alexander", 24)
	user2 := createNewUser("Artem", 25)
	user3 := createNewUser("Daniil", 26)

	fmt.Println(user1, user2, user3)
}
