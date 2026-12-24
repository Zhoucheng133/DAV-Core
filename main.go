package main

import (
	"flag"
	"fmt"
	"os"
)

type userFlags []User

func (u *userFlags) String() string {
	return fmt.Sprintf("%v", []User(*u))
}

func (u *userFlags) Set(value string) error {
	parsed, err := parseUserSpec(value)
	if err != nil {
		return err
	}
	*u = append(*u, parsed)
	return nil
}

func main() {
	var (
		port     string
		dir      string
		readOnly bool
		users    userFlags
	)

	flag.StringVar(&port, "p", "", "port to listen on")
	flag.StringVar(&port, "port", "", "port to listen on")
	flag.StringVar(&dir, "d", "", "directory to share")
	flag.StringVar(&dir, "dir", "", "directory to share")
	flag.BoolVar(&readOnly, "r", false, "make the share read-only, including anonymous access")
	flag.BoolVar(&readOnly, "readonly", false, "make the share read-only, including anonymous access")
	flag.Var(&users, "u", "user in the form username:password[:readonly] (repeatable)")
	flag.Var(&users, "user", "user in the form username:password[:readonly] (repeatable)")

	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s -p <port> -d <dir> [--readonly] [-u <username:password[:readonly]>]...\n", os.Args[0])
		fmt.Fprintln(flag.CommandLine.Output(), "\nOptions:")
		flag.PrintDefaults()
		fmt.Fprintln(flag.CommandLine.Output(), "\nExample:")
		fmt.Fprintln(flag.CommandLine.Output(), "  server -p 8080 -d /Users/demo/documents --readonly")
		fmt.Fprintln(flag.CommandLine.Output(), "  server -p 8080 -d /Users/demo/documents -u root:123456 -u Andy:123456:readonly")
	}

	flag.Parse()

	if port == "" {
		fmt.Fprintln(os.Stderr, "Error: -p/--port is required")
		os.Exit(1)
	}
	if dir == "" {
		fmt.Fprintln(os.Stderr, "Error: -d/--dir is required")
		os.Exit(1)
	}

	cfg := Config{Port: port, Dir: dir, Users: users, ReadOnly: readOnly}
	if err := Serve(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("\nServer stopped")
}
