package spentcalories

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"strconv"
	"log"
)

var (
	stepsErr = errors.New("Не верное количество шагов")
	dataErr = errors.New("Ошибка в данных")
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
	// TODO: реализовать функцию
	if len(data) == 0{
		log.Println(dataErr)
		return 0, "", 0, dataErr 
	}

	dataSplit := strings.Split(data, ",")
	if len(dataSplit) != 3 {
		err := errors.New("Ошибка в парсинге строки")
		log.Println(err)
		return 0, "", 0, err
	}

	steps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		err := fmt.Errorf("Ошибка в преобразовании string в int %v", err)
		log.Println(err)
		return 0, "", 0, err
	} else if steps <= 0 {
		log.Println(stepsErr)
		return 0, "", 0, stepsErr
	}

	timeActiv, err := time.ParseDuration(dataSplit[2])
	if err != nil {
		err = fmt.Errorf("Ошибка в проеобразовании string в time.Duration %v", err)
		log.Println(err)
		return 0, "", 0, err
	} else if timeActiv <= 0 {
		log.Println(dataErr)
		return 0, "", 0, dataErr 
	}

	training := dataSplit[1]
	if !(training == "Бег" || training == "Ходьба") {
		err = fmt.Errorf("неизвестный тип тренировки")
		log.Println(err)
		return 0, "", 0, err
	}

	return steps, training, timeActiv, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	if steps <= 0.0 || height <= 0.0 {
		log.Println(dataErr)
		return 0.0
	}

	return stepLengthCoefficient * height * float64(steps) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 || steps <= 0 || height <= 0.0{
		log.Println(dataErr)
		return 0.0 
	}

	distance := distance(steps, height)

	durHour := duration.Hours()

	return distance/durHour
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	if len(data) == 0 || weight <= 0.0 || height <= 0.0 {
		log.Println(dataErr)
		return "", dataErr
	}

	steps, training, timeActiv, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	duration := timeActiv.Hours()

	result := ""

	switch training{
	case "Бег":
		calories, err := RunningSpentCalories(steps, weight, height, timeActiv)
		if err != nil {
			log.Println(err)
			return "", err
		}

		result = fmt.Sprintf(`Тип тренировки: Бег
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, duration, distance(steps, height), meanSpeed(steps, height, timeActiv), calories)
	case "Ходьба":
		calories, err := WalkingSpentCalories(steps, weight, height, timeActiv)
		if err != nil {
			log.Println(err)
			return "", err
		}

		result = fmt.Sprintf(`Тип тренировки: Ходьба
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, duration, distance(steps, height), meanSpeed(steps, height, timeActiv), calories)
	default:
		err := errors.New("неизвестный тип тренировки")
		log.Println(err)
		return "", err
	}

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0.0 || height <= 0.0 || duration <= 0{
		log.Println(dataErr)
		return 0, dataErr
	}

	meanSpeed := meanSpeed(steps, height, duration)

	timeMinute := duration.Minutes()

	return (weight * meanSpeed * timeMinute) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0.0 || height <= 0.0 || duration <= 0{
		log.Println(dataErr)
		return 0, dataErr
	}

	meanSpeed := meanSpeed(steps, height, duration)

	timeMinute := duration.Minutes()

	return (weight * meanSpeed * timeMinute) / minInH * walkingCaloriesCoefficient, nil
}
