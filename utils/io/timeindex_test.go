package io

import (
	"testing"
	"time"

	"github.com/alpacahq/marketstore/v4/utils"
)

func init() {
	// Set the timezone to UTC for testing
	utils.InstanceConfig.Timezone = time.UTC
}

func TestTimeToIndex_Daily(t *testing.T) {
	tests := []struct {
		name     string
		date     time.Time
		expected int64
	}{
		{
			name:     "January 1st should return 1",
			date:     time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
			expected: 1,
		},
		{
			name:     "January 2nd should return 2",
			date:     time.Date(2025, time.January, 2, 0, 0, 0, 0, time.UTC),
			expected: 2,
		},
		{
			name:     "June 1st should return 152",
			date:     time.Date(2025, time.June, 1, 0, 0, 0, 0, time.UTC),
			expected: 152,
		},
		{
			name:     "December 31st should return 365",
			date:     time.Date(2025, time.December, 31, 0, 0, 0, 0, time.UTC),
			expected: 365,
		},
		{
			name:     "December 31st on leap year should return 366",
			date:     time.Date(2024, time.December, 31, 0, 0, 0, 0, time.UTC),
			expected: 366,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TimeToIndex(tt.date, utils.Day)
			if result != tt.expected {
				t.Errorf("TimeToIndex(%v, Day) = %d, want %d",
					tt.date, result, tt.expected)
			}
		})
	}
}

func TestTimeToIndex_Minute(t *testing.T) {
	tests := []struct {
		name     string
		date     time.Time
		expected int64
	}{
		{
			name:     "January 1st 00:00 should return 1",
			date:     time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
			expected: 1,
		},
		{
			name:     "January 1st 00:01 should return 2",
			date:     time.Date(2025, time.January, 1, 0, 1, 0, 0, time.UTC),
			expected: 2,
		},
		{
			name:     "January 1st 01:00 should return 61",
			date:     time.Date(2025, time.January, 1, 1, 0, 0, 0, time.UTC),
			expected: 61,
		},
		{
			name:     "January 2nd 00:00 should return 1441",
			date:     time.Date(2025, time.January, 2, 0, 0, 0, 0, time.UTC),
			expected: 1441,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TimeToIndex(tt.date, time.Minute)
			if result != tt.expected {
				t.Errorf("TimeToIndex(%v, Minute) = %d, want %d",
					tt.date, result, tt.expected)
			}
		})
	}
}

func TestTimeToIndex_Hour(t *testing.T) {
	tests := []struct {
		name     string
		date     time.Time
		expected int64
	}{
		{
			name:     "January 1st 00:00 should return 1",
			date:     time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
			expected: 1,
		},
		{
			name:     "January 1st 01:00 should return 2",
			date:     time.Date(2025, time.January, 1, 1, 0, 0, 0, time.UTC),
			expected: 2,
		},
		{
			name:     "January 2nd 00:00 should return 25",
			date:     time.Date(2025, time.January, 2, 0, 0, 0, 0, time.UTC),
			expected: 25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TimeToIndex(tt.date, time.Hour)
			if result != tt.expected {
				t.Errorf("TimeToIndex(%v, Hour) = %d, want %d",
					tt.date, result, tt.expected)
			}
		})
	}
}

func TestIndexToTime_Daily(t *testing.T) {
	tests := []struct {
		name     string
		index    int64
		year     int16
		expected time.Time
	}{
		{
			name:     "Index 1 should return January 1st",
			index:    1,
			year:     2025,
			expected: time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:     "Index 2 should return January 2nd",
			index:    2,
			year:     2025,
			expected: time.Date(2025, time.January, 2, 0, 0, 0, 0, time.UTC),
		},
		{
			name:     "Index 152 should return June 1st",
			index:    152,
			year:     2025,
			expected: time.Date(2025, time.June, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:     "Index 365 should return December 31st",
			index:    365,
			year:     2025,
			expected: time.Date(2025, time.December, 31, 0, 0, 0, 0, time.UTC),
		},
		{
			name:     "Index 366 should return December 31st on leap year",
			index:    366,
			year:     2024,
			expected: time.Date(2024, time.December, 31, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IndexToTime(tt.index, utils.Day, tt.year)
			if !result.Equal(tt.expected) {
				t.Errorf("IndexToTime(%d, Day, %d) = %v, want %v",
					tt.index, tt.year, result, tt.expected)
			}
		})
	}
}

func TestIndexToTime_Minute(t *testing.T) {
	tests := []struct {
		name     string
		index    int64
		year     int16
		expected time.Time
	}{
		{
			name:     "Index 1 should return January 1st 00:00",
			index:    1,
			year:     2025,
			expected: time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:     "Index 2 should return January 1st 00:01",
			index:    2,
			year:     2025,
			expected: time.Date(2025, time.January, 1, 0, 1, 0, 0, time.UTC),
		},
		{
			name:     "Index 61 should return January 1st 01:00",
			index:    61,
			year:     2025,
			expected: time.Date(2025, time.January, 1, 1, 0, 0, 0, time.UTC),
		},
		{
			name:     "Index 1441 should return January 2nd 00:00",
			index:    1441,
			year:     2025,
			expected: time.Date(2025, time.January, 2, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IndexToTime(tt.index, time.Minute, tt.year)
			if !result.Equal(tt.expected) {
				t.Errorf("IndexToTime(%d, Minute, %d) = %v, want %v",
					tt.index, tt.year, result, tt.expected)
			}
		})
	}
}

func TestTimeToOffset_Daily(t *testing.T) {
	tests := []struct {
		name       string
		date       time.Time
		recordSize int32
		expected   int64
	}{
		{
			name:       "January 1st offset should be Headersize + 0 record",
			date:       time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
			recordSize: 16,
			expected:   Headersize,
		},
		{
			name:       "January 2nd offset should be Headersize + 1 records",
			date:       time.Date(2025, time.January, 2, 0, 0, 0, 0, time.UTC),
			recordSize: 16,
			expected:   Headersize + 16,
		},
		{
			name:       "June 1st offset should be Headersize + 151 records",
			date:       time.Date(2025, time.June, 1, 0, 0, 0, 0, time.UTC),
			recordSize: 16,
			expected:   Headersize + 151*16,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TimeToOffset(tt.date, utils.Day, tt.recordSize)
			if result != tt.expected {
				t.Errorf("TimeToOffset(%v, Day, %d) = %d, want %d",
					tt.date, tt.recordSize, result, tt.expected)
			}
		})
	}
}

