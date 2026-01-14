package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// WalkingSpentCalories вычисляет количество калорий, потраченных при ходьбе,
// на основе количества шагов, веса, роста и продолжительности активности.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	// Проверяем корректность входных параметров
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("некорректные входные параметры")
	}

	// Вычисляем среднюю скорость
	meanSpeed := MeanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationInMinutes := duration.Minutes()

	// Вычисляем количество калорий
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	// Применяем корректирующий коэффициент для ходьбы
	calories *= walkingCaloriesCoefficient

	// Возвращаем результат
	return calories, nil
}

// RunningSpentCalories вычисляет количество калорий, потраченных при беге,
// на основе количества шагов, веса, роста и продолжительности активности.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем корректность входных параметров
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("некорректные входные параметры")
	}

	// Вычисляем среднюю скорость
	meanSpeed := MeanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationInMinutes := duration.Minutes()

	// Вычисляем количество потраченных калорий
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	// Возвращаем результат
	return calories, nil
}

// MeanSpeed вычисляет среднюю скорость на основе количества шагов,
// роста пользователя и продолжительности активности.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверяем, что количество шагов и продолжительность положительные
	if steps < 0 || duration <= 0 {
		return 0
	}

	// Вычисляем пройденную дистанцию в километрах
	distance := Distance(steps, height)

	// Переводим продолжительность в часы
	hours := duration.Hours()

	// Вычисляем и возвращаем среднюю скорость
	return distance / hours
}

// Distance вычисляет пройденную дистанцию в километрах
// по количеству шагов и росту пользователя в метрах.
func Distance(steps int, height float64) float64 {
	// Вычисляем длину одного шага
	stepLength := height * stepLengthCoefficient

	// Вычисляем пройденную дистанцию в метрах
	distanceMeters := float64(steps) * stepLength

	// Переводим метры в километры и возвращаем результат
	return distanceMeters / mInKm
}
