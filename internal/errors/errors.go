package filetext

import "fmt"

// Ошибки
func GetFileExtension(filename string) (string, error) {
	lastName := -1
	for i := 0; i < len(filename); i++ {
		if filename[i] == '.' {
			lastName = i
		}
	}
	if lastName == -1 {
		return " ", fmt.Errorf("Ошибка: файл %s не имеет расширения", filename)
	} else {
		return filename[lastName+1:], nil
	}
}
