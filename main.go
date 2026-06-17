package main

import (
	"fmt"
)

type User struct {
	Name string
	Age  int
}

func NewUser(name string, age int) *User {
	return &User{
		Name: name,
		Age:  age,
	}
}

func (u User) String() string {
	return fmt.Sprintf(
		"Name: %s, Age: %d",
		u.Name,
		u.Age,
	)
}

func (u *User) HaveBirthday() {
	u.Age++
}

func main() {
	user := NewUser("Alexander", 24)

	fmt.Println(user)

	user.HaveBirthday()

	fmt.Println(user)
}
