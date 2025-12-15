package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	now := time.Now()
	
	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "Born today",
			dob:      now,
			expected: 0,
		},
		{
			name:     "Born 10 years ago today",
			dob:      now.AddDate(-10, 0, 0),
			expected: 10,
		},
		{
			name:     "Born 10 years ago tomorrow (not yet birthday)",
			dob:      now.AddDate(-10, 0, 1),
			expected: 9,
		},
		{
			name:     "Born 10 years ago yesterday (birthday passed)",
			dob:      now.AddDate(-10, 0, -1),
			expected: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalculateAge(tt.dob); got != tt.expected {
				t.Errorf("CalculateAge() = %v, want %v", got, tt.expected)
			}
		})
	}
}
