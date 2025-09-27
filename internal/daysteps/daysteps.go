package daysteps

import (
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"log"
	"strconv"
	"strings"
	"time"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	//Разделение строки "datastring" на слайс
	split := strings.Split(datastring, ",")

	if len(split) != 2 {
		return fmt.Errorf("неверный формат входных данных: %w", err)
	}

	//Преобразование первого элемента в число
	ds.Steps, err = strconv.Atoi(split[0])
	if err != nil {
		//Если преобразование не удалось, возвращаем ошибку
		return fmt.Errorf("неверный формат количества шагов: %w", err)
	}

	if ds.Steps <= 0 {
		//Если количество шагов не больше нуля, возвращаем ошибку
		return fmt.Errorf("количество шагов должно быть положительным числом")
	}

	//Парсинг второго элемента
	ds.Duration, err = time.ParseDuration(split[1])
	if err != nil {
		//Если парсин не удался, возвращаем ошибку
		return fmt.Errorf("неверный формат длительности: %w", err)
	}

	if ds.Duration <= 0 {
		//Если продолжительность не больше нуля, возврашаем ошибку
		return fmt.Errorf("длительность должна быть положительным числомr")
	}
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distances := spentenergy.Distance(ds.Steps, ds.Height)
	if distances <= 0 {
		return "", fmt.Errorf("расстояние должно быть положительным числом")
	}

	//Рассчет калорий для ходьбы
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		//Если вызов функции неудался, логируем и возвращаем ошибку
		log.Println("Ошибка расчета калорий при ходьбе:", err)
		return "", fmt.Errorf("не удалось рассчитать калории при ходьбе: %w", err)
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distances, calories), nil

}
