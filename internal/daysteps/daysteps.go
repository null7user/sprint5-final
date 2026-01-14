package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// DaySteps хранит данные о дневной активности пользователя (прогулке).
type DaySteps struct {
	// Steps количество шагов за прогулку
	Steps int
	// Duration длительность прогулки
	Duration time.Duration
	// Personal встроенная структура с персональными данными пользователя
	personaldata.Personal
}

// Parse разбирает строку datastring формата "678,0h50m"
// и записывает данные в поля структуры DaySteps.
// Возвращает ошибку при некорректном формате строки.
func (ds *DaySteps) Parse(datastring string) (err error) {
	// Разделяем строку на шаги и длительность
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("неверный формат строки: %s", datastring)
	}

	// Парсим количество шагов
	steps, err := strconv.Atoi(parts[0])
	if err != nil || steps <= 0 {
		return fmt.Errorf("некорректное количество шагов: %s", parts[0])
	}

	// Сохраняем количество шагов
	ds.Steps = steps

	// Парсим продолжительность прогулки в time.Duration
	duration, err := time.ParseDuration(parts[1])
	if err != nil || duration <= 0 {
		return fmt.Errorf("некорректная длительность: %s", parts[1])
	}

	// Сохраняем продолжительность прогулки
	ds.Duration = duration

	return nil
}

// ActionInfo формирует строку с данными о прогулке:
// количество шагов, дистанцию и сожжённые калории.
// Возвращает ошибку, если расчёт калорий не удался.
func (ds DaySteps) ActionInfo() (string, error) {
	// Вычисляем дистанцию в километрах
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	// Рассчитываем количество сожжённых калорий при ходьбе
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка расчёта калорий при прогулке: %w", err)
	}

	// Формируем итоговую строку с информацией о прогулке
	result := fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)

	return result, nil
}
