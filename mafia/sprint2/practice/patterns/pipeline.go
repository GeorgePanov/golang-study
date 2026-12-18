package patterns

import (
	"context"
	"fmt"
)

/**
4. Pipeline обработки заказов
Средняя
Есть список заказов:
orders := []int{100, 200, 300, 400, 500, 600, 700, 800}


Построй Pipeline из четырёх стадий:
1. Generator
Передаёт заказы в канал

2. Validator
Пропускает только ID, кратные 200

3. Calculator
Рассчитывает стоимость: ID × 1.2

4. Logger
Выводит результаты


Условия:
- Каждая стадия работает в отдельной горутине.
- Между стадиями используются каналы.
- Каждая стадия закрывает свой выходной канал.
- Добавь context.Context.
- При отмене контекста Pipeline должен корректно завершаться.
- Не должно быть утечек горутин.
Цель: научиться проектировать полноценные Pipeline.
*/

func generate(ctx context.Context, inCh []int, outCh chan<- int) {
	defer close(outCh)

	for _, order := range inCh {
		select {
		case <-ctx.Done():
			return
		case outCh <- order:
		}

	}

}

func validate(ctx context.Context, inCh <-chan int, outCh chan<- int) {
	defer close(outCh)

	for {
		select {
		case <-ctx.Done():
			return
		case order, ok := <-inCh:
			if !ok {
				return
			}

			if order%200 != 0 {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case outCh <- order:
			}
		}
	}
}

func calculate(ctx context.Context, inCh <-chan int, outCh chan<- float64) {
	defer close(outCh)

	for {
		select {
		case <-ctx.Done():
			return
		case order, ok := <-inCh:
			if !ok {
				return
			}

			select {
			case <-ctx.Done():
				return
			case outCh <- float64(order) * 1.2:
			}
		}
	}
}

func log(inCh <-chan float64) {
	for order := range inCh {
		fmt.Println(order)
	}
}

func task4() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	orders := []int{100, 200, 300, 400, 500, 600, 700, 800}

	generateChan := make(chan int)
	validateChan := make(chan int)
	calculateChan := make(chan float64)

	go generate(ctx, orders, generateChan)
	go validate(ctx, generateChan, validateChan)
	go calculate(ctx, validateChan, calculateChan)

	log(calculateChan)
}
