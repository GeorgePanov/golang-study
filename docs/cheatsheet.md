# Go (Golang) Cheatsheet

## 1. Основы

### Структура программы

```go
package main

import (
    "fmt"
    "strings"
    "time"
)

// Точка входа
func main() {
    fmt.Println("Hello, Go!")
}
```

### Комментарии

```go
// Однострочный комментарий

/*
   Многострочный комментарий
*/
```

Go автоматически расставляет `;` в конце некоторых строк. Обычно точки с запятой писать не нужно.

---

## 2. Переменные

### Объявление переменных

```go
// Полное объявление
var name string = "Alex"
var age int = 25

// Вывод типа автоматически
var city = "Moscow"

// Короткое объявление (только внутри функций)
count := 10

// Несколько переменных
var (
    a int    = 10
    b string = "hello"
    c bool   = true
)
```

### Константы

```go
const Pi = 3.14
const AppName = "MyApp"

// Группировка констант
const (
    StatusOK    = 200
    StatusError = 500
)
```

### iota — автоматическая нумерация констант

```go
const (
    Sunday = iota // 0
    Monday        // 1
    Tuesday       // 2
)
```

---

## 3. Типы данных

### Целые числа

- `int`, `int8`, `int16`, `int32`, `int64`
- `uint`, `uint8`, `uint16`, `uint32`, `uint64`
- `byte` = `uint8`
- `rune` = `int32`

### Числа с плавающей точкой

- `float32`
- `float64`

### Комплексные числа

- `complex64`
- `complex128`

### Другие типы

- `string`
- `bool`

### Значения по умолчанию (Zero Values)

| Тип | Значение |
|---|---|
| `int` | `0` |
| `float64` | `0` |
| `string` | `""` |
| `bool` | `false` |
| `pointer` | `nil` |
| `slice` | `nil` |
| `map` | `nil` |
| `interface` | `nil` |

### Преобразование типов

```go
var x int = 10
var y float64 = float64(x)
var z int = int(y)
```

### Преобразование строк и чисел

```go
strconv.Atoi("123")
strconv.Itoa(123)

strconv.ParseFloat("3.14", 64)
strconv.FormatFloat(3.14, 'f', 2, 64)
```

---

## 4. Условия

### if / else

```go
if age >= 18 {
    fmt.Println("Adult")
} else if age >= 12 {
    fmt.Println("Teenager")
} else {
    fmt.Println("Child")
}
```

### if с объявлением переменной

```go
if n := 10; n > 5 {
    fmt.Println(n)
}
```

### switch

```go
switch age {
case 18:
    fmt.Println("18")
case 25, 30:
    fmt.Println("25 or 30")
default:
    fmt.Println("Other")
}
```

### switch без выражения

```go
switch {
case age < 18:
    fmt.Println("Minor")
case age >= 18:
    fmt.Println("Adult")
}
```

### Type switch

```go
var value any = "hello"

switch v := value.(type) {
case string:
    fmt.Println("String:", v)
case int:
    fmt.Println("Int:", v)
default:
    fmt.Println("Unknown:", v)
}
```

---

## 5. Циклы

### Обычный for

```go
for i := 0; i < 5; i++ {
    fmt.Println(i)
}
```

### Аналог while

```go
i := 0

for i < 5 {
    i++
}
```

### Бесконечный цикл

```go
for {
    break
}
```

### Перебор массива / slice

```go
nums := []int{1, 2, 3}

for index, value := range nums {
    fmt.Println(index, value)
}
```

### Только значения

```go
for _, value := range nums {
    fmt.Println(value)
}
```

### Перебор строки (по рунам)

```go
for index, char := range "Hello" {
    fmt.Println(index, char)
}
```

### Перебор map

```go
for key, value := range map[string]int{
    "apple":  10,
    "banana": 20,
} {
    fmt.Println(key, value)
}
```

### Управление циклами

- `break` — выход из цикла.
- `continue` — переход к следующей итерации.

---

## 6. Функции

### Обычная функция

```go
func sum(a int, b int) int {
    return a + b
}
```

### Одинаковые типы аргументов

```go
func multiply(a, b int) int {
    return a * b
}
```

### Несколько возвращаемых значений

```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("division by zero")
    }

    return a / b, nil
}
```

### Именованные возвращаемые значения

```go
func getUser() (name string, age int) {
    name = "Alex"
    age = 25
    return
}
```

### Variadic — переменное количество аргументов

