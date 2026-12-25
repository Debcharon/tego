package store

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestMigrateLanguageConstraints(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "bot.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE settings (
		id INTEGER PRIMARY KEY CHECK(id=1),
		admin_lang TEXT NOT NULL CHECK(admin_lang IN ('en','zh_cn','zh_cn_moe')),
		visitor_lang TEXT NOT NULL CHECK(visitor_lang IN ('auto','en','zh_cn','zh_cn_moe')),
		log_level TEXT NOT NULL CHECK(log_level IN ('INFO','WARN','ERROR')),
		retention_days INTEGER NOT NULL CHECK(retention_days IN (7,30,90)),
		debug_until INTEGER NOT NULL);
		INSERT INTO settings VALUES(1,'zh_cn_moe','zh_cn','WARN',90,12345)`); err != nil {
		t.Fatal(err)
	}
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	want := Settings{AdminLang: "zh_cn_moe", VisitorLang: "zh_cn", LogLevel: "WARN", RetentionDays: 90, DebugUntil: 12345}
	if got, err := s.LoadSettings(); err != nil || got != want {
		t.Fatalf("after migration got %+v, want %+v, err = %v", got, want, err)
	}
	for _, code := range []string{"zh_tw", "ru", "de"} {
		want.AdminLang, want.VisitorLang = code, code
		if err := s.SaveSettings(0, want, "admin", code, time.Now()); err != nil {
			t.Fatal(err)
		}
		if got, err := s.LoadSettings(); err != nil || got != want {
			t.Fatalf("after saving %s got %+v, want %+v, err = %v", code, got, want, err)
		}
	}
	want.AdminLang = "auto"
	if err := s.SaveSettings(0, want, "admin", "auto", time.Now()); err == nil {
		t.Fatal("admin language must still reject auto")
	}
}

func TestPanelDefaultsAndSavedLanguage(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg, err := s.LoadSettings()
	want := Settings{AdminLang: "en", VisitorLang: "auto", LogLevel: "INFO", RetentionDays: 30}
	if err != nil || cfg != want {
		t.Fatalf("initial settings = %+v, want %+v, err = %v", cfg, want, err)
	}
	cfg.VisitorLang = "zh_cn"
	if err := s.SaveSettings(100, cfg, "visitor", cfg.VisitorLang, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got, err := s.LoadSettings(); err != nil || got != cfg {
		t.Fatalf("saved settings = %+v, want %+v, err = %v", got, cfg, err)
	}
}

func TestRetentionAndAtomicHistory(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now()
	cfg, err := s.LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	for _, age := range []int{30, 7, 6} {
		if _, err := s.RecordIncident(Event{Kind: "poll", CreatedAt: now.Add(-time.Duration(age) * 24 * time.Hour).Unix()}); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := s.Cleanup(now); err != nil {
		t.Fatal(err)
	}
	if rows, _, err := s.Events("incidents", 0); err != nil || len(rows) != 2 {
		t.Fatal(rows, err)
	}
	cfg.RetentionDays = 7
	if err := s.SaveSettings(12, cfg, "retention", "7", now); err != nil {
		t.Fatal(err)
	}
	if rows, _, err := s.Events("incidents", 0); err != nil || len(rows) != 1 {
		t.Fatal(rows, err)
	}
	if ok, err := s.Delivered(12); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if _, err := s.db.Exec("CREATE TRIGGER fail_write BEFORE INSERT ON events BEGIN SELECT RAISE(ABORT, 'test'); END"); err != nil {
		t.Fatal(err)
	}
	cfg.RetentionDays = 90
	if err := s.SaveSettings(13, cfg, "retention", "90", now); err == nil {
		t.Fatal("write should fail")
	}
	if got, err := s.LoadSettings(); err != nil || got.RetentionDays != 7 {
		t.Fatal(got, err)
	}
	if ok, err := s.Delivered(13); err != nil || ok {
		t.Fatal(ok, err)
	}
	if err := s.ClearEvents(14); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.Delivered(14); err != nil || !ok {
		t.Fatal(ok, err)
	}
}
