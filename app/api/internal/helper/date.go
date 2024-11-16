package helper

import "time"

func GetLastDay(day int) []string {
	var dates []string
	for i := day; i > 0; i-- {
		dates = append(dates, time.Now().Add(time.Duration(day-i)*time.Hour*-24).Format(time.DateOnly))
	}

	return dates
}
