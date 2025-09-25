package main

import (
	"fmt"
)

// Функция для вычисления суммы и разности двух чисел с плавающей запятой
func calculateSumAndDifference(a, b float64) (sum, diff float64) {
	return a + b, a - b
}

func main() {
	// Исходные числа
	a := 10.5
	b := 3.2

	// Получаем сумму и разность
	sum, diff := calculateSumAndDifference(a, b)

	// Выводим результаты
	fmt.Printf("Сумма: %.2f + %.2f = %.2f\n", a, b, sum)
	fmt.Printf("Разность: %.2f - %.2f = %.2f\n", a, b, diff)
}
