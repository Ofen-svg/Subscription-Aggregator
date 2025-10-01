package store

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
)

func setupTestDB(t *testing.T) *Store {
	dsn := "postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable"
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		t.Fatalf("failed to connect db: %v", err)
	}
	return New(db)
}

func TestCreateAndGetSubscription(t *testing.T) {
	store := setupTestDB(t)
	ctx := context.Background()

	uid := uuid.New().String()
	req := CreateSubscriptionRequest{
		ServiceName: "TestService",
		Price:       100,
		UserID:      uid,
		StartDate:   "09-2025",
	}
	id, err := store.CreateSubscription(ctx, req)
	assert.NoError(t, err)
	assert.NotEmpty(t, id)

	sub, err := store.GetSubscription(ctx, id)
	assert.NoError(t, err)
	assert.Equal(t, "TestService", sub.ServiceName)
	assert.Equal(t, 100, sub.Price)
	assert.Equal(t, uid, sub.UserID)
}

func TestUpdateAndDeleteSubscription(t *testing.T) {
	store := setupTestDB(t)
	ctx := context.Background()

	uid := uuid.New().String()
	req := CreateSubscriptionRequest{
		ServiceName: "UpdateService",
		Price:       200,
		UserID:      uid,
		StartDate:   "09-2025",
	}
	id, _ := store.CreateSubscription(ctx, req)

	req.ServiceName = "Updated"
	req.Price = 300
	err := store.UpdateSubscription(ctx, id, req)
	assert.NoError(t, err)

	sub, _ := store.GetSubscription(ctx, id)
	assert.Equal(t, "Updated", sub.ServiceName)
	assert.Equal(t, 300, sub.Price)

	err = store.DeleteSubscription(ctx, id)
	assert.NoError(t, err)

	_, err = store.GetSubscription(ctx, id)
	assert.Error(t, err)
}

func TestSumSubscriptions(t *testing.T) {
	store := setupTestDB(t)
	ctx := context.Background()

	uid := uuid.New().String()
	req := CreateSubscriptionRequest{
		ServiceName: "SumService",
		Price:       150,
		UserID:      uid,
		StartDate:   "09-2025",
	}
	_, _ = store.CreateSubscription(ctx, req)

	total, err := store.SumPriceForPeriod(ctx, 9, 2025, 9, 2025, &uid, nil)
	assert.NoError(t, err)
	assert.Equal(t, int64(150), total)
}
