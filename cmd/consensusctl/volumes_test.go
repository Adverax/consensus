package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/runtime"
)

func execOut(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func mkVolumes(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for i := 0; i < 4; i++ {
		if err := os.Mkdir(filepath.Join(root, fmt.Sprint(i)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// demo A-04: --volumes writes the same genesis with service addresses and only the
// own key (mode 0600) into each directory; the 4 keys differ.
func TestKeygenVolumes(t *testing.T) {
	root := mkVolumes(t)
	if code, _, msg := execOut("keygen", "--n", "4", "--out", root, "--volumes", "--host-prefix", "node"); code != 0 {
		t.Fatalf("exit %d: %s", code, msg)
	}
	var gen0 []byte
	seen := map[string]bool{}
	for i := 0; i < 4; i++ {
		d := filepath.Join(root, fmt.Sprint(i))
		ents, _ := os.ReadDir(d)
		if len(ents) != 2 {
			t.Errorf("directory %d has %d entries, want genesis.json and node.key", i, len(ents))
		}
		fi, err := os.Stat(filepath.Join(d, "node.key"))
		if err != nil || fi.Mode().Perm() != 0o600 {
			t.Errorf("node.key of %d: %v %v, want mode 0600", i, fi, err)
		}
		key, _ := os.ReadFile(filepath.Join(d, "node.key"))
		if seen[string(key)] {
			t.Errorf("key %d repeats", i)
		}
		seen[string(key)] = true
		g, err := os.ReadFile(filepath.Join(d, "genesis.json"))
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			gen0 = g
		} else if !bytes.Equal(g, gen0) {
			t.Errorf("genesis %d differs from genesis 0", i)
		}
		if _, err := runtime.LoadKey(filepath.Join(d, "node.key")); err != nil {
			t.Errorf("key %d: %v", i, err)
		}
	}
	g, err := runtime.LoadGenesis(filepath.Join(root, "0", "genesis.json"))
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range g.Validators {
		if v.P2PAddr != fmt.Sprintf("node%d:%d", i, 26000+i) || v.HTTPAddr != fmt.Sprintf("node%d:%d", i, 27000+i) {
			t.Errorf("validator %d addresses %s %s", i, v.P2PAddr, v.HTTPAddr)
		}
	}
}

// Rerun rule: a complete set is kept (exit 0, nothing written, the last line says so);
// a partial set writes nothing and fails with a line that names the missing file.
func TestKeygenVolumesRerun(t *testing.T) {
	root := mkVolumes(t)
	args := []string{"keygen", "--n", "4", "--out", root, "--volumes", "--host-prefix", "node"}
	if code, _, msg := execOut(args...); code != 0 {
		t.Fatalf("first run: exit %d: %s", code, msg)
	}
	snapshot := func() string {
		var b strings.Builder
		for i := 0; i < 4; i++ {
			for _, f := range []string{"genesis.json", "node.key"} {
				data, _ := os.ReadFile(filepath.Join(root, fmt.Sprint(i), f))
				b.WriteString(string(data))
			}
		}
		return b.String()
	}
	before := snapshot()
	code, out, msg := execOut(args...)
	if code != 0 || !strings.HasSuffix(strings.TrimSpace(out), "wrote nothing") || msg != "" {
		t.Errorf("second run: exit %d, stdout %q, stderr %q", code, out, msg)
	}
	if snapshot() != before {
		t.Error("the second run changed a file")
	}

	missing := filepath.Join(root, "2", "node.key")
	if err := os.Remove(missing); err != nil {
		t.Fatal(err)
	}
	before = snapshot()
	code, out, msg = execOut(args...)
	if code != 1 || out != "" || strings.Count(strings.TrimSpace(msg), "\n") != 0 || !strings.Contains(msg, missing) {
		t.Errorf("partial set: exit %d, stdout %q, stderr %q", code, out, msg)
	}
	if snapshot() != before {
		t.Error("the partial-set run changed a file")
	}
	if _, err := os.Stat(missing); err == nil {
		t.Error("the partial-set run wrote the missing file")
	}
}
