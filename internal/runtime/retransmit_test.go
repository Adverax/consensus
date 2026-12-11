package runtime

import (
	"net"
	"sync"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/types"
)

// spyPeer is a test-only stand-in for validator 3: it accepts the connections of
// the real nodes, reads their Hello frame, and counts the vote and proposal
// frames that arrive on each connection. It sends nothing.
type spyPeer struct {
	ln   net.Listener
	mu   sync.Mutex
	conn int
	seen map[string]int // connection number + frame bytes -> count
	dups int            // frames that arrived a second time on one connection

	dupHeight types.Height // height of the first frame that arrived a second time
}

func newSpyPeer(t *testing.T) *spyPeer {
	s := &spyPeer{ln: listen(t, "127.0.0.1:0"), seen: map[string]int{}}
	go func() {
		for {
			c, err := s.ln.Accept()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.conn++
			id := s.conn
			s.mu.Unlock()
			go s.read(c, id)
		}
	}()
	t.Cleanup(func() { s.ln.Close() })
	return s
}

func (s *spyPeer) read(c net.Conn, id int) {
	defer c.Close()
	if typ, _, err := types.ReadFrame(c); err != nil || typ != types.FrameHello {
		return
	}
	for {
		typ, body, err := types.ReadFrame(c)
		if err != nil {
			return
		}
		if typ != types.FrameVote && typ != types.FrameProposal {
			continue
		}
		f, err := types.EncodeFrame(typ, body)
		if err != nil {
			return
		}
		key := string([]byte{byte(id)}) + string(f)
		s.mu.Lock()
		s.seen[key]++
		if s.seen[key] == 2 {
			if s.dups == 0 {
				s.dupHeight = frameHeight(typ, body)
			}
			s.dups++
		}
		s.mu.Unlock()
	}
}

// frameHeight returns the height of the vote or proposal in a frame body.
func frameHeight(typ types.FrameType, body []byte) types.Height {
	if typ == types.FrameVote {
		if m, err := types.DecodeVote(body); err == nil {
			return m.Vote.Vote.Height
		}
	} else if m, err := types.DecodeProposal(body); err == nil {
		return m.Proposal.Proposal.Height
	}
	return 0
}

func (s *spyPeer) duplicatedHeight() types.Height {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dupHeight
}

func (s *spyPeer) duplicates() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dups
}

// AC-08 (R-01, F-22, ADR-0002): the real runtime delivers the RetransmitTick to
// the node. Nodes 0, 1, 2 run on real TCP; validator 3 is a spy that only reads.
// The block interval (1.2 s, more than 2 P) keeps each height open for 2 P or
// more, so a peer gets the same signed vote or proposal frame two or more times
// on one connection while the height does not change.
func TestRT_AC08_RuntimeRetransmitsOverTCP(t *testing.T) {
	var lns [nodes]net.Listener
	var addrs [nodes]string
	for i := 0; i < nodes-1; i++ {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
	}
	spy := newSpyPeer(t)
	addrs[3] = spy.ln.Addr().String()
	c := newCluster(t, addrs)
	c.interval = 1200 * time.Millisecond
	for i := 0; i < nodes-1; i++ {
		c.start(i, lns[i], nil)
	}
	var heightAtDup uint64
	c.waitFor("a frame that a peer got two times", func() bool {
		if spy.duplicates() == 0 {
			return false
		}
		// The spy gets frames from each honest node, so take the highest height.
		for i := 0; i < nodes-1; i++ {
			if h := c.nodes[i].rt.Diag().Height; h > heightAtDup {
				heightAtDup = h
			}
		}
		return true
	})
	// The honest nodes go on: three of four validators are a quorum.
	c.waitFor("height 2 at the nodes 0, 1, 2", func() bool {
		for i := 0; i < nodes-1; i++ {
			if c.nodes[i].rt.Diag().Height < 2 {
				return false
			}
		}
		return true
	})
	if d := spy.duplicates(); d == 0 {
		t.Fatalf("no duplicate frame; height at the first duplicate %d", heightAtDup)
	}
	// RT-R1-04: the height did not change between the first and the duplicate
	// frame: the sender is at the height of the duplicated frame when the
	// duplicate arrives.
	// Diag().Height is the committed height, so the open height is one more.
	if fh := spy.duplicatedHeight(); fh == 0 || uint64(fh) != heightAtDup+1 {
		t.Errorf("duplicated frame has height %d, the open height of the senders at the duplicate is %d", fh, heightAtDup+1)
	}
}
