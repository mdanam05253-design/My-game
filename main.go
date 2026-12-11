package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

type Player struct {
	ID   int
	Wood int
}

var (
	mu      sync.Mutex
	players = map[int]*Player{}
	nextID  = 1
)

func main() {
	ln, err := net.Listen("tcp", ":7777")
	if err != nil {
		panic(err)
	}
	fmt.Println("Server চালু: :7777")
	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handle(conn)
	}
}

func handle(conn net.Conn) {
	defer conn.Close()
	mu.Lock()
	p := &Player{ID: nextID}
	nextID++
	players[p.ID] = p
	mu.Unlock()
	fmt.Fprintf(conn, "WELCOME %d\n", p.ID)
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())
		if len(parts) == 0 {
			continue
		}
		mu.Lock()
		switch parts[0] {
		case "GATHER_WOOD":
			p.Wood += 1
			fmt.Fprintf(conn, "OK wood=%d\n", p.Wood)
		default:
			fmt.Fprintf(conn, "ERR অজানা কমান্ড\n")
		}
		mu.Unlock()
	}
	mu.Lock()
	delete(players, p.ID)
	mu.Unlock()
}
