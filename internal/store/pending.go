package store

import "database/sql"

// Telegram can forward by ID. No message content is persisted.
type PendingForward struct {
	UpdateID, SenderID, ChatID, MessageID int64
	Attempts                              int
	DueMS                                 int64
}

// Probe only the first n entries even when the backlog is large.
func (s *Store) PendingAtLeast(n int) (bool, error) {
	var found bool
	err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM pending_forwards LIMIT 1 OFFSET ?)", n-1).Scan(&found)
	return found, err
}

func (s *Store) PendingFor(senderID int64) (bool, error) {
	var pending bool
	err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM pending_forwards WHERE sender_id=?)", senderID).Scan(&pending)
	return pending, err
}

func (s *Store) Enqueue(f PendingForward) error {
	// A crash before AdvanceOffset may replay the initial enqueue. Keep its schedule.
	_, err := s.db.Exec(`INSERT INTO pending_forwards(update_id,sender_id,chat_id,message_id,attempts,due_ms)
		VALUES(?,?,?,?,?,?) ON CONFLICT(update_id) DO UPDATE SET attempts=excluded.attempts,due_ms=excluded.due_ms
		WHERE excluded.attempts>pending_forwards.attempts`, f.UpdateID, f.SenderID, f.ChatID, f.MessageID, f.Attempts, f.DueMS)
	return err
}

// Only process acknowledged updates and preserve FIFO order for each sender.
func (s *Store) NextForward() (PendingForward, bool, error) {
	var f PendingForward
	err := s.db.QueryRow(`SELECT update_id,sender_id,chat_id,message_id,attempts,due_ms FROM pending_forwards p
		WHERE update_id<? AND NOT EXISTS (SELECT 1 FROM pending_forwards older
		WHERE older.sender_id=p.sender_id AND older.update_id<p.update_id)
		ORDER BY due_ms,update_id LIMIT 1`, s.Offset).Scan(&f.UpdateID, &f.SenderID, &f.ChatID, &f.MessageID, &f.Attempts, &f.DueMS)
	if err == sql.ErrNoRows {
		return f, false, nil
	}
	return f, err == nil, err
}

func (s *Store) DropForward(updateID int64) error {
	_, err := s.db.Exec("DELETE FROM pending_forwards WHERE update_id=?", updateID)
	return err
}
