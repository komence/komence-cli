package keychain

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const secret = `{"access":"kma_1_abcdefgh"}`

// helper stands for the programs of the system, and fails if a secret is in their arguments.
type helper struct {
	t    *testing.T
	kept map[string]string
}

func (h helper) value(args []string, name string) string {
	for i, argument := range args {
		if argument == name {
			return args[i+1]
		}
	}
	return ""
}

func (h helper) look(args []string) {
	shown := strings.Join(args, " ")
	if strings.Contains(shown, "abcdefgh") || strings.Contains(shown, encode([]byte(secret))) {
		h.t.Errorf("the secret is in the arguments: %s", shown)
	}
}

func (h helper) secretTool(input, _ string, args ...string) (result, error) {
	h.look(args)
	place := h.value(args, "account")
	switch args[0] {
	case "store":
		h.kept[place] = input
	case "clear":
		delete(h.kept, place)
		return result{code: 1}, nil
	case "lookup":
		if h.kept[place] == "" {
			return result{code: 1}, nil
		}
	}
	return result{out: h.kept[place]}, nil
}

func (h helper) security(input, _ string, args ...string) (result, error) {
	h.look(args)
	if args[0] == "-i" {
		words := strings.Split(input, `"`)
		h.kept[words[3]] = words[7]
		return result{}, nil
	}
	place := h.value(args, "-a")
	if h.kept[place] == "" {
		return result{code: securityNone, problem: "not found"}, nil
	}
	if args[0] == "delete-generic-password" {
		delete(h.kept, place)
	}
	return result{out: h.kept[place]}, nil
}

func stores(t *testing.T) map[string]Store {
	return map[string]Store{
		"linux": secretTool{helper{t, map[string]string{}}.secretTool},
		"macos": macOS{helper{t, map[string]string{}}.security},
		"file":  File(filepath.Join(t.TempDir(), "in", "credentials.json")),
	}
}

func TestKeepsGivesBackAndForgets(t *testing.T) {
	for name, store := range stores(t) {
		t.Run(name, func(t *testing.T) {
			if err := Probe(store); err != nil {
				t.Fatal(err)
			}
			if _, err := store.Get("next.komence.io"); !errors.Is(err, ErrNone) {
				t.Errorf("before: %v", err)
			}
			if err := store.Set("next.komence.io", []byte(secret)); err != nil {
				t.Fatal(err)
			}
			if read, err := store.Get("next.komence.io"); err != nil || string(read) != secret {
				t.Errorf("%s %v", read, err)
			}
			if err := errors.Join(store.Delete("next.komence.io"), store.Delete("next.komence.io")); err != nil {
				t.Errorf("forgetting twice: %v", err)
			}
			if _, err := store.Get("next.komence.io"); !errors.Is(err, ErrNone) {
				t.Errorf("after: %v", err)
			}
		})
	}
}

func TestSaysWhyThereIsNoKeychain(t *testing.T) {
	missing := func(string, string, ...string) (result, error) {
		return result{}, &exec.Error{Name: "secret-tool", Err: exec.ErrNotFound}
	}
	if err := Probe(secretTool{missing}); err == nil || !strings.Contains(err.Error(), "libsecret-tools") {
		t.Errorf("%v", err)
	}
	mute := func(string, string, ...string) (result, error) {
		return result{code: 1, problem: "Cannot autolaunch D-Bus without X11 $DISPLAY"}, nil
	}
	if err := Probe(secretTool{mute}); err == nil || !strings.Contains(err.Error(), "D-Bus") {
		t.Errorf("%v", err)
	}
	refusing := func(string, string, ...string) (result, error) { return result{code: securityNone}, nil }
	if err := Probe(macOS{refusing}); err == nil {
		t.Error("a keychain that keeps nothing passed")
	}
}

func TestAFileOthersCanReadIsRefused(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no such rights: the file is in the person's own folder")
	}
	path := filepath.Join(t.TempDir(), "credentials.json")
	store := File(path)
	if err := store.Set("a", []byte(secret)); err != nil {
		t.Fatal(err)
	}
	about, _ := os.Stat(path)
	if about.Mode().Perm() != 0o600 {
		t.Errorf("rights %v", about.Mode())
	}
	os.Chmod(path, 0o644)
	if _, err := store.Get("a"); err == nil || !strings.Contains(err.Error(), "chmod 600") {
		t.Errorf("%v", err)
	}
}
