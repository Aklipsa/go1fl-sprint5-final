package spentenergy

import (
	"errors"
	"time"
)

const (
	stepLengthCoefficient float64 = 0.45 // коэффициент для расчёта длины шага на основе роста
	mInKm                         = 1000 // количество метров в одном километре

	minInH                     = 60  // количество минут в одном часе
	walkingCaloriesCoefficient = 0.5 // коэффициент для расчёта калорий при ходьбе
)

// Distance рассчитывает дистанцию в километрах.
func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}

// MeanSpeed рассчитывает среднюю скорость в км/ч.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 || duration <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

// RunningSpentCalories рассчитывает количество потраченных калорий при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	switch {
	case steps <= 0:
		return 0, errors.New("количество шагов должно быть больше нуля")
	case weight <= 0:
		return 0, errors.New("вес должен быть больше нуля")
	case height <= 0:
		return 0, errors.New("рост должен быть больше нуля")
	case duration <= 0:
		return 0, errors.New("продолжительность должна быть больше нуля")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return weight * meanSpeed * durationInMinutes / minInH, nil
}

// WalkingSpentCalories рассчитывает количество потраченных калорий при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	switch {
	case steps <= 0:
		return 0, errors.New("количество шагов должно быть больше нуля")
	case weight <= 0:
		return 0, errors.New("вес должен быть больше нуля")
	case height <= 0:
		return 0, errors.New("рост должен быть больше нуля")
	case duration <= 0:
		return 0, errors.New("продолжительность должна быть больше нуля")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	calories := weight * meanSpeed * durationInMinutes / minInH
	return calories * walkingCaloriesCoefficient, nil
}
