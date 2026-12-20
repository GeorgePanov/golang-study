package patterns

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

/**
1. Обработка изображений через Worker Pool
Лёгкая
Есть список изображений:
images := []string{
    "photo1.jpg",
    "photo2.jpg",
    "photo3.jpg",
    "photo4.jpg",
    "photo5.jpg",
    "photo6.jpg",
    "photo7.jpg",
    "photo8.jpg",
}


Нужно реализовать Worker Pool.

Условия:
- Создай 3 воркера.
- Каждый воркер получает изображение из канала jobs.
- Обработка изображения занимает случайное время от 1 до 3 секунд.
- После обработки воркер отправляет результат в канал results.
- Результат должен содержать имя файла и его размер (случайное число от 100 до 1000 КБ).
- После завершения всех воркеров закрой results.
- В main выведи все результаты.
Цель: научиться правильно запускать воркеры и закрывать каналы.
*/

type result struct {
	fileName string
	fileSize int
}

func worker(jobsChan <-chan string, resultChan chan<- result) {
	for job := range jobsChan {
		time.Sleep(time.Duration(rand.IntN(3)+1) * time.Second)
		resultChan <- result{
			fileName: job,
			fileSize: rand.IntN(901) + 100,
		}
	}
}

func workerPool(jobs []string, workers int) <-chan result {
	var wg sync.WaitGroup

	jobsChan := make(chan string)
	resultChan := make(chan result)

	// Запускаем горутины
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker(jobsChan, resultChan)
		}()
	}

	// Записываем в канал
	go func() {
		defer close(jobsChan)

		for _, job := range jobs {
			jobsChan <- job
		}
	}()

	// Закрываем канал
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	return resultChan
}

func task1() {
	images := []string{
		"photo1.jpg",
		"photo2.jpg",
		"photo3.jpg",
		"photo4.jpg",
		"photo5.jpg",
		"photo6.jpg",
		"photo7.jpg",
		"photo8.jpg",
	}

	for result := range workerPool(images, 3) {
		fmt.Printf("Файл %s с размером %d\n", result.fileName, result.fileSize)
	}
}
