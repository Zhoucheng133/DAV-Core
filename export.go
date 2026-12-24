package main

// #include <stdlib.h>
import "C"

import (
	"fmt"
	"os"
	"unsafe"
)

//export StartServer
func StartServer(port *C.char, path *C.char, users *C.char) {
	if message := StartServerWithOptions(port, path, users, 0); message != nil {
		fmt.Fprintf(os.Stderr, "Failed to start server: %s\n", C.GoString(message))
		FreeServerError(message)
	}
}

//export StartServerWithOptions
func StartServerWithOptions(port, path, users *C.char, readOnly C.int) *C.char {
	parsed, err := parseUsersJSON(C.GoString(users))
	if err != nil {
		return C.CString(err.Error())
	}
	cfg := Config{
		Port:     C.GoString(port),
		Dir:      C.GoString(path),
		Users:    parsed,
		ReadOnly: readOnly != 0,
	}
	if err := Start(cfg); err != nil {
		return C.CString(err.Error())
	}
	return nil
}

//export FreeServerError
func FreeServerError(message *C.char) {
	C.free(unsafe.Pointer(message))
}

//export StopServer
func StopServer() {
	if err := Stop(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to stop server: %v\n", err)
		return
	}
	fmt.Println("Server stopped")
}
