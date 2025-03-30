package colony

import (
	"fmt"
	"log"
	"strconv"
	"strings"
)

// containsDigit checks if the input string contains any digit.
// It returns true if the string contains at least one digit, otherwise false.
func containsDigit(str string) bool {
	return strings.ContainsAny(str, "0123456789")
}

// addRoom adds a new room to the colony using the given input string.
// The input string should have the format: "RoomName X Y" where X and Y are coordinates.
// It returns an error if the room input is invalid or if a room with the same name already exists.
func (c *Colony) addRoom(input string) error {
	parts := strings.Fields(input)

	if len(parts) < 3 {
		log.Fatal("invalid room input")
	}

	name := parts[0]
	if roomExists(c.Rooms, name) {
		return fmt.Errorf("room already exists: %v", name)
	}

	x, err := strconv.Atoi(parts[1])
	if err != nil {
		return fmt.Errorf("coordinates error X: %v", err)
	}

	y, err := strconv.Atoi(parts[2])
	if err != nil {
		return fmt.Errorf("coordinates error Y: %v", err)
	}

	c.Rooms = append(c.Rooms, &Room{Name: name, X: x, Y: y})
	return nil
}

// roomExists checks if a room with the specified name exists in the given list of rooms.
// It returns true if the room exists, otherwise false.
func roomExists(rooms []*Room, name string) bool {
	for _, r := range rooms {
		if name == r.Name {
			return true
		}
	}
	return false
}

// addTunnel connects two rooms in the colony with a tunnel.
// It returns an error if either of the rooms does not exist, or if the tunnel already exists.
func (c *Colony) addTunnel(roomA, roomB string) error {
	a := c.findRoomByName(roomA)
	b := c.findRoomByName(roomB)

	switch {
	case a == nil, b == nil:
		return fmt.Errorf("invalid tunnel from %v to %v", roomA, roomB)
	case roomExists(a.ConnectedList, roomB), roomExists(b.ConnectedList, roomA):
		return fmt.Errorf("ERROR: invalid data format, tunnel already exists from %v to %v", roomA, roomB)

	default:
		a.ConnectedList = append(a.ConnectedList, b)
		b.ConnectedList = append(b.ConnectedList, a)
	}
	return nil
}

// findRoomByName retrieves a room by its name from the colony.
// It returns the room if found, otherwise returns nil.
func (c *Colony) findRoomByName(name string) *Room {
	for _, r := range c.Rooms {
		if name == r.Name {
			return r
		}
	}
	return nil
}

// initializeStartEndRooms assigns the start and end rooms in the colony based on the provided file data.
// It ensures that the start and end rooms exist and are connected to other rooms.
// Returns an error if any of the conditions are not met.
func initializeStartEndRooms(fd *FileData, c *Colony) error {
	c.Start = c.findRoomByName(fd.Start)
	if c.Start == nil {
		log.Fatal("missing start room")
	}

	if len(c.Start.ConnectedList) == 0 {
		log.Fatal("start room is disconnected")
	}

	c.End = c.findRoomByName(fd.End)
	if c.End == nil {
		log.Fatal("missing end room")
	}

	if len(c.End.ConnectedList) == 0 {
		log.Fatal("end room is disconnected")
	}
	return nil
}

