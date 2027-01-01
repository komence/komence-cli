package cli

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/komence/komence-cli/internal/standin"
)

func lines(count int, line string) string {
	var out strings.Builder
	for i := range count {
		fmt.Fprintf(&out, line+"\n", i)
	}
	return out.String()
}

func TestWritesOneRecordFromTheCommandLine(t *testing.T) {
	b := newCI(t)
	b.expect(exitDone, []string{"SAP", "1200"}, "records", "create", "--table", "tbl_1", "--set", "Nom=SAP", "--set-json", "Utilisateurs=1200")
	id := b.Data.Records[0]["id"].(string)
	b.expect(exitDone, []string{"SAP=2"}, "records", "update", id, "--set", "Nom=SAP=2", "--set-json", "Utilisateurs=null")
	got := b.expect(exitDone, []string{"SAP=2"}, "records", "get", id)
	if strings.Contains(got.out, "Utilisateurs") {
		t.Error("the field was not emptied")
	}
	b.expect(exitNotFound, nil, "records", "update", "rec_9", "--set", "Nom=x")
}

func TestReadsRecordsFromAFileOrTheInput(t *testing.T) {
	b := newCI(t)
	forms := []string{
		`[{"fields":{"Nom":"A"}},{"fields":{"Nom":"B"}}]`,
		`{"records":[{"fields":{"Nom":"A"}},{"fields":{"Nom":"B"}}]}`,
		"{\"fields\":{\"Nom\":\"A\"}}\n{\"fields\":{\"Nom\":\"B\"}}\n",
	}
	for i, form := range forms {
		b.expect(exitDone, nil, "records", "create", "--table", "tbl_1", "--file", b.file(form))
		b.world.In = strings.NewReader(form)
		b.expect(exitDone, nil, "records", "create", "--table", "tbl_1", "--file", "-", "--typecast")
		if len(b.Data.Records) != 4*(i+1) {
			t.Errorf("form %d: %d records", i, len(b.Data.Records))
		}
	}
	before := len(b.Asked())
	for _, wrong := range []string{`[{"fields":{"Nom":"A"}},{"Nom":"B"}]`, `[{"fields":{}},{"id":"rec_1","fields":{}}]`, `[]`, `{"fields":`, `[1]`,
		`{"records":[{"fields":{"Nom":"A"}}],"typecast":true}`, `{"records":{"fields":{}}}`} {
		b.expect(exitUsage, nil, "records", "create", "--table", "tbl_1", "--file", b.file(wrong))
	}
	if len(b.Asked()) != before {
		t.Error("a wrong file was sent in part")
	}
}

func TestLargeInputsGoByBatches(t *testing.T) {
	b := newCI(t)
	b.expect(exitDone, []string{"10 of 25 done", "25 of 25 done"}, "records", "create", "--table", "tbl_1", "--file", b.file(lines(25, `{"fields":{"Nom":"App %d"}}`)))
	keys := map[string]bool{}
	for _, asked := range b.Asked() {
		keys[asked.Key] = true
	}
	if len(b.Asked()) != 3 || len(keys) != 3 || len(b.Data.Records) != 25 {
		t.Errorf("%d requests, %d keys, %d records", len(b.Asked()), len(keys), len(b.Data.Records))
	}
}

func TestAFailureSaysWhatIsWrittenAndCanBeResumed(t *testing.T) {
	b := newCI(t)
	path := b.file(lines(35, `{"fields":{"Nom":"App %d"}}`))
	create := []string{"records", "create", "--table", "tbl_1", "--file", path, "--idempotency-key", "import"}
	b.Fail(standin.Failure{Operation: "createRecords", Skip: 1, Status: 422, Code: "PLAN_LIMIT_REACHED"})
	b.expect(exitRefused, []string{"Entries 1 to 10: written", "Entries 11 to 35: not written", "--skip 10"}, create...)
	b.expect(exitRefused, []string{"PLAN_LIMIT_REACHED"}, create...)
	create[len(create)-1] = "import-2"
	create = append(create, "--skip", "10")

	b.Fail(standin.Failure{Operation: "createRecords", Skip: 1, IsAfter: true, IsLost: true, IsLasting: true})
	got := b.run(append(create, "--json")...)
	var read written
	if err := json.Unmarshal([]byte(got.out), &read); err != nil || got.code != exitUnavailable {
		t.Fatal(got)
	}
	if *read.Failure != (failure{20, 15, 0, "import-2"}) || len(read.Data) != 10 {
		t.Errorf("%+v, %d records", *read.Failure, len(read.Data))
	}
	b.Recover()
	b.expect(exitDone, nil, create...)
	if len(b.Data.Records) != 35 {
		t.Errorf("%d records", len(b.Data.Records))
	}
}

func TestUpdatesAndUpserts(t *testing.T) {
	b := newCI(t)
	ids := b.Data.AddRecords("A", "B")
	change := fmt.Sprintf(`[{"id":%q,"fields":{"Nom":"A2"}},{"id":%q,"fields":{"Nom":"B2"}}]`, ids[0], ids[1])
	b.expect(exitDone, []string{"A2", "B2"}, "records", "update", "--table", "tbl_1", "--file", b.file(change))
	b.expect(exitUsage, []string{"record 1", "id"}, "records", "update", "--table", "tbl_1", "--file", b.file(`[{"fields":{}}]`))
	both := b.file(`[{"fields":{"Nom":"A2","Utilisateurs":5}},{"fields":{"Nom":"C"}}]`)
	b.expect(exitDone, []string{"1 created, 1 updated"}, "records", "upsert", "--table", "tbl_1", "--match-on", "Nom", "--file", both)
	if len(b.Data.Records) != 3 {
		t.Errorf("%d records", len(b.Data.Records))
	}
}

func TestDeletingAsksFirst(t *testing.T) {
	b := newCI(t)
	ids := b.Data.AddRecords("A", "B", "C", "D")
	b.expect(exitUsage, []string{"--yes"}, "records", "delete", ids[0])
	b.typing("n\n")
	b.expect(exitOther, []string{"Delete record " + ids[0], "nothing was deleted"}, "records", "delete", ids[0])
	if len(b.Asked()) != 0 {
		t.Error("something was sent")
	}
	b.typing("y\n")
	b.expect(exitDone, []string{"1 deleted"}, "records", "delete", ids[0])
	b.world.IsTerminal = false
	b.expect(exitDone, []string{"2 deleted"}, "records", "delete", ids[1], ids[2], "--table", "tbl_1", "--yes")
	b.world.In = strings.NewReader(ids[3] + "\n")
	b.expect(exitUsage, []string{"--yes"}, "records", "delete", "--table", "tbl_1", "--file", "-")
	b.world.In = strings.NewReader(ids[3] + "\n")
	b.expect(exitDone, nil, "records", "delete", "--table", "tbl_1", "--file", "-", "--yes")
	if len(b.Data.Records) != 0 {
		t.Errorf("%d left", len(b.Data.Records))
	}
	b.expect(exitUsage, []string{"twice"}, "records", "delete", "rec_1", "rec_1", "--table", "tbl_1", "--yes")
}
