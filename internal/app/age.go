package app

import (
	"fmt"
	"time"
)

// fullAge считает полное число лет на момент now (дата рождения YYYY-MM-DD).
func fullAge(birthDate string, now time.Time) (int, error) {
	var born time.Time
	var err error
	for _, layout := range []string{"2006-01-02", time.RFC3339, "2006-01-02T15:04:05"} {
		if born, err = time.Parse(layout, birthDate); err == nil {
			break
		}
	}
	if err != nil {
		return 0, fmt.Errorf("некорректная дата рождения %q", birthDate)
	}
	if born.After(now) {
		return 0, fmt.Errorf("дата рождения в будущем")
	}
	age := now.Year() - born.Year()
	if now.Month() < born.Month() || (now.Month() == born.Month() && now.Day() < born.Day()) {
		age--
	}
	if age < 0 || age > 150 {
		return 0, fmt.Errorf("некорректный возраст")
	}
	return age, nil
}
