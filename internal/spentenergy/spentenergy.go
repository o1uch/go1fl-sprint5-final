package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

var (
	ErrZeroWeight   = errors.New("weight must be positive")
	ErrZeroHeight   = errors.New("height must be positive")
	ErrZeroDuration = errors.New("duration must be positive")
	ErrZeroSteps    = errors.New("count of steps must be positive")
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	runningSpentCalories, err := RunningSpentCalories(steps, weight, height, duration)

	if err != nil {
		return 0, err
	}

	return runningSpentCalories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, ErrZeroSteps
	}

	if weight <= 0 {
		return 0, ErrZeroWeight
	}

	if height <= 0 {
		return 0, ErrZeroHeight
	}

	if duration <= 0 {
		return 0, ErrZeroDuration
	}

	avgSpeed := MeanSpeed(steps, height, duration)

	return (weight * avgSpeed * duration.Minutes()) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)

	return distance / float64(duration.Hours())

}

func Distance(steps int, height float64) float64 {

	if steps <= 0 || height <= 0 {
		return 0
	}

	stepLength := height * stepLengthCoefficient

	return (stepLength * float64(steps)) / float64(mInKm)
}
