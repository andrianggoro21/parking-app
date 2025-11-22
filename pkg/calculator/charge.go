package calculator

func CalculateCharge(hours int) int {
	if hours <= 0 {
		return 0
	}
	if hours <= 2 {
		return 10
	}

	return 10 + ((hours - 2) * 10)
}
