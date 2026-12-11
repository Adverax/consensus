package consensus

import (
	"testing"
	"time"

	"github.com/adverax/consensus/internal/types"
)

// AC-14: three cores (validators 0-2 of n = 4) in one test loop, validator 3
// silent. The loop gives each send to all three cores (the sender too, as the
// node does), gives each Decide the next StartHeight, and fires the scheduled
// timeouts in the order of a virtual time when no message waits. No network,
// no real timers.
func TestL57to67_AC14_SilentValidator(t *testing.T) {
	const target = types.Height(8)
	vs := validators(4)
	loopCfg := Config{
		ProposeBase: time.Second, ProposeDelta: 500 * time.Millisecond,
		PrevoteBase: time.Second, PrevoteDelta: 500 * time.Millisecond,
		PrecommitBase: time.Second, PrecommitDelta: 500 * time.Millisecond,
	}
	type delivery struct {
		to int
		in Input
	}
	type timer struct {
		at   time.Duration
		seq  int
		core int
		in   TimeoutIn
	}
	type fired struct {
		core    int
		in      TimeoutIn
		changed bool
		round   types.Round
		step    Step
		acts    []Action
	}
	var (
		cores     [3]*Machine
		queue     []delivery
		timers    []timer
		now       time.Duration
		seq       int
		decisions [3]map[types.Height]Decide
		timeouts  []fired
	)
	for i := range cores {
		cores[i], _ = New(loopCfg, vs, types.ValidatorIndex(i), &recPorts{}, nil)
		decisions[i] = map[types.Height]Decide{}
	}
	var process func(core int, acts []Action)
	process = func(core int, acts []Action) {
		for _, a := range acts {
			switch a := a.(type) {
			case SendProposal:
				sp, err := types.SignProposal(key(core), chain, a.Proposal)
				if err != nil {
					t.Fatal(err)
				}
				for to := range cores {
					queue = append(queue, delivery{to, ProposalIn{Proposal: sp, Block: a.Block}})
				}
			case SendVote:
				sv, err := types.SignVote(key(core), chain, a.Vote)
				if err != nil {
					t.Fatal(err)
				}
				for to := range cores {
					queue = append(queue, delivery{to, VoteIn{Vote: sv}})
				}
			case ScheduleTimeout:
				seq++
				timers = append(timers, timer{at: now + a.Delay, seq: seq, core: core, in: TimeoutIn{H: a.H, R: a.R, Step: a.Step}})
			case Decide:
				decisions[core][a.H] = a
				process(core, cores[core].Handle(StartHeight{H: a.H + 1}))
			}
		}
	}
	done := func() bool {
		for i := range cores {
			if _, ok := decisions[i][target]; !ok {
				return false
			}
		}
		return true
	}
	for i := range cores {
		process(i, cores[i].Handle(StartHeight{H: 1}))
	}
	for steps := 0; !done(); steps++ {
		if steps > 100000 {
			t.Fatal("no decision of the target height after 100000 steps")
		}
		if len(queue) > 0 {
			d := queue[0]
			queue = queue[1:]
			process(d.to, cores[d.to].Handle(d.in))
			continue
		}
		if len(timers) == 0 {
			t.Fatalf("stuck: no message and no timer; heights %d %d %d", cores[0].Height(), cores[1].Height(), cores[2].Height())
		}
		next := 0
		for i, tm := range timers {
			if tm.at < timers[next].at || (tm.at == timers[next].at && tm.seq < timers[next].seq) {
				next = i
			}
		}
		tm := timers[next]
		timers = append(timers[:next], timers[next+1:]...)
		now = max(now, tm.at)
		m := cores[tm.core]
		before := m.snapshot()
		acts := m.Handle(tm.in)
		after := m.snapshot()
		timeouts = append(timeouts, fired{tm.core, tm.in, before.R != after.R || before.Step != after.Step, after.R, after.Step, acts})
		process(tm.core, acts)
	}

	for h := types.Height(1); h <= target; h++ {
		first := decisions[0][h]
		for i := range cores {
			d, ok := decisions[i][h]
			if !ok {
				t.Fatalf("core %d did not decide height %d", i, h)
			}
			if d.Block.Hash() != first.Block.Hash() {
				t.Errorf("height %d: core %d decided another block", h, i)
			}
			silentProposer := Proposer(vs, h, 0) == 3
			if silentProposer && d.R < 1 {
				t.Errorf("height %d: core %d decided in round %d, but validator 3 is proposer(h, 0)", h, i, d.R)
			}
			if !silentProposer && d.R != 0 {
				t.Errorf("height %d: core %d decided in round %d", h, i, d.R)
			}
		}
	}
	// At the heights where validator 3 is proposer, the timeouts changed the state.
	for _, h := range []types.Height{4, 8} {
		if Proposer(vs, h, 0) != 3 {
			t.Fatalf("test setup: validator 3 is not proposer(%d, 0)", h)
		}
		for core := range cores {
			var nilPrevote bool
			for _, f := range timeouts {
				if f.core == core && f.in.H == h && f.in.R == 0 && f.in.Step == StepPropose {
					var sv SendVote
					var ok bool
					if len(f.acts) > 0 {
						sv, ok = f.acts[0].(SendVote)
					}
					nilPrevote = f.changed && f.step == StepPrevote && ok && sv.Vote.Kind == types.KindPrevote && sv.Vote.Value == nilV
				}
			}
			if !nilPrevote {
				t.Errorf("height %d core %d: timeoutPropose did not give a nil prevote", h, core)
			}
		}
		var startRound1 int
		for _, f := range timeouts {
			if f.in.H == h && f.in.R == 0 && f.in.Step == StepPrecommit && f.changed && f.round == 1 && f.step == StepPropose {
				startRound1++
			}
		}
		if startRound1 == 0 {
			t.Errorf("height %d: no timeoutPrecommit started round 1", h)
		}
	}
}