```go
func printAll(values ...string) {
    for _, v := range values {
        fmt.Println(v)
    }
}
```

Передача slice в variadic-функцию:

```go
printAll([]string{"a", "b"}...)
```

### Функция как значение

```go
operation := func(a, b int) int {
    return a + b
}
```

### Замыкание (Closure)

```go
func counter() func() int {
    count := 0

    return func() int {
        count++
        return count
    }
}
```

### Анонимная функция

```go
func() {
    fmt.Println("Anonymous function")
}()
```

### defer

Выполняет действие при выходе из функции.

```go
func example() {
    defer fmt.Println("Second")
    defer fmt.Println("First")

    fmt.Println("Main")
}
```

Вывод:

```text
Main
First
Second
```

Несколько `defer` выполняются в обратном порядке (LIFO).

---

## 7. Массивы и Slice

### Массивы

Массив имеет фиксированную длину.

```go
var arr [3]int = [3]int{1, 2, 3}

// Автоматическое определение длины
arr2 := [...]int{1, 2, 3, 4}
```

### Slice

Slice — динамическая последовательность элементов.

```go
nums2 := []int{1, 2, 3}

// Пустой slice
empty := []int{}

// Создание через make
s := make([]int, 5)       // len=5, cap=5
s2 := make([]int, 3, 10)  // len=3, cap=10
```

### Длина и ёмкость

```go
len(s)
cap(s)
```

### Добавление элементов

```go
s = append(s, 10)
s = append(s, 20, 30)
```

### Объединение slice

```go
s = append(s, s2...)
```

### Срезы [начало:конец]

```go
part := nums2[1:3]
first := nums2[:2]
last := nums2[1:]
```

### Копирование

```go
destination := make([]int, len(nums2))
copy(destination, nums2)
```

### Удаление элемента по индексу

```go
index := 1

nums2 = append(nums2[:index], nums2[index+1:]...)
```

**Важно:**

Slice — это структура, ссылающаяся на базовый массив.

Изменение элементов может влиять на другие slice, если они используют один базовый массив.

---

## 8. Map

### Создание map

```go
users := map[string]int{
    "Alex": 25,
    "Bob":  30,
}

// Через make
ages := make(map[string]int)
```

### Добавление / изменение

```go
users["John"] = 20
```

### Получение значения

```go
ageValue := users["Alex"]
```

### Проверка существования ключа

```go
value, exists := users["Bob"]

if exists {
    fmt.Println(value)
}
```

### Удаление

```go
delete(users, "Bob")
```

### Количество элементов

```go
len(users)
```

**Важно:** Map нельзя сравнивать оператором `==`, кроме сравнения с `nil`.

---

## 9. Структуры (Structs)

### Объявление структуры

```go
type User struct {
    Name  string
    Age   int
    Email string
}
```

### Создание структуры

```go
user := User{
    Name:  "Alex",
    Age:   25,
    Email: "alex@example.com",
}
```

### Доступ к полям

```go
user.Name = "Bob"
fmt.Println(user.Age)
```

### Без указания имён полей

```go
user2 := User{"Tom", 20, "tom@example.com"}
```

### Анонимная структура

```go
point := struct {
    X, Y int
}{
    X: 10,
    Y: 20,
}
```

### Вложенные структуры

```go
type Address struct {
    City string
}

type Person struct {
    Name string
    Address
}
```

`person.City` доступно напрямую через embedding.

---

## 10. Методы

### Метод структуры

```go
func (u User) GetName() string {
    return u.Name
}
```

### Pointer receiver

Позволяет изменять исходный объект.

```go
func (u *User) SetAge(age int) {
    u.Age = age
}
```

### Использование

```go
user.GetName()
user.SetAge(30)
```

- Value receiver получает копию.
- Pointer receiver работает с указателем.

---

## 11. Указатели (Pointers)

### Создание указателя

```go
number := 10
ptr := &number
```

- `&` — получить адрес переменной.
- `*` — разыменовать указатель.

```go
fmt.Println(*ptr) // 10

*ptr = 20
fmt.Println(number) // 20
```

### Создание указателя через new

```go
p := new(int)
*p = 100
```

### nil — нулевой указатель

```go
var nilPtr *int = nil
```

### Проверка

```go
if nilPtr != nil {
    fmt.Println(*nilPtr)
}
```

---

## 12. Интерфейсы (Interfaces)

### Объявление интерфейса

Интерфейс описывает набор методов.

```go
type Speaker interface {
    Speak() string
}
```

