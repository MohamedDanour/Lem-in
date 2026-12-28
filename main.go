package main

import "fmt"

func main() {
	// Example 2 from the subject, typed by hand until the file reader is ready.
	graph := map[string][]string{}
	addTunnel(graph, "0", "2")
	addTunnel(graph, "2", "3")
	addTunnel(graph, "3", "1")

	farm := Farm{
		Ants:  3,
		Start: "0",
		End:   "1",
		Graph: graph,
	}

	path := bfs(farm.Graph, farm.Start, farm.End)
	if path == nil {
		fmt.Println("ERROR: invalid data format, no path between start and end")
		return
	}

	for _, line := range moveAnts(farm.Ants, path) {
		fmt.Println(line)
	}
}
