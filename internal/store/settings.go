package store

import (
	"database/sql"
	"errors"
	"time"
)

type Settings struct {
	AdminLang, VisitorLang, LogLevel string
	RetentionDays                    int
	DebugUntil                       int64
}

// SQLite requires rebuilding the table to expand the language CHECK constraints.
// Unversioned databases may predate the settings panel entirely.
func (s *Store) migrateSettings() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version >= 1 {
		return nil
	}
	var existing bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE type='table' AND name='settings')").Scan(&existing); err != nil {
		return err
	}
	if existing {
		if _, err := tx.Exec("ALTER TABLE settings RENAME TO settings_old"); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`CREATE TABLE settings (
		id INTEGER PRIMARY KEY CHECK(id=1),
		admin_lang TEXT NOT NULL CHECK(admin_lang IN ('en','zh_cn','zh_cn_moe','zh_tw','ru','de')),
		visitor_lang TEXT NOT NULL CHECK(visitor_lang IN ('auto','en','zh_cn','zh_cn_moe','zh_tw','ru','de')),
		log_level TEXT NOT NULL CHECK(log_level IN ('INFO','WARN','ERROR')),
		retention_days INTEGER NOT NULL CHECK(retention_days IN (7,30,90)),
		debug_until INTEGER NOT NULL)`); err != nil {
		return err
	}
	if existing {
		if _, err := tx.Exec(`INSERT INTO settings SELECT id,admin_lang,visitor_lang,log_level,retention_days,debug_until FROM settings_old`); err != nil {
			return err
		}
		if _, err := tx.Exec("DROP TABLE settings_old"); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("PRAGMA user_version=1"); err != nil {
		return err
	}
	return tx.Commit()
}

// LoadSettings initializes the panel defaults only when no settings exist.
func (s *Store) LoadSettings() (Settings, error) {
	var cfg Settings
	err := s.db.QueryRow("SELECT admin_lang,visitor_lang,log_level,retention_days,debug_until FROM settings WHERE id=1").
		Scan(&cfg.AdminLang, &cfg.VisitorLang, &cfg.LogLevel, &cfg.RetentionDays, &cfg.DebugUntil)
	if !errors.Is(err, sql.ErrNoRows) {
		return cfg, err
	}
	cfg = Settings{AdminLang: "en", VisitorLang: "auto", LogLevel: "INFO", RetentionDays: 30}
	_, err = s.db.Exec("INSERT INTO settings(id,admin_lang,visitor_lang,log_level,retention_days,debug_until) VALUES(1,?,?,?,?,?)", cfg.AdminLang, cfg.VisitorLang, cfg.LogLevel, cfg.RetentionDays, cfg.DebugUntil)
	return cfg, err
}

// Commit the change, audit entry and replay marker together. No raw callback
// data, Telegram error text or message content is stored in the event log.
func (s *Store) SaveSettings(updateID int64, cfg Settings, action, value string, now time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("UPDATE settings SET admin_lang=?,visitor_lang=?,log_level=?,retention_days=?,debug_until=? WHERE id=1", cfg.AdminLang, cfg.VisitorLang, cfg.LogLevel, cfg.RetentionDays, cfg.DebugUntil); err != nil {
		return err
	}
	if action == "retention" {
		if err = pruneEvents(tx, now); err != nil {
			return err
		}
	}
	if err = recordAction(tx, action, value, now); err != nil {
		return err
	}
	return commitUpdate(tx, updateID)
}

func commitUpdate(tx *sql.Tx, updateID int64) error {
	if updateID > 0 {
		if _, err := tx.Exec("INSERT OR IGNORE INTO deliveries (update_id) VALUES (?)", updateID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func recordAction(tx *sql.Tx, action, value string, now time.Time) error {
	_, err := tx.Exec("INSERT INTO events(created_at,category,kind,value) VALUES(?,'actions',?,?)", now.Unix(), action, value)
	return err
}

func pruneEvents(tx *sql.Tx, now time.Time) error {
	_, err := tx.Exec("DELETE FROM events WHERE created_at <= ? - (SELECT retention_days FROM settings WHERE id=1)*86400", now.Unix())
	return err
}

func (s *Store) ClearEvents(updateID int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("DELETE FROM events"); err != nil {
		return err
	}
	return commitUpdate(tx, updateID)
}

type Event struct {
	CreatedAt               int64
	Kind, Value             string
	Code, RetryAfter, Count int
}

func (s *Store) RecordIncident(e Event) (int64, error) {
	result, err := s.db.Exec("INSERT INTO events(created_at,category,kind,code,retry_after) VALUES(?,'incidents',?,?,?)", e.CreatedAt, e.Kind, e.Code, e.RetryAfter)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) RepeatIncident(id int64, now time.Time, retry int) (bool, error) {
	result, err := s.db.Exec("UPDATE events SET count=count+1,created_at=?,retry_after=? WHERE id=? AND category='incidents'", now.Unix(), retry, id)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n > 0, err
}

func (s *Store) Events(category string, page int) ([]Event, bool, error) {
	if page < 0 || page > 100000 {
		return nil, false, errors.New("invalid event page")
	}
	rows, err := s.db.Query("SELECT created_at,kind,value,code,retry_after,count FROM events WHERE category=? ORDER BY created_at DESC,id DESC LIMIT ? OFFSET ?", category, PageSize+1, page*PageSize)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var events []Event
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.CreatedAt, &e.Kind, &e.Value, &e.Code, &e.RetryAfter, &e.Count); err != nil {
			return nil, false, err
		}
		events = append(events, e)
	}
	return events[:min(len(events), PageSize)], len(events) > PageSize, rows.Err()
}
