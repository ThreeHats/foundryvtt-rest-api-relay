package database

import (
	"context"
	"fmt"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/jmoiron/sqlx"
)

// accountOwnedTables lists each table that names the account in a userId
// column. DeleteAccount deletes the rows of the account from them in this
// order.
//
// A new table with a userId column goes into this list. The test
// TestAccountDeleteLeavesNoRow reads the schema and fails when a table is
// absent here.
var accountOwnedTables = []string{
	"KnownClientNotificationSettings",
	"KnownClients",
	"Credentials",
	"NotificationSettings",
	"Sessions",
	"ConnectionLogs",
	"RemoteRequestLogs",
	"ModuleEventLogs",
	"ApiAuditLogs",
	"PairRequests",
	"PairingCodes",
	"PasswordResetTokens",
	"ConnectionTokens",
	"Webhooks",
	"ApiKeys",
}

// table gives the name of a table as the backend wants it in a statement.
func (db *DB) table(name string) string {
	if db.dbType == "sqlite" {
		return name
	}
	return `"` + name + `"`
}

// DeleteAccount deletes the Users row of an account and every row that belongs
// to the account: scoped keys and their notification settings, connection
// tokens, pairing codes, pair requests, approved key requests, stored Foundry
// credentials, known worlds and their Foundry users, notification settings,
// webhooks, dashboard sessions, password reset tokens, and the connection,
// cross-world, module event and API call logs.
//
// It is one transaction: a failure leaves the account complete. Both delete
// routes call it, the one of the account owner and the one of the admin panel.
//
// It does not close live connections and it does not clear caches. The caller
// does that. It keeps AdminAuditLogs, which is the record of the operator.
func (db *DB) DeleteAccount(ctx context.Context, userID int64) error {
	col := func(name string) string { return model.Col(db.dbType, name) }
	keysOfUser := fmt.Sprintf("SELECT id FROM %s WHERE %s = $1", db.table("ApiKeys"), col("user_id"))

	statements := []string{
		// A pending key request has no account. An approved one has the
		// account in approvedById, and it can hold a copy of the key.
		fmt.Sprintf("DELETE FROM %s WHERE %s = $1 OR %s IN (%s)",
			db.table("KeyRequests"), col("approved_by_id"), col("approved_key_id"), keysOfUser),
	}
	for _, name := range accountOwnedTables {
		statements = append(statements,
			fmt.Sprintf("DELETE FROM %s WHERE %s = $1", db.table(name), col("user_id")))
	}

	// These two tables name the account only through a key or a world. A key
	// or a world that was deleted before now, for example by the admin route
	// or by a credential reset, left its rows with no owner. Thus delete each
	// row whose key or world does not exist, after ApiKeys and KnownClients.
	// SQLite does not enforce the ON DELETE CASCADE of KnownUsers.
	orphans := []string{
		fmt.Sprintf("DELETE FROM %s WHERE %s NOT IN (SELECT id FROM %s)",
			db.table("ApiKeyNotificationSettings"), col("api_key_id"), db.table("ApiKeys")),
		fmt.Sprintf("DELETE FROM %s WHERE %s NOT IN (SELECT id FROM %s)",
			db.table("KnownUsers"), col("known_client_id"), db.table("KnownClients")),
	}

	return db.WithTx(ctx, func(tx *sqlx.Tx) error {
		for _, stmt := range statements {
			if _, err := tx.ExecContext(ctx, stmt, userID); err != nil {
				return fmt.Errorf("delete account rows: %w", err)
			}
		}
		for _, stmt := range orphans {
			if _, err := tx.ExecContext(ctx, stmt); err != nil {
				return fmt.Errorf("delete account rows: %w", err)
			}
		}
		if err := db.TxAdminPasswordResetStore(tx).Forget(ctx, userID); err != nil {
			return fmt.Errorf("delete account rows: %w", err)
		}
		return db.TxUserStore(tx).Delete(ctx, userID)
	})
}
