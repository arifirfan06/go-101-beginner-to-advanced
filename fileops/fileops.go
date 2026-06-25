package fileops

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func GetFloatFromFile(filename string) (float64, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return 1000, errors.New("failed to read data")
	}
	valueeText := string(data)
	balance, err := strconv.ParseFloat(valueeText, 64)
	if err != nil {
		return 1000, errors.New("failed to parse stored value")
	}
	return balance, nil
}

func WriteFloatToFile(value float64, fileName string) {
	valueText := fmt.Sprint(value)
	os.WriteFile(fileName, []byte(valueText), 0644)
}
