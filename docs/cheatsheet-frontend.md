# **Go Cheat Sheet для Senior Frontend Developer**

Шпаргалка с ориентацией на твой опыт в JavaScript / TypeScript / React.

Главный принцип: **Go — не TypeScript с другим синтаксисом.** Здесь меньше абстракций, нет классов в привычном понимании, ошибки обрабатываются явно, а конкурентность встроена в язык.

Буду показывать Go и, где есть смысл, аналог на TS/JS.

# **1. Основы Go**

## **1. Первая программа: package, import, main**

```go
// package — пакет, к которому относится файл.
// main — специальный пакет для запуска программы.
package main

// import — подключение библиотек.
import "fmt"

// main — точка входа программы.
func main() {
    fmt.Println("Hello, Go!")
}
```

Аналогия с JS:

```js
import something from "library";

function main() {
    console.log("Hello, JS!");
}

main();
```

Важно:

- `package main` — исполняемая программа.
- `func main()` — точка входа.
- В Go каждый файл обязательно принадлежит пакету.
- Код в одном пакете может использоваться из другого файла этого же пакета.

## **2. Запуск и сборка**

```bash
go run main.go       # Запустить программу
go build             # Собрать исполняемый файл
go build -o app      # Собрать с именем app
go mod init my-app   # Создать Go-модуль
go mod tidy          # Обновить зависимости
go test ./...        # Запустить все тесты
```

Аналогия:

- `go run` — примерно как `node index.js`.
- `go build` — компиляция приложения в исполняемый бинарник.
- Go компилируется, JS обычно выполняется через runtime.

## **3. Вывод данных через fmt**

```go
name := "Alex"
age := 25

fmt.Print(name)               // Alex
fmt.Println(name, age)        // Alex 25
fmt.Printf("Name: %s\n", name) // Name: Alex
```

Основные placeholders для `Printf`:

| Placeholder | Значение          |
| ----------- | ----------------- |
| `%s`        | string            |
| `%d`        | int               |
| `%f`        | float             |
| `%t`        | bool              |
| `%v`        | Любое значение    |
| `%T`        | Тип значения      |
| `%q`        | Строка в кавычках |
| `%%`        | Символ %          |

```go
fmt.Printf("Name: %s, age: %d", name, age)
```

## **4. Практика: программа про фильм**

```go
package main

import "fmt"

func main() {
    title := "Interstellar"
    year := 2014
    rating := 8.7
    watched := true

    fmt.Printf(
        "Film: %s, year: %d, rating: %.1f, watched: %t\n",
        title, year, rating, watched,
    )
}
```

`%.1f` — вывести число с одним знаком после запятой.

# **2. Переменные, константы и типы**

## **5. Переменные и нулевые значения**

```go
name := "Alex"
age := 25
isAdmin := true

// Комментарии:
// string — строка
// int — целое число
// bool — true / false
```

TS:

```ts
let name = "Alex";
let age = 25;
let isAdmin = true;
```

В Go переменные с нулевым значением инициализируются автоматически:

```go
var name string  // ""
var age int      // 0
var active bool  // false
var pointer *int // nil
```

В отличие от JS, обычная переменная Go не становится `undefined`.

## **6. Способы объявления переменных**

```go
// Короткое объявление. Только внутри функций.
name := "Alex"

// С указанием типа.
var age int = 25

// Без начального значения.
var score int

// Несколько переменных.
var a, b int = 10, 20

// Групповое объявление.
var (
    firstName = "Alex"
    lastName  = "Smith"
)
```

TS:

```ts
let name: string = "Alex";
let age: number = 25;
```

Важно: `:=` нельзя использовать вне функций.

## **7. Константы и особенности синтаксиса**

```go
const PI = 3.14
const APP_NAME = "My App"

// PI = 4 // Ошибка: нельзя изменить const
```

TS:

```ts
const PI = 3.14;
const APP_NAME = "My App";
```

Особенности Go:

- Нет `;` в конце строк (обычно).
- Фигурная скобка `{` ставится на той же строке.
- Неиспользуемые локальные переменные и импорты вызывают ошибку компиляции.
- Нет автоматического приведения типов.
- В Go нет тернарного оператора `? :`.

## **8. Основные типы данных**

| Go        | Назначение         | TS                  |
| --------- | ------------------ | ------------------- |
| `string`  | Строка             | `string`            |
| `int`     | Целое число        | `number`            |
| `int64`   | 64-битное целое    | `number` / `bigint` |
| `float64` | Дробное число      | `number`            |
| `bool`    | Boolean            | `boolean`           |
| `byte`    | Алиас `uint8`      | `number`            |
| `rune`    | Unicode code point | `number`            |
| `uint`    | Беззнаковое число  | `number`            |

```go
var age int = 25
var price float64 = 19.99
var name string = "Alex"
var active bool = true

var letter rune = 'A'
var symbol byte = 'A'
```

`rune` — символ Unicode, а не просто один байт.

```go
text := "Привет"

fmt.Println(len(text))          // Количество байт
fmt.Println(len([]rune(text)))  // Количество Unicode-кодовых точек
```

## **9. Нулевые значения и преобразование типов**

