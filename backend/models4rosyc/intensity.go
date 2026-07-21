package models4rosyc

type Intensity interface {
	FieldName() string
	Validate() error
	Value() IntensityType
}
