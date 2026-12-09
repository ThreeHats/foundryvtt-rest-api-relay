package database

// Guards for two data migrations that a security review asked for:
//   - scrubApiKeyPlaintext, which removes key material from the legacy
//     ApiKeys.key column;
//   - migrateRenamedScopes, which rewrites scope strings this release renamed
//     or removed.
//
// Both run on every start, so both must be idempotent. The SQLite tests always
// run; the Postgres ones need TEST_DATABASE_URL (see migration_coverage_test.go).

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// insertApiKeyRow writes one ApiKeys row with the given key/keyHash/keyPrefix.
func insertApiKeyRow(t *testing.T, db *DB, userID int64, name, key, keyHash, keyPrefix, scopes string) int64 {
	t.Helper()
	table := "ApiKeys"
	if db.dbType != "sqlite" {
		table = `"ApiKeys"`
	}
	query := `INSERT INTO ` + table + ` ("userId", key, "keyHash", "keyPrefix", name, scopes, "requestsThisMonth", enabled)
		VALUES ($1, $2, $3, $4, $5, $6, 0, TRUE)`
	if db.dbType == "sqlite" {
		query = `INSERT INTO ApiKeys ("userId", key, "keyHash", "keyPrefix", name, scopes, "requestsThisMonth", enabled)
			VALUES ($1, $2, $3, $4, $5, $6, 0, 1)`
	}
	if _, err := db.sqlDB.Exec(query, userID, key, keyHash, keyPrefix, name, scopes); err != nil {
		t.Fatalf("insert ApiKeys row %q: %v", name, err)
	}
	var id int64
	if err := db.sqlDB.Get(&id, `SELECT id FROM `+table+` WHERE name = $1`, name); err != nil {
		t.Fatalf("read back row %q: %v", name, err)
	}
	return id
}

type storedKeyRow struct {
	Key       string `db:"key"`
	KeyHash   string `db:"keyHash"`
	KeyPrefix string `db:"keyPrefix"`
}

func readApiKeyRow(t *testing.T, db *DB, id int64) storedKeyRow {
	t.Helper()
	table := "ApiKeys"
	if db.dbType != "sqlite" {
		table = `"ApiKeys"`
	}
	var row storedKeyRow
	if err := db.sqlDB.Get(&row, `SELECT key, "keyHash", "keyPrefix" FROM `+table+` WHERE id = $1`, id); err != nil {
		t.Fatalf("read ApiKeys row %d: %v", id, err)
	}
	return row
}

// guessablePlaceholder is the value that an early 4.0 build wrote: the prefix
// and the row id. Row ids are sequential, thus a caller can guess it.
func guessablePlaceholder(id int64) string {
	return model.KeyPlaceholderPrefix + strconv.FormatInt(id, 10)
}

// lookupByLegacyKeyColumn runs the fallback query of release 3.4.1, which
// accepts a presented value that equals the `key` column.
func lookupByLegacyKeyColumn(t *testing.T, db *DB, presented string) int {
	t.Helper()
	table := "ApiKeys"
	if db.dbType != "sqlite" {
		table = `"ApiKeys"`
	}
	var n int
	if err := db.sqlDB.Get(&n, `SELECT COUNT(*) FROM `+table+` WHERE key = $1`, presented); err != nil {
		t.Fatalf("legacy key lookup: %v", err)
	}
	return n
}

func setApiKeyColumn(t *testing.T, db *DB, id int64, key string) {
	t.Helper()
	table := "ApiKeys"
	if db.dbType != "sqlite" {
		table = `"ApiKeys"`
	}
	if _, err := db.sqlDB.Exec(`UPDATE `+table+` SET key = $1 WHERE id = $2`, key, id); err != nil {
		t.Fatalf("set key column of row %d: %v", id, err)
	}
}

