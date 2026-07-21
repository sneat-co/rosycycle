package models4rosyc

var _ Intensity = CrampsIntensity(0)

type CrampsIntensity IntensityType

func (v CrampsIntensity) Value() IntensityType {
	return IntensityType(v)
}

func (CrampsIntensity) FieldName() string {
	return "cramps"
}

// Validate checks if the CrampsIntensity has a valid value
func (v CrampsIntensity) Validate() error {
	return IntensityType(v).Validate()
}
