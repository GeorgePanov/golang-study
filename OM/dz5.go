package main

import "fmt"

func UserEligibilityCheck(
	userAge int,
	subscriptionType string,
	isBanned bool,
	contentAgeRating int,
) string {
	if isBanned {
		return "Аккаунт забанен"
	}

	accessAge := userAge >= contentAgeRating

	if !accessAge {
		return "Ты слишком маленький для этого фильма"
	}

	if subscriptionType == "free" {
		return "Доступно с рекламой"
	} else if subscriptionType == "premium" {
		return "Приятного просмотра"
	}

	return "Не удалось определить подписку"
}

func dz5() {
	fmt.Println(UserEligibilityCheck(12, "free", true, 12))
	fmt.Println(UserEligibilityCheck(12, "free", false, 18))
	fmt.Println(UserEligibilityCheck(21, "free", false, 18))
	fmt.Println(UserEligibilityCheck(21, "premium", false, 18))
	fmt.Println(UserEligibilityCheck(21, "asd", false, 18))
}
