package cli

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestReadsAndWritesTheStructure(t *testing.T) {
	b := newCI(t)
	b.expect(exitDone, []string{"wks_1", "Alpha", "owner", "Bêta"}, "workspaces", "list")
	b.expect(exitDone, []string{"wks_2", "reader"}, "workspaces", "get", "wks_2")
	b.expect(exitDone, []string{"bas_1", "Applications"}, "bases", "list", "--workspace", "wks_1")
	b.expect(exitDone, []string{"Finance"}, "bases", "create", "--workspace", "wks_1", "--name", "Finance")
	b.expect(exitDone, []string{"Achats"}, "bases", "update", "bas_1", "--name", "Achats")
	b.expect(exitDone, []string{"Achats"}, "bases", "get", "bas_1")
	b.expect(exitDone, []string{"tbl_1", "Logiciels"}, "tables", "list", "--base", "bas_1")
	b.expect(exitDone, []string{"tbl_1", "Utilisateurs", `{"precision":0}`}, "tables", "get", "tbl_1")
	b.expect(exitDone, []string{"Apps"}, "tables", "update", "tbl_1", "--name", "Apps")
	b.expect(exitDone, []string{"fld_name", "Nom"}, "fields", "list", "--table", "tbl_1")
	b.expect(exitDone, []string{"fld_users"}, "fields", "get", "utilisateurs", "--table", "tbl_1")
	b.expect(exitNotFound, []string{"no field"}, "fields", "get", "Absent", "--table", "tbl_1")
	b.expect(exitDone, []string{"Statut", "Live"}, "fields", "create", "--table", "tbl_1", "--name", "Statut", "--type", "select",
		"--options", `{"choices":[{"name":"Live"}]}`)
	b.expect(exitDone, []string{"État"}, "fields", "update", "fld_name", "--name", "État")
	b.expect(exitNotFound, []string{"NOT_FOUND"}, "tables", "get", "tbl_9")
}

func TestCreatesATableWithItsFields(t *testing.T) {
	b := newCI(t)
	path := b.file(`[{"name":"Statut","type":"select","options":{"choices":[{"name":"Live"}]}}]`)
	b.expect(exitDone, []string{"Serveurs", "Nom: long", "number", "Live"}, "tables", "create", "--base", "bas_1", "--name", "Serveurs",
		"--field", "Nom: long:text", "--field", "Coeurs:number", "--file", path)
	b.expect(exitUsage, []string{"--field"}, "tables", "create", "--base", "bas_1", "--name", "X", "--field", "Nom")
}

func TestJSONKeepsWhatThisProgramDoesNotKnow(t *testing.T) {
	b := newCI(t)
	b.Data.Bases[0]["shiny"] = map[string]any{"new": 1}
	for _, args := range [][]string{{"bases", "get", "bas_1"}, {"bases", "list", "--workspace", "wks_1"}} {
		got := b.run(append(args, "--json")...)
		if !json.Valid([]byte(got.out)) || !strings.Contains(got.out, `"shiny"`) || got.err != "" {
			t.Errorf("%+v", got)
		}
	}
}

func TestFollowsThePages(t *testing.T) {
	b := newCI(t)
	names := make([]string, 230)
	for i := range names {
		names[i] = fmt.Sprintf("App %03d", i)
	}
	b.Data.AddRecords(names...)
	count := func(args ...string) int {
		var read page
		got := b.run(append([]string{"records", "list", "--table", "tbl_1", "--json"}, args...)...)
		if err := json.Unmarshal([]byte(got.out), &read); err != nil {
			t.Fatal(got)
		}
		return len(read.Data)
	}
	if first, all := count(), count("--all"); first != 100 || all != 230 {
		t.Errorf("%d then %d", first, all)
	}
	b.Data.PageSize = 7
	if some := count("--limit", "21"); some != 21 {
		t.Errorf("%d", some)
	}
	b.expect(exitDone, []string{"There is more"}, "records", "list", "--table", "tbl_1", "--limit", "5")
	b.expect(exitUsage, nil, "records", "list", "--table", "tbl_1", "--limit", "5", "--all")
}

