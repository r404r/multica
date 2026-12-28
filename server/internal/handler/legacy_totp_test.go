package handler

import (
	"context"
	"testing"
)

// The retired dev/main TOTP sign-in left its columns on "user"; deleting an
// account must clear the sealed secret in them.
func TestTombstoneUser_ClearsLegacyTOTPColumns(t *testing.T) {
	if testHandler == nil {
		t.Skip("no DB available")
	}
	ctx := context.Background()
	var userID string
	if err := testPool.QueryRow(ctx, `
		INSERT INTO "user" (name, email, totp_secret_encrypted, totp_enabled_at, totp_last_used_step, totp_failed_attempts, totp_locked_until)
		VALUES ('Legacy TOTP', 'legacy-totp-tombstone@example.test', 'sealed', now(), 42, 3, now())
		RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = testPool.Exec(context.Background(), `DELETE FROM "user" WHERE id = $1`, userID) })

	u, err := testHandler.Queries.TombstoneUser(ctx, parseUUID(userID))
	if err != nil {
		t.Fatalf("tombstone: %v", err)
	}
	if u.TotpSecretEncrypted != nil || u.TotpEnabledAt.Valid || u.TotpLastUsedStep.Valid ||
		u.TotpFailedAttempts != 0 || u.TotpLockedUntil.Valid {
		t.Fatal("tombstone kept legacy TOTP state")
	}
}
