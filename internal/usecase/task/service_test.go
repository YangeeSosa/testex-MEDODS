package task

import (
	"testing"

	taskdomain "example.com/taskservice/internal/domain/task"
)

func TestValidateRecurrence_Default(t *testing.T) {
	got, err := validateRecurrence(taskdomain.Recurrence{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.Type != taskdomain.RecurrenceNone {
		t.Fatalf("expected recurrence none, got %s", got.Type)
	}
}

func TestValidateRecurrence_DailyRequiresPositiveInterval(t *testing.T) {
	_, err := validateRecurrence(taskdomain.Recurrence{
		Type:       taskdomain.RecurrenceDaily,
		EveryNDays: 0,
	})
	if err == nil {
		t.Fatal("expected error for invalid daily interval")
	}
}

func TestValidateRecurrence_MonthlyDayRange(t *testing.T) {
	_, err := validateRecurrence(taskdomain.Recurrence{
		Type:       taskdomain.RecurrenceMonthly,
		DayOfMonth: 31,
	})
	if err == nil {
		t.Fatal("expected error for invalid day_of_month")
	}
}

func TestValidateRecurrence_SpecificDatesAreSortedAndUnique(t *testing.T) {
	got, err := validateRecurrence(taskdomain.Recurrence{
		Type:  taskdomain.RecurrenceSpecificDates,
		Dates: []string{"2026-04-11", "2026-04-10", "2026-04-11"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(got.Dates) != 2 {
		t.Fatalf("expected 2 unique dates, got %d", len(got.Dates))
	}
	if got.Dates[0] != "2026-04-10" || got.Dates[1] != "2026-04-11" {
		t.Fatalf("unexpected normalized dates: %#v", got.Dates)
	}
}