```go
var name string  // ""
var age int      // 0
var active bool  // false

var number int = 10

// Явное преобразование типов.
var decimal float64 = float64(number)
var another int = int(decimal)
```

TS:

```ts
const number: number = 10;
const decimal = Number(number);
```

В Go нельзя напрямую складывать `int` и `float64`.

```go
a := 10
b := 2.5

result := float64(a) + b
```

# **3. Функции**

## **10. Параметры, область видимости и return**

```go
// name — параметр.
// string — тип параметра.
// string после скобок — возвращаемый тип.
func greet(name string) string {
    return "Hello, " + name
}

func main() {
    message := greet("Alex")
    fmt.Println(message)
}
```

TS:

```ts
function greet(name: string): string {
    return "Hello, " + name;
}
```

Область видимости:

- Переменная внутри функции доступна только внутри неё.
- Переменная пакета доступна всем файлам того же пакета.
- Вложенные блоки имеют собственную область видимости.

## **11. Передача по значению, несколько return и функции как значения**

В Go аргументы по умолчанию передаются по значению — копируется значение переменной.

```go
func change(x int) {
    x = 100
}

func main() {
    a := 10
    change(a)

    fmt.Println(a) // 10
}
```

Несколько возвращаемых значений:

```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("division by zero")
    }

    return a / b, nil
}

result, err := divide(10, 2)
```

TS:

```ts
function divide(a: number, b: number): [number, Error | null] {
    if (b === 0) return [0, new Error("Division by zero")];
    return [a / b, null];
}
```

Функции — тоже значения:

```go
func main() {
    operation := func(a, b int) int {
        return a + b
    }

    fmt.Println(operation(2, 3))
}
```

TS:

```ts
const operation = (a: number, b: number) => a + b;
```

## **12. Публичные и приватные функции**

В Go нет `public` / `private`.

```go
func GetUser() {} // Публичная функция
func getUser() {} // Приватная функция
```

Правило:

- Заглавная первая буква — экспортируется из пакета.
- Строчная первая буква — доступна только внутри пакета.

TS-аналог — `export` и отсутствие экспорта.

# **4. Условия и циклы**

## **13. if / else**

```go
age := 25

if age >= 18 {
    fmt.Println("Adult")
} else {
    fmt.Println("Child")
}
```

Особенности:

- Скобки вокруг условия не нужны.
- Фигурные скобки обязательны.
- Нет `if (condition)`.

Можно объявлять переменную прямо в условии:

```go
if age := 25; age >= 18 {
    fmt.Println(age)
}
```

## **14. AND, OR, NOT**

```go
age := 25
isAdmin := true

if age >= 18 && isAdmin {
    fmt.Println("Access granted")
}

if age < 18 || isAdmin {
    fmt.Println("Condition passed")
}

if !isAdmin {
    fmt.Println("Not admin")
}
```

| Go     | TS     |
| ------ | ------ |
| `&&`   | `&&`   |
| `\|\|` | `\|\|` |
| `!`    | `!`    |

Работает short-circuit evaluation: правая часть не вычисляется, если результат уже известен.

## **15. Цикл for**

В Go только один вид цикла — `for`.

```go
// Классический цикл.
for i := 0; i < 5; i++ {
    fmt.Println(i)
}

// Бесконечный цикл.
for {
    fmt.Println("Running")
    break
}

// Условный цикл.
i := 0
for i < 5 {
    i++
}

// Пропуск итерации.
for i := 0; i < 10; i++ {
    if i == 5 {
        continue
    }
}
```

TS: `for`, `while`, `do while` — в Go всё заменяет `for`.

## **16. for range**

Перебор массива или слайса:

```go
names := []string{"Alex", "John", "Mike"}

for index, name := range names {
    fmt.Println(index, name)
}
```

Только значение:

```go
for _, name := range names {
    fmt.Println(name)
}
```

`_` — игнорирование значения.

Перебор строки:

```go
for index, char := range "Hello" {
    fmt.Println(index, char)
}
```

`char` здесь имеет тип `rune`.

Перебор map:

```go
users := map[string]int{
    "Alex": 25,
    "John": 30,
}

for name, age := range users {
    fmt.Println(name, age)
}
```

## **17. Вложенные циклы и массивы**

```go
matrix := [2][2]int{
    {1, 2},
    {3, 4},
}

for _, row := range matrix {
    for _, value := range row {
        fmt.Println(value)
    }
}
```

Массив — фиксированная длина. Слайс — динамическая длина.

## **18. Switch**

```go
status := 200

switch status {
case 200:
    fmt.Println("OK")
case 404:
    fmt.Println("Not found")
case 500, 502, 503:
    fmt.Println("Server error")
default:
    fmt.Println("Unknown")
}
```

В Go не нужно писать `break` после каждого `case` — выход происходит автоматически.

Можно использовать диапазоны через условия:

```go
switch {
case age < 18:
    fmt.Println("Child")
case age < 65:
    fmt.Println("Adult")
default:
    fmt.Println("Senior")
}
```

## **19. fallthrough, type switch и проверка типов**

`fallthrough` принудительно запускает следующий `case`, даже если его условие не совпадает.

