// A TCP server that sends back whatever it receives, and a client that tries it.
//
//	go run ./examples/tcpecho Salom
package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

// serve answers every client in its own goroutine, so a slow client doesn't
// keep the others waiting. It stops when the listener is closed.
func serve(listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go func() {
			defer conn.Close()
			io.Copy(conn, conn) // everything read from the client goes back to it
		}()
	}
}

// send sends one line of text to the server and returns the line that comes back.
func send(address, message string) (string, error) {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second)) // don't wait forever

	if _, err := fmt.Fprintln(conn, message); err != nil {
		return "", err
	}
	answer, err := bufio.NewReader(conn).ReadString('\n')
	return strings.TrimSuffix(answer, "\n"), err
}

func main() {
	// The first argument is used as the message.
	message := "Salom"
	if len(os.Args) > 1 {
		message = os.Args[1]
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0") // port 0 means any free port
	if err != nil {
		log.Fatal(err)
	}
	go serve(listener)

	address := listener.Addr().String()
	fmt.Println("Server address:", address)
	answer, err := send(address, message)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Sent:", message)
	fmt.Println("Received:", answer)
}
