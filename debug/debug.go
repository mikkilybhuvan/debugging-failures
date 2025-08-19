package debug

import "fmt"

// Add returns a + b
func Add(a, b int) int {
	return a + b
}

// Sub returns a - b
func Sub(a, b int) int {
	return a - b
}

// Mul returns a * b
func Mul(a, b int) int {
	return a * b
}

// Div returns integer division a / b or an error on divide by zero
func Div(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("divide by zero")
	}
	return a / b, nil
}
