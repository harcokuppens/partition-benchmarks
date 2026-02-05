package main

import (
	"flag"
	"fmt"
	"gitlab.science.ru.nl/rick/fsm"
	"gitlab.science.ru.nl/rick/partition"
	"time"
)

func main() {
	var path = flag.String("path", "", "The path of the dot file.")
	var strategy = flag.Int("strategy", 0, "The algorithm to use for refining the partition: 0 for Hopcroft's (default), 1 for Moore's.")
	flag.Parse()

	// Construct a fsm from the input file.
	m := fsm.DotFile(*path)
	states, inputs, outputs := m.States(), m.Inputs(), m.Outputs()

	// Construct the transition and output function per input.
	fs := make([]func(int) int, 0, inputs)
	gs := make([]func(int) int, 0, inputs)
	for i := 0; i < inputs; i++ {
		f, _ := m.TransitionFunction(i)
		fs = append(fs, f)
		g, _ := m.OutputFunction(i)
		gs = append(gs, g)
	}

	// Construct the partition.
	start := time.Now()
	p := partition.New(states, outputs, gs...)
	p.Refine(*strategy, fs...)
	duration := time.Since(start)

	// Print the results.
	fmt.Println(*path, *strategy, states, inputs, outputs, p.Size(), duration)
}