```go
switch number {
case 1:
    fmt.Println("One")
    fallthrough
case 2:
    fmt.Println("Two")
}
```

Type switch — проверка типа интерфейсного значения:

```go
func check(value any) {
    switch v := value.(type) {
    case string:
        fmt.Println("String:", v)
    case int:
        fmt.Println("Int:", v)
    default:
        fmt.Println("Unknown type")
    }
}
```

## **20. Практика: обработка действий через switch**

```go
func handleAction(action string) {
    switch action {
    case "create":
        fmt.Println("Creating...")
    case "update":
        fmt.Println("Updating...")
    case "delete":
        fmt.Println("Deleting...")
    default:
        fmt.Println("Unknown action")
    }
}
```

Аналогия — `switch` в JS или обработчик `action.type` в Redux.

# **5. Массивы, слайсы и map**

## **21. Массивы и слайсы**

Массив — фиксированная длина:

```go
// Массив из 3 элементов.
numbers := [3]int{10, 20, 30}
```

Слайс — динамический массив. Используется гораздо чаще:

```go
// Создание слайса.
numbers := []int{10, 20, 30}

// Добавление элемента.
numbers = append(numbers, 40)

// Длина.
fmt.Println(len(numbers))

// Вместимость.
fmt.Println(cap(numbers))

// Доступ по индексу.
fmt.Println(numbers[0])

// Срез.
fmt.Println(numbers[1:3])
```

TS:

```ts
const numbers: number[] = [10, 20, 30];

numbers.push(40);
numbers.length;
numbers[0];
numbers.slice(1, 3);
```

## **22. Копирование и удаление элементов**

Копирование слайса:

```go
original := []int{1, 2, 3}

copySlice := make([]int, len(original))
copy(copySlice, original)
```

Удаление элемента по индексу:

```go
numbers := []int{10, 20, 30, 40}

index := 1

numbers = append(
    numbers[:index],
    numbers[index+1:]...,
)

// [10, 30, 40]
```

`...` — распаковка элементов слайса.

Важно: `copy` копирует элементы, а не создаёт глубокую копию вложенных объектов.

## **23. Как слайсы устроены в памяти**

Слайс — это не сам массив, а небольшая структура, содержащая:

- Pointer — указатель на массив.
- Length — количество элементов.
- Capacity — вместимость до необходимости расширения.

```go
numbers := make([]int, 3, 5)

fmt.Println(len(numbers)) // 3
fmt.Println(cap(numbers)) // 5
```

Важная особенность:

```go
a := []int{1, 2, 3}
b := a

b[0] = 100

fmt.Println(a[0]) // 100
```

`a` и `b` ссылаются на один underlying array.

Если `append` превышает capacity, Go может выделить новый массив.

## **24. Map: создание, чтение, запись, удаление**

Map — коллекция ключ/значение.

TS-аналог: `Map` или объект.

```go
// Создание.
users := make(map[string]int)

// Запись.
users["Alex"] = 25
users["John"] = 30

// Чтение.
age := users["Alex"]

// Проверка существования ключа.
age, exists := users["Mike"]

if exists {
    fmt.Println(age)
}

// Удаление.
delete(users, "Alex")

// Количество элементов.
fmt.Println(len(users))
```

Инициализация сразу:

```go
users := map[string]int{
    "Alex": 25,
    "John": 30,
}
```

TS:

```ts
const users = new Map<string, number>();

users.set("Alex", 25);
users.get("Alex");
users.has("Alex");
users.delete("Alex");
```

## **25. Как устроен map: бакеты и Swiss Tables**

`map` — хеш-таблица.

Упрощённо:

1. Go вычисляет hash ключа.
2. По hash определяет место хранения.
3. Находит нужный ключ и значение.
4. При совпадении hash дополнительно проверяет ключ.

В современных версиях Go используется реализация на основе Swiss Tables (начиная с Go 1.24).

Важно:

- Порядок обхода map не гарантирован.
- Map нельзя безопасно одновременно читать и изменять из разных goroutine без синхронизации.
- Нулевое значение map — `nil`, в неё нельзя записывать, пока она не инициализирована.

```go
var users map[string]int

// users["Alex"] = 25 // Panic!
users = make(map[string]int)
users["Alex"] = 25
```

# **6. Указатели**

## **26. Указатели: nil, & и \***

Указатель хранит адрес переменной в памяти.

```go
number := 10

// & — получить адрес переменной.
pointer := &number

// * — получить значение по адресу.
fmt.Println(*pointer) // 10

// Изменяем исходную переменную.
*pointer = 20

fmt.Println(number) // 20
```

TS не предоставляет прямой работы с указателями.

Ближайшая аналогия — передача объекта по ссылке, но это не одно и то же.

```go
var pointer *int

fmt.Println(pointer) // nil
```

`nil` — отсутствие значения для указателей, map, slices, interfaces, channels и функций.

Нельзя разыменовывать nil-указатель:

```go
// *pointer // Panic
```

## **27. Ссылочные типы и правила указателей**

В Go важно различать:

