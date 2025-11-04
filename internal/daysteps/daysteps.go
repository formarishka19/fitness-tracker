package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

var (
	errData         = errors.New("ошибка данных")
	errDataSteps    = errors.New("ошибка данных - неверное количество шагов")
	errDataDuration = errors.New("ошибка данных - неверная продолжительность")
)

func parsePackage(data string) (int, time.Duration, error) {
	params := strings.Split(data, ",")
	if len(params) != 2 {
		return 0, 0, fmt.Errorf("%w, полученное значение <%s>", errData, data)
	}
	stepCount, err := strconv.Atoi(params[0])
	if err != nil || stepCount <= 0 {
		return 0, 0, fmt.Errorf("%w, полученное значение <%s>", errDataSteps, params[0])
	}
	duration, err := time.ParseDuration(params[1])
	if err != nil || duration <= 0 {
		return 0, 0, fmt.Errorf("%w, полученное значение <%s>", errDataDuration, params[1])
	}
	return stepCount, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	distance := float64(steps) * stepLength
	kms := distance / mInKm

	if steps != 0 && kms != 0.0 && duration != 0.0 {
		calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return ""
		}
		var result []string
		result = append(result, fmt.Sprintf("Количество шагов: %d.", steps))
		result = append(result, fmt.Sprintf("Дистанция составила %0.2f км.", kms))
		result = append(result, fmt.Sprintf("Вы сожгли %0.2f ккал.\n", calories))

		return strings.Join(result, "\n")
	}
	return ""
}
