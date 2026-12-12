package main

import "fmt"

func dz7() {
	commands := []string{"play", "pause", "stop", "next", "prev", "volume_up", "volume_down", "info", "like", "quit", "share"}

	for _, command := range commands {
		commandHandler(command, "Начало", 8.6)
	}

	fmt.Println("--------------------------------")

	printType("GoFlix")
	printType(25)
	printType(8.6)
	printType(true)
}

func commandHandler(command string, filmName string, rating float64) {
	switch command {
	case "play":
		fmt.Printf("Воспроизведение %s\n", filmName)
	case "pause":
		fmt.Printf("Пауза\n")
	case "stop":
		fmt.Printf("Стоп\n")
	case "next":
		fmt.Printf("Следующий\n")
	case "prev":
		fmt.Printf("Предыдущий\n")
	case "volume_up", "volume_down":
		direction := "volume_up"
		if command == "volume_down" {
			direction = "volume_down"
		}
		fmt.Printf("Управление %s\n", direction)
	case "like":
		fmt.Printf("Лайк\n")
	case "quit":
		fmt.Printf("Выход\n")
	case "share":
		fmt.Printf("Поделиться %s\n", filmName)

	case "info":
		switch {
		case rating > 8:
			fmt.Printf("Фильм %s рекомендуется\n", filmName)
		case rating > 6:
			fmt.Printf("Фильм %s стоит посмотреть\n", filmName)
		case rating > 4:
			fmt.Printf("Фильм %s можно посмотреть\n", filmName)
		case rating > 2:
			fmt.Printf("Фильм %s не стоит смотреть\n", filmName)
		default:
			fmt.Printf("Фильм %s не оценен\n", filmName)
		}
	default:
		fmt.Printf("Неизвестная команда: %s\n", command)
	}

}

func printType(value interface{}) {
	switch v := value.(type) {
	case string:
		fmt.Printf("Строка: %v (тип %T)\n", v, v)
	case int:
		fmt.Printf("Число: %v (тип %T)\n", v, v)
	case float64:
		fmt.Printf("Дробное число: %v (тип %T)\n", v, v)
	case bool:
		fmt.Printf("Булево: %v (тип %T)\n", v, v)
	default:
		fmt.Printf("Неизвестный тип: %T\n", v)
	}
}
