package store

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"bee-happy/server/internal/domain"

	_ "modernc.org/sqlite"
)

type AppState struct {
	Orders []domain.Order
	Inv    map[string]int
}

type Store struct {
	db   *sql.DB
	path string
	mu   sync.Mutex
}

func Open(path string) (*Store, error) {
	if path == "" {
		path = "bee-delivery.db"
	}
	path = filepath.Clean(path)
	path = strings.ReplaceAll(path, "\\", "/")
	dsn := "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS kv (k TEXT PRIMARY KEY, v TEXT NOT NULL)`); err != nil {
		db.Close()
		return nil, err
	}
	s := &Store{db: db, path: path}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Load() (*AppState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := &AppState{Inv: domain.DefaultInv(), Orders: nil}
	var ordersJSON, invJSON sql.NullString
	if err := s.db.QueryRow(`SELECT v FROM kv WHERE k=?`, domain.KeyOrders).Scan(&ordersJSON); err == nil && ordersJSON.Valid {
		_ = json.Unmarshal([]byte(ordersJSON.String), &st.Orders)
	}
	if err := s.db.QueryRow(`SELECT v FROM kv WHERE k=?`, domain.KeyInv).Scan(&invJSON); err == nil && invJSON.Valid {
		var m map[string]int
		if json.Unmarshal([]byte(invJSON.String), &m) == nil {
			st.Inv = domain.MergeInv(domain.DefaultInv(), m)
		}
	}
	return st, nil
}

func (s *Store) saveKey(key, jsonVal string) error {
	_, err := s.db.Exec(
		`INSERT INTO kv(k,v) VALUES(?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`,
		key, jsonVal,
	)
	return err
}

func (s *Store) SaveOrders(orders []domain.Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := json.Marshal(orders)
	if err != nil {
		return err
	}
	return s.saveKey(domain.KeyOrders, string(b))
}

func (s *Store) SaveInv(inv map[string]int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := json.Marshal(inv)
	if err != nil {
		return err
	}
	return s.saveKey(domain.KeyInv, string(b))
}

func (s *Store) SaveFull(st *AppState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ob, err := json.Marshal(st.Orders)
	if err != nil {
		return err
	}
	ib, err := json.Marshal(st.Inv)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO kv(k,v) VALUES(?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`, domain.KeyOrders, string(ob)); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO kv(k,v) VALUES(?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`, domain.KeyInv, string(ib)); err != nil {
		return err
	}
	return tx.Commit()
}

// DataDir returns BEE_DATA_DIR or ./data
func DataDir() string {
	if d := os.Getenv("BEE_DATA_DIR"); d != "" {
		return d
	}
	return "data"
}
