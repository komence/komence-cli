package cli

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/komence/komence-cli/internal/keychain"
	"github.com/komence/komence-cli/internal/signin"
	"github.com/komence/komence-cli/internal/standin"
)

// memory is a keychain that ends with the test.
type memory map[string][]byte

func (m memory) Get(place string) ([]byte, error) {
	if secret, ok := m[place]; ok {
		return secret, nil
	}
	return nil, keychain.ErrNone
}
func (m memory) Set(place string, secret []byte) error { m[place] = secret; return nil }
func (m memory) Delete(place string) error             { delete(m, place); return nil }
func (memory) Name() string                            { return "the test keychain" }

// bench is a computer with the CLI on it, in front of a stand-in of Komence.
type bench struct {
	*standin.Server
	t     *testing.T
	world World
	env   map[string]string
	kept  memory
	waits []time.Duration
}

func newBench(t *testing.T) *bench {
	b := &bench{Server: standin.New(t), t: t, kept: memory{}, env: map[string]string{"KOMENCE_CONFIG_DIR": t.TempDir()}}
	b.env["KOMENCE_API_URL"] = b.Address()
	b.world = World{
		In: strings.NewReader(""), Getenv: func(name string) string { return b.env[name] }, Keychain: b.kept,
		Browser:        signin.Browser{Open: visit, Patience: 5 * time.Second},
		RequestTimeout: 10 * time.Second,
		Sleep: func(_ context.Context, wait time.Duration) error {
			b.waits = append(b.waits, wait)
			b.Pass(wait)
			return nil
		},
	}
	return b
}

// newCI is a bench with a personal token, for everything but the sign-in.
func newCI(t *testing.T) *bench {
	b := newBench(t)
	b.env["KOMENCE_TOKEN"] = b.SignIn.PersonalKey
	return b
}

// visit is a browser: it goes where the consent page sends it.
func visit(address string) error {
	go func() {
		if answer, err := http.Get(address); err == nil {
			answer.Body.Close()
		}
	}()
	return nil
}

type ended struct {
	out, err string
	code     int
}

func (b *bench) run(args ...string) ended { return b.runIn(context.Background(), args...) }

func (b *bench) runIn(ctx context.Context, args ...string) ended {
	var out, problems bytes.Buffer
	world := b.world
	world.Args, world.Out, world.Err = args, &out, &problems
	code := Run(ctx, world)
	return ended{out.String(), problems.String(), code}
}

// expect runs a command, and fails unless it ends with this code and says these words.
func (b *bench) expect(code int, words []string, args ...string) ended {
	b.t.Helper()
	got := b.run(args...)
	if got.code != code {
		b.t.Errorf("komence %s: code %d, %d expected\n%s%s", strings.Join(args, " "), got.code, code, got.out, got.err)
	}
	for _, word := range words {
		if !strings.Contains(got.out+got.err, word) {
			b.t.Errorf("komence %s does not say %q\n%s%s", strings.Join(args, " "), word, got.out, got.err)
		}
	}
	for _, connection := range b.SignIn.Connections {
		if strings.Contains(got.out+got.err, connection.Access) || strings.Contains(got.out+got.err, connection.Refresh) {
			b.t.Errorf("komence %s prints an access", strings.Join(args, " "))
		}
	}
	return got
}

// file writes a file of the person.
func (b *bench) file(content string) string {
	path := b.t.TempDir() + "/input"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		b.t.Fatal(err)
	}
	return path
}

func (b *bench) typing(text string) {
	b.world.IsTerminal = true
	b.world.In = strings.NewReader(text)
}

// person types a line when told to, and keeps the terminal open.
type person struct {
	*io.PipeReader
	hand *io.PipeWriter
}

func (b *bench) sitting() person {
	reader, writer := io.Pipe()
	b.world.IsTerminal, b.world.In = true, reader
	b.t.Cleanup(func() { writer.Close() })
	return person{reader, writer}
}

func (p person) types(line string) { io.WriteString(p.hand, line+"\n") }
