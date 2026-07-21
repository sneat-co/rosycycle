package models4rosyc

var _ Intensity = (HeadacheIntensity)(0)

type HeadacheIntensity IntensityType

func (v HeadacheIntensity) Value() IntensityType {
	return IntensityType(v)
}

func (HeadacheIntensity) FieldName() string {
	return "headache"
}

// Validate checks if the FlowIntensity has a valid value
func (v HeadacheIntensity) Validate() error {
	return IntensityType(v).Validate()
}
