// Visit requested floors in their given order.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
)

func run() error {
	start := flag.Int("start", 0, "starting floor")
	top := flag.Int("top", 20, "top floor (1..200); lowest floor is 0")
	seconds := flag.Int("seconds", 2, "seconds per traveled floor (1..60)")
	flag.Parse()
	if *top < 1 || *top > 200 || *start < 0 || *start > *top || *seconds < 1 || *seconds > 60 {
		return fmt.Errorf("use top 1..200, start 0..top and seconds 1..60")
	}
	if flag.NArg() == 0 {
		return fmt.Errorf("provide destination floors, for example: -start 0 3 7 2")
	}
	floors := make([]int, 0, flag.NArg())
	for _, text := range flag.Args() {
		floor, err := strconv.Atoi(text)
		if err != nil || floor < 0 || floor > *top {
			return fmt.Errorf("floor %q must be an integer from 0 to %d", text, *top)
		}
		floors = append(floors, floor)
	}
	current, traveled := *start, 0
	fmt.Printf("Start: floor %d\n", current)
	for i, floor := range floors {
		distance := floor - current
		direction := "up"
		if distance < 0 {
			direction = "down"
			distance = -distance
		} else if distance == 0 {
			direction = "stay"
		}
		traveled += distance
		fmt.Printf("%d: %d -> %d (%s, %d floors)\n", i+1, current, floor, direction, distance)
		current = floor
	}
	secondsPerFloor := *seconds
	fmt.Printf("Final floor: %d\nRequests: %d\nFloors traveled: %d\nTravel time: %d seconds\n", current, len(floors), traveled, traveled*secondsPerFloor)
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
