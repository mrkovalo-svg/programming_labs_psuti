package main

import (
	"fmt"

	"lab_repo/L3/mathutils"
	"lab_repo/L3/stringutils"
)

// task1 вычисляет факториал числа.
func task1(number int) int {
	return mathutils.Factorial(number)
}

// task2 принимает число и выводит его факториал.
func task2() {
	var number int

	fmt.Print("Введите число: ")

	if _, err := fmt.Scan(&number); err != nil {
		fmt.Println("Ошибка: введено не число")
		return
	}

	if number < 0 {
		fmt.Println("Ошибка: число не может быть отрицательным")
		return
	}

	fmt.Println("Факториал:", task1(number))
}

// task3 переворачивает строку с помощью пакета stringutils.
func task3(str string) string {
	return stringutils.Reverse(str)
}

// task4 создает массив из 5 целых чисел и выводит его.
func task4() {
	numbers := [5]int{10, 20, 30, 40, 50}

	fmt.Println("Массив:", numbers)
}

// task5 создает срез и выполняет добавление и удаление элементов.
func task5() {
	numbers := [5]int{10, 20, 30, 40, 50}
	slice := numbers[:]

	fmt.Println("Исходный срез:", slice)

	slice = append(slice, 60)
	fmt.Println("После добавления:", slice)

	slice = append(slice[:2], slice[3:]...)
	fmt.Println("После удаления:", slice)
}

// task6 находит самую длинную строку в срезе.
func task6() {
	words := []string{"Go", "Python", "JavaScript", "C++", "Java"}

	longest := words[0]

	for _, word := range words {
		if len(word) > len(longest) {
			longest = word
		}
	}

	fmt.Println("Строки:", words)
	fmt.Println("Самая длинная строка:", longest)
}

func main() {
	fmt.Println("\nЗадача 1")
	fmt.Println("Факториал числа 5:", task1(5))

	fmt.Println("\nЗадача 2")
	task2()

	fmt.Println("\nЗадача 3")
	var str string

	fmt.Print("Введите строку: ")

	if _, err := fmt.Scan(&str); err != nil {
		fmt.Println("Ошибка: строка не введена")
	} else {
		fmt.Println("Перевернутая строка:", task3(str))
	}

	fmt.Println("\nЗадача 4")
	task4()

	fmt.Println("\nЗадача 5")
	task5()

	fmt.Println("\nЗадача 6")
	task6()
}
