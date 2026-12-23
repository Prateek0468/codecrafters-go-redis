package main

import "sync"

type Command struct {
	Name string
	Args []string
}

type SetValue struct {
	Value       string
	ExpiryType  string
	ExpiryValue string
}
type RedisList struct {
	Values []string
}
type RedisStream struct {
	Entries []RedisStreamEntry
}

type RedisStreamEntry struct {
	ID     string
	Values map[string]string
}

var setget = make(map[string]SetValue)
var lists = make(map[string]RedisList)
var streams = make(map[string]RedisStream)
// map where each key is string(map[string]) and each value is a slice of channels([]chan struct{})
var waiters = make(map[string][]chan struct{})
var mu sync.Mutex

func handleCommand(command Command) string {
	cmd := command.Name
	args := command.Args

	switch cmd {
	case "ECHO":
		return ECHO(args)
	case "PING":
		return PING(args)
	case "SET":
		return SET(args)
	case "GET":
		return GET(args)
	case "RPUSH":
		return RPUSH(args)
	case "LPUSH":
		return LPUSH(args)
	case "LLEN":
		return LLEN(args)
	case "LPOP":
		return LPOP(args)
	case "BLPOP":
		return BLPOP(args)
	case "LRANGE":
		return LRANGE(args)
	case "TYPE":
		return TYPE(args)
	case "XADD":
		return XADD(args)
	default:
		return makeError("invalid command")
	}
}
