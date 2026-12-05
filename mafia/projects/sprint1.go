package projects

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Vacancy struct {
	Company string `json:"Company"`
	Grade   string `json:"Grade"`
	Salary  int    `json:"Salary"`
}

type VacationsJSON struct {
	Vacations []Vacancy `json:"Vacations"`
}

func ProjectOne() {
	vacationSlice := []Vacancy{}

	readFile, err := os.ReadFile("./mafia/projects/MarshalIndent.json")
	if err != nil {
		fmt.Println("Ошибка при чтении файла:")
		log.Fatal(err)
	}

	var vacationsFromJSON VacationsJSON
	err = json.Unmarshal(readFile, &vacationsFromJSON)
	if err != nil {
		fmt.Println("Ошибка при преобразовании файла:")
		log.Fatal(err)
	}

	fmt.Println(vacationsFromJSON)
	vacationSlice = append(vacationSlice, vacationsFromJSON.Vacations...)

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
			fmt.Println("Вакансия успешно добавлена!")
			fmt.Println()

		case "list":
			fmt.Println("Список вакансий")
			for _, vacation := range vacationSlice {
				fmt.Printf("%10s | %10s | %10d\n", vacation.Company, vacation.Grade, vacation.Salary)
			}
			fmt.Println()

		case "top":
			fmt.Println("Отсортированные вакансии")
			sortedVacationSlice := make([]Vacancy, len(vacationSlice))
			copy(sortedVacationSlice, vacationSlice)

			sort.Slice(sortedVacationSlice, func(i, j int) bool {
				return sortedVacationSlice[i].Salary > sortedVacationSlice[j].Salary
			})

			var n = len(sortedVacationSlice)

			if len(parts) > 1 {
				topN, err := strconv.Atoi(parts[1])
				if err != nil {
					fmt.Println("Ошибка при получении числа")
					log.Fatal(err)
				}
				n = topN
			}

			for _, vacation := range sortedVacationSlice[:n] {
				fmt.Printf("%10s | %10s | %10d\n", vacation.Company, vacation.Grade, vacation.Salary)
			}
			fmt.Println()

		case "write":
			vacationsToJSON := VacationsJSON{Vacations: vacationSlice}
			vacationsJSONData, err := json.MarshalIndent(vacationsToJSON, "", "  ")
			if err != nil {
				fmt.Println("Ошибка при записи в JSON")
				log.Fatal(err)
			}
			err = os.WriteFile("./mafia/projects/MarshalIndent.json", vacationsJSONData, 0644)
			if err != nil {
				fmt.Println("Не удалось записать файл")
				log.Fatal(err)
			}

			fmt.Println("Файл успешно записан")
			fmt.Println()

		default:
			fmt.Println("не знаю такую команду")
			fmt.Println()
		}
	}
}
