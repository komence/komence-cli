package settings

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAcceptsOnlyAddressesAnAccessMayTravelTo(t *testing.T) {
	for _, good := range []string{"https://next.komence.io/api/v2/", "http://127.0.0.1:3000/api/v2", "http://localhost:3000/api/v2", "http://[::1]:80/x"} {
		if _, err := ParseAddress(good); err != nil {
			t.Errorf("%s: %v", good, err)
		}
	}
	for _, bad := range []string{"", "next.komence.io", "http://next.komence.io/api/v2", "http://127.0.0.1.evil.example/", "ftp://127.0.0.1/", "https://me:secret@next.komence.io/", "https://next.komence.io/?a=1"} {
		if _, err := ParseAddress(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

// A sign-in made before the site moves must be found after it.
func TestBothHostsOfKomenceAreOnePlace(t *testing.T) {
	place := func(written string) string {
		address, err := ParseAddress(written)
		if err != nil {
			t.Fatal(err)
		}
		return Place(address)
	}
	next := place("https://next.komence.io/api/v2")
	if place("https://APP.komence.io/api/v2") != next {
		t.Error("the two hosts are two places")
	}
	for _, other := range []string{"https://komence.io/", "https://api.komence.io/", "https://next.komence.io.evil.example/", "https://next.komence.io:8443/"} {
		if place(other) == next {
			t.Errorf("%s is taken for Komence", other)
		}
	}
}

func TestSettingsAreKeptForTheirOwnerOnly(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "komence")
	if err := Write(folder, File{APIURL: "https://a.example/api/v2"}); err != nil {
		t.Fatal(err)
	}
	read, err := Read(folder)
	if err != nil || read.APIURL != "https://a.example/api/v2" {
		t.Errorf("%+v %v", read, err)
	}
	about, _ := os.Stat(filepath.Join(folder, "config.json"))
	if runtime.GOOS != "windows" && about.Mode().Perm() != 0o600 {
		t.Errorf("rights %v", about.Mode())
	}
	left, _ := os.ReadDir(folder)
	if len(left) != 1 {
		t.Errorf("a draft was left: %v", left)
	}
}
