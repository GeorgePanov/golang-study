package main

import (
	"fmt"
	"strings"
)

type UserInGPTArraysAndMaps struct {
	Name string
	Age  int
}

func arraysAndMaps() {
	// a := make([]int, 2, 5)
	// a[0] = 10
	// a[1] = 20

	// b := append(a, 30)
	// b[0] = 100

	// fmt.Println(a, b) // [100 20] [100 20 30]

	// a := []int{1, 2, 3}
	// b := append(a, 4)
	// b[0] = 100

	// fmt.Println(a, b) // [1 2 3] [100 2 3 4]

	// a := make([]int, 0, 3)
	// b := append(a, 1, 2, 3)
	// c := append(b, 4)

	// fmt.Println(a, b, c) // [] [1 2 3] [1 2 3 4]

	// a := make([]int, 2, 4)
	// a[0] = 1
	// a[1] = 2

	// b := append(a, 3, 4, 5)

	// fmt.Println(a, b) // [1 2] [1 2 3 4 5]

	// a := []int{1, 2, 3, 4}
	// b := a[:2] // [1 2]

	// b[0] = 100        // [100 2]
	// b = append(b, 50) // [100 2 50]

	// fmt.Println(a, b) // [100 2 50 4] [100 2 50]

	// a := make([]int, 0, 5)
	// b := append(a, 1, 2)
	// c := append(a, 3, 4)

	// fmt.Println(a, b, c) // [] [3 4] [3 4]

	// a := []int{1, 2, 3}
	// b := a[:2]
	// c := a[1:]

	// b[1] = 100
	// c[0] = 200

	// fmt.Println(a, b, c) // [1 200 3] [1 200] [200 3]

	// a := make([]int, 3, 3)
	// b := append(a, 10)

	// b[0] = 100

	// fmt.Println(a, b) // [0 0 0] [100 0 0 10]

	// a := []int{1, 2, 3, 4}
	// b := a[:2:2] // ограничиваем длину и ёмкость

	// b = append(b, 10)

	// fmt.Println(a, b) // [1 2 3 4] [1 2 10]

	// a := make([]int, 0, 4)
	// b := append(a, 1, 2)
	// c := append(b, 3)
	// d := append(a, 4)

	// fmt.Println(a, b, c, d) // [] [4 2] [4 2 3] [4]

	// =====

	// a := []int{1, 2, 3, 4, 5}
	// b := a[1:4]
	// c := append([]int(nil), b...)

	// c[0] = 100
	// b[1] = 200

	// fmt.Println(a, b, c) // [1 2 200 4 5] [2 200 4] [100 3 4]

	// Задача №1
	// nums := []int{1, 2, 2, 3, 3, 3, 4, 4, 4, 4}

	// fmt.Println(countNumbers(nums))

	// Задача №2
	// users := map[string]int{
	// 	"Alex": 25,
	// 	"Bob":  30,
	// 	"John": 22,
	// }
	// fmt.Println(userExists(users, "Alex"))
	// fmt.Println(userExists(users, "Миша"))

	// Задача №3
	// products := map[string]int{
	// 	"Phone":  500,
	// 	"Book":   50,
	// 	"Laptop": 1000,
	// 	"Pen":    20,
	// }

	// removeCheap(products)
	// fmt.Println(products)

	// Задача №4
	// salaries := map[string]int{
	// 	"Alex": 1000,
	// 	"Bob":  2500,
	// 	"John": 1800,
	// }

	// fmt.Println(highestSalary(salaries))

	// Задача №5
	// users := []User{
	// 	{"Alex", 25},
	// 	{"Bob", 30},
	// 	{"John", 25},
	// 	{"Mike", 30},
	// 	{"Kate", 20},
	// }

	// fmt.Println(groupByAge(users))

	// Задача №6
	// a := map[string]int{
	// 	"Go": 10,
	// 	"JS": 20,
	// }

	// b := map[string]int{
	// 	"Go":     100,
	// 	"Python": 30,
	// }

	// fmt.Println(mergeMaps(a, b))

	// Задача №7
	// s := "go js go react js go"

	// fmt.Println(countWords(s))

	// Задача №8
	// users := map[string]int{
	// 	"Alex": 25,
	// 	"Bob":  30,
	// 	"John": 22,
	// }
	// fmt.Println(invertMap(users))

	// Задача №9
	// a := map[string]int{
	// 	"Go":     10,
	// 	"JS":     20,
	// 	"Python": 30,
	// }

	// b := map[string]int{
	// 	"Go":     100,
	// 	"Python": 200,
	// 	"Rust":   300,
	// }
	// fmt.Println(commonKeys(a, b))

	// Задача №10
	warehouse := map[string]int{
		"Phone":  10,
		"Laptop": 5,
		"Mouse":  20,
	}

	fmt.Println("\n", sell(warehouse, "Phone", 4), warehouse)
	fmt.Println("\n", sell(warehouse, "Laptop", 20), warehouse)
	fmt.Println("\n", sell(warehouse, "Mouse", 20), warehouse)
}

func countNumbers(nums []int) map[int]int {
	result := map[int]int{}
	for _, value := range nums {
		result[value]++
	}

	return result
}

func userExists(users map[string]int, name string) bool {
	_, ok := users[name]
	return ok
}

func removeCheap(products map[string]int) {
	for key, value := range products {
		if value <= 100 {
			delete(products, key)
		}
	}
}

func highestSalary(salaries map[string]int) string {
	var resultName string
	for key := range salaries {
		if salaries[key] > salaries[resultName] {
			resultName = key
		}
	}

	return resultName
}

func groupByAge(users []UserInGPTArraysAndMaps) map[int][]string {
	result := map[int][]string{}

	for _, value := range users {
		result[value.Age] = append(result[value.Age], value.Name)
	}

	return result
}

func mergeMaps(a, b map[string]int) map[string]int {
	result := make(map[string]int)

	for key, value := range a {
		result[key] = value
	}
	for key, value := range b {
		result[key] = value
	}

	return result
}

func countWords(s string) map[string]int {
	result := make(map[string]int)
	// splitString := strings.Split(s, " ")
	splitString := strings.Fields(s)

	for _, word := range splitString {
		result[word]++
	}

	return result

}

func invertMap(m map[string]int) map[int]string {
	result := make(map[int]string)

	for key, value := range m {
		result[value] = key
	}

	return result
}

func commonKeys(a, b map[string]int) []string {
	result := []string{}

	for keyA := range a {
		if _, ok := b[keyA]; !ok {
			result = append(result, keyA)
		}
	}

	return result
}

func sell(
	warehouse map[string]int,
	product string,
	quantity int,
) bool {
	if quantity <= 0 {
		return false
	}

	if _, ok := warehouse[product]; !ok {
		return false
	}

	if warehouse[product]-quantity < 0 {
		return false
	}

	warehouse[product] = warehouse[product] - quantity

	if warehouse[product] == 0 {
		delete(warehouse, product)
	}

	return true
}
