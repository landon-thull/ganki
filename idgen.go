package ganki

import "sync/atomic"

// IDGenerator generates sequential integer IDs, replacing Python's itertools.count().
// IDs start from the given initial value and increment by 1 for each call to Next.
// This is used to generate unique note and card IDs within an .apkg file.
type IDGenerator struct {
	counter atomic.Int64
}

// NewIDGenerator creates a new IDGenerator that starts producing IDs from start.
func NewIDGenerator(start int64) *IDGenerator {
	g := &IDGenerator{}
	g.counter.Store(start)
	return g
}

// Next returns the next sequential ID.
func (g *IDGenerator) Next() int64 {
	return g.counter.Add(1) - 1
}
