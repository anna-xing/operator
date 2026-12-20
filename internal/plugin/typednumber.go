package plugin

import "strconv"

const largestTypedNumber = 99999

type typedNumber int

func (number *typedNumber) addDigit(key string) bool {
	digit, err := strconv.Atoi(key)
	if err != nil || len(key) != 1 || (digit == 0 && *number == 0) {
		return false
	}
	*number = min(*number*10+typedNumber(digit), largestTypedNumber)
	return true
}

func (number *typedNumber) take() (typed int) {
	typed, *number = int(*number), 0
	return typed
}
