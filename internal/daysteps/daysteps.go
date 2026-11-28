package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

const (
	stepsSeparator = ","
	stepsParts     = 2
)

// DaySteps содержит данные о дневной прогулке.
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse парсит строку вида "678,0h50m" и заполняет поля структуры.
func (ds *DaySteps) Parse(datastring string) error {
	parts := strings.Split(datastring, stepsSeparator)
	if len(parts) != stepsParts {
		return fmt.Errorf("неверный формат данных: ожидается %d значения через запятую (шаги, длительность), получено %d", stepsParts, len(parts))
	}

	steps, err := parsePositiveInt(parts[0])
	if err != nil {
		return fmt.Errorf("количество шагов: %w", err)
	}

	duration, err := parsePositiveDuration(parts[1])
	if err != nil {
		return fmt.Errorf("продолжительность: %w", err)
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

// ActionInfo формирует строку с информацией о прогулке.
func (ds DaySteps) ActionInfo() (string, error) {
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("расчёт калорий: %w", err)
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories,
	), nil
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
