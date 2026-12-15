package lesson03

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

// Массивы, слайсы и строки
func Run() {
	// l3task1()
	l3task2()
}

func l3task1() {
	var word string
	fmt.Print("Введите слово: ")
	fmt.Scan(&word)

	fmt.Println("Длина через len() -", len(word))
	fmt.Println("Длина через utf8() -", utf8.RuneCountInString(word))
}

func l3task2() {
	fmt.Println("Введите название вакансий через пробел")

	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')

	vacancy := strings.Split(strings.TrimSpace(line), " ")

	for _, vac := range vacancy {
		if strings.TrimSpace(vac) == "Go" {
			fmt.Println("В вакансиях есть Go")
			return
		}
	}

	fmt.Println("В вакансиях нет Go")
}
