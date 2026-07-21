package models4rosyc

import (
	"strings"
	"testing"
)

func TestIntensities_Validate(t *testing.T) {
	tests := []struct {
		name    string
		in      Intensities
		wantErr string
	}{
		{name: "empty ok", in: Intensities{}, wantErr: ""},
		{name: "valid values", in: Intensities{Flow: IntensityLight, Cramps: IntensityModerate, Headache: IntensitySevere}, wantErr: ""},
		{name: "invalid flow", in: Intensities{Flow: FlowIntensity(99)}, wantErr: "flow"},
		{name: "invalid cramps", in: Intensities{Cramps: CrampsIntensity(99)}, wantErr: "cramps"},
		{name: "invalid headache", in: Intensities{Headache: HeadacheIntensity(99)}, wantErr: "headache"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.in.Validate()
			if err != nil && tt.wantErr == "" {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("want err %q, got %v", tt.wantErr, err)
				}
			}
		})
	}
}

func TestWithIntensities_UpdateIntensity(t *testing.T) {
	wi := &WithIntensities{}

	updates, err := wi.UpdateIntensity(FlowIntensity(IntensityModerate))
	if err != nil {
		t.Fatalf("UpdateIntensity(flow) error: %v", err)
	}
	if wi.Intensities.Flow != IntensityModerate {
		t.Fatalf("flow not updated, got=%v", wi.Intensities.Flow)
	}
	if len(updates) != 1 {
		t.Fatalf("want 1 update, got %d", len(updates))
	}

	updates, err = wi.UpdateIntensity(CrampsIntensity(IntensityLight), HeadacheIntensity(IntensityLight))
	if err != nil {
		t.Fatalf("UpdateIntensity(cramps,headache) error: %v", err)
	}
	if wi.Intensities.Cramps != IntensityLight || wi.Intensities.Headache != IntensityLight {
		t.Fatalf("intensities not updated correctly: %+v", wi.Intensities)
	}
	if len(updates) != 2 {
		t.Fatalf("want 2 updates, got %d", len(updates))
	}
}

// unknownType is used to emulate a wrong Intensity implementation
// without exposing any extra type from production code

type unknownType int

func (unknownType) FieldName() string    { return "unknown" }
func (unknownType) Validate() error      { return nil }
func (unknownType) Value() IntensityType { return 1 }

func TestWithIntensities_UpdateIntensity_UnknownType(t *testing.T) {
	wi := &WithIntensities{}
	// This compiles because unknownType has FieldName method, but
	// it is not one of the supported intensity types in switch statement.
	_, err := wi.UpdateIntensity(unknownType(1))
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("expected unknown field error, got %v", err)
	}
}