- Слайсы — содержат ссылку на массив.
- Map — ссылочная структура.
- Channel — ссылочный тип.
- Указатели — явные адреса.
- Struct и обычные числа — при передаче копируются.

```go
func update(user *User) {
    user.Name = "John"
}
```

Здесь передаётся копия указателя, но он указывает на исходную структуру.

**Важно:** Go всегда передаёт аргументы по значению. Даже указатель передаётся как копируемое значение.

# **7. Функции: advanced**

## **28. Вариативные и анонимные функции**

Variadic function — функция с переменным количеством аргументов.

```go
func sum(numbers ...int) int {
    result := 0

    for _, number := range numbers {
        result += number
    }

    return result
}

sum(1, 2, 3)
sum(1, 2, 3, 4, 5)
```

TS:

```ts
function sum(...numbers: number[]): number {
    return numbers.reduce((a, b) => a + b, 0);
}
```

Анонимная функция:

```go
func() {
    fmt.Println("Anonymous function")
}()
```

Функция создаётся и сразу вызывается.

## **29. Замыкания, callback и функции высшего порядка**

Замыкание — функция, которая запоминает переменные внешней области видимости.

```go
func counter() func() int {
    count := 0

    return func() int {
        count++
        return count
    }
}

func main() {
    next := counter()

    fmt.Println(next()) // 1
    fmt.Println(next()) // 2
    fmt.Println(next()) // 3
}
```

TS:

```ts
function counter() {
    let count = 0;

    return () => ++count;
}
```

Callback:

```go
func process(callback func(string)) {
    callback("Hello")
}

func main() {
    process(func(message string) {
        fmt.Println(message)
    })
}
```

Аналогия с React:

```jsx
<button onClick={() => console.log("Clicked")}>
    Click
</button>
```

# **8. Обработка ошибок**

## **30. error и базовые паттерны**

В Go ошибки — обычные возвращаемые значения.

```go
func getUser(id int) (string, error) {
    if id <= 0 {
        return "", fmt.Errorf("invalid user ID")
    }

    return "Alex", nil
}
```

Обработка:

```go
user, err := getUser(1)

if err != nil {
    fmt.Println("Error:", err)
    return
}

fmt.Println(user)
```

TS-аналог — `try/catch`, но подход другой.

В Go обычно не бросают исключения для обычных ошибок. Их возвращают через `error`.

## **31. Создание, wrapping и цепочки ошибок**

Создание ошибки:

```go
err := errors.New("something went wrong")
```

Форматированная ошибка:

```go
err := fmt.Errorf("user %d not found", 10)
```

Wrapping — оборачивание исходной ошибки:

```go
func getUser() error {
    err := errors.New("database connection failed")

    return fmt.Errorf("getUser: %w", err)
}
```

`%w` сохраняет исходную ошибку в цепочке.

## **32. errors.Is, errors.As и типы ошибок**

`errors.Is` — проверка, содержит ли цепочка конкретную ошибку.

```go
var ErrNotFound = errors.New("not found")

err := fmt.Errorf("get user: %w", ErrNotFound)

if errors.Is(err, ErrNotFound) {
    fmt.Println("User not found")
}
```

`errors.As` — поиск ошибки конкретного типа:

```go
type ValidationError struct {
    Message string
}

func (e *ValidationError) Error() string {
    return e.Message
}

var validationErr *ValidationError

if errors.As(err, &validationErr) {
    fmt.Println(validationErr.Message)
}
```

Аналогия: собственные классы ошибок в TS, но без наследования классов.

## **33. Defer: принцип работы, LIFO и ловушки**

`defer` откладывает выполнение функции до завершения текущей функции.

```go
func main() {
    defer fmt.Println("Third")

    fmt.Println("First")
    fmt.Println("Second")
}
```

Вывод:

```text
First
Second
Third
```

LIFO — Last In, First Out.

```go
defer fmt.Println("A")
defer fmt.Println("B")
defer fmt.Println("C")

// C, B, A
```

Важно: аргументы `defer` вычисляются в момент объявления.

```go
x := 10

defer fmt.Println(x)

x = 20

// Выведет 10
```

## **34. Практическое применение defer**

Чаще всего используется для освобождения ресурсов:

```go
file, err := os.Open("data.txt")

if err != nil {
    return
}

defer file.Close()

// Работа с файлом.
```

Другие применения:

- Закрытие соединений.
- Освобождение mutex.
- Завершение транзакций при ошибке.
- Логирование времени выполнения.

## **35. Panic и recover**

`panic` — аварийное завершение текущего выполнения с раскруткой стека.

```go
func main() {
    panic("Something went wrong")
}
```

`recover` позволяет перехватить panic, но работает только внутри отложенной функции.

```go
func safeExecute() {
    defer func() {
        if err := recover(); err != nil {
            fmt.Println("Recovered:", err)
        }
    }()

    panic("Unexpected error")
}
```

Важно:

- `panic` не заменяет обычную обработку ошибок.
- `recover` перехватывает panic только в той же goroutine.
- Обычно используется на границах приложения: HTTP middleware, worker и т. д.

# **9. Структуры и методы**

## **36. Структуры: объявление, создание и композиция**

В Go нет классов как в TS/JS. Вместо них используются `struct`.

