package mathutils

// Factorial вычисляет факториал числа.
func Factorial(number int) int {
	result := 1

	for i := 1; i <= number; i++ {
		result *= i
	}

	return result
}
