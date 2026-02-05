This repository contains several sets of benchmarks for the two partition refinement algorithms that can be found in repository `gitlab.science.ru.nl/rick/partition`.

Each set of benchmarks can be found in its own subdirectory. Each subdirectory contains a simple bash script named `run` that can be used to execute the set of benchmarks. The results are printed to `stdout` in different formats, but each format should be self explanatory.

Below are description of the different sets of benchmarks.

- `esm` benchmarks a set of 135 minimal finite state machines of increasing size that are approximations the "Engine Status Manager", a piece of industrial control software found in Oce printers. These hypothesis models were obtained during an "active learning" process for the ESM.
- `hopcroft` benchmarks two families of finite automata (`A` and `B`) of increasing size that are described in Hopcroft's seminal paper "An n log n algorithm for minimizing states in a finite automaton".
- `random` benchmarks randomly generated finite state machines of increasing size.