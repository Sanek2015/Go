package structs

import (
	"fmt"
	"strings"
)

// Структуры и методы
type Package struct {
	ID        string
	Delivered bool
}

func (a Package) Status() string {
	if a.Delivered {
		return fmt.Sprintf("Package %s has been delivered", a.ID)
	} else {
		return fmt.Sprintf("Package %s is still in transit", a.ID)
	}
}

// Указатели
type Account struct {
	Owner   string
	Balance int
}

func Deposit(user *Account, summ int) {
	if summ > 0 {
		user.Balance += summ
	}
}

// Возврат структур
type Product struct {
	Name  string
	Price int
}

func NewDiscountedProduct(name string, price int, discount int) *Product {
	if discount > 100 || discount < 0 {
		if discount < 0 {
			discount = 0
		} else {
			discount = 100
		}
	}
	return &Product{Name: name, Price: price * (100 - discount) / 100}
}

// nil
type Config struct {
	Host *string
	Port int
}

func PrintConfig(cfg *Config) {
	if cfg.Host != nil {
		fmt.Printf("Host: %s\n", *cfg.Host)
		fmt.Printf("Port: %d\n", cfg.Port)
	} else {
		fmt.Println("Host is not set")
		fmt.Printf("Port: %d\n", cfg.Port)

	}
}

// Структуры в срезах
type User1 struct {
	Name  string
	Email string
}

func FindUserNames(user []User1) []string {
	result := []string{}
	for i := range user {
		if strings.Contains(user[i].Email, "@example.com") {
			result = append(result, user[i].Name)
		}
	}
	return result
}
