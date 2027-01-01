package settings

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// File is what the CLI keeps between two commands. It never holds an access.
type File struct {
	// APIURL is the address set with `komence config set api-url`.
	APIURL string `json:"apiUrl,omitempty"`
	// Store is « file » when the person asked for a file in place of the keychain.
	Store string `json:"store,omitempty"`
}

const fileName = "config.json"

// Folder is where the CLI keeps its files: KOMENCE_CONFIG_DIR, or the system's place for settings.
func Folder(getenv func(string) string) (string, error) {
	if chosen := getenv("KOMENCE_CONFIG_DIR"); chosen != "" {
		return filepath.Abs(chosen)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", errors.New("no folder for settings on this computer: set KOMENCE_CONFIG_DIR")
	}
	return filepath.Join(base, "komence"), nil
}

// Read reads the settings of a folder; none is not an error.
func Read(folder string) (File, error) {
	var read File
	content, err := os.ReadFile(filepath.Join(folder, fileName))
	if errors.Is(err, fs.ErrNotExist) {
		return read, nil
	}
	if err != nil {
		return read, err
	}
	if json.Unmarshal(content, &read) != nil {
		return read, errors.New(filepath.Join(folder, fileName) + " cannot be read: correct it or delete it")
	}
	return read, nil
}

// Write replaces the settings of a folder.
func Write(folder string, file File) error {
	content, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	return WritePrivate(filepath.Join(folder, fileName), append(content, '\n'))
}

// WritePrivate replaces a file in one step, readable by its owner only.
func WritePrivate(path string, content []byte) error {
	folder := filepath.Dir(path)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	// CreateTemp gives 0600.
	draft, err := os.CreateTemp(folder, ".draft-*")
	if err != nil {
		return err
	}
	defer os.Remove(draft.Name())
	_, err = draft.Write(content)
	if err = errors.Join(err, draft.Sync(), draft.Close()); err != nil {
		return err
	}
	return os.Rename(draft.Name(), path)
}
