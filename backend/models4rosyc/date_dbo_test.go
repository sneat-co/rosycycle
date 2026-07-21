package models4rosyc

import (
	"strings"
	"testing"
	"time"
)

func TestDateDbo_Validate(t *testing.T) {
	tests := []struct {
		name    string
		in      DateDbo
		wantErr string
	}{
		{name: "zero date -> error", in: DateDbo{}, wantErr: "missing required field"},
		{name: "valid date no intensities", in: DateDbo{Date: time.Now()}, wantErr: ""},
		{name: "invalid intensity -> wrapped error", in: DateDbo{Date: time.Now(), WithIntensities: WithIntensities{Intensities: Intensities{Flow: FlowIntensity(999)}}}, wantErr: "bad value for field [intensities]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.in.Validate()
			if err != nil && tt.wantErr == "" {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("want err containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}
