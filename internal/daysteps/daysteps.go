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

var (
	ErrInputDataDaySteps = errors.New("incorrect count of input parameters")
	ErrZeroDuration      = errors.New("duration must be positive")
	ErrZeroSteps         = errors.New("count of steps must be positive")
	ErrZeroWeight        = errors.New("weight must be positive")
	ErrZeroHeight        = errors.New("height must be positive")
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {

	splitDataString := strings.Split(datastring, ",")

	if len(splitDataString) != 2 {
		return fmt.Errorf("%w: count of parameters = %d: %v, expected - 2",
			ErrInputDataDaySteps, len(splitDataString), splitDataString)
	}

	steps, err := strconv.Atoi(splitDataString[0])

	if err != nil {
		return err
	}

	duration, err := time.ParseDuration(splitDataString[1])

	if err != nil {
		return err
	}

	ds.Steps = steps
	ds.Duration = duration

	if ds.Duration <= 0 {
		return ErrZeroDuration
	}

	if ds.Steps <= 0 {
		return ErrZeroSteps
	}
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	if ds.Weight <= 0 {
		return "", ErrZeroWeight
	}
	if ds.Height <= 0 {
		return "", ErrZeroHeight
	}

	walkingSpentCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", err
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)

	outputString := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, walkingSpentCalories)

	return outputString, nil

}
