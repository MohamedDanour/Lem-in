package main

import "fmt"

// moveAnts sends every ant down one path and returns one line per turn.
//
// Ant 1 leaves on turn 1, ant 2 on turn 2, and so on, so each ant
// is always exactly one room behind the ant in front of it.
// That way no two ants are ever in the same room, and no tunnel
// is used twice in the same turn.
func moveAnts(ants int, path []string) []string {
	steps := len(path) - 1 // tunnels to walk, e.g. [0 2 1] has 2
	turns := steps + ants - 1

	lines := []string{}
	for turn := 1; turn <= turns; turn++ {
		line := ""
		for ant := 1; ant <= ants; ant++ {
			// how far along the path this ant is on this turn
			position := turn - (ant - 1)
			if position < 1 || position > steps {
				continue // not started yet, or already at the end
			}
			if line != "" {
				line += " "
			}
			line += fmt.Sprintf("L%d-%s", ant, path[position])
		}
		lines = append(lines, line)
	}
	return lines
}
