package trainings

import (
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"log"
	"strconv"
	"strings"
	"time"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	split := strings.Split(datastring, ",")

	if len(split) != 3 {
		return fmt.Errorf("incorrect format of input data: %w", err)
	}

	//Преодбразование первого элемента в число
	t.Steps, err = strconv.Atoi(split[0])
	if err != nil {
		//Если преобразование не удалось, возвращаем ошибку
		return fmt.Errorf("incorrect format of the number of steps: %w", err)
	}
	if t.Steps <= 0 {
		//Если количество шагов не больше нуля, возвращаем ошибку
		return fmt.Errorf("the number of steps must be a positive number")
	}

	//Сохраняем значение типа тренировки в поле структуры
	t.TrainingType = split[1]

	//Парсинг третьего элемента
	t.Duration, err = time.ParseDuration(split[2])
	if err != nil {
		//Если парсин не удался, возвращаем ошибку
		return fmt.Errorf("incorrect format of duration: %w", err)
	}
	if t.Duration <= 0 {
		//Если продолжительность не больше нуля, возврашаем ошибку
		return fmt.Errorf("the duration must be a positive number")
	}

	return nil
}

func (t Training) ActionInfo() (string, error) {
	//Рассчет дистанции
	distances := spentenergy.Distance(t.Steps, t.Height)
	if distances <= 0 {
		return "", fmt.Errorf("расстояние должно быть положительным числом")
	}

	//Рассчет скорости
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if speed <= 0 {
		return "", fmt.Errorf("скорость должна быть положительным числом")
	}

	//Переменные для хранения рассчитаных калорий и ошибки
	var finalCalories float64
	var err error

	//Рассчет калорий в зависимости от типа активсности
	switch t.TrainingType {
	case "Бег":
		//Расчет калорий для бега
		finalCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

		if err != nil {
			//Если вызов функции неудался, логируем и возвращаем ошибку
			log.Println("Ошибка расчета калорий для бега:", err)
			return "", fmt.Errorf("\nне удалось рассчитать калории для бега: %w", err)
		}

	case "Ходьба":
		//Расчет калорий для ходьбы
		finalCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

		if err != nil {
			//Если вызов функции неудался, логируем и возвращаем ошибку
			log.Println("Ошибка расчета калорий при ходьбе:", err)
			return "", fmt.Errorf("\nне удалось рассчитать калории при ходьбе: %w", err)
		}

	default:
		//Обработка неизвестного типа тренировок
		return "", fmt.Errorf("неизвестный тип тренировки")

	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distances, speed, finalCalories), nil

}
