package lesson05

import (
	"fmt"
	"os"
)

// Функции, ошибки, defer и panic
func Run() {
	// fmt.Println(s1l5task1(1, 0))
	// fmt.Println(s1l5task1(15, 4))
	// fmt.Println(s1l5task1(1, 2))
	// fmt.Println(s1l5task2())
	vacationFunc()
}

func s1l5task1(a, b int) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("Нельзя делить на ноль")
	}
	division := float64(a) / float64(b)
	return division, nil
}

func s1l5task2() error {
	f, err := os.Open("resume.txt")
	if err != nil {
		return fmt.Errorf("Ошибка: %w", err) // оборачиваем с контекстом
	}
	defer f.Close()
	return nil
}

type Vacation struct {
	Company string
	Grade   string
	Salary  int
}

func (v Vacation) Info() string {
	return fmt.Sprintf("%s – %s, %d", v.Company, v.Grade, v.Salary)
}
func (v *Vacation) RaiseSalary() {
	raiseSalary := float64(v.Salary) * 1.1
	v.Salary = int(raiseSalary)
}

func vacationFunc() {
	vac1 := Vacation{
		Company: "Ozon",
		Grade:   "Middle",
		Salary:  200_000,
	}
	vac2 := Vacation{
		Company: "VK",
		Grade:   "Senior",
		Salary:  300_000,
	}
	vac3 := vac2.Info()
	vac2.RaiseSalary()

	fmt.Println(vac1)
	fmt.Println(vac2)
	fmt.Println(vac3)
}
