package main

// Farm holds everything the program knows about the colony.
// The file reader fills it, and the path finder reads it.
type Farm struct {
	Ants  int
	Start string
	End   string
	Graph map[string][]string
}

// addTunnel connects two rooms in both directions,
// because ants can walk a tunnel either way.
func addTunnel(graph map[string][]string, a string, b string) {
	graph[a] = append(graph[a], b)
	graph[b] = append(graph[b], a)
}
