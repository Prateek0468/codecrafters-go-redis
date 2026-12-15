package main

import (
	"fmt"
	"strconv"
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

type RedisList struct {
	Values []string
}

var setget = make(map[string]SetValue)
var lists = make(map[string]RedisList)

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
		case "RPUSH":
			if len(args) < 2 {
				return makeError("invalid no. of arguments")
			}
			key := args[0]
			list := lists[key]
			list.Values = append(list.Values, args[1:]...)
			lists[key] = list

			return makeInteger(len(list.Values))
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

func makeInteger(n int) string {
	return fmt.Sprintf(":%d\r\n", n)
}
