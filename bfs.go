package main

// bfs finds the shortest path from start to end.
// It returns the rooms in walking order, for example [0 2 1],
// or nil if there is no way to reach the end.
func bfs(graph map[string][]string, start string, end string) []string {
	queue := []string{start}
	visited := map[string]bool{start: true}
	cameFrom := map[string]string{} // new room -> the room it was found from

	for len(queue) != 0 {
		room := queue[0]
		queue = queue[1:]

		if room == end {
			return buildPath(cameFrom, start, end)
		}

		for _, neighbor := range graph[room] {
			if visited[neighbor] {
				continue
			}
			queue = append(queue, neighbor)
			visited[neighbor] = true
			cameFrom[neighbor] = room
		}
	}
	return nil // the queue ran out before we reached the end
}

// buildPath walks backwards from end to start using cameFrom,
// then flips the result so it reads from start to end.
func buildPath(cameFrom map[string]string, start string, end string) []string {
	backwards := []string{end}
	room := end
	for room != start {
		room = cameFrom[room]
		backwards = append(backwards, room)
	}

	path := []string{}
	for i := len(backwards) - 1; i >= 0; i-- {
		path = append(path, backwards[i])
	}
	return path
}
