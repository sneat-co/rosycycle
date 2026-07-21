// Package facade4rosyc exposes RosyCycle application operations.
package facade4rosyc

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/rosycycle/backend/models4rosyc"
)

// DBProvider is implemented by composition. It is intentionally retained
// inside the backend service: presentation callers never receive a database,
// session, or transaction capability.
type DBProvider interface {
	GetDB(context.Context) (dal.DB, error)
}

// Service is the value-only application boundary consumed by bot delivery.
type Service struct{ dbProvider DBProvider }

func NewService(dbProvider DBProvider) Service { return Service{dbProvider: dbProvider} }

func (s Service) db(ctx context.Context) (dal.DB, error) {
	if s.dbProvider == nil {
		return nil, fmt.Errorf("rosycycle database provider is not configured")
	}
	return s.dbProvider.GetDB(ctx)
}

func (s Service) RecordIntensities(ctx context.Context, userID string, date time.Time, intensities ...models4rosyc.Intensity) (*models4rosyc.DateEntry, error) {
	db, err := s.db(ctx)
	if err != nil {
		return nil, err
	}
	return RecordIntensities(ctx, db, userID, date, intensities...)
}

func (s Service) GetDate(ctx context.Context, userID string, date time.Time) (*models4rosyc.DateEntry, error) {
	db, err := s.db(ctx)
	if err != nil {
		return nil, err
	}
	entry := models4rosyc.NewDateEntry(userID, date)
	err = db.Get(ctx, entry.Record)
	if record.IsNotFound(err) {
		return entry, nil
	}
	return entry, err
}

func (s Service) GetUser(ctx context.Context, userID string) (*models4rosyc.RosyUserEntry, error) {
	db, err := s.db(ctx)
	if err != nil {
		return nil, err
	}
	entry := models4rosyc.NewRosyUserEntry(userID)
	err = db.Get(ctx, entry.Record)
	if record.IsNotFound(err) {
		return entry, nil
	}
	return entry, err
}

// ListDates returns typed DALgo record envelopes, preserving both historical
// record IDs and data shape at the application boundary.
func (s Service) ListDates(ctx context.Context, userID string, limit int) ([]*models4rosyc.DateEntry, error) {
	db, err := s.db(ctx)
	if err != nil {
		return nil, err
	}
	query := dal.NewQueryBuilder(dal.From(models4rosyc.NewDatesCollectionRef(userID))).
		OrderBy(dal.DescendingField("date")).Limit(limit).
		SelectIntoRecord(func() record.Record {
			return record.NewRecordWithIncompleteKey("dates", reflect.String, new(models4rosyc.DateDbo))
		})
	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, query, db)
	if err != nil {
		return nil, err
	}
	entries := make([]*models4rosyc.DateEntry, 0, len(records))
	for _, rec := range records {
		date, err := time.Parse(time.DateOnly, rec.Key().ID.(string))
		if err != nil {
			return nil, fmt.Errorf("RosyCycle date record has invalid key %q: %w", rec.Key().ID, err)
		}
		entry := models4rosyc.NewDateEntry(userID, date)
		entry.Record = rec
		entries = append(entries, entry)
	}
	return entries, nil
}
