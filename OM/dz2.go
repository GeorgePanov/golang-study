package main

import "fmt"

func dz2() {
	var month int = 12
	var basePrice = 12345.00
	sale := 15
	total := (float64(month) * basePrice) * (1 - (float64(sale) / 100))

	fmt.Println("===== Чек GoFix =====")
	fmt.Println("Месяцев:", month)
	fmt.Printf("Базовая цена: %.2f руб.\n", basePrice)
	fmt.Printf("Скидка: %d%% \n", sale)
	fmt.Printf("Итого: %.2f руб.\n", total)
}
