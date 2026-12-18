package main

import "fmt"

func callbackHelp() {
	commands := getCommands()

	fmt.Println("\n-------------------------")
	for _, command := range commands {
		fmt.Printf(" - %s: %s\n", command.name, command.description)
	}

	fmt.Println("-------------------------")
}
