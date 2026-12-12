package traffic

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/netbirdio/netbird/management/server/activity"
)

type AuditSource interface {
	PendingDelivery(context.Context, string, time.Time) (*activity.Event, error)
	MarkDelivered(context.Context, uint64) error
	PruneDelivery(context.Context, time.Time) error
}

// Run delivers flow records in insertion order. The receiving SIEM can deduplicate a retry
// after a crash using Idempotency-Key. Pausing retains the queue until expiry.
func (s *Store) Run(ctx context.Context, audit AuditSource) {
	cleanup := time.NewTicker(time.Hour)
	defer cleanup.Stop()
	deliver := time.NewTicker(2 * time.Second)
	defer deliver.Stop()
	prune := func() {
		if audit != nil {
			if err := audit.PruneDelivery(ctx, time.Now().Add(-retention)); err != nil && ctx.Err() == nil {
				log.WithError(err).Warn("audit receipt cleanup failed")
			}
		}
		if _, err := s.db.ExecContext(ctx, "DELETE FROM events WHERE received<?", time.Now().Add(-retention).UnixMilli()); err != nil && ctx.Err() == nil {
			log.WithError(err).Warn("flow retention cleanup failed")
		}
	}
	prune()
	for {
		select {
		case <-ctx.Done():
			return
		case <-cleanup.C:
			prune()
		case <-deliver.C:
			if s.sink == "" {
				continue
			}
			for i := 0; i < 100; i++ {
				more, err := s.sendNext(ctx)
				if err != nil {
					if ctx.Err() == nil {
						log.WithError(err).Warn("flow webhook delivery deferred")
					}
					break
				}
				auditSent := false
				if audit != nil {
					auditSent, err = s.sendAudit(ctx, audit)
					if err != nil {
						if ctx.Err() == nil {
							log.WithError(err).Warn("audit webhook delivery deferred")
						}
						break
					}
				}
				if !more && !auditSent {
					break
				}
			}
		}
	}
}

func (s *Store) sendNext(ctx context.Context) (bool, error) {
	var seq int64
	var body, id, reporter string
	err := s.db.QueryRowContext(ctx, `SELECT e.seq,e.body,e.event_id,e.reporter FROM events e JOIN preferences p ON p.account=e.account
 WHERE e.pending=1 AND p.streaming=1 AND e.account=? AND e.received>=? ORDER BY e.seq LIMIT 1`, s.account, time.Now().Add(-retention).UnixMilli()).Scan(&seq, &body, &id, &reporter)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err = s.post(ctx, "traffic", reporter+"/"+id, body); err != nil {
		return false, err
	}
	_, err = s.db.ExecContext(ctx, "UPDATE events SET pending=0 WHERE seq=?", seq)
	return true, err
}

func (s *Store) sendAudit(ctx context.Context, audit AuditSource) (bool, error) {
	var since int64
	err := s.db.QueryRowContext(ctx, "SELECT stream_since FROM preferences WHERE account=? AND streaming=1", s.account).Scan(&since)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	lower := time.UnixMilli(max(since, time.Now().Add(-retention).UnixMilli())).UTC()
	event, err := audit.PendingDelivery(ctx, s.account, lower)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil || event == nil {
		return false, err
	}
	body, err := json.Marshal(map[string]any{"id": fmt.Sprint(event.ID), "timestamp": event.Timestamp, "activity": event.Activity.Message(), "activity_code": event.Activity.StringCode(), "initiator_id": event.InitiatorID, "target_id": event.TargetID, "meta": event.Meta})
	if err != nil {
		return false, err
	}
	if err = s.post(ctx, "audit", fmt.Sprintf("audit/%s/%d", s.account, event.ID), string(body)); err != nil {
		return false, err
	}
	return true, audit.MarkDelivered(ctx, event.ID)
}

func (s *Store) post(ctx context.Context, kind, key, body string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.sink, strings.NewReader(body))
	if err != nil {
		return errors.New("invalid webhook URL")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	req.Header.Set("X-NetBird-Event-Type", kind)
	if s.token != "" {
		req.Header.Set("Authorization", "Bearer "+s.token)
	}
	res, err := s.client.Do(req)
	if err != nil {
		return errors.New("webhook transport failed")
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("webhook returned HTTP %d", res.StatusCode)
	}
	return nil
}
