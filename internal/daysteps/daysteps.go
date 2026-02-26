package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию

	//деление строки на слайсы, обработка ошибок
	dataParse := strings.Split(datastring, ",")
	if len(dataParse) != 2 {
		return errors.New("incorrect datastring")
	}

	//преобразование кол-во шагов в int, обработка ошибок
	steps, err := strconv.Atoi(dataParse[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("incorrect steps")
	}

	ds.Steps = steps

	//преобразование проддолжительности в time.Duration, обработка ошибок
	duration, err := time.ParseDuration(dataParse[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("incorrect duration")
	}

	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	//вычисление дистанции в км
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)

	//вычисление потраченных калорий
	spentCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	//возврат строки в указанном формате
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		spentCalories), nil
}
