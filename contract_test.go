package komence_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/komence/komence-cli/contract"
	"github.com/komence/komence-cli/internal/generate"
	"github.com/komence/komence-cli/internal/openapi"
)

func TestTheContractIsThePinnedOne(t *testing.T) {
	pin, err := contract.ReadPin()
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(contract.Document)
	if found := hex.EncodeToString(sum[:]); found != pin.SHA256 {
		t.Errorf("contract/openapi.yaml was changed: %s, pinned %s. Run `go run ./tools/pin <tag>`", found, pin.SHA256)
	}
	read, err := openapi.Load(contract.Document)
	if err != nil {
		t.Fatal(err)
	}
	if read.Version != pin.Version {
		t.Errorf("the contract says %s, the pin %s", read.Version, pin.Version)
	}
}

func TestTheClientIsTheOneOfTheContract(t *testing.T) {
	read, err := openapi.Load(contract.Document)
	if err != nil {
		t.Fatal(err)
	}
	files, err := generate.Files(read)
	if err != nil {
		t.Fatal(err)
	}
	for name, expected := range files {
		found, err := os.ReadFile(filepath.Join("internal", "api", name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(found, expected) {
			t.Errorf("internal/api/%s differs from the contract: run `go run ./tools/generate`", name)
		}
	}
}
