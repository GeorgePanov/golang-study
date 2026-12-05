package main

import (
	"fmt"
	"time"
)

// Дженерики, middleware
func s1l7() {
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
