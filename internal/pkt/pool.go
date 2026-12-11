package pkt

import "sync"

// Pool recycles Buffers with a fixed maximum packet size. It is safe for
// concurrent use; individual Buffers are single-owner.
type Pool struct {
	maxPacket int
	free      sync.Pool
}

// NewPool returns a pool whose buffers can hold maxPacket bytes.
func NewPool(maxPacket int) *Pool {
	if maxPacket < 64 {
		maxPacket = 64
	}
	p := &Pool{maxPacket: maxPacket}
	p.free.New = func() any {
		return &Buffer{Data: make([]byte, maxPacket), pool: p}
	}
	return p
}

// Get returns a reset buffer with room for at least maxPacket bytes.
func (p *Pool) Get() *Buffer {
	b := p.free.Get().(*Buffer)
	if cap(b.Data) < p.maxPacket {
		b.Data = make([]byte, p.maxPacket)
	} else {
		b.Data = b.Data[:p.maxPacket]
	}
	b.Len = 0
	b.AdjustedLen = 0
	b.EnqueueTS = 0
	b.Meta = Meta{}
	b.Info = Info{}
	b.next = nil
	b.pool = p
	return b
}

// Put returns a buffer to the pool. Nil is ignored.
func (p *Pool) Put(b *Buffer) {
	if b == nil {
		return
	}
	b.next = nil
	b.pool = nil
	p.free.Put(b)
}