```go
type User struct {
    Name  string
    Age   int
    Email string
}

func main() {
    user := User{
        Name:  "Alex",
        Age:   25,
        Email: "alex@mail.com",
    }

    fmt.Println(user.Name)
}
```

TS:

```ts
interface User {
    name: string;
    age: number;
    email: string;
}

const user: User = {
    name: "Alex",
    age: 25,
    email: "alex@mail.com",
};
```

Композиция структур:

```go
type Address struct {
    City string
}

type User struct {
    Name    string
    Address Address
}
```

Можно использовать embedding:

```go
type User struct {
    Name string
    Address
}

// user.City — доступ напрямую
```

Embedding похож на композицию, но с продвижением полей и методов. Это не классическое наследование.

## **37. Методы и работа со структурами**

Метод — функция, привязанная к типу.

```go
type User struct {
    Name string
}

// Value receiver.
func (u User) SayHello() {
    fmt.Println("Hello,", u.Name)
}

// Pointer receiver.
func (u *User) Rename(name string) {
    u.Name = name
}

func main() {
    user := User{Name: "Alex"}

    user.SayHello()
    user.Rename("John")
}
```

Разница:

- `User` — получает копию структуры.
- `*User` — получает указатель на исходную структуру.

## **38. Конструкторы**

В Go нет встроенного `constructor`.

Обычно создают функцию `New...`.

```go
type User struct {
    Name string
    Age  int
}

func NewUser(name string, age int) *User {
    return &User{
        Name: name,
        Age:  age,
    }
}

func main() {
    user := NewUser("Alex", 25)
}
```

TS-аналог — `constructor()` в классе или фабричная функция.

# **10. Интерфейсы**

## **39. Интерфейсы и неявная реализация**

Интерфейс описывает поведение — набор методов.

```go
type Speaker interface {
    Speak() string
}
```

Тип реализует интерфейс автоматически, если у него есть необходимые методы.

```go
type Dog struct{}

func (d Dog) Speak() string {
    return "Woof"
}

type Cat struct{}

func (c Cat) Speak() string {
    return "Meow"
}
```

Никакого `implements` писать не нужно.

TS:

```ts
interface Speaker {
    speak(): string;
}

class Dog implements Speaker {
    speak() {
        return "Woof";
    }
}
```

## **40. Полиморфизм и интерфейсы в функциях**

```go
func makeSound(s Speaker) {
    fmt.Println(s.Speak())
}

func main() {
    makeSound(Dog{})
    makeSound(Cat{})
}
```

Одна функция работает с разными типами, если они удовлетворяют интерфейсу.

Аналогия — dependency injection и полиморфизм в TypeScript.

## **41. Any, type assertion и type switch**

`any` — алиас для `interface{}`. Может хранить значение любого типа.

```go
var value any

value = "Hello"
value = 123
value = true
```

Type assertion — извлечение конкретного типа:

```go
var value any = "Hello"

text, ok := value.(string)

if ok {
    fmt.Println(text)
}
```

Если не использовать `ok` и тип не совпадает, будет panic.

Type switch:

```go
func printValue(value any) {
    switch v := value.(type) {
    case string:
        fmt.Println("String:", v)
    case int:
        fmt.Println("Number:", v)
    default:
        fmt.Println("Unknown")
    }
}
```

TS-аналог — `typeof`, `instanceof`, type guards.

## **42. Композиция интерфейсов, fmt.Stringer и error**

Интерфейсы можно объединять:

```go
type Reader interface {
    Read() string
}

type Writer interface {
    Write(string)
}

type ReadWriter interface {
    Reader
    Writer
}
```

`fmt.Stringer` — стандартный интерфейс:

```go
type Stringer interface {
    String() string
}
```

Пример:

```go
type User struct {
    Name string
}

func (u User) String() string {
    return "User: " + u.Name
}

func main() {
    user := User{Name: "Alex"}

    fmt.Println(user)
}
```

Если тип реализует `String() string`, `fmt` использует этот метод для форматирования.

`error` тоже интерфейс:

```go
type error interface {
    Error() string
}
```

## **43. Главная проблема nil-интерфейсов**

Очень важная особенность Go.

```go
var p *User = nil

var value any = p

fmt.Println(value == nil) // false
```

Почему?

Интерфейс состоит из двух частей:

- Dynamic type — фактический тип.
- Dynamic value — фактическое значение.

В примере тип есть (`*User`), а значение — `nil`. Поэтому весь интерфейс не равен `nil`.

Это частая причина ошибок при возврате `error` из функций.

Плохой вариант:

```go
func getError() error {
    var err *MyError = nil
    return err // Возвращается не nil-интерфейс
}
```

Правильный вариант:

```go
func getError() error {
    return nil
}
```

# **11. Конкурентность (Concurrency)**

Одна из самых интересных возможностей Go.

## **44. Горутины и каналы**

Goroutine — лёгкая задача, которую Go runtime может выполнять конкурентно.

```go
func sayHello() {
    fmt.Println("Hello")
}

func main() {
    go sayHello() // Запускаем goroutine

    time.Sleep(time.Second)
}
```

