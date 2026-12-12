package main

import (
	"fmt"
)

func dz9() {
	/**
	Создание мапы

	m1 := map[string]int{"Go": 1, "Python": 2} // с данными
	m2 := make(map[string]int)                 // пустая
	var m3 map[string]int                      // nil, опасно
	*/

	fmt.Println("===Задание №1===")
	// Задание №1
	s := "Hello world!"
	result := countChars(s)
	for one, two := range result {
		fmt.Printf("%c: %d\n", one, two)
	}

	// Задание №2
	fmt.Println()
	fmt.Println("===Задание №2===")
	nums := []int{1, 2, 3, 4, 5, 6}
	fmt.Println(hasDuplicates(nums))

	// Задание №3
	fmt.Println()
	fmt.Println("===Задание №3===")

	catalog := map[string]float64{
		"Дюна":         8.5,
		"Матрица":      8.7,
		"Начало":       8.8,
		"Интерстеллар": 8.6,
		"Трансформеры": 6.6,
		"Мумия":        7.1,
		"Послезавтра":  6.5,
		"2012":         5.8,
	}

	fmt.Println(addFilm(catalog, "Дюна", 1.1))
	fmt.Println(addFilm(catalog, "Тест", 1.1))
	fmt.Println()

	fmt.Println(topFilms(catalog, 1.1))
	fmt.Println(topFilms(catalog, 8.1))
	fmt.Println()

	fmt.Printf("Средний рейтинг: %.2f\n", avgRating(catalog))
}

func countChars(s string) map[rune]int {
	result := map[rune]int{}
	for _, char := range s {
		result[char]++
	}
	return result
}

func hasDuplicates(nums []int) bool {
	seen := make(map[int]bool, len(nums))
	for _, num := range nums {
		if seen[num] {
			return true
		}
		seen[num] = true
	}
	return false
}

func addFilm(catalog map[string]float64, title string, rating float64) map[string]float64 {
	if _, ok := catalog[title]; ok {
		return catalog
	}
	catalog[title] = rating
	return catalog
}

func topFilms(catalog map[string]float64, lowRating float64) []string {
	result := make([]string, 0, len(catalog))
	for filmTitle, rating := range catalog {
		if rating > lowRating {
			result = append(result, filmTitle)
		}
	}
	return result
}

func avgRating(catalog map[string]float64) float64 {
	if len(catalog) == 0 {
		return 0
	}

	var totalSumRating float64
	for _, rating := range catalog {
		totalSumRating += rating
	}
	return totalSumRating / float64(len(catalog))
}
