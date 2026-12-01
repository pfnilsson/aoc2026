package day01

import (
	"fmt"
	"log"

	"aoc2026/shared"
)

func part1(lines []string) {
	result := 0

	fmt.Println("Part 1:", result)
}

func part2(lines []string) {
	result := 0

	fmt.Println("Part 2:", result)
}

func Run() {
	lines, err := shared.ReadFileByLine("days/day01/input.txt")
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	part1(lines)
	part2(lines)
}
