package models4rosyc

import (
	"time"

	"github.com/strongo/validation"
)

type CycleBrief struct {
	PeriodBrief
	CycleLastDate time.Time `json:"cycleLastDate,omitempty"`
}

func (v *CycleBrief) Validate() error {
	if err := v.PeriodBrief.Validate(); err != nil {
		return err
	}
	if !v.CycleLastDate.IsZero() {
		if v.PeriodLastDate.IsZero() {
			return validation.NewErrBadRecordFieldValue("periodLastDate", "should have value when cycleLastDate is present")
		}
	}
	return nil
}

//type CycleDbo struct {
//	PeriodBrief
//}
//
//// Validate checks if the period has valid values
//func (v CycleDbo) Validate() error {
//	if err := v.PeriodBrief.Validate(); err != nil {
//		return err
//	}
//	return nil
//}
//
//const CyclesCollection = "cycles"
//
//type CycleEntry = record.DataWithID[string, *CycleDbo]
//
//func NewCycleKey(userID string, date time.Time) *dal.Key {
//	extKey := dal4userus.NewUserExtKey(userID, const4rosyc.ExtensionID)
//	id := date.Format(time.DateOnly)
//	return dal.NewKeyWithParentAndID(extKey, CyclesCollection, id)
//}
//
//func NewCycleEntry(userID string, date time.Time) CycleEntry {
//	key := NewCycleKey(userID, date)
//	return record.NewDataWithID(key.ID.(string), key, new(CycleDbo))
//}
