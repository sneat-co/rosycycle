package models4rosyc

import (
	"fmt"
	"time"

	"github.com/strongo/validation"
)

// PeriodBrief hold summary about bleeding days
type PeriodBrief struct {
	PeriodFirstDate time.Time `json:"periodFirstDate" firestore:"periodFirstDate"`
	PeriodLastDate  time.Time `json:"periodLastDate,omitempty" firestore:"periodLastDate,omitempty"`
	PeriodDays      int       `json:"periodDays,omitempty"`
}

// Validate checks if the PeriodBrief has valid values
func (v PeriodBrief) Validate() error {
	if v.PeriodFirstDate.IsZero() {
		return validation.NewErrRecordIsMissingRequiredField("periodFirstDate")
	}
	if v.PeriodDays < 0 {
		return validation.NewErrBadRecordFieldValue("days", "must be >= 0")
	}
	if !v.PeriodLastDate.IsZero() {
		if v.PeriodLastDate.Before(v.PeriodFirstDate) {
			return validation.NewErrBadRecordFieldValue("periodLastDate", "must be after periodFirstDate")
		}
		if periodDays := int(v.PeriodLastDate.Sub(v.PeriodFirstDate)/time.Hour/24) + 1; periodDays != v.PeriodDays {
			return validation.NewErrBadRecordFieldValue("periodDays",
				fmt.Sprintf("got %d, expected %d for %s to %s",
					v.PeriodDays, periodDays,
					v.PeriodFirstDate.Format(time.DateOnly),
					v.PeriodLastDate.Format(time.DateOnly),
				),
			)
		}
	}
	return nil
}
