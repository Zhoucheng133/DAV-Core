package main

import "C"

import (
	"fmt"
	"os"
)

//export StartServer
func StartServer(port *C.char, path *C.char, users *C.char) {
	parsed, err := parseUsersJSON(C.GoString(users))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
		return
	}

	cfg := Config{
		Port:  C.GoString(port),
		Dir:   C.GoString(path),
		Users: parsed,
	}
	if err := Start(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
	}
}

//export StopServer
func StopServer() {
	if err := Stop(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to stop server: %v\n", err)
		return
	}
	fmt.Println("Server stopped")
}