### Реализация интерфейса

```go
type Dog struct{}

func (d Dog) Speak() string {
    return "Woof!"
}

type Cat struct{}

func (c Cat) Speak() string {
    return "Meow!"
}
```

### Функция принимает интерфейс

```go
func makeSound(s Speaker) {
    fmt.Println(s.Speak())
}
```

### Использование

```go
var animal Speaker = Dog{}

makeSound(animal)
```

### Пустой интерфейс

Пустой интерфейс может хранить любое значение.

```go
var anything any = 123
```

`any` — псевдоним `interface{}`.

### Проверка типа через Type Assertion

```go
var v any = "hello"

str, ok := v.(string)

if ok {
    fmt.Println(str)
}
```

---

## 13. Обработка ошибок (Errors)

### Создание ошибки

```go
err := errors.New("something went wrong")
```

### Форматированная ошибка

```go
err = fmt.Errorf("user %d not found", 10)
```

### Проверка ошибки

```go
if err != nil {
    fmt.Println("Error:", err)
}
```

### Возврат ошибки из функции

```go
func read() (string, error) {
    return "", errors.New("read error")
}
```

### Обработка ошибки

```go
result, err := read()

if err != nil {
    fmt.Println(err)
    return
}

fmt.Println(result)
```

### Оборачивание ошибки

```go
err = fmt.Errorf("operation failed: %w", err)
```

### Проверка обёрнутой ошибки

```go
if errors.Is(err, os.ErrNotExist) {
    fmt.Println("File does not exist")
}
```

### Извлечение конкретного типа ошибки

```go
errors.As(err, &target)
```

### Panic и Recover

- `panic` — аварийное завершение программы или текущего потока выполнения.
- `recover` — перехват `panic` (обычно через `defer`).

---

## 14. Goroutines

### Запуск функции в отдельной goroutine

```go
go func() {
    fmt.Println("Async execution")
}()
```

### Запуск именованной функции

```go
go myFunction()
```

**Goroutine** — лёгкая конкурентная задача.

---

## 15. Channels

### Создание канала

```go
ch := make(chan int)
```

### Буферизированный канал

```go
buffered := make(chan int, 3)
```

### Отправка данных

```go
go func() {
    ch <- 42
}()
```

### Получение данных

```go
valueFromChannel := <-ch
```

### Закрытие канала

```go
close(buffered)
```

### Проверка закрытия канала

```go
v, ok := <-buffered

if !ok {
    fmt.Println("Channel closed")
}
```

### Перебор канала

```go
for value := range buffered {
    fmt.Println(value)
}
```

### select — ожидание нескольких каналов

```go
select {
case msg := <-ch:
    fmt.Println(msg)

case buffered <- 10:
    fmt.Println("Sent")

default:
    fmt.Println("No operation ready")
}
```

### Направления каналов

```go
// Только отправка
func sender(ch chan<- int) {
    ch <- 10
}

// Только получение
func receiver(ch <-chan int) {
    value := <-ch
    fmt.Println(value)
}
```

---

## 16. Sync — синхронизация

### WaitGroup

Используется для ожидания завершения goroutine.

```go
var wg sync.WaitGroup

wg.Add(1)

go func() {
    defer wg.Done()

    fmt.Println("Working")
}()

wg.Wait()
```

### Mutex

Используется для защиты общих данных.

```go
var mu sync.Mutex

mu.Lock()

// Критическая секция

mu.Unlock()
```

Лучше использовать `defer`:

```go
mu.Lock()
defer mu.Unlock()
```

---

## 17. Generics

### Функция с параметром типа

```go
func Max[T int | float64](a, b T) T {
    if a > b {
        return a
    }

    return b
}
```

### Использование

```go
Max(10, 20)
Max(1.5, 2.5)
```

### Собственное ограничение типа

```go
type Number interface {
    int | int64 | float64
}

func Sum[T Number](a, b T) T {
    return a + b
}
```

`~int` означает `int` и пользовательские типы, основанные на `int`.

---

## 18. Строки (Strings)

Строки в Go неизменяемы (immutable).

### Создание строки

```go
str := "Hello, Go!"
```

### Длина строки

Длина измеряется в байтах.

```go
len(str)
```

### Конкатенация

```go
full := "Hello" + " " + "World"
```

### Доступ к байту

```go
firstByte := str[0]
```

### Перебор символов Unicode

```go
for _, r := range str {
    fmt.Printf("%c\n", r)
}
```

### Пакет strings

