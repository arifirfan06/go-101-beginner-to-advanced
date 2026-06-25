package conversion

import (
	"errors"
	"strconv"
)

func StringToFloats(strings []string) ([]float64, error) {
	var floats []float64
	for _, string := range strings {
		floatPrice, err := strconv.ParseFloat(string, 64)
		if err != nil {
			return nil, errors.New("an error occur, converting float to string failed")
		}
		floats = append(floats, floatPrice)
	}
	return floats, nil
}