`go` запускает функцию конкурентно, не блокируя текущую.

TS-аналог — частично `Promise`, но goroutine гораздо ближе к лёгкому потоку выполнения.

Каналы (channels) — способ обмена данными между goroutines.

```go
func main() {
    ch := make(chan string)

    go func() {
        ch <- "Hello from goroutine"
    }()

    message := <-ch

    fmt.Println(message)
}
```

Операции:

- `ch <- value` — отправить.
- `value := <-ch` — получить.
- `close(ch)` — закрыть канал.

Буферизированный канал:

```go
ch := make(chan int, 3)

ch <- 10
ch <- 20
ch <- 30
```

## **45. Синхронизация, мьютексы и Worker Pool**

Mutex защищает общие данные от одновременного изменения.

```go
var (
    counter int
    mu      sync.Mutex
)

func increment() {
    mu.Lock()
    defer mu.Unlock()

    counter++
}
```

`Lock()` — блокировка.

`Unlock()` — снятие блокировки.

Worker Pool — несколько workers обрабатывают задачи из общего канала.

```go
func worker(id int, jobs <-chan int, results chan<- int) {
    for job := range jobs {
        fmt.Println("Worker:", id)

        results <- job * 2
    }
}

func main() {
    jobs := make(chan int, 5)
    results := make(chan int, 5)

    // Запускаем 3 workers.
    for i := 1; i <= 3; i++ {
        go worker(i, jobs, results)
    }

    // Отправляем задачи.
    for i := 1; i <= 5; i++ {
        jobs <- i
    }

    close(jobs)

    // Получаем результаты.
    for i := 0; i < 5; i++ {
        fmt.Println(<-results)
    }
}
```

TS-аналог — очередь задач и пул Web Workers, но модель Go проще для серверной конкурентности.

## **46. Context: управление выполнением и отменой операций**

`context.Context` — передача дедлайнов, отмены и request-scoped значений между функциями.

```go
func doWork(ctx context.Context) error {
    select {
    case <-time.After(5 * time.Second):
        fmt.Println("Work completed")
        return nil

    case <-ctx.Done():
        return ctx.Err()
    }
}

func main() {
    ctx, cancel := context.WithTimeout(
        context.Background(),
        2*time.Second,
    )
    defer cancel()

    err := doWork(ctx)

    if err != nil {
        fmt.Println(err)
    }
}
```

Основные методы:

- `context.Background()` — корневой контекст.
- `context.WithCancel()` — отмена вручную.
- `context.WithTimeout()` — ограничение времени.
- `context.WithDeadline()` — конкретный дедлайн.
- `ctx.Done()` — канал отмены.
- `ctx.Err()` — причина отмены.

TS-аналог — `AbortController` + `AbortSignal`.

# **12. HTTP Backend**

## **47. Как устроен HTTP-сервер: handlers и endpoints**

В Go есть встроенная библиотека `net/http`.

Handler — функция, которая обрабатывает HTTP-запрос.

```go
package main

import (
    "fmt"
    "net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello from Go!")
}

func main() {
    // Регистрируем endpoint.
    http.HandleFunc("/hello", helloHandler)

    // Запускаем сервер.
    http.ListenAndServe(":8080", nil)
}
```

Открываешь `localhost:8080/hello`.

Аналогия с Express:

```js
app.get("/hello", (req, res) => {
    res.send("Hello from Node!");
});
```

## **48. Архитектура backend: handler, service, repository**

Одна из распространённых архитектур Go-приложений.

**Handler**

HTTP, request, response, validation

**Service**

Бизнес-логика, правила, сценарии

**Repository**

SQL, работа с базой данных

**Database**

PostgreSQL

Пример разделения:

```go
// Handler — принимает HTTP-запрос.
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
    user, err := h.service.GetUser(r.Context(), 1)

    if err != nil {
        http.Error(w, "Not found", http.StatusNotFound)
        return
    }

    json.NewEncoder(w).Encode(user)
}

// Service — бизнес-логика.
func (s *UserService) GetUser(ctx context.Context, id int) (User, error) {
    return s.repo.GetUser(ctx, id)
}

// Repository — обращение к БД.
func (r *UserRepository) GetUser(ctx context.Context, id int) (User, error) {
    // SQL query
    return User{}, nil
}
```

Главная идея:

- Handler не должен содержать сложную бизнес-логику.
- Service не должен зависеть от HTTP.
- Repository отвечает за хранение и получение данных.

## **49. JSON, ответы и ошибки HTTP API**

Структура для JSON:

```go
type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}
```

`json` tags — правила сериализации.

TS-аналог — интерфейс и сериализация через `JSON.stringify`.

Отправка JSON:

```go
func handler(w http.ResponseWriter, r *http.Request) {
    user := User{
        ID:   1,
        Name: "Alex",
    }

    w.Header().Set("Content-Type", "application/json")

    w.WriteHeader(http.StatusOK)

    json.NewEncoder(w).Encode(user)
}
```

Чтение JSON:

```go
func handler(w http.ResponseWriter, r *http.Request) {
    var user User

    err := json.NewDecoder(r.Body).Decode(&user)

    if err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }

    fmt.Println(user.Name)
}
```

