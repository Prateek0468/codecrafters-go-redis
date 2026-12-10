package main

import (
	"fmt"
	"strconv"
	"strings"
)


func parser(input string) Command {
	lines := strings.Fields(input)

	fmt.Println(lines)
	if len(lines) < 2 || !strings.HasPrefix(lines[0], "*") {
			return Command{}
	}

	count, err := strconv.Atoi(lines[0][1:])
	if err != nil {
			return Command{}
	}

	values := make([]string, 0, count)

	fmt.Println(count, values, " from parser before for ")

	for i := 1; i < len(lines)-1; i += 2 {
			if !strings.HasPrefix(lines[i], "$") {
					return Command{}
			}

			values = append(values, lines[i+1])
	}

	fmt.Println(count, values, " from parser after for ")

	if len(values) != count || count == 0 {
			return Command{}
	}

	return Command{
			Name: strings.ToUpper(values[0]),
			Args: values[1:],
	}
}