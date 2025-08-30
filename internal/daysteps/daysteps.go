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
	ErrParse    = errors.New("error, expected 2 values")
	ErrSteps    = errors.New("step count error")
	ErrDuration = errors.New("duration error")
)

func parsePackage(data string) (int, time.Duration, error) {
	//Строка делится на слайс строк
	parts := strings.Split(data, ",")

	//Проверка длины слайса строк
	if len(parts) > 2 || len(parts) < 2 {
		return 0, 0, ErrParse
	}

	//Преобразование первого элемента(количество шагов) в int
	steps, err := strconv.Atoi(parts[0])
	if err != nil || steps <= 0 {
		return 0, 0, ErrSteps
	}

	//Преобразование второго элемента(продолжительность) в time
	duration, err := time.ParseDuration(parts[1])
	if err != nil || duration <= 0 {
		return 0, 0, ErrDuration
	}

	//Возвращение значений шагов и продолжительности
	return steps, duration, nil

}

func DayActionInfo(data string, weight, height float64) string {
	//Получекние данные о количестве шагов и продолжительности прогулки
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Print(err)
		return ""
	}

	//Вычисление дистанции в метрах
	distance := float64(steps) * stepLength

	//Вычисление затраченных калорий
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return fmt.Sprintf("critical error: %v", err)
	}

	//Вывод строки
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %0.2f км.\nВы сожгли %0.2f ккал.\n", steps, distance/mInKm, calories)
}
