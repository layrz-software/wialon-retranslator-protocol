package wialonretr

import (
	"encoding/hex"
	"io/fs"
	"os"
	"strings"
	"testing"
)

// fixture loads testdata/<name>.hex as raw frame bytes.
func fixture(t testing.TB, name string) []byte {
	t.Helper()
	raw, err := fs.ReadFile(os.DirFS("testdata"), name+".hex")
	if err != nil {
		t.Fatal(err)
	}
	b, err := hex.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}
	return b
}

// fixtureNames lists every sample frame in testdata, shared by decode and round-trip tests.
var fixtureNames = []string{"spec_example", "sample_basic", "sample_many_params", "sample_avl_inputs", "image_block"}