func runKeyScrubSuite(t *testing.T, db *DB) {
	if err := db.Migrate(); err != nil {
		t.Fatalf("first migrate: %v", err)
	}

	const legacyPlaintext = "legacyplaintextkey1234567890abcdefaaaa"
	legacyHash := model.HashAPIKey(legacyPlaintext)

	// A row from before the keyHash column: plaintext, no hash, no prefix.
	legacyID := insertApiKeyRow(t, db, 1, "legacy", legacyPlaintext, "", "", "entity:read")
	// A row from the build that wrote the hash into both columns. Presenting
	// that hash must not authenticate as this key's owner.
	hashInKey := model.HashAPIKey("some-other-key-value")
	hashInKeyID := insertApiKeyRow(t, db, 1, "hash-in-key", hashInKey, hashInKey, "abcd1234", "entity:read")
	// A row that is already scrubbed.
	scrubbed := model.KeyPlaceholderPrefix + "deadbeef"
	scrubbedHash := model.HashAPIKey("a-live-key")
	scrubbedID := insertApiKeyRow(t, db, 1, "scrubbed", scrubbed, scrubbedHash, "efgh5678", "entity:read")
	// A second row with plaintext: two rows must not share a placeholder.
	const secondPlaintext = "secondplaintextkey1234567890abcdefbbbb"
	secondID := insertApiKeyRow(t, db, 1, "second", secondPlaintext, model.HashAPIKey(secondPlaintext), "", "entity:read")
	// A row that an early 4.0 build scrubbed with the guessable form.
	guessableHash := model.HashAPIKey("a-key-scrubbed-by-an-early-build")
	guessableID := insertApiKeyRow(t, db, 1, "guessable", "temporary-value", guessableHash, "ijkl9012", "entity:read")
	setApiKeyColumn(t, db, guessableID, guessablePlaceholder(guessableID))

	if err := db.Migrate(); err != nil {
		t.Fatalf("second migrate: %v", err)
	}

	// No row holds a value that a caller can guess, and the 3.4.1 fallback
	// lookup finds no row for one.
	allIDs := []int64{legacyID, hashInKeyID, scrubbedID, secondID, guessableID}
	seen := map[string]int64{}
	for _, id := range allIDs {
		row := readApiKeyRow(t, db, id)
		if !model.IsKeyPlaceholder(row.Key) {
			t.Errorf("row %d key column = %q, want a placeholder", id, row.Key)
		}
		if row.Key == guessablePlaceholder(id) {
			t.Errorf("row %d holds the guessable placeholder %q", id, row.Key)
		}
		if other, dup := seen[row.Key]; dup {
			t.Errorf("rows %d and %d share the placeholder %q", other, id, row.Key)
		}
		seen[row.Key] = id
		if n := lookupByLegacyKeyColumn(t, db, guessablePlaceholder(id)); n != 0 {
			t.Errorf("the 3.4.1 lookup found %d row(s) for %q", n, guessablePlaceholder(id))
		}
	}
	if got := readApiKeyRow(t, db, guessableID); got.KeyHash != guessableHash || got.KeyPrefix != "ijkl9012" {
		t.Errorf("the scrub changed the hash or the prefix of the guessable row: %+v", got)
	}
	if got := readApiKeyRow(t, db, secondID); got.KeyPrefix != secondPlaintext[:8] {
		t.Errorf("second keyPrefix = %q, want %q", got.KeyPrefix, secondPlaintext[:8])
	}

	legacyRow := readApiKeyRow(t, db, legacyID)
	if legacyRow.KeyHash != legacyHash {
		t.Errorf("legacy keyHash = %q, want the hash of its plaintext", legacyRow.KeyHash)
	}
	if !model.IsKeyPlaceholder(legacyRow.Key) {
		t.Errorf("legacy key column = %q, want a placeholder", legacyRow.Key)
	}
	if legacyRow.KeyPrefix != legacyPlaintext[:8] {
		t.Errorf("legacy keyPrefix = %q, want %q", legacyRow.KeyPrefix, legacyPlaintext[:8])
	}
	// The key still works after the scrub.
	found, err := db.ApiKeyStore().FindByKey(context.Background(), legacyPlaintext)
	if err != nil || found == nil {
		t.Fatalf("the legacy key stopped working after the scrub: %v", err)
	}

	hashRow := readApiKeyRow(t, db, hashInKeyID)
	if !model.IsKeyPlaceholder(hashRow.Key) {
		t.Errorf("hash-in-key row key column = %q, want a placeholder", hashRow.Key)
	}
	if hashRow.KeyHash != hashInKey {
		t.Errorf("the scrub changed keyHash: %q", hashRow.KeyHash)
	}
	if hashRow.KeyPrefix != "abcd1234" {
		t.Errorf("the scrub changed keyPrefix: %q", hashRow.KeyPrefix)
	}
	// The stored hash must not authenticate.
	if hijacked, err := db.ApiKeyStore().FindByKey(context.Background(), hashInKey); err != nil || hijacked != nil {
		t.Errorf("the stored hash authenticated after the scrub: key=%v err=%v", hijacked, err)
	}

	if got := readApiKeyRow(t, db, scrubbedID); got.Key != scrubbed {
		t.Errorf("an already-scrubbed row changed: %q, want %q", got.Key, scrubbed)
	}

	// Idempotence: another run must leave every row exactly as it is.
	before := map[int64]storedKeyRow{
		legacyID:    readApiKeyRow(t, db, legacyID),
		hashInKeyID: readApiKeyRow(t, db, hashInKeyID),
		scrubbedID:  readApiKeyRow(t, db, scrubbedID),
		secondID:    readApiKeyRow(t, db, secondID),
		guessableID: readApiKeyRow(t, db, guessableID),
	}
	if err := db.Migrate(); err != nil {
		t.Fatalf("third migrate: %v", err)
	}
	for id, want := range before {
		if got := readApiKeyRow(t, db, id); got != want {
			t.Errorf("row %d changed on a repeat run: %+v, want %+v", id, got, want)
		}
	}
}

