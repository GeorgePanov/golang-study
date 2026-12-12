package main

import (
	"encoding/json"
	"fmt"
)

func dz12() {
	// Задание №1
	profile := Profile{UserName: "Profile1", Email: "email1@test.com", Age: 12, Country: "usa", Premium: false}
	fmt.Println(profile)
	var profile2 Profile
	fmt.Println(profile2)
	profile3 := Profile{UserName: "Profile3", Email: "email3@test.com"}
	fmt.Println(profile3)

	// Задание №2
	fmt.Println("\n\n")
	device := Device{Name: "MacBook", Type: "Laptop", Active: false}
	fmt.Println(device)
	fmt.Println(device.Info())
	device.Activate()
	fmt.Println(device)
	device.Deactivate()
	fmt.Println(device)

	// Задание №3
	fmt.Println("\n\n")
	sub := *NewSubscription("task3", 799)
	fmt.Println(sub)
	fmt.Println(sub.PrintDetails())
	sub.CancelAutoRenew()
	fmt.Println(sub.PrintDetails())

	// Задание №4
	fmt.Println("\n\n")
	episode := Episode{Title: "Breaking Bad", Season: 2, Duration: 120}
	history := WatchHistory{
		Profile:         profile,
		Episode:         episode,
		WatchedPercent:  12,
		LastPositionMin: 37,
	}
	fmt.Println(history)

	data, err := json.Marshal(history)
	if err != nil {
		fmt.Println("Error", err)
		return
	}
	fmt.Println(string(data))

	// Задание №5
	fmt.Println("\n\n")
	list := FavoriteList{}
	list.Add("Film1")
	list.Add("Film3")
	list.Add("Film2")
	list.Add("Film4")
	list.Add("Film1")

	list.PrintAll()
	fmt.Println()
	list.PrintUnique()

	stats := struct {
		Owner      string
		ItemCounts int
	}{
		Owner:      "Lisa",
		ItemCounts: len(list.Titles),
	}

	fmt.Println()
	fmt.Println("Статистика")
	fmt.Println("Владелец:", stats.Owner)
	fmt.Println("Количество:", stats.ItemCounts)
}

// Задание №1
type Profile struct {
	UserName string `json:"username"`
	Email    string `json:"email"`
	Age      int    `json:"age"`
	Country  string `json:"country"`
	Premium  bool   `json:"premium"`
}

// Задание №2
type Device struct {
	Name   string
	Type   string
	Active bool
}

func (d *Device) Info() string {
	return fmt.Sprintf("Устройство: %s, тип: %s, активно %t", d.Name, d.Type, d.Active)
}

func (d *Device) Activate() {
	d.Active = true
}

func (d *Device) Deactivate() {
	d.Active = false
}

// Задание №3
type Subscription struct {
	Plan      string
	Price     float64
	AutoRenew bool
}

func NewSubscription(plan string, price float64) *Subscription {
	return &Subscription{
		Plan:      plan,
		Price:     price,
		AutoRenew: true,
	}
}

func (s *Subscription) PrintDetails() string {
	return fmt.Sprintf("Plan: %s; Price: %.2f; AutoRenew: %t", s.Plan, s.Price, s.AutoRenew)
}

func (s *Subscription) CancelAutoRenew() {
	s.AutoRenew = false
}

// Задание №4
type Episode struct {
	Title    string `json:"title"`
	Season   int    `json:"season"`
	Duration int    `json:"duration"`
}

type WatchHistory struct {
	Profile         Profile `json:"profile"`
	Episode         Episode `json:"episode"`
	WatchedPercent  int     `json:"watchedPercent"`
	LastPositionMin int     `json:"lastPositionMin"`
}

// Задание №5
type FavoriteList struct {
	Titles []string
}

func (t *FavoriteList) Add(title string) { // Можно ли тут без *указателя и почему ?
	t.Titles = append(t.Titles, title) // Нельзя. Тут меняется содержимое исходного FavoriteList
}

func (t FavoriteList) PrintAll() { // Можно ли тут без *указателя и почему ?
	fmt.Println("All favorites") // Да, тут можно без *
	for _, value := range t.Titles {
		fmt.Println(" -", value)
	}
}

func (t FavoriteList) PrintUnique() {
	unique := make(map[string]struct{})

	for _, value := range t.Titles {
		unique[value] = struct{}{} // Почему тут {}{}?
	}

	fmt.Println("Уникальные значения")
	for value := range unique {
		fmt.Println(" -", value)
	}
}
