package store

import (
	"testing"
	"time"
)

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
