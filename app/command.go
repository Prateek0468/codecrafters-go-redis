package main

import (
	"strconv"
	"strings"
)

type Command struct {
	Name string
	Args []string
}


func dispatch(input string) Command {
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

var setget = make(map[string]string)

func handleCommand(command Command) string {
	cmd := command.Name
	args := command.Args

	switch cmd {
		case "ECHO": 
			return makeBulkString(args[0])
		case "PING":
			return makeSimpleString("PONG")
		case "SET":
			setget[args[0]] = args[1]
			return makeSimpleString("OK")
		case "GET":
			val, ok := setget[args[0]]
			if !ok {
				return "$-1\r\n"
			}
			return makeBulkString(val)
		default: 
			return makeError("invalid command")
		}
}

// returning the answer in proper resp2 format
func makeSimpleString(s string) string {
	return "+" + s + "\r\n"
}

func makeBulkString(s string) string {
	num := len(s)
	return "$" + strconv.Itoa(num) + "\r\n" + s + "\r\n"
}

func makeError(s string) string {
	return "-ERR " + s + "\r\n"
}