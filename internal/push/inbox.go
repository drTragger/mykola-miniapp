package push

import (
	"math"
	"time"
)

// maxInbox bounds the stored history; the oldest entries go first.
const maxInbox = 5000

type Notification struct {
	ID        int64  `json:"id"`
	CreatedAt int64  `json:"createdAt"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	URL       string `json:"url"`
	Source    string `json:"source"`
	Level     string `json:"level"`
	Image     string `json:"image"`
}

func (s *Service) record(msg Message) error {
	if _, err := s.db.Exec(`INSERT INTO notifications (created_at, title, body, url, source, level, image) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		time.Now().Unix(), msg.Title, msg.Body, msg.URL, msg.Source, msg.Level, msg.Image); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM notifications WHERE id NOT IN
		(SELECT id FROM notifications ORDER BY id DESC LIMIT ?)`, maxInbox)
	return err
}

// Notifications returns up to limit entries older than before (0 means from the
// newest), newest first, and whether more follow.
func (s *Service) Notifications(before int64, limit int) (page []Notification, more bool, err error) {
	if before <= 0 {
		before = math.MaxInt64
	}
	rows, err := s.db.Query(`SELECT id, created_at, title, body, url, source, level, image
		FROM notifications WHERE id < ? ORDER BY id DESC LIMIT ?`, before, limit+1)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	items := []Notification{}
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.CreatedAt, &n.Title, &n.Body, &n.URL, &n.Source, &n.Level, &n.Image); err != nil {
			return nil, false, err
		}
		items = append(items, n)
	}
	if len(items) > limit {
		items, more = items[:limit], true
	}
	return items, more, rows.Err()
}

// Unread counts entries newer than after and returns the newest id.
func (s *Service) Unread(after int64) (count, latest int64, err error) {
	err = s.db.QueryRow(`SELECT COUNT(CASE WHEN id > ? THEN 1 END), COALESCE(MAX(id), 0) FROM notifications`, after).
		Scan(&count, &latest)
	return count, latest, err
}

func (s *Service) DeleteNotification(id int64) error {
	_, err := s.db.Exec(`DELETE FROM notifications WHERE id = ?`, id)
	return err
}

// ClearNotifications deletes everything up to lastID, so an entry that arrived
// after the owner opened the list is not lost unseen.
func (s *Service) ClearNotifications(lastID int64) error {
	_, err := s.db.Exec(`DELETE FROM notifications WHERE id <= ?`, lastID)
	return err
}
