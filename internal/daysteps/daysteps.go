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

var ErrInvalidData = errors.New("invalid data format")

// pasrePackages вспомогательная функция, парсит строку формата "678,0h50m"
// переводит в int пройденное количество шагов и в time.Duration время активности
func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, ErrInvalidData
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		log.Printf("некорректный формат: %v", err)
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, ErrInvalidData
	}
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		log.Printf("некорректный формат: %v", err)
		return 0, 0, err
	}
	if duration <= 0 {
		return 0, 0, ErrInvalidData
	}
	return steps, duration, nil

}

// DayActionInfo возвращает строку с информацией о проделанной активности
func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Printf("некорректный формат: %v", err)
		return ""
	}
	if steps <= 0 || duration <= 0 || weight <= 0 || height <= 0 {
		return ""
	}
	distance := float64(steps) * stepLength / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Printf("некорректный формат: %v", err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)

}
