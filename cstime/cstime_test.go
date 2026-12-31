package cstime

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/crowdsecurity/go-cs-lib/cstest"
)

func TestParseDuration(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    time.Duration
		wantErr string
	}{
		{
			name:  "OnlyDays",
			input: "2d",
			want:  48 * time.Hour,
		},
		{
			name:  "NegativeDays",
			input: "-2d",
			want:  -48 * time.Hour,
		},
		{
			name:  "DaysHours",
			input: "1d2h",
			want:  26 * time.Hour,
		},
		{
			name:  "NegativeDaysHours",
			input: "-1d2h",
			want:  -26 * time.Hour,
		},
		{
			name:    "MisplacedNegative",
			input:   "1d-2h",
			wantErr: "misplaced negative sign",
		},
		{
			name:  "HoursMinutesSeconds",
			input: "2h45m30s",
			want:  2*time.Hour + 45*time.Minute + 30*time.Second,
		},
		{
			name:    "InvalidUnit",
			input:   "2x",
			wantErr: `time: unknown unit "x" in duration "2x"`,
		},
		{
			name:    "InvalidUnitDays",
			input:   "2x3h",
			wantErr: `time: unknown unit "x" in duration "2x3h"`,
		},
		{
			name:    "InvalidUnitRemainder",
			input:   "2d3x",
			wantErr: `time: unknown unit "x" in duration "3x"`,
		},
		{
			name:    "EmptyInput",
			input:   "",
			wantErr: "empty duration string",
		},
		{
			name:  "MaxDays",
			input: "106751d",
			want:  106751 * 24 * time.Hour,
		},
		{
			name:  "MaxDaysHours",
			input: "106751d23h",
			want:  106751*24*time.Hour + 23*time.Hour,
		},
		{
			name:    "DaysOverflow",
			input:   "106752d",
			wantErr: `invalid duration "106752d": out of range`,
		},
		{
			name:    "NegativeDaysOverflow",
			input:   "-106752d",
			wantErr: `invalid duration "-106752d": out of range`,
		},
		{
			name:    "DaysOverflowWrapsPositive",
			input:   "99999999999d",
			wantErr: `invalid duration "99999999999d": out of range`,
		},
		{
			name:    "DaysHoursOverflow",
			input:   "106751d24h",
			wantErr: `invalid duration "106751d24h": out of range`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseDurationWithDays(tc.input)
			cstest.RequireErrorContains(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
