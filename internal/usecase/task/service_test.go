package task

import (
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// date парсит строку YYYY-MM-DD в time.Time. Паникует при невалидном значении.
func date(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

var anchor = date("2026-01-01")

// --- expandRule ---

func TestExpandRule(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{
			input: "EVEN_DAYS",
			want:  "FREQ=MONTHLY;BYMONTHDAY=2,4,6,8,10,12,14,16,18,20,22,24,26,28,30",
		},
		{
			input: "ODD_DAYS",
			want:  "FREQ=MONTHLY;BYMONTHDAY=1,3,5,7,9,11,13,15,17,19,21,23,25,27,29,31",
		},
		{
			input: "FREQ=DAILY;INTERVAL=2",
			want:  "FREQ=DAILY;INTERVAL=2",
		},
		{
			input: "",
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := expandRule(tt.input)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// --- validateRecurrence ---

func TestValidateRecurrence(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *taskdomain.RecurrenceConfig
		wantErr bool
	}{
		{
			name: "nil is valid",
			cfg:  nil,
		},
		{
			name: "valid rrule",
			cfg:  &taskdomain.RecurrenceConfig{Rule: "FREQ=DAILY;INTERVAL=2"},
		},
		{
			name: "EVEN_DAYS alias is valid",
			cfg:  &taskdomain.RecurrenceConfig{Rule: "EVEN_DAYS"},
		},
		{
			name: "ODD_DAYS alias is valid",
			cfg:  &taskdomain.RecurrenceConfig{Rule: "ODD_DAYS"},
		},
		{
			name: "valid dates",
			cfg:  &taskdomain.RecurrenceConfig{Dates: []string{"2026-05-01", "2026-06-15"}},
		},
		{
			name: "rule and dates together",
			cfg:  &taskdomain.RecurrenceConfig{Rule: "FREQ=WEEKLY;BYDAY=MO", Dates: []string{"2026-05-01"}},
		},
		{
			name:    "empty config",
			cfg:     &taskdomain.RecurrenceConfig{},
			wantErr: true,
		},
		{
			name:    "invalid rrule string",
			cfg:     &taskdomain.RecurrenceConfig{Rule: "FREQ=INVALID"},
			wantErr: true,
		},
		{
			name:    "wrong date format",
			cfg:     &taskdomain.RecurrenceConfig{Dates: []string{"01-05-2026"}},
			wantErr: true,
		},
		{
			name:    "non-date string",
			cfg:     &taskdomain.RecurrenceConfig{Dates: []string{"not-a-date"}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRecurrence(tt.cfg)
			if tt.wantErr && err == nil {
				t.Error("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

// --- calcOccurrences ---

func TestCalcOccurrences(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *taskdomain.RecurrenceConfig
		from    string
		to      string
		want    []string
		wantErr bool
	}{
		{
			name: "daily every 7 days",
			cfg:  &taskdomain.RecurrenceConfig{Rule: "FREQ=DAILY;INTERVAL=7"},
			from: "2026-05-01",
			to:   "2026-05-31",
			want: []string{"2026-05-07", "2026-05-14", "2026-05-21", "2026-05-28"},
		},
		{
			name: "monthly on 15th",
			cfg:  &taskdomain.RecurrenceConfig{Rule: "FREQ=MONTHLY;BYMONTHDAY=15"},
			from: "2026-05-01",
			to:   "2026-05-31",
			want: []string{"2026-05-15"},
		},
		{
			name: "specific dates filtered to range",
			cfg:  &taskdomain.RecurrenceConfig{Dates: []string{"2026-05-01", "2026-05-15", "2026-06-01"}},
			from: "2026-05-01",
			to:   "2026-05-31",
			want: []string{"2026-05-01", "2026-05-15"},
		},
		{
			name: "even days of month",
			cfg:  &taskdomain.RecurrenceConfig{Rule: "FREQ=MONTHLY;BYMONTHDAY=2,4,6,8,10,12,14,16,18,20,22,24,26,28,30"},
			from: "2026-05-01",
			to:   "2026-05-31",
			want: []string{
				"2026-05-02", "2026-05-04", "2026-05-06", "2026-05-08", "2026-05-10",
				"2026-05-12", "2026-05-14", "2026-05-16", "2026-05-18", "2026-05-20",
				"2026-05-22", "2026-05-24", "2026-05-26", "2026-05-28", "2026-05-30",
			},
		},
		{
			name: "no occurrences returns empty slice not nil",
			cfg:  &taskdomain.RecurrenceConfig{Dates: []string{"2026-01-01"}},
			from: "2026-05-01",
			to:   "2026-05-31",
			want: []string{},
		},
		{
			name: "date in both rule and dates is deduplicated",
			cfg: &taskdomain.RecurrenceConfig{
				Rule:  "FREQ=MONTHLY;BYMONTHDAY=15",
				Dates: []string{"2026-05-15"},
			},
			from: "2026-05-01",
			to:   "2026-05-31",
			want: []string{"2026-05-15"},
		},
		{
			name: "result is sorted when mixing rule and dates",
			cfg: &taskdomain.RecurrenceConfig{
				Rule:  "FREQ=MONTHLY;BYMONTHDAY=20",
				Dates: []string{"2026-05-05"},
			},
			from: "2026-05-01",
			to:   "2026-05-31",
			want: []string{"2026-05-05", "2026-05-20"},
		},
		{
			name: "duplicate dates in config are deduplicated",
			cfg:  &taskdomain.RecurrenceConfig{Dates: []string{"2026-05-10", "2026-05-10"}},
			from: "2026-05-01",
			to:   "2026-05-31",
			want: []string{"2026-05-10"},
		},
		{
			name: "from equals to returns single matching date",
			cfg:  &taskdomain.RecurrenceConfig{Rule: "FREQ=DAILY;INTERVAL=1"},
			from: "2026-05-07",
			to:   "2026-05-07",
			want: []string{"2026-05-07"},
		},
		{
			name:    "invalid rrule string returns error",
			cfg:     &taskdomain.RecurrenceConfig{Rule: "FREQ=INVALID"},
			from:    "2026-05-01",
			to:      "2026-05-31",
			wantErr: true,
		},
		{
			// calcOccurrences не расширяет алиасы — это делает validate перед сохранением.
			// В БД всегда хранится полная RRule строка, не алиас.
			name:    "unexpanded alias is not valid rrule",
			cfg:     &taskdomain.RecurrenceConfig{Rule: "EVEN_DAYS"},
			from:    "2026-05-01",
			to:      "2026-05-31",
			wantErr: true,
		},
		{
			name:    "invalid date in dates returns error",
			cfg:     &taskdomain.RecurrenceConfig{Dates: []string{"not-a-date"}},
			from:    "2026-05-01",
			to:      "2026-05-31",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calcOccurrences(tt.cfg, anchor, date(tt.from), date(tt.to))

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got == nil {
				t.Fatal("expected non-nil slice, got nil")
			}

			if len(got) != len(tt.want) {
				t.Fatalf("got %d occurrences %v, want %d %v", len(got), formatDates(got), len(tt.want), tt.want)
			}

			for i, want := range tt.want {
				got := got[i].Format("2006-01-02")
				if got != want {
					t.Errorf("occurrence[%d]: got %s, want %s", i, got, want)
				}
			}
		})
	}
}

func formatDates(ts []time.Time) []string {
	result := make([]string, len(ts))
	for i, t := range ts {
		result[i] = t.Format("2006-01-02")
	}
	return result
}
