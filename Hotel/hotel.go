package Hotel

import "fmt"

type Room struct {
	RoomNumber    int
	Type          string
	PricePerNight float64
	IsOccupied    bool
}

type Hotel struct {
	Rooms map[int]*Room
}

func NewHotel() *Hotel {
	return &Hotel{Rooms: make(map[int]*Room)}
}

func (h *Hotel) AddRoom(roomNumber int, roomType string, price float64) {
	if _, exists := h.Rooms[roomNumber]; exists {
		fmt.Println("Room already exists!")
		return
	}

	h.Rooms[roomNumber] = &Room{
		RoomNumber:    roomNumber,
		Type:          roomType,
		PricePerNight: price,
		IsOccupied:    false,
	}

	fmt.Println("Room added!")
}

func (h *Hotel) CheckIn(roomNumber int) {
	room, ok := h.Rooms[roomNumber]
	if !ok {
		fmt.Println("Room not found!")
		return
	}
	if room.IsOccupied {
		fmt.Println("Room is already occupied!")
		return
	}

	room.IsOccupied = true
	fmt.Println("Checked in!")
}

func (h *Hotel) CheckOut(roomNumber int) {
	room, ok := h.Rooms[roomNumber]
	if !ok {
		fmt.Println("Room not found!")
		return
	}
	if !room.IsOccupied {
		fmt.Println("Room is already occupied!")
		return
	}

	room.IsOccupied = false
	fmt.Println("Checked out!")
}

func (h *Hotel) ListVacantRooms() {
	fmt.Println("Available rooms:")
	found := false
	for _, room := range h.Rooms {
		if !room.IsOccupied {
			fmt.Println(room.RoomNumber, room.Type, room.PricePerNight)
			found = true
		}
	}
	if !found {
		fmt.Println(" Available rooms is not found")
	}
}

func RunHotel() {
	hotel := NewHotel()

	for {
		fmt.Println("\nHOTEL")
		fmt.Println("1. Add room")
		fmt.Println("2. Check in")
		fmt.Println("3. Check out")
		fmt.Println("4. List available rooms")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		var choice int
		fmt.Scanln(&choice)

		if choice == 0 {
			return
		}

		switch choice {
		case 1:
			var num int
			var roomType string
			var price float64

			fmt.Print("Room Number: ")
			fmt.Scanln(&num)
			fmt.Print("Room Type: ")
			fmt.Scanln(&roomType)
			fmt.Print("Price Per Night: ")
			fmt.Scanln(&price)

			hotel.AddRoom(num, roomType, price)

		case 2:
			var num int
			fmt.Print("Room Number: ")
			fmt.Scanln(&num)
			hotel.CheckIn(num)

		case 3:
			var num int
			fmt.Print("Room Number: ")
			fmt.Scanln(&num)
			hotel.CheckOut(num)

		case 4:
			hotel.ListVacantRooms()

		default:
			fmt.Println("Invalid choice!")
		}
	}
}
