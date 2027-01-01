package cli

import (
	"context"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/komence/komence-cli/internal/api"
	"github.com/komence/komence-cli/internal/standin"
)

var (
	advisedKey  = regexp.MustCompile(`and --idempotency-key (\S+),`)
	advisedSkip = regexp.MustCompile(`--skip (\d+) and no`)
	toCheck     = regexp.MustCompile(`Wait a minute, then check which of the entries (\d+) to (\d+) are written.*last one that is written \((\d+) if none is\)`)
)

const importSize = 35

// importing is the command of an import of 35 records named « App 0 » to « App 34 ».
func (b *bench) importing() []string {
	path := b.file(lines(importSize, `{"fields":{"Nom":"App %d"}}`))
	return []string{"records", "create", "--table", "tbl_1", "--file", path}
}

func number(text string) int {
	read, _ := strconv.Atoi(text)
	return read
}

// entryOf is the place in the file of a record of the import, 0 for another record.
func entryOf(record standin.Object) int {
	name, _ := record["fields"].(map[string]any)["Nom"].(string)
	place, isImported := strings.CutPrefix(name, "App ")
	if !isImported {
		return 0
	}
	return number(place) + 1
}

// skipAdvised does what the text says about --skip, the minute and the check included.
func (b *bench) skipAdvised(told string) []string {
	b.t.Helper()
	if skip := advisedSkip.FindStringSubmatch(told); skip != nil {
		return []string{"--skip", skip[1]}
	}
	check := toCheck.FindStringSubmatch(told)
	if check == nil {
		b.t.Fatalf("how to go on is not said\n%s", told)
	}
	b.Pass(time.Minute)
	last := number(check[3])
	for _, record := range b.Data.Records {
		if entry := entryOf(record); entry >= number(check[1]) && entry <= number(check[2]) {
			last = max(last, entry)
		}
	}
	if last == importSize {
		return nil
	}
	return []string{"--skip", strconv.Itoa(last)}
}

// expectImported fails unless each entry was written once.
func (b *bench) expectImported() {
	b.t.Helper()
	entries := map[int]bool{}
	for _, record := range b.Data.Records {
		entries[entryOf(record)] = true
	}
	if len(entries) != importSize || entries[0] || len(b.Data.Records) != importSize {
		b.t.Errorf("%d records, %d entries of the import", len(b.Data.Records), len(entries))
	}
}

func TestAWriteStillRunningIsWaitedFor(t *testing.T) {
	b := newCI(t)
	b.Fail(standin.Failure{Operation: "createRecords", Skip: 1, Running: 59 * time.Second})
	b.expect(exitDone, []string{"Waiting 5s", "CONFLICT"}, b.importing()...)
	b.expectImported()
}

// The first command was stopped; the second one gets the conflict on its very first try.
func TestAKeyGivenAgainWaitsForTheFormerCommand(t *testing.T) {
	b := newCI(t)
	command := b.importing()
	ctx, stop := context.WithCancel(context.Background())
	rest := b.world.Sleep
	b.world.Sleep = func(context.Context, time.Duration) error { stop(); return ctx.Err() }
	b.Fail(standin.Failure{Operation: "createRecords", Skip: 1, Running: 50 * time.Second})
	got := b.runIn(ctx, command...)
	key := advisedKey.FindStringSubmatch(got.err)
	if got.code != exitInterrupted || key == nil || !strings.Contains(got.err, "Entries 11 to 20: UNKNOWN") {
		t.Fatalf("%+v", got)
	}
	b.world.Sleep = rest
	b.expect(exitDone, []string{"CONFLICT"}, append(command, "--idempotency-key", key[1])...)
	b.expectImported()
}

func TestAConflictThatStaysIsUnknownAndItsAdviceWritesOnce(t *testing.T) {
	b := newCI(t)
	command := b.importing()
	b.Fail(standin.Failure{Operation: "createRecords", Skip: 1, Running: time.Hour})
	got := b.run(command...)
	if got.code != exitInvalid {
		t.Fatalf("%+v", got)
	}
	for _, words := range []string{"Entries 11 to 20: UNKNOWN", "Entries 21 to 35: not written", "different request"} {
		if !strings.Contains(got.err, words) {
			t.Errorf("does not say %q\n%s", words, got.err)
		}
	}
	if strings.Index(got.err, "different request") > strings.Index(got.err, "To go on") {
		t.Errorf("the likely cause does not come first\n%s", got.err)
	}
	b.Pass(time.Hour)
	b.expect(exitDone, nil, append(command, b.skipAdvised(got.err)...)...)
	b.expectImported()
}

func TestAKeyOfAnotherRequestIsExplainedAndItsAdviceWritesOnce(t *testing.T) {
	b := newCI(t)
	other := b.file(`{"fields":{"Nom":"Other"}}`)
	b.expect(exitDone, nil, "records", "create", "--table", "tbl_1", "--file", other, "--idempotency-key", "monday")
	command := b.importing()
	got := b.run(append(command, "--idempotency-key", "monday")...)
	if got.code == exitDone || !strings.Contains(got.err, "different request") {
		t.Fatalf("%+v", got)
	}
	b.Data.Records = nil
	b.expect(exitDone, nil, append(command, b.skipAdvised(got.err)...)...)
	b.expectImported()
}

