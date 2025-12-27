package daysteps

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"strconv"
	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
	"log"
)

var stepsErr = errors.New("Не верное количество шагов")


const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	if len(data) == 0 {
		err := errors.New("Ошибка в данных")
		log.Println(err)
		return 0, 0, err
	}

	dataSplit:= strings.Split(data, ",")
	if len(dataSplit) != 2 {
		err := errors.New("Ошибка в парсинге строки")
		log.Println(err)
		return 0, 0, err
	}

	steps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		err = fmt.Errorf("Ошибка в преобразовании string в int %v", err)
		log.Println(err)
		return 0, 0, err
	} else if steps <= 0 {
		log.Println(stepsErr)
		return 0, 0, stepsErr
	}

	timeActiv, err := time.ParseDuration(dataSplit[1])
	if err != nil {
		err = fmt.Errorf("Ошибка в проеобразовании string в time.Duration %v", err)
		log.Println(err)
		return 0, 0, err
	} 
	
	if timeActiv <= 0 {
		err = fmt.Errorf("Не верное время активности")
		log.Println(err)
		return 0, 0, err
	}

	return steps, timeActiv, nil
}

func DayActionInfo(data string, weight, height float64) string {
	if len(data) == 0 || weight == 0.0 || height == 0.0 {
		err := errors.New("Ошибка в данных")
		log.Println(err)
		return ""
	}

	steps, timeActiv, err := parsePackage(data)
	if err != nil {
		err := fmt.Errorf("Ошибка в обработке данных %v", err)
		log.Println(err)
		return ""
	} else if steps <= 0 {
		log.Println(stepsErr)
		return ""
	}

	distance := float64(steps) * stepLength / mInKm
	
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, timeActiv)
	if err != nil {
		err := fmt.Errorf("Ошибка в подсчете калорий %v", err)
		log.Println(err)
		return ""
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)

	return result
}
