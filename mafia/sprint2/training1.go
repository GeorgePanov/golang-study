package sprint2

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

/**
1. Запуск горутины
Напиши функцию printNumbers(), которая выводит числа от 1 до 5 с задержкой 500 мс между числами.

В main():
- Запусти функцию через go.
- Дождись завершения горутины.
- После завершения выведи "Done!".
Условия:
- Используй sync.WaitGroup.
- Не используй time.Sleep() для ожидания завершения горутины.
*/

func trainingGoroutines() {
	var wg sync.WaitGroup

	wg.Add(1)
	go printNumbers(&wg)
	wg.Wait()

	fmt.Println("Done")
}

func printNumbers(wg *sync.WaitGroup) {
	defer wg.Done()

	nums := []int{1, 2, 3, 4, 5}

	for _, num := range nums {
		time.Sleep(500 * time.Millisecond)
		fmt.Println(num)
	}

}

/**
2. Две горутины
Создай две функции:
- printEven() — выводит четные числа от 1 до 10.
- printOdd() — выводит нечетные числа от 1 до 10.
Запусти обе функции одновременно.

Условия:
- Используй две горутины.
- Используй один WaitGroup.
- Обе функции должны завершиться до окончания программы.
*/

func printEven(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			fmt.Println(i)
		}
	}
}

func printOdd(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= 10; i++ {
		if i%2 != 0 {
			fmt.Println(i)
		}
	}
}

func task2() {
	var wg sync.WaitGroup

	start := time.Now()
	wg.Add(2)
	go printEven(&wg)
	go printOdd(&wg)

	wg.Wait()

	fmt.Println(time.Since(start))
}

/**
3. Передача данных через канал
Создай канал chan int.

Одна горутина должна отправить в него числа от 1 до 5.

Главная горутина должна:
- Получить все числа.
- Вывести их.
- Вычислить сумму полученных чисел.
Ожидаемый результат:
*/

func task3() {
	var wg sync.WaitGroup
	ch := make(chan int)
	result := 0

	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			ch <- i
		}
		close(ch)
	}()

	go func() {
		defer wg.Done()
		for num := range ch {
			result += num
			fmt.Println(num)
		}
	}()

	wg.Wait()

	fmt.Println(result)
}

/**
4. Закрытие канала
Напиши функцию generateNumbers(), которая отправляет числа от 1 до 10 в канал.

После отправки всех чисел канал должен закрываться.

В main():
- Получи все числа через range.
- Выведи каждое число.
Условия:
- Канал закрывает отправитель.
- Не используй бесконечный цикл for {}.
*/

func task4() {
	ch := make(chan int)
	go generateNumbers(ch)

	for num := range ch {
		fmt.Println(num)
	}
}

func generateNumbers(ch chan int) {
	for i := 1; i <= 10; i++ {
		ch <- i
	}
	close(ch)
}

/**
5. Фильтрация чисел
Создай канал chan int.

Одна горутина отправляет числа от 1 до 20.
Вторая часть программы получает числа и выводит только те, которые делятся на 2 и на 3 одновременно.

Условия:
- Используй range.
- Закрой канал после отправки всех чисел.
*/

func task5() {
	ch := make(chan int)

	go func() {
		for i := 1; i <= 20; i++ {
			ch <- i
		}
		close(ch)
	}()

	for num := range ch {
		if num%2 == 0 && num%3 == 0 {
			fmt.Println(num)
		}
	}
}

/**
6. Канал завершения (Done)
Создай три горутины.

Каждая должна:
- Вывести сообщение о начале работы.
- Подождать случайное время от 1 до 3 секунд.
- Вывести сообщение о завершении.
- Отправить сигнал в канал done.
Главная горутина должна дождаться завершения всех трех.

Условия:
- Используй chan struct{}.
- Не используй WaitGroup.
*/

