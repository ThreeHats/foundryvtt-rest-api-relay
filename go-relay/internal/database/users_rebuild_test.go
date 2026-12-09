package database

import (
	"context"
	"testing"
)

// A database from before the removal of Users.apiKey has that column and no
// migration marker. The first start rebuilds Users to drop it. The rebuild
// must keep every column that the start added before it: with lastUsedAt gone,
// each write of the last-used time fails until a second start.
func TestUsersRebuildKeepsLastUsedAtOnTheFirstStart(t *testing.T) {
	db := newSQLiteTestDB(t)
	ctx := context.Background()

	if _, err := db.sqlDB.ExecContext(ctx, `CREATE TABLE Users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email VARCHAR(255) NOT NULL UNIQUE,
		password VARCHAR(255) NOT NULL,
		"apiKey" VARCHAR(255) UNIQUE,
		"requestsThisMonth" INTEGER DEFAULT 0,
		"stripeCustomerId" VARCHAR(255),
		"subscriptionStatus" VARCHAR(255) DEFAULT 'free',
		"subscriptionId" VARCHAR(255),
		"subscriptionEndsAt" DATETIME,
		"createdAt" DATETIME NOT NULL,
		"updatedAt" DATETIME NOT NULL,
		"requestsToday" INTEGER DEFAULT 0,
		"lastRequestDate" DATE,
		"maxHeadlessSessions" INTEGER
	)`); err != nil {
		t.Fatalf("create the old Users table: %v", err)
	}
	if _, err := db.sqlDB.ExecContext(ctx, `INSERT INTO Users (email, password, "apiKey", "createdAt", "updatedAt")
		VALUES ('old@example.com', 'hash', 'old-plaintext-key', datetime('now'), datetime('now'))`); err != nil {
		t.Fatalf("insert the old user: %v", err)
	}

	// One start only: a second start adds the column again and hides the fault.
	if err := db.Migrate(); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	cols := sqliteColumns(t, db)["Users"]
	if cols["apiKey"] {
		t.Fatal("the rebuild did not run: Users still has apiKey")
	}
	if !cols["lastUsedAt"] {
		t.Fatal("Users has no lastUsedAt after the first start")
	}

	user, err := db.UserStore().FindByEmail(ctx, "old@example.com")
	if err != nil || user == nil {
		t.Fatalf("the user did not survive the rebuild: %v", err)
	}
	if err := db.UserStore().UpdateLastUsed(ctx, user.ID); err != nil {
		t.Errorf("UpdateLastUsed after the first start: %v", err)
	}
}
