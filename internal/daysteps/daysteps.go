package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	s := strings.Split(datastring, ",")
	//log.Println(datastring)
	if len(s) != 2 {
		return fmt.Errorf("invalid data format")
	}
	ds.Steps, err = strconv.Atoi(s[0])
	if err != nil {
		return fmt.Errorf("invalid steps value! %w", err)
	}
	if ds.Steps <= 0 {
		return fmt.Errorf("invalid steps value! %w", err)
	}
	ds.Duration, err = time.ParseDuration(s[1])
	if err != nil {
		return fmt.Errorf("invalid duration value! %w", err)
	}
	if ds.Duration <= 0 {
		return fmt.Errorf("invalid duration value! %w", err)
	}
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Height)
	if dist <= 0 {
		return "", fmt.Errorf("invalid distanse")
	}
	cal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if cal <= 0 {
		return "", fmt.Errorf("invalid calories! %w", err)
	}
	if err != nil {
		return "", fmt.Errorf("invalid data! %w", err)
	}
	return fmt.Sprintf(`Количество шагов: %d.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.
`, ds.Steps, dist, cal), nil
}
