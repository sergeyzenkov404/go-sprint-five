package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	s := strings.Split(datastring, ",")
	if len(s) != 3 {
		return fmt.Errorf("invalid datastring")
	}
	t.Steps, err = strconv.Atoi(s[0])
	if err != nil {
		return fmt.Errorf("invalid steps value: %w", err)
	}
	t.Duration, err = time.ParseDuration(s[2])
	if err != nil {
		return fmt.Errorf("invalid duration value: %w", err)
	}
	if t.Steps <= 0 {
		return fmt.Errorf("ivalid steps value")
	}
	if t.Duration <= 0 {
		return fmt.Errorf("invalid duration value")
	}
	t.TrainingType = s[1]
	return nil
}

func (t Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	calories := 0.0
	var err error
	if t.TrainingType == "Бег" {
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("invalid data: %w", err)
		}
	} else if t.TrainingType == "Ходьба" {
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("invalid data: %w", err)
		}
	} else {
		return "", fmt.Errorf("invalid training type")
	}
	return fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, t.TrainingType, t.Duration.Hours(), dist, speed, calories), nil
}