// TestKeyScrubKeepsPlaintextWhenThePrefixBackfillFails: the prefix comes from
// the plaintext. If the backfill fails, the scrub must leave the plaintext for
// the next start.
func TestKeyScrubKeepsPlaintextWhenThePrefixBackfillFails(t *testing.T) {
	db := newSQLiteTestDB(t)
	if err := db.Migrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	const plaintext = "plaintextkeywithnoprefix1234567890cccc"
	id := insertApiKeyRow(t, db, 1, "no-prefix", plaintext, model.HashAPIKey(plaintext), "", "entity:read")

	// Without the column, the prefix UPDATE fails.
	if _, err := db.sqlDB.Exec(`ALTER TABLE ApiKeys DROP COLUMN "keyPrefix"`); err != nil {
		t.Fatalf("drop keyPrefix: %v", err)
	}
	scrubApiKeyPlaintext(context.Background(), db.sqlDB, "sqlite")

	var key string
	if err := db.sqlDB.Get(&key, `SELECT key FROM ApiKeys WHERE id = $1`, id); err != nil {
		t.Fatalf("read key column: %v", err)
	}
	if key != plaintext {
		t.Errorf("key column = %q: the scrub removed the plaintext after the prefix backfill failed", key)
	}
}

func TestKeyScrubMigrationSQLite(t *testing.T) {
	runKeyScrubSuite(t, newSQLiteTestDB(t))
}

func TestKeyScrubMigrationPostgres(t *testing.T) {
	runKeyScrubSuite(t, newPostgresTestDB(t))
}

