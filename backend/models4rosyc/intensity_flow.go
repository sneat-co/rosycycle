package models4rosyc

var _ Intensity = (FlowIntensity)(0)

type FlowIntensity IntensityType

func (v FlowIntensity) Value() IntensityType {
	return IntensityType(v)
}

func (FlowIntensity) FieldName() string {
	return "flow"
}

// Validate checks if the FlowIntensity has a valid value
func (v FlowIntensity) Validate() error {
	return IntensityType(v).Validate()
}
