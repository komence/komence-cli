package komence_test

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func workflow(t *testing.T, name string) string {
	t.Helper()
	text, err := os.ReadFile(".github/workflows/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// A tag can be moved to other code; a commit cannot.
func TestActionsArePinnedByCommit(t *testing.T) {
	pinned := regexp.MustCompile(`^[\w./-]+@[0-9a-f]{40} # v\d+`)
	for _, name := range []string{"check.yml", "release.yml"} {
		used := strings.Split(workflow(t, name), "uses: ")[1:]
		if len(used) == 0 {
			t.Errorf("%s uses no action", name)
		}
		for _, action := range used {
			if !pinned.MatchString(action) {
				t.Errorf("%s: %.60s", name, action)
			}
		}
	}
}

func TestOnlyTheLastStepOfAReleaseHoldsItsToken(t *testing.T) {
	before, last, _ := strings.Cut(workflow(t, "release.yml"), "gh release create")
	if strings.Contains(before, "github.token") || strings.Count(last, "github.token") != 1 {
		t.Error("the publishing token is not in the last step alone")
	}
	if !strings.Contains(last, "commit $GITHUB_SHA") {
		t.Error("the notes do not name the commit")
	}
}
