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

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps < 1 {
		return 0, errors.New("Неверное количество шагов")
	}
	if weight < 1 {
		return 0, errors.New("Некорректный вес")
	}
	if height < 1 {
		return 0, errors.New("Некорректный рост")
	}
	if duration <= 0 {
		return 0, errors.New("некорректное время")
	}

	speed := MeanSpeed(steps, height, duration)

	return float64(duration.Minutes()) * weight * speed / minInH * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps < 1 {
		return 0, errors.New("Неверное количество шагов")
	}
	if weight < 1 {
		return 0, errors.New("Некорректный вес")
	}
	if height < 1 {
		return 0, errors.New("Некорректный рост")
	}
	if duration <= 0 {
		return 0, errors.New("некорректное время")
	}

	speed := MeanSpeed(steps, height, duration)

	return float64(duration.Minutes()) * speed * weight / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	return distance / float64(duration.Hours())
}

func Distance(steps int, height float64) float64 {
	return stepLengthCoefficient * height * float64(steps) / mInKm
}
