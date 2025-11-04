package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
	walking                    = "Ходьба"
	running                    = "Бег"
)

var (
	errData         = errors.New("ошибка данных")
	errDataSteps    = errors.New("ошибка данных - неверное количество шагов")
	errDataDuration = errors.New("ошибка данных - неверная продолжительность")
	errWeight       = errors.New("указан некорректный вес")
	errHeight       = errors.New("указан некорректный рост")
	errTypeTraining = errors.New("неизвестный тип тренировки")
)

func checkArgs(weight, height float64, duration time.Duration, steps int) error {
	if weight <= 0.0 {
		return fmt.Errorf("%w, полученное значение %02.f", errWeight, weight)
	}
	if height <= 0.0 {
		return fmt.Errorf("%w, полученное значение %02.f", errHeight, weight)
	}
	if duration <= 0.0 {
		return fmt.Errorf("%w, полученное значение %d", errDataDuration, duration)
	}
	if steps <= 0 {
		return fmt.Errorf("%w, полученное значение %d", errDataSteps, steps)
	}
	return nil
}

func parseTraining(data string) (int, string, time.Duration, error) {
	params := strings.Split(data, ",")
	if len(params) != 3 {
		return 0, "", 0, fmt.Errorf("%w, полученное значение <%s>", errData, data)
	}
	stepCount, err := strconv.Atoi(params[0])
	if err != nil || stepCount <= 0 {
		return 0, "", 0, fmt.Errorf("%w, полученное значение <%s>", errDataSteps, params[0])
	}
	duration, err := time.ParseDuration(params[2])
	if err != nil || duration <= 0.0 {
		return 0, "", 0, fmt.Errorf("%w, полученное значение <%s>", errDataDuration, params[2])
	}
	return stepCount, params[1], duration, nil
}

func distance(steps int, height float64) float64 {
	return (float64(steps) * (height * stepLengthCoefficient)) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0.0
	}
	passedDistance := distance(steps, height)
	return passedDistance / duration.Hours()
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	err := checkArgs(weight, height, duration, steps)
	if err != nil {
		return 0.0, err
	}
	speed := meanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	return (weight * speed * durationMinutes) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	err := checkArgs(weight, height, duration, steps)
	if err != nil {
		return 0.0, err
	}
	speed := meanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	return ((weight * speed * durationMinutes) / minInH) * walkingCaloriesCoefficient, nil
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, typeTraining, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	var result []string
	var calories float64
	passedDistance := distance(steps, height)
	speed := meanSpeed(steps, height, duration)
	switch typeTraining {
	case running:
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	case walking:
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", errTypeTraining
	}
	if err != nil {
		return "", err
	}
	durationHours := duration.Minutes() / 60
	result = append(result, fmt.Sprintf("Тип тренировки: %s", typeTraining))
	result = append(result, fmt.Sprintf("Длительность: %s ч.", strconv.FormatFloat(durationHours, 'f', 2, 64)))
	result = append(result, fmt.Sprintf("Дистанция: %s км.", strconv.FormatFloat(passedDistance, 'f', 2, 64)))
	result = append(result, fmt.Sprintf("Скорость: %s км/ч", strconv.FormatFloat(speed, 'f', 2, 64)))
	result = append(result, fmt.Sprintf("Сожгли калорий: %s\n", strconv.FormatFloat(calories, 'f', 2, 64)))
	return strings.Join(result, "\n"), nil
}
