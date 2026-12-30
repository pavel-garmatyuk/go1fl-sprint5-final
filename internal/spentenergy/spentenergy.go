package spentenergy

import (
	"errors"
	"math"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// Distance рассчитывает дистанцию в километрах по количеству шагов и росту.
func Distance(steps int, height float64) float64 {
	if steps <= 0 || height <= 0 || math.IsNaN(height) || math.IsInf(height, 0) {
		return 0
	}
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}

// MeanSpeed рассчитывает среднюю скорость в км/ч.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || height <= 0 || duration <= 0 ||
		math.IsNaN(height) || math.IsInf(height, 0) {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

// validateParams проверяет корректность параметров для расчёта калорий.
func validateParams(steps int, weight, height float64, duration time.Duration) error {
	switch {
	case steps <= 0:
		return errors.New("количество шагов должно быть положительным")
	case weight <= 0 || math.IsNaN(weight) || math.IsInf(weight, 0):
		return errors.New("вес должен быть положительным конечным числом")
	case height <= 0 || math.IsNaN(height) || math.IsInf(height, 0):
		return errors.New("рост должен быть положительным конечным числом")
	case duration <= 0:
		return errors.New("продолжительность должна быть положительной")
	default:
		return nil
	}
}

// calcCalories считает калории без поправочного коэффициента.
func calcCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if err := validateParams(steps, weight, height, duration); err != nil {
		return 0, err
	}
	speed := MeanSpeed(steps, height, duration)
	return weight * speed * duration.Minutes() / minInH, nil
}

// RunningSpentCalories рассчитывает калории, потраченные при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	return calcCalories(steps, weight, height, duration)
}

// WalkingSpentCalories рассчитывает калории, потраченные при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := calcCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	return calories * walkingCaloriesCoefficient, nil
}
