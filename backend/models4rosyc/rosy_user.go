package models4rosyc

import (
	"fmt"
	"time"

	"github.com/dal-go/dalgo/record"
	"github.com/sneat-co/rosycycle/backend/const4rosyc"
	"github.com/sneat-co/sneat-core-modules/userus/dal4userus"
	"github.com/strongo/validation"
)

type RosyUserEntry = record.DataWithID[string, *RosyUserDbo]

func NewRosyUserEntry(userID string) *RosyUserEntry {
	key := dal4userus.NewUserExtKey(userID, const4rosyc.ExtensionID)
	entry := record.NewDataWithID(userID, key, new(RosyUserDbo))
	return &entry
}

type RosyUserDbo struct {
	Cycles  []*CycleBrief `json:"cycles,omitempty" firestore:"cycles,omitempty"`
	Days    []*DateDbo    `json:"days,omitempty" firestore:"days,omitempty"`
	Average *Average      `json:"average,omitempty" firestore:"average,omitempty"`
}

func (v *RosyUserDbo) LastPeriodStarDate() time.Time {
	for i := len(v.Days) - 1; i >= 0; i-- {
		day := v.Days[i]
		if day.Intensities.Flow > IntensityNone && (
		/* is 1st available */ i == 0 || /* Has no flow in previous day */ v.Days[i-1].Intensities.Flow <= IntensityNone) {
			return day.Date
		}
	}
	return time.Time{}
}

func (v *RosyUserDbo) LastCycle() *CycleBrief {
	if len(v.Cycles) == 0 {
		return nil
	}
	return v.Cycles[len(v.Cycles)-1]
}

// Validate checks if the RosyUserDbo has valid values
func (v *RosyUserDbo) Validate() error {
	if err := v.Average.Validate(); err != nil {
		return err
	}
	for i, period := range v.Cycles {
		if period == nil {
			return validation.NewErrRecordIsMissingRequiredField(fmt.Sprintf("periods[%d]", i))
		}
		if err := period.Validate(); err != nil {
			return fmt.Errorf("periods[%d]: %w", i, err)
		}
	}
	for i, day := range v.Days {
		if err := day.Validate(); err != nil {
			return fmt.Errorf("days[%d]: %w", i, err)
		}
		if day.Note != "" {
			return validation.NewErrBadRecordFieldValue(fmt.Sprintf("days[%d].note", i), "should be empty string in RosyUserDbo")
		}
		if i > 0 && day.Date.Before(v.Days[i-1].Date) {
			return validation.NewErrBadRequestFieldValue("days", fmt.Sprintf("days[%d].date is before days[%d].date", i, i-1))
		}
	}
	return nil
}

type Average struct {
	CycleDays    int `json:"cycleDays,omitempty" firestore:"cycleDays,omitempty"`
	BleedingDays int `json:"bleedingDays,omitempty" firestore:"bleedingDays,omitempty"`
}

// Validate checks if the Average has valid values
func (v *Average) Validate() error {
	if v == nil {
		return nil
	}
	if v.CycleDays < 0 {
		return validation.NewErrBadRecordFieldValue("cycleDays", "must be non-negative")
	}
	if v.CycleDays > 100 {
		return validation.NewErrBadRecordFieldValue("cycleDays", "must be less than or equal to 100")
	}
	if v.BleedingDays < 0 {
		return validation.NewErrBadRecordFieldValue("bleedingDays", "must be non-negative")
	}
	if v.BleedingDays > 30 {
		return validation.NewErrBadRecordFieldValue("bleedingDays", "must be less than or equal to 30")
	}
	if v.CycleDays > 0 && v.BleedingDays > v.CycleDays {
		return validation.NewErrBadRecordFieldValue("bleedingDays", "must be less than or equal to cycleDays")
	}
	return nil
}