```go
strings.Contains(str, "Go")
strings.HasPrefix(str, "Hello")
strings.HasSuffix(str, "!")
strings.ToUpper(str)
strings.ToLower(str)
strings.TrimSpace(str)
strings.ReplaceAll(str, "Go", "Golang")
strings.Split(str, ",")
strings.Join([]string{"a", "b"}, ",")
```

### Rune — Unicode code point

```go
runes := []rune("Привет")

len(runes)
```

### Byte — отдельный байт

```go
bytes := []byte("Hello")
```

---

## 19. Форматирование (fmt)

### fmt.Print

```go
fmt.Print("Hello")
```

### fmt.Println

```go
fmt.Println("Hello", "World")
```

### fmt.Printf

```go
fmt.Printf("Name: %s, Age: %d\n", name, age)
```

### Основные спецификаторы

| Спецификатор | Назначение |
|---|---|
| `%v` | Значение |
| `%+v` | Структура с именами полей |
| `%#v` | Go-представление |
| `%T` | Тип |
| `%s` | Строка |
| `%d` | Целое число |
| `%f` | Float |
| `%.2f` | 2 знака после запятой |
| `%t` | Bool |
| `%p` | Указатель |
| `%q` | Строка в кавычках |
| `%x` | Шестнадцатеричное представление |

---

## 20. Работа с файлами

Для работы с файлами используется пакет `os`.

### Чтение файла целиком

```go
data, err := os.ReadFile("file.txt")

if err != nil {
    fmt.Println(err)
}

fmt.Println(string(data))
```

### Запись файла

```go
err = os.WriteFile("file.txt", []byte("Hello"), 0644)
```

### Создание файла

```go
file, err := os.Create("new.txt")

if err != nil {
    return
}

defer file.Close()

file.WriteString("Hello, Go!")
```

### Открытие файла

```go
file, err = os.Open("file.txt")

if err != nil {
    return
}

defer file.Close()
```

---

## 21. Работа со временем

Для работы со временем используется пакет `time`.

### Текущее время

```go
now := time.Now()
```

### Форматирование времени

```go
now.Format("2006-01-02 15:04:05")
```

### Парсинг времени

```go
t, err := time.Parse("2006-01-02", "2025-01-01")
```

### Пауза

```go
time.Sleep(time.Second)
```

### Длительность

```go
time.Second
time.Minute
time.Hour
```

---

## 22. Пакеты и модули

### Создание модуля

```bash
go mod init example.com/myproject
```

### Загрузка зависимостей

```bash
go mod tidy
```

### Запуск

```bash
go run .
```

### Компиляция

```bash
go build
```

### Тестирование

```bash
go test ./...
```

### Форматирование

```bash
gofmt -w .
```

### Структура проекта

```text
myproject/
├── go.mod
├── main.go
├── user/
│   └── user.go
└── utils/
    └── utils.go
```

### Импорт своего пакета

```go
import "example.com/myproject/user"
```

### Экспорт

- Имя с большой буквы — доступно из других пакетов.
- Имя с маленькой буквы — доступно только внутри пакета.

---

## 23. Полезные конструкции

### Проверка nil

```go
if value == nil {
    fmt.Println("Nil")
}
```

### Пустой struct

Пустой `struct` не занимает места.

```go
var done = struct{}{}
```

### Пустой return

Используется при именованных возвращаемых значениях.

### Лямбда / Closure

```go
func(x int) int {
    return x * 2
}(10)
```

### Метки циклов

```go
outer:

for i := 0; i < 3; i++ {
    for j := 0; j < 3; j++ {
        if i == 1 {
            break outer
        }
    }
}
```

### init

Выполняется при инициализации пакета.

```go
func init() {
    fmt.Println("Package initialized")
}
```

---

## 24. Полезные правила Go

1. Неиспользуемые локальные переменные — ошибка компиляции.
2. Неиспользуемые импорты — ошибка компиляции.
3. В Go нет классов и наследования в привычном смысле.
4. Вместо наследования используется composition / embedding.
5. Интерфейсы реализуются неявно.
6. Нет тернарного оператора (`? :`).
7. Нет `while` — вместо него используется `for`.
8. Нет исключений `try/catch` — ошибки возвращаются явно.
9. `defer` выполняется при выходе из функции.
10. `nil` возможен для указателей, map, slice, каналов, функций и интерфейсов.
11. Экспортируемые имена начинаются с заглавной буквы.
12. `gofmt` автоматически форматирует код.

---

# End