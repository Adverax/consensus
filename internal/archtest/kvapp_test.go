package archtest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// AC-14 of task kv-app (R-09): the sim, the runtime and the commands do not
// reference the stub application.
func TestKVApp_NoStubInProductWiring(t *testing.T) {
	root := moduleRoot(t)
	stub := regexp.MustCompile(`\bStub\b`)
	files := 0
	for _, dir := range []string{"internal/sim", "internal/runtime", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
				return err
			}
			src, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			files++
			if stub.Match(src) {
				t.Errorf("%s refers to the stub application", p)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if files < 10 {
		t.Fatalf("vacuous search: %d files", files)
	}
}
