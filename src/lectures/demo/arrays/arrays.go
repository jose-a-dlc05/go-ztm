package main

import "fmt"

type Room struct {
	name    string
	cleaned bool
}

func checkRoomCleanliness(rooms [4]Room) {
	for i := 0; i < len(rooms); i++ {
		room := rooms[i] // Always make a copy of iterator
		if room.cleaned {
			fmt.Println(room.name, " is cleaned")
		} else {
			fmt.Println(room.name, " is dirty")
		}
	}
}

func main() {

	rooms := [...]Room{
		{name: "Office"},
		{name: "Warehouse"},
		{name: "Reception"},
		{name: "Ops"},
	}

	checkRoomCleanliness(rooms)

	fmt.Println("Performing cleaning...")
	rooms[2].cleaned = true
	rooms[3].cleaned = true

	checkRoomCleanliness(rooms)
}
