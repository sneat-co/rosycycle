package models4rosyc

import (
	"strings"
	"testing"
)

func TestCrampsIntensity_Validate(t *testing.T) {
	type test struct {
		name    string
		v       CrampsIntensity
		wantErr string
	}

	tests := []test{
		{
			name:    "valid CrampsNone",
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
			name:    "invalid cramps intensity",
			v:       CrampsIntensity(99),
			wantErr: "unsupported value",
		},
		{
			name:    "invalid negative cramps intensity",
			v:       CrampsIntensity(-1),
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
