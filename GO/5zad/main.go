package main

import "fmt"

func main() {
	// Определение двух целых чисел
	num1 := 10
	num2 := 3

	// Арифметические операции
	sum := num1 + num2        // Сумма
	difference := num1 - num2 // Разность
	product := num1 * num2    // Произведение
	quotient := num1 / num2   // Частное (целочисленное деление)
	remainder := num1 % num2  // Остаток от деления

	// Вывод результатов
	fmt.Printf("Сумма: %d + %d = %d\n", num1, num2, sum)
	fmt.Printf("Разность: %d - %d = %d\n", num1, num2, difference)
	fmt.Printf("Произведение: %d * %d = %d\n", num1, num2, product)
	fmt.Printf("Частное: %d / %d = %d\n", num1, num2, quotient)
	fmt.Printf("Остаток от деления: %d %% %d = %d\n", num1, num2, remainder)
}
