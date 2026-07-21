package models4rosyc

import (
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/record"
	"github.com/sneat-co/rosycycle/backend/const4rosyc"
	"github.com/sneat-co/sneat-core-modules/userus/dal4userus"
	"github.com/strongo/validation"
)

type DateDbo struct {
	Date time.Time `json:"date" firestore:"date"`
	WithIntensities
	Note string `json:"note,omitempty" firestore:"note,omitempty"`
}

func (v *DateDbo) Validate() (err error) {
	if v.Date.IsZero() {
		return validation.NewErrRecordIsMissingRequiredField("date")
	}
	if err = v.WithIntensities.Validate(); err != nil {
		return err
	}
	return nil
}

type DateEntry = record.DataWithID[string, *DateDbo]

func NewDateKey(userID string, date time.Time) *dal.Key {
	extKey := dal4userus.NewUserExtKey(userID, const4rosyc.ExtensionID)
	return dal.NewKeyWithParentAndID(extKey, const4rosyc.DatesCollection, date.Format(time.DateOnly))
}

func NewDateEntry(userID string, date time.Time) *DateEntry {
	key := NewDateKey(userID, date)
	r := record.NewDataWithID(key.ID.(string), key, new(DateDbo))
	return &r
}

func NewDatesCollectionRef(userID string) dal.CollectionRef {
	extKey := dal4userus.NewUserExtKey(userID, const4rosyc.ExtensionID)
	return dal.NewCollectionRef(const4rosyc.DatesCollection, "", extKey)
}