Основные HTTP-коды:

| Код | Значение              |
| --- | --------------------- |
| 200 | OK                    |
| 201 | Created               |
| 204 | No Content            |
| 400 | Bad Request           |
| 401 | Unauthorized          |
| 403 | Forbidden             |
| 404 | Not Found             |
| 409 | Conflict              |
| 500 | Internal Server Error |

## **50. Логирование, трейсинг и recovery**

Логирование — запись событий приложения.

```go
import "log/slog"

slog.Info("User created", "user_id", 123)

slog.Error("Database error", "error", err)
```

`log/slog` — стандартная библиотека структурированного логирования.

Tracing — отслеживание одного запроса через разные компоненты приложения.

Например:

```text
HTTP Request
    ↓
Handler
    ↓
Service
    ↓
Repository
    ↓
PostgreSQL
```

Для распределённого трейсинга часто используют OpenTelemetry.

Recovery middleware:

```go
func recovery(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if err := recover(); err != nil {
                slog.Error("Panic recovered", "error", err)
                http.Error(w, "Internal Server Error", 500)
            }
        }()

        next.ServeHTTP(w, r)
    })
}
```

Recovery позволяет не допустить падения всего HTTP-сервера из-за panic в обработчике. На практике также нужны stack trace и логирование.

## **51. Graceful Shutdown и таймауты HTTP-сервера**

Graceful Shutdown — корректное завершение сервера:

1. Перестать принимать новые соединения.
2. Дать текущим запросам завершиться.
3. Закрыть ресурсы.

```go
server := &http.Server{
    Addr:         ":8080",
    Handler:      mux,
    ReadTimeout:  5 * time.Second,
    WriteTimeout: 10 * time.Second,
    IdleTimeout:  60 * time.Second,
}

go func() {
    if err := server.ListenAndServe(); err != nil &&
        !errors.Is(err, http.ErrServerClosed) {
        log.Fatal(err)
    }
}()

// При получении сигнала завершения:
ctx, cancel := context.WithTimeout(
    context.Background(),
    10*time.Second,
)
defer cancel()

server.Shutdown(ctx)
```

В полноценном приложении нужно ещё настроить получение системных сигналов через `os/signal`.

# **13. PostgreSQL и работа с БД**

## **52. Драйверы, SQLC и ORM**

Три популярных подхода к работе с PostgreSQL.

| Инструмент     | Для чего                          |
| -------------- | --------------------------------- |
| `pgx`          | PostgreSQL-драйвер                |
| `database/sql` | Стандартный интерфейс работы с БД |
| `sqlc`         | Генерация Go-кода из SQL          |
| `GORM`         | ORM                               |
| `Ent`          | ORM с генерацией кода             |

Мои пояснения:

- `pgx` — хороший выбор для прямой работы с PostgreSQL.
- `sqlc` — пишешь SQL, получаешь типизированный Go-код.
- `GORM` — подход с моделями и ORM, ближе к Prisma / TypeORM.

Пример SQL:

```sql
SELECT id, name
FROM users
WHERE id = $1;
```

SQLC генерирует типизированную функцию на основании SQL-запроса и схемы БД.

## **53. Подключение к БД, пул соединений и CRUD**

Пример через `database/sql` и драйвер `pgx`:

```go
import (
    "database/sql"
    _ "github.com/jackc/pgx/v5/stdlib"
)

func connectDB() (*sql.DB, error) {
    db, err := sql.Open(
        "pgx",
        "postgres://user:password@localhost:5432/app",
    )

    if err != nil {
        return nil, err
    }

    // Проверяем реальное соединение.
    if err := db.Ping(); err != nil {
        db.Close()
        return nil, err
    }

    return db, nil
}
```

`sql.DB` — не одно соединение, а пул соединений.

CRUD:

```go
// CREATE
_, err := db.Exec(
    "INSERT INTO users (name) VALUES ($1)",
    "Alex",
)

// READ
var name string

err = db.QueryRow(
    "SELECT name FROM users WHERE id = $1",
    1,
).Scan(&name)

// UPDATE
_, err = db.Exec(
    "UPDATE users SET name = $1 WHERE id = $2",
    "John", 1,
)

// DELETE
_, err = db.Exec(
    "DELETE FROM users WHERE id = $1",
    1,
)
```

`Exec` — запрос без возвращаемых строк.

`Query` — получение нескольких строк.

`QueryRow` — получение одной строки.

## **54. Ошибки БД и их маппинг в приложение**

Ошибки БД не нужно напрямую отдавать клиенту.

Пример:

```go
user, err := repo.GetUser(ctx, id)

if errors.Is(err, sql.ErrNoRows) {
    return User{}, ErrUserNotFound
}

if err != nil {
    return User{}, fmt.Errorf("get user: %w", err)
}
```

Далее Handler преобразует ошибку в HTTP-ответ:

```go
if errors.Is(err, ErrUserNotFound) {
    http.Error(w, "User not found", 404)
    return
}
```

Идея: Repository знает про БД, Service — про бизнес-ошибки, Handler — про HTTP-коды.

## **55. Context, транзакции и Query Builder**

