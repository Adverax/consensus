package node_test

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/sim"
	"github.com/adverax/consensus/internal/types"
)

// TestWS_AC15b_NodeLogsHaveNoKeyMaterial (R-09, T-17): the node-level logs of a
// start, a restart with intents, a guard refusal, a fail-stop and a start
// refusal, written by the JSON handler, hold no key seed and no private key in
// hex or base64 form. The runtime-level part is in internal/runtime.
func TestWS_AC15b_NodeLogsHaveNoKeyMaterial(t *testing.T) {
	var buf bytes.Buffer
	jh := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})

	d := newDisk()
	r := newRig(t, d, opts{self: 1, double: true, extra: jh})
	r.start() // start
	accepted(t, r, "prevote x", sendVote(types.KindPrevote, 1, 0, tagVal(1)))
	refused(t, r, d, "prevote y", sendVote(types.KindPrevote, 1, 0, tagVal(2))) // guard refusal (Error line)

	// A restart with one loaded intent.
	d.ProcessCrash()
	r2 := newRig(t, d, opts{self: 1, double: true, extra: jh})
	r2.start()

	// A fail-stop: a fault on the write of the next intent.
	d.Inject(sim.Fault{Op: sim.OpWrite, Path: "wal/1.wal.tmp", Mode: sim.NoEffect})
	if err := r2.fire(sendVote(types.KindPrecommit, 1, 0, tagVal(1))); !errors.Is(err, node.ErrStopped) {
		t.Fatalf("fail-stop: %v, want ErrStopped", err)
	}

	// A start refusal: a segment above B+1.
	d2 := newDisk()
	persist(t, d2, intentOf(t, types.KindPrevote, 2, 0, tagVal(1)))
	refusesStart(t, d2, true)
	r3 := newRig(t, d2, opts{self: 1, extra: jh})
	if err := r3.n.Start(); !errors.Is(err, node.ErrStopped) {
		t.Fatalf("start refusal: %v", err)
	}

	text := buf.String()
	for _, ev := range []string{"restart_done", "intent_refused", "node_stopped", "start_refused"} {
		if !strings.Contains(text, `"event":"`+ev+`"`) {
			t.Errorf("the log has no %s line; the scan would miss it:\n%s", ev, text)
		}
	}
	k := key(1)
	for what, secret := range map[string][]byte{"seed": k.Seed(), "private key": k} {
		for form, needle := range map[string]string{
			"hex":           hex.EncodeToString(secret),
			"base64":        base64.StdEncoding.EncodeToString(secret),
			"base64-raw":    base64.RawStdEncoding.EncodeToString(secret),
			"base64-url":    base64.URLEncoding.EncodeToString(secret),
			"base64-rawurl": base64.RawURLEncoding.EncodeToString(secret),
			"raw bytes":     string(secret),
		} {
			if strings.Contains(text, needle) {
				t.Errorf("the log contains the %s in %s form", what, form)
			}
		}
	}
}
