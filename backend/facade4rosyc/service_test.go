package facade4rosyc

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/rosycycle/backend/models4rosyc"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failingDBForService struct {
	dal.DB
	getErr   error
	queryErr error
}

func (d failingDBForService) Get(ctx context.Context, rec record.Record) error {
	if d.getErr != nil {
		return d.getErr
	}
	return d.DB.Get(ctx, rec)
}

func (d failingDBForService) ExecuteQueryToRecordsReader(ctx context.Context, query dal.Query) (dal.RecordsReader, error) {
	if d.queryErr != nil {
		return nil, d.queryErr
	}
	return d.DB.ExecuteQueryToRecordsReader(ctx, query)
}

func TestService_DBErrors(t *testing.T) {
	ctx := context.Background()

	// 1. dbProvider == nil
	sNil := NewService(nil)
	t.Run("nil provider", func(t *testing.T) {
		_, err := sNil.RecordIntensities(ctx, "u1", time.Now())
		assert.ErrorContains(t, err, "not configured")
		_, err = sNil.GetDate(ctx, "u1", time.Now())
		assert.ErrorContains(t, err, "not configured")
		_, err = sNil.GetUser(ctx, "u1")
		assert.ErrorContains(t, err, "not configured")
		_, err = sNil.ListDates(ctx, "u1", 10)
		assert.ErrorContains(t, err, "not configured")
	})

	// 2. dbProvider returns error
	sErr := NewService(staticDBProvider{err: errors.New("db init error")})
	t.Run("provider returns error", func(t *testing.T) {
		_, err := sErr.RecordIntensities(ctx, "u1", time.Now())
		assert.ErrorContains(t, err, "db init error")
		_, err = sErr.GetDate(ctx, "u1", time.Now())
		assert.ErrorContains(t, err, "db init error")
		_, err = sErr.GetUser(ctx, "u1")
		assert.ErrorContains(t, err, "db init error")
		_, err = sErr.ListDates(ctx, "u1", 10)
		assert.ErrorContains(t, err, "db init error")
	})
}

func TestService_RecordIntensities(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewInMemoryTestDB()
	s := NewService(staticDBProvider{db: db})

	d := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	entry, err := s.RecordIntensities(ctx, "u1", d, models4rosyc.FlowIntensity(models4rosyc.IntensityLight))
	require.NoError(t, err)
	assert.Equal(t, models4rosyc.FlowIntensity(models4rosyc.IntensityLight), entry.Data.Intensities.Flow)
}

func TestService_GetDate(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewInMemoryTestDB()
	s := NewService(staticDBProvider{db: db})
	d := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

	// 1. Not found -> returns entry, nil
	entry, err := s.GetDate(ctx, "u1", d)
	require.NoError(t, err)
	require.NotNil(t, entry)
	assert.False(t, entry.Record.Exists())

	// 2. Record exists -> returns entry, nil
	_, err = s.RecordIntensities(ctx, "u1", d, models4rosyc.FlowIntensity(models4rosyc.IntensityLight))
	require.NoError(t, err)
	entry, err = s.GetDate(ctx, "u1", d)
	require.NoError(t, err)
	assert.True(t, entry.Record.Exists())
	assert.Equal(t, models4rosyc.FlowIntensity(models4rosyc.IntensityLight), entry.Data.Intensities.Flow)

	// 3. DB Get error
	sFail := NewService(staticDBProvider{db: failingDBForService{DB: db, getErr: errors.New("get failed")}})
	_, err = sFail.GetDate(ctx, "u1", d)
	assert.ErrorContains(t, err, "get failed")
}

func TestService_GetUser(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewInMemoryTestDB()
	s := NewService(staticDBProvider{db: db})

	// 1. Not found -> returns entry, nil
	user, err := s.GetUser(ctx, "u1")
	require.NoError(t, err)
	require.NotNil(t, user)
	assert.False(t, user.Record.Exists())

	// 2. User exists
	d := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	_, err = s.RecordIntensities(ctx, "u1", d, models4rosyc.FlowIntensity(models4rosyc.IntensityLight))
	require.NoError(t, err)
	user, err = s.GetUser(ctx, "u1")
	require.NoError(t, err)
	assert.True(t, user.Record.Exists())
	assert.Len(t, user.Data.Days, 1)

	// 3. DB Get error
	sFail := NewService(staticDBProvider{db: failingDBForService{DB: db, getErr: errors.New("get failed")}})
	_, err = sFail.GetUser(ctx, "u1")
	assert.ErrorContains(t, err, "get failed")
}

type customReaderDB struct {
	dal.DB
	records []record.Record
}

func (d customReaderDB) ExecuteQueryToRecordsReader(context.Context, dal.Query) (dal.RecordsReader, error) {
	return dal.NewRecordsReader(d.records), nil
}

func TestService_ListDates(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewInMemoryTestDB()
	s := NewService(staticDBProvider{db: db})

	// 1. Record dates
	d1 := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC)
	flowLight := models4rosyc.FlowIntensity(models4rosyc.IntensityLight)
	flowMedium := models4rosyc.FlowIntensity(models4rosyc.IntensityModerate)
	_, err := s.RecordIntensities(ctx, "u1", d1, flowLight)
	require.NoError(t, err)
	_, err = s.RecordIntensities(ctx, "u1", d2, flowMedium)
	require.NoError(t, err)

	entries, err := s.ListDates(ctx, "u1", 10)
	require.NoError(t, err)
	assert.Len(t, entries, 2)
	assert.Equal(t, "2026-06-02", entries[0].ID)
	assert.Equal(t, "2026-06-01", entries[1].ID)
	assert.Equal(t, flowMedium, entries[0].Record.Data().(*models4rosyc.DateDbo).Intensities.Flow)
	assert.Equal(t, flowLight, entries[1].Record.Data().(*models4rosyc.DateDbo).Intensities.Flow)

	// 2. Query execution error
	sQueryFail := NewService(staticDBProvider{db: failingDBForService{DB: db, queryErr: errors.New("query failed")}})
	_, err = sQueryFail.ListDates(ctx, "u1", 10)
	assert.ErrorContains(t, err, "query failed")

	// 3. Record has invalid date key ID
	invalidRec := record.NewRecordWithData(
		record.NewKeyWithID("dates", "not-a-date"),
		new(models4rosyc.DateDbo),
	)
	sKeyFail := NewService(staticDBProvider{db: customReaderDB{DB: db, records: []record.Record{invalidRec}}})
	_, err = sKeyFail.ListDates(ctx, "u1", 10)
	assert.ErrorContains(t, err, "invalid key")
}
