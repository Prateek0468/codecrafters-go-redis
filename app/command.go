package main

import (
	"fmt"
	"strconv"
	"time"
	"sync"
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
var waiters = make(map[string][]chan struct{})
var mu sync.Mutex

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

			mu.Lock()

			if len(waiters[key]) > 0 {
					ch := waiters[key][0]
					waiters[key] = waiters[key][1:]
					close(ch)
			}

			mu.Unlock()

			return makeInteger(len(list.Values))
		case "LPUSH":
			key := args[0]
			list := lists[key]
			
			for _, val := range args[1:] {
				list.Values = append([]string{val}, list.Values...)
			}
			lists[key] = list

			mu.Lock()

			if len(waiters[key]) > 0 {
					ch := waiters[key][0]
					waiters[key] = waiters[key][1:]
					close(ch)
			}

			mu.Unlock()

			return makeInteger(len(list.Values))
		case "LLEN":
			key := args[0]
			list := lists[key]
			return makeInteger(len(list.Values))
		case "LPOP":
			key := args[0]
			list := lists[key]

			if len(list.Values) == 0 {
				return "$-1\r\n"
			}

			if len(args) == 1 {
				value := list.Values[0]
				list.Values = list.Values[1:]

				lists[key] = list
				return makeBulkString(value)
			}
			
			lpopval, _ := strconv.Atoi(args[1])

			if lpopval > len(list.Values) {
				lpopval = len(list.Values)
		}

			values := list.Values[:lpopval]

			list.Values = list.Values[lpopval:]
			lists[key] = list
			return makeArray(values)

		case "BLPOP":
			key := args[0]
			timer, err := strconv.ParseFloat(args[1], 64)
			if err != nil || timer < 0 {
					return makeError("invalid timeout")
			}			
			
			mu.Lock()

			list := lists[key]
			// check if list already has elements
			if len(list.Values) > 0 {
				value := list.Values[0]
				list.Values = list.Values[1:]
				lists[key] = list
				mu.Unlock()

				return makeArray([]string{key, value})
			}
			
			// register this client as a waiter
			ch := make(chan struct{})
			waiters[key] = append(waiters[key], ch)
			mu.Unlock()

			// wait indefinitely or until timeout
			if timer == 0 {
				<-ch
			} else {
				select {
				case <-ch:
				case <-time.After(time.Duration(timer * float64(time.Second))):
					mu.Lock()
					for i, waiter := range waiters[key] {
						if waiter == ch {
							waiters[key] = append(waiters[key][:i], waiters[key][i + 1:]...)
							break
						}
					}
					mu.Unlock()

					return "$-1\r\n"
				}
			}

			mu.Lock()
			defer mu.Unlock()
			list = lists[key]
			if len(list.Values) == 0 {
				return "$-1\r\n"
			}
			value := list.Values[0]
			list.Values = list.Values[1:]
			lists[key] = list

			return makeArray([]string{key, value})
		case "LRANGE":
			return lrange(args)
		default: 
			return makeError("invalid command")
		}
}

func lrange(args []string) string {
	list := lists[args[0]]

	start, _ := strconv.Atoi(args[1])
	stop, _ := strconv.Atoi(args[2])


	n := len(list.Values)

	if start < 0 {
		start += n
	}

	if stop < 0 {
		stop += n
	}


	if start < 0 {
		start = 0
	}

	if stop >= n {
		stop = n - 1
	}


	if start >= n || start > stop {
		return makeArray([]string{})
	}

	return makeArray(list.Values[start : stop + 1])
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

func makeArray(values []string) string {
	response := fmt.Sprintf("*%d\r\n", len(values))

	for _, val := range values {
			response += makeBulkString(val)
	}

	return response
}