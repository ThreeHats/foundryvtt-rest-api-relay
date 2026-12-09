package handler

import (
	"context"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/metrics"
)

// deleteAccountData deletes the account and every row that belongs to it. The
// delete route of the account owner and the delete route of the admin panel
// both call it, thus the two cannot delete different things.
//
// The caller closes the live connections and clears the auth cache.
func deleteAccountData(ctx context.Context, db *database.DB, userID int64) error {
	if err := db.DeleteAccount(ctx, userID); err != nil {
		return err
	}
	// The request count of the account is in memory and in the next snapshot.
	metrics.Global.ForgetUser(userID)
	return nil
}
