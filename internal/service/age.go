package service

import "time"

func CalculateAge(dob string) int {
	birthDate, _ := time.Parse("2006-01-02", dob)
	now := time.Now()

	age := now.Year() - birthDate.Year()
	if now.YearDay() < birthDate.YearDay() {
		age--
	}
	return age
}
