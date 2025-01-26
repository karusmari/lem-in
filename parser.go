package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// parseInput reads and validates the input file
func parseInput(filename string) (*Colony, error) {

	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	//making a new object called colony with a map of rooms and a slice to store the raw input
	colony := &Colony{
		Rooms:    make(map[string]*Room),
		RawInput: make([]string, 0),
	}

	//scanner to read the file line by line
	//phase variable indicates which part of the file is being read
	scanner := bufio.NewScanner(file)
	var phase int // 0: ants, 1: rooms, 2: links
	var nextCommand string

	// Read number of ants
	if !scanner.Scan() { //if there is an error reading the file then it will return an error
		return nil, fmt.Errorf("ERROR: invalid data format")
	}
	line := scanner.Text() //reads the first line of the file
	colony.RawInput = append(colony.RawInput, line)

	numAnts, err := strconv.Atoi(line)
	if err != nil || numAnts <= 0 {
		return nil, fmt.Errorf("ERROR: invalid data format")
	}
	colony.NumAnts = numAnts
	phase = 1 //this is set to one because nr 1 indicates the rooms

	// Read rooms and links
	for scanner.Scan() { //now it will start reading the rooms 
		line := scanner.Text()
		colony.RawInput = append(colony.RawInput, line)

		// Skip empty lines
		if len(strings.TrimSpace(line)) == 0 { //if the line is empty after trimming spaces, it skips the line
			continue
		}

		// Handle comments and commands
		if strings.HasPrefix(line, "#") { //if the current line starts with "#" then it is a comment
			if line == "##start" || line == "##end" {
				nextCommand = line //if the line is a command then it will be stored in the "nextCommand" variable
				//& it will be used later when parsing room definitions to determine if the room is a start or end room
			} 
			continue
		}

		// Parse room or link
		if !strings.Contains(line, "-") { 
			if phase == 2 {
				return nil, fmt.Errorf("ERROR: invalid data format")
			}
			//calls parseRoom function to handle room definition and resets "nextCommand"
			if err := parseRoom(line, colony, nextCommand); err != nil {
				return nil, err
			}
			nextCommand = ""
		} else { 
			phase = 2
			if err := parseLink(line, colony); err != nil {
				return nil, err
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("ERROR: error reading file: %v", err)
	}

	// calls validateColony function to check if the colony is valid (e.g contains start and end rooms)
	if err := validateColony(colony); err != nil {
		return nil, err
	}

	return colony, nil //returns the populated colony object or an error if something went wrong
}

// parseRoom parses a room line and adds it to the colony
//this is for defining the rooms, checks if the rooms name is valid and if the coordinates are integers
func parseRoom(line string, colony *Colony, command string) error {
	parts := strings.Fields(line)
	if len(parts) != 3 {
		return fmt.Errorf("ERROR: invalid room format")
	}

	name := parts[0]
	//validates that room names do not start with "L" or "#"
	if strings.HasPrefix(name, "L") || strings.HasPrefix(name, "#") {
		return fmt.Errorf("ERROR: invalid room name")
	}

	x, err := strconv.Atoi(parts[1])
	if err != nil {
		return fmt.Errorf("ERROR: invalid room coordinate")
	}

	y, err := strconv.Atoi(parts[2])
	if err != nil {
		return fmt.Errorf("ERROR: invalid room coordinate")
	}

	//creating room object. Connections are initialized as an empty slice
	room := &Room{
		Name:        name,
		X:           x,
		Y:           y,
		Connections: make([]*Room, 0),
	}
	//this will check if the room is a start or end room and set the corresponding flag
	switch command {
	case "##start":
		if colony.Start != nil {
			return fmt.Errorf("ERROR: multiple start rooms")
		}
		room.IsStart = true
		colony.Start = room
	case "##end":
		if colony.End != nil {
			return fmt.Errorf("ERROR: multiple end rooms")
		}
		room.IsEnd = true
		colony.End = room
	}
	//before adding the room to the colony, it checks if the room name is unique
	if _, exists := colony.Rooms[name]; exists {
		return fmt.Errorf("ERROR: duplicate room name")
	}
	//adding the room to the colony using its name as a key
	colony.Rooms[name] = room
	return nil
}

// parseLink parses a link line and adds it to the colony
func parseLink(line string, colony *Colony) error {
	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		return fmt.Errorf("ERROR: invalid link format")
	}

	//this will search for the room in the colony
	//it trimms the spaces and adds the room to the colony
	room1 := colony.Rooms[strings.TrimSpace(parts[0])]
	room2 := colony.Rooms[strings.TrimSpace(parts[1])]

	if room1 == nil || room2 == nil {
		return fmt.Errorf("ERROR: invalid room in link")
	}

	// Check for duplicate links: does the link between these two rooms already exists
	for _, conn := range room1.Connections {
		if conn == room2 { // if there is a connection between the two rooms then it will return nil
			return nil
		}
	}

	// if the link doesn't exists then it adds a bidirectional connection between the two rooms
	room1.Connections = append(room1.Connections, room2)
	room2.Connections = append(room2.Connections, room1)

	return nil
}

// validateColony checks if the colony is valid 
func validateColony(colony *Colony) error {
	if colony.Start == nil {
		return fmt.Errorf("ERROR: invalid data format")
	}
	if colony.End == nil {
		return fmt.Errorf("ERROR: invalid data format")
	}

	return nil
}
