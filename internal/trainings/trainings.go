package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	//деление сроки на слайсы, обработка ошибок
	dataParse := strings.Split(datastring, ",")
	if len(dataParse) != 3 {
		return errors.New("incorrect duration")
	}

	//преобразование кол-во шагов в int, обработка ошибок
	steps, err := strconv.Atoi(dataParse[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("incorrect steps")
	}

	t.Steps = steps
	t.TrainingType = dataParse[1]

	//преобразование проддолжительности в time.Duration, обработка ошибок
	duration, err := time.ParseDuration(dataParse[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("incorrect duration")
	}

	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var spentCalories float64
	var err error
	//вычисление потраченных калорий в зависимости от типа тренировки
	switch t.TrainingType {
	case "Бег":
		spentCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			//		log.Println(err)
			return "", err
		}
	case "Ходьба":
		spentCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			//		log.Println(err)
			return "", err
		}
	default:
		//		log.Println(err)
		return "", errors.New("incorrect TrainingType")
	}
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		meanSpeed,
		spentCalories), nil

}