func TestTimeToOffset_Minute(t *testing.T) {
	tests := []struct {
		name       string
		date       time.Time
		recordSize int32
		expected   int64
	}{
		{
			name:       "January 1st 00:00 offset should be Headersize + 1 record",
			date:       time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
			recordSize: 16,
			expected:   Headersize,
		},
		{
			name:       "January 1st 00:01 offset should be Headersize + 2 records",
			date:       time.Date(2025, time.January, 1, 0, 1, 0, 0, time.UTC),
			recordSize: 16,
			expected:   Headersize + 16,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TimeToOffset(tt.date, time.Minute, tt.recordSize)
			if result != tt.expected {
				t.Errorf("TimeToOffset(%v, Minute, %d) = %d, want %d",
					tt.date, tt.recordSize, result, tt.expected)
			}
		})
	}
}

// TestRoundTrip verifies that TimeToIndex and IndexToTime are true inverses
// of each other for both daily and non-daily timeframes.
func TestRoundTrip_Daily(t *testing.T) {
	dates := []time.Time{
		time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, time.January, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2025, time.June, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, time.December, 31, 0, 0, 0, 0, time.UTC),
		time.Date(2024, time.December, 31, 0, 0, 0, 0, time.UTC), // leap year
	}

	for _, date := range dates {
		t.Run(date.Format("2006-01-02"), func(t *testing.T) {
			index := TimeToIndex(date, utils.Day)
			result := IndexToTime(index, utils.Day, int16(date.Year()))
			if !result.Equal(date) {
				t.Errorf("RoundTrip Daily: TimeToIndex then IndexToTime(%v) = %v, want %v",
					date, result, date)
			}
		})
	}
}

func TestRoundTrip_Minute(t *testing.T) {
	dates := []time.Time{
		time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, time.January, 1, 0, 1, 0, 0, time.UTC),
		time.Date(2025, time.January, 1, 1, 0, 0, 0, time.UTC),
		time.Date(2025, time.January, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2025, time.June, 1, 0, 0, 0, 0, time.UTC),
	}

	for _, date := range dates {
		t.Run(date.Format("2006-01-02 15:04"), func(t *testing.T) {
			index := TimeToIndex(date, time.Minute)
			result := IndexToTime(index, time.Minute, int16(date.Year()))
			if !result.Equal(date) {
				t.Errorf("RoundTrip Minute: TimeToIndex then IndexToTime(%v) = %v, want %v",
					date, result, date)
			}
		})
	}
}

// TestNoZeroIndex verifies that TimeToIndex never returns 0 for any valid
// date, since 0 is used as the hole sentinel in packingReader.
func TestNoZeroIndex(t *testing.T) {
	timeframes := []time.Duration{
		utils.Day,
		time.Minute,
		time.Hour,
	}
	dates := []time.Time{
		time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, time.January, 1, 0, 1, 0, 0, time.UTC),
		time.Date(2025, time.June, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, time.December, 31, 0, 0, 0, 0, time.UTC),
	}

	for _, tf := range timeframes {
		for _, date := range dates {
			t.Run(date.Format("2006-01-02 15:04"), func(t *testing.T) {
				index := TimeToIndex(date, tf)
				if index == 0 {
					t.Errorf("TimeToIndex(%v, %v) returned 0, which is reserved for hole detection",
						date, tf)
				}
			})
		}
	}
}