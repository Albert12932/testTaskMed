package task

// RecurrenceConfig задаёт периодичность задачи.
// Rule — строка RRule (RFC 5545), например "FREQ=DAILY;INTERVAL=2".
// Dates — список конкретных дат в формате YYYY-MM-DD.
// Оба поля можно использовать одновременно.
type RecurrenceConfig struct {
	Rule  string   `json:"rule,omitempty"`
	Dates []string `json:"dates,omitempty"`
}
