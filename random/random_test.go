package main

import (
	"gitlab.science.ru.nl/rick/fsm"
	"gitlab.science.ru.nl/rick/partition"
	"math/rand"
	"testing"
)

func generateFSM(states, inputs, outputs int) *fsm.FSM {
	m := fsm.New(states, inputs, outputs)
	for from := 0; from < states; from++ {
		for input := 0; input < inputs; input++ {
			output := rand.Intn(outputs)
			to := rand.Intn(states)
			m.SetTransition(from, input, output, to)
		}
	}
	return m
}

func benchmarkPartition(strategy, states, inputs, outputs int, b *testing.B) {
	rand.Seed(int64(states))
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		b.StopTimer()
		m := generateFSM(states, inputs, outputs)
		o := make([]func(int) int, inputs)
		t := make([]func(int) int, inputs)
		for input := 0; input < inputs; input++ {
			o[input], _ = m.OutputFunction(input)
			t[input], _ = m.TransitionFunction(input)
		}
		b.StartTimer()
		p := partition.New(states, outputs, o...)
		p.Refine(strategy, t...)
	}
}

const INPUTS int = 2
const OUTPUTS int = 2
const HOPCROFT int = 0
const MOORE int = 1

func BenchmarkHopcroft10(b *testing.B)     { benchmarkPartition(HOPCROFT, 10, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft20(b *testing.B)     { benchmarkPartition(HOPCROFT, 20, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft30(b *testing.B)     { benchmarkPartition(HOPCROFT, 30, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft40(b *testing.B)     { benchmarkPartition(HOPCROFT, 40, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft50(b *testing.B)     { benchmarkPartition(HOPCROFT, 50, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft60(b *testing.B)     { benchmarkPartition(HOPCROFT, 60, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft70(b *testing.B)     { benchmarkPartition(HOPCROFT, 70, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft80(b *testing.B)     { benchmarkPartition(HOPCROFT, 80, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft90(b *testing.B)     { benchmarkPartition(HOPCROFT, 90, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft100(b *testing.B)    { benchmarkPartition(HOPCROFT, 100, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft200(b *testing.B)    { benchmarkPartition(HOPCROFT, 200, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft300(b *testing.B)    { benchmarkPartition(HOPCROFT, 300, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft400(b *testing.B)    { benchmarkPartition(HOPCROFT, 400, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft500(b *testing.B)    { benchmarkPartition(HOPCROFT, 500, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft600(b *testing.B)    { benchmarkPartition(HOPCROFT, 600, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft700(b *testing.B)    { benchmarkPartition(HOPCROFT, 700, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft800(b *testing.B)    { benchmarkPartition(HOPCROFT, 800, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft900(b *testing.B)    { benchmarkPartition(HOPCROFT, 900, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft1000(b *testing.B)   { benchmarkPartition(HOPCROFT, 1000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft2000(b *testing.B)   { benchmarkPartition(HOPCROFT, 2000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft3000(b *testing.B)   { benchmarkPartition(HOPCROFT, 3000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft4000(b *testing.B)   { benchmarkPartition(HOPCROFT, 4000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft5000(b *testing.B)   { benchmarkPartition(HOPCROFT, 5000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft6000(b *testing.B)   { benchmarkPartition(HOPCROFT, 6000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft7000(b *testing.B)   { benchmarkPartition(HOPCROFT, 7000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft8000(b *testing.B)   { benchmarkPartition(HOPCROFT, 8000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft9000(b *testing.B)   { benchmarkPartition(HOPCROFT, 9000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft10000(b *testing.B)  { benchmarkPartition(HOPCROFT, 10000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft20000(b *testing.B)  { benchmarkPartition(HOPCROFT, 20000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft30000(b *testing.B)  { benchmarkPartition(HOPCROFT, 30000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft40000(b *testing.B)  { benchmarkPartition(HOPCROFT, 40000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft50000(b *testing.B)  { benchmarkPartition(HOPCROFT, 50000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft60000(b *testing.B)  { benchmarkPartition(HOPCROFT, 60000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft70000(b *testing.B)  { benchmarkPartition(HOPCROFT, 70000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft80000(b *testing.B)  { benchmarkPartition(HOPCROFT, 80000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft90000(b *testing.B)  { benchmarkPartition(HOPCROFT, 90000, INPUTS, OUTPUTS, b) }
func BenchmarkHopcroft100000(b *testing.B) { benchmarkPartition(HOPCROFT, 100000, INPUTS, OUTPUTS, b) }

func BenchmarkMoore10(b *testing.B)     { benchmarkPartition(MOORE, 10, INPUTS, OUTPUTS, b) }
func BenchmarkMoore20(b *testing.B)     { benchmarkPartition(MOORE, 20, INPUTS, OUTPUTS, b) }
func BenchmarkMoore30(b *testing.B)     { benchmarkPartition(MOORE, 30, INPUTS, OUTPUTS, b) }
func BenchmarkMoore40(b *testing.B)     { benchmarkPartition(MOORE, 40, INPUTS, OUTPUTS, b) }
func BenchmarkMoore50(b *testing.B)     { benchmarkPartition(MOORE, 50, INPUTS, OUTPUTS, b) }
func BenchmarkMoore60(b *testing.B)     { benchmarkPartition(MOORE, 60, INPUTS, OUTPUTS, b) }
func BenchmarkMoore70(b *testing.B)     { benchmarkPartition(MOORE, 70, INPUTS, OUTPUTS, b) }
func BenchmarkMoore80(b *testing.B)     { benchmarkPartition(MOORE, 80, INPUTS, OUTPUTS, b) }
func BenchmarkMoore90(b *testing.B)     { benchmarkPartition(MOORE, 90, INPUTS, OUTPUTS, b) }
func BenchmarkMoore100(b *testing.B)    { benchmarkPartition(MOORE, 100, INPUTS, OUTPUTS, b) }
func BenchmarkMoore200(b *testing.B)    { benchmarkPartition(MOORE, 200, INPUTS, OUTPUTS, b) }
func BenchmarkMoore300(b *testing.B)    { benchmarkPartition(MOORE, 300, INPUTS, OUTPUTS, b) }
func BenchmarkMoore400(b *testing.B)    { benchmarkPartition(MOORE, 400, INPUTS, OUTPUTS, b) }
func BenchmarkMoore500(b *testing.B)    { benchmarkPartition(MOORE, 500, INPUTS, OUTPUTS, b) }
func BenchmarkMoore600(b *testing.B)    { benchmarkPartition(MOORE, 600, INPUTS, OUTPUTS, b) }
func BenchmarkMoore700(b *testing.B)    { benchmarkPartition(MOORE, 700, INPUTS, OUTPUTS, b) }
func BenchmarkMoore800(b *testing.B)    { benchmarkPartition(MOORE, 800, INPUTS, OUTPUTS, b) }
func BenchmarkMoore900(b *testing.B)    { benchmarkPartition(MOORE, 900, INPUTS, OUTPUTS, b) }
func BenchmarkMoore1000(b *testing.B)   { benchmarkPartition(MOORE, 1000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore2000(b *testing.B)   { benchmarkPartition(MOORE, 2000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore3000(b *testing.B)   { benchmarkPartition(MOORE, 3000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore4000(b *testing.B)   { benchmarkPartition(MOORE, 4000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore5000(b *testing.B)   { benchmarkPartition(MOORE, 5000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore6000(b *testing.B)   { benchmarkPartition(MOORE, 6000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore7000(b *testing.B)   { benchmarkPartition(MOORE, 7000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore8000(b *testing.B)   { benchmarkPartition(MOORE, 8000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore9000(b *testing.B)   { benchmarkPartition(MOORE, 9000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore10000(b *testing.B)  { benchmarkPartition(MOORE, 10000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore20000(b *testing.B)  { benchmarkPartition(MOORE, 20000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore30000(b *testing.B)  { benchmarkPartition(MOORE, 30000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore40000(b *testing.B)  { benchmarkPartition(MOORE, 40000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore50000(b *testing.B)  { benchmarkPartition(MOORE, 50000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore60000(b *testing.B)  { benchmarkPartition(MOORE, 60000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore70000(b *testing.B)  { benchmarkPartition(MOORE, 70000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore80000(b *testing.B)  { benchmarkPartition(MOORE, 80000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore90000(b *testing.B)  { benchmarkPartition(MOORE, 90000, INPUTS, OUTPUTS, b) }
func BenchmarkMoore100000(b *testing.B) { benchmarkPartition(MOORE, 100000, INPUTS, OUTPUTS, b) }
