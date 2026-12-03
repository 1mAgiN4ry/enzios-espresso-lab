package main

import "enzios-espresso-lab/internal/server"

const (
	host = "localhost"
	port = "42069"
)

func main() {
	server.Init_Server(host, port)
}
