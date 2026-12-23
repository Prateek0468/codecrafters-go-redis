package main

import (
	"fmt"
	"strconv"
	"sync"
	"time"
)

type Command struct {
	Name string
	Args []string
}

type SetValue struct {
	Value any
	ExpiryType string
	ExpiryValue string
}

type RedisList struct {
	Values []string
}

var setget = make(map[string]SetValue)
var lists = make(map[string]RedisList)
// map where each key is string(map[string]) and each value is a slice of channels([]chan struct{})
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
					close(ch) // unblocks the <-ch i.e. broadcasts a notification to receivers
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
			return BLPOP(args)
		case "LRANGE":
			return lrange(args)
		case "TYPE":
			_, ok := setget[args[0]]
			if !ok {
				return makeSimpleString("none")
			}
			
			return makeSimpleString("string") 
			
		default: 
			return makeError("invalid command")
		}
}


func BLPOP(args []string) string {
	key := args[0]
	timer, err := strconv.ParseFloat(args[1], 64)
	if err != nil || timer < 0 {
			return makeError("invalid timeout")
	}
	

	// allows only 1 goroutine to make changes
	mu.Lock()
	list := lists[key] // inside the lock because mu;tiple goroutines might read/modify it simultaneously

	// check if list already has elements
	if len(list.Values) > 0 {
		value := list.Values[0]
		list.Values = list.Values[1:]
		lists[key] = list
		mu.Unlock() // lift the lock here

		return makeArray([]string{key, value})
	}

	ch := make(chan struct{})
	waiters[key] = append(waiters[key], ch)
	mu.Unlock() // second unlock because either the above executes or this

	// wait indefinitely unless someone sends to or closes ch
	if timer == 0 {
		<- ch
	} else {
		// wait for either a notif arrives(<- ch) or timeout expires(time.After)
		select {
		// notif received so just start executing after the select
		case <- ch:
		case <- time.After(time.Duration(timer * float64(time.Second))):
			mu.Lock()
			// iterate through all waiting channels
			for i, waiter := range waiters[key] {
				// find the clients channels and remove it from the slice
				if waiter == ch {
					waiters[key] = append(waiters[key][:i], waiters[key][i + 1:]...)
					break
				}
			}

			mu.Unlock()
			// i.e. no notif was received and the timeout expired. 
			return "*-1\r\n"
		}
	}


	mu.Lock()
	// defer executes when the surrounding function returns. It ensures mutex gets unlocked when the function returns, regardless of the return statement
	defer mu.Unlock() 
	// necessary because we need to recheck the list because another go routine might have modified it above. 
	list = lists[key]
	if len(list.Values) == 0 {
		return "$-1\r\n"	
	}
	value := list.Values[0]
	list.Values = list.Values[1:]
	lists[key] = list


	return makeArray([]string{key, value})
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

	value := fmt.Sprint(val.Value)
	return makeBulkString(value)
}

// check the expiry 
func checkExpiry(values SetValue) bool {
	expiresAt, err := strconv.ParseInt(values.ExpiryValue, 10, 64)
	if err != nil {
			return false
	}

	return time.Now().UnixMilli() >= expiresAt
}
