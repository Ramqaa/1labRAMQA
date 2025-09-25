package main

import "fmt"

func main() {
	// Переменная целого числа
	var integerVar int = 42

	// Переменная вещественного числа
	var floatVar float64 = 3.14159

	// Строковая переменная
	var stringVar string = "Привет, мир!"

	// Булевская переменная
	var booleanVar bool = true

	// Вывод значений всех переменных
	fmt.Printf("Переменная целого типа: %d\n", integerVar)
	fmt.Printf("Переменная вещественного типа: %.2f\n", floatVar)
	fmt.Printf("Строковая переменная: %s\n", stringVar)
	fmt.Printf("Логическая переменная: %v\n", booleanVar)
}
