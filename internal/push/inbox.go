package push

import "time"

// maxInbox bounds the stored history; the oldest entries go first.
const maxInbox = 500

type Notification struct {
	ID        int64  `json:"id"`
	CreatedAt int64  `json:"createdAt"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	URL       string `json:"url"`
}

func (s *Service) record(msg Message) error {
	if _, err := s.db.Exec(`INSERT INTO notifications (created_at, title, body, url) VALUES (?, ?, ?, ?)`,
		time.Now().Unix(), msg.Title, msg.Body, msg.URL); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM notifications WHERE id NOT IN
		(SELECT id FROM notifications ORDER BY id DESC LIMIT ?)`, maxInbox)
	return err
}

// Notifications returns the stored history, newest first.
func (s *Service) Notifications() ([]Notification, error) {
	rows, err := s.db.Query(`SELECT id, created_at, title, body, url FROM notifications ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []Notification{}
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.CreatedAt, &n.Title, &n.Body, &n.URL); err != nil {
			return nil, err
		}
		items = append(items, n)
	}
	return items, rows.Err()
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
