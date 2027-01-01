//go:build real

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/komence/komence-cli/internal/api"
)

// Run on demand and before each release, never with the everyday tests:
//
//	KOMENCE_TEST_API_URL=… KOMENCE_TEST_TOKEN=… KOMENCE_TEST_BASE=bas_… go test -tags real -run TestReal ./internal/cli
//
// The base must have « CLI test » in its name: the tables made here stay in it, since the API deletes
// none. A base with any other name is refused, so that no real data is ever touched.
type real struct {
	t   *testing.T
	env map[string]string
}

func newReal(t *testing.T) real {
	env := map[string]string{"KOMENCE_CONFIG_DIR": t.TempDir()}
	for name, from := range map[string]string{"KOMENCE_API_URL": "KOMENCE_TEST_API_URL", "KOMENCE_TOKEN": "KOMENCE_TEST_TOKEN"} {
		if env[name] = os.Getenv(from); env[name] == "" {
			t.Fatalf("%s is not set", from)
		}
	}
	return real{t, env}
}

func (r real) run(into any, input string, args ...string) {
	r.t.Helper()
	var out, problems bytes.Buffer
	code := Run(context.Background(), World{
		Args: append(args, "--json"), In: strings.NewReader(input), Out: &out, Err: &problems,
		Getenv: func(name string) string { return r.env[name] }, Keychain: memory{}, Sleep: api.Sleep, RequestTimeout: time.Minute,
	})
	if code != exitDone {
		r.t.Fatalf("komence %s: code %d\n%s", strings.Join(args, " "), code, problems.String())
	}
	if err := json.Unmarshal(out.Bytes(), into); err != nil {
		r.t.Fatal(err)
	}
}

func TestReal(t *testing.T) {
	r := newReal(t)
	var base api.Base
	r.run(&base, "", "bases", "get", os.Getenv("KOMENCE_TEST_BASE"))
	if !strings.Contains(base.Name, "CLI test") {
		t.Fatalf("the base is not one for these tests: its name must hold « CLI test »")
	}
	var table api.Table
	r.run(&table, "", "tables", "create", "--base", base.ID, "--name", fmt.Sprintf("CLI %d", time.Now().Unix()), "--field", "Name:text", "--field", "Users:number")

	var made, changed, gone written
	r.run(&made, lines(12, `{"fields":{"Name":"App %d","Users":1}}`), "records", "create", "--table", table.ID, "--file", "-")
	r.run(&changed, `[{"fields":{"Name":"App 3","Users":3}},{"fields":{"Name":"New"}}]`, "records", "upsert", "--table", table.ID, "--match-on", "Name", "--file", "-")
	if len(made.Data) != 12 || len(changed.Created) != 1 || len(changed.Updated) != 1 {
		t.Fatalf("%d made, %v", len(made.Data), changed)
	}
	var found page
	r.run(&found, "", "records", "list", "--table", table.ID, "--filter", `{"field":"Users","is":3}`)
	if len(found.Data) != 1 {
		t.Errorf("%d found", len(found.Data))
	}
	r.run(&found, "", "records", "list", "--table", table.ID, "--all")
	var ids []string
	for _, raw := range found.Data {
		var record api.Record
		json.Unmarshal(raw, &record)
		ids = append(ids, record.ID)
	}
	r.run(&gone, strings.Join(ids, "\n"), "records", "delete", "--table", table.ID, "--file", "-", "--yes")
	if len(ids) != 13 || len(gone.Data) != 13 {
		t.Errorf("%d read, %d deleted", len(ids), len(gone.Data))
	}
}
