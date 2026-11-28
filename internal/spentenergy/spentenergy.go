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

var (
	errSteps    = errors.New("количество шагов должно быть больше нуля")
	errWeight   = errors.New("вес должен быть больше нуля")
	errHeight   = errors.New("рост должен быть больше нуля")
	errDuration = errors.New("продолжительность должна быть больше нуля")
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
	if err := validate(steps, weight, height, duration); err != nil {
		return 0, err
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	return runningCaloriesBase(weight, meanSpeed, duration), nil
}

// WalkingSpentCalories рассчитывает количество потраченных калорий при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if err := validate(steps, weight, height, duration); err != nil {
		return 0, err
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	return runningCaloriesBase(weight, meanSpeed, duration) * walkingCaloriesCoefficient, nil
}

// validate проверяет корректность входных параметров расчёта калорий.
func validate(steps int, weight, height float64, duration time.Duration) error {
	switch {
	case steps <= 0:
		return errSteps
	case weight <= 0:
		return errWeight
	case height <= 0:
		return errHeight
	case duration <= 0:
		return errDuration
	}
	return nil
}

// runningCaloriesBase рассчитывает базовые калории: вес × скорость × минуты / 60.
func runningCaloriesBase(weight, meanSpeed float64, duration time.Duration) float64 {
	return weight * meanSpeed * duration.Minutes() / minInH
}
