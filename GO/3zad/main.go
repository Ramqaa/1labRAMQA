package main

import "fmt"

func main() {
	// Краткое объявление переменных разных типов
	integerVar := 42            // Целое число
	floatVar := 3.14159         // Вещественное число
	stringVar := "Привет, мир!" // Строка
	booleanVar := true          // Логическое значение

	// Вывод значений переменных
	fmt.Printf("Переменная целого типа: %d\n", integerVar)
	fmt.Printf("Переменная вещественного типа: %.2f\n", floatVar)
	fmt.Printf("Строковая переменная: %s\n", stringVar)
	fmt.Printf("Логическая переменная: %v\n", booleanVar)
}
