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

type Counter struct {
	mx    sync.RWMutex
	value int
}

func (c *Counter) Inc() {
	c.mx.Lock()
	defer c.mx.Unlock()

	c.value++
}
func (c *Counter) Dec() {
	c.mx.Lock()
	defer c.mx.Unlock()

	c.value--
}
func (c *Counter) Value() int {
	c.mx.RLock()
	defer c.mx.RUnlock()

	return c.value
}

type AtomicCounter struct {
	value atomic.Int64
}

func (c *AtomicCounter) Inc() {
	c.value.Add(1)
}
func (c *AtomicCounter) Dec() {
	c.value.Add(-1)
}
func (c *AtomicCounter) Value() int64 {
	return c.value.Load()
}

func task1() {
	var wg sync.WaitGroup

	countValue := Counter{}
	atomicValue := AtomicCounter{}

	for range 100 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for range 1000 {
				countValue.Inc()
				atomicValue.Inc()
			}
		}()
	}

	wg.Wait()

	fmt.Println("Mutex Counter:", countValue.Value())
	fmt.Println("Atomic Counter:", atomicValue.Value())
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

type Cache struct {
	mx   sync.RWMutex
	mapa map[string]string
}

func (c *Cache) Set(key, value string) {
	c.mx.Lock()
	defer c.mx.Unlock()

	c.mapa[key] = value
}

func (c *Cache) Get(key string) (string, bool) {
	c.mx.RLock()
	defer c.mx.RUnlock()

	value, ok := c.mapa[key]
	return value, ok
}

func (c *Cache) Delete(key string) {
	c.mx.Lock()
	defer c.mx.Unlock()

	delete(c.mapa, key)
}

func task2() {
	var wg sync.WaitGroup

	cache := Cache{
		mapa: map[string]string{
			"goroutine": "Hello",
		},
	}

	for range 10 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			fmt.Println(cache.Get("goroutine"))
		}()
	}

	for range 3 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			cache.Set("goroutine", "Goodbye")
		}()
	}

	wg.Wait()
}

/**
3. Однократная инициализация сервиса
Темы: sync.Once, sync.Pool.

Представь, что у тебя есть сервис, которому нужно один раз загрузить конфигурацию.

Создай структуру:
type Config struct {
    DBHost string
    Port   int
}

type Service struct {
    once   sync.Once
    config *Config
}


Реализуй метод GetConfig().

Условия:
- Конфигурация должна загружаться только один раз.
- Запусти 20 горутин, которые одновременно вызывают GetConfig().
- Выведи количество загрузок конфигурации.
- Оно должно быть равно 1.
Дополнительное усложнение: создай sync.Pool, который переиспользует временные bytes.Buffer. Напиши функцию, которая получает буфер из пула, записывает в него текст, возвращает результат и отдаёт буфер обратно в пул.
*/

func task3() {
	var wg sync.WaitGroup

	service := Service{
		config: &Config{DBHost: "https", Port: 3000},
	}

	for range 20 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			config := service.GetConfig()
			fmt.Println(config.DBHost, config.Port)
		}()
	}

	wg.Wait()

	fmt.Println("Количество загрузок:", service.loadCount)
}

type Config struct {
	DBHost string
	Port   int
}

type Service struct {
	once      sync.Once
	config    *Config
	loadCount int
}

func (s *Service) GetConfig() Config {
	s.once.Do(func() {
		fmt.Println("Загружаем конфигурацию...")
		s.loadCount++
	})

	return *s.config
}
