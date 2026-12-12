package sim

import (
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/adverax/consensus/internal/node"
)

// CrashType is the kind of a node crash (contract C5).
type CrashType byte

const (
	CrashProcess CrashType = iota + 1 // PC: process crash, the page cache stays
	CrashPower                        // PL: power loss, unsynced data can be lost
)

func (t CrashType) String() string {
	switch t {
	case CrashProcess:
		return "PC"
	case CrashPower:
		return "PL"
	}
	return fmt.Sprintf("CrashType(%d)", byte(t))
}

// Delay is a closed range of message delays.
type Delay struct{ Min, Max time.Duration }

// Partition cuts the links between its groups in [Start, End) (A-01). The
// groups are disjoint and cover all nodes.
type Partition struct {
	Groups     [][]int
	Start, End time.Duration
}

// Crash stops node Node at At. RestartAt > At starts it again; 0 means no
// restart. A crash at time 0 comes after the Start actions of all nodes (the
// run starts all nodes before it takes the first event). The crashes of one
// node must not overlap or touch: a restart at the time of the next crash is
// refused (stricter than the half-open windows need).
type Crash struct {
	Node      int
	At        time.Duration
	Type      CrashType
	RestartAt time.Duration
}

// Faults is the fault configuration of a run. The zero value is no fault: no
// loss, no partition, no crash, no time limit, delays in [1 ms, 20 ms) (A-03).
type Faults struct {
	Delay      Delay // delays before GST (the whole run without GST); zero: the default range
	HasGST     bool  // GST and Delta apply (A-02)
	GST, Delta time.Duration
	PreLoss    float64 // loss rate of a send before GST (the whole run without GST)
	PostLoss   float64 // loss rate of a send at or after GST (only with GST)
	Partitions []Partition
	Crashes    []Crash
	TimeLimit  time.Duration // 0: no limit; events at or after the limit are not processed (A-08)
}

// maxSpan is the largest delay, delta or GST (about 13 days). Sums of a few
// such values and a send time stay far below the range of a Duration.
const maxSpan = time.Duration(1) << 50

var defaultDelay = Delay{Min: time.Millisecond, Max: 20*time.Millisecond - 1}

// validate refuses a configuration that has no defined meaning, before the run.
func (f Faults) validate(n int) error {
	if (f.Delay != Delay{}) && (f.Delay.Min < time.Millisecond || f.Delay.Max < f.Delay.Min) {
		return fmt.Errorf("delay range [%v, %v] must satisfy 1ms <= min <= max", f.Delay.Min, f.Delay.Max)
	}
	// The negated form also refuses NaN.
	if !(f.PreLoss >= 0 && f.PreLoss <= 1 && f.PostLoss >= 0 && f.PostLoss <= 1) {
		return fmt.Errorf("loss rates must be in [0, 1]")
	}
	if f.Delay.Max > maxSpan || f.Delta > maxSpan || f.GST > maxSpan {
		return fmt.Errorf("delay, delta and GST must not exceed %v (a larger value can overflow the virtual time)", maxSpan)
	}
	if f.TimeLimit < 0 {
		return fmt.Errorf("negative time limit")
	}
	if f.HasGST {
		if f.GST < 0 || f.Delta < time.Millisecond {
			return fmt.Errorf("GST needs GST >= 0 and delta >= 1ms")
		}
	} else if f.GST != 0 || f.Delta != 0 || f.PostLoss != 0 {
		return fmt.Errorf("GST, delta and the post-GST loss rate need HasGST")
	}
	for i, p := range f.Partitions {
		if p.Start < 0 || p.End <= p.Start {
			return fmt.Errorf("partition %d: need 0 <= start < end", i)
		}
		if f.HasGST && p.End > f.GST {
			return fmt.Errorf("partition %d is active at or after GST", i)
		}
		seen := make([]bool, n)
		for _, g := range p.Groups {
			for _, v := range g {
				if v < 0 || v >= n || seen[v] {
					return fmt.Errorf("partition %d: node %d is out of range or in two groups", i, v)
				}
				seen[v] = true
			}
		}
		for v, ok := range seen {
			if !ok {
				return fmt.Errorf("partition %d: node %d is in no group", i, v)
			}
		}
	}
	for i, c := range f.Crashes {
		if c.Node < 0 || c.Node >= n || c.At < 0 || (c.Type != CrashProcess && c.Type != CrashPower) {
			return fmt.Errorf("crash %d: bad node, time or type", i)
		}
		if c.RestartAt != 0 && c.RestartAt <= c.At {
			return fmt.Errorf("crash %d: restart must be after the crash", i)
		}
		for j := 0; j < i; j++ {
			d := f.Crashes[j]
			if d.Node == c.Node && !(d.RestartAt != 0 && d.RestartAt < c.At) && !(c.RestartAt != 0 && c.RestartAt < d.At) {
				return fmt.Errorf("crashes %d and %d of node %d overlap", j, i, c.Node)
			}
		}
	}
	return nil
}

