package colony

type Colony struct {
	Rooms []*Room
	Start *Room
	End   *Room
}

type Room struct {
	Name          string
	X             int
	Y             int
	ConnectedList []*Room
}