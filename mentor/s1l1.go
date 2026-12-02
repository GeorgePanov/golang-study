package main

import "fmt"

func s1l1() {
	l1task2()
}

const taxRate13 = 0.13
const taxRate15 = 0.15
const taxRate18 = 0.18
const dollar = 82.85

// Получаем зп gross и выводим её в net и в usd
func l1task2() {
	var gross int
	fmt.Println("Введите свою зарплату до налогов")
	fmt.Scan(&gross)

	net13 := float64(gross) * (1 - taxRate13)
	net15 := float64(gross) * (1 - taxRate15)
	net18 := float64(gross) * (1 - taxRate18)

	fmt.Println("Твоя зп чистыми на руки:")
	fmt.Printf(" - eсли у тебя 13%% налога: %.0f (%.2f USD)\n", net13, net13/dollar)
	fmt.Printf(" - eсли у тебя 15%% налога: %.0f (%.2f USD)\n", net15, net15/dollar)
	fmt.Printf(" - eсли у тебя 18%% налога: %.0f (%.2f USD)\n", net18, net18/dollar)
}
