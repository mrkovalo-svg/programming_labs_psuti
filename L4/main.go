
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Задача 1. Создать карту людей с возрастами, добавить человека и вывести записи.
	fmt.Println("Задача 1")

	people := map[string]int{
		"Алексей": 20,
		"Мария":   22,
		"Иван":    19,
	}

	fmt.Print("Введите имя нового человека: ")
	name := readString(reader)

	fmt.Print("Введите возраст: ")
	age := readInt(reader)

	people[name] = age

	fmt.Println("Люди в карте:")
	for name, age := range people {
		fmt.Printf("%s: %d лет\n", name, age)
	}

	fmt.Println()

	// Задача 2. Найти средний возраст людей в карте.
	fmt.Println("Задача 2")

	average := averageAge(people)
	fmt.Printf("Средний возраст: %.2f\n", average)

	fmt.Println()

	// Задача 3. Удалить человека из карты по имени.
	fmt.Println("Задача 3")

	fmt.Print("Введите имя для удаления: ")
	name = readString(reader)

	if _, exists := people[name]; exists {
		delete(people, name)
		fmt.Println("Человек удалён.")
	} else {
		fmt.Println("Такого человека нет в карте.")
	}

	fmt.Println("Текущие записи:")
	for name, age := range people {
		fmt.Printf("%s: %d лет\n", name, age)
	}

	fmt.Println()

	// Задача 4. Считать строку и вывести её в верхнем регистре.
	fmt.Println("Задача 4")

	fmt.Print("Введите строку: ")
	text := readString(reader)

	fmt.Println("Верхний регистр:", strings.ToUpper(text))

	fmt.Println()

	// Задача 5. Считать несколько чисел и найти их сумму.
	fmt.Println("Задача 5")

	fmt.Print("Введите количество чисел: ")
	count := readInt(reader)

	if count <= 0 {
		fmt.Println("Количество должно быть больше нуля.")
	} else {
		sum := 0

		for i := 0; i < count; i++ {
			fmt.Printf("Введите число %d: ", i+1)
			number := readInt(reader)
			sum += number
		}

		fmt.Println("Сумма:", sum)
	}

	fmt.Println()

	// Задача 6. Считать массив целых чисел и вывести его в обратном порядке.
	fmt.Println("Задача 6")

	fmt.Print("Введите количество чисел: ")
	count = readInt(reader)

	if count <= 0 {
		fmt.Println("Количество должно быть больше нуля.")
	} else {
		numbers := make([]int, count)

		for i := 0; i < count; i++ {
			fmt.Printf("Введите число %d: ", i+1)
			numbers[i] = readInt(reader)
		}

		fmt.Print("В обратном порядке: ")

		for i := len(numbers) - 1; i >= 0; i-- {
			fmt.Printf("%d ", numbers[i])
		}

		fmt.Println()
	}
}

// averageAge возвращает средний возраст людей в карте.
func averageAge(people map[string]int) float64 {
	if len(people) == 0 {
		return 0
	}

	sum := 0

	for _, age := range people {
		sum += age
	}

	return float64(sum) / float64(len(people))
}

// readString считывает строку.
func readString(reader *bufio.Reader) string {
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

// readInt считывает целое число и повторяет ввод при ошибке.
func readInt(reader *bufio.Reader) int {
	for {
		text := readString(reader)

		number, err := strconv.Atoi(text)

		if err == nil {
			return number
		}

		fmt.Print("Ошибка. Введите целое число: ")
	}
}