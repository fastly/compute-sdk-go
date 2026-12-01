// Command backend is a native HTTP/1.1 server for the reason_phrase test.
// It writes raw status lines, which net/http cannot do.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net"
	"strings"
)

var phrases = map[string]string{
	"/custom": "Alright",
	"/empty":  "",
}

func main() {
	addr := flag.String("addr", "127.0.0.1:23457", "listen address")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go serve(conn)
	}
}

func serve(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)

	line, err := r.ReadString('\n')
	if err != nil {
		return
	}
	for {
		h, err := r.ReadString('\n')
		if err != nil {
			return
		}
		if h == "\r\n" || h == "\n" {
			break
		}
	}

	var path string
	if f := strings.Fields(line); len(f) >= 2 {
		path = f[1]
	}
	phrase, ok := phrases[path]
	status := 200
	if !ok {
		status, phrase = 404, "Not Found"
	}
	fmt.Fprintf(conn, "HTTP/1.1 %d %s\r\nContent-Length: 0\r\nConnection: close\r\n\r\n", status, phrase)
}
