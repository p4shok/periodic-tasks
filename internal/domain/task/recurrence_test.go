package task

import (
	"testing"
	"time"
)

func TestRecurrenceNormalizeDailyDefaultsStartDate(t *testing.T) {
	defaultStart := time.Date(2026, 4, 7, 14, 30, 0, 0, time.UTC)

	recurrence, err := (&Recurrence{
		Type:       RecurrenceDaily,
		EveryNDays: 3,
	}).Normalize(defaultStart)
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}

	want := time.Date(2026, 4, 7, 0, 0, 0, 0, time.UTC)
	if !recurrence.StartsOn.Equal(want) {
		t.Fatalf("StartsOn = %v, want %v", recurrence.StartsOn, want)
	}
}

func TestRecurrenceOccurrencesBetween(t *testing.T) {
	tests := []struct {
		name       string
		recurrence *Recurrence
		from       time.Time
		to         time.Time
		want       []time.Time
	}{
		{
			name: "daily every second day",
			recurrence: &Recurrence{
				Type:       RecurrenceDaily,
				EveryNDays: 2,
				StartsOn:   date(2026, 4, 1),
			},
			from: date(2026, 4, 1),
			to:   date(2026, 4, 7),
			want: []time.Time{date(2026, 4, 1), date(2026, 4, 3), date(2026, 4, 5), date(2026, 4, 7)},
		},
		{
			name: "monthly day 15",
			recurrence: &Recurrence{
				Type:       RecurrenceMonthly,
				DayOfMonth: 15,
				StartsOn:   date(2026, 4, 1),
			},
			from: date(2026, 4, 1),
			to:   date(2026, 6, 30),
			want: []time.Time{date(2026, 4, 15), date(2026, 5, 15), date(2026, 6, 15)},
		},
		{
			name: "specific dates",
			recurrence: &Recurrence{
				Type:          RecurrenceSpecificDates,
				SpecificDates: []time.Time{date(2026, 4, 12), date(2026, 4, 20), date(2026, 5, 1)},
			},
			from: date(2026, 4, 10),
			to:   date(2026, 4, 30),
			want: []time.Time{date(2026, 4, 12), date(2026, 4, 20)},
		},
		{
			name: "odd days",
			recurrence: &Recurrence{
				Type:     RecurrenceDayParity,
				Parity:   DayParityOdd,
				StartsOn: date(2026, 4, 1),
			},
			from: date(2026, 4, 1),
			to:   date(2026, 4, 5),
			want: []time.Time{date(2026, 4, 1), date(2026, 4, 3), date(2026, 4, 5)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.recurrence.OccurrencesBetween(tt.from, tt.to)
			if err != nil {
				t.Fatalf("OccurrencesBetween() error = %v", err)
			}

			if len(got) != len(tt.want) {
				t.Fatalf("OccurrencesBetween() len = %d, want %d", len(got), len(tt.want))
			}

			for i := range got {
				if !got[i].Equal(tt.want[i]) {
					t.Fatalf("OccurrencesBetween()[%d] = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
