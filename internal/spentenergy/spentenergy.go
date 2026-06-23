package spentenergy

import (
	"fmt"
	"log"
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
	if duration <= 0 {
		return 0, fmt.Errorf("invalid duration value")
	}
	if steps <= 0 {
		return 0, fmt.Errorf("invalid steps value")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight value")
	}
	if height <= 0 {
		return 0, fmt.Errorf("invalid height value")
	}
	speed := MeanSpeed(steps, height, duration)
	cal := (weight * speed * duration.Minutes()) / minInH
	return cal * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if duration <= 0 {
		return 0, fmt.Errorf("invalid duration value")
	}
	if steps <= 0 {
		return 0, fmt.Errorf("invalid steps value")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight value")
	}
	if height <= 0 {
		return 0, fmt.Errorf("invalid height value")
	}
	speed := MeanSpeed(steps, height, duration)
	cal := (weight * speed * duration.Minutes()) / minInH
	return cal, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= 0 {
		log.Println("invalid duration value")
		return 0
	}
	if steps <= 0 {
		log.Println("invalid steps value")
		return 0
	}
	dist := Distance(steps, height)
	speed := dist / duration.Hours()
	return speed

}

func Distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient
	lenMet := float64(steps) * (stepLen)
	lenKm := lenMet / mInKm
	return (lenKm)
}
