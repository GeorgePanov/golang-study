package sprint2

import (
	"fmt"
	"sync"
	"time"
)

// ГОРУТИНЫ (Goroutines)
//
// Горутина — это легковесный поток выполнения в Go.
// Позволяет запускать функции асинхронно, независимо от основного кода.
//
// Запуск горутины: go function()
//
// main() тоже является горутиной.
// Когда main() завершается, программа завершает все остальные горутины.

// Обычная функция
func say(id int, phrase string) {
	fmt.Printf("Worker #%d: %s\n", id, phrase)
}

// 1. Запуск горутин
func Goroutine() {
	go say(1, "Hello")
	go say(2, "World")

	// Без ожидания main может завершиться раньше горутин.
	time.Sleep(time.Second)
}

// 2. WaitGroup — ожидание завершения горутин
//
// Add(n)  — увеличивает счетчик на n.
// Done()  — уменьшает счетчик на 1.
// Wait()  — ждет, пока счетчик станет равен 0.
//
// Используем defer wg.Done(), чтобы гарантировать уменьшение счетчика.

func WaitGroupExample() {
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		say(1, "Hello")
	}()

	go func() {
		defer wg.Done()
		say(2, "World")
	}()

	wg.Wait()
}

// 3. Каналы (Channels)
//
// Канал — способ обмена данными и синхронизации между горутинами.
//
// Создание: make(chan тип)
//
// Отправка: channel <- value
// Получение: value := <-channel

func ChannelExample() {
	messages := make(chan string)

	go func() {
		messages <- "Hello from goroutine"
	}()

	msg := <-messages
	fmt.Println(msg)
}

// 4. Не буферизированный канал
//
// make(chan int)
//
// Отправитель блокируется, пока получатель не примет значение.
// Получатель блокируется, пока отправитель не передаст значение.
//
// Каналы позволяют не только передавать данные,
// но и синхронизировать выполнение горутин.

// 5. Буферизированный канал
//
// make(chan int, 3)
//
// Может хранить до 3 значений без немедленного получения.
// Отправка блокируется, когда буфер заполнен.
// Получение блокируется, когда буфер пуст.

func BufferedChannelExample() {
	ch := make(chan int, 2)

	ch <- 10
	ch <- 20

	fmt.Println(<-ch) // 10
	fmt.Println(<-ch) // 20
}
