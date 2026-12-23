package main

import (
	"fmt"
	"strconv"
)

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
