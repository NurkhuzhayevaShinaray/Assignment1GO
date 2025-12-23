package Gym

import "fmt"

type Member interface {
	GetDetails() string
}

type BasicMember struct {
	ID   uint64
	Name string
}

type PremiumMember struct {
	ID   uint64
	Name string
}

func (basic BasicMember) GetDetails() string {
	return "Basic Member: " + basic.Name
}

func (premium PremiumMember) GetDetails() string {
	return "Premium Member: " + premium.Name
}

type Gym struct {
	Members map[uint64]Member
}

func NewGym() *Gym {
	return &Gym{Members: make(map[uint64]Member)}
}

func (g *Gym) AddMember(id uint64, m Member) {
	g.Members[id] = m
	fmt.Println("Member added!")
}

func (g *Gym) ListMembers() {
	fmt.Println("\nGym Members")
	if len(g.Members) == 0 {
		fmt.Println("No members found")
		return
	}

	for id, m := range g.Members {
		fmt.Println(id, "-", m.GetDetails())
	}
}

func RunGym() {
	gym := NewGym()

	for {
		fmt.Println("\nGym Menu")
		fmt.Println("1. Add Basic Member")
		fmt.Println("2. Add Premium Member")
		fmt.Println("3. List Members")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		var input int
		fmt.Scan(&input)

		if input == 0 {
			return
		}

		switch input {
		case 1:
			var id uint64
			var name string
			fmt.Print("Enter member ID: ")
			fmt.Scan(&id)
			fmt.Print("Enter member name: ")
			fmt.Scan(&name)

			gym.AddMember(id, BasicMember{ID: id, Name: name})

		case 2:
			var id uint64
			var name string
			fmt.Print("Enter member ID: ")
			fmt.Scan(&id)
			fmt.Print("Enter member name: ")
			fmt.Scan(&name)

			gym.AddMember(id, PremiumMember{ID: id, Name: name})

		case 3:
			gym.ListMembers()

		default:
			fmt.Println("Invalid input")
		}
	}
}
