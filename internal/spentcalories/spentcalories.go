package spentcalories

import (
	"errors"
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

var (
	ErrParse    = errors.New("error, expected 2 values")
	ErrSteps    = errors.New("step count error")
	ErrDuration = errors.New("duration error")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	//Строка делится на слайс строк
	parts := strings.Split(data, ",")

	//Проверка длины слайса строк
	if len(parts) > 3 || len(parts) < 3 {
		return 0, "", 0, ErrParse
	}

	//Преобразование первого элемента(количество шагов) в int
	steps, err := strconv.Atoi(parts[0])
	if err != nil || steps <= 0 {
		return 0, "", 0, ErrSteps
	}

	//Преобразование третьего элемента(продолжительность) в time
	duration, err := time.ParseDuration(parts[2])
	if err != nil || duration <= 0 {
		return 0, "", 0, ErrDuration
	}

	//Возвращение преобразованных данных
	return steps, parts[1], duration, nil
}

func distance(steps int, height float64) float64 {
	//Рассчёт длины шага
	stepLength := stepLengthCoefficient * height

	//Вывод дистанции
	return (float64(steps) * stepLength) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	//Проверка длительности
	if duration <= 0 {
		return 0
	}

	//Вычисление дистанции
	dist := distance(steps, height)

	//Вычисление и возврат средней скорости
	return dist / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	//Парсинг строки
	steps, trainingType, duration, err := parseTraining(data)
	if err != nil {
		return "", err /////////
	}

	//Вычисление данных для вывода
	dist := distance(steps, height)
	averageSpeed := meanSpeed(steps, height, duration)

	//Определение типа тренировки и вывод данных для каждого типа
	switch trainingType {
	case "Бег":
		runningCalories, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", fmt.Errorf("most critical error: %v", err)
		}

		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %0.2f ч.\nДистанция: %0.2f км.\nСкорость: %0.2f км/ч\nСожгли калорий: %0.2f\n", trainingType, duration.Hours(), dist, averageSpeed, runningCalories), nil

	case "Ходьба":
		walkingCalories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", fmt.Errorf("most critical error: %v", err)
		}

		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %0.2f ч.\nДистанция: %0.2f км.\nСкорость: %0.2f км/ч\nСожгли калорий: %0.2f\n", trainingType, duration.Hours(), dist, averageSpeed, walkingCalories), nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	//Проверка на корректность данных
	if steps <= 0 {
		return 0, ErrSteps
	}
	if duration <= 0 {
		return 0, ErrDuration
	}
	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("weight and height must be greater than zero")
	}

	//Высчисление средней скорости
	averageSpeed := meanSpeed(steps, height, duration)

	//Вычисление и вывод количества калорий
	return (weight * averageSpeed * float64(duration.Minutes())) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	//Рассчёт количества калорий
	calories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, fmt.Errorf("critical error: %v", err)
	}

	//Вывод с корректировкой для шагов
	return calories * walkingCaloriesCoefficient, nil
}
