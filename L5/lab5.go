package main

import (
	"fmt"
	"math"
)

// Задача 1. Создать структуру Person и вывести информацию о человеке.
type Person struct {
	name string
	age  int
}

// Метод выводит информацию о человеке.
func (p Person) PrintInfo() {
	fmt.Printf("Имя: %s, возраст: %d\n", p.name, p.age)
}

// Задача 2. Реализовать метод birthday, увеличивающий возраст на 1 год.
func (p *Person) birthday() {
	p.age++
}

// Задача 3. Создать структуру Circle и вычислить площадь круга.
type Circle struct {
	radius float64
}

// Метод вычисляет площадь круга.
func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

// Задача 4. Создать интерфейс Shape и реализовать его для Rectangle и Circle.
type Shape interface {
	Area() float64
}

// Структура прямоугольника.
type Rectangle struct {
	width  float64
	height float64
}

// Метод вычисляет площадь прямоугольника.
func (r Rectangle) Area() float64 {
	return r.width * r.height
}

// Задача 5. Вывести площадь каждого объекта из среза Shape.
func printAreas(shapes []Shape) {
	for i, shape := range shapes {
		fmt.Printf("Фигура %d: площадь = %.2f\n", i+1, shape.Area())
	}
}

// Задача 6. Создать интерфейс Stringer и реализовать его для Book.
type Stringer interface {
	String() string
}

// Структура книги.
type Book struct {
	title  string
	author string
	year   int
}

// Метод возвращает информацию о книге в виде строки.
func (b Book) String() string {
	return fmt.Sprintf("\"%s\", автор: %s, год издания: %d",
		b.title, b.author, b.year)
}

func main() {
	// Задача 1
	fmt.Println("Задача 1. Информация о человеке")

	person := Person{name: "ЛЕКС", age: 20}
	person.PrintInfo()

	// Задача 2
	fmt.Println("\nЗадача 2. День рождения")

	person.birthday()
	fmt.Println("После дня рождения:")
	person.PrintInfo()

	// Задача 3
	fmt.Println("\nЗадача 3. Площадь круга")

	var radius float64
	fmt.Print("Введите радиус круга: ")

	if _, err := fmt.Scan(&radius); err != nil || radius <= 0 {
		fmt.Println("Ошибка: радиус должен быть положительным числом.")
	} else {
		circle := Circle{radius: radius}
		fmt.Printf("Площадь круга: %.2f\n", circle.Area())

		// Задача 4
		fmt.Println("\nЗадача 4. Интерфейс Shape")

		rectangle := Rectangle{width: 5, height: 3}

		fmt.Printf("Площадь прямоугольника: %.2f\n",
			rectangle.Area())
		fmt.Printf("Площадь круга: %.2f\n", circle.Area())

		// Задача 5
		fmt.Println("\nЗадача 5. Площади всех фигур")

		shapes := []Shape{circle, rectangle}
		printAreas(shapes)
	}

	// Задача 6
	fmt.Println("\nЗадача 6. Информация о книге")

	book := Book{
		title:  "Хоббит",
		author: "Какой-то токен",
		year:   1937,
	}

	var bookInfo Stringer = book
	fmt.Println(bookInfo.String())
}
