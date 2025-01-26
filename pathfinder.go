package main

import (
	"sort"
)

// findPaths finds multiple non-overlapping paths from start to end
func findPaths(colony *Colony) []*Path {
	// Find all possible paths first
	allPaths := findAllPaths(colony)

	// Sort paths by length in ascending order
	sort.Slice(allPaths, func(i, j int) bool {
		return allPaths[i].Length < allPaths[j].Length
	})

	// Try each path combination
	bestPaths := make([]*Path, 0) 
	minTotalLength := -1 

	// here we define a recursive function tryPaths
	var tryPaths func(int, []*Path, map[*Room]bool)

	tryPaths = func(index int, currentPaths []*Path, used map[*Room]bool) {
		
		if index >= len(allPaths) {
			// If the current combination is better than the best so far
			if len(currentPaths) > len(bestPaths) ||
			//or if the current combination is the same length as the best so far but has a shorter total length
				(len(currentPaths) == len(bestPaths) && getTotalLength(currentPaths) < minTotalLength) {
					//then update the best paths and the minimum total length
				bestPaths = make([]*Path, len(currentPaths))
				copy(bestPaths, currentPaths) //copy the current paths to the best paths 
				minTotalLength = getTotalLength(currentPaths) //renew the minimum total length
			}
			
			return
		}
		
		// Skip this path
		tryPaths(index+1, currentPaths, used)

		// Try to add this path
		path := allPaths[index]
		canAdd := true
		for _, room := range path.Rooms[1 : len(path.Rooms)-1] {
			if used[room] { //if the room is already used, then we cannot add this path
				canAdd = false
				break
			}
		}
		//if we can add the path..
		if canAdd {
			// Mark rooms as used
			newUsed := make(map[*Room]bool) //create a new map to store the used rooms
			for k, v := range used { 
				newUsed[k] = v //copying the used rooms to the new map
			}
			for _, room := range path.Rooms[1 : len(path.Rooms)-1] { 
				newUsed[room] = true //mark the rooms in the path as used
			}

			newPaths := append([]*Path{}, currentPaths...) 
			newPaths = append(newPaths, path) 
			tryPaths(index+1, newPaths, newUsed) 
		}
	}
	
	tryPaths(0, []*Path{}, make(map[*Room]bool))
	return bestPaths
}

// findAllPaths finds all possible paths from start to end
func findAllPaths(colony *Colony) []*Path {
	result := make([]*Path, 0) 
	visited := make(map[*Room]bool) 
	
	//declare a recursive function dfs
	var dfs func(*Room, []*Room)
	
	dfs = func(current *Room, path []*Room) {
		//if the current room is the end room ...
		if current == colony.End {
			//if yes then create a new path object
			newPath := &Path{
				Rooms:  make([]*Room, len(path)),
				Length: len(path) - 1, 
			}
			copy(newPath.Rooms, path)
			//and add the path to the result
			result = append(result, newPath)
			return
		}

		visited[current] = true //current room is marked as visited
		for _, next := range current.Connections { //range over the connections of the current room
			//if the next room is not visited yet..
			if !visited[next] {
				//it will visit the next room and add it to the path
				dfs(next, append(append([]*Room{}, path...), next))
			}
		}
		//if all the rooms are visited, then the current room is marked as not visited
		visited[current] = false
	}

	// Start DFS from start room
	dfs(colony.Start, []*Room{colony.Start})

	return result
	
}

//calculates the total length of the paths
func getTotalLength(paths []*Path) int {
	total := 0
	for _, path := range paths {
		total += path.Length 
	}
	return total
}
