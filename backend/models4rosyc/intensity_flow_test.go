package models4rosyc

import (
	"strings"
	"testing"
)

func TestFlowIntensity_Validate(t *testing.T) {
	type test struct {
		name    string
		v       FlowIntensity
		wantErr string
	}

	tests := []test{
		{
			name:    "valid IntensityNone",
			v:       IntensityNone,
			wantErr: "",
		},
		{
			name:    "valid IntensityLight",
			v:       IntensityLight,
			wantErr: "",
		},
		{
			name:    "valid IntensityModerate",
			v:       IntensityModerate,
			wantErr: "",
		},
		{
			name:    "valid IntensityStrong",
			v:       IntensityStrong,
			wantErr: "",
		},
		{
			name:    "invalid flow intensity",
			v:       FlowIntensity(99),
			wantErr: "unsupported value",
		},
		{
			name:    "invalid negative flow intensity",
			v:       FlowIntensity(-1),
			wantErr: "unsupported value",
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