// The person corrects the entry that was refused, an early one too, and keeps the key.
func TestACorrectedFileUnderTheSameKeyWritesOnce(t *testing.T) {
	b := newCI(t)
	command := append(b.importing(), "--idempotency-key", "monday")
	b.Fail(standin.Failure{Operation: "createRecords", Skip: 2, Status: 422, Code: "UNPROCESSABLE"})
	b.expect(exitInvalid, []string{"Entries 1 to 20: written", "Entries 21 to 35: not written"}, command...)
	corrected := strings.Replace(lines(importSize, `{"fields":{"Nom":"App %d"}}`), `"App 0"`, `"App 0","Utilisateurs":5`, 1)
	command[5] = b.file(corrected)
	got := b.expect(exitInvalid, []string{"Entries 1 to 35: UNKNOWN", "different request"}, command...)
	if strings.Contains(got.err, "not written") {
		t.Errorf("something is said not written\n%s", got.err)
	}
	var read written
	if json.Unmarshal([]byte(b.run(append(command, "--json")...).out), &read); *read.Failure != (failure{0, 35, 0, "monday"}) {
		t.Errorf("%+v", *read.Failure)
	}
	b.expect(exitDone, nil, append(command[:6:6], b.skipAdvised(got.err)...)...)
	b.expectImported()
}

// The API looks at the rights before it gives an earlier answer again.
func TestARefusalAboutRightsLeavesDoubt(t *testing.T) {
	for _, status := range []int{403, 404} {
		refused := standin.Failure{Operation: "createRecords", Status: status, Code: map[int]string{403: "FORBIDDEN", 404: "NOT_FOUND"}[status]}
		b := newCI(t)
		command := b.importing()
		keyed := append(command, "--idempotency-key", "monday")
		b.expect(exitDone, nil, keyed...)
		b.Fail(refused)
		got := b.run(keyed...)
		if !strings.Contains(got.err, "Entries 1 to 35: UNKNOWN") || strings.Contains(got.err, "Nothing was written") || b.skipAdvised(got.err) != nil {
			t.Errorf("%d under a key given: %s", status, got.err)
		}

		b = newCI(t)
		b.Fail(standin.Failure{Operation: "createRecords", IsAfter: true, Status: 500, Code: "INTERNAL_ERROR"}, refused)
		got = b.run(command...)
		if !strings.Contains(got.err, "Entries 1 to 10: UNKNOWN") || !strings.Contains(got.err, "Entries 11 to 35: not written") {
			t.Errorf("%d after a lost answer: %s", status, got.err)
		}
		b.expect(exitDone, nil, append(command, b.skipAdvised(got.err)...)...)
		b.expectImported()

		b = newCI(t)
		b.Fail(refused)
		b.expect(codeOfRefusal(&api.Refusal{Status: status}), []string{"Nothing was written"}, command...)
	}
}

// signedOutDuring is an import whose connection ends after a first bad moment of its second batch.
func (b *bench) signedOutDuring(moment standin.Failure, command []string) ended {
	b.t.Helper()
	if b.SignIn.Open() == 0 {
		b.run("login")
	}
	rest := b.world.Sleep
	b.world.Sleep = func(context.Context, time.Duration) error { b.SignIn.End(""); return nil }
	moment.Operation, moment.Skip = "createRecords", 1
	b.Fail(moment)
	got := b.expect(exitSignedOut, []string{"Entries 1 to 10: written", "komence login"}, command...)
	if advisedKey.MatchString(got.err) {
		b.t.Errorf("a key that protects nothing is advised\n%s", got.err)
	}
	b.world.Sleep = rest
	b.Recover()
	b.run("login")
	return got
}

func TestAfterALostSignInTheAdviceWritesOnce(t *testing.T) {
	limited := standin.Failure{Status: 429, Code: "RATE_LIMITED", RetryAfter: "2"}
	for name, c := range map[string]struct {
		moment standin.Failure
		given  []string
	}{
		"nothing unknown":      {limited, nil},
		"written in silence":   {standin.Failure{IsAfter: true, IsLost: true, IsLasting: true}, nil},
		"lost on the way":      {standin.Failure{IsLost: true, IsLasting: true}, nil},
		"still running":        {standin.Failure{Running: 50 * time.Second}, nil},
		"with a key of theirs": {limited, []string{"--idempotency-key", "monday"}},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t)
			command := b.importing()
			got := b.signedOutDuring(c.moment, append(command, c.given...))
			if skip := b.skipAdvised(got.err); skip != nil {
				b.expect(exitDone, nil, append(command, skip...)...)
			}
			b.expectImported()
		})
	}
}

// Under a key already used, this command got a clear refusal where an earlier one had written.
func TestAfterALostSignInAKeyOfTheirsLeavesTheRestToCheck(t *testing.T) {
	b := newBench(t)
	b.run("login")
	command := b.importing()
	keyed := append(command, "--idempotency-key", "monday")
	b.expect(exitDone, nil, keyed...)
	got := b.signedOutDuring(standin.Failure{Status: 429, Code: "RATE_LIMITED", RetryAfter: "2"}, keyed)
	if skip := b.skipAdvised(got.err); skip != nil {
		t.Errorf("%v is advised once everything is written\n%s", skip, got.err)
	}
	b.expectImported()
}

func TestAfterALostSignInTheResultHoldsNoKey(t *testing.T) {
	b := newBench(t)
	got := b.signedOutDuring(standin.Failure{IsLost: true, IsLasting: true}, append(b.importing(), "--json"))
	if strings.Contains(got.out, "idempotencyKey") || !strings.Contains(got.out, `"unknown": 10`) {
		t.Error(got.out)
	}
}
