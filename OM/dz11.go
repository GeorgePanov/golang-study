package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

func dz11() {
	fmt.Println("=== Пример demoBasicDefer ===")
	demoBasicDefer()

	fmt.Println("\n\n=== defer с аргументами ===")
	demoDeferArguments()

	fmt.Println("\n\n=== defer если нужно вывести значение итоговое ===")
	demoDeferClosure()

	fmt.Println("\n\n=== Паттерн: открыл ресурс -> defer close ===")
	writeToTempFile()

	fmt.Println("\n\n=== defer для изменения времени ===")
	loadMovieCatalog()

	fmt.Println("\n\n=== panic и defer ===")
	demoPanicFlow()

	fmt.Println("\n\n=== recover как защитная оболочка ===")
	result := safeExecute("request-42", func() {
		fmt.Println(" загружаем рекомендации…")
		panic("кэш рекомендаций повреждён")
	})
	fmt.Println("Результат:", result)
	fmt.Println("Программа продолжает работу")

	fmt.Println("\n\n=== recover на границе обработчика ===")

	for _, v := range []string{"Матрица", ""} {
		if err := handleRequest(v); err != nil {
			fmt.Println("Ошибка", err)
		}
	}
	fmt.Println("Сервер продолжает работать")
}

func demoBasicDefer() {
	fmt.Println("Начало")
	defer fmt.Println("[defer] Конец")
	fmt.Println("Продолжаем")
}

func demoDeferArguments() {
	filmID := 100
	defer fmt.Println("[defer] filmID", filmID)

	filmID = 200
	fmt.Println("filmID", filmID)
}

func demoDeferClosure() {
	viewCount := 500
	defer func() {
		fmt.Println("[defer] viewCount", viewCount)
	}()

	viewCount = 999
	fmt.Println("viewCount", viewCount)
}

func writeToTempFile() {
	file, err := os.CreateTemp("", "goflix_catalog.txt")

	if err != nil {
		fmt.Println("Ошибка создания файла", err)
		return
	}

	defer os.Remove(file.Name())

	defer func() {
		if err := file.Close(); err != nil {
			fmt.Println("Ошибка закрытия файла", err)
			return
		}
		fmt.Println("Файл закрыт")
	}()

	fmt.Println("Файл создан")

	if _, err := file.WriteString("GoFlix catalog data"); err != nil {
		fmt.Println("Ошибка записи в файл", err)
		return
	}

	fmt.Println("Данные записаны")
}

func loadMovieCatalog() {
	defer func(start time.Time, name string) {
		fmt.Printf("%s: %v\n", name, time.Since(start).Round(time.Millisecond))

	}(time.Now(), "Время")

	time.Sleep(3 * time.Second)
	fmt.Println("Каталог загружен")
}

func demoPanicFlow() {
	defer func() {
		if r := recover(); r != nil {
			defer fmt.Println("[recover] паника перехвачена")
		}
	}()

	defer fmt.Println("[defer demoPanicFlow] освобождаем контекст запроса")

	startEpisodePlayback()

	fmt.Println("Это не выведется")
}

func startEpisodePlayback() {
	defer fmt.Println("[defer startEpisodePlayback] закрытие буфера")
	fmt.Println("Старт воспроизведения")
	panic("битый эпизод файла")
}

func safeExecute(name string, fn func()) (result string) {
	defer func() {
		if r := recover(); r != nil {
			result = fmt.Sprintf("Сработал recover: %v", r)
		}
	}()

	fn()
	return fmt.Sprintf("Функция выполнилась")
}

func handleRequest(movieTitle string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("внутренняя ошибка обработчика: %v", r)
		}
	}()

	if movieTitle == "" {
		panic("movieTitle пустой после валидации")
	}

	fmt.Printf("Запрос обработан: %q\n", movieTitle)
	return nil
}

type Movie2 struct {
	Name string `json:"name"`
	Year string `json:"year"`
}

func loadCatalog(files []string) (movie []Movie2, err error) {
	defer func(start time.Time) {
		fmt.Printf("Время выполнения функции: %v\n", time.Since(start).Milliseconds())
	}(time.Now())

	var all []Movie2
	for _, path := range files {
		movies, err := loadFile(path)
		if err != nil {
			return nil, err
		}
		all = append(all, movies...)
	}

	return all, nil
}

func loadFile(path string) (movies []Movie2, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("load %s; panic %w", path, r)
		}
	}()

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s; panic %w", path, err)
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(movies); err != nil {
		return nil, fmt.Errorf("decode %s; panic %w", path, err)
	}

	return movies, nil
}
