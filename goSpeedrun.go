package main

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

// test — мини-конспект: указатель, массив, error, матрица, for, руны.
func test() {
	// & берёт адрес, * читает и пишет значение по этому адресу.
	// Запись в *p меняет number: это одна и та же ячейка памяти.
	number := 5
	var p *int // пока nil
	p = &number
	fmt.Println("адрес:", p, "значение:", number)
	*p = 10
	fmt.Println("после *p = 10:", number)

	// [3]string — массив фиксированной длины. Длина входит в тип.
	// Присваивание по индексу меняет элемент на месте.
	messages := [3]string{"1", "2", "3"}
	messages[1] = "5asdas"

	// В функцию массив уходит копией. Ошибку проверяет вызывающий.
	if err := printMessages(messages); err != nil {
		fmt.Println(err)
	}

	createMatrix()
	printRunes()
}

func printMessages(messages [3]string) error {
	// Для [3]string длина всегда 3, эта ветка недостижима.
	// Пустым бывает слайс []string, не массив фиксированной длины.
	if len(messages) == 0 {
		return errors.New("empty array")
	}

	fmt.Println(messages)
	return nil
}

func createMatrix() {
	// Внешний make выделяет 10 строк. Каждая строка пока nil,
	// без внутреннего make запись matrix[x][y] упадёт.
	matrix := make([][]int, 10)

	counter := 0
	for x := 0; x < 10; x++ {
		matrix[x] = make([]int, 10)
		for y := 0; y < 10; y++ {
			counter++
			matrix[x][y] = counter
		}
		fmt.Println(matrix[x])
	}

	// Единственный цикл в Go — for. Условие true крутит его, пока не break.
	for x := 0; true; x++ {
		fmt.Printf("Number %d, address %p\n", x, &x)
		if x == 10 {
			break
		}
	}
}

func printRunes() {
	// Символ в одинарных кавычках — rune (int32), не байт строки.
	// В памяти руна всегда 4 байта. В UTF-8 символ занимает 1–4 байта.
	// %c — символ, %d — число, %p — адрес. Глагол должен быть латинским.
	for r := 'a'; r <= 'z'; r++ {
		fmt.Printf(
			"Символ: %c | UTF-8: %d байт | Rune: %d байт | Address: %p\n",
			r,
			utf8.RuneLen(r),
			4,
			&r,
		)
	}
}
