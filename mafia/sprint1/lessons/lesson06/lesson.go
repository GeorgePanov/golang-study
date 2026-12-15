package lesson06

import (
	"fmt"
	"math"
)

// Интерфейсы
func Run() {
	notify(Email{}, "Георгий")
	notify(Telegram{}, "Александр")
	notify(SMS{}, "Сергей")

	//
	calculateSquare(Square{a: 16})
	calculateSquare(Rectangle{a: 12, b: 23})
}

type Email struct{}
type Telegram struct{}
type SMS struct{}

func (e Email) Send(to string, msg string) {
	fmt.Printf("Отправлено на Email %q сообщение %q\n", to, msg)
}

func (e Telegram) Send(to string, msg string) {
	fmt.Printf("Отправлено на Telegram %q сообщение %q\n", to, msg)
}

func (e SMS) Send(to string, msg string) {
	fmt.Printf("Отправлено на SMS %q сообщение %q\n", to, msg)
}

type Notifier interface {
	Send(to string, msg string)
}

func notify(n Notifier, name string) {
	n.Send(name, "Вы приглашены на собеседование")
}

// Задание
type Shape interface {
	Area()
}

type Square struct {
	a float64
}
type Rectangle struct {
	a float64
	b float64
}

func (s Square) Area() {
	fmt.Println("Площадь квадрата:", math.Pow(float64(s.a), 2))
}

func (r Rectangle) Area() {
	fmt.Println("Площадь прямоугольника:", r.a*r.b)
}

func calculateSquare(s Shape) {
	s.Area()
}
