package spentenergy

import (
	"fmt"
	"math"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60.0 // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func roundToTwoDecimals(value float64) float64 {
	return math.Round(value*100) / 100
}

func roundToFourDecimals(value float64) float64 {
	return math.Round(value*10000) / 10000
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		//Если количество шагов меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("количество шагов должно быть положительным числом")
	}

	if weight <= 0 {
		//Если вес меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("вес должен быть положительным числом")
	}

	if height <= 0 {
		//Если рост меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("высота должна быть положительным числом")
	}

	if duration <= 0 {
		//Если продолжительность меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("длительность должна быть положительным числом")
	}

	//Рассчитываем дистанцию с помощью Функции MeanSpeed
	speed := MeanSpeed(steps, height, duration)

	//Переводим длительность бега в минуты
	minute := float64(duration) / float64(time.Minute)

	//Рассчет калорий при беге
	calories := (weight * speed * minute) / minInH

	//Рассчет калорий при ходьбе
	walk := calories * walkingCaloriesCoefficient

	return walk, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		//Если количество шагов меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("количество шагов должно быть положительным числом")
	}

	if weight <= 0 {
		//Если вес меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("вес должен быть положительным числом")
	}

	if height <= 0 {
		//Если рост меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("высота должна быть положительным числом")
	}

	if duration <= 0 {
		//Если продолжительность меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("длительность должна быть положительным числом")
	}

	//Рассчитываем дистанцию с помощью Функции MeanSpeed
	speed := MeanSpeed(steps, height, duration)

	//Переводим длительность бега в минуты
	minute := float64(duration) / float64(time.Minute)

	//Рассчет калорий при беге
	calories := (weight * speed * minute) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 {
		//Если количество шагов меньше нуля, возвращаем ноль
		return 0
	}

	if height <= 0 {
		//Если рост меньше нуля, возвращаем ноль
		return 0
	}

	if duration <= 0 {
		//Если продолжительность меньше нуля, возвращаем ноль
		return 0
	}

	//Рассчитываем дистанцию с помощью функции Distance
	distances := Distance(steps, height)

	//Рассчитываем среднюю скорость
	speed := distances / duration.Hours()

	return speed
}

func Distance(steps int, height float64) float64 {

	if steps <= 0 {
		//Если количество шагов меньше нуля, возвращаем ноль
		return 0
	}

	if height <= 0 {
		//Если рост меньше нуля, возвращаем ноль
		return 0
	}

	//Рассчет длины шага
	lenSteps := height * stepLengthCoefficient

	//Дистанция в метрах
	meters := float64(steps) * lenSteps

	//Дистанция в километрах
	kilometers := meters / mInKm

	return kilometers
}
