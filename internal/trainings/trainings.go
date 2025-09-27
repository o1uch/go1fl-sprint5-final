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

var (
	ErrInputDataTraining   = errors.New("incorrect count of input parameters")
	ErrUnknownTrainingType = errors.New("неизвестный тип тренировки")
	ErrZeroWeight          = errors.New("weight must be positive")
	ErrZeroHeight          = errors.New("height must be positive")
	ErrZeroDuration        = errors.New("duration must be positive")
	ErrZeroSteps           = errors.New("count of steps must be positive")
)

const (
	walking = "Ходьба"
	running = "Бег"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	splitDataString := strings.Split(datastring, ",")

	if len(splitDataString) != 3 {
		return fmt.Errorf("%w: count of parameters = %d: %v, expected - 3",
			ErrInputDataTraining, len(splitDataString), splitDataString)
	}

	steps, err := strconv.Atoi(splitDataString[0])

	if err != nil {
		return err
	}

	duration, err := time.ParseDuration(splitDataString[2])

	if err != nil {
		return err
	}

	t.Steps = steps
	t.TrainingType = splitDataString[1]
	t.Duration = duration

	if t.Duration <= 0 {
		return ErrZeroDuration
	}

	if t.Steps <= 0 {
		return ErrZeroSteps
	}

	return nil

}

func (t Training) ActionInfo() (string, error) {

	if t.TrainingType != walking && t.TrainingType != running {
		return "", ErrUnknownTrainingType
	}

	if t.Steps <= 0 {
		return "", ErrZeroSteps
	}
	if t.Weight <= 0 {
		return "", ErrZeroWeight
	}
	if t.Height <= 0 {
		return "", ErrZeroHeight
	}
	if t.Duration <= 0 {
		return "", ErrZeroDuration
	}

	var calories float64
	var err error

	switch t.TrainingType {
	case walking:
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case running:
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	}

	if err != nil {
		return "", err
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	avgSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	outputString := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, avgSpeed, calories)

	return outputString, nil

}
