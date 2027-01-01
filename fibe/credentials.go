package fibe

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// CredentialEntry stores the API key and owner context for a named profile.
type CredentialEntry struct {
	CredentialContext
	APIKey   string `json:"api_key"`
	APIKeyID int64  `json:"api_key_id,omitempty"`
	Domain   string `json:"domain"`
	Profile  string `json:"profile,omitempty"`
}

// CredentialStore persists named profiles.
type CredentialStore struct {
	path string
}

type credentialFile struct {
	Profiles map[string]*CredentialEntry `json:"profiles,omitempty"`
}

// DefaultCredentialPath uses XDG_CONFIG_HOME, falling back to ~/.config/fibe.
func DefaultCredentialPath() string {
	cfgDir := os.Getenv("XDG_CONFIG_HOME")
	if cfgDir == "" {
		cfgDir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(cfgDir, "fibe", "credentials.json")
}

// NewCredentialStore opens or creates a credential store at the given path.
func NewCredentialStore(path string) *CredentialStore {
	return &CredentialStore{path: path}
}

// GetProfile returns the stored credential for a named profile.
func (s *CredentialStore) GetProfile(profile string) (*CredentialEntry, error) {
	return withStoreReadLock(s.path, func() (*CredentialEntry, error) {
		f, err := s.loadUnlocked()
		if err != nil {
			return nil, err
		}
		if entry := f.Profiles[profile]; entry != nil {
			out := *entry
			out.Profile = profile
			return &out, nil
		}
		return nil, nil
	})
}

// SetProfile stores a credential for a named profile.
func (s *CredentialStore) SetProfile(profile string, entry *CredentialEntry) error {
	return withStoreLockError(s.path, func() error {
		f, err := s.loadUnlocked()
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if f == nil {
			f = &credentialFile{}
		}
		ensureProfiles(f)
		cloned := *entry
		cloned.Profile = profile
		f.Profiles[profile] = &cloned
		return s.saveUnlocked(f)
	})
}

// DeleteProfile removes only the named profile.
func (s *CredentialStore) DeleteProfile(profile string) error {
	return withStoreLockError(s.path, func() error {
		f, err := s.loadUnlocked()
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		delete(f.Profiles, profile)
		return s.saveUnlocked(f)
	})
}

// ListProfiles returns the credentials keyed by profile name.
func (s *CredentialStore) ListProfiles() (map[string]*CredentialEntry, error) {
	return withStoreReadLock(s.path, func() (map[string]*CredentialEntry, error) {
		f, err := s.loadUnlocked()
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil, nil
			}
			return nil, err
		}
		out := make(map[string]*CredentialEntry, len(f.Profiles))
		for profile, entry := range f.Profiles {
			cloned := *entry
			cloned.Profile = profile
			out[profile] = &cloned
		}
		return out, nil
	})
}

func (s *CredentialStore) loadUnlocked() (*credentialFile, error) {
	data, err := readStoreFile(s.path)
	if err != nil {
		return nil, err
	}
	var f credentialFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	ensureProfiles(&f)
	return &f, nil
}

func (s *CredentialStore) saveUnlocked(f *credentialFile) error {
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return atomicWriteFile(s.path, append(data, '\n'), 0o600)
}

func ensureProfiles(f *credentialFile) {
	if f.Profiles == nil {
		f.Profiles = make(map[string]*CredentialEntry)
	}
}
