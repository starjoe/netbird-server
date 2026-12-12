// Package traffic stores flow observations separately from the management database.
package traffic

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"github.com/netbirdio/netbird/management/server/types"
)

const (
	webhookURL     = "NB_SELFHOST_FLOW_WEBHOOK"
	webhookAccount = "NB_SELFHOST_FLOW_WEBHOOK_ACCOUNT"
	webhookAuthEnv = "NB_SELFHOST_FLOW_WEBHOOK_TOKEN"
	retention      = 7 * 24 * time.Hour
)

type Store struct {
	db                   *sql.DB
	sink, account, token string
	client               *http.Client
}

func (s *Store) Close() error {
	return s.db.Close()
}

func Open(dir string) (*Store, error) {
	s := &Store{sink: os.Getenv(webhookURL), account: os.Getenv(webhookAccount), token: os.Getenv(webhookAuthEnv)}
	if s.sink != "" {
		u, err := url.Parse(s.sink)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || s.account == "" {
			return nil, fmt.Errorf("configure an HTTPS webhook and its account ID")
		}
	}
	// Restrict access before SQLite opens the file and creates WAL siblings.
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "selfhost-traffic.sqlite")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = f.Close(); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite3", path+"?_busy_timeout=5000&_journal_mode=WAL&_synchronous=FULL")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(schema)
	if err != nil {
		db.Close()
		return nil, err
	}
	s.db = db
	s.client = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return s, nil
}

const schema = `
CREATE TABLE IF NOT EXISTS preferences (
 account TEXT PRIMARY KEY, enabled INTEGER NOT NULL DEFAULT 0,
 groups_json TEXT NOT NULL DEFAULT '[]', counters INTEGER NOT NULL DEFAULT 0,
 streaming INTEGER NOT NULL DEFAULT 0, stream_since INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS events (
 seq INTEGER PRIMARY KEY, account TEXT NOT NULL, reporter TEXT NOT NULL,
 event_id TEXT NOT NULL, window_end INTEGER NOT NULL, received INTEGER NOT NULL,
 body TEXT NOT NULL, pending INTEGER NOT NULL,
 UNIQUE(account, reporter, event_id)
);
CREATE INDEX IF NOT EXISTS events_recent ON events(account,window_end DESC,seq DESC);
CREATE INDEX IF NOT EXISTS events_expiry ON events(received);
CREATE TABLE IF NOT EXISTS audit_receipts (
 account TEXT NOT NULL, id INTEGER NOT NULL, delivered_at INTEGER NOT NULL,
 PRIMARY KEY(account,id)
);
CREATE INDEX IF NOT EXISTS events_outbox ON events(pending,seq) WHERE pending=1;`

func (s *Store) GetExtraSettings(ctx context.Context, account string) (*types.ExtraSettings, error) {
	result := &types.ExtraSettings{}
	var groups string
	err := s.db.QueryRowContext(ctx, "SELECT enabled,counters,groups_json FROM preferences WHERE account=?", account).Scan(&result.FlowEnabled, &result.FlowPacketCounterEnabled, &groups)
	if errors.Is(err, sql.ErrNoRows) {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(groups), &result.FlowGroups); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *Store) UpdateExtraSettings(ctx context.Context, account, _ string, extra *types.ExtraSettings) (bool, error) {
	if extra == nil {
		return false, nil
	}
	groups := append([]string{}, extra.FlowGroups...)
	slices.Sort(groups)
	b, err := json.Marshal(slices.Compact(groups))
	if err != nil {
		return false, err
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO preferences(account,enabled,counters,groups_json) VALUES(?,?,?,?)
 ON CONFLICT(account) DO UPDATE SET enabled=excluded.enabled,counters=excluded.counters,groups_json=excluded.groups_json
 WHERE enabled<>excluded.enabled OR counters<>excluded.counters OR groups_json<>excluded.groups_json`, account, extra.FlowEnabled, extra.FlowPacketCounterEnabled, string(b))
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *Store) save(ctx context.Context, account, reporter, id string, end time.Time, body []byte) error {
	// Insertion, deduplication and outbox enrollment are one durable write.
	_, err := s.db.ExecContext(ctx, `INSERT INTO events(account,reporter,event_id,window_end,received,body,pending)
 SELECT account,?,?,?,?,?,(streaming AND account=?) FROM preferences WHERE account=? AND enabled
 ON CONFLICT(account,reporter,event_id) DO NOTHING`, reporter, id, end.UnixMilli(), time.Now().UnixMilli(), string(body), s.account, account)
	return err
}