func task6() {
	done := make(chan struct{})

	go func() {
		fmt.Println("Горутина 1 началась")
		time.Sleep(time.Duration(rand.IntN(3)+1) * time.Millisecond)
		fmt.Println("Горутина 1 закончилась")
		done <- struct{}{}
	}()
	go func() {
		fmt.Println("Горутина 2 началась")
		time.Sleep(time.Duration(rand.IntN(3)+1) * time.Millisecond)
		fmt.Println("Горутина 2 закончилась")
		done <- struct{}{}
	}()
	go func() {
		fmt.Println("Горутина 3 началась")
		time.Sleep(time.Duration(rand.IntN(3)+1) * time.Millisecond)
		fmt.Println("Горутина 3 закончилась")
		done <- struct{}{}
	}()

	for i := 1; i <= 3; i++ {
		<-done
	}
}

/**
7. Буферизированный канал
Создай буферизированный канал размером 3.

Отправь в него 3 числа без получения данных.

Затем:
- Выведи len() и cap() канала.
- Получи два числа.
- Отправь еще два числа.
- Выведи оставшиеся значения.
*/

func task7() {
	ch := make(chan int, 3)

	ch <- 1
	ch <- 2
	ch <- 3

	// Выводим длину и вместимость
	fmt.Println("len:", len(ch))
	fmt.Println("cap:", cap(ch))

	fmt.Println(<-ch)
	fmt.Println(<-ch)

	ch <- 4
	ch <- 5

	fmt.Println(<-ch)
	fmt.Println(<-ch)
	fmt.Println(<-ch)
}

/**
8. Ограничение количества горутин
Есть массив из 10 задач:
tasks := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

Каждая задача должна обрабатываться отдельной горутиной.

Обработка задачи:
- Вывести номер задачи.
- Подождать 2 секунды.
- Вывести сообщение о завершении.
Условия:
- Одновременно могут работать максимум 3 горутины.
- Используй буферизированный канал как семафор.
- Используй WaitGroup для ожидания завершения всех задач.
*/

func task8() {
	var wg sync.WaitGroup

	tasks := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	ch := make(chan struct{}, 3)

	wg.Add(len(tasks))
	for _, task := range tasks {
		go func(task int) {
			defer wg.Done()

			ch <- struct{}{}
			fmt.Println("<-- Таска взята в работу:", task)
			time.Sleep(time.Duration(2) * time.Second)
			<-ch
			fmt.Println("--> Таска закончила работу:", task)
		}(task)
	}

	wg.Wait()
}

/**
9. Worker Pool
Реализуй пул из 3 обработчиков (workers).

Есть массив чисел:
numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}


Каждый worker должен:
- Получать число из канала jobs.
- Возводить число в квадрат.
- Отправлять результат в канал results.
Главная горутина должна:
- Отправить все числа в jobs.
- Закрыть jobs.
- Дождаться завершения workers.
- Получить результаты из results.
- Вывести результаты.

Условия:
- Используй 3 worker-горутины.
- Используй два канала: jobs и results.
- Используй WaitGroup.
- Не допускай deadlock.
*/

func task9() {
	var wg sync.WaitGroup

	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	jobs := make(chan int, 10)
	results := make(chan int)

	wg.Add(3)
	for i := 1; i <= 3; i++ {
		go func() {
			defer wg.Done()
			for job := range jobs {
				results <- job * job
			}
		}()
	}

	for _, num := range numbers {
		jobs <- num
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Println(result)
	}
}

/**
Реализуй цепочку из трех этапов обработки.
Этап 1
Генератор
Создает числа от 1 до 10


Этап 2
Умножение
Умножает каждое число на 2


Этап 3
Фильтрация
Оставляет только числа больше 10

Результат
12, 14, 16, 18, 20
*/

func task10() {
	generate := make(chan int)
	multiplicate := make(chan int)
	filter := make(chan int)

	go generator(generate)
	go multiplication(generate, multiplicate)
	go filtered(multiplicate, filter)

	for result := range filter {
		fmt.Println(result)
	}

}

func generator(chTo chan int) {
	for i := 0; i <= 10; i++ {
		num := rand.IntN(10) + 1
		chTo <- num
	}
	close(chTo)
}

func multiplication(chFrom chan int, chTo chan int) {
	for ch := range chFrom {
		chTo <- ch * ch
	}
	close(chTo)
}

func filtered(chFrom chan int, chTo chan int) {
	for ch := range chFrom {
		if ch >= 10 {
			chTo <- ch
		}
	}
	close(chTo)
}
