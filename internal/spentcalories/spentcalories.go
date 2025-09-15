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
)

var (
	ErrInvalidData   = errors.New("неверный формат данных")
	ErrUnkwnActivity = errors.New("неизвестный тип тренировки")
)

// parseTraining парсит строку формата "3456,Ходьба,3h00m",
// переводит данные из строки в соответствующие типы и возвращает эти значения.
func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, ErrInvalidData
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, ErrInvalidData
	}
	activityType := parts[1]
	if activityType == "" {
		return 0, "", 0, ErrInvalidData
	}

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, ErrInvalidData
	}
	return steps, activityType, duration, nil
}

// distance принимает количество шагов и рост пользователя в метрах, а возвращает дистанцию в километрах.
func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}

// meanSpeed принимает количество шагов, рост пользователя в метрах и длительность активности в часах,
// а возвращает среднюю скорость в км/ч.
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration.Hours() <= 0 {
		return 0
	}
	return distance(steps, height) / duration.Hours()

}

// TrainingInfo возвращает строку с информацией о тренировке или ошибку.
func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activityType, duration, err := parseTraining(data)
	if err != nil {

		log.Println("Ошибка при разборе данных:", err)
		return "", err
	}
	if steps < 0 || activityType == "" || duration <= 0 {
		return "", ErrInvalidData
	}

	var calories float64
	var distanceRes float64
	var speed float64

	switch activityType {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		distanceRes = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		distanceRes = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
	default:
		return "", ErrUnkwnActivity
	}
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activityType, duration.Hours(), distanceRes, speed, calories)
	return result, nil
}

// RunningSpentCalories рассчитывает и возвращает количество сожжённых калорий при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, ErrInvalidData
	}
	speed := meanSpeed(steps, height, duration)
	calories := weight * speed * float64(duration.Minutes()) / minInH
	return calories, nil
}

// WalkingSpentCalories рассчитывает и возвращает количество сожжённых калорий при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, ErrInvalidData
	}
	speed := meanSpeed(steps, height, duration)
	calories := weight * speed * float64(duration.Minutes()) / minInH * walkingCaloriesCoefficient
	return calories, nil
}
