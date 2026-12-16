
# Context в Go

`Context` — интерфейс для управления временем жизни операций: отмены, таймаутов, дедлайнов и передачи значений между goroutine.

## Зачем нужен

- Отменять выполнение операций.
- Ограничивать время выполнения.
- Передавать сигналы об отмене между goroutine.
- Передавать request-scoped данные.

## Создание

- `context.Background()` — корневой контекст.
- `context.TODO()` — временная заглушка, когда контекст пока неизвестен.

```go
ctx, cancel := context.WithCancel(parent)
// Ручная отмена.

ctx, cancel := context.WithTimeout(parent, 5*time.Second)
// Автоматическая отмена через 5 секунд.

ctx, cancel := context.WithDeadline(parent, deadline)
// Отмена в конкретное время.

ctx, cancel := context.WithValue(parent, key, value)
// Передача данных (не для обычных параметров функций).
```

## Основные методы

- `ctx.Done()` — канал, закрывается при отмене контекста.
- `ctx.Err()` — причина отмены:
  - `context.Canceled`
  - `context.DeadlineExceeded`
- `ctx.Value(key)` — получение значения.
- `cancel()` — отмена контекста и всех его потомков.

## Пример

```go
func worker(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            fmt.Println("Операция отменена:", ctx.Err())
            return
        default:
            // Выполнение работы
        }
    }
}

func main() {
    ctx, cancel := context.WithTimeout(
        context.Background(),
        5*time.Second,
    )
    defer cancel() // Важно освобождать ресурсы!

    worker(ctx)
}
```

## Правила

1. Передавай `context` первым аргументом функции:
   ```go
   func DoSomething(ctx context.Context)
   ```

2. Не храни `context` в структурах — передавай явно.

3. Всегда вызывай `cancel()`, если функция его получила. Обычно используют `defer cancel()`.

4. Не передавай `nil`. Нужно `context.TODO()`.

5. Используй `context` для отмены и управления временем жизни операций, а не для передачи обычных параметров.

6. Отмена контекста кооперативная: goroutine должна самостоятельно проверять `ctx.Done()` и завершаться.

7. `Context` безопасен для использования из нескольких goroutine одновременно.
