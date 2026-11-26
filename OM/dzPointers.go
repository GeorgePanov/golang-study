package main

import (
	"fmt"
	"strings"
	"time"
)

type Movie struct {
	Title  string
	Rating float64
}

// dzPointers демонстрирует работу с указателями, передачу значений в функции,
// создание указателей через new(), nil-указатели, ссылочные типы,
// вариативные функции, анонимные функции, замыкания и функции высшего порядка.
func dzPointers() {
	fmt.Println("=== & и * ===")
	movieId := 42
	ptr := &movieId

	fmt.Println("movieId =", movieId)
	fmt.Println("ptr =", ptr)         // Адрес в памяти
	fmt.Println("*ptr =", *ptr)       // 42 - значение по адресу
	fmt.Printf("Тип ptr = %T\n", ptr) // *int

	fmt.Println()
	fmt.Println()

	fmt.Println("=== Изменение через указатель ===")
	viewCount := 1000
	viewPtr := &viewCount
	*viewPtr = 5000
	fmt.Println(viewCount)

	fmt.Println()
	fmt.Println()

	fmt.Println("=== Изменение через указатель в функции ===")
	rating := 8.0
	tryChangeRating(rating)
	fmt.Println("После tryChangeRating", rating)

	changeRating(&rating, 11)
	fmt.Println("После changeRating", rating)

	fmt.Println()
	fmt.Println()

	fmt.Println("=== new() ===")

	numPtr := new(int) // *int, numPtr == 0
	*numPtr = 999
	fmt.Println(*numPtr)

	fmt.Println()
	fmt.Println()

	fmt.Println("=== nil указатель ===")
	var nilPtr *int
	fmt.Println("nilPtr == nil", nilPtr == nil)
	// _ = *nilPtr // panic
	if nilPtr != nil {
		fmt.Println(nilPtr)
	}

	fmt.Println()
	fmt.Println()

	fmt.Println("=== Опциональные значения ===")
	var userRating *float64
	fmt.Println("userRating не задан :", userRating)

	score := 8.7
	userRating = &score
	printUserRating("Алексей", userRating)
	printUserRating("Мария", nil)

	fmt.Println()
	fmt.Println()

	fmt.Println("=== Возврат указателя ===")

	// В Go это безопасно. GC не удалит
	newFilm := createMovie("Оппенгеймер", 8.5)
	fmt.Println(*newFilm)

	fmt.Println()
	fmt.Println()

	fmt.Println("=== Ссылочные типы ===")
	// слайсы, мапы, каналы - уже ссылочные
	films := []string{"A", "B", "C"}
	modifySlice(films)
	fmt.Println(films) // [ИЗМЕНЁН В C]

	scores := map[string]float64{"Дюна": 8.1}
	modifyMap(scores)
	fmt.Println(scores) // + Гладиатор
	// modifySlice изменяет первый элемент слайса.

	fmt.Println()
	fmt.Println()

	fmt.Println("=== Вариативные функции: базовый синтаксис ===")
	fmt.Printf("Средний: %.1f\n", averageRating(8.0, 9.2, 7.5))
	fmt.Printf("Одна оценка: %.1f\n", averageRating(9.0))
	fmt.Printf("Без оценок: %.1f\n", averageRating())

	fmt.Println("=== Внутри это слайс ===")

	showVariadicInfo(7.0, 8.5, 9.1, 6.3)
	userRatings := []float64{8.2, 7.8, 9.1, 8.5}
	// averageRating(userRatings) // ОШИБКА
	avg := averageRating(userRatings...) // Правильно - разворачиваем слайс
	fmt.Printf("Из слайса: 1%.1f\n", avg)

	fmt.Println()
	fmt.Println()

	fmt.Println("=== Анонимная функция (IIFE) ===")

	func() {
		fmt.Println("Привет из анонимной функции")
	}()

	func(title string) {
		fmt.Println("Показываем:", title)
	}("Гладиатор")

	fmt.Println("=== Сохранение в переменную ===")

	formatMovie := func(title string, year int) string {
		return fmt.Sprintf("'%s' (%d)", title, year)
	}
	fmt.Println(formatMovie("Матрица", 1999))

	formatMovie = func(title string, year int) string {
		return fmt.Sprintf("[%d] '%s'", year, title)
	}
	fmt.Println(formatMovie("Довод", 2020))

	fmt.Println()
	fmt.Println()

	fmt.Println("=== Замыкания ===")

	watchCount := 0
	watchMovie := func(title string) {
		watchCount++
		fmt.Printf("Просмотр #%d: %s\n", watchCount, title)
	}
	watchMovie("film1")
	watchMovie("film2")
	watchMovie("film3")
	fmt.Println(watchCount)

	fmt.Println()
	fmt.Println()

	fmt.Println("=== Генератор ID ===")

	newMovieID := makeIDGenerator("Movie")
	newUserID := makeIDGenerator("User")
	fmt.Println(newMovieID())
	fmt.Println(newMovieID())
	fmt.Println(newMovieID())
	fmt.Println(newMovieID())
	fmt.Println(newUserID())
	fmt.Println(newUserID())
	fmt.Println(newUserID())

	fmt.Println()
	fmt.Println()

	fmt.Println("=== Функция высшего порядка ===")

	applyDiscount := makeDiscountApplier(20)
	fmt.Println(applyDiscount(1000))

	titles := []string{"hello world", "Goodbye world"}
	fmt.Println("Caps:", makeUpperCaseTitle(titles, strings.ToUpper))

	benchMarkOperation(func() {
		time.Sleep(7 * time.Millisecond)
	})
}

