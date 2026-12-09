package main

import (
	"strconv"
	"strings"
)


func parser(input string) Command {
	lines := strings.Split(input, "\r\n")

	if len(lines) < 2 || !strings.HasPrefix(lines[0], "*") {
			return Command{}
	}

	count, err := strconv.Atoi(lines[0][1:])
	if err != nil {
			return Command{}
	}

	values := make([]string, 0, count)

	for i := 1; i < len(lines)-1; i += 2 {
			if !strings.HasPrefix(lines[i], "$") {
					return Command{}
			}

			values = append(values, lines[i+1])
	}

	if len(values) != count || count == 0 {
			return Command{}
	}

	return Command{
			Name: strings.ToUpper(values[0]),
			Args: values[1:],
	}
}