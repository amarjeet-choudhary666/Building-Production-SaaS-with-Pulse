package metering

import (
	"testing"

	"github.com/amarjeet-666/pulse/internal/metering/pgmigrations"
	"github.com/amarjeet-666/pulse/internal/platform/postgres/pgtest"
	"github.com/amarjeet-666/pulse/internal/platform/retention/retentiontest"
)

// The periods the database enforces are metering's policy, and every column a
// rule dates rows by leads an index.
func TestRetentionIsOneList(t *testing.T) {
	db := pgtest.Open(t, "metering", pgmigrations.FS)
	retentiontest.Matches(t, db, Retention)
	retentiontest.Indexed(t, db, Retention)
}
