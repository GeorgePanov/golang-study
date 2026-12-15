package goroutineschannels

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

func task1() {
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

/**
11. Параллельная обработка заказов
Есть список заказов:
orders := []int{100, 200, 300, 400, 500, 600, 700, 800}

Каждый заказ нужно обработать в отдельной горутине.

Обработка заказа:
1. Получить ID заказа.
2. Подождать 1 секунду.
3. Рассчитать налог 20%.
4. Вернуть итоговую стоимость.
Условия:
- Максимум 3 одновременно работающие горутины.
- Используй WaitGroup.
- Используй канал results для результатов.
- Главная горутина должна собрать все результаты.
- Порядок результатов может отличаться.
*/

type ResultPrice struct {
	basePrice int
	taxPrice  float64
}

func task11() {
	var wg sync.WaitGroup
	orders := []int{100, 200, 300, 400, 500, 600, 700, 800}
	results := make(chan ResultPrice, 3)
	sem := make(chan struct{}, 3)

	for _, order := range orders {
		wg.Add(1)

		sem <- struct{}{}
		go func(order int) {
			defer wg.Done()
			defer func() { <-sem }()

			time.Sleep(time.Second)
			results <- ResultPrice{
				basePrice: order,
				taxPrice:  float64(order) * 1.2,
			}
		}(order)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Printf("Order %dр: %.0fр\n", result.basePrice, result.taxPrice)
	}
}

/**
12. Worker Pool с несколькими каналами
Есть список чисел:
numbers := []int{2, 5, 8, 10, 15, 20, 25, 30, 35, 40}


Нужно реализовать 3 worker-горутины.

Каждый worker:
1. Получает число из канала jobs.
2. Умножает его на 2.
3. Отправляет результат в канал results.
Главная горутина:
1. Отправляет все числа в jobs.
2. Закрывает jobs.
3. Дожидается завершения всех workers.
4. Закрывает results.
5. Считывает и выводит результаты.
Условия:
- Ровно 3 workers.
- Два канала: jobs и results.
- Используй WaitGroup.
- Не допускай deadlock.
Ожидаемый результат:
*/

func task12() {
	var wg sync.WaitGroup

	numbers := []int{2, 5, 8, 10, 15, 20, 25, 30, 35, 40}
	jobs := make(chan int)
	results := make(chan int)

	wg.Add(3)
	for i := 1; i <= 3; i++ {
		go worker(i, jobs, results, &wg)
	}

	go func() {
		for _, number := range numbers {
			jobs <- number
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Println("Получено:", result)
	}
}

func worker(index int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		fmt.Printf("Взято воркером №%d в работу: %d\n", index, job)
		time.Sleep(time.Second)
		results <- job * 2
	}
}

/**
13. Система загрузки файлов
Представь, что у тебя есть список файлов:
files := []string{
    "file1.txt",
    "file2.txt",
    "file3.txt",
    "file4.txt",
    "file5.txt",
    "file6.txt",
    "file7.txt",
    "file8.txt",
}


Нужно реализовать систему имитации загрузки файлов.

Каждый worker:
1. Получает файл.
2. Имитирует загрузку через time.Sleep() от 1 до 3 секунд.
3. Возвращает результат: имя файла и размер (случайное число от 100 до 1000 КБ).
Условия:
- 4 worker-горутины.
- Используй jobs и results.
- Используй WaitGroup.
- Все файлы должны быть обработаны.
- Главная горутина должна вывести информацию о каждом файле.
- results закрывается только после завершения всех workers.
Подсказка: подумай, как отдельная горутина может дождаться всех workers и закрыть канал результатов.
*/

type resultTask13 struct {
	fileName string
	fileSize int
}

func task13() {
	var wg sync.WaitGroup

	files := []string{
		"file1.txt",
		"file2.txt",
		"file3.txt",
		"file4.txt",
		"file5.txt",
		"file6.txt",
		"file7.txt",
		"file8.txt",
	}
	jobs := make(chan string)
	results := make(chan resultTask13)

	wg.Add(4)
	for i := 1; i <= 4; i++ {
		go workerForTask13(i, jobs, results, &wg)
	}

	go func() {
		for _, file := range files {
			jobs <- file
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Printf("<--- Готово: файл: %s, размер: %d KB\n", result.fileName, result.fileSize)
	}
}

func workerForTask13(index int, jobs <-chan string, results chan<- resultTask13, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		fmt.Println("-> Взято в работу:", job)
		time.Sleep(time.Duration(rand.IntN(3)+1) * time.Second)

		fileSize := rand.IntN(901) + 100

		results <- resultTask13{
			fileName: job,
			fileSize: fileSize,
		}
	}
}

/**
14. Pipeline: обработка заказов
Реализуй конвейер из четырех этапов.

Входные данные:
orders := []int{100, 200, 300, 400, 500, 600, 700, 800}


1. Generator
Генерирует ID заказов

2. Validator
Оставляет ID, кратные 200

3. Calculator
Умножает ID на 1.2

4. Logger
Выводит итоговую стоимость


Условия:
- Каждый этап работает в отдельной горутине.
- Между этапами используются каналы.
- Каждый этап закрывает свой выходной канал.
- Используй range.
- Не используй time.Sleep() для синхронизации.

*/

type resultForTask14 struct {
	ID    int
	Order int
}

func task14() {
	orders := []int{100, 200, 300, 400, 500, 600, 700, 800}
	orderChan := make(chan int)
	generateChan := make(chan resultForTask14)
	validateChan := make(chan resultForTask14)
	calculateChan := make(chan resultForTask14)

	go func() {
		for order := range orderChan {
			ID := rand.IntN(10) * 100
			generateChan <- resultForTask14{
				ID:    ID,
				Order: order,
			}
		}
		close(generateChan)
	}()

	go func() {
		for order := range generateChan {
			if order.ID%200 == 0 {
				validateChan <- resultForTask14{
					ID:    order.ID,
					Order: order.Order,
				}
			}
		}
		close(validateChan)
	}()

	go func() {
		for order := range validateChan {
			calculateChan <- resultForTask14{
				ID:    int(float64(order.ID) * 1.2),
				Order: order.Order,
			}
		}
		close(calculateChan)
	}()

	go func() {
		for _, order := range orders {
			orderChan <- order
		}
		close(orderChan)
	}()

	for result := range calculateChan {
		fmt.Println(result)
	}
}

/**
15. Система обработки задач с приоритетами
Это уже небольшая имитация реальной backend-системы.

Есть две очереди задач:
highPriority := []int{101, 102, 103, 104}
lowPriority := []int{201, 202, 203, 204, 205, 206}


Необходимо создать 3 worker-горутины.

Каждый worker:
1. Получает задачу.
2. Обрабатывает её (имитация через time.Sleep(1 * time.Second)).
3. Возвращает результат в канал results.
Особенности:
- Сначала workers должны обрабатывать задачи из highPriority.
- Когда приоритетные задачи закончились, обрабатывать lowPriority.
- Одновременно работает максимум 3 workers.
- Все результаты собираются главной горутиной.
- Программа завершается только после обработки всех задач.
Дополнительное условие: результат должен содержать ID задачи, её приоритет и статус обработки.

Подсказка: здесь придётся самостоятельно продумать, как организовать две очереди и не допустить блокировки workers при переходе от одной очереди к другой.
*/

type resultForTask15 struct {
	ID       int
	Priority string
	Status   string
}
type jobsChanForTask15 struct {
	ID       int
	Priority string
}

func task15() {
	var wg sync.WaitGroup
	highPriority := []int{101, 102, 103, 104}
	lowPriority := []int{201, 202, 203, 204, 205, 206}

	jobs := make(chan jobsChanForTask15)
	results := make(chan resultForTask15)

	wg.Add(3)
	for i := 1; i <= 3; i++ {
		go workerForTask15(i, jobs, results, &wg)
	}

	go func() {
		for _, status := range highPriority {
			jobs <- jobsChanForTask15{
				ID:       status,
				Priority: "High",
			}
		}
		for _, status := range lowPriority {
			jobs <- jobsChanForTask15{
				ID:       status,
				Priority: "Low",
			}
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Println("Result", result)
	}
}

func workerForTask15(ID int, jobs <-chan jobsChanForTask15, result chan<- resultForTask15, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		time.Sleep(2 * time.Second)

		result <- resultForTask15{
			ID:       job.ID,
			Priority: job.Priority,
			Status:   "completed",
		}
	}
}
