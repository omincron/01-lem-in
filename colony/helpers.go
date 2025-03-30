package colony

import (
	"fmt"
	"log"
	"strconv"
	"strings"
)

func containsNumber(str string) bool {
	return strings.ContainsAny(str, "0123456789")
}

func (c *Colony) CreateRoom(input string) error {
	parts := strings.Fields(input)

	if len(parts) < 3 {
		log.Fatal("invalid room input")
	}

	name := parts[0]
	if Contains(c.Rooms, name) {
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

func Contains(rooms []*Room, name string) bool {
	for _, r := range rooms {
		if name == r.Name {
			return true
		}
	}
	return false
}

func (c *Colony) CreateTunnel(roomA, roomB string) error {
	a := c.GetRoom(roomA)
	b := c.GetRoom(roomB)

	switch {
	case a == nil, b == nil:
		return fmt.Errorf("invalid tunnel from %v to %v", roomA, roomB)
	case Contains(a.ConnectedList, roomB), Contains(b.ConnectedList, roomA):
		return fmt.Errorf("ERROR: invalid data format, tunnel already exists from %v to %v", roomA, roomB)

	default:
		a.ConnectedList = append(a.ConnectedList, b)
		b.ConnectedList = append(b.ConnectedList, a)
	}
	return nil
}

func (c *Colony) GetRoom(name string) *Room {
	for _, r := range c.Rooms {
		if name == r.Name {
			return r
		}
	}
	return nil
}

func setStartEnd(fd *FileData, c *Colony) error {
	c.Start = c.GetRoom(fd.Start)
	if c.Start == nil {
		log.Fatal("missing start room")
	}

	if len(c.Start.ConnectedList) == 0 {
		log.Fatal("start room is disconnected")
	}

	c.End = c.GetRoom(fd.End)
	if c.End == nil {
		log.Fatal("missing end room")
	}

	if len(c.End.ConnectedList) == 0 {
		log.Fatal("end room is disconnected")
	}
	return nil
}