func TestAsksForTheRecordsTheWayTheAPIDoes(t *testing.T) {
	b := newCI(t)
	b.Data.AddRecords("SAP")
	flags := []string{"--table", "tbl_1", "--filter", `{"field":"Nom","is":"SAP"}`, "--sort", "Nom:desc", "--sort", "@updatedTime", "--field", "Nom", "--field-ids"}
	b.expect(exitDone, []string{"SAP"}, append([]string{"records", "list"}, flags...)...)
	asked := b.Asked()[0].Query
	if asked.Get("sort") != `[{"field":"Nom","direction":"desc"},{"timestamp":"updatedTime"}]` || asked.Get("fieldKey") != "id" {
		t.Errorf("%v", asked)
	}
	path := b.file(`{"filter":{"field":"Nom","contains":"S"},"sort":[{"field":"Nom"}]}`)
	b.expect(exitDone, []string{"SAP"}, "records", "query", "--table", "tbl_1", "--file", path, "--sort", "Utilisateurs")
	body := b.Asked()[1].Body
	if fmt.Sprint(body["sort"]) != "[map[field:Utilisateurs]]" || body["filter"] == nil {
		t.Errorf("%v", body)
	}
	b.expect(exitUsage, []string{"not JSON"}, "records", "list", "--table", "tbl_1", "--filter", "Nom=SAP")
}

func TestANameCannotDriveTheTerminal(t *testing.T) {
	b := newCI(t)
	b.Data.Bases[0]["name"] = "Nice\x1b[2J\x07\u202ename\nbas_9  Fake"
	got := b.expect(exitDone, []string{"Nice"}, "bases", "list", "--workspace", "wks_1")
	if strings.ContainsAny(got.out, "\x1b\x07\u202e") || strings.Count(got.out, "\n") != 2 {
		t.Errorf("%q", got.out)
	}
}

func TestWrongUsageSendsNothing(t *testing.T) {
	b := newCI(t)
	for _, args := range [][]string{
		{"nothing"}, {"bases"}, {"bases", "delete"}, {"bases", "get"}, {"bases", "get", "a", "b"}, {"bases", "list"},
		{"bases", "list", "--colour"}, {"fields", "update", "fld_1"}, {"records", "delete"},
		{"records", "delete", "rec_1", "rec_2", "--yes"}, {"records", "create", "--table", "tbl_1"},
	} {
		b.expect(exitUsage, []string{"komence"}, args...)
	}
	if len(b.Asked()) != 0 {
		t.Errorf("%v", b.Asked())
	}
}

func TestHelpAndVersionNeedNothing(t *testing.T) {
	b := newBench(t)
	b.Close()
	b.expect(exitDone, []string{"records upsert", "KOMENCE_TOKEN", "Exit codes"})
	b.expect(exitDone, []string{"records upsert"}, "--help")
	b.expect(exitDone, []string{"--match-on", "batches of 10"}, "records", "upsert", "--help")
	b.expect(exitDone, []string{"--match-on"}, "help", "records", "upsert")
	b.expect(exitDone, []string{"komence dev", "API contract 2.0.1)"}, "--version")
	for _, c := range commands() {
		b.expect(exitDone, []string{c.summary}, append(strings.Fields(c.path), "--help")...)
	}
}

func TestTheAddressIsASetting(t *testing.T) {
	b := newCI(t)
	address := b.env["KOMENCE_API_URL"]
	delete(b.env, "KOMENCE_API_URL")
	b.expect(exitDone, []string{"https://next.komence.io/api/v2"}, "config", "list")
	b.expect(exitDone, nil, "config", "set", "api-url", address)
	b.expect(exitDone, []string{"Camille"}, "whoami")
	b.expect(exitUsage, []string{"https://"}, "config", "set", "api-url", "http://next.komence.io/api/v2")
	b.expect(exitDone, nil, "config", "unset", "api-url")
	b.expect(exitDone, []string{"next.komence.io"}, "config", "list")
}
