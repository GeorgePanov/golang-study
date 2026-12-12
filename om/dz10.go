package main

import (
	"errors"
	"fmt"
	"time"
)

// Создаём глобальную переменную с ошибкой.
// errors.New создаёт обычную ошибку с текстом "User not found".
// Её можно использовать для сравнения через errors.Is.
var ErrUserNotFound = errors.New("User not found")

// ValidationError — собственный тип ошибки.
// Хранит дополнительную информацию: какое поле не прошло проверку
// и какое значение оказалось некорректным.
type ValidationError struct {
	Field string
	Value string
}

// Error реализует интерфейс error для типа ValidationError.
//
// В Go любой тип, у которого есть метод Error() string,
// автоматически реализует интерфейс error.
//
// Указатель *ValidationError используется как receiver,
// чтобы метод был связан с указательной версией структуры.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: field=%s, value=%s", e.Field, e.Value)
}

// dz10 демонстрирует обработку ошибок в Go:
// errors.Is — проверка конкретной ошибки;
// errors.As — получение ошибки определённого типа;
// %w — оборачивание ошибки с сохранением её исходной информации.
func dz10() {
	// Вызываем функцию с некорректным ID.
	err := activateSub(0, "qwe")

	// errors.Is проверяет, содержится ли ErrUserNotFound
	// внутри ошибки, включая обёрнутые ошибки.
	// Вернёт true, потому что activateSub использует %w.
	fmt.Println(errors.Is(err, ErrUserNotFound))

	// Теперь передаём корректный ID, но некорректную дату.
	err = activateSub(1, "not-a-date")

	// Объявляем указатель на ValidationError.
	// Пока он равен nil.
	var ve *ValidationError

	// errors.As ищет в цепочке ошибок ошибку типа *ValidationError.
	// Если находит — записывает её адрес в ve и возвращает true.
	//
	// Почему &ve?
	// Потому что errors.As должен получить адрес переменной,
	// в которую он сможет записать найденную ошибку.
	if errors.As(err, &ve) {
		// Получаем дополнительные данные из конкретной ошибки.
		fmt.Printf("%s=%s\n", ve.Field, ve.Value)
	}
}

// activateSub активирует подписку пользователя.
// Принимает ID пользователя и дату окончания подписки.
//
// Возвращает error:
// nil — если всё прошло успешно;
// ошибку — если ID некорректный или дата не прошла проверку.
//
// %w оборачивает исходную ошибку, сохраняя возможность
// использовать errors.Is и errors.As.
func activateSub(id int, expiresAt string) error {

	// Проверяем ID.
	// Если ID меньше 1, возвращаем ошибку ErrUserNotFound.
	if id < 1 {
		return fmt.Errorf("activate sub: %w", ErrUserNotFound)
	}

	// Вызываем parseExpiry.
	// _ означает, что первое возвращаемое значение (time.Time)
	// нам не нужно, а err содержит возможную ошибку.
	if _, err := parseExpiry(expiresAt); err != nil {

		// Оборачиваем ошибку и добавляем контекст:
		// теперь понятно, в какой функции произошла ошибка.
		// %w сохраняет исходную ошибку для errors.Is / errors.As.
		return fmt.Errorf("activate sub: %w", err)
	}

	// nil означает, что ошибок нет.
	return nil
}

// parseExpiry преобразует строку в дату time.Time.
//
// Принимает строку с датой.
// Возвращает:
// 1. time.Time — распознанную дату;
// 2. error — ошибку, если строка не соответствует формату.
//
// При некорректной дате создаёт собственную ошибку ValidationError,
// в которой сохраняет название поля и переданное значение.
func parseExpiry(input string) (time.Time, error) {

	// time.Parse преобразует строку в дату.
	// Первый аргумент — шаблон формата даты.
	// Второй аргумент — строка, которую нужно преобразовать.
	t, err := time.Parse("2006-01-02", input)

	// Если дата не соответствует формату, возвращаем ошибку.
	if err != nil {

		// Возвращаем нулевое значение time.Time и нашу ошибку.
		// ValidationError реализует интерфейс error через метод Error().
		return time.Time{}, &ValidationError{
			Field: "expiredAt",
			Value: input,
		}
	}

	// Если ошибок нет, возвращаем распознанную дату и nil.
	return t, nil
}
