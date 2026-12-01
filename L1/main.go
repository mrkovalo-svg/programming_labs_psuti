package main

import (
	"fmt"
	"time"
)

func calculate(a, b float64) (float64, float64) {
	return a + b, a - b
}

func main() {
	// Задание 1. Текущие дата и время
	fmt.Println("Задание 1")
	fmt.Println("Дата и время:", time.Now().Format("02.01.2006 15:04:05"))

	// Задание 2. Переменные разных типов
	fmt.Println("\nЗадание 2")
	var age int = 20
	var height float64 = 1.75
	var name string = "Тудудуду"
	var isStudent bool = true

	fmt.Println("Возраст:", age)
	fmt.Println("Рост:", height)
	fmt.Println("Имя:", name)
	fmt.Println("Студент:", isStudent)

	// Задание 3. Краткая форма объявления переменных
	fmt.Println("\nЗадание 3")
	city := "Самара"
	temperature := 18.5
	isSunny := false

	fmt.Println("Город:", city)
	fmt.Println("Температура:", temperature)
	fmt.Println("Солнечно:", isSunny)

	// Задание 4. Арифметические операции с целыми числами
	fmt.Println("\nЗадание 4")
	a := 17
	b := 5

	fmt.Println("Первое число:", a)
	fmt.Println("Второе число:", b)
	fmt.Println("Сложение:", a+b)
	fmt.Println("Вычитание:", a-b)
	fmt.Println("Умножение:", a*b)
	fmt.Println("Деление:", float64(a)/float64(b))
	fmt.Println("Остаток от деления:", a%b)

	// Задание 5. Сумма и разность чисел с плавающей запятой
	fmt.Println("\nЗадание 5")
	x := 12.5
	y := 4.2
	sum, difference := calculate(x, y)

	fmt.Println("Сумма:", sum)
	fmt.Println("Разность:", difference)

	// Задание 6. Среднее значение трех чисел
	fmt.Println("\nЗадание 6")
	first := 10.0
	second := 15.0
	third := 20.0
	average := (first + second + third) / 3

	fmt.Println("Числа:", first, second, third)
	fmt.Println("Среднее значение:", average)
}
