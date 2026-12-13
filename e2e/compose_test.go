//go:build e2e

package e2e

import (
	"archive/tar"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// Compose HTTP ports: inside the container the node binds this port; compose
// publishes it only to the loopback address of the host (T-18, RAT-05).
const composeHTTPBase = 27000

func docker(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := dockerTry(dir, args...)
	if err != nil {
		t.Fatalf("docker %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return out
}

// dockerTry runs docker and gives the combined output and the error (no failure of the test).
func dockerTry(dir string, args ...string) (string, error) {
	cmd := exec.Command("docker", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// composeLogLines returns the JSON log lines of `docker compose logs` output of the services,
// with the compose prefix ("node0-1  | ") removed, as a map per service name.
func composeLogLines(logs string) map[string][]string {
	m := map[string][]string{}
	re := regexp.MustCompile(`^([a-z0-9]+)-\d+\s*\| (.*)$`)
	for _, l := range strings.Split(logs, "\n") {
		if g := re.FindStringSubmatch(l); g != nil {
			m[g[1]] = append(m[g[1]], g[2])
		}
	}
	return m
}

// tarNames returns the file names of the file system of an image (`docker create` and `docker export`).
func tarNames(t *testing.T, image string) []string {
	t.Helper()
	id := strings.TrimSpace(docker(t, "", "create", image))
	defer exec.Command("docker", "rm", id).Run()
	cmd := exec.Command("docker", "export", id)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var names []string
	tr := tar.NewReader(pipe)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("docker export %s: %v", image, err)
		}
		names = append(names, strings.TrimPrefix(h.Name, "/"))
	}
	io.Copy(io.Discard, pipe)
	if err := cmd.Wait(); err != nil {
		t.Fatalf("docker export %s: %v", image, err)
	}
	return names
}

type volumeState struct {
	entries  []string // the entries of the volume root (`ls -A /v`), sorted
	mode     string
	sha      map[string]string // file name -> sha256
	keyFiles []string          // `find /v -name '*.key'`, recursive
}

// inspectVolume reads a volume with the pinned builder image (a read-only mount).
func inspectVolume(t *testing.T, builder, volume string) volumeState {
	t.Helper()
	out := docker(t, "", "run", "--rm", "-v", volume+":/v:ro", builder, "sh", "-c",
		"ls -A /v; echo MODE; stat -c %a /v/node.key; echo SHA; sha256sum /v/genesis.json /v/node.key; echo KEYS; find /v -name '*.key'")
	st := volumeState{sha: map[string]string{}}
	section := 0
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		switch {
		case l == "MODE":
			section = 1
		case l == "SHA":
			section = 2
		case l == "KEYS":
			section = 3
		case section == 3:
			st.keyFiles = append(st.keyFiles, l)
		case section == 0:
			st.entries = append(st.entries, l)
		case section == 1:
			st.mode = l
		default:
			if f := strings.Fields(l); len(f) == 2 {
				st.sha[filepath.Base(f[1])] = f[0]
			}
		}
	}
	return st
}

type composeService struct {
	Image       string   `json:"image"`
	Entrypoint  []string `json:"entrypoint"`
	Command     []string `json:"command"`
	ReadOnly    bool     `json:"read_only"`
	SecurityOpt []string `json:"security_opt"`
	Ports       []struct {
		HostIP    string `json:"host_ip"`
		Published string `json:"published"`
		Target    int    `json:"target"`
	} `json:"ports"`
	Volumes []struct {
		Type   string `json:"type"`
		Source string `json:"source"`
		Target string `json:"target"`
	} `json:"volumes"`
	Configs []json.RawMessage `json:"configs"`
	Secrets []json.RawMessage `json:"secrets"`
}

// TestComposeSmoke (demo AC-07): the compose form needs only Docker. It runs only docker and
// docker compose commands: no Go program runs on the host for the compose run.
func TestComposeSmoke(t *testing.T) {
	r := root(t)

	// (a) The Dockerfile: a pinned builder (tag and digest), each runtime stage FROM scratch, static build.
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
	if len(froms) < 2 || !regexp.MustCompile(`^FROM golang:1\.\d+\.\d+@sha256:[0-9a-f]{64} AS `).MatchString(froms[0]) {
		t.Fatalf("Dockerfile stages %q: want a pinned golang builder first", froms)
	}
	for _, f := range froms[1:] {
		if !regexp.MustCompile(`^FROM scratch( AS \w+)?$`).MatchString(f) {
			t.Errorf("Dockerfile runtime stage %q, want FROM scratch", f)
		}
	}
	if !strings.Contains(string(df), "CGO_ENABLED=0") {
		t.Error("Dockerfile: the build is not static (no CGO_ENABLED=0)")
	}
	builder := strings.TrimSuffix(strings.TrimPrefix(froms[0], "FROM "), " AS build")

	// (i) The compose file has no host file that Go makes.
	cf, err := os.ReadFile(filepath.Join(r, "docker-compose.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cf), ".demo") {
		t.Error("(i) docker-compose.yml refers to .demo")
	}
	for _, l := range strings.Split(string(cf), "\n") {
		if strings.HasPrefix(l, "configs:") || strings.HasPrefix(l, "secrets:") {
			t.Errorf("(i) docker-compose.yml has a top-level %q (host files)", l)
		}
	}
	if err := os.RemoveAll(filepath.Join(r, ".demo", "compose")); err != nil { // no stale host files
		t.Fatal(err)
	}

	project := fmt.Sprintf("consensus-smoke-%d", time.Now().UnixNano()%1_000_000)
	compose := func(args ...string) string {
		return docker(t, r, append([]string{"compose", "-p", project, "-f", "docker-compose.yml"}, args...)...)
	}
	composeTry := func(args ...string) (string, error) {
		return dockerTry(r, append([]string{"compose", "-p", project, "-f", "docker-compose.yml"}, args...)...)
	}
	downed := false
	t.Cleanup(func() { // logs on failure, then down -v (also on failure)
		if downed {
			return
		}
		if t.Failed() {
			out, _ := composeTry("logs", "--no-color", "--tail", "30")
			t.Logf("compose logs:\n%s", out)
		}
		if out, err := composeTry("down", "-v", "--remove-orphans"); err != nil {
			t.Errorf("docker compose down -v: %v\n%s", err, out)
		}
	})
	compose("down", "-v", "--remove-orphans") // an older run of the project

	// Start: only docker compose; the key service makes the keys and the genesis inside Docker.
	tUp := time.Now()
	compose("up", "-d", "--build")
	t.Logf("docker compose up -d --build took %v", time.Since(tUp).Round(time.Second))

	// (d) The resolved configuration.
	var cfg struct {
		Services map[string]composeService `json:"services"`
	}
	if err := json.Unmarshal([]byte(compose("config", "--format", "json")), &cfg); err != nil {
		t.Fatal(err)
	}
	validators := []string{"node0", "node1", "node2", "node3"}
	if len(cfg.Services) != 5 {
		t.Errorf("%d services, want the key service and 4 validators", len(cfg.Services))
	}
	keysSvc, ok := cfg.Services["keys"]
	if !ok {
		t.Fatal("no key service `keys`")
	}
	if len(keysSvc.Ports) != 0 {
		t.Errorf("(d) the key service publishes ports: %+v", keysSvc.Ports)
	}
	shared := map[string]string{}
	for name, s := range cfg.Services {
		if !s.ReadOnly || !slices.Contains(s.SecurityOpt, "no-new-privileges:true") {
			t.Errorf("(d) %s: read_only %v, security_opt %v, want read_only and no-new-privileges:true", name, s.ReadOnly, s.SecurityOpt)
		}
		if slices.Contains(s.Command, "-block-interval") || slices.Contains(s.Entrypoint, "-block-interval") {
			t.Errorf("(d) %s: the command has -block-interval (C-02)", name)
		}
		if len(s.Configs) != 0 || len(s.Secrets) != 0 {
			t.Errorf("(i) %s uses a compose config or secret (a host file)", name)
		}
		for _, v := range s.Volumes {
			if v.Type != "volume" {
				t.Errorf("(i) %s: mount of type %s (%s), want only named volumes", name, v.Type, v.Source)
			}
		}
	}
	for i, name := range validators {
		s := cfg.Services[name]
		if len(s.Ports) != 1 || s.Ports[0].HostIP != "127.0.0.1" || s.Ports[0].Published != fmt.Sprint(s.Ports[0].Target) || s.Ports[0].Target != composeHTTPBase+i {
			t.Errorf("(d) %s: ports %+v, want one HTTP port of the form 127.0.0.1:%d:%d", name, s.Ports, composeHTTPBase+i, composeHTTPBase+i)
		}
		if len(s.Volumes) != 1 || s.Volumes[0].Type != "volume" || s.Volumes[0].Source == "" || s.Volumes[0].Target != "/data" {
			t.Errorf("(d) %s: volumes %+v, want exactly one named volume mounted at /data", name, s.Volumes)
			continue
		}
		if other, dup := shared[s.Volumes[0].Source]; dup {
			t.Errorf("(d) %s and %s share the volume %s", name, other, s.Volumes[0].Source)
		}
		shared[s.Volumes[0].Source] = name
		hasData := false
		for k, a := range s.Command {
			hasData = hasData || (a == "-data" && k+1 < len(s.Command) && s.Command[k+1] == "/data")
		}
		if !hasData {
			t.Errorf("(d) %s: command %q has no `-data /data`", name, s.Command)
		}
	}
	if len(keysSvc.Volumes) != nodes {
		t.Errorf("(d) the key service mounts %d volumes, want %d", len(keysSvc.Volumes), nodes)
	}
	honestImage, byzImage := cfg.Services["node0"].Image, cfg.Services["node3"].Image
	for _, n := range []string{"node1", "node2", "keys"} {
		if cfg.Services[n].Image != honestImage {
			t.Errorf("(d) %s uses the image %s, want the honest image %s", n, cfg.Services[n].Image, honestImage)
		}
	}
	if honestImage == "" || byzImage == "" || honestImage == byzImage {
		t.Fatalf("(d) the honest image %q and the Byzantine image %q must be two images", honestImage, byzImage)
	}
	for _, c := range []struct{ image, entry, absent, present string }{
		{honestImage, "/node", "byznode", "node"},
		{byzImage, "/byznode", "node", "byznode"},
	} {
		out := strings.TrimSpace(docker(t, "", "image", "inspect", "--format", "{{json .Config.Entrypoint}}", c.image))
		if out != fmt.Sprintf(`["%s"]`, c.entry) {
			t.Errorf("(d) image %s entrypoint %s, want [%q]", c.image, out, c.entry)
		}
		names := tarNames(t, c.image)
		if slices.Contains(names, c.absent) {
			t.Errorf("(d) image %s has the file %s", c.image, c.absent)
		}
		if !slices.Contains(names, c.present) {
			t.Errorf("(d) image %s has no file %s: %v", c.image, c.present, names)
		}
	}
	if !slices.Contains(tarNames(t, honestImage), "consensusctl") {
		t.Error("(d) the honest image has no consensusctl")
	}

	// (b) Progress of the honest validators.
	addrs := []string{"127.0.0.1:27000", "127.0.0.1:27001", "127.0.0.1:27002"}
	waitFor(t, 120*time.Second, "(b) height >= 1 on each honest node", allHeightAtLeast(addrs, 1))
	first := map[string]uint64{}
	for _, a := range addrs {
		st, err := getStatus(a)
		if err != nil {
			t.Fatal(err)
		}
		first[a] = st.Height
	}
	time.Sleep(60 * time.Second)
	for _, a := range addrs {
		st, err := getStatus(a)
		if err != nil {
			t.Fatal(err)
		}
		if st.Height < first[a]+5 {
			t.Errorf("(b) %s: height %d after 60 s, was %d (want +5)", a, st.Height, first[a])
		}
	}

	t.Logf("(b) honest heights: first %v", first)

	// (c) Detection of validator 3 and the start line of validator 3.
	var logs string
	waitFor(t, 120*time.Second, "(c) an equivocation_detected line for validator 3 in an honest service log, and the byzantine_start line", func() string {
		logs = compose("logs", "--no-color")
		m := composeLogLines(logs)
		found := false
		for _, n := range []string{"node0", "node1", "node2"} {
			tmp := filepath.Join(t.TempDir(), n+".log")
			os.WriteFile(tmp, []byte(strings.Join(m[n], "\n")+"\n"), 0o600)
			for _, v := range equivocations(tmp) {
				if v != nodes-1 {
					t.Errorf("(c) %s has an equivocation_detected line for validator %d", n, v)
				}
				found = found || v == nodes-1
			}
		}
		tmp := filepath.Join(t.TempDir(), "node3.log")
		os.WriteFile(tmp, []byte(strings.Join(m["node3"], "\n")+"\n"), 0o600)
		if !found {
			return "no equivocation_detected line yet"
		}
		if !hasEvent(tmp, "byzantine_start", "behavior", "double-vote") {
			return "no byzantine_start line in the node3 log"
		}
		return ""
	})

	// (e) The volumes: genesis.json and node.key (mode 0600), no other key file, 4 different keys.
	vols := make([]volumeState, nodes)
	keySeen := map[string]int{}
	for i := range vols {
		vols[i] = inspectVolume(t, builder, fmt.Sprintf("%s_data%d", project, i))
		// The exact entry set: the genesis, the key, and the data entries that the node makes.
		slices.Sort(vols[i].entries)
		if want := []string{"blocks", "genesis.json", "node.key", "wal"}; !slices.Equal(vols[i].entries, want) {
			t.Errorf("(e) volume %d: entries %v, want exactly %v", i, vols[i].entries, want)
		}
		slices.Sort(vols[i].keyFiles)
		if want := []string{"/v/node.key"}; !slices.Equal(vols[i].keyFiles, want) {
			t.Errorf("(e) volume %d: key files %v, want exactly %v", i, vols[i].keyFiles, want)
		}
		if vols[i].mode != "600" {
			t.Errorf("(e) volume %d: node.key mode %s, want 600", i, vols[i].mode)
		}
		if vols[i].sha["genesis.json"] == "" || vols[i].sha["node.key"] == "" {
			t.Errorf("(e) volume %d: missing genesis.json or node.key: %v", i, vols[i].sha)
		}
		if j, dup := keySeen[vols[i].sha["node.key"]]; dup {
			t.Errorf("(e) volumes %d and %d have the same node.key", j, i)
		}
		keySeen[vols[i].sha["node.key"]] = i
		if vols[i].sha["genesis.json"] != vols[0].sha["genesis.json"] {
			t.Errorf("(e) volume %d has another genesis.json than volume 0", i)
		}
	}

	// (f) No key seed in the logs of all services: the count is printed, never the seed.
	logDir := filepath.Join(r, ".demo", "compose-logs-"+project)
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(logDir) })
	all := compose("logs", "--no-color")
	if err := os.WriteFile(filepath.Join(logDir, "logs.txt"), []byte(all), 0o600); err != nil {
		t.Fatal(err)
	}
	// Docker Desktop (macOS) can need a moment before a new file is visible to a bind mount
	// ("bind source path does not exist"): wait for the file, with the same kind of mount.
	waitFor(t, 60*time.Second, "Docker to see the saved compose logs", func() string {
		out, err := exec.Command("docker", "run", "--rm", "-v", logDir+":/l:ro", builder, "test", "-f", "/l/logs.txt").CombinedOutput()
		if err != nil {
			return strings.TrimSpace(string(out))
		}
		return ""
	})
	for i := 0; i < nodes; i++ {
		out := strings.TrimSpace(docker(t, "", "run", "--rm", "-v", fmt.Sprintf("%s_data%d:/v:ro", project, i), "-v", logDir+":/l:ro", builder,
			"sh", "-c", "grep -c -F -f /v/node.key /l/logs.txt || true"))
		if out != "0" {
			t.Errorf("(f) the seed of key %d appears in the compose logs: count %q", i, out)
		}
	}

	// (g) stop and up -d again: same keys and genesis; the chain continues.
	before := map[string]uint64{}
	for _, a := range addrs {
		st, err := getStatus(a)
		if err != nil {
			t.Fatal(err)
		}
		before[a] = st.Height
	}
	compose("stop")
	compose("up", "-d")
	keysLog := composeLogLines(compose("logs", "--no-color", "keys"))["keys"]
	if len(keysLog) == 0 || !strings.HasSuffix(keysLog[len(keysLog)-1], "wrote nothing") {
		t.Errorf("(g) the last line of the key service log is %q, want a line that says it wrote nothing", keysLog)
	}
	if len(keysLog) > 0 {
		t.Logf("(g) last key service line: %s", keysLog[len(keysLog)-1])
	}
	for i := range vols {
		again := inspectVolume(t, builder, fmt.Sprintf("%s_data%d", project, i))
		if again.sha["genesis.json"] != vols[i].sha["genesis.json"] || again.sha["node.key"] != vols[i].sha["node.key"] {
			t.Errorf("(g) volume %d: genesis.json or node.key changed after stop and up", i)
		}
	}
	waitFor(t, 120*time.Second, "(g) each honest height >= its height before stop + 1", func() string {
		for _, a := range addrs {
			st, err := getStatus(a)
			if err != nil {
				return err.Error()
			}
			if st.Height < before[a]+1 {
				return fmt.Sprintf("%s: height %d, before the stop %d", a, st.Height, before[a])
			}
		}
		return ""
	})

	// (j) Partial set: validator 2 lost its key. The key service writes nothing and fails; no validator starts.
	compose("stop")
	docker(t, "", "run", "--rm", "-v", project+"_data2:/v", builder, "rm", "/v/node.key")
	snap := func() map[string]string {
		m := map[string]string{}
		for i := 0; i < nodes; i++ {
			out := docker(t, "", "run", "--rm", "-v", fmt.Sprintf("%s_data%d:/v:ro", project, i), builder, "sh", "-c",
				"sha256sum /v/genesis.json; if [ -e /v/node.key ]; then sha256sum /v/node.key; else echo absent /v/node.key; fi")
			m[fmt.Sprint(i)] = out
		}
		return m
	}
	beforeJ := snap()
	// StartedAt of each validator container before the partial-set start: it must not change.
	startedAt := func() map[string]string {
		m := map[string]string{}
		for _, n := range validators {
			id := strings.TrimSpace(compose("ps", "-a", "-q", n))
			if id == "" {
				t.Fatalf("(j) no container of the service %s", n)
			}
			m[n] = strings.TrimSpace(docker(t, "", "inspect", "--format", "{{.State.StartedAt}}", id))
		}
		return m
	}
	startedBefore := startedAt()
	linesBefore := len(composeLogLines(compose("logs", "--no-color", "keys"))["keys"])
	if out, err := composeTry("up", "-d"); err == nil {
		t.Errorf("(j) docker compose up -d succeeded with a partial set of key files:\n%s", out)
	}
	keysAfter := composeLogLines(compose("logs", "--no-color", "keys"))["keys"]
	if len(keysAfter) != linesBefore+1 || !strings.Contains(keysAfter[len(keysAfter)-1], "/vol/2/node.key") {
		t.Errorf("(j) the key service log has new lines %q, want one error line that names /vol/2/node.key", keysAfter[min(linesBefore, len(keysAfter)):])
	}
	t.Logf("(j) new key service lines: %q", keysAfter[min(linesBefore, len(keysAfter)):])
	if id := strings.TrimSpace(compose("ps", "-a", "-q", "keys")); id == "" {
		t.Error("(j) no key service container")
	} else if code := strings.TrimSpace(docker(t, "", "inspect", "--format", "{{.State.ExitCode}}", id)); code == "0" || code == "" {
		t.Errorf("(j) the key service exit code is %q, want non-zero", code)
	}
	if running := strings.TrimSpace(compose("ps", "--status", "running", "-q")); running != "" {
		t.Errorf("(j) containers run after the failed start: %s", running)
	}
	for n, s := range startedAt() {
		if s != startedBefore[n] {
			t.Errorf("(j) validator %s started in the partial-set run: StartedAt %s, was %s", n, s, startedBefore[n])
		}
	}
	afterJ := snap()
	for k, v := range beforeJ {
		if afterJ[k] != v {
			t.Errorf("(j) volume %s changed:\nbefore %safter %s", k, v, afterJ[k])
		}
	}

	// (h) down -v removes all volumes of the project.
	compose("down", "-v", "--remove-orphans")
	downed = true
	if left := strings.TrimSpace(docker(t, "", "volume", "ls", "-q", "--filter", "label=com.docker.compose.project="+project)); left != "" {
		t.Errorf("(h) volumes remain after down -v: %s", left)
	}
}
