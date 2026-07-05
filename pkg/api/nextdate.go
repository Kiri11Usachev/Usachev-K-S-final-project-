package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func afterNow(date, now time.Time) bool {
	d := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.Local)
	n := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	return d.After(n)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("empty repeat rule")
	}

	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("empty repeat rule")
	}

	switch parts[0] {
	case "d":
		return nextByDays(now, date, parts)
	case "y":
		return nextByYear(now, date, parts)
	case "w":
		return nextByWeekdays(now, date, parts)
	case "m":
		return nextByMonthDays(now, date, parts)
	default:
		return "", fmt.Errorf("unsupported repeat rule")
	}
}

func nextByDays(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid day repeat rule")
	}

	interval, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", err
	}

	if interval <= 0 || interval > 400 {
		return "", fmt.Errorf("invalid day interval")
	}

	for {
		date = date.AddDate(0, 0, interval)
		if afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}
}

func nextByYear(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) != 1 {
		return "", fmt.Errorf("invalid year repeat rule")
	}

	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}
}

func nextByWeekdays(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid week repeat rule")
	}

	var weekdays [8]bool

	values := strings.Split(parts[1], ",")
	for _, value := range values {
		day, err := strconv.Atoi(value)
		if err != nil {
			return "", err
		}

		if day < 1 || day > 7 {
			return "", fmt.Errorf("invalid weekday")
		}

		weekdays[day] = true
	}

	for i := 0; i < 370*5; i++ {
		date = date.AddDate(0, 0, 1)

		weekday := int(date.Weekday())
		if weekday == 0 {
			weekday = 7
		}

		if weekdays[weekday] && afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}

	return "", fmt.Errorf("next weekday date not found")
}

func nextByMonthDays(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 || len(parts) > 3 {
		return "", fmt.Errorf("invalid month repeat rule")
	}

	var days [32]bool
	lastDay := false
	beforeLastDay := false

	dayValues := strings.Split(parts[1], ",")
	for _, value := range dayValues {
		day, err := strconv.Atoi(value)
		if err != nil {
			return "", err
		}

		switch {
		case day >= 1 && day <= 31:
			days[day] = true
		case day == -1:
			lastDay = true
		case day == -2:
			beforeLastDay = true
		default:
			return "", fmt.Errorf("invalid month day")
		}
	}

	var months [13]bool
	if len(parts) == 3 {
		monthValues := strings.Split(parts[2], ",")
		for _, value := range monthValues {
			month, err := strconv.Atoi(value)
			if err != nil {
				return "", err
			}

			if month < 1 || month > 12 {
				return "", fmt.Errorf("invalid month")
			}

			months[month] = true
		}
	} else {
		for month := 1; month <= 12; month++ {
			months[month] = true
		}
	}

	for i := 0; i < 370*5; i++ {
		date = date.AddDate(0, 0, 1)

		month := int(date.Month())
		if !months[month] {
			continue
		}

		day := date.Day()
		monthLastDay := lastDayOfMonth(date)
		monthBeforeLastDay := monthLastDay - 1

		if days[day] || lastDay && day == monthLastDay || beforeLastDay && day == monthBeforeLastDay {
			if afterNow(date, now) {
				return date.Format(DateFormat), nil
			}
		}
	}

	return "", fmt.Errorf("next month date not found")
}

func lastDayOfMonth(date time.Time) int {
	firstDayOfNextMonth := time.Date(date.Year(), date.Month()+1, 1, 0, 0, 0, 0, time.Local)
	lastDayOfMonth := firstDayOfNextMonth.AddDate(0, 0, -1)

	return lastDayOfMonth.Day()
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	nowValue := r.FormValue("now")
	dateValue := r.FormValue("date")
	repeatValue := r.FormValue("repeat")

	var now time.Time
	var err error

	if nowValue == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(DateFormat, nowValue)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	next, err := NextDate(now, dateValue, repeatValue)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	_, _ = w.Write([]byte(next))
}
