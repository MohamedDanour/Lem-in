package main

import "fmt"

func addTunnel(graph map[string][]string, a string, b string) {
	graph[a] = append(graph[a], b)
	graph[b] = append(graph[b], a)
}

func bfs(graph map[string][]string, start string) {
	// put the start in the queue and mark it as visited
	queue := []string{start}
	visited := map[string]bool{start: true}
	for len(queue) != 0 {
		room := queue[0]
		queue = queue[1:]
		fmt.Println("checking room", room)
		for _, neighbor := range graph[room] { // FIX 1
			if visited[neighbor] { // FIX 2
				continue
			} else {
				queue = append(queue, neighbor) // FIX 2
				visited[neighbor] = true        // FIX 3
			}

		}

	}
}

func main() {
	graph := map[string][]string{} // empty map no rooms for now
	addTunnel(graph, "0", "2")
	addTunnel(graph, "0", "3")
	addTunnel(graph, "2", "1")
	addTunnel(graph, "3", "1")
	addTunnel(graph, "2", "3")
	fmt.Println(graph)
	bfs(graph, "0")
}
