package main

import "fmt"

func main() {
	// Три произвольных числа
	num1 := 10.0
	num2 := 20.0
	num3 := 30.0

	// Среднее значение
	average := (num1 + num2 + num3) / 3.0

	// Вывод среднего значения
	fmt.Printf("Среднее значение чисел %.2f, %.2f и %.2f равно: %.2f\n", num1, num2, num3, average)
}
