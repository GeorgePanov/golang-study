package lesson07

import (
	"fmt"
	"time"
)

// Дженерики, middleware
func Run() {
	result := withTimer(checkDataBase)
	result()
}

func withTimer(f func()) func() {
	return func() {
		fmt.Println("Функция начала выполняться")
		t := time.Now()
		f()
		f()
		f()
		f()
		fmt.Println("Функция закончила выполняться")
		fmt.Print("Функция выполнилась за ")
		fmt.Println(time.Since(t))
	}
}

func checkDataBase() {
	time.Sleep(100 * time.Millisecond)
}