Context:

```go
rows, err := db.QueryContext(
    ctx,
    "SELECT id, name FROM users",
)
```

Позволяет отменить запрос при отмене контекста или превышении дедлайна.

Транзакция:

```go
tx, err := db.BeginTx(ctx, nil)

if err != nil {
    return err
}

// Выполняем запросы через tx.
_, err = tx.ExecContext(ctx,
    "UPDATE accounts SET balance = balance - $1 WHERE id = $2",
    100, 1,
)

if err != nil {
    tx.Rollback()
    return err
}

// Подтверждаем транзакцию.
return tx.Commit()
```

Транзакция гарантирует атомарность группы операций.

Важно: запросы внутри транзакции выполняются через `tx`, а не через `db`.

## **56. Squirrel, SQL-инъекции и безопасные запросы**

Squirrel — Query Builder для построения SQL-запросов.

```go
query, args, err := sq.
    Select("id", "name").
    From("users").
    Where(sq.Eq{"id": 10}).
    ToSql()
```

Получаем SQL и аргументы отдельно.

SQL-инъекция — когда пользовательский ввод превращается в часть SQL-кода.

Опасно

```go
query := "SELECT * FROM users WHERE name = '" + name + "'"
```

Безопасно

```go
query := "SELECT * FROM users WHERE name = $1"

rows, err := db.Query(query, name)
```

Правило: никогда не склеивать пользовательские значения с SQL. Использовать placeholders и параметры.

Важно: placeholders не параметризуют имена таблиц и колонок. Для динамических идентификаторов нужна белая список разрешённых значений.

## **57. Миграции: golang-migrate и Goose**

Миграции — управление изменениями схемы БД через файлы.

Пример:

```text
migrations/
    001_create_users.up.sql
    001_create_users.down.sql
    002_add_email.up.sql
    002_add_email.down.sql
```

`up` — применить изменение.

`down` — откатить изменение.

Пример SQL:

```sql
-- 001_create_users.up.sql

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL
);
```

Инструменты:

- `golang-migrate`
- `Goose`

Аналогия — Prisma Migrate в TypeScript.

Миграции должны храниться в Git вместе с кодом приложения.

# **14. Какие навыки нужны Go Backend Developer**

## **58. Что нужно знать для работы**

Я бы разделил знания на несколько уровней.

Обязательно

**Go Core**

- Типы, переменные, функции.
- Struct, methods, interfaces.
- Pointers, slices, maps.
- Error handling.
- Goroutines, channels, mutex.
- Context, defer.

Обязательно

**Backend**

- HTTP, REST API.
- Middleware.
- JSON.
- Authentication / Authorization.
- Handler / Service / Repository.
- Валидация данных.

Обязательно

**Database**

- PostgreSQL.
- SQL: JOIN, GROUP BY, индексы.
- Транзакции.
- Connection Pool.
- Миграции.
- Query Builder / SQLC.

Следующий уровень

**Инфраструктура**

- Docker.
- Linux.
- CI/CD.
- Redis.
- Kafka / RabbitMQ.
- Kubernetes.

Продвинутый уровень

**Production**

- Unit / Integration tests.
- Benchmarking.
- Profiling (pprof).
- Observability.
- OpenTelemetry.
- Graceful Shutdown.
- Distributed systems.

## **Полезные команды Go**

На практике постоянно пригодятся:

```bash
go run .                 # Запуск проекта
go build ./...           # Сборка всех пакетов
go test ./...            # Все тесты
go test -race ./...      # Поиск data races
go test -cover ./...     # Покрытие тестами
go fmt ./...             # Форматирование
go vet ./...             # Статический анализ
go mod tidy              # Зависимости
go get package           # Установка зависимости
go doc fmt.Println       # Документация
```

# **Что особенно важно именно при переходе с React/TS на Go**

Я бы выделил 7 вещей, на которых стоит сфокусироваться:

| В TS/React           | В Go                                      |
| -------------------- | ----------------------------------------- |
| `interface`, `type`  | `struct`, `interface`                     |
| `Promise`            | Goroutines + Channels (не полные аналоги) |
| `try/catch`          | `error` + `if err != nil`                 |
| `Array`              | Slice                                     |
| `Map`                | Map                                       |
| `AbortController`    | Context                                   |
| Express middleware   | `net/http` middleware                     |
| Prisma               | GORM / Ent / SQLC                         |
| Dependency Injection | Interfaces + composition                  |

**Моя рекомендация по приоритетам:** не трать слишком много времени на изучение всех возможностей языка в отрыве от практики.

Лучше научиться самостоятельно написать backend-приложение:

1. REST API на Go.
2. PostgreSQL + SQLC или pgx.
3. Регистрация и авторизация пользователей.
4. JWT.
5. Middleware.
6. Docker.
7. Тесты.
8. Redis и кеширование.
9. Goroutines и Worker Pool.

И ещё один важный момент: не пытайся переносить архитектуру React-приложения один в один в Go. В Go обычно ценится простая композиция, небольшие интерфейсы и явная передача зависимостей.

**Цель — научиться писать production-ready backend, а не просто знать синтаксис Go.**
