package api

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

// Вычисляем следующую дату выполнения задачи
func NextDate(now time.Time, dateStr string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("пустое правило повторения")
	}

	date, err := time.Parse(dateFormat, dateStr)
	if err != nil {
		return "", fmt.Errorf("неверный формат даты: %s", dateStr)
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("неверный формат правила: %s", repeat)
	}

	switch parts[0] {
	case "d":
		return nextDateByDays(now, date, parts)
	case "y":
		return nextDateByYears(now, date)
	case "w":
		return nextDateByWeeks(now, date, parts)
	case "m":
		return nextDateByMonths(now, date, parts)
	default:
		return "", fmt.Errorf("неподдерживаемый формат правила: %s", parts[0])
	}
}

// Обработка правила "d <дни>"
func nextDateByDays(now, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", fmt.Errorf("не указано количество дней")
	}

	days, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", fmt.Errorf("неверное количество дней: %s", parts[1])
	}

	if days <= 0 || days > 400 {
		return "", fmt.Errorf("количество дней должно быть от 1 до 400")
	}

	result := date
	for {
		result = result.AddDate(0, 0, days)
		if isAfter(result, now) {
			break
		}
	}

	return formatDate(result), nil
}

// Обработка правила "y"
func nextDateByYears(now, date time.Time) (string, error) {
	result := date
	for {
		nextYear := result.Year() + 1
		nextMonth := result.Month()
		nextDay := result.Day()

		if nextMonth == time.February && nextDay == 29 && !isLeapYear(nextYear) {
			nextMonth = time.March
			nextDay = 1
		}

		result = time.Date(nextYear, nextMonth, nextDay, 0, 0, 0, 0, time.UTC)

		if isAfter(result, now) {
			break
		}
	}

	return formatDate(result), nil
}

// Обработка правила "w <дни_недели>"
func nextDateByWeeks(now, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", fmt.Errorf("не указаны дни недели")
	}

	daysStr := strings.Split(parts[1], ",")
	weekdays := make(map[int]bool)

	for _, dayStr := range daysStr {
		day, err := strconv.Atoi(dayStr)
		if err != nil || day < 1 || day > 7 {
			return "", fmt.Errorf("неверный день недели: %s", dayStr)
		}
		weekdays[day] = true
	}

	// Начинаем поиск со следующего дня после date
	current := date
	for i := 0; i < 800; i++ { // Увеличиваем лимит до 800 дней
		current = current.AddDate(0, 0, 1)

		weekday := int(current.Weekday())
		if weekday == 0 {
			weekday = 7 // Воскресенье = 7
		}

		if weekdays[weekday] && isAfter(current, now) {
			return formatDate(current), nil
		}
	}

	return "", fmt.Errorf("не удалось найти следующую дату")
}

// Обработка правила "m <дни> [месяцы]"
func nextDateByMonths(now, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", fmt.Errorf("Не указаны дни месяца")
	}
	daysStr := strings.Split(parts[1], ",")
	monthDays := make([]int, 0)

	for _, dayStr := range daysStr {
		day, err := strconv.Atoi(dayStr)
		if err != nil || day < -2 || day == 0 || day > 31 {
			return "", fmt.Errorf("Неверный день месяца: %s", dayStr)
		}
		monthDays = append(monthDays, day)
	}

	months := make([]int, 0)
	if len(parts) > 2 {
		monthsStr := strings.Split(parts[2], ",")
		for _, monthStr := range monthsStr {
			month, err := strconv.Atoi(monthStr)
			if err != nil || month < 1 || month > 12 {
				return "", fmt.Errorf("Неверный месяц: %s", monthStr)
			}
			months = append(months, month)
		}
	}
	candidates := make([]time.Time, 0)

	current := date
	for i := 0; i < 800; i++ {
		current = current.AddDate(0, 0, 1)

		currentMonth := int(current.Month())
		currentYear := current.Year()

		if len(months) > 0 {
			monthValid := false
			for _, m := range months {
				if m == currentMonth {
					monthValid = true
					break
				}
			}
			if !monthValid {
				continue
			}
		}
		lastDay := daysInMonth(currentYear, currentMonth)
		for _, day := range monthDays {
			if day == -1 && current.Day() == lastDay {
				candidates = append(candidates, current)
				break
			} else if day == -2 && current.Day() == lastDay-1 {
				candidates = append(candidates, current)
				break
			} else if day == current.Day() {
				candidates = append(candidates, current)
				break
			}
		}
	}
	for _, candidate := range candidates {
		if isAfter(candidate, now) {
			return formatDate(candidate), nil
		}
	}

	return "", fmt.Errorf("Не удалось найти следующую дату")
}

// Проверка даты (больше текуцщей)
func isAfter(date, now time.Time) bool {
	dateOnly := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	nowOnly := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return dateOnly.After(nowOnly)
}

func formatDate(date time.Time) string {
	return date.Format(dateFormat)
}

// Количество дней в месяце
func daysInMonth(year, month int) int {
	return time.Date(year, time.Month(month+1), 0, 0, 0, 0, 0, time.UTC).Day()
}

// Проверка високосного года
func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}
