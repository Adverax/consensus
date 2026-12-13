package runtime

// The client calls of the API (task client-api, R-12): SubmitTx and Query reach
// the node only through the loop goroutine. A caller sends a request value on
// an unbuffered channel and waits for the answer; both waits end with the
// context (M23). The loop answers into a channel with room for the answer, so a
// caller that has gone cannot block the loop (M24). The loop takes requests
// also during the block-interval pause: the pause stops only the frame reads.

import (
	"context"

	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

// clientReq is one call to the node. reply has room for one answer.
type clientReq struct {
	ctx   context.Context
	query bool   // true: Query(data); false: SubmitTx(data)
	data  []byte // the transaction or the key
	reply chan clientRes
}

type clientRes struct {
	hash   types.Hash
	value  []byte
	ok     bool
	height types.Height
	err    error
}

// call gives q to the loop and waits for the answer. Without a loop that takes
// the request, it ends with the context error, or with node.ErrStopped after
// Run has returned.
func (r *Runtime) call(ctx context.Context, query bool, data []byte) (clientRes, error) {
	q := clientReq{ctx: ctx, query: query, data: data, reply: make(chan clientRes, 1)}
	select {
	case r.reqCh <- q:
	case <-r.stopped:
		return clientRes{}, node.ErrStopped
	case <-ctx.Done():
		return clientRes{}, ctx.Err()
	}
	select {
	case res := <-q.reply:
		return res, res.err
	case <-ctx.Done():
		return clientRes{}, ctx.Err()
	}
}

// SubmitTx implements api.Source. It is safe for concurrent use.
func (r *Runtime) SubmitTx(ctx context.Context, tx []byte) (types.Hash, error) {
	res, err := r.call(ctx, false, tx)
	return res.hash, err
}

// Query implements api.Source. It is safe for concurrent use.
func (r *Runtime) Query(ctx context.Context, key []byte) (value []byte, ok bool, height types.Height, err error) {
	res, err := r.call(ctx, true, key)
	return res.value, res.ok, res.height, err
}

// serve runs one request on the loop goroutine and gives the answer to its
// channel (capacity 1, so the send never blocks). A request whose context has
// ended is not run. It returns the fail-stop error of the node, if any.
func (r *Runtime) serve(q clientReq) error {
	if r.afterTake != nil {
		r.afterTake(q.query)
	}
	var res clientRes
	if err := q.ctx.Err(); err != nil {
		res.err = err
	} else if q.query {
		res.value, res.ok, res.height, res.err = r.node.Query(q.data)
	} else {
		res.hash, res.err = r.node.SubmitTx(q.data)
	}
	q.reply <- res
	return r.node.Err()
}
