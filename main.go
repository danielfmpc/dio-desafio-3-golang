package main

import (
	"fmt"
	"time"
)

func ping(p chan string) {
	for {
		p <- "PING"
		time.Sleep(time.Second)
	}
}

func pong(p chan string) {
	for {
		p <- "PONG"
		time.Sleep(time.Second)
	}
}

func printer(pingChan, pongChan chan string) {
	for {
		fmt.Println(<-pingChan)
		fmt.Println(<-pongChan)
	}
}

func main() {
	pi := make(chan string)
	po := make(chan string)

	go ping(pi)
	go pong(po)
	go printer(pi, po)

	var input string
	fmt.Scanln(&input)
}
