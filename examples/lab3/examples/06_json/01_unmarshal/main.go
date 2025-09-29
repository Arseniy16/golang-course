package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	Email   string   `json:"email"`
	Hobbies []string `json:"hobbies,omitempty"`
}

func main() {
	jsonData := `{"id": 1, "name": "John Doe", "email": "john@example.com", "hobbies": ["Reading", "Hiking"]}`
	var user User
	err := json.Unmarshal([]byte(jsonData), &user)
	if err != nil {
		panic(err)
	}
	fmt.Printf("decoded user: %+v\n", user)
}
