package models4rosyc

import (
	"strings"
	"testing"
	"time"
)

func TestPeriodBrief_Validate(t *testing.T) {
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)
	future := now.Add(24 * time.Hour)

	type test struct {
		name    string
		v       PeriodBrief
		wantErr string
	}

	tests := []test{
		{
			name:    "valid with only first date",
			v:       PeriodBrief{PeriodFirstDate: now},
			wantErr: "",
		},
		{
			name:    "valid with started and ended",
			v:       PeriodBrief{PeriodFirstDate: yesterday, PeriodLastDate: now, PeriodDays: 2},
			wantErr: "",
		},
		{
			name:    "valid with started and ended at same time",
			v:       PeriodBrief{PeriodFirstDate: now, PeriodLastDate: now, PeriodDays: 1},
			wantErr: "",
		},
		{
			name:    "valid with future dates",
			v:       PeriodBrief{PeriodFirstDate: now, PeriodLastDate: future, PeriodDays: 2},
			wantErr: "",
		},
		{
			name:    "invalid with zero started",
			v:       PeriodBrief{PeriodFirstDate: time.Time{}},
			wantErr: "bad value for field [periodFirstDate]: missing required field",
		},
		{
			name:    "invalid with negative periodDays",
			v:       PeriodBrief{PeriodFirstDate: now, PeriodDays: -1},
			wantErr: "bad value for field [days]: must be >= 0",
		},
		{
			name:    "invalid with ended before started",
			v:       PeriodBrief{PeriodFirstDate: now, PeriodLastDate: yesterday},
			wantErr: "bad value for field [periodLastDate]: must be after periodFirstDate",
		},
		{
			name:    "invalid with wrong periodDays count",
			v:       PeriodBrief{PeriodFirstDate: yesterday, PeriodLastDate: now, PeriodDays: 5},
			wantErr: "bad value for field [periodDays]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.v.Validate()
			if err != nil && tt.wantErr == "" {
				t.Errorf("Validate() unexpected error = %v", err)
			}
			if err == nil && tt.wantErr != "" {
				t.Errorf("Validate() expected error containing %q but got none", tt.wantErr)
			}
			if err != nil && tt.wantErr != "" && !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Validate()\n\terror = %v\n\twantErr %v", err, tt.wantErr)
			}
		})
	}
}
