package syncpractice

import (
	"fmt"
	"sync"
	"sync/atomic"
)

/**
1. Потокобезопасный счётчик
Темы: sync.Mutex, sync.WaitGroup, гонки данных.

Создай структуру Counter с полем value int.

Реализуй методы:
- Inc() — увеличивает счётчик на 1.
- Dec() — уменьшает счётчик на 1.
- Value() — возвращает текущее значение.
Условия:
- Запусти 100 горутин.
- Каждая горутина должна вызвать Inc() 1000 раз.
- Дождись завершения всех горутин.
- Выведи итоговое значение.
Ожидаемый результат:
Counter: 100000


Дополнительное усложнение: реализуй этот же счётчик через atomic.Int64 и сравни подходы.
*/

type counter struct {
	value int
}

func (c *counter) Inc() {
	c.value++
}
func (c *counter) Dec() {
	c.value--
}
func (c *counter) Value() int {
	return c.value
}

func task1() {
	var mx sync.Mutex
	var wg sync.WaitGroup

	countValue := counter{value: 0}
	// Можно реализовать через атомики
	var atomicValue atomic.Int64

	for range 100 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for range 1000 {
				mx.Lock()
				countValue.Inc()
				mx.Unlock()

				atomicValue.Add(1)
			}
		}()
	}

	wg.Wait()
	fmt.Println(countValue)
	fmt.Println(atomicValue.Load())
}

/**
2. Безопасный кэш
Темы: sync.RWMutex, map, конкурентное чтение и запись.

Создай структуру Cache с полем map[string]string.

Реализуй методы:
- Set(key, value string) — записывает значение.
- Get(key string) (string, bool) — получает значение.
- Delete(key string) — удаляет значение.
Условия:
- Используй sync.RWMutex.
- Для чтения используй RLock().
- Для записи и удаления используй Lock().
- Запусти 10 горутин, которые читают данные.
- Запусти ещё 3 горутины, которые записывают данные.
Дополнительно: попробуй заменить RWMutex на обычный Mutex. Подумай, в чём разница.
*/

func task2() {

}
