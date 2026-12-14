package main

import (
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
			if len(args) > 2 {
				return setExpiry(args)
			} else {
				setget[args[0]] = SetValue{Value: args[1]}
				return makeSimpleString("OK")
			}
		case "GET":
			val, ok := setget[args[0]]
			if !ok {
				return "$-1\r\n"
			}
			
			return getExpiry(val, args)
		default: 
			return makeError("invalid command")
		}
}

// set expiry
func setExpiry(args []string) string {
	expiryMs, err := strconv.ParseInt(args[3], 10, 64)
	if err != nil {
		return makeError("invalid expiry value")
	}

	expiresAt := time.Now().Add(time.Duration(expiryMs) * time.Millisecond)
	setget[args[0]] = SetValue{
		Value: args[1], 
		ExpiryType: args[2], 
		ExpiryValue: strconv.FormatInt(expiresAt.UnixMilli(), 10),
	}

	return makeSimpleString("OK")
}


func getExpiry(val SetValue, args []string) string {
	if val.ExpiryType != "" {
		expCheck := checkExpiry(val)
		if expCheck {
			delete(setget, args[0])
			return "$-1\r\n"
		}
	}

	return makeBulkString(val.Value)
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