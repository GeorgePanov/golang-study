package main

import "fmt"

func dz3() {
	baseSeconds := 8520

	hours := baseSeconds / (60 * 60)
	minutes := baseSeconds % 3600 / 60
	seconds := baseSeconds % 60

	fmt.Printf("%d ч %d м %d с\n", hours, minutes, seconds)

	filmSize := 4_831_838_208
	fileSizeInGB := float64(filmSize) / 1024 / 1024 / 1024

	fmt.Printf("%.2f\n", fileSizeInGB)
}
