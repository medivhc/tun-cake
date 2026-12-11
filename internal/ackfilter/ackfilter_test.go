package ackfilter_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/ackfilter"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/pkt"
)

type queue struct {
	items []*pkt.Buffer
	next  map[*pkt.Buffer]*pkt.Buffer
}

func (q *queue) Head() *pkt.Buffer {
	if len(q.items) == 0 {
		return nil
	}
	return q.items[0]
}

func (q *queue) Tail() *pkt.Buffer {
	if len(q.items) == 0 {
		return nil
	}
	return q.items[len(q.items)-1]
}

func (q *queue) RemoveBetween(prev, victim *pkt.Buffer) {
	for i, b := range q.items {
		if b == victim {
			q.items = append(q.items[:i], q.items[i+1:]...)
			return
		}
	}
}

func (q *queue) Len() int { return len(q.items) }

func TestNoneModeNeverDrops(t *testing.T) {
	q := &queue{items: []*pkt.Buffer{{}, {}}}
	f := &ackfilter.Filter{Mode: ackfilter.ModeNone}
	if got := f.OnEnqueue(q, config.ACKNone); got != nil {
		t.Fatalf("unexpected drop %p", got)
	}
}
