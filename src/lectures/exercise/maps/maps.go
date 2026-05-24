//--Summary:
//  Create a program to display server status. The server statuses are
//  defined as constants, and the servers are represented as strings
//  in the `servers` slice.
//
//--Requirements:
//* Create a function to print server status displaying:
//  - number of servers
//  - number of servers for each status (Online, Offline, Maintenance, Retired)
//* Create a map using the server names as the key and the server status
//  as the value
//* Set all of the server statuses to `Online` when creating the map

package main

import (
	"fmt"
)

const (
	Online      = 0
	Offline     = 1
	Maintenance = 2
	Retired     = 3
)

func printServerStatus(servers map[string]int) {
	fmt.Println("\nThere are", len(servers), "servers")

	stats := make(map[int]int)
	for _, status := range servers {
		switch status {
		case Online:
			stats[Online] += 1
		case Offline:
			stats[Offline] += 1
		case Maintenance:
			stats[Maintenance] += 1
		case Retired:
			stats[Retired] += 1
		default:
			panic("unhandled server status")
		}
	}
	fmt.Println("These are number of servers per status")
	for status, amount := range stats {
		switch status {
		case 0:
			fmt.Println("Online:", amount)
		case 1:
			fmt.Println("Offline", amount)
		case 2:
			fmt.Println("Maintenance", amount)
		case 3:
			fmt.Println("Retired", amount)
		}
	}
}

//* After creating the map, perform the following actions:
//  - call display server info function
//  - change server status of `darkstar` to `Retired`
//  - change server status of `aiur` to `Offline`
//  - call display server info function
//  - change server status of all servers to `Maintenance`
//  - call display server info function

func main() {
	servers := map[string]int{
		"darkstar": Online,
		"aiur":     Online,
		"omicron":  Online,
		"w359":     Online,
		"baseline": Online,
	}

	printServerStatus(servers)

	servers["darkstar"] = Retired
	servers["aiur"] = Offline

	printServerStatus(servers)

	servers["darkstar"] = Maintenance
	servers["aiur"] = Maintenance
	servers["omicron"] = Maintenance
	servers["w359"] = Maintenance
	servers["baseline"] = Maintenance

	printServerStatus(servers)

}
