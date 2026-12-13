package Json

import (
	"encoding/json"
	"fmt"
	"os"
)

type UserJs struct {
	ID       int
	Name     string `json:"username"`
	Email    string
	Password string `json:"-"`
}

func Creating(user UserJs) {
	var users []UserJs
	oldData, err := os.ReadFile("users.json")
	err = json.Unmarshal(oldData, &users)
	users = append(users, user)
	jsonData, err := json.MarshalIndent(users, " ", " ")
	err = os.WriteFile("users.json", jsonData, 0644)
	if err != nil {
		fmt.Printf("File created")
	}
}
