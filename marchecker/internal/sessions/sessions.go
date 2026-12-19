package sessions

import (
	"fmt"
	"time"

	"marchecker/internal/storage"
	"marchecker/pkg/models"
)

// Manager manages analysis session history in SQLite without storing raw cookie values.
type Manager struct {
	db *storage.DB
}

// NewManager creates a sessions manager backed by SQLite.
func NewManager(db *storage.DB) *Manager {
	return &Manager{db: db}
}

// Record persists a completed, failed, or cancelled session and its masked aggregates.
func (m *Manager) Record(session models.Session, results []models.ServiceAggregate) error {
	if err := m.db.CreateSession(session); err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	if len(results) > 0 {
		if err := m.db.SaveSessionResults(session.ID, results); err != nil {
			return fmt.Errorf("save session results: %w", err)
		}
	}
	return nil
}

// List returns recent session headers.
func (m *Manager) List(limit int) ([]models.Session, error) {
	return m.db.ListSessions(limit)
}

// Get retrieves full non-sensitive session details.
func (m *Manager) Get(id string) (*models.SessionDetail, error) {
	return m.db.GetSession(id)
}

// Delete removes one session and its aggregated results.
func (m *Manager) Delete(id string) error {
	return m.db.DeleteSession(id)
}

// Clear removes all session history.
func (m *Manager) Clear() error {
	return m.db.ClearSessions()
}

// PruneByRetention removes sessions older than retentionDays (0 keeps all).
func (m *Manager) PruneByRetention(retentionDays int) (int64, error) {
	if retentionDays <= 0 {
		return 0, nil
	}
	cutoff := time.Now().UTC().Add(-time.Duration(retentionDays) * 24 * time.Hour).Format(time.RFC3339)
	return m.db.PruneSessionsOlderThan(cutoff)
}
