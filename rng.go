package main

// sm64 is a tiny deterministic splitmix64 RNG. All randomness in a tile
// is derived from it, so a given seed always produces the same tile.

type sm64 struct {
	s uint64
}

func newSM64(seed uint64) *sm64 { return &sm64{seed} }

func splitmix64(x uint64) uint64 {
	x += 0x9E3779B97F4A7C15
	x = (x ^ (x >> 30)) * 0xBF58476D1CE4E5B9
	x = (x ^ (x >> 27)) * 0x94D049BB133111EB
	return x ^ (x >> 31)
}

func (r *sm64) U64() uint64 {
	r.s += 0x9E3779B97F4A7C15
	return splitmix64(r.s)
}

// Int returns a uniform random value in [0, n).
func (r *sm64) Int(n int) int { return int(r.U64() % uint64(n)) }

// Float returns a uniform random value in [0, 1).
func (r *sm64) Float() float64 {
	return float64(r.U64()>>11) * (1.0 / (1 << 53))
}

// Range returns a uniform random value in [a, b).
func (r *sm64) Range(a, b float64) float64 { return a + (b-a)*r.Float() }

// Bool returns true with probability p.
func (r *sm64) Bool(p float64) bool { return r.Float() < p }

// Pick returns a random element of xs.
func (r *sm64) Pick[T any](xs []T) T { return xs[r.Int(len(xs))] }

// mod is a non-negative modulo.
func mod(a, b int) int {
	m := a % b
	if m < 0 {
		m += b
	}
	return m
}
