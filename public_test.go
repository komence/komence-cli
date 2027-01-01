package komence_test

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// What this public repository never holds. The patterns are general on purpose: a list of the real
// names would publish them.
var neverPublic = map[string]*regexp.Regexp{
	"a mail address":               regexp.MustCompile(`[\w.+-]+@[\w-]+\.[a-z]{2,}`),
	"an access or a key":           regexp.MustCompile(`gh[pousr]_\w{20}|github_pat_\w{20}|AKIA[0-9A-Z]{16}|eyJ[\w-]{20}|-{5}BEGIN [A-Z ]*PRIVATE KEY`),
	"a folder of somebody":         regexp.MustCompile(`/(home|Users)/\w+|~/workspaces`),
	"a ticket number":              regexp.MustCompile(`(^|[\s(«])#\d{2,}\b`),
	"an address of a network":      regexp.MustCompile(`\b(10|172|192|100)\.\d{1,3}\.\d{1,3}\.\d{1,3}\b`),
	"an internal address":          regexp.MustCompile(`\b[\w-]+\.(convex\.(site|cloud)|run\.app|ts\.net|internal|local)\b`),
	"an id that looks like a real": regexp.MustCompile(`\b(wks|bas|tbl|fld|rec|vis|usr)_[a-z0-9]{32}\b`),
}

// inventedOnes are the addresses and ids of the examples.
var inventedOnes = regexp.MustCompile(`@([\w-]+\.)*example(\.\w+)?\b|_example0+\d+\b|me:secret@`)

func TestNothingPrivateIsPublished(t *testing.T) {
	listed, err := exec.Command("git", "ls-files", "-co", "--exclude-standard").Output()
	if err != nil {
		t.Skip("not a git folder")
	}
	for _, name := range strings.Fields(string(listed)) {
		text, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(text), "\n") {
			for what, pattern := range neverPublic {
				if pattern.MatchString(inventedOnes.ReplaceAllString(line, "")) && name != "public_test.go" {
					t.Errorf("%s:%d holds %s", name, i+1, what)
				}
			}
		}
	}
}
