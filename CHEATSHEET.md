```go
// ============================================================
//                    GO (GOLANG) CHEATSHEET
// ============================================================

// -------------------- 1. ОСНОВА --------------------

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

// Комментарии:
// Однострочный комментарий
/*
   Многострочный комментарий
*/

// Go автоматически расставляет ; в конце некоторых строк.
// Обычно точки с запятой писать не нужно.


// -------------------- 2. ПЕРЕМЕННЫЕ --------------------

// Полное объявление
var name string = "Alex"
var age int = 25

// Вывод типа автоматически
var city = "Moscow"

// Короткое объявление (только внутри функций)
count := 10

// Несколько переменных
var (
    a int = 10
    b string = "hello"
    c bool = true
)

// Константы
const Pi = 3.14
const AppName = "MyApp"

// Группировка констант
const (
    StatusOK = 200
    StatusError = 500
)

// iota — автоматическая нумерация констант
const (
    Sunday = iota // 0
    Monday        // 1
    Tuesday       // 2
)


// -------------------- 3. ТИПЫ ДАННЫХ --------------------

// Целые числа:
// int, int8, int16, int32, int64
// uint, uint8, uint16, uint32, uint64
// byte = uint8
// rune = int32

// Числа с плавающей точкой:
// float32, float64

// Комплексные:
// complex64, complex128

// Другие:
// string
// bool

// Значения по умолчанию (zero values):
// int       -> 0
// float64   -> 0
// string    -> ""
// bool      -> false
// pointer   -> nil
// slice     -> nil
// map       -> nil
// interface -> nil

// Преобразование типов
var x int = 10
var y float64 = float64(x)
var z int = int(y)

// Строка в число и обратно:
// strconv.Atoi("123")
// strconv.Itoa(123)
// strconv.ParseFloat("3.14", 64)
// strconv.FormatFloat(3.14, 'f', 2, 64)


// -------------------- 4. УСЛОВИЯ --------------------

if age >= 18 {
    fmt.Println("Adult")
} else if age >= 12 {
    fmt.Println("Teenager")
} else {
    fmt.Println("Child")
}

// if с объявлением переменной
if n := 10; n > 5 {
    fmt.Println(n)
}

// switch
switch age {
case 18:
    fmt.Println("18")
case 25, 30:
    fmt.Println("25 or 30")
default:
    fmt.Println("Other")
}

// switch без выражения
switch {
case age < 18:
    fmt.Println("Minor")
case age >= 18:
    fmt.Println("Adult")
}

// type switch
var value any = "hello"

switch v := value.(type) {
case string:
    fmt.Println("String:", v)
case int:
    fmt.Println("Int:", v)
default:
    fmt.Println("Unknown:", v)
}


// -------------------- 5. ЦИКЛЫ --------------------

// Обычный for
for i := 0; i < 5; i++ {
    fmt.Println(i)
}

// Аналог while
i := 0
for i < 5 {
    i++
}

// Бесконечный цикл
for {
    break
}

// Перебор массива / slice
nums := []int{1, 2, 3}

for index, value := range nums {
    fmt.Println(index, value)
}

// Только значения
for _, value := range nums {
    fmt.Println(value)
}

// Перебор строки (по рунам)
for index, char := range "Hello" {
    fmt.Println(index, char)
}

// Перебор map
for key, value := range map[string]int{
    "apple":  10,
    "banana": 20,
} {
    fmt.Println(key, value)
}

// break — выход из цикла
// continue — следующая итерация


// -------------------- 6. ФУНКЦИИ --------------------

// Обычная функция
func sum(a int, b int) int {
    return a + b
}

// Одинаковые типы аргументов
func multiply(a, b int) int {
    return a * b
}

// Несколько возвращаемых значений
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("division by zero")
    }
    return a / b, nil
}

// Именованные возвращаемые значения
func getUser() (name string, age int) {
    name = "Alex"
    age = 25
    return
}

// Variadic — переменное количество аргументов
func printAll(values ...string) {
    for _, v := range values {
        fmt.Println(v)
    }
}

// Передача slice в variadic-функцию:
// printAll([]string{"a", "b"}...)

// Функция как значение
operation := func(a, b int) int {
    return a + b
}

// Замыкание (closure)
func counter() func() int {
    count := 0

    return func() int {
        count++
        return count
    }
}

// Анонимная функция
func() {
    fmt.Println("Anonymous function")
}()

// defer — выполнить при выходе из функции
func example() {
    defer fmt.Println("Second")
    defer fmt.Println("First")
    fmt.Println("Main")
}
// Вывод: Main, First, Second
// Несколько defer выполняются в обратном порядке.


// -------------------- 7. МАССИВЫ И SLICE --------------------

// Массив — фиксированная длина
var arr [3]int = [3]int{1, 2, 3}

// Автоматическое определение длины
arr2 := [...]int{1, 2, 3, 4}

// Slice — динамическая последовательность
nums2 := []int{1, 2, 3}

// Пустой slice
empty := []int{}

// Создание через make
s := make([]int, 5)    // len=5, cap=5
s2 := make([]int, 3, 10) // len=3, cap=10

// Длина и ёмкость
len(s)
cap(s)

// Добавление элементов
s = append(s, 10)
s = append(s, 20, 30)

// Объединение slice
s = append(s, s2...)

// Срезы [начало:конец]
part := nums2[1:3]
first := nums2[:2]
last := nums2[1:]

// Копирование
destination := make([]int, len(nums2))
copy(destination, nums2)

// Удаление элемента по индексу
index := 1
nums2 = append(nums2[:index], nums2[index+1:]...)

// Важно:
// Slice — это структура, ссылающаяся на базовый массив.
// Изменение элементов может влиять на другие slice,
// если они используют один базовый массив.


// -------------------- 8. MAP --------------------

// Создание map
users := map[string]int{
    "Alex": 25,
    "Bob":  30,
}

// Через make
ages := make(map[string]int)

// Добавление / изменение
users["John"] = 20

// Получение
ageValue := users["Alex"]

// Проверка существования ключа
value, exists := users["Bob"]
if exists {
    fmt.Println(value)
}

// Удаление
delete(users, "Bob")

// Количество элементов
len(users)

// Map нельзя сравнивать оператором ==,
// кроме сравнения с nil.


// -------------------- 9. СТРУКТУРЫ --------------------

type User struct {
    Name string
    Age  int
    Email string
}

// Создание
user := User{
    Name:  "Alex",
    Age:   25,
    Email: "alex@example.com",
}

// Доступ к полям
user.Name = "Bob"
fmt.Println(user.Age)

// Без указания имён полей
user2 := User{"Tom", 20, "tom@example.com"}

// Анонимная структура
point := struct {
    X, Y int
}{
    X: 10,
    Y: 20,
}

// Вложенные структуры
type Address struct {
    City string
}

type Person struct {
    Name string
    Address
}

// person.City доступно напрямую через embedding.


// -------------------- 10. МЕТОДЫ --------------------

// Метод структуры
func (u User) GetName() string {
    return u.Name
}

// Pointer receiver — изменение исходного объекта
func (u *User) SetAge(age int) {
    u.Age = age
}

// Использование:
// user.GetName()
// user.SetAge(30)

// Value receiver получает копию.
// Pointer receiver работает с указателем.


// -------------------- 11. УКАЗАТЕЛИ --------------------

// Создание указателя
number := 10
ptr := &number

// & — получить адрес
// * — разыменовать указатель

fmt.Println(*ptr) // 10

*ptr = 20
fmt.Println(number) // 20

// Создание указателя через new
p := new(int)
*p = 100

// nil — нулевой указатель
var nilPtr *int = nil

// Проверка
if nilPtr != nil {
    fmt.Println(*nilPtr)
}


// -------------------- 12. ИНТЕРФЕЙСЫ --------------------

// Интерфейс описывает набор методов
type Speaker interface {
    Speak() string
}

// Реализация интерфейса
type Dog struct{}

func (d Dog) Speak() string {
    return "Woof!"
}

type Cat struct{}

func (c Cat) Speak() string {
    return "Meow!"
}

// Функция принимает интерфейс
func makeSound(s Speaker) {
    fmt.Println(s.Speak())
}

// Использование
var animal Speaker = Dog{}
makeSound(animal)

// Пустой интерфейс — любое значение
var anything any = 123

// any — псевдоним interface{}

// Проверка типа через type assertion
var v any = "hello"

str, ok := v.(string)
if ok {
    fmt.Println(str)
}


// -------------------- 13. ОБРАБОТКА ОШИБОК --------------------

import "errors"

// Создание ошибки
err := errors.New("something went wrong")

// Форматированная ошибка
err = fmt.Errorf("user %d not found", 10)

// Проверка ошибки
if err != nil {
    fmt.Println("Error:", err)
}

// Возврат ошибки из функции
func read() (string, error) {
    return "", errors.New("read error")
}

// Обработка
result, err := read()
if err != nil {
    fmt.Println(err)
    return
}
fmt.Println(result)

// Оборачивание ошибки
err = fmt.Errorf("operation failed: %w", err)

// Проверка обёрнутой ошибки
if errors.Is(err, os.ErrNotExist) {
    fmt.Println("File does not exist")
}

// Извлечение конкретного типа ошибки
// errors.As(err, &target)

// panic — аварийное завершение
// recover — перехват panic (обычно через defer)


// -------------------- 14. GOROUTINES --------------------

// Запуск функции в отдельной goroutine
go func() {
    fmt.Println("Async execution")
}()

// Запуск именованной функции
// go myFunction()

// Goroutine — лёгкая конкурентная задача.


// -------------------- 15. CHANNELS --------------------

// Создание канала
ch := make(chan int)

// Буферизированный канал
buffered := make(chan int, 3)

// Отправка
go func() {
    ch <- 42
}()

// Получение
valueFromChannel := <-ch

// Закрытие канала
close(buffered)

// Проверка закрытия канала
v, ok := <-buffered
if !ok {
    fmt.Println("Channel closed")
}

// Перебор канала
for value := range buffered {
    fmt.Println(value)
}

// select — ожидание нескольких каналов
select {
case msg := <-ch:
    fmt.Println(msg)
case buffered <- 10:
    fmt.Println("Sent")
default:
    fmt.Println("No operation ready")
}

// Направления каналов
func sender(ch chan<- int) {
    ch <- 10
}

func receiver(ch <-chan int) {
    value := <-ch
    fmt.Println(value)
}


// -------------------- 16. SYNC --------------------

// Синхронизация goroutine
// import "sync"

var wg sync.WaitGroup

wg.Add(1)

go func() {
    defer wg.Done()
    fmt.Println("Working")
}()

wg.Wait()

// Mutex — защита общих данных
var mu sync.Mutex

mu.Lock()
// Критическая секция
mu.Unlock()

// Лучше использовать defer:
// mu.Lock()
// defer mu.Unlock()


// -------------------- 17. GENERICS --------------------

// Функция с параметром типа
func Max[T int | float64](a, b T) T {
    if a > b {
        return a
    }
    return b
}

// Использование
Max(10, 20)
Max(1.5, 2.5)

// Собственное ограничение
type Number interface {
    int | int64 | float64
}

func Sum[T Number](a, b T) T {
    return a + b
}

// ~int означает int и пользовательские типы,
// основанные на int.


// -------------------- 18. СТРОКИ --------------------

// Строки неизменяемы (immutable)
str := "Hello, Go!"

// Длина в байтах
len(str)

// Конкатенация
full := "Hello" + " " + "World"

// Доступ к байту
firstByte := str[0]

// Перебор символов Unicode
for _, r := range str {
    fmt.Printf("%c\n", r)
}

// Работа со строками
strings.Contains(str, "Go")
strings.HasPrefix(str, "Hello")
strings.HasSuffix(str, "!")
strings.ToUpper(str)
strings.ToLower(str)
strings.TrimSpace(str)
strings.ReplaceAll(str, "Go", "Golang")
strings.Split(str, ",")
strings.Join([]string{"a", "b"}, ",")

// rune — Unicode code point
runes := []rune("Привет")
len(runes)

// byte — отдельный байт
bytes := []byte("Hello")


// -------------------- 19. ФОРМАТИРОВАНИЕ --------------------

// fmt.Print
fmt.Print("Hello")

// fmt.Println
fmt.Println("Hello", "World")

// fmt.Printf
fmt.Printf("Name: %s, Age: %d\n", name, age)

// Основные спецификаторы:
// %v  — значение
// %+v — структура с именами полей
// %#v — Go-представление
// %T  — тип
// %s  — строка
// %d  — целое число
// %f  — float
// %.2f — 2 знака после запятой
// %t  — bool
// %p  — указатель
// %q  — строка в кавычках
// %x  — шестнадцатеричное представление


// -------------------- 20. ФАЙЛЫ --------------------

// import "os"

// Чтение файла целиком
data, err := os.ReadFile("file.txt")
if err != nil {
    fmt.Println(err)
}
fmt.Println(string(data))

// Запись файла
err = os.WriteFile("file.txt", []byte("Hello"), 0644)

// Создание файла
file, err := os.Create("new.txt")
if err != nil {
    return
}
defer file.Close()

file.WriteString("Hello, Go!")

// Открытие файла
file, err = os.Open("file.txt")
if err != nil {
    return
}
defer file.Close()


// -------------------- 21. ВРЕМЯ --------------------

// import "time"

now := time.Now()

// Форматирование времени
now.Format("2006-01-02 15:04:05")

// Парсинг времени
t, err := time.Parse("2006-01-02", "2025-01-01")

// Пауза
time.Sleep(time.Second)

// Длительность
time.Second
time.Minute
time.Hour


// -------------------- 22. ПАКЕТЫ И МОДУЛИ --------------------

// Создание модуля:
// go mod init example.com/myproject

// Загрузка зависимостей:
// go mod tidy

// Запуск:
// go run .

// Компиляция:
// go build

// Тестирование:
// go test ./...

// Форматирование:
// gofmt -w .

// Структура проекта:
// myproject/
// ├── go.mod
// ├── main.go
// ├── user/
// │   └── user.go
// └── utils/
//     └── utils.go

// Импорт своего пакета:
// import "example.com/myproject/user"

// Экспорт:
// Имя с большой буквы — доступно из других пакетов.
// Имя с маленькой буквы — доступно только внутри пакета.


// -------------------- 23. ПОЛЕЗНЫЕ КОНСТРУКЦИИ --------------------

// Проверка nil
if value == nil {
    fmt.Println("Nil")
}

// Пустой struct — не занимает места
var done = struct{}{}

// Пустой return
// Используется при именованных возвращаемых значениях.

// Лямбда / closure
func(x int) int {
    return x * 2
}(10)

// Метки циклов
outer:
for i := 0; i < 3; i++ {
    for j := 0; j < 3; j++ {
        if i == 1 {
            break outer
        }
    }
}

// init — выполняется при инициализации пакета
func init() {
    fmt.Println("Package initialized")
}


// -------------------- 24. ПОЛЕЗНЫЕ ПРАВИЛА GO --------------------

// 1. Неиспользуемые локальные переменные — ошибка компиляции.
// 2. Неиспользуемые импорты — ошибка компиляции.
// 3. В Go нет классов и наследования в привычном смысле.
// 4. Вместо наследования используется composition / embedding.
// 5. Интерфейсы реализуются неявно.
// 6. Нет тернарного оператора (? :).
// 7. Нет while — вместо него используется for.
// 8. Нет исключений try/catch — ошибки возвращаются явно.
// 9. defer выполняется при выходе из функции.
// 10. nil возможен для указателей, map, slice, каналов,
//     функций и интерфейсов.
// 11. Экспортируемые имена начинаются с заглавной буквы.
// 12. gofmt автоматически форматирует код.

// ============================================================
//                         END
// ============================================================
```