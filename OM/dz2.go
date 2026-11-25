package main

import "fmt"

func dz2() {
	const basePricePerMonth = 999.00
	const tariffName = "Premium"

	var month int = 12
	const discount = 15

	totalPrice := basePricePerMonth * month

	discountAmount := float64(discount) / 100

	total := float64(totalPrice) * (1 - discountAmount)

	fmt.Println("===== Чек GoFix =====")
	fmt.Println("Тариф:", tariffName)
	fmt.Println("Месяцев:", month)
	fmt.Printf("Базовая цена: %.2f руб.\n", basePricePerMonth)
	fmt.Printf("Скидка: %d%% \n", discount)
	fmt.Printf("Итого: %.2f руб.\n", total)
}
