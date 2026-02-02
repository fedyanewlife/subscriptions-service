package utils

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func ParseMonthYear(monthYear string) (time.Time, error) {
	parts := strings.Split(monthYear, "-")
	if len(parts) != 2 {
		return time.Time{}, fmt.Errorf("invalid date format")
	}

	month, err := strconv.Atoi(parts[0])
	if err != nil {
		return time.Time{}, fmt.Errorf("month must be number")
	}
	if month < 1 || month > 12 {
		return time.Time{}, fmt.Errorf("month must be between 1 and 12")
	}
	year, err := strconv.Atoi(parts[1])
	if err != nil {
		return time.Time{}, fmt.Errorf("year must be number")
	}
	if year < 0 {
		return time.Time{}, fmt.Errorf("year must be postivie")
	}

	return time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC), nil
}

func IsValidDate(monthYear string) bool {
	_, err := ParseMonthYear(monthYear)
	return err == nil
}

func IsValidDateInterval(startMonthYear, endMonthYear string) bool {
	start, _ := ParseMonthYear(startMonthYear)
	end, _ := ParseMonthYear(endMonthYear)

	return !end.Before(start)
}
