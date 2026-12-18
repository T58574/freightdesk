package db

import (
	"context"
	"os"
	"testing"
	"time"

	"doclogista/backend/internal/config"
)


func TestUserDailyQuota_PersistenceAcrossRestarts(t *testing.T) {
	testDBPath := "test_quota_persistence.db"
	_ = os.Remove(testDBPath)
	defer os.Remove(testDBPath)

	cfg := &config.Config{
		DBDriver: "sqlite",
		DBDSN:    testDBPath,
	}

	ctx := context.Background()
	testUserID := "user-dispatcher-42"
	today := time.Now().UTC().Format("2006-01-02")

	// 1. Первая сессия сервера: инкрементируем публикации и редактирования
	{
		storage1, err := NewStorage(cfg)
		if err != nil {
			t.Fatalf("Failed to open storage1: %v", err)
		}

		// Инкрементируем 3 публикации и 15 редактирований
		for i := 0; i < 3; i++ {
			if _, err := storage1.IncrementUserDailyQuota(ctx, testUserID, today, "publish"); err != nil {
				t.Fatalf("Failed to increment publish: %v", err)
			}
		}
		for i := 0; i < 15; i++ {
			if _, err := storage1.IncrementUserDailyQuota(ctx, testUserID, today, "update"); err != nil {
				t.Fatalf("Failed to increment update: %v", err)
			}
		}

		q, err := storage1.GetUserDailyQuota(ctx, testUserID, today)
		if err != nil {
			t.Fatalf("Failed to get quota: %v", err)
		}
		if q.PublishedCount != 3 || q.UpdatesCount != 15 {
			t.Fatalf("Expected 3 pub and 15 upd, got %d and %d", q.PublishedCount, q.UpdatesCount)
		}

		// Закрываем БД (симуляция завершения работы процесса Go)
		storage1.Close()
	}

	// 2. Вторая сессия сервера (после перезапуска): данные обязаны сохраниться!
	{
		storage2, err := NewStorage(cfg)
		if err != nil {
			t.Fatalf("Failed to open storage2 after restart: %v", err)
		}
		defer storage2.Close()

		qAfterRestart, err := storage2.GetUserDailyQuota(ctx, testUserID, today)
		if err != nil {
			t.Fatalf("Failed to get quota after restart: %v", err)
		}
		if qAfterRestart.PublishedCount != 3 || qAfterRestart.UpdatesCount != 15 {
			t.Fatalf("FATAL: Counters reset on restart! Expected 3 pub and 15 upd, got %d and %d", qAfterRestart.PublishedCount, qAfterRestart.UpdatesCount)
		}

		status, err := storage2.GetUserDailyQuotaStatus(ctx, testUserID, 1)
		if err != nil {
			t.Fatalf("Failed to get quota status: %v", err)
		}
		if status.PublishedToday != 3 || status.Remaining != 497 {
			t.Errorf("Unexpected status values: published=%d, remaining=%d", status.PublishedToday, status.Remaining)
		}
		if status.UpdatesToday != 15 || status.UpdatesRemaining != 4985 {
			t.Errorf("Unexpected update status values: updates=%d, remaining=%d", status.UpdatesToday, status.UpdatesRemaining)
		}
	}
}

