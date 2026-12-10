package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// opens a tcp connection on the given port
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	for {
	// wait for the incoming client connection
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleConnection(conn)
	}
}


func handleConnection(connection net.Conn) {
	for {
		// making a slice(think of it as a list) of bytes
		buf := make([]byte, 1024)

		n, err := connection.Read(buf);
		// fmt.Println(n, string(buf), " this is the data")
		if err != nil {
			fmt.Println("Something went wrong while writing")
			break
		}
		
		// only take the bytes that are written out of 1024
		data := parser(string(buf[:n]))
		// cmd := dispatch(data)
		fmt.Println(data, " parser data")
		output := handleCommand(data)

		connection.Write([]byte(output))
	}
}
