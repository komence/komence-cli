package komence_test

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// The program is replaced by a small script: what is tested is what install.sh accepts.
func TestInstallsOnlyADownloadThatMatchesItsChecksum(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("install.sh is for macOS and Linux")
	}
	program := "#!/bin/sh\necho komence 1.0.0\n"
	name := "komence_1.0.0_" + runtime.GOOS + "_" + runtime.GOARCH
	sums := fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(program)), name)
	var mutex sync.Mutex
	served := map[string]string{"/latest/download/SHA256SUMS": sums, "/latest/download/" + name: program}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		defer mutex.Unlock()
		fmt.Fprint(w, served[r.URL.Path])
	}))
	defer server.Close()
	script, _ := filepath.Abs("install.sh")
	from := t.TempDir()
	install := func(folder string) (string, error) {
		command := exec.Command("sh", script)
		command.Dir = from
		command.Env = append(os.Environ(), "KOMENCE_RELEASES="+server.URL, "KOMENCE_BIN="+folder)
		out, err := command.CombinedOutput()
		return string(out), err
	}
	folder := filepath.Join(t.TempDir(), "bin")
	if out, err := install(folder); err != nil || !strings.Contains(out, "komence 1.0.0") {
		t.Errorf("%v\n%s", err, out)
	}
	// A folder typed without its beginning is the one the person is in, not the temporary one.
	out, err := install("tools")
	if _, missing := os.Stat(filepath.Join(from, "tools", "komence")); err != nil || missing != nil {
		t.Errorf("%v %v\n%s", err, missing, out)
	}
	mutex.Lock()
	served["/latest/download/"+name] = program + "# changed on the way\n"
	mutex.Unlock()
	folder = filepath.Join(t.TempDir(), "bin")
	if out, err := install(folder); err == nil || !strings.Contains(out, "checksum") {
		t.Errorf("%v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(folder, "komence")); err == nil {
		t.Error("a changed file was installed")
	}
}