func TestRewriteScopeList(t *testing.T) {
	cases := []struct {
		name        string
		in          string
		want        string
		wantChanged bool
	}{
		{"renames one scope", "entity:read,player:prompt", "entity:read,player:interact", true},
		{"folds two scopes into one", "player:prompt,display:control", "player:interact", true},
		{"drops the removed scope", "entity:read,automation:manage", "entity:read", true},
		{"keeps an untouched list", "entity:read,roll:execute", "entity:read,roll:execute", false},
		{"leaves the replacement alone", "player:interact", "player:interact", false},
		{"handles an empty list", "", "", false},
		{"drops a scope that leaves nothing", "automation:manage", "", true},
		{"keeps an existing replacement once", "player:interact,player:prompt", "player:interact", true},
		{"splits one scope into two", "entity:read,dnd5e", "entity:read,dnd5e:read,dnd5e:write", true},
		{"leaves both halves of the split alone", "dnd5e:read,dnd5e:write", "dnd5e:read,dnd5e:write", false},
		{"adds no duplicate when a list holds the old scope and a half", "dnd5e:read,dnd5e", "dnd5e:read,dnd5e:write", true},
		{"splits a scope that is the whole list", "dnd5e", "dnd5e:read,dnd5e:write", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, changed := rewriteScopeList(tc.in)
			if got != tc.want || changed != tc.wantChanged {
				t.Errorf("rewriteScopeList(%q) = (%q, %v), want (%q, %v)", tc.in, got, changed, tc.want, tc.wantChanged)
			}
		})
	}
}

