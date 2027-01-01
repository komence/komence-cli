package keychain

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"runtime"

	"github.com/komence/komence-cli/internal/settings"
)

// file is for a computer without a keychain, when the person asks for it by name.
type file struct{ path string }

// File keeps the accesses in a file only its owner can read.
func File(path string) Store { return file{path} }

func (f file) Name() string { return "the file " + f.path }

func (f file) read() (map[string][]byte, error) {
	kept := map[string][]byte{}
	about, err := os.Stat(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return kept, nil
	}
	if err != nil {
		return nil, err
	}
	// Windows has no such bits: the file inherits the rights of the person's own folder.
	if runtime.GOOS != "windows" && about.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("other users of this computer can read " + f.path + ": run `chmod 600` on it, then sign in again")
	}
	content, err := os.ReadFile(f.path)
	if err != nil {
		return nil, err
	}
	if json.Unmarshal(content, &kept) != nil {
		return nil, errors.New(f.path + " cannot be read: delete it, then sign in again")
	}
	return kept, nil
}

func (f file) write(kept map[string][]byte) error {
	if len(kept) == 0 {
		err := os.Remove(f.path)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	content, err := json.Marshal(kept)
	if err != nil {
		return err
	}
	return settings.WritePrivate(f.path, content)
}

func (f file) Get(place string) ([]byte, error) {
	kept, err := f.read()
	if err != nil {
		return nil, err
	}
	if secret, ok := kept[place]; ok {
		return secret, nil
	}
	return nil, ErrNone
}

func (f file) Set(place string, secret []byte) error {
	kept, err := f.read()
	if err != nil {
		return err
	}
	kept[place] = secret
	return f.write(kept)
}

func (f file) Delete(place string) error {
	kept, err := f.read()
	if err != nil {
		return err
	}
	delete(kept, place)
	return f.write(kept)
}
