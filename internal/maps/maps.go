package maps

import (
	"errors"
	"fmt"
	"strings"
)

// Карты
func GetGrade(scores map[string]int, name string) (string, error) {
	if score, exists := scores[name]; exists {
		return fmt.Sprintf("%s has %d points", name, score), nil
	}
	return "", errors.New("student not found")
}

// Обход карт
func CountWords(text string) map[string]int {
	result := make(map[string]int)
	words := strings.Fields(strings.ToLower(text))
	for _, word := range words {
		word = strings.Trim(word, ".,!?:;")
		if word != "" {
			result[word]++
		}
	}
	return result
}

// Хранение структур в картах
type User struct {
	Name  string
	Email string
}

func UpdateEmail(users map[int]*User, id int, newEmail string) error {
	user := users[id]
	if users[id] == nil {
		return errors.New("user not found")
	}
	user.Email = newEmail
	return nil

}

// Вложенные карты
func SetUserSetting(settings map[string]map[string]string, user, key, value string) {
	if settings[user] == nil {
		settings[user] = make(map[string]string)
	}
	settings[user][key] = value
}

// Применение карт
func CountLanguages(users map[string]string) map[string]int {
	result := make(map[string]int)
	for _, lang := range users {
		result[lang]++
	}
	return result
}
