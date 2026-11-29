package facade4rosyc

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/rosycycle/backend/models4rosyc"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type staticDBProvider struct {
	db  dal.DB
	err error
}

func (p staticDBProvider) GetDB(context.Context) (dal.DB, error) {
	if p.err != nil {
		return nil, p.err
	}
	return p.db, nil
}

func TestRecordIntensities_NewUser_And_Subsequent(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewInMemoryTestDB()
	userID := "user-123"
	d1 := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)

	// 1. Record on day 1 (creates new date and user)
	flowLight := models4rosyc.FlowIntensity(models4rosyc.IntensityLight)
	entry1, err := RecordIntensities(ctx, db, userID, d1, flowLight)
	require.NoError(t, err)
	require.NotNil(t, entry1)
	assert.Equal(t, flowLight, entry1.Data.Intensities.Flow)

	// Verify user record was inserted and has 1 day
	userEntry := models4rosyc.NewRosyUserEntry(userID)
	err = db.Get(ctx, userEntry.Record)
	require.NoError(t, err)
	assert.Len(t, userEntry.Data.Days, 1)
	assert.Equal(t, d1, userEntry.Data.Days[0].Date)
	assert.Equal(t, flowLight, userEntry.Data.Days[0].Intensities.Flow)

	// 2. Update same date with headache (updates existing date record and existing day in user)
	headacheMild := models4rosyc.HeadacheIntensity(models4rosyc.IntensityLight)
	entry1Updated, err := RecordIntensities(ctx, db, userID, d1, headacheMild)
	require.NoError(t, err)
	assert.Equal(t, headacheMild, entry1Updated.Data.Intensities.Headache)
	assert.Equal(t, flowLight, entry1Updated.Data.Intensities.Flow)

	// Verify user day intensities updated
	err = db.Get(ctx, userEntry.Record)
	require.NoError(t, err)
	assert.Len(t, userEntry.Data.Days, 1)
	assert.Equal(t, headacheMild, userEntry.Data.Days[0].Intensities.Headache)

	// 3. Record day 2 chronologically
	d2 := time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC)
	flowMedium := models4rosyc.FlowIntensity(models4rosyc.IntensityModerate)
	entry2, err := RecordIntensities(ctx, db, userID, d2, flowMedium)
	require.NoError(t, err)
	assert.Equal(t, flowMedium, entry2.Data.Intensities.Flow)

	err = db.Get(ctx, userEntry.Record)
	require.NoError(t, err)
	assert.Len(t, userEntry.Data.Days, 2)

	// 4. Record earlier date (not after last day -> not appended to user.Days)
	d0 := time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)
	entry0, err := RecordIntensities(ctx, db, userID, d0, flowLight)
	require.NoError(t, err)
	assert.Equal(t, flowLight, entry0.Data.Intensities.Flow)

	err = db.Get(ctx, userEntry.Record)
	require.NoError(t, err)
	assert.Len(t, userEntry.Data.Days, 2) // not appended because 4-30 is before 5-2
}

func TestRecordIntensities_MaxDaysPruning(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewInMemoryTestDB()
	userID := "user-pruning"

	// Pre-seed rosy user with 105 days
	userEntry := models4rosyc.NewRosyUserEntry(userID)
	baseDate := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 105; i++ {
		curDate := baseDate.AddDate(0, 0, i)
		userEntry.Data.Days = append(userEntry.Data.Days, &models4rosyc.DateDbo{
			Date: curDate,
		})
	}
	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, userEntry.Record)
	})
	require.NoError(t, err)

	// Record day 106
	dNext := baseDate.AddDate(0, 0, 106)
	flowLight := models4rosyc.FlowIntensity(models4rosyc.IntensityLight)
	_, err = RecordIntensities(ctx, db, userID, dNext, flowLight)
	require.NoError(t, err)

	// Verify user days pruned to 100
	userCheck := models4rosyc.NewRosyUserEntry(userID)
	err = db.Get(ctx, userCheck.Record)
	require.NoError(t, err)
	assert.Len(t, userCheck.Data.Days, 100)
}

type unknownIntensity struct{}

func (unknownIntensity) FieldName() string                 { return "unknown" }
func (unknownIntensity) Validate() error                   { return nil }
func (unknownIntensity) Value() models4rosyc.IntensityType { return 0 }

type mockTx struct {
	dal.ReadwriteTransaction
	failGetMulti         error
	failUpdateCollection string
	failInsertCollection string
	corruptUser          bool
}

func (tx mockTx) GetMulti(ctx context.Context, records []record.Record) error {
	if tx.failGetMulti != nil {
		return tx.failGetMulti
	}
	if err := tx.ReadwriteTransaction.GetMulti(ctx, records); err != nil {
		return err
	}
	if tx.corruptUser {
		for _, rec := range records {
			if user, ok := rec.Data().(*models4rosyc.RosyUserDbo); ok {
				user.Cycles = []*models4rosyc.CycleBrief{nil}
			}
		}
	}
	return nil
}

func (tx mockTx) Update(ctx context.Context, key *record.Key, updates []update.Update, preconditions ...dal.Precondition) error {
	if tx.failUpdateCollection != "" && key.Collection() == tx.failUpdateCollection {
		return errors.New("mock update failure")
	}
	return tx.ReadwriteTransaction.Update(ctx, key, updates, preconditions...)
}

