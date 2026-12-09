package basics

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

// Запуск в отдельной гоурутине
func Go() {
	wg := sync.WaitGroup{}

	for i := range 3 {
		wg.Add(1)
		go func() {
			fmt.Println("Go! " + strconv.Itoa(i))
			wg.Done()
		}()
	}

	wg.Wait()
}

// Переменные
func PrintBody() {
	var name string = "Go"
	language, version := "Go", 1.21
	fmt.Println(name, language, version)
}

// Функции
func Double(n int) int {
	return n * 2
}

// Логика
func IsEven(a int) bool {
	return a%2 == 0
}

// Математика
func CalculateProgress(done, total int) float64 {
	return float64(done) / float64(total)
}

// Строки
func BuildGreeting(name string, count int) string {
	return "Hello, " + name + "! You have " + strconv.Itoa(count) + " new messages."
}

func GetHiddenCard(cardNumber string, starsCount int) string {
	return strings.Repeat("*", starsCount) + cardNumber[len(cardNumber)-4:]
}

// Условные конструкции
func DomainForLocale(domain, locale string) string {
	if locale == "" {
		locale = "en"
	}
	return fmt.Sprintf("%s.%s", locale, domain)

}

// Альт
func ModifySpaces(s, mode string) string {
	switch {
	case mode == "dash":
		s = strings.ReplaceAll(s, " ", "-")
	case mode == "underscore":
		s = strings.ReplaceAll(s, " ", "_")
	default:
		s = strings.ReplaceAll(s, " ", "*")
	}
	return s
}

// Константы
const (
	Ok      = iota //0
	Cancell        //1
	Unknown        //2
)

func ErrorMessageToCode(msg string) int {
	switch msg {
	case "OK":
		return Ok
	case "CANCELLED":
		return Cancell
	default:
		return Unknown
	}
}

// Циклы
func RepeatWord(word string, times int) string {
	newword := ""
	for range times {
		newword += word
	}
	return newword
}

// Генерация строк в циклах
func FilterString(word string, symbol rune) string {
	var newname strings.Builder
	for _, r := range word {
		if unicode.ToLower(symbol) != unicode.ToLower(r) {
			newname.WriteRune(r)
		}
	}
	return newname.String()

}

// Преобразование типов
func BuildProfile(name string, age int, rating float64) string {
	newAge := strconv.Itoa(age)
	newRating := fmt.Sprintf("%.1f", rating)
	return "Name: " + name + ", Age: " + newAge + ", Rating: " + newRating
}

// Лямбда функция
func MakeGreeting(greeting string) func(string) string {
	return func(name string) string {
		return greeting + ", " + name + "!"
	}
}
