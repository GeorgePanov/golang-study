/**
 	Массив и Слайсы -- теория

 	Массив:
	var a [3]int
	b := [3]int{1, 2, 3}
	c := [...]int{1, 2, 3}


	Слайсы:
	s1 := []int{1, 2, 3}     // len=3, cap=3
	s2 := make([]int, 5)     // len=5, cap=5 -> [0, 0, 0, 0, 0]
	s3 := make([]int, 5, 10) // len=0, cap=10 -> [0, 0, 0, 0, 0]
	s4 := s1[1:3]            // len=3, cap в зависимости от массива

	s := append(s2, 1, 2, 3) // len=8, cap=10 -> [0 0 0 0 0 1 2 3]


	Копирование слайса:

	Неправильно:
	original := []int{1, 2, 3, 4, 5}
	slice := original[1:4]
	slice[0] = 99

	fmt.Println(original) 	// [1 99 3 4 5]

	Правильно:
	original := []int{1, 2, 3}
	clone := make([]int, len(original))
	copy(clone, original)
	clone[0] = 99

	fmt.Println(clone)    	// [99 2 3]
	fmt.Println(original) 	// [1 2 3]


	Удаление:
	slice := []int{1, 2, 3, 4, 5, 6}
	i := 1
	slice = append(slice[:i], slice[i+1:]...)

	fmt.Println(slice) // [1 3 4 5 6]
*/

package main

import (
	"fmt"
)

func dz8() {
	// Задача №1
	nums := []int{1, 2, 3, 4, 5, 6}
	var nums2 []int
	fmt.Println(sum(nums))
	fmt.Println(sum(nums2))
	fmt.Println(sum(nil))

	// Задача №2
	duplicatedSlice := []string{"яблоко", "банан", "яблоко", "кукуруза", "банан"}

	fmt.Println(deleteDuplicates(duplicatedSlice))

	// Задача №3
	ratings := []float64{7.2, 5.1, 8.9, 6.0, 9.1, 4.3, 7.8}
	min := 7.1
	fmt.Println(filterByRating(ratings, min))

}

func sum(nums []int) int {
	total := 0
	for _, v := range nums {
		total += v
	}

	return total
}

func deleteDuplicates(slice []string) []string {
	result := []string{}
	for _, v1 := range slice {
		exists := false
		for _, v2 := range result {
			if v1 == v2 {
				exists = true
				break
			}
		}

		if exists == false {
			result = append(result, v1)
		}
	}

	return result
}

func filterByRating(ratings []float64, min float64) []float64 {
	result := []float64{}
	for _, v := range ratings {
		if v >= min {
			result = append(result, v)
		}
	}

	return result
}
