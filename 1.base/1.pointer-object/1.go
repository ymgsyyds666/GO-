package main

import (
	"fmt"
	"time"
)

type User struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	private   string
}

func NewUser(name string) *User {
	return &User{
		Name:      name,
		CreatedAt: time.Now(),
	}
}

func (u *User) Rename(name string) {
	u.Name = name
}

func main() {
	u := NewUser("Alice")
	fmt.Println(u.Name)

	u.Rename("Bob")
	fmt.Println(u.Name)
}