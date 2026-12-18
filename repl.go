package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print(" > ")

		scanner.Scan()
		text := scanner.Text()

		cleanedInput := parseInput(text)

		if len(cleanedInput) == 0 {
			continue
		}

		inputCommand := cleanedInput[0]

		availableCommands := getCommands()

		command, ok := availableCommands[inputCommand]
		if !ok {
			fmt.Println("invalid command")
			continue
		}

		command.callback()

	}
}

type command struct {
	name        string
	description string
	callback    func()
}

func getCommands() map[string]command {
	return map[string]command{
		"help": {
			name:        "help",
			description: "Displays information about the tool",
			callback:    callbackHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exits the tool",
			callback:    callbackExit,
		},
	}
}

func parseInput(input string) []string {
	lowerStrings := strings.ToLower(input)
	words := strings.Fields(lowerStrings)
	return words
}
