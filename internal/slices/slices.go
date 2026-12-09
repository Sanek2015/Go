package slices

import (
	"slices"

	"github.com/samber/lo"
)

// Массивы
func SafeWrite(nums [5]int, i, val int) [5]int {
	if i < len(nums) && i > -1 {
		nums[i] = val
		return nums
	} else {
		return nums
	}
}

// Срезы
func AddDiscount1(prices []float64, discount float64) []float64 {
	if len(prices) > 0 {
		prices[len(prices)-1] = prices[len(prices)-1] * (1 - discount/100)
	}
	return prices
}

// For и срезы
func FilterExpensiveOrders(orders []int, limit int) []int {
	newArray := []int{}
	for i := range orders {
		if orders[i] > limit {
			newArray = append(newArray, orders[i])
		}
	}
	return newArray
}

// Сравнение срезов
func AreOrderHistoriesEqual(history1, history2 [][]string) bool {
	oneWay := true

	if len(history1) != len(history2) {
		oneWay = false
	}

	if (history1 == nil) != (history2 == nil) {
		oneWay = false
	}

	for r := range history1 {
		if !slices.Equal(history1[r], history2[r]) {
			oneWay = false
		}
	}
	return oneWay
}

// Слайсы из срезов
func GetWorkHours(schedule []int) []int {
	if len(schedule) < 5 {
		return []int{}
	} else {
		return schedule[:5]
	}
}

// Множественные операции над срезами(библиотека с гитхаба)
func CompareProductLists(oldList, newList []string) (added, removed []string) {
	added, removed = lo.Difference(newList, oldList)
	return added, removed

}

// Копирование срезов
func IntsCopy(src []int, maxLen int) []int {

	if maxLen < 0 {
		return []int{}
	}
	newSrc := make([]int, maxLen)
	if maxLen > len(src) {
		return slices.Clone(src)
	} else {
		copy(newSrc, src)
	}
	return newSrc
}

// Передача срезов в функцию
func AddDiscount(prices []int, discount int) []int {
	if discount <= 0 {
		return append([]int(nil), prices...)
	}

	result := make([]int, len(prices))
	for i, price := range prices {
		result[i] = price - price*discount/100
		if result[i] < 0 {
			result[i] = 0
		}
	}
	return result
}

// Сортировка срезов
type Order struct {
	CustomerID int
	Price      int
}

func SortOrdersByCustomerID(orders []Order) []Order {
	result := slices.Clone(orders)
	slices.SortFunc(result, func(a, b Order) int {
		if a.CustomerID == b.CustomerID {
			return a.Price - b.Price
		}
		return a.CustomerID - b.CustomerID
	})
	return result
}
