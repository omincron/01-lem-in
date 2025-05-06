package colony

import (
	"fmt"
	"log"
	"strconv"
	"strings"
)

// containsDigit checks if the input string contains any digit.
func containsDigit(str string) bool {
	return strings.ContainsAny(str, "0123456789")
}

// addRoom adds a new room to the colony using the input string in the format: "RoomName X Y".
// Returns an error if the input is invalid or the room already exists.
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
		return fmt.Errorf("invalid X coordinate: %v", err)
	}

	y, err := strconv.Atoi(parts[2])
	if err != nil {
		return fmt.Errorf("invalid Y coordinate: %v", err)
	}

	c.Rooms = append(c.Rooms, &Room{Name: name, X: x, Y: y})
	return nil
}

// roomExists checks if a room with the given name exists in the list of rooms.
func roomExists(rooms []*Room, name string) bool {
	for _, r := range rooms {
		if name == r.Name {
			return true
		}
	}
	return false
}

// addTunnel connects two rooms in the colony with a tunnel.
// Returns an error if either room does not exist or the tunnel already exists.
func (c *Colony) addTunnel(roomA, roomB string) error {
	a := c.findRoomByName(roomA)
	b := c.findRoomByName(roomB)

	switch {
	case a == nil || b == nil:
		return fmt.Errorf("invalid tunnel from %v to %v", roomA, roomB)
	case roomExists(a.ConnectedList, roomB) || roomExists(b.ConnectedList, roomA):
		return fmt.Errorf("tunnel already exists from %v to %v", roomA, roomB)
	default:
		a.ConnectedList = append(a.ConnectedList, b)
		b.ConnectedList = append(b.ConnectedList, a)
	}
	return nil
}

// findRoomByName retrieves a room by its name from the colony.
// Returns the room if found, otherwise nil.
func (c *Colony) findRoomByName(name string) *Room {
	for _, r := range c.Rooms {
		if name == r.Name {
			return r
		}
	}
	return nil
}

// initializeStartEndRooms assigns the start and end rooms in the colony.
// Ensures the rooms exist and are connected to other rooms.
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
