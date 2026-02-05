package main

import (
	"gitlab.science.ru.nl/rick/partition"
	"testing"
)

// TestA checks if the A-automata in our implementation of Hopcroft's benchmarks are minimal.
func TestA(t *testing.T) {
	n := 32

	// g returns 1 if 'state' i is 'accepting', and 0 otherwise as described in Hopcroft's paper.
	g := func(i int) int {
		if i == 0 {
			return 1
		}
		return 0
	}
	// f returns the next 'state' in for each value in [0, n) as described in Hopcroft's paper.
	f := func(i int) int {
		if i == 0 {
			return 0
		}
		return i - 1
	}

	p := partition.New(n, 2, g)
	p.Refine(HOPCROFT, f)

	if p.Size() != n {
		t.Errorf("The automata defined by functions f and g are not minimal (%d).", p.Size())
	}
}

// benchmarkA benchmarks the provided partition refinement strategy on the finite automaton A with n
// states as described in the experimental results and conclusions section of Hopcroft's seminal
// paper 'An n log n algorithm for minimizing states in a finite automaton'.
//
// This benchmark was used by Hopcroft to exemplify the usefulness of his strategy. The running
// time while using Hopcroft's strategy should grow linearly in n. On the other hand, the running
// time for Moore's strategy should grow quadratically in n. Therefore, this is
// a 'best case' for Hopcroft's strategy, and a 'worst case' for Moore's.
func benchmarkA(strategy, n int, b *testing.B) {
	// g returns 1 if 'state' i is 'accepting', and 0 otherwise as described in Hopcroft's paper.
	g := func(i int) int {
		if i == 0 {
			return 1
		}
		return 0
	}
	// f returns the next 'state' in for each value in [0, n) as described in Hopcroft's paper.
	f := func(i int) int {
		if i == 0 {
			return 0
		}
		return i - 1
	}
	for m := 0; m < b.N; m++ {
		p := partition.New(n, 2, g)
		p.Refine(strategy, f)
	}
}

const HOPCROFT int = 0
const MOORE int = 1

func BenchmarkHopcroftA2(b *testing.B)  { benchmarkA(HOPCROFT, 1<<2, b) }
func BenchmarkHopcroftA3(b *testing.B)  { benchmarkA(HOPCROFT, 1<<3, b) }
func BenchmarkHopcroftA4(b *testing.B)  { benchmarkA(HOPCROFT, 1<<4, b) }
func BenchmarkHopcroftA5(b *testing.B)  { benchmarkA(HOPCROFT, 1<<5, b) }
func BenchmarkHopcroftA6(b *testing.B)  { benchmarkA(HOPCROFT, 1<<6, b) }
func BenchmarkHopcroftA7(b *testing.B)  { benchmarkA(HOPCROFT, 1<<7, b) }
func BenchmarkHopcroftA8(b *testing.B)  { benchmarkA(HOPCROFT, 1<<8, b) }
func BenchmarkHopcroftA9(b *testing.B)  { benchmarkA(HOPCROFT, 1<<9, b) }
func BenchmarkHopcroftA10(b *testing.B) { benchmarkA(HOPCROFT, 1<<10, b) }
func BenchmarkHopcroftA11(b *testing.B) { benchmarkA(HOPCROFT, 1<<11, b) }
func BenchmarkHopcroftA12(b *testing.B) { benchmarkA(HOPCROFT, 1<<12, b) }
func BenchmarkHopcroftA13(b *testing.B) { benchmarkA(HOPCROFT, 1<<13, b) }
func BenchmarkHopcroftA14(b *testing.B) { benchmarkA(HOPCROFT, 1<<14, b) }
func BenchmarkHopcroftA15(b *testing.B) { benchmarkA(HOPCROFT, 1<<15, b) }
func BenchmarkHopcroftA16(b *testing.B) { benchmarkA(HOPCROFT, 1<<16, b) }
func BenchmarkHopcroftA17(b *testing.B) { benchmarkA(HOPCROFT, 1<<17, b) }
func BenchmarkHopcroftA18(b *testing.B) { benchmarkA(HOPCROFT, 1<<18, b) }

//func BenchmarkHopcroftA19(b *testing.B) { benchmarkA(HOPCROFT, 1<<19, b) }
//func BenchmarkHopcroftA20(b *testing.B) { benchmarkA(HOPCROFT, 1<<20, b) }

func BenchmarkMooreA2(b *testing.B)  { benchmarkA(MOORE, 1<<2, b) }
func BenchmarkMooreA3(b *testing.B)  { benchmarkA(MOORE, 1<<3, b) }
func BenchmarkMooreA4(b *testing.B)  { benchmarkA(MOORE, 1<<4, b) }
func BenchmarkMooreA5(b *testing.B)  { benchmarkA(MOORE, 1<<5, b) }
func BenchmarkMooreA6(b *testing.B)  { benchmarkA(MOORE, 1<<6, b) }
func BenchmarkMooreA7(b *testing.B)  { benchmarkA(MOORE, 1<<7, b) }
func BenchmarkMooreA8(b *testing.B)  { benchmarkA(MOORE, 1<<8, b) }
func BenchmarkMooreA9(b *testing.B)  { benchmarkA(MOORE, 1<<9, b) }
func BenchmarkMooreA10(b *testing.B) { benchmarkA(MOORE, 1<<10, b) }
func BenchmarkMooreA11(b *testing.B) { benchmarkA(MOORE, 1<<11, b) }
func BenchmarkMooreA12(b *testing.B) { benchmarkA(MOORE, 1<<12, b) }
func BenchmarkMooreA13(b *testing.B) { benchmarkA(MOORE, 1<<13, b) }
func BenchmarkMooreA14(b *testing.B) { benchmarkA(MOORE, 1<<14, b) }
func BenchmarkMooreA15(b *testing.B) { benchmarkA(MOORE, 1<<15, b) }
func BenchmarkMooreA16(b *testing.B) { benchmarkA(MOORE, 1<<16, b) }
func BenchmarkMooreA17(b *testing.B) { benchmarkA(MOORE, 1<<17, b) }
func BenchmarkMooreA18(b *testing.B) { benchmarkA(MOORE, 1<<18, b) }

//func BenchmarkMooreA19(b *testing.B) { benchmarkA(MOORE, 1<<19, b) }
//func BenchmarkMooreA20(b *testing.B) { benchmarkA(MOORE, 1<<20, b) }
