package projects

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Vacancy struct {
	Company string
	Grade   string
	Salary  int
}

func ProjectOne() {
	vacationSlice := []Vacancy{}

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() { // одна строка за раз
		parts := strings.Fields(scanner.Text()) // "add Ozon Middle 250000" → 4 части

		if len(parts) == 0 {
			continue // пустая строка
		}

		switch parts[0] {
		case "add":
			// сначала проверь len(parts), потом:
			// salary, err := strconv.Atoi(parts[3])
			if len(parts) != 4 {
				fmt.Println("Вы что-то упустили при вводе")
				continue
			}

			salary, err := strconv.Atoi(parts[3])

			if err != nil {
				fmt.Println("Зарплата введена неверно")
				continue
			}

			currentVacancy := Vacancy{
				Company: parts[0],
				Grade:   parts[1],
				Salary:  salary,
			}
			vacationSlice = append(vacationSlice, currentVacancy)

		case "list":
		case "top":
			// sort.Slice из урока про мапы
		default:
			fmt.Println("не знаю такую команду")
		}
	}
}
