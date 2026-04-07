package task

import (
	"fmt"
	"slices"
	"time"
)

type RecurrenceType string
type DayParity string

const (
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthly       RecurrenceType = "monthly"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceDayParity     RecurrenceType = "day_parity"

	DayParityEven DayParity = "even"
	DayParityOdd  DayParity = "odd"
)

type Recurrence struct {
	Type          RecurrenceType `json:"type"`
	EveryNDays    int            `json:"every_n_days,omitempty"`
	DayOfMonth    int            `json:"day_of_month,omitempty"`
	SpecificDates []time.Time    `json:"specific_dates,omitempty"`
	Parity        DayParity      `json:"parity,omitempty"`
	StartsOn      time.Time      `json:"starts_on,omitempty"`
}

func (r RecurrenceType) Valid() bool {
	switch r {
	case RecurrenceDaily, RecurrenceMonthly, RecurrenceSpecificDates, RecurrenceDayParity:
		return true
	default:
		return false
	}
}

func (p DayParity) Valid() bool {
	switch p {
	case DayParityEven, DayParityOdd:
		return true
	default:
		return false
	}
}

func (r *Recurrence) Normalize(defaultStart time.Time) (*Recurrence, error) {
	if r == nil {
		return nil, nil
	}

	normalized := *r
	if !normalized.Type.Valid() {
		return nil, fmt.Errorf("invalid recurrence type")
	}

	switch normalized.Type {
	case RecurrenceDaily:
		if normalized.EveryNDays <= 0 {
			return nil, fmt.Errorf("every_n_days must be positive")
		}

		normalized.DayOfMonth = 0
		normalized.SpecificDates = nil
		normalized.Parity = ""
		normalized.StartsOn = normalizeDateOrDefault(normalized.StartsOn, defaultStart)
	case RecurrenceMonthly:
		if normalized.DayOfMonth < 1 || normalized.DayOfMonth > 30 {
			return nil, fmt.Errorf("day_of_month must be between 1 and 30")
		}

		normalized.EveryNDays = 0
		normalized.SpecificDates = nil
		normalized.Parity = ""
		normalized.StartsOn = normalizeDateOrDefault(normalized.StartsOn, defaultStart)
	case RecurrenceSpecificDates:
		if len(normalized.SpecificDates) == 0 {
			return nil, fmt.Errorf("specific_dates must not be empty")
		}

		dates := make([]time.Time, 0, len(normalized.SpecificDates))
		for _, date := range normalized.SpecificDates {
			if date.IsZero() {
				return nil, fmt.Errorf("specific_dates contains zero date")
			}

			dates = append(dates, normalizeDate(date))
		}

		slices.SortFunc(dates, func(a, b time.Time) int {
			switch {
			case a.Before(b):
				return -1
			case a.After(b):
				return 1
			default:
				return 0
			}
		})

		normalized.SpecificDates = uniqueDates(dates)
		normalized.EveryNDays = 0
		normalized.DayOfMonth = 0
		normalized.Parity = ""
		normalized.StartsOn = time.Time{}
	case RecurrenceDayParity:
		if !normalized.Parity.Valid() {
			return nil, fmt.Errorf("parity must be even or odd")
		}

		normalized.EveryNDays = 0
		normalized.DayOfMonth = 0
		normalized.SpecificDates = nil
		normalized.StartsOn = normalizeDateOrDefault(normalized.StartsOn, defaultStart)
	}

	return &normalized, nil
}

func (r *Recurrence) OccurrencesBetween(from, to time.Time) ([]time.Time, error) {
	if r == nil {
		return nil, nil
	}

	if from.After(to) {
		return nil, fmt.Errorf("from date must be before or equal to to date")
	}

	from = normalizeDate(from)
	to = normalizeDate(to)

	switch r.Type {
	case RecurrenceDaily:
		return r.dailyOccurrences(from, to), nil
	case RecurrenceMonthly:
		return r.monthlyOccurrences(from, to), nil
	case RecurrenceSpecificDates:
		return r.specificDateOccurrences(from, to), nil
	case RecurrenceDayParity:
		return r.dayParityOccurrences(from, to), nil
	default:
		return nil, fmt.Errorf("invalid recurrence type")
	}
}

func (r *Recurrence) dailyOccurrences(from, to time.Time) []time.Time {
	start := normalizeDateOrDefault(r.StartsOn, from)
	if to.Before(start) {
		return nil
	}

	current := start
	for current.Before(from) {
		current = current.AddDate(0, 0, r.EveryNDays)
	}

	dates := make([]time.Time, 0)
	for !current.After(to) {
		dates = append(dates, current)
		current = current.AddDate(0, 0, r.EveryNDays)
	}

	return dates
}

func (r *Recurrence) monthlyOccurrences(from, to time.Time) []time.Time {
	start := normalizeDateOrDefault(r.StartsOn, from)
	if to.Before(start) {
		return nil
	}

	cursor := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC)
	dates := make([]time.Time, 0)
	for !cursor.After(to) {
		candidate := time.Date(cursor.Year(), cursor.Month(), r.DayOfMonth, 0, 0, 0, 0, time.UTC)
		if !candidate.Before(from) && !candidate.After(to) && !candidate.Before(start) {
			dates = append(dates, candidate)
		}

		cursor = cursor.AddDate(0, 1, 0)
	}

	return dates
}

func (r *Recurrence) specificDateOccurrences(from, to time.Time) []time.Time {
	dates := make([]time.Time, 0)
	for _, candidate := range r.SpecificDates {
		if candidate.Before(from) || candidate.After(to) {
			continue
		}

		dates = append(dates, candidate)
	}

	return dates
}

func (r *Recurrence) dayParityOccurrences(from, to time.Time) []time.Time {
	start := normalizeDateOrDefault(r.StartsOn, from)
	if to.Before(start) {
		return nil
	}

	dates := make([]time.Time, 0)
	for candidate := from; !candidate.After(to); candidate = candidate.AddDate(0, 0, 1) {
		if candidate.Before(start) {
			continue
		}

		isEven := candidate.Day()%2 == 0
		if (r.Parity == DayParityEven && isEven) || (r.Parity == DayParityOdd && !isEven) {
			dates = append(dates, candidate)
		}
	}

	return dates
}

func normalizeDateOrDefault(value, fallback time.Time) time.Time {
	if value.IsZero() {
		return normalizeDate(fallback)
	}

	return normalizeDate(value)
}

func normalizeDate(value time.Time) time.Time {
	return time.Date(value.UTC().Year(), value.UTC().Month(), value.UTC().Day(), 0, 0, 0, 0, time.UTC)
}

func uniqueDates(values []time.Time) []time.Time {
	if len(values) == 0 {
		return nil
	}

	result := []time.Time{values[0]}
	for _, value := range values[1:] {
		if value.Equal(result[len(result)-1]) {
			continue
		}

		result = append(result, value)
	}

	return result
}
