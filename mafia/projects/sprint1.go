package projects

import (
	"bufio"
	"fmt"
	"os"
	"sort"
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
			for _, vacation := range vacationSlice {
				fmt.Println(vacation)
			}

		case "top":
			sortedVacationSlice := make([]Vacancy, len(vacationSlice))
			copy(sortedVacationSlice, vacationSlice)

			sort.Slice(sortedVacationSlice, func(i, j int) bool {
				return sortedVacationSlice[i].Salary > sortedVacationSlice[j].Salary
			})

			for _, vacation := range sortedVacationSlice {
				fmt.Println(vacation)
			}
		default:
			fmt.Println("не знаю такую команду")
		}
	}
}
