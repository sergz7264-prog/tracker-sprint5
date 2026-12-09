package spentenergy

import "time"

const (
	stepLengthCoefficient      = 0.45
	mInKm                      = 1000
	minInH                     = 60
	walkingCaloriesCoefficient = 0.5
)

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	return 0
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
 sprint5-final
	if duration <= 0 || steps <= 0 {
		return 0
	}
	dist := Distance(steps, height)
	return dist / duration.Hours()
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("некорректные входные параметры")
	}
	speed := MeanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	calories := (weight * speed * minutes) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("некорректные входные параметры")
	}
	speed := MeanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	calories := (weight * speed * minutes) / minInH
	calories *= walkingCaloriesCoefficient
	return calories, nil

	// TODO: реализовать функцию
	return 0
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	return 0, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	return 0, nil
 main
}
