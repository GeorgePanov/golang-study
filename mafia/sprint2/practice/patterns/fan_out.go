package patterns

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"
)

/*
*
3. Получение ответа от нескольких сервисов Fan-out
Средняя
Представь, что приложение запрашивает информацию о товаре сразу у трёх сервисов:
- ServiceA
- ServiceB
- ServiceC
Каждый сервис возвращает цену товара.

Условия:
- Все три запроса должны выполняться параллельно.
- Каждый сервис отвечает через случайное время от 1 до 5 секунд.
- Каждый сервис может вернуть ошибку с вероятностью 30%.
- Нужно получить первый успешный ответ.
- Если все три сервиса вернули ошибку — вернуть общую ошибку.
- После получения первого успешного ответа остальные запросы должны получить сигнал отмены через context.
Напиши функцию:
func getProductPrice(ctx context.Context) (float64, error)

Цель: научиться организовывать Fan-out, использовать context.WithCancel() и не оставлять зависшие горутины.
*/

type resStr struct {
	price float64
	err   error
}

func getProductPrice(ctx context.Context) (float64, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	resultCh := make(chan resStr, 3)

	for range 3 {
		go func() {
			durationTime := time.Duration(rand.IntN(5)+1) * time.Second

			timer := time.NewTimer(durationTime)
			defer timer.Stop()

			priceRand := rand.Float64()

			select {
			case <-ctx.Done():
				return

			case <-timer.C:
				if priceRand <= 0.3 {
					resultCh <- resStr{
						err: errors.New("service error"),
					}
					return
				}

				resultCh <- resStr{
					price: priceRand,
				}
			}
		}()
	}

	for range 3 {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()

		case res := <-resultCh:
			if res.err != nil {
				continue
			}

			cancel()
			return res.price, nil
		}
	}

	return 0, errors.New("all services returned errors")
}

func task3() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	price, err := getProductPrice(ctx)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Price:", price)
}
