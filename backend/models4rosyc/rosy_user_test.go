package models4rosyc

import (
	"strings"
	"testing"
	"time"
)

func TestRosyUserDbo_Validate(t *testing.T) {
	type test struct {
		name    string
		v       RosyUserDbo
		wantErr string
	}

	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)

	tests := []test{
		{
			name:    "valid empty user",
			v:       RosyUserDbo{},
			wantErr: "",
		},
		{
			name: "valid user with periods",
			v: RosyUserDbo{
				Cycles: []*CycleBrief{
					{
						PeriodBrief: PeriodBrief{
							PeriodFirstDate: yesterday,
							PeriodLastDate:  now,
							PeriodDays:      2,
						},
					},
				},
			},
			wantErr: "",
		},
		{
			name: "valid user with average",
			v: RosyUserDbo{
				Average: &Average{
					CycleDays:    28,
					BleedingDays: 5,
				},
			},
			wantErr: "",
		},
		{
			name: "valid user with all fields",
			v: RosyUserDbo{
				Cycles: []*CycleBrief{
					{
						PeriodBrief: PeriodBrief{
							PeriodFirstDate: yesterday,
							PeriodLastDate:  now,
							PeriodDays:      2,
						},
					},
				},
				Average: &Average{
					CycleDays:    28,
					BleedingDays: 5,
				},
			},
			wantErr: "",
		},
		{
			name: "invalid user with negative cycleDays",
			v: RosyUserDbo{
				Average: &Average{
					CycleDays: -1,
				},
			},
			wantErr: "bad value for field [cycleDays]: must be non-negative",
		},
		{
			name: "invalid user with cycleDays > 100",
			v: RosyUserDbo{
				Average: &Average{
					CycleDays: 101,
				},
			},
			wantErr: "bad value for field [cycleDays]: must be less than or equal to 100",
		},
		{
			name: "invalid user with negative bleedingDays",
			v: RosyUserDbo{
				Average: &Average{
					BleedingDays: -1,
				},
			},
			wantErr: "bad value for field [bleedingDays]: must be non-negative",
		},
		{
			name: "invalid user with bleedingDays > 30",
			v: RosyUserDbo{
				Average: &Average{
					BleedingDays: 31,
				},
			},
			wantErr: "bad value for field [bleedingDays]: must be less than or equal to 30",
		},
		{
			name: "invalid user with bleedingDays > cycleDays",
			v: RosyUserDbo{
				Average: &Average{
					CycleDays:    20,
					BleedingDays: 21,
				},
			},
			wantErr: "bad value for field [bleedingDays]: must be less than or equal to cycleDays",
		},
		{
			name: "invalid user with nil period",
			v: RosyUserDbo{
				Cycles: []*CycleBrief{nil},
			},
			wantErr: "bad value for field [periods[0]]: missing required field",
		},
		{
			name: "invalid user with invalid period",
			v: RosyUserDbo{
				Cycles: []*CycleBrief{
					{
						PeriodBrief: PeriodBrief{
							PeriodFirstDate: time.Time{}, // Zero time is invalid
						},
					},
				},
			},
			wantErr: "periods[0]: bad value for field [periodFirstDate]: missing required field",
		},
		{
			name: "invalid user with invalid day",
			v: RosyUserDbo{
				Days: []*DateDbo{{Date: time.Time{}}}, // zero date invalid
			},
			wantErr: "days[0]: bad value for field [date]: missing required field",
		},
		{
			name: "invalid user with day having a note",
			v: RosyUserDbo{
				Days: []*DateDbo{{Date: now, Note: "should be empty"}},
			},
			wantErr: "should be empty string in RosyUserDbo",
		},
		{
			name: "invalid user with days out of order",
			v: RosyUserDbo{
				Days: []*DateDbo{
					{Date: now},
					{Date: yesterday},
				},
			},
			wantErr: "is before days[0].date",
		},
		{
			name: "valid user with ordered days",
			v: RosyUserDbo{
				Days: []*DateDbo{
					{Date: yesterday},
					{Date: now},
				},
			},
			wantErr: "",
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
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAverage_Validate(t *testing.T) {
	type test struct {
		name    string
		v       Average
		wantErr string
	}

	tests := []test{
		{
			name:    "valid empty average",
			v:       Average{},
			wantErr: "",
		},
		{
			name: "valid average with cycleDays only",
			v: Average{
				CycleDays: 28,
			},
			wantErr: "",
		},
		{
			name: "valid average with bleedingDays only",
			v: Average{
				BleedingDays: 5,
			},
			wantErr: "",
		},
		{
			name: "valid average with all fields",
			v: Average{
				CycleDays:    28,
				BleedingDays: 5,
			},
			wantErr: "",
		},
		{
			name: "valid average with equal cycleDays and bleedingDays",
			v: Average{
				CycleDays:    5,
				BleedingDays: 5,
			},
			wantErr: "",
		},
		{
			name: "invalid average with negative cycleDays",
			v: Average{
				CycleDays: -1,
			},
			wantErr: "bad value for field [cycleDays]: must be non-negative",
		},
		{
			name: "invalid average with cycleDays > 100",
			v: Average{
				CycleDays: 101,
			},
			wantErr: "bad value for field [cycleDays]: must be less than or equal to 100",
		},
		{
			name: "invalid average with negative bleedingDays",
			v: Average{
				BleedingDays: -1,
			},
			wantErr: "bad value for field [bleedingDays]: must be non-negative",
		},
		{
			name: "invalid average with bleedingDays > 30",
			v: Average{
				BleedingDays: 31,
			},
			wantErr: "bad value for field [bleedingDays]: must be less than or equal to 30",
		},
		{
			name: "invalid average with bleedingDays > cycleDays",
			v: Average{
				CycleDays:    20,
				BleedingDays: 21,
			},
			wantErr: "bad value for field [bleedingDays]: must be less than or equal to cycleDays",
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
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
