package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Command struct {
	Name string
	Args []string
}

type SetValue struct {
	Value string
	ExpiryType string
	ExpiryValue string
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

var setget = make(map[string]SetValue)

func handleCommand(command Command) string {
	cmd := command.Name
	args := command.Args

	switch cmd {
		case "ECHO": 
			return makeBulkString(args[0])
		case "PING":
			return makeSimpleString("PONG")
		case "SET":
			expiryMs, err := strconv.ParseInt(args[3], 10, 64)
			if err != nil {
				fmt.Println(err.Error())
				return makeError("invalid expiry value")
			}

			expiresAt := time.Now().Add(time.Duration(expiryMs) * time.Millisecond)
			setget[args[0]] = SetValue{Value: args[1], ExpiryType: args[2], ExpiryValue: strconv.FormatInt(expiresAt.UnixMilli(), 10)}


			return makeSimpleString("OK")
		case "GET":
			val, ok := setget[args[0]]
			if !ok {
				return "$-1\r\n"
			}

			expCheck := checkExpiry(val)

			if expCheck {
				delete(setget, args[0])
				return "$-1\r\n"
				}
			return makeBulkString(val.Value)
		default: 
			return makeError("invalid command")
		}
}

// check the expiry 
func checkExpiry(values SetValue) bool {
	expiresAt, err := strconv.ParseInt(values.ExpiryValue, 10, 64)
	if err != nil {
			return false
	}

	return time.Now().UnixMilli() >= expiresAt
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