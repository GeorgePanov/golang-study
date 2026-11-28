package main

import (
	"errors"
	"fmt"
	"strings"
)

func gptErrors() {
	// fmt.Println(validateAgeMain(12))
	// fmt.Println(validateAgeMain(18))

	// fmt.Println(getUser(0))

	// if errors.Is(getUser(0), ErrNotFound) {
	// 	fmt.Println("User not found")
	// }

	// fmt.Println(validatePassword("heel"))

	// var errPass *PasswordError

	// if errors.As(validatePassword("123"), &errPass) {
	// 	fmt.Println("Password length:", errPass.Length)
	// }

	// fmt.Println(validateUser("asd", 12))
	// fmt.Println(validateUser("asd@", 12))

	// Задача 8. Оборачивание собственной ошибки
	// fmt.Println(createAccount("asd"))
	// fmt.Println(createAccount("asd@"))

	fmt.Println(createProduct(0))

}

var ErrNotFound = errors.New("not found")

func validateAge(age int) error {
	var ErrInvalidAge = errors.New("Invalid age")

	if age < 18 {
		return ErrInvalidAge
	}

	return nil
}

func validateAgeMain(age int) string {
	err := validateAge(age)
	if err != nil {
		return fmt.Sprint(err)
	}
	return "Age is valid"
}

func getUser(id int) error {
	if id <= 0 {
		return fmt.Errorf("getUser: %w", ErrNotFound)
	}
	return nil
}

type PasswordError struct {
	Length int
}

func (e *PasswordError) Error() string {
	return fmt.Sprintf("invalid length: %d", e.Length)
}

func validatePassword(password string) error {
	allLen := len(password)
	if allLen < 8 {
		return &PasswordError{Length: allLen}
	}

	return nil
}

// Задача 7. Несколько типов ошибок

type EmailError struct {
	Email string
}

type AgeError struct {
	Age int
}

func (e *EmailError) Error() string {
	return fmt.Sprintf("Email not contain @: %s", e.Email)
}

func (e *AgeError) Error() string {
	return fmt.Sprintf("Invalid age: %d", e.Age)
}

func validateUser(email string, age int) error {
	if strings.Contains(email, "@") == false {
		return &EmailError{Email: email}
	}

	if age < 18 {
		return &AgeError{Age: age}
	}

	return nil
}

// Задача 8. Оборачивание собственной ошибки
func createAccount(email string) error {
	err := validateUser(email, 20)
	var EmailErrorType *EmailError

	if errors.As(err, &EmailErrorType) {
		return fmt.Errorf("Email error: %w", err)
	}

	return nil
}

// Задача 9. Цепочка функций

type ErrInvalidProduct struct {
	id int
}

func (err *ErrInvalidProduct) Error() string {
	return fmt.Sprintf("Invalid id: %d", err.id)
}

func validateProduct(id int) error {
	if id <= 0 {
		return &ErrInvalidProduct{id: id}
	}
	return nil
}

func saveProduct(id int) error {
	err := validateProduct(id)

	if err != nil {
		return fmt.Errorf("saveProduct: %w", err)
	}

	return nil
}

func createProduct(id int) error {
	err := saveProduct(id)

	if err != nil {
		return fmt.Errorf("createProduct: %w", err)
	}

	return nil

}

// type UserInErrors struct {
// 	Name     string
// 	Email    string
// 	Age      int
// 	Password string
// }

// type NameError struct {
// 	Name string
// }

// type EmailError struct {
// 	Email string
// }

// type AgeError struct {
// 	Age int
// }

// type PasswordError struct {
// 	Password string
// }

// func (e *NameError) Error() string {
// 	return "Name is empty"
// }

// func (e *EmailError) Error() string {
// 	return fmt.Sprintf("Invalid email: %s", e.Email)
// }

// func (e *AgeError) Error() string {
// 	return fmt.Sprintf("Invalid age: %d", e.Age)
// }

// func (e *PasswordError) Error() string {
// 	return fmt.Sprintf("Password is too short: %d characters", len(e.Password))
// }

// func task10() {
// 	user := UserInErrors{
// 		Name:     "Alex",
// 		Email:    "alexmail.com",
// 		Age:      25,
// 		Password: "12345678",
// 	}

// 	err := registerUser(user)

// 	if err != nil {
// 		var nameErr *NameError
// 		var emailErr *EmailError
// 		var ageErr *AgeError
// 		var passwordErr *PasswordError

// 		switch {
// 		case errors.As(err, &nameErr):
// 			fmt.Println("Name error:", nameErr.Name)

// 		case errors.As(err, &emailErr):
// 			fmt.Println("Email error:", emailErr.Email)

// 		case errors.As(err, &ageErr):
// 			fmt.Println("Age error:", ageErr.Age)

// 		case errors.As(err, &passwordErr):
// 			fmt.Println("Password error:", passwordErr.Password)
// 		}
// 	} else {
// 		fmt.Println("User registered successfully!")
// 	}
// }
