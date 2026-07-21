package models4rosyc

import (
	"testing"
	"time"
)

func TestNewDateKey(t *testing.T) {
	date := time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC)
	key := NewDateKey("user1", date)
	if key == nil {
		t.Fatal("expected non-nil key")
	}
	if got := key.ID.(string); got != "2024-03-15" {
		t.Errorf("key.ID = %q, want %q", got, "2024-03-15")
	}
}

func TestNewDateEntry(t *testing.T) {
	date := time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC)
	entry := NewDateEntry("user1", date)
	if entry == nil || entry.Data == nil {
		t.Fatal("expected non-nil entry and data")
	}
	if entry.ID != "2024-03-15" {
		t.Errorf("entry.ID = %q, want %q", entry.ID, "2024-03-15")
	}
}

func TestNewDatesCollectionRef(t *testing.T) {
	ref := NewDatesCollectionRef("user1")
	if ref.Name() != "dates" {
		t.Errorf("ref.Name() = %q, want %q", ref.Name(), "dates")
	}
}

func TestNewRosyUserEntry(t *testing.T) {
	entry := NewRosyUserEntry("user1")
	if entry == nil || entry.Data == nil {
		t.Fatal("expected non-nil entry and data")
	}
	if entry.ID != "user1" {
		t.Errorf("entry.ID = %q, want %q", entry.ID, "user1")
	}
}

func TestRosyUserDbo_LastCycle(t *testing.T) {
	t.Run("empty cycles returns nil", func(t *testing.T) {
		v := &RosyUserDbo{}
		if v.LastCycle() != nil {
			t.Error("expected nil for empty cycles")
		}
	})
	t.Run("returns last cycle", func(t *testing.T) {
		c1 := &CycleBrief{}
		c2 := &CycleBrief{}
		v := &RosyUserDbo{Cycles: []*CycleBrief{c1, c2}}
		if v.LastCycle() != c2 {
			t.Error("expected last cycle to be returned")
		}
	})
}

func TestRosyUserDbo_LastPeriodStarDate(t *testing.T) {
	d1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	d3 := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		days []*DateDbo
		want time.Time
	}{
		{name: "no days", days: nil, want: time.Time{}},
		{
			name: "no flow days",
			days: []*DateDbo{{Date: d1}},
			want: time.Time{},
		},
		{
			name: "single flow day is first available",
			days: []*DateDbo{{Date: d1, WithIntensities: WithIntensities{Intensities: Intensities{Flow: IntensityModerate}}}},
			want: d1,
		},
		{
			name: "flow day after a no-flow day",
			days: []*DateDbo{
				{Date: d1},
				{Date: d2, WithIntensities: WithIntensities{Intensities: Intensities{Flow: IntensityModerate}}},
			},
			want: d2,
		},
		{
			name: "consecutive flow days returns earliest of the latest run start",
			days: []*DateDbo{
				{Date: d1, WithIntensities: WithIntensities{Intensities: Intensities{Flow: IntensityModerate}}},
				{Date: d2, WithIntensities: WithIntensities{Intensities: Intensities{Flow: IntensityModerate}}},
				{Date: d3, WithIntensities: WithIntensities{Intensities: Intensities{Flow: IntensityNone}}},
			},
			want: d1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &RosyUserDbo{Days: tt.days}
			if got := v.LastPeriodStarDate(); !got.Equal(tt.want) {
				t.Errorf("LastPeriodStarDate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIntensities_IsEmpty(t *testing.T) {
	tests := []struct {
		name string
		v    *Intensities
		want bool
	}{
		{name: "nil", v: nil, want: true},
		{name: "zero value", v: &Intensities{}, want: true},
		{name: "non-empty", v: &Intensities{Flow: IntensityModerate}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.IsEmpty(); got != tt.want {
				t.Errorf("IsEmpty() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIntensity_Value(t *testing.T) {
	if got := FlowIntensity(IntensityModerate).Value(); got != IntensityModerate {
		t.Errorf("FlowIntensity.Value() = %v, want %v", got, IntensityModerate)
	}
	if got := CrampsIntensity(IntensityStrong).Value(); got != IntensityStrong {
		t.Errorf("CrampsIntensity.Value() = %v, want %v", got, IntensityStrong)
	}
	if got := HeadacheIntensity(IntensityLight).Value(); got != IntensityLight {
		t.Errorf("HeadacheIntensity.Value() = %v, want %v", got, IntensityLight)
	}
}

func TestCycleBrief_Validate(t *testing.T) {
	first := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	last := time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC)
	cycleLast := time.Date(2024, 1, 28, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		v       CycleBrief
		wantErr bool
	}{
		{
			name:    "invalid period propagates",
			v:       CycleBrief{},
			wantErr: true,
		},
		{
			name: "cycleLastDate set but periodLastDate zero",
			v: CycleBrief{
				PeriodBrief:   PeriodBrief{PeriodFirstDate: first},
				CycleLastDate: cycleLast,
			},
			wantErr: true,
		},
		{
			name: "valid with cycleLastDate and periodLastDate",
			v: CycleBrief{
				PeriodBrief:   PeriodBrief{PeriodFirstDate: first, PeriodLastDate: last, PeriodDays: 5},
				CycleLastDate: cycleLast,
			},
			wantErr: false,
		},
		{
			name: "valid without cycleLastDate",
			v: CycleBrief{
				PeriodBrief: PeriodBrief{PeriodFirstDate: first, PeriodLastDate: last, PeriodDays: 5},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := tt.v
			if gotErr := v.Validate() != nil; gotErr != tt.wantErr {
				t.Errorf("Validate() error presence = %v, want %v", gotErr, tt.wantErr)
			}
		})
	}
}
