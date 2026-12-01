package main

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
)

func main() {
	day := flag.Int("day", 0, "Day number to run (defaults to the latest day)")
	flag.Parse()

	available := slices.Sorted(maps.Keys(days))
	if len(available) == 0 {
		fmt.Println("No days yet. Run `make day` to create one.")
		os.Exit(1)
	}

	if *day == 0 {
		*day = available[len(available)-1]
	}

	run, ok := days[*day]
	if !ok {
		fmt.Printf("Day %d not found. Available days: %v\n", *day, available)
		os.Exit(1)
	}

	run()
}