func runScopeMigrationSuite(t *testing.T, db *DB) {
	if err := db.Migrate(); err != nil {
		t.Fatalf("first migrate: %v", err)
	}
	ctx := context.Background()
	table := func(name string) string {
		if db.dbType == "sqlite" {
			return name
		}
		return `"` + name + `"`
	}

	renamedID := insertApiKeyRow(t, db, 1, "renamed", "plain-renamed-key", model.HashAPIKey("renamed"), "aaaa1111",
		"entity:read,player:prompt,display:control,automation:manage")
	keptID := insertApiKeyRow(t, db, 1, "kept", "plain-kept-key", model.HashAPIKey("kept"), "bbbb2222",
		"entity:read,player:interact")
	// The dnd5e split: one stored scope becomes two.
	splitID := insertApiKeyRow(t, db, 1, "split", "plain-split-key", model.HashAPIKey("split"), "cccc3333",
		"entity:read,dnd5e")
	// A list that holds the old scope and one new half must not gain a duplicate.
	bothID := insertApiKeyRow(t, db, 1, "both", "plain-both-key", model.HashAPIKey("both"), "dddd4444",
		"dnd5e:read,dnd5e")

	if _, err := db.sqlDB.ExecContext(ctx, `INSERT INTO `+table("ConnectionTokens")+
		` ("userId", "tokenHash", name, "remoteScopes") VALUES (1, 'scope-token-hash', 'token', $1)`,
		"display:control,roll:execute"); err != nil {
		t.Fatalf("insert ConnectionTokens row: %v", err)
	}

	// PairingCodes is one of the two scope columns the first release of this
	// migration missed.
	expiry := any(time.Now().Add(time.Hour))
	if db.dbType == "sqlite" {
		expiry = time.Now().Add(time.Hour).Format(time.RFC3339)
	}
	if _, err := db.sqlDB.ExecContext(ctx, `INSERT INTO `+table("PairingCodes")+
		` ("userId", code, "remoteScopes", "expiresAt") VALUES (1, 'scope-pair-code', $1, $2)`,
		"dnd5e,roll:execute", expiry); err != nil {
		t.Fatalf("insert PairingCodes row: %v", err)
	}

	if err := db.Migrate(); err != nil {
		t.Fatalf("second migrate: %v", err)
	}

	var renamedScopesValue string
	if err := db.sqlDB.Get(&renamedScopesValue, `SELECT scopes FROM `+table("ApiKeys")+` WHERE id = $1`, renamedID); err != nil {
		t.Fatalf("read rewritten scopes: %v", err)
	}
	if renamedScopesValue != "entity:read,player:interact" {
		t.Errorf("rewritten scopes = %q, want %q", renamedScopesValue, "entity:read,player:interact")
	}
	if invalid := model.ValidateScopes(model.ParseScopes(renamedScopesValue)); invalid != "" {
		t.Errorf("the rewritten list still holds an unknown scope: %q", invalid)
	}

	var keptScopes string
	if err := db.sqlDB.Get(&keptScopes, `SELECT scopes FROM `+table("ApiKeys")+` WHERE id = $1`, keptID); err != nil {
		t.Fatalf("read untouched scopes: %v", err)
	}
	if keptScopes != "entity:read,player:interact" {
		t.Errorf("an untouched list changed: %q", keptScopes)
	}

	var tokenScopes string
	if err := db.sqlDB.Get(&tokenScopes, `SELECT "remoteScopes" FROM `+table("ConnectionTokens")+
		` WHERE "tokenHash" = 'scope-token-hash'`); err != nil {
		t.Fatalf("read token remote scopes: %v", err)
	}
	if tokenScopes != "player:interact,roll:execute" {
		t.Errorf("token remoteScopes = %q, want %q", tokenScopes, "player:interact,roll:execute")
	}

	for _, tc := range []struct {
		id   int64
		want string
	}{
		{splitID, "entity:read,dnd5e:read,dnd5e:write"},
		{bothID, "dnd5e:read,dnd5e:write"},
	} {
		var got string
		if err := db.sqlDB.Get(&got, `SELECT scopes FROM `+table("ApiKeys")+` WHERE id = $1`, tc.id); err != nil {
			t.Fatalf("read split scopes: %v", err)
		}
		if got != tc.want {
			t.Errorf("split scopes = %q, want %q", got, tc.want)
		}
		if invalid := model.ValidateScopes(model.ParseScopes(got)); invalid != "" {
			t.Errorf("the split list holds an unknown scope: %q", invalid)
		}
	}

	var pairScopes string
	if err := db.sqlDB.Get(&pairScopes, `SELECT "remoteScopes" FROM `+table("PairingCodes")+
		` WHERE code = 'scope-pair-code'`); err != nil {
		t.Fatalf("read pairing code remote scopes: %v", err)
	}
	if pairScopes != "dnd5e:read,dnd5e:write,roll:execute" {
		t.Errorf("pairing code remoteScopes = %q, want %q", pairScopes, "dnd5e:read,dnd5e:write,roll:execute")
	}

	// Idempotence: a repeat run matches nothing and changes nothing.
	if err := db.Migrate(); err != nil {
		t.Fatalf("third migrate: %v", err)
	}
	var afterRepeat string
	if err := db.sqlDB.Get(&afterRepeat, `SELECT scopes FROM `+table("ApiKeys")+` WHERE id = $1`, renamedID); err != nil {
		t.Fatalf("read scopes after the repeat run: %v", err)
	}
	if afterRepeat != renamedScopesValue {
		t.Errorf("scopes changed on a repeat run: %q, want %q", afterRepeat, renamedScopesValue)
	}
	var splitAfterRepeat string
	if err := db.sqlDB.Get(&splitAfterRepeat, `SELECT scopes FROM `+table("ApiKeys")+` WHERE id = $1`, splitID); err != nil {
		t.Fatalf("read split scopes after the repeat run: %v", err)
	}
	if splitAfterRepeat != "entity:read,dnd5e:read,dnd5e:write" {
		t.Errorf("split scopes changed on a repeat run: %q", splitAfterRepeat)
	}
}

func TestScopeRenameMigrationSQLite(t *testing.T) {
	runScopeMigrationSuite(t, newSQLiteTestDB(t))
}

func TestScopeRenameMigrationPostgres(t *testing.T) {
	runScopeMigrationSuite(t, newPostgresTestDB(t))
}
