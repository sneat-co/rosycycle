package facade4rosyc

import (
	"context"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/rosycycle/backend/models4rosyc"
)

func RecordIntensities(
	ctx context.Context,
	db dal.DB,
	userID string,
	date time.Time,
	intensities ...models4rosyc.Intensity,
) (
	dateEntry *models4rosyc.DateEntry, err error,
) {
	rosyUser := models4rosyc.NewRosyUserEntry(userID)

	err = db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) (err error) {
		dateEntry = models4rosyc.NewDateEntry(userID, date)
		if err = tx.GetMulti(ctx, []record.Record{dateEntry.Record, rosyUser.Record}); err != nil {
			return
		}
		if err = updateDateRecordWithIntensities(ctx, tx, date, dateEntry, intensities...); err != nil {
			return fmt.Errorf("failed to update or insert rosy user date record: %w", err)
		}
		if err = updateRosyUserWithDay(ctx, tx, rosyUser, dateEntry); err != nil {
			return fmt.Errorf("failed to update rosy user record: %w", err)
		}
		return
	})
	if err != nil {
		return
	}
	return
}

func updateDateRecordWithIntensities(ctx context.Context, tx dal.ReadwriteTransaction, date time.Time, dateEntry *models4rosyc.DateEntry, intensities ...models4rosyc.Intensity) (err error) {
	var updates []update.Update
	if updates, err = dateEntry.Data.UpdateIntensity(intensities...); err != nil {
		return
	}

	if dateEntry.Record.Exists() {
		dateEntry.Record.MarkAsChanged()
		if err = dateEntry.Data.Validate(); err != nil {
			return
		}
		if err = tx.Update(ctx, dateEntry.Key, updates); err != nil {
			return
		}
	} else {
		dateEntry.Data.Date = date
		if err = dateEntry.Data.Validate(); err != nil {
			return
		}
		if err = tx.Insert(ctx, dateEntry.Record); err != nil {
			return
		}
	}
	return
}

const maxDaysInRosyUserRecord = 100

func updateRosyUserWithDay(ctx context.Context, tx dal.ReadwriteTransaction, rosyUser *models4rosyc.RosyUserEntry, dateEntry *models4rosyc.DateEntry) (err error) {
	var day *models4rosyc.DateDbo
	for _, d := range rosyUser.Data.Days {
		if d.Date.Equal(dateEntry.Data.Date) {
			day = d
			break
		}
	}
	if day == nil {
		copyOfDateEntryData := *dateEntry.Data
		day = &copyOfDateEntryData
		if len(rosyUser.Data.Days) == 0 || rosyUser.Data.Days[len(rosyUser.Data.Days)-1].Date.Before(day.Date) {
			rosyUser.Data.Days = append(rosyUser.Data.Days, day)
			rosyUser.Record.MarkAsChanged()
		}
	} else {
		day.Intensities = dateEntry.Data.Intensities
		rosyUser.Record.MarkAsChanged()
	}
	if len(rosyUser.Data.Days) > maxDaysInRosyUserRecord {
		rosyUser.Data.Days = rosyUser.Data.Days[len(rosyUser.Data.Days)-maxDaysInRosyUserRecord:]
		rosyUser.Record.MarkAsChanged()
	}
	if rosyUser.Record.HasChanged() {
		if err = rosyUser.Data.Validate(); err != nil {
			return
		}
		if rosyUser.Record.Exists() {
			if err = tx.Update(ctx, rosyUser.Key, []update.Update{update.ByFieldName("days", rosyUser.Data.Days)}); err != nil {
				return
			}
		} else if err = tx.Insert(ctx, rosyUser.Record); err != nil {
			return
		}
	}
	return
}
