package main

import "fmt"

func ticketPrice(basePrice int, evening bool, weekend bool) int {
	if evening {
		basePrice += 50
	}
	if weekend {
		basePrice += 100
	}

	return basePrice
}

func formatReceipt(filmName string, tickets int, price int) (string, int) {
	totalPrice := tickets * price
	return filmName, totalPrice
}

func isAllowed(age int, filmAge int) bool {
	return age >= filmAge
}

func dz4() {
	ticketPrice := ticketPrice(800, true, true)

	fmt.Println(formatReceipt("Годзила", 4, ticketPrice))
	fmt.Println(isAllowed(121, 18))
}
