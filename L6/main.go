package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"sync"
	"time"
)

// Задача 1. Параллельный запуск трех функций.

func factorial(n int) {
	result := 1

	for i := 1; i <= n; i++ {
		result *= i
	}

	time.Sleep(500 * time.Millisecond)
	fmt.Println("Факториал:", result)
}

func randomNumbers() {
	for i := 0; i < 5; i++ {
		fmt.Println("Случайное число:", rand.Intn(100))
		time.Sleep(200 * time.Millisecond)
	}
}

func sumSeries(n int) {
	sum := 0

	for i := 1; i <= n; i++ {
		sum += i
	}

	time.Sleep(300 * time.Millisecond)
	fmt.Println("Сумма ряда:", sum)
}

func task1() {
	fmt.Println("\nЗадача 1. Горутины")

	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		factorial(5)
	}()

	go func() {
		defer wg.Done()
		randomNumbers()
	}()

	go func() {
		defer wg.Done()
		sumSeries(100)
	}()

	wg.Wait()
	fmt.Println("Все три функции завершены")
}

// Задача 2. Передача чисел через канал.

func fibonacci(ch chan int) {
	a, b := 0, 1

	for i := 0; i < 10; i++ {
		ch <- a
		a, b = b, a+b
	}

	close(ch)
}

func task2() {
	fmt.Println("\nЗадача 2. Каналы")

	ch := make(chan int)

	go fibonacci(ch)

	for number := range ch {
		fmt.Println("Число Фибоначчи:", number)
	}

	fmt.Println("Канал закрыт. Числа получены")
}

// Задача 3. Использование select.

func generateRandom(numbers chan int, parity chan string) {
	for i := 0; i < 5; i++ {
		number := rand.Intn(100)

		numbers <- number

		if number%2 == 0 {
			parity <- fmt.Sprintf("%d — четное", number)
		} else {
			parity <- fmt.Sprintf("%d — нечетное", number)
		}

		time.Sleep(200 * time.Millisecond)
	}

	close(numbers)
	close(parity)
}

func checkParity(numbers chan int, parity chan string) {
	for number := range numbers {
		if number%2 == 0 {
			parity <- fmt.Sprintf("%d — четное", number)
		} else {
			parity <- fmt.Sprintf("%d — нечетное", number)
		}
	}

	close(parity)
}

func task3() {
	fmt.Println("\nЗадача 3. Select")

	numbers := make(chan int)
	parity := make(chan string)

	go generateRandom(numbers, parity)

	numbersOpen := true
	parityOpen := true

	for numbersOpen || parityOpen {
		select {
		case number, ok := <-numbers:
			if !ok {
				numbersOpen = false
			} else {
				fmt.Println("Получено число:", number)
			}

		case message, ok := <-parity:
			if !ok {
				parityOpen = false
			} else {
				fmt.Println("Результат:", message)
			}
		}
	}
}

// Задача 4. Синхронизация счетчика мьютексом.

func countNumbers(useMutex bool) int {
	counter := 0
	var mutex sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < 10000; j++ {
				if useMutex {
					mutex.Lock()
				}

				counter++

				if useMutex {
					mutex.Unlock()
				}
			}
		}()
	}

	wg.Wait()
	return counter
}

func task4() {
	fmt.Println("\nЗадача 4. Мьютексы")

	fmt.Println("Счетчик без мьютекса:", countNumbers(false))
	fmt.Println("Счетчик с мьютексом:", countNumbers(true))
	fmt.Println("Правильный результат: 50000")
}

// Задача 5. Многопоточный калькулятор.

type Request struct {
	a, b   float64
	op     string
	result chan string
}

func calculate(request Request) {
	var result float64

	switch request.op {
	case "+":
		result = request.a + request.b
	case "-":
		result = request.a - request.b
	case "*":
		result = request.a * request.b
	case "/":
		if request.b == 0 {
			request.result <- "Ошибка: деление на ноль"
			return
		}
		result = request.a / request.b
	default:
		request.result <- "Ошибка: неизвестная операция"
		return
	}

	request.result <- fmt.Sprintf("%.2f %s %.2f = %.2f",
		request.a, request.op, request.b, result)
}

func task5() {
	fmt.Println("\nЗадача 5. Многопоточный калькулятор")

	requests := make(chan Request)
	var wg sync.WaitGroup

	// Запускаем трех работников-калькуляторов.
	for i := 0; i < 3; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for request := range requests {
				calculate(request)
			}
		}()
	}

	// Отправляем запросы работникам.
	operations := []struct {
		a, b float64
		op   string
	}{
		{10, 5, "+"},
		{10, 5, "-"},
		{10, 5, "*"},
		{10, 0, "/"},
		{20, 4, "/"},
	}

	results := make([]chan string, len(operations))

	for i, operation := range operations {
		results[i] = make(chan string, 1)

		requests <- Request{
			a:      operation.a,
			b:      operation.b,
			op:     operation.op,
			result: results[i],
		}
	}

	close(requests)

	// Получаем ответы на все запросы.
	for _, result := range results {
		fmt.Println(<-result)
	}

	wg.Wait()
}

// Задача 6. Пул воркеров для реверсирования строк.

type Job struct {
	number int
	text   string
}

type Result struct {
	number int
	text   string
}

func reverseString(s string) string {
	runes := []rune(s)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

func worker(jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		results <- Result{
			number: job.number,
			text:   reverseString(job.text),
		}
	}
}

func task6() {
	fmt.Println("\nЗадача 6. Пул воркеров")

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите путь к текстовому файлу: ")
	filename, _ := reader.ReadString('\n')
	filename = strings.TrimSpace(filename)

	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Не удалось открыть файл:", err)
		return
	}
	defer file.Close()

	fmt.Print("Введите количество воркеров: ")

	var workerCount int
	_, err = fmt.Scan(&workerCount)

	if err != nil || workerCount < 1 {
		fmt.Println("Количество воркеров должно быть положительным числом")
		return
	}

	jobs := make(chan Job)
	results := make(chan Result)

	var wg sync.WaitGroup

	// Запускаем заданное количество воркеров.
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go worker(jobs, results, &wg)
	}

	// Отдельная горутина собирает результаты.
	go func() {
		wg.Wait()
		close(results)
	}()

	// Читаем файл и отправляем строки на обработку.
	go func() {
		scanner := bufio.NewScanner(file)
		lineNumber := 1

		for scanner.Scan() {
			jobs <- Job{
				number: lineNumber,
				text:   scanner.Text(),
			}
			lineNumber++
		}

		if err := scanner.Err(); err != nil {
			fmt.Println("Ошибка чтения файла:", err)
		}

		close(jobs)
	}()

	// Выводим результаты обработки.
	for result := range results {
		fmt.Printf("Строка %d: %s\n", result.number, result.text)
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	task1()
	task2()
	task3()
	task4()
	task5()
	task6()
}
