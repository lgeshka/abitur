package usecase

import (
	"math"
	"strconv"
)

func Square(numStr string) (int, error) {
	num, _ := strconv.Atoi(numStr)
	return num * num, nil
}

func Sum(numStr string) (int, error) {
	num, _ := strconv.Atoi(numStr)
	return num + num, nil
}

func Dig(numStr string) (int, error) {
	num, _ := strconv.Atoi(numStr)
	dig := num / 2
	return num - dig, nil
}

func Sqrt(numStr string) (int, error) {
	num, _ := strconv.ParseFloat(numStr, 64)
	result := int(math.Sqrt(num))
	return result, nil
}

func Preob(numStr string) (int, error) {
	num, _ := strconv.Atoi(numStr)
	result := num
	return result, nil
}
