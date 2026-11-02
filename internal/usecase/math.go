package usecase

import "strconv"

func Square(numStr string) (int, error) {
	num, _ := strconv.Atoi(numStr)
	return num * num, nil
}

func Sum(numStr string) (int, error) {
	num, _ := strconv.Atoi(numStr)
	return num + num, nil
}
