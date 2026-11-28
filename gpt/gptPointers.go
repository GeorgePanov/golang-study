package main

import "fmt"

func pointers() {
	// Задача №1. Изменение переменной
	// a := 10

	// change(&a)

	// fmt.Println(a)

	// Задача №2. Работа с адресом
	// a := 10
	// b := &a

	// *b = 20

	// c := &a
	// *c = 30

	// fmt.Println(a, *b, *c)

	// Задача №3. Проверка nil
	// num := 50
	// var ptr *int

	// ptr = &num

	// if ptr != nil {
	// 	fmt.Println(*ptr)
	// } else {
	// 	fmt.Println("Empty")
	// }

	// Задача №4. Изменение двух переменных
	// x := 10
	// y := 20

	// increase(&x, &y, 5)

	// fmt.Println(x, y)

	// Задача №5. Работа со структурой
	// user := UserInGPTPointers{
	// 	Name: "Alex",
	// 	Age:  25,
	// }

	// updateUser(&user, "Bob", 30)

	// fmt.Println(user)

	// Задача №6. Возврат указателя
	// movie := createMovie("Interstellar", 8.7)

	// movie.Rating = 9.0

	// fmt.Println(*movie)

	// Задача №7. Указатель на slice
	// nums := []int{1, 2, 3}
	// addNumber(&nums, 4)
	// fmt.Println(nums)

	// Задача №8. Variadic-функция
	// result := average(10, 20, 30)

	// if result != nil {
	// 	fmt.Println(*result) // 20
	// }

	// Задача №9. Замыкание
	// counter := makeCounter()

	// fmt.Println(counter()) // 1
	// fmt.Println(counter()) // 2
	// fmt.Println(counter()) // 3

	// Задача №10. Функция высшего порядка
	nums := []int{1, 2, 3}

	result := modifyNumbers(nums, func(n int) int {
		return n * 2
	})

	fmt.Println(result)
	// [2 4 6]

	fmt.Println(nums)
	// [1 2 3]
}

func change(x *int) {
	*x = 100
}

func increase(a *int, b *int, value int) {
	*a += value
	*b += value
}

type UserInGPTPointers struct {
	Name string
	Age  int
}

func updateUser(user *UserInGPTPointers, name string, age int) {
	user.Name = name
	user.Age = age
	// Почему не *user?
}

type Movie struct {
	Title  string
	Rating float64
}

func createMovie(title string, rating float64) *Movie {
	return &Movie{Title: title, Rating: rating}
}

func addNumber(nums *[]int, value int) {
	*nums = append(*nums, value)
}

func average(nums ...float64) *float64 {
	if len(nums) == 0 {
		return nil
	}
	total := 0.0
	for _, v := range nums {
		total += v
	}
	result := total / float64(len(nums))

	return &result
}

func makeCounter() func() int {
	counter := 0
	return func() int {
		counter++
		return counter
	}
}

// Реализуй функцию modifyNumbers, которая:
// - Принимает slice чисел.
// - Принимает функцию-преобразователь.
// - Применяет преобразователь к каждому числу.
// - Возвращает новый slice.
func modifyNumbers(
	nums []int,
	modifier func(int) int,
) []int {
	result := make([]int, 0, len(nums))
	for _, v := range nums {
		result = append(result, modifier(v))
	}
	return result
}
