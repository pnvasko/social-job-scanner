package telegram

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"socialScanner/socials/internal/config"
	"sync"

	"github.com/gotd/td/session"
)

type SessionStorage struct {
	mux      sync.RWMutex
	secretId string
	dataPath string
}

const sessionStorageName = "session_storage.json"

func NewSessionStorage(ctx context.Context, cfg *config.TelegramServiceConfig, secretId string) (*SessionStorage, error) {
	ss := &SessionStorage{
		dataPath: filepath.Join(cfg.DataPath, sessionStorageName),
		secretId: secretId,
	}

	if err := os.MkdirAll(filepath.Dir(ss.dataPath), 0o700); err != nil {
		return nil, fmt.Errorf("create session directory: %w", err)
	}

	return ss, nil
}

func (ss *SessionStorage) LoadSession(ctx context.Context) ([]byte, error) {
	ss.mux.RLock()
	data, err := os.ReadFile(ss.dataPath)
	ss.mux.RUnlock()
	if errors.Is(err, os.ErrNotExist) {
		return nil, session.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return data, nil
}

func (ss *SessionStorage) StoreSession(ctx context.Context, data []byte) error {
	ss.mux.Lock()
	defer ss.mux.Unlock()

	tmpPath := ss.dataPath + ".tmp"

	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return fmt.Errorf("write temporary session file: %w", err)
	}

	if err := os.Rename(tmpPath, ss.dataPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("replace session file: %w", err)
	}

	return nil
}

func (ss *SessionStorage) Delete() error {
	ss.mux.Lock()
	defer ss.mux.Unlock()

	err := os.Remove(ss.dataPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("delete session file: %w", err)
	}

	return nil
}
