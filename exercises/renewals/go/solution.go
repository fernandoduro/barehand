package main

import "time"

func Renewals(start string, count int) []string {
	from := parse(start)
	var dates []string
	for n := 1; n <= count; n++ {
		dates = append(dates, renewal(from, n).Format(time.DateOnly))
	}
	return dates
}

func NextRenewal(start, today string) string {
	from, now := parse(start), parse(today)
	months := (now.Year()-from.Year())*12 + int(now.Month()-from.Month())
	n := max(months, 1)
	next := renewal(from, n)
	if !next.After(now) {
		next = renewal(from, n+1)
	}
	return next.Format(time.DateOnly)
}

// renewal counts every month from the start date, so one short month never changes the later ones.
func renewal(from time.Time, n int) time.Time {
	first := time.Date(from.Year(), from.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	lastDay := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(from.Day(), lastDay)-1)
}

func parse(date string) time.Time {
	t, _ := time.Parse(time.DateOnly, date)
	return t
}