// tryChangeRating принимает рейтинг по значению и изменяет только локальную копию.
// Исходная переменная вызывающей функции остаётся без изменений.
func tryChangeRating(r float64) {
	r = 10
}

// changeRating принимает указатель на рейтинг и изменяет исходное значение
// через разыменование указателя (*r).
func changeRating(r *float64, newRating float64) {
	*r = newRating
}

// printUserRating выводит имя пользователя и его рейтинг.
// Если указатель rating равен nil, сообщает, что пользователь ещё не оценил фильм.
func printUserRating(name string, rating *float64) {
	if rating != nil {
		fmt.Printf("%s: %.f\n", name, *rating)
	} else {
		fmt.Printf("%s: не оценил\n", name)
	}
}

// createMovie создаёт структуру Movie с переданным названием и рейтингом.
// Возвращает указатель на созданную структуру (*Movie).
func createMovie(movie string, rating float64) *Movie {
	m := Movie{Title: movie, Rating: rating}
	return &m
}

// modifySlice принимает слайс строк и изменяет его первый элемент.
// Изменение будет видно за пределами функции, поскольку слайс
// содержит ссылку на общий базовый массив.
func modifySlice(s []string) {
	if len(s) > 0 {
		s[0] = "ИЗМЕНЁН"
	}
}

// modifyMap добавляет в переданную map новый фильм «Гладиатор»
// с рейтингом 8.6. Изменение доступно за пределами функции.
func modifyMap(m map[string]float64) {
	m["Гладиатор"] = 8.6
}

// averageRating принимает произвольное количество оценок через variadic-параметр (...).
// Вычисляет и возвращает среднее арифметическое.
// Если оценок нет, возвращает 0.
func averageRating(ratings ...float64) float64 {
	if len(ratings) == 0 {
		return 0
	}
	sum := 0.0
	for _, r := range ratings {
		sum += r
	}
	return sum / float64(len(ratings))
}

// showVariadicInfo принимает произвольное количество оценок
// и выводит тип параметра, количество элементов и их содержимое.
// Внутри функции variadic-параметр представлен слайсом.
func showVariadicInfo(ratings ...float64) {
	fmt.Printf("Тип: %T, Длина: %d, Содержимое: %v\n", ratings, len(ratings), ratings)
}

// makeIDGenerator создаёт генератор уникальных ID с заданным префиксом.
// Возвращает функцию без аргументов, которая при каждом вызове
// увеличивает счётчик и формирует новый ID.
// Счётчик сохраняется благодаря замыканию (closure).
func makeIDGenerator(prefix string) func() string {
	counter := 0
	return func() string {
		counter++
		return fmt.Sprintf("%s-%d", prefix, counter)
	}
}

// makeDiscountApplier создаёт функцию применения скидки в процентах.
// Принимает размер скидки и возвращает функцию,
// которая принимает исходную цену и возвращает цену со скидкой.
// Использует замыкание для сохранения значения sale.
func makeDiscountApplier(sale int) func(float64) float64 {
	return func(number float64) float64 {
		return number * (1 - float64(sale)/100)
	}
}

// makeUpperCaseTitle принимает слайс названий и функцию-преобразователь.
// Применяет переданную функцию fn к каждому элементу
// и возвращает новый слайс с результатами.
// Демонстрирует передачу функции в качестве аргумента.
func makeUpperCaseTitle(titles []string, fn func(string) string) []string {
	result := make([]string, len(titles))
	for i, v := range titles {
		result[i] = fn(v)
	}

	return result
}

// benchMarkOperation измеряет время выполнения переданной функции.
// Принимает функцию без аргументов и возвращаемого значения,
// запускает её и выводит продолжительность выполнения.
func benchMarkOperation(fn func()) {
	start := time.Now()
	fn()
	fmt.Println("С начала выполнения benchMarkOperation прошло", time.Since(start))
}
