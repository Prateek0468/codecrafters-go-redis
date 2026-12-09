package main

import (
	"fmt"
	"strings"
)

type Command struct {
	Name string
	Args []string
}


func parser(input string) Command {
	// this will split the string based on white space
	parts := strings.Fields(input)

	if len(parts) == 0 {
		return Command{}
	}

	return Command{
		Name: strings.ToUpper(parts[0]),
		Args: parts[1:],
	}
}


func handleCommand(command Command) string {
	cmd := command.Name
	args := command.Args

	switch cmd {
		case "ECHO": 
			return args[0]
		case "PING":
			return "PONG " + args[0]
		default: 
			fmt.Println("NO command")
		}

	return "PONG"
}