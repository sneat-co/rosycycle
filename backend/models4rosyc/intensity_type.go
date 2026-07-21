package models4rosyc

import "fmt"

// IntensityType is a base type for intensities like FlowIntensity, HeadacheIntensity, etc.
// The subtypes must implement the Intensity interface
type IntensityType int

const (
	IntensityUndefined = iota // We reserve 0 for empty values
	IntensityNone
	IntensitySpotting // This is useful for menstrual flow metric (and maybe headaches?)
	IntensityLight
	IntensityModerate
	IntensityStrong
	IntensitySevere
)

// Validate returns error if the validate intensity is of unknown value
func (v IntensityType) Validate() error {
	switch v {
	case
		IntensityUndefined,
		IntensityNone,
		IntensitySpotting,
		IntensityLight,
		IntensityModerate,
		IntensityStrong,
		IntensitySevere:
		return nil // OK - known intensity
	}
	return fmt.Errorf("unsupported value: %d", v)
}
