package traffic

import (
	"context"
	"database/sql"
	"time"

	"github.com/netbirdio/netbird/management/server/activity"
)

// auditDelivery keeps delivery receipts alongside the flow outbox in the
// events volume. The upstream audit database remains read-only to this worker.
type auditDelivery struct {
	store     *Store
	directory *RemoteDirectory
	pending   []*activity.Event
	account   string
	since     time.Time
}

func (a *auditDelivery) PendingDelivery(ctx context.Context, account string, since time.Time) (*activity.Event, error) {
	if account != a.account || since.Before(a.since) {
		a.pending = nil
	}
	a.account, a.since = account, since
	for len(a.pending) > 0 && a.pending[0].Timestamp.Before(since) {
		a.pending = a.pending[1:]
	}
	if len(a.pending) > 0 {
		return a.pending[0], nil
	}
	for offset := 0; ; offset += auditPageSize {
		events, err := a.directory.auditPage(ctx, account, offset)
		if err != nil {
			return nil, err
		}
		var earliest bool
		for _, event := range events {
			if event.Timestamp.Before(since) {
				earliest = true
				break
			}
			var delivered bool
			err = a.store.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM audit_receipts WHERE account=? AND id=?)", account, event.ID).Scan(&delivered)
			if err != nil {
				a.pending = nil
				return nil, err
			}
			if !delivered {
				a.pending = append(a.pending, event)
			}
		}
		if len(a.pending) > 0 {
			return a.pending[0], nil
		}
		if earliest || len(events) < auditPageSize {
			return nil, sql.ErrNoRows
		}
	}
}

func (a *auditDelivery) MarkDelivered(ctx context.Context, id uint64) error {
	_, err := a.store.db.ExecContext(ctx, "INSERT OR IGNORE INTO audit_receipts(account,id,delivered_at) VALUES(?,?,?)", a.account, id, time.Now().UnixMilli())
	if err != nil {
		return err
	}
	a.pending = a.pending[1:]
	return nil
}

func (a *auditDelivery) PruneDelivery(ctx context.Context, before time.Time) error {
	_, err := a.store.db.ExecContext(ctx, "DELETE FROM audit_receipts WHERE delivered_at<?", before.UnixMilli())
	return err
}
