package main

import (
	"sort"
)

// distributeAnts distributes ants across available paths optimally
func distributeAnts(numAnts int, paths []*Path) []int {
	if len(paths) == 0 {
		return nil
	}

	// Sort paths by length (shortest first)
	sort.Slice(paths, func(i, j int) bool {
		return paths[i].Length < paths[j].Length
	})

	//this slice will store the number of ants distributed to each path
	distribution := make([]int, len(paths))
	remainingAnts := numAnts //tracks the remaining ants to distribute

	// First, calculate theoretical minimum turns needed
	minTurns := paths[0].Length - 1 //0 represents the first path(the shortest), -1 represents the turns

	// Distributing ants optimally by sending ants through shortest paths first
	for {
		antsSent := 0
		for i := range paths {
			if paths[i].Length-1+distribution[i] < minTurns {
				if antsSent < remainingAnts {
					distribution[i]++
					antsSent++
				}
			}
		}

		if antsSent == 0 || remainingAnts == 0 {
			break
		}
		remainingAnts -= antsSent
	}

	// Distribute remaining ants if the previous distribution was not enough
	for remainingAnts > 0 {
		for i := range paths {
			if remainingAnts > 0 && (distribution[i] == 0 || paths[i].Length-1+distribution[i] <= minTurns) {
				distribution[i]++
				remainingAnts--
			}
		}
		if remainingAnts > 0 {
			minTurns++
		}
	}

	return distribution
}

// simulateMovement simulates ant movement and returns turns
func simulateMovement(colony *Colony, paths []*Path) []Turn {
	if len(paths) == 0 {
		return nil
	}

	// Distribute ants across paths
	antDistribution := distributeAnts(colony.NumAnts, paths)

	// Initialize ants
	ants := make([]*Ant, colony.NumAnts)
	currentAnt := 0

	// Create ants and assign them to paths
	for pathIdx, count := range antDistribution {
		for i := 0; i < count; i++ {
			ants[currentAnt] = &Ant{
				ID:       currentAnt + 1,
				Position: colony.Start,
				Path:     paths[pathIdx],
				PathIdx:  0,
				Done:     false,
			}
			currentAnt++
		}
	}

	// Simulate movements
	turns := make([]Turn, 0)
	for {
		currentTurn := Turn{Moves: make([]Move, 0)}
		antsFinished := 0

		// Track room occupancy and tunnel usage for this turn
		occupiedRooms := make(map[*Room]bool)
		usedTunnels := make(map[string]bool) // Track tunnels used this turn

		for _, ant := range ants {
			if !ant.Done && ant.Position != colony.Start && ant.Position != colony.End {
				occupiedRooms[ant.Position] = true
			}
		}

		// Process each ant in reverse order to prioritize ants that started earlier
		for i := 0; i < len(ants); i++ { 
			ant := ants[i]
			if ant.Done {
				antsFinished++
				continue
			}

			// Try to move ant
			if ant.PathIdx < len(ant.Path.Rooms)-1 {
				currentRoom := ant.Position
				nextRoom := ant.Path.Rooms[ant.PathIdx+1]

				// Create tunnel ID (always order rooms lexicographically for consistency)
				tunnelID := createTunnelID(currentRoom, nextRoom)

				// Check if move is possible
				canMove := true
				if nextRoom != colony.End {
						if occupiedRooms[nextRoom] {
							canMove = false
					}
				}

				if usedTunnels[tunnelID] {
					canMove = false
				}

				if canMove {
					// Update room occupancy and tunnel usage
					if ant.Position != colony.Start && ant.Position != colony.End {
						delete(occupiedRooms, ant.Position)
					}
					if nextRoom != colony.End {
						occupiedRooms[nextRoom] = true
					}
					usedTunnels[tunnelID] = true


					// Move ant
					ant.Position = nextRoom
					ant.PathIdx++

					// Record move
					currentTurn.Moves = append(currentTurn.Moves, Move{
						AntID:    ant.ID,
						RoomName: nextRoom.Name,
					})

					// Check if ant reached end
					if nextRoom == colony.End {
						ant.Done = true
						antsFinished++
					}
				}
			}
		}

		// Sort moves by ant ID for consistent output
		sort.Slice(currentTurn.Moves, func(i, j int) bool {
			return currentTurn.Moves[i].AntID < currentTurn.Moves[j].AntID
		})

		// Add turn if any moves were made
		if len(currentTurn.Moves) > 0 {
			turns = append(turns, currentTurn)
		}

		// Check if all ants reached the end
		if antsFinished == len(ants) {
			break
		}
	}

	return turns
}

// createTunnelID creates a unique identifier for a tunnel between two rooms
func createTunnelID(room1, room2 *Room) string {
	if room1.Name < room2.Name {
		return room1.Name + "-" + room2.Name
	}
	return room2.Name + "-" + room1.Name
}

