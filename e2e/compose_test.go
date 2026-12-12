//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Compose ports: inside the container the node binds these ports; compose
// publishes each one only to the loopback address of the host (T-18, RAT-05).
const (
	composeP2PBase  = 26000
	composeHTTPBase = 27000
)

func docker(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("docker", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("docker %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

// AC-13: the image builds from the pinned golang image to a scratch image;
// compose starts 4 nodes; each GET /status from the host on 127.0.0.1 shows
// height >= 1 within 120 s; each published port has the form
// 127.0.0.1:<port>:<port>; each node has one named volume.
func TestComposeSmoke(t *testing.T) {
	r := root(t)

	// The Dockerfile: pinned golang builder (tag and digest), scratch runtime, static build.
	df, err := os.ReadFile(filepath.Join(r, "Dockerfile"))
	if err != nil {
		t.Fatal(err)
	}
	var froms []string
	for _, l := range strings.Split(string(df), "\n") {
		if strings.HasPrefix(l, "FROM ") {
			froms = append(froms, l)
		}
	}
	if len(froms) != 2 || !regexp.MustCompile(`^FROM golang:1\.\d+\.\d+@sha256:[0-9a-f]{64} AS `).MatchString(froms[0]) || froms[1] != "FROM scratch" {
		t.Fatalf("Dockerfile stages %q: want a pinned golang builder and a scratch runtime", froms)
	}
	if !strings.Contains(string(df), "CGO_ENABLED=0") {
		t.Fatal("Dockerfile: the build is not static (no CGO_ENABLED=0)")
	}

	// Keys and genesis for the compose network, in the ignored demo directory (C-04).
	keyDir := filepath.Join(r, ".demo", "compose")
	if err := os.RemoveAll(keyDir); err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	_, ctlBin := build(t, tmp)
	run(t, r, ctlBin, "keygen", "--n", fmt.Sprint(nodes), "--out", keyDir)
	t.Cleanup(func() { os.RemoveAll(keyDir) })
	gpath := filepath.Join(keyDir, "genesis.json")
	g := readGenesis(t, gpath)
	var addrs []string
	for i := range g.Validators {
		g.Validators[i].P2PAddr = fmt.Sprintf("node%d:%d", i, composeP2PBase+i) // service names resolve in the compose network
		g.Validators[i].HTTPAddr = fmt.Sprintf("node%d:%d", i, composeHTTPBase+i)
		addrs = append(addrs, fmt.Sprintf("127.0.0.1:%d", composeHTTPBase+i))
	}
	writeGenesis(t, gpath, g)

	// Docker Desktop (macOS) can need a moment before a new file is visible to a
	// bind mount ("bind source path does not exist"). Wait for each file that
	// compose mounts, with the same kind of mount, before compose starts.
	builder := strings.TrimSuffix(strings.TrimPrefix(froms[0], "FROM "), " AS build")
	for _, f := range []string{"genesis.json", "node0.key", "node1.key", "node2.key", "node3.key"} {
		src := filepath.Join(keyDir, f)
		waitFor(t, 60*time.Second, "Docker to see "+f, func() string {
			out, err := exec.Command("docker", "run", "--rm", "-v", src+":/f:ro", builder, "test", "-f", "/f").CombinedOutput()
			if err != nil {
				return strings.TrimSpace(string(out))
			}
			return ""
		})
	}

	project := fmt.Sprintf("consensus-smoke-%d", time.Now().UnixNano()%1_000_000)
	compose := func(args ...string) string {
		return docker(t, r, append([]string{"compose", "-p", project, "-f", "docker-compose.yml"}, args...)...)
	}
	t.Cleanup(func() { // logs on failure, then down -v (also on failure)
		if t.Failed() {
			cmd := exec.Command("docker", "compose", "-p", project, "-f", "docker-compose.yml", "logs", "--no-color", "--tail", "30")
			cmd.Dir = r
			out, _ := cmd.CombinedOutput()
			t.Logf("compose logs:\n%s", out)
		}
		cmd := exec.Command("docker", "compose", "-p", project, "-f", "docker-compose.yml", "down", "-v", "--remove-orphans")
		cmd.Dir = r
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("docker compose down -v: %v\n%s", err, out)
		}
	})

	// The resolved configuration: published ports and volumes.
	var cfg struct {
		Services map[string]struct {
			Command []string `json:"command"`
			Ports   []struct {
				HostIP    string `json:"host_ip"`
				Published string `json:"published"`
				Target    int    `json:"target"`
			} `json:"ports"`
			Volumes []struct {
				Type   string `json:"type"`
				Source string `json:"source"`
				Target string `json:"target"`
			} `json:"volumes"`
		} `json:"services"`
	}
	if err := json.Unmarshal([]byte(compose("config", "--format", "json")), &cfg); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Services) != nodes {
		t.Fatalf("%d services, want %d", len(cfg.Services), nodes)
	}
	seen := map[string]string{}
	for name, s := range cfg.Services {
		if len(s.Ports) != 1 || s.Ports[0].HostIP != "127.0.0.1" || s.Ports[0].Published != fmt.Sprint(s.Ports[0].Target) {
			t.Errorf("%s: ports %+v, want one port of the form 127.0.0.1:<port>:<port>", name, s.Ports)
		}
		if len(s.Volumes) != 1 || s.Volumes[0].Type != "volume" || s.Volumes[0].Source == "" {
			t.Errorf("%s: volumes %+v, want exactly one named volume", name, s.Volumes)
			continue
		}
		if other, dup := seen[s.Volumes[0].Source]; dup {
			t.Errorf("%s and %s share the volume %s", name, other, s.Volumes[0].Source)
		}
		seen[s.Volumes[0].Source] = name
		// wal-signguard AC-13 (c): the named volume is the data directory of the node (A-02).
		if s.Volumes[0].Target != "/data" {
			t.Errorf("%s: the volume is mounted at %q, want /data", name, s.Volumes[0].Target)
		}
		hasData := false
		for k, a := range s.Command {
			hasData = hasData || (a == "-data" && k+1 < len(s.Command) && s.Command[k+1] == "/data")
		}
		if !hasData {
			t.Errorf("%s: command %q has no `-data /data`", name, s.Command)
		}
	}

	compose("build")
	// AC-13 (c): no volume of an earlier run stays, so each node starts with an empty data directory.
	compose("down", "-v", "--remove-orphans")
	compose("up", "-d")
	waitFor(t, 120*time.Second, "height >= 1 on every node", allHeightAtLeast(addrs, 1))
}
