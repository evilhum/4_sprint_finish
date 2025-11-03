package daysteps

import (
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

func parsePackage(data string) (int, time.Duration, error) {
	var base []string
	base = strings.Split(data, ",")
	if len(base) != 2 {
		return 0, 0, fmt.Errorf("Error: wants 2 nums in pP")
	}
	steps, err := strconv.Atoi(base[0])
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("Error: zero steps in pP")
	}
	dur, err := time.ParseDuration(base[1])
	if err != nil {
		return 0, 0, err
	}
	if dur <= 0 {
		return 0, 0, fmt.Errorf("Error: zero duration in pP")
	}
	return steps, dur, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if duration <= 0 {
		log.Println("Error: zero duration in DAI")
		return ""
	}
	if steps <= 0 {
		log.Println("Error: zero steps in DAI")
		return ""
	}
	distance := (float64(steps) * stepLength) / float64(mInKm)
	calory, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calory)
}
