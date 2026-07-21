package models4rosyc

import (
	"fmt"

	"github.com/dal-go/record/update"
	"github.com/strongo/validation"
)

type Intensities struct {
	Flow     FlowIntensity     `json:"flow,omitempty" firestore:"flow,omitempty"`
	Cramps   CrampsIntensity   `json:"cramps,omitempty" firestore:"cramps,omitempty"`
	Headache HeadacheIntensity `json:"headache,omitempty" firestore:"headache,omitempty"`
}

func (v *Intensities) IsEmpty() bool {
	return v == nil || *v == Intensities{}
}

func (v *Intensities) Validate() error {
	if err := v.Flow.Validate(); err != nil {
		return validation.NewErrBadRecordFieldValue("flow", err.Error())
	}
	if err := v.Cramps.Validate(); err != nil {
		return validation.NewErrBadRecordFieldValue("cramps", err.Error())
	}
	if err := v.Headache.Validate(); err != nil {
		return validation.NewErrBadRecordFieldValue("headache", err.Error())
	}
	return nil
}

type WithIntensities struct {
	Intensities Intensities `json:"intensities,omitempty" firestore:"intensities,omitempty"`
}

func (v *WithIntensities) Validate() error {
	if err := v.Intensities.Validate(); err != nil {
		return validation.NewErrBadRecordFieldValue("intensities", err.Error())
	}
	return nil
}

func (v *WithIntensities) UpdateIntensity(intensities ...Intensity) (updates []update.Update, err error) {
	for _, intensity := range intensities {
		switch value := intensity.(type) {
		case FlowIntensity:
			v.Intensities.Flow = value
		case CrampsIntensity:
			v.Intensities.Cramps = value
		case HeadacheIntensity:
			v.Intensities.Headache = value
		default:
			return nil, fmt.Errorf("unknown field: %T=%v", intensity, value)
		}
		updates = append(updates, update.ByFieldPath([]string{"intensities", intensity.FieldName()}, intensity))
	}
	return
}
