package go_context

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

/**
1. Отмена долгой операции
Темы: context.WithCancel(), ctx.Done(), ctx.Err().

Напиши функцию:
func doWork(ctx context.Context) error


Условия:
- Функция должна работать в цикле и каждую секунду выводить Работаю....
- Если контекст отменён — функция должна завершиться.
- При отмене верни ctx.Err().
- В main запусти функцию в отдельной горутине.
- Через 3 секунды отмени контекст.
- Дождись завершения горутины.
Ожидаемое поведение:
Работаю...
Работаю...
Работаю...
Работа отменена: context canceled
*/

func doWork(ctx context.Context) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			fmt.Println("Работаю...")
		}
	}
}

func task1() {
	var wg sync.WaitGroup

	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	wg.Add(1)
	go func() {
		defer wg.Done()

		err := doWork(ctx)
		if err != nil {
			fmt.Println("Работа отменена:", err)
		}

	}()

	wg.Wait()
}

/**
2. Загрузка файлов с таймаутом
Темы: context.WithTimeout(), ctx.Done(), context.DeadlineExceeded.

Представь, что тебе нужно загрузить 5 файлов.

Напиши функцию:
func downloadFile(ctx context.Context, file string) error


Условия:
- Каждый файл загружается случайное время от 1 до 5 секунд.
- На загрузку каждого файла даётся максимум 3 секунды.
- Если время вышло — верни ошибку таймаута.
- Если загрузка завершилась успешно — выведи имя файла.
- Запусти загрузки параллельно.
Важно: функция должна учитывать отмену контекста во время загрузки. Обычный time.Sleep() для этого не подходит — используй select и time.After() или time.NewTimer().
*/

func downloadFile(ctx context.Context, file string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	downloadTime := time.Duration(rand.IntN(5)+1) * time.Second

	timer := time.NewTimer(downloadTime)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		fmt.Println("Файл загружен:", file)
		return nil
	}
}

func task2() {
	var wg sync.WaitGroup

	ctx := context.Background()

	files := []string{
		"file1.txt",
		"file2.txt",
		"file3.txt",
		"file4.txt",
		"file5.txt",
	}

	wg.Add(5)
	for _, file := range files {
		go func() {
			defer wg.Done()

			err := downloadFile(ctx, file)
			if err != nil {
				fmt.Println("Ошибка:", err)
			}
		}()
	}

	wg.Wait()

}

/**
3. Родительский и дочерний контексты
Темы: context.WithCancel(), context.WithTimeout(), наследование отмены.

Представь, что у тебя есть сервис с тремя операциями:
- getUser() — работает 2 секунды.
- getOrders() — работает 4 секунды.
- getPayments() — работает 6 секунд.
Условия:
1. Создай родительский контекст с таймаутом 5 секунд.
2. Для каждой операции создай дочерний контекст.
3. getUser() должен иметь таймаут 3 секунды.
4. getOrders() должен иметь таймаут 2 секунды.
5. getPayments() должен иметь таймаут 10 секунд.
6. Запусти все операции параллельно.
7. Выведи результат каждой операции или причину её отмены.
Вопрос для самопроверки: почему getPayments() не сможет работать 10 секунд, хотя у него установлен такой таймаут?
*/

func getUser(ctx context.Context) error {
	select {
	case <-time.After(2 * time.Second):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func getOrders(ctx context.Context) error {
	select {
	case <-time.After(4 * time.Second):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func getPayments(ctx context.Context) error {
	select {
	case <-time.After(6 * time.Second):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func task3() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var wg sync.WaitGroup

	wg.Add(3)
	go func() {
		defer wg.Done()
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()

		err := getUser(ctx)
		if err != nil {
			fmt.Println("getUser:", err)
			return
		}
		fmt.Println("getUser: успешно")
	}()
	go func() {
		defer wg.Done()
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()

		err := getOrders(ctx)
		if err != nil {
			fmt.Println("getOrders:", err)
			return
		}
		fmt.Println("getOrders: успешно")
	}()
	go func() {
		defer wg.Done()
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		err := getPayments(ctx)
		if err != nil {
			fmt.Println("getPayments:", err)
			return
		}
		fmt.Println("getPayments: успешно")
	}()

	wg.Wait()
}

/**
4. Параллельная обработка заказов с отменой
Сложное
Темы: context, WithCancel, WithTimeout, select, sync.WaitGroup.

Есть список заказов:
orders := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}


Нужно обработать их параллельно.

Напиши функцию:
func processOrder(ctx context.Context, orderID int) error


Условия:
- Обработка одного заказа занимает случайное время от 1 до 4 секунд.
- Общий таймаут обработки всех заказов — 5 секунд.
- Одновременно могут обрабатываться максимум 3 заказа.
- Если заказ с ID 7 встречается, нужно вернуть ошибку и отменить остальные операции.
- Успешно обработанные заказы записывай в общий слайс.
- Дождись завершения всех горутин.
- Выведи список успешных заказов и причину завершения обработки.
Для ограничения количества одновременно работающих горутин можешь использовать семафор на буферизированном канале.
*/
