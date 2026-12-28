package auth

import (
	"errors"
	"net/http"
)

var (
	ErrLastDevice    = errors.New("the last passkey cannot be removed")
	ErrUnknownDevice = errors.New("unknown passkey")
)

// Device is a registered passkey. Synced passkeys cover several gadgets of one account.
type Device struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	CreatedAt  int64  `json:"createdAt"`
	LastUsedAt int64  `json:"lastUsedAt"`
	Current    bool   `json:"current"`
}

func (s *Service) Devices(r *http.Request) ([]Device, error) {
	current := ""
	if c, err := r.Cookie(CookieName); err == nil {
		_ = s.db.QueryRow(`SELECT credential_id FROM sessions WHERE token_hash = ?`, hash(c.Value)).Scan(&current)
	}
	rows, err := s.db.Query(`SELECT id, name, created_at, last_used_at FROM credentials ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	devices := []Device{}
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.ID, &d.Name, &d.CreatedAt, &d.LastUsedAt); err != nil {
			return nil, err
		}
		d.Current = d.ID == current
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

// RemoveDevice deletes a passkey and signs out every session it opened.
func (s *Service) RemoveDevice(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var known, total int
	if err := tx.QueryRow(`SELECT COUNT(CASE WHEN id = ? THEN 1 END), COUNT(*) FROM credentials`, id).Scan(&known, &total); err != nil {
		return err
	}
	if known == 0 {
		return ErrUnknownDevice
	}
	if total == 1 {
		return ErrLastDevice
	}
	// Sessions from before passkeys were linked to them could belong to anyone.
	if _, err := tx.Exec(`DELETE FROM sessions WHERE credential_id IN (?, '')`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM credentials WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// LogoutOthers ends every session except the one of this request.
func (s *Service) LogoutOthers(r *http.Request) error {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`DELETE FROM sessions WHERE token_hash <> ?`, hash(c.Value))
	return err
}
