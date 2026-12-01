package main

import "fmt"

// task1 определяет, является ли введенное пользователем число четным или нечетным.
func task1() {
	var number int

	fmt.Print("Введите число для определения четности: ")

	if _, err := fmt.Scan(&number); err != nil {
		fmt.Println("Ошибка: введено не число")
		return
	}

	if number%2 == 0 {
		fmt.Println("Число четное")
	} else {
		fmt.Println("Число нечетное")
	}
}

// task2 принимает число и возвращает "Positive", "Negative" или "Zero".
func task2(number int) string {
	if number > 0 {
		return "Positive"
	} else if number < 0 {
		return "Negative"
	}

	return "Zero"
}

// task3 выводит все числа от 1 до 10 с помощью цикла for.
func task3() {
	for i := 1; i <= 10; i++ {
		fmt.Println(i)
	}
}

// task4 принимает строку и возвращает ее длину.
func task4(str string) int {
	return len(str)
}

// Rectangle представляет прямоугольник.
type Rectangle struct {
	Width  float64
	Height float64
}

// Area вычисляет площадь прямоугольника.
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// task5 создает прямоугольник и вычисляет его площадь.
func task5() {
	var width, height float64

	fmt.Print("Введите ширину: ")
	if _, err := fmt.Scan(&width); err != nil {
		fmt.Println("Ошибка: введено некорректное значение")
		return
	}

	fmt.Print("Введите высоту: ")
	if _, err := fmt.Scan(&height); err != nil {
		fmt.Println("Ошибка: введено некорректное значение")
		return
	}

	if width < 0 || height < 0 {
		fmt.Println("Ошибка: размеры не могут быть отрицательными")
		return
	}

	rectangle := Rectangle{
		Width:  width,
		Height: height,
	}

	fmt.Println("Площадь:", rectangle.Area())
}

// task6 принимает два целых числа и возвращает их среднее значение.
func task6(a, b int) float64 {
	return float64(a+b) / 2
}

func main() {
	fmt.Println("\nЗадача 1 ")
	task1()

	fmt.Println("\nЗадача 2 ")
	var number int
	fmt.Print("Введите число: ")

	if _, err := fmt.Scan(&number); err != nil {
		fmt.Println("Ошибка: введено не число")
	} else {
		fmt.Println("Результат:", task2(number))
	}

	fmt.Println("\nЗадача 3 ")
	task3()

	fmt.Println("\nЗадача 4 ")
	var str string
	fmt.Print("Введите строку: ")

	if _, err := fmt.Scan(&str); err != nil {
		fmt.Println("Ошибка: строка не введена")
	} else {
		fmt.Println("Длина строки:", task4(str))
	}

	fmt.Println("\nЗадача 5 ")
	task5()

	fmt.Println("\nЗадача 6 ")
	var a, b int

	fmt.Print("Введите первое число: ")
	if _, err := fmt.Scan(&a); err != nil {
		fmt.Println("Ошибка: введено не число")
		return
	}

	fmt.Print("Введите второе число: ")
	if _, err := fmt.Scan(&b); err != nil {
		fmt.Println("Ошибка: введено не число")
		return
	}

	fmt.Println("Среднее значение:", task6(a, b))
}