func (tx mockTx) Insert(ctx context.Context, rec record.Record, opts ...dal.InsertOption) error {
	if tx.failInsertCollection != "" && rec.Key().Collection() == tx.failInsertCollection {
		return errors.New("mock insert failure")
	}
	return tx.ReadwriteTransaction.Insert(ctx, rec, opts...)
}

type mockTxDB struct {
	dal.DB
	tx mockTx
}

func (d mockTxDB) RunReadwriteTransaction(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error {
	return d.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, realTx dal.ReadwriteTransaction) error {
		tx := d.tx
		tx.ReadwriteTransaction = realTx
		return f(ctx, tx)
	}, options...)
}

func TestRecordIntensities_ErrorBranches(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	flowLight := models4rosyc.FlowIntensity(models4rosyc.IntensityLight)

	// 1. tx.GetMulti failure
	t.Run("GetMulti error", func(t *testing.T) {
		db := mockTxDB{
			DB: sneatcoretesting.NewInMemoryTestDB(),
			tx: mockTx{failGetMulti: errors.New("getmulti failed")},
		}
		_, err := RecordIntensities(ctx, db, "u1", date, flowLight)
		assert.ErrorContains(t, err, "getmulti failed")
	})

	// 2. Unknown intensity type causes dateEntry.Data.UpdateIntensity to fail
	t.Run("UpdateIntensity unknown field error", func(t *testing.T) {
		db := sneatcoretesting.NewInMemoryTestDB()
		_, err := RecordIntensities(ctx, db, "u1", date, unknownIntensity{})
		assert.ErrorContains(t, err, "failed to update or insert rosy user date record")
	})

	// 3. New date record validation error (zero date passed)
	t.Run("New date validation error (zero date)", func(t *testing.T) {
		db := sneatcoretesting.NewInMemoryTestDB()
		_, err := RecordIntensities(ctx, db, "u1", time.Time{}, flowLight)
		assert.ErrorContains(t, err, "failed to update or insert rosy user date record")
	})

	// 4. Existing date record validation error (invalid intensity value on existing date)
	t.Run("Existing date validation error (invalid intensity)", func(t *testing.T) {
		db := sneatcoretesting.NewInMemoryTestDB()
		// First insert valid date
		_, err := RecordIntensities(ctx, db, "u1", date, flowLight)
		require.NoError(t, err)

		// Now update with invalid flow intensity value 999
		_, err = RecordIntensities(ctx, db, "u1", date, models4rosyc.FlowIntensity(999))
		assert.ErrorContains(t, err, "failed to update or insert rosy user date record")
	})

	// 5. Date record Insert failure
	t.Run("Date Insert error", func(t *testing.T) {
		db := mockTxDB{
			DB: sneatcoretesting.NewInMemoryTestDB(),
			tx: mockTx{failInsertCollection: "dates"},
		}
		_, err := RecordIntensities(ctx, db, "u1", date, flowLight)
		assert.ErrorContains(t, err, "failed to update or insert rosy user date record")
	})

	// 6. Date record Update failure
	t.Run("Date Update error", func(t *testing.T) {
		memDB := sneatcoretesting.NewInMemoryTestDB()
		// First create the records
		_, err := RecordIntensities(ctx, memDB, "u1", date, flowLight)
		require.NoError(t, err)

		db := mockTxDB{
			DB: memDB,
			tx: mockTx{failUpdateCollection: "dates"},
		}
		_, err = RecordIntensities(ctx, db, "u1", date, flowLight)
		assert.ErrorContains(t, err, "failed to update or insert rosy user date record")
	})

	// 7. RosyUser validation failure
	t.Run("RosyUser validation error", func(t *testing.T) {
		db := mockTxDB{
			DB: sneatcoretesting.NewInMemoryTestDB(),
			tx: mockTx{corruptUser: true},
		}
		_, err := RecordIntensities(ctx, db, "u1", date, flowLight)
		assert.ErrorContains(t, err, "failed to update rosy user record")
	})

	// 8. RosyUser Insert failure
	t.Run("RosyUser Insert error", func(t *testing.T) {
		db := mockTxDB{
			DB: sneatcoretesting.NewInMemoryTestDB(),
			tx: mockTx{failInsertCollection: "ext"},
		}
		_, err := RecordIntensities(ctx, db, "u1", date, flowLight)
		assert.ErrorContains(t, err, "failed to update rosy user record")
	})

	// 9. RosyUser Update failure
	t.Run("RosyUser Update error", func(t *testing.T) {
		memDB := sneatcoretesting.NewInMemoryTestDB()
		// First create the user record
		_, err := RecordIntensities(ctx, memDB, "u1", date, flowLight)
		require.NoError(t, err)

		// Next date update will update the existing user
		d2 := date.AddDate(0, 0, 1)
		db := mockTxDB{
			DB: memDB,
			tx: mockTx{failUpdateCollection: "ext"},
		}
		_, err = RecordIntensities(ctx, db, "u1", d2, flowLight)
		assert.ErrorContains(t, err, "failed to update rosy user record")
	})
}
