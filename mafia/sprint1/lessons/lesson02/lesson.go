package lesson02

import (
	"fmt"
	"math/rand/v2"
)

// Условия, циклы и switch
func Run() {
	// l2task1()
	// l2task2()
	l2task3()
}

func l2task1() {
	var age int
	fmt.Print("Введите ваш возраст: ")
	fmt.Scan(&age)

	if age < 14 {
		fmt.Println("Рано работать")
	} else if age < 18 {
		fmt.Println("Можно на подработку")
	} else {
		fmt.Println("Можно на полный день")
	}
}

func l2task2() {
	i := 1
	for i <= 10 {
		fmt.Println(7 * i)
		i++
	}

	number := 1
	sumResult := 0
	for number <= 100 {
		sumResult += number
		number++
	}
	fmt.Println(sumResult)
}

func l2task3() {
	randomNumber := rand.IntN(100) + 1
	var inputNumber int
	tryCount := 0
	for {
		fmt.Print("Введите число: ")
		fmt.Scan(&inputNumber)
		tryCount++

		if inputNumber == randomNumber {
			fmt.Println("Вы угадали число!!!")
			fmt.Println("Количество попыток:", tryCount)
			break
		} else if inputNumber > randomNumber {
			fmt.Println("Меньше")
		} else {
			fmt.Println("Больше")
		}
	}
}
