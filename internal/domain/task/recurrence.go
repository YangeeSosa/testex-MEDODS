package task

import "time"

type RecurrenceType string

const (
	RecurrenceNone          RecurrenceType = "none"
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthly       RecurrenceType = "monthly"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceEvenDays      RecurrenceType = "even_days"
	RecurrenceOddDays       RecurrenceType = "odd_days"
)

type Recurrence struct {
	Type       RecurrenceType `json:"type"`
	EveryNDays int            `json:"every_n_days,omitempty"`
	DayOfMonth int            `json:"day_of_month,omitempty"`
	Dates      []string       `json:"dates,omitempty"`
}

func DefaultRecurrence() Recurrence {
	return Recurrence{Type: RecurrenceNone}
}

func (t RecurrenceType) Valid() bool {
	switch t {
	case RecurrenceNone, RecurrenceDaily, RecurrenceMonthly, RecurrenceSpecificDates, RecurrenceEvenDays, RecurrenceOddDays:
		return true
	default:
		return false
	}
}

func (r Recurrence) Matches(day time.Time, anchor time.Time) bool {
	date := dateOnly(day)

	switch r.Type {
	case RecurrenceDaily:
		if r.EveryNDays <= 0 {
			return false
		}

		start := dateOnly(anchor)
		if date.Before(start) {
			return false
		}

		diff := int(date.Sub(start).Hours() / 24)
		return diff%r.EveryNDays == 0
	case RecurrenceMonthly:
		return date.Day() == r.DayOfMonth
	case RecurrenceSpecificDates:
		for _, raw := range r.Dates {
			parsed, err := time.Parse("2006-01-02", raw)
			if err != nil {
				continue
			}
			if parsed.Equal(date) {
				return true
			}
		}
		return false
	case RecurrenceEvenDays:
		return date.Day()%2 == 0
	case RecurrenceOddDays:
		return date.Day()%2 == 1
	default:
		return false
	}
}

func dateOnly(value time.Time) time.Time {
	utc := value.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}