// LossReason tells why the network model lost a message.
type LossReason byte

const (
	LossRate      LossReason = iota + 1 // the loss rate
	LossPartition                       // a partition at the send time or at the delivery time
	LossCrash                           // the receiver is crashed at the send time or at the delivery time
	LossClosed                          // a Reply whose connection is closed at the delivery time (R-07)
)

func (r LossReason) String() string {
	switch r {
	case LossRate:
		return "loss-rate"
	case LossPartition:
		return "partition"
	case LossCrash:
		return "crash"
	case LossClosed:
		return "closed"
	}
	return fmt.Sprintf("LossReason(%d)", byte(r))
}

// route is the decision of the network model for one (message, receiver) pair.
// at is the delivery time that the model drew; a lost message has no delivery.
type route struct {
	lost   bool
	reason LossReason
	at     time.Duration
	late   bool // lost only because the delivery time is in a crash window of the receiver
}

// network is the network model: seeded delays, losses, partitions, GST and the
// crash windows of the receivers. It has no queue and no node, so a unit test
// drives it with synthetic sends.
type network struct {
	f   Faults
	rng *rand.Rand
	// side[i][v] is the group of node v in partition i.
	side [][]int
}

func newNetwork(f Faults, n int, rng *rand.Rand) *network {
	if f.Delay == (Delay{}) {
		f.Delay = defaultDelay
	}
	m := &network{f: f, rng: rng}
	for _, p := range f.Partitions {
		s := make([]int, n)
		for gi, g := range p.Groups {
			for _, v := range g {
				s[v] = gi
			}
		}
		m.side = append(m.side, s)
	}
	return m
}

// route decides the fate of a message sent at virtual time sent. It draws one
// delay for each message and one loss value if the rate is not 0, whatever the
// partitions and the crashes are, so a crash schedule does not move the draws.
// Delivery is at least 1 ms after the send. After GST the delay is in
// [1 ms, Delta], so a message arrives not later than max(sent, GST) + Delta;
// before GST the arrival is cut at GST + Delta (A-02).
func (m *network) route(sent time.Duration, from, to int) route {
	post := m.f.HasGST && sent >= m.f.GST
	var at time.Duration
	loss := m.f.PreLoss
	if post {
		at = sent + time.Millisecond + time.Duration(m.rng.Int64N(int64(m.f.Delta-time.Millisecond+1)))
		loss = m.f.PostLoss
	} else {
		at = sent + m.f.Delay.Min + time.Duration(m.rng.Int64N(int64(m.f.Delay.Max-m.f.Delay.Min+1)))
		if m.f.HasGST && at > m.f.GST+m.f.Delta {
			at = m.f.GST + m.f.Delta
		}
	}
	r := route{at: at}
	lostByRate := loss > 0 && m.rng.Float64() < loss
	// The crash reasons come last: a crash schedule must not change the reason
	// or the record time of a loss that has another reason (R-04).
	switch {
	case m.partitioned(from, to, sent) || m.partitioned(from, to, at):
		r.lost, r.reason = true, LossPartition
	case lostByRate:
		r.lost, r.reason = true, LossRate
	case m.down(to, sent):
		r.lost, r.reason = true, LossCrash
	case m.down(to, at):
		r.lost, r.reason, r.late = true, LossCrash, true
	}
	return r
}

// down tells if node v is crashed at time t: in [crash, restart), or from the crash with no restart.
func (m *network) down(v int, t time.Duration) bool {
	for _, c := range m.f.Crashes {
		if c.Node == v && t >= c.At && (c.RestartAt == 0 || t < c.RestartAt) {
			return true
		}
	}
	return false
}

// partitioned tells if a partition that is active at t puts the two nodes in different groups.
func (m *network) partitioned(a, b int, t time.Duration) bool {
	for i, p := range m.f.Partitions {
		if t >= p.Start && t < p.End && m.side[i][a] != m.side[i][b] {
			return true
		}
	}
	return false
}

// ObsKind is the kind of an Observation.
type ObsKind byte

const (
	ObsSend     ObsKind = iota + 1 // one send to one receiver
	ObsDeliver                     // a frame reaches a node
	ObsLoss                        // a send to one receiver is lost
	ObsSchedule                    // a node schedules a timer
	ObsFire                        // a timer fires at its node
	ObsCrash                       // a node crashes
	ObsRestart                     // a node starts again
)

// Observation is what the test hook sees. At is the virtual time of the event
// (for a loss, the send time). Node is the receiver of a send, delivery or
// loss, and the node of a timer, crash or restart; From is the sender. Frame
// is the SHA-256 of the frame. DeliverAt is the delivery time that the model
// drew for a send or loss, and the fire time for a schedule.
type Observation struct {
	Kind      ObsKind
	At        time.Duration
	Node      int
	From      int
	Frame     [32]byte
	Reason    LossReason
	DeliverAt time.Duration
	Timer     node.TimerEvent
	Crash     CrashType
}
