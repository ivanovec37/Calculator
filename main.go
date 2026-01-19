package main // Первый небольшой проект на языке Go

import (
	"fmt"
)
// Функция сложения
func add(a, b float64) float64 {
	return a + b
}
//Функция вычитания
func subtract(a, b float64) float64 {
	return a - b
}
// фенкция умножения
func multiply(a, b float64) float64 {
	return a * b
}
//Проверка деления на 0
func divide(a, b float64) float64 {
	if b == 0 {
		fmt.Println("Ошибка: деление на ноль!")
		return 0
	}
	return a / b
}
//Функция для работы с пользователем
func getInput() (float64, float64, string) {
	var a, b float64
	var operator string

	fmt.Print("Введите первое число: ")
	fmt.Scanln(&a)

	fmt.Print("Введите второе число: ")
	fmt.Scanln(&b)

	fmt.Print("Введите оператор (+, -, *, /): ")
	fmt.Scanln(&operator)

	return a, b, operator
}

func main() {
	a, b, operator := getInput()

	var result float64

	switch operator {
	case "+":
		result = add(a, b)
	case "-":
		result = subtract(a, b)
	case "*":
		result = multiply(a, b)
	case "/":
		result = divide(a, b)
	default:
		fmt.Println("Неизвестный оператор")
		return
	}

	fmt.Printf("Результат: %.2f\n", result)
}
