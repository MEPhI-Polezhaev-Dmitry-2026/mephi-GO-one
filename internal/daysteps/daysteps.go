package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// DaySteps хранит данные о прогулке пользователя.
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse читает запись вида «678,0h50m».
func (ds *DaySteps) Parse(datastring string) error {
	fields := strings.Split(datastring, ",")
	if len(fields) != 2 {
		return errors.New("ожидаются шаги и длительность прогулки")
	}
	steps, err := strconv.Atoi(fields[0])
	if err != nil {
		return fmt.Errorf("количество шагов: %w", err)
	}
	if steps <= 0 {
		return errors.New("количество шагов должно быть больше нуля")
	}
	duration, err := time.ParseDuration(fields[1])
	if err != nil {
		return fmt.Errorf("длительность прогулки: %w", err)
	}
	if duration <= 0 {
		return errors.New("длительность прогулки должна быть больше нуля")
	}

	ds.Steps, ds.Duration = steps, duration
	return nil
}

// ActionInfo формирует отчёт о пройденном расстоянии и затраченной энергии.
func (ds DaySteps) ActionInfo() (string, error) {
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	const format = "Количество шагов: %d.\n" +
		"Дистанция составила %.2f км.\n" +
		"Вы сожгли %.2f ккал.\n"
	return fmt.Sprintf(format, ds.Steps, distance, calories), nil
}
