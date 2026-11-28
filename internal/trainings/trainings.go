package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// Виды тренировок.
const (
	Running = "Бег"
	Walking = "Ходьба"
)

const (
	fieldSeparator = ","
	fieldCount     = 3
)

// Training содержит данные о тренировке.
type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse парсит строку вида "3456,Ходьба,3h00m" и заполняет поля структуры.
func (t *Training) Parse(datastring string) error {
	parts := strings.Split(datastring, fieldSeparator)
	if len(parts) != fieldCount {
		return fmt.Errorf("неверный формат данных: ожидается %d значения через запятую (шаги, тип тренировки, длительность), получено %d", fieldCount, len(parts))
	}

	steps, err := parsePositiveInt(parts[0])
	if err != nil {
		return fmt.Errorf("количество шагов: %w", err)
	}

	duration, err := parsePositiveDuration(parts[2])
	if err != nil {
		return fmt.Errorf("продолжительность: %w", err)
	}

	t.Steps = steps
	t.TrainingType = parts[1]
	t.Duration = duration

	return nil
}

// ActionInfo формирует строку с информацией о тренировке.
func (t Training) ActionInfo() (string, error) {
	calories, err := caloriesByType(t.Steps, t.TrainingType, t.Weight, t.Height, t.Duration)
	if err != nil {
		return "", err
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories,
	), nil
}

// caloriesByType выбирает формулу расчёта калорий по типу тренировки.
func caloriesByType(steps int, trainingType string, weight, height float64, duration time.Duration) (float64, error) {
	switch trainingType {
	case Running:
		return spentenergy.RunningSpentCalories(steps, weight, height, duration)
	case Walking:
		return spentenergy.WalkingSpentCalories(steps, weight, height, duration)
	default:
		return 0, errors.New("неизвестный тип тренировки")
	}
}

// parsePositiveInt разбирает положительное целое число из строки.
func parsePositiveInt(s string) (int, error) {
	value, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("не удалось преобразовать значение %q: %w", s, err)
	}
	if value <= 0 {
		return 0, fmt.Errorf("значение %q должно быть больше нуля", s)
	}
	return value, nil
}

// parsePositiveDuration разбирает положительный интервал времени из строки.
func parsePositiveDuration(s string) (time.Duration, error) {
	value, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("не удалось преобразовать значение %q: %w", s, err)
	}
	if value <= 0 {
		return 0, fmt.Errorf("значение %q должно быть больше нуля", s)
	}
	return value, nil
}
