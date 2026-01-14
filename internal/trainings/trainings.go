package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// Training хранит данные о тренировке пользователя.
type Training struct {
	// Steps количество шагов, выполненных за тренировку
	Steps int
	// TrainingType тип тренировки (например, "бег" или "ходьба")
	TrainingType string
	// Duration длительность тренировки
	Duration time.Duration
	// Personal встроенная структура с персональными данными пользователя
	personaldata.Personal
}

// Parse разбирает строку datastring формата "3456,Ходьба,3h00m"
// и записывает данные в поля структуры Training.
// Возвращает ошибку при некорректном формате данных.
func (t *Training) Parse(datastring string) (err error) {
	// Разделяем строку на три части
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("неверный формат строки: %s", datastring)
	}

	// Парсим количество шагов
	steps, err := strconv.Atoi(parts[0])
	if err != nil || steps <= 0 {
		return fmt.Errorf("некорректное количество шагов: %s", parts[0])
	}

	// Сохраняем количество шагов
	t.Steps = steps

	// Сохраняем тип тренировки
	t.TrainingType = parts[1]

	// Парсим продолжительность в time.Duration
	duration, err := time.ParseDuration(parts[2])
	if err != nil || duration <= 0 {
		return fmt.Errorf("некорректная длительность: %s", parts[2])
	}

	// Сохраняем продолжительность
	t.Duration = duration

	return nil
}

// ActionInfo формирует строку с данными о тренировке:
// Тип тренировки, Длительность, Дистанция, Скорость, Сожжённые калории.
// Возвращает ошибку, если тип тренировки неизвестен или возникли ошибки при расчётах.
func (t Training) ActionInfo() (string, error) {
	// Вычисляем дистанцию в километрах
	distance := spentenergy.Distance(t.Steps, t.Height)

	// Вычисляем среднюю скорость в км/ч
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	// Рассчитываем калории в зависимости от типа тренировки
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("ошибка расчёта калорий при беге: %w", err)
		}
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("ошибка расчёта калорий при ходьбе: %w", err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
	}

	// Формируем итоговую строку с информацией о тренировке
	result := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		speed,
		calories,
	)

	return result, nil
}
