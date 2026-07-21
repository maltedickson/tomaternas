package views

import (
	"fmt"
	"time"
)

func FormatDateTime(t time.Time) string {
	location, err := time.LoadLocation("Europe/Stockholm")
	if err != nil {
		location = time.UTC
	}
	localTime := t.In(location)
	return localTime.Format("2006-01-02 15:04:05")
}

func FormatDateSwedishShort(t time.Time) string {
	swedishMonths := map[time.Month]string{
		time.January:   "jan",
		time.February:  "feb",
		time.March:     "mar",
		time.April:     "apr",
		time.May:       "maj",
		time.June:      "jun",
		time.July:      "jul",
		time.August:    "aug",
		time.September: "sep",
		time.October:   "okt",
		time.November:  "nov",
		time.December:  "dec",
	}

	location, err := time.LoadLocation("Europe/Stockholm")
	if err != nil {
		location = time.UTC
	}
	localTime := t.In(location)

	return fmt.Sprintf(
		"%d %s %d",
		localTime.Day(),
		swedishMonths[localTime.Month()],
		localTime.Year(),
	)
}

func RecipeImgSrc(id int, updatedAt time.Time, variant string, scale int) string {
	return fmt.Sprintf(
		"/uploads/recipes/%d_%s@%dx.jpg?v=%d",
		id,
		variant,
		scale,
		updatedAt.Unix(),
	)
}
