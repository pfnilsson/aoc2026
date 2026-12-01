// Package day01 contains solutions to day 1
package day01

import (
	"cmp"
	"fmt"
	"log"
	"slices"

	"aoc2026/shared"
)

type countID struct {
	count int
	id    int
}

func sortedCounts(ids []int) []countID {
	counts := make(map[int]int)
	for _, id := range ids {
		counts[id]++
	}

	pairs := make([]countID, 0, len(counts))
	for id, count := range counts {
		pairs = append(pairs, countID{count: count, id: id})
	}

	slices.SortFunc(pairs, func(a countID, b countID) int {
		return cmp.Compare(b.count, a.count)
	})

	return pairs
}

func part1(countIDs []countID) {
	result := countIDs[0].id * countIDs[1].id * countIDs[2].id
	fmt.Println("Part 1:", result)
}

func part2(countIDs []countID) {
	lastID := len(countIDs) - 1
	result := countIDs[lastID].id * countIDs[lastID-1].id * countIDs[lastID-2].id
	fmt.Println("Part 2:", result)
}

func Run() {
	ids, err := shared.ReadFileByLineToInt("days/day01/input.txt")
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	countIDs := sortedCounts(ids)

	part1(countIDs)
	part2(countIDs)
}
