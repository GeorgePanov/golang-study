package main

import "fmt"

func generateSchedule() {
	times := []string{"10:00", "13:00", "16:00", "19:00"}
	films := []string{"Дюна", "Матрица", "Начало", "Интерстеллар"}
	hallsCount := 3

	fmt.Println("=== РАСПИСАНИЕ КИНОТЕАТРА GoFlix ===")

	for hall := 1; hall <= hallsCount; hall++ {
		fmt.Printf("Зал №%d\n", hall)

		for i, time := range times {
			filmIndex := (i + hall - 1) % len(films)
			fmt.Printf("%s : %s\n", time, films[filmIndex])
		}
		fmt.Println()
	}

	fmt.Println("=== ПОИСК ФИЛЬМА ===")

	targetFilm := "Начало"

	for hall := 1; hall <= hallsCount; hall++ {
		for i, time := range times {
			filmIndex := (i - 1 + hall) % len(films)

			if targetFilm == films[filmIndex] {
				fmt.Printf("Найдено! Фильм \"%s\" идет в Зале %d в %s\n", targetFilm, hall, time)
				break
			}
		}
	}

	fmt.Println("\n=== БОНУС: ПОДСЧЕТ СИМВОЛОВ (РУН) ===")

	for _, film := range films {
		charCount := 0

		for range film {
			charCount++
		}

		fmt.Printf("Фильм: %-15s | Количество символов (рун): %d\n", film, charCount)
	}
}

func dz6() {
	generateSchedule()
}
