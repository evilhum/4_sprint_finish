package spentcalories

import (
	"fmt"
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

func parseTraining(data string) (int, string, time.Duration, error) {
	base := strings.Split(data, ",")
	if len(base) != 3 {
		return 0, "", 0, fmt.Errorf("Error: wants 3 arg in pT")
	}
	steps, err := strconv.Atoi(base[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("Error: zero steps in pT")
	}
	duration, err := time.ParseDuration(base[2])
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("Error: zero duration in pT")
	}
	return steps, base[1], duration, nil
}

func distance(steps int, height float64) float64 {
	return (float64(steps) * (height * stepLengthCoefficient)) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return distance(steps, height) / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, typeAct, duration, err := parseTraining(data)
	if err != nil {
		return "", err
	}
	if steps <= 0 {
		return "", fmt.Errorf("Error: wrong steps in TI")
	}
	if typeAct != "Бег" && typeAct != "Ходьба" {
		return "", fmt.Errorf("Error: неизвестный тип тренировки")
	}
	if duration <= 0 {
		return "", fmt.Errorf("Error: wrong duration in TI")
	}
	if typeAct == "Бег" {
		running, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typeAct, duration.Hours(), distance(steps, height), meanSpeed(steps, height, duration), running), nil
	}
	walk, err := WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typeAct, duration.Hours(), distance(steps, height), meanSpeed(steps, height, duration), walk), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("Error: wrong parametres in RSC")
	}
	return (weight * meanSpeed(steps, height, duration) * duration.Minutes()) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("Error: wrong parametres in WSC")
	}
	return ((weight * meanSpeed(steps, height, duration) * duration.Minutes()) / minInH) * walkingCaloriesCoefficient, nil
}
