package main

import (
	"gitlab.science.ru.nl/rick/partition"
	"testing"
)

// TestB checks if the B-automata in our implementation of Hopcroft's benchmarks are minimal.
func TestB(t *testing.T) {
	n := 32

	// g returns 1 if 'state' i is 'accepting', and 0 otherwise as described in Hopcroft's paper.
	g := func(i int) int {
		if i < n/2 {
			return 1
		}
		return 0
	}
	// f returns the next 'state' in for each value in [0, n) as described in Hopcroft's paper.
	// Erratum: 'n/2 < i < n' on the last line before the table on page 5 should be '1 <= i <= n/2'
	// Verified for n=8 (f(0)==4, f(1)==6, f(2)==0, f(3)==2, f(4)==0, f(5)==2, f(6)==4, f(7)==6).
	f := func(i int) int {
		if i < n/4 {
			return (n/2 + 2*(i+1) - 1) - 1
		} else if i >= n/4 && i < n/2 {
			return (2*((i+1)-n/4) - 1) - 1
		} // else i >= n/2 && i < n
		return (2*((i+1)-n/2) - 1) - 1
	}

	p := partition.New(n, 2, g)
	p.Refine(HOPCROFT, f)

	if p.Size() != n {
		t.Errorf("The automata defined by functions f and g are not minimal (%d).", p.Size())
	}
}

// benchmarkB benchmarks the provided partition refinement strategy on the finite automaton B with n
// states as described in the experimental results and conclusions section of Hopcroft's seminal
// paper 'An n log n algorithm for minimizing states in a finite automaton'.
//
// This benchmark was used by Hopcroft to exemplify a 'worst case' scenario for his strategy. For
// both his strategy and that of Moore, the runing time should grow as n log n.
func benchmarkB(strategy, n int, b *testing.B) {
	// g returns 1 if 'state' i is 'accepting', and 0 otherwise as described in Hopcroft's paper.
	g := func(i int) int {
		if i < n/2 {
			return 1
		}
		return 0
	}
	// f returns the next 'state' in for each value in [0, n) as described in Hopcroft's paper.
	// Erratum: 'n/2 < i < n' on the last line before the table on page 5 should be '1 <= i <= n/2'
	// Verified for n=8 (f(0)==4, f(1)==6, f(2)==0, f(3)==2, f(4)==0, f(5)==2, f(6)==4, f(7)==6).
	f := func(i int) int {
		if i < n/4 {
			return (n/2 + 2*(i+1) - 1) - 1
		} else if i >= n/4 && i < n/2 {
			return (2*((i+1)-n/4) - 1) - 1
		} // else i >= n/2 && i < n
		return (2*((i+1)-n/2) - 1) - 1
	}
	for m := 0; m < b.N; m++ {
		p := partition.New(n, 2, g)
		p.Refine(strategy, f)
	}
}

//const HOPCROFT int = 0 declared in a_test.go
//const MOORE int = 1 declared in a_test.go

// benchmarkB is executed for powers of 2 starting at 2^2 = 4 (== 1<<2), so f is well defined.
// Hence, the number of 'states' in BenchmarkStrategyBk is 2^k.
func BenchmarkHopcroftB2(b *testing.B)  { benchmarkB(HOPCROFT, 1<<2, b) }
func BenchmarkHopcroftB3(b *testing.B)  { benchmarkB(HOPCROFT, 1<<3, b) }
func BenchmarkHopcroftB4(b *testing.B)  { benchmarkB(HOPCROFT, 1<<4, b) }
func BenchmarkHopcroftB5(b *testing.B)  { benchmarkB(HOPCROFT, 1<<5, b) }
func BenchmarkHopcroftB6(b *testing.B)  { benchmarkB(HOPCROFT, 1<<6, b) }
func BenchmarkHopcroftB7(b *testing.B)  { benchmarkB(HOPCROFT, 1<<7, b) }
func BenchmarkHopcroftB8(b *testing.B)  { benchmarkB(HOPCROFT, 1<<8, b) }
func BenchmarkHopcroftB9(b *testing.B)  { benchmarkB(HOPCROFT, 1<<9, b) }
func BenchmarkHopcroftB10(b *testing.B) { benchmarkB(HOPCROFT, 1<<10, b) }
func BenchmarkHopcroftB11(b *testing.B) { benchmarkB(HOPCROFT, 1<<11, b) }
func BenchmarkHopcroftB12(b *testing.B) { benchmarkB(HOPCROFT, 1<<12, b) }
func BenchmarkHopcroftB13(b *testing.B) { benchmarkB(HOPCROFT, 1<<13, b) }
func BenchmarkHopcroftB14(b *testing.B) { benchmarkB(HOPCROFT, 1<<14, b) }
func BenchmarkHopcroftB15(b *testing.B) { benchmarkB(HOPCROFT, 1<<15, b) }
func BenchmarkHopcroftB16(b *testing.B) { benchmarkB(HOPCROFT, 1<<16, b) }
func BenchmarkHopcroftB17(b *testing.B) { benchmarkB(HOPCROFT, 1<<17, b) }
func BenchmarkHopcroftB18(b *testing.B) { benchmarkB(HOPCROFT, 1<<18, b) }

//func BenchmarkHopcroftB19(b *testing.B) { benchmarkB(HOPCROFT, 1<<19, b) }
//func BenchmarkHopcroftB20(b *testing.B) { benchmarkB(HOPCROFT, 1<<20, b) }

func BenchmarkMooreB2(b *testing.B)  { benchmarkB(MOORE, 1<<2, b) }
func BenchmarkMooreB3(b *testing.B)  { benchmarkB(MOORE, 1<<3, b) }
func BenchmarkMooreB4(b *testing.B)  { benchmarkB(MOORE, 1<<4, b) }
func BenchmarkMooreB5(b *testing.B)  { benchmarkB(MOORE, 1<<5, b) }
func BenchmarkMooreB6(b *testing.B)  { benchmarkB(MOORE, 1<<6, b) }
func BenchmarkMooreB7(b *testing.B)  { benchmarkB(MOORE, 1<<7, b) }
func BenchmarkMooreB8(b *testing.B)  { benchmarkB(MOORE, 1<<8, b) }
func BenchmarkMooreB9(b *testing.B)  { benchmarkB(MOORE, 1<<9, b) }
func BenchmarkMooreB10(b *testing.B) { benchmarkB(MOORE, 1<<10, b) }
func BenchmarkMooreB11(b *testing.B) { benchmarkB(MOORE, 1<<11, b) }
func BenchmarkMooreB12(b *testing.B) { benchmarkB(MOORE, 1<<12, b) }
func BenchmarkMooreB13(b *testing.B) { benchmarkB(MOORE, 1<<13, b) }
func BenchmarkMooreB14(b *testing.B) { benchmarkB(MOORE, 1<<14, b) }
func BenchmarkMooreB15(b *testing.B) { benchmarkB(MOORE, 1<<15, b) }
func BenchmarkMooreB16(b *testing.B) { benchmarkB(MOORE, 1<<16, b) }
func BenchmarkMooreB17(b *testing.B) { benchmarkB(MOORE, 1<<17, b) }
func BenchmarkMooreB18(b *testing.B) { benchmarkB(MOORE, 1<<18, b) }

//func BenchmarkMooreB19(b *testing.B) { benchmarkB(MOORE, 1<<19, b) }
//func BenchmarkMooreB20(b *testing.B) { benchmarkB(MOORE, 1<<20, b) }
