package patterns

import (
	"fmt"
	"sync"
)

/**
2. Объединение каналов Fan-in
Лёгкая
Есть три источника данных. Каждый генерирует числа:
source1 := []int{1, 2, 3, 4, 5}
source2 := []int{10, 20, 30, 40, 50}
source3 := []int{100, 200, 300, 400, 500}


Условия:
- Для каждого источника создай отдельную горутину.
- Каждая горутина отправляет числа в собственный канал.
- Напиши функцию:
func merge(channels ...<-chan int) <-chan int


- Функция должна объединять все входящие каналы в один.
- Когда все источники закончат работу, общий канал должен закрыться.
- В main выведи все полученные числа.
Важно: количество входных каналов должно быть произвольным, а не строго три.

Цель: закрепить WaitGroup, fan-in и правильное закрытие общего канала.
*/

func merge(channels ...<-chan int) <-chan int {
	var wg sync.WaitGroup
	resultChan := make(chan int)

	for _, channel := range channels {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for num := range channel {
				resultChan <- num
			}
		}()
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	return resultChan
}

func task2() {
	source1 := []int{1, 2, 3, 4, 5}
	source2 := []int{10, 20, 30, 40, 50}
	source3 := []int{100, 200, 300, 400, 500}
	source1Chan := make(chan int)
	source2Chan := make(chan int)
	source3Chan := make(chan int)

	go func() {
		defer close(source1Chan)
		for _, num := range source1 {
			source1Chan <- num
		}
	}()
	go func() {
		defer close(source2Chan)
		for _, num := range source2 {
			source2Chan <- num
		}
	}()
	go func() {
		defer close(source3Chan)
		for _, num := range source3 {
			source3Chan <- num
		}
	}()

	for result := range merge(source1Chan, source2Chan, source3Chan) {
		fmt.Println(result)
	}
}
