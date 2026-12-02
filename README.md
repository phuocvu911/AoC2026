# Advent of Code 2026

My solutions for [Advent of Code 2026](https://adventofcode.com/2026).

The main goal is to solve all challenges in **Go**. I may try another language for a few puzzles if I find it better suited to the problem.

## Progress

| Day | Part 1 | Part 2 |
| --- | :---: | :---: |
| [Day 1](Day1/) | Complete | Complete |
| [Day 2](Day2/) | Complete | Complete |
| Days 3–25 | — | — |

> Progress is recorded manually and may lag behind the repository.

## Repository structure

```text
.
├── Day1/
│   ├── input.txt
│   └── main.go
├── Day2/
│   ├── part1/
│   │   ├── input.txt
│   │   └── main.go
│   └── part2/
│       ├── input.txt
│       └── main.go
└── README.md
```

Puzzle solutions are organized by day. If a day has separate implementations, they are placed in `part1` and `part2` folders.

## Requirements

- [Go](https://go.dev/dl/) 1.22 or newer

The repository does not currently require external Go packages.

## Running a solution

Run a solution from the repository root.

### Day 1

Day 1 accepts the input file as a command-line argument:

```bash
go run Day1/main.go Day1/input.txt
```

You can also use a custom input file:

```bash
go run Day1/main.go path/to/input.txt
```

### Day 2

Day 2 reads `input.txt` relative to the working directory, so enter the relevant folder before running it:

```bash
cd Day2/part1
go run main.go
```

For part 2:

```bash
cd Day2/part2
go run main.go
```

## Inputs

Each solution uses puzzle input stored in `input.txt`. My personal inputs are included where currently available.

## License

This repository is a personal learning project. Advent of Code problem statements and names remain the property of Eric Wastl and Advent of Code.