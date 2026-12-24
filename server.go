package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/net/webdav"
)

// User represents a single WebDAV account.
type User struct {
	Name     string `json:"name"`
	Password string `json:"password"`
	ReadOnly bool   `json:"readonly"`
}

// Config holds the settings used to start a WebDAV server.
type Config struct {
	Port     string
	Dir      string
	Users    []User
	ReadOnly bool // Applies to every client, even without authentication.
}

var (
	serverInstance *http.Server
	serverLock     sync.Mutex
)

// Both entry points validate the configuration and bind before reporting success.
func prepare(cfg Config) (*http.Server, net.Listener, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, nil, err
	}

	handler, err := newHandler(cfg)
	if err != nil {
		return nil, nil, err
	}

	serverLock.Lock()
	defer serverLock.Unlock()

	if err := stopLocked(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to stop previous server: %v\n", err)
	}

	// 检查一下端口占用情况
	listener, err := listenPort(cfg.Port)
	if err != nil {
		return nil, nil, err
	}

	srv := &http.Server{Handler: handler}
	serverInstance = srv

	auth := "no authentication required"
	if len(cfg.Users) > 0 {
		auth = fmt.Sprintf("%d user(s)", len(cfg.Users))
	}
	if cfg.ReadOnly {
		auth += ", read-only"
	}
	fmt.Printf("Server started on port %s, sharing %s (%s)\n", cfg.Port, cfg.Dir, auth)

	return srv, listener, nil
}

// 二进制命令行调用，注意会阻塞进程
func Serve(cfg Config) error {
	srv, listener, err := prepare(cfg)
	if err != nil {
		return err
	}
	if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// 仅限动态库调用，另外runtime，不会阻塞
func Start(cfg Config) error {
	srv, listener, err := prepare(cfg)
	if err != nil {
		return err
	}

	go func() {
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		}
	}()

	return nil
}

// 停止服务，仅动态库调用
func Stop() error {
	serverLock.Lock()
	defer serverLock.Unlock()
	return stopLocked()
}

func stopLocked() error {
	if serverInstance == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := serverInstance.Shutdown(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		// Do not leave old writable connections active after a mode change.
		err = serverInstance.Close()
	}
	serverInstance = nil
	return err
}

// 检查配置项
func validateConfig(cfg Config) error {
	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("invalid port %q (expected a number between 1 and 65535)", cfg.Port)
	}
	if strings.TrimSpace(cfg.Dir) == "" {
		return errors.New("directory cannot be empty")
	}
	return validateUsers(cfg.Users)
}

func validateUsers(users []User) error {
	seen := make(map[string]bool, len(users))
	for _, u := range users {
		if strings.TrimSpace(u.Name) == "" {
			return errors.New("user name cannot be empty")
		}
		if u.Password == "" {
			return fmt.Errorf("user %q: password cannot be empty", u.Name)
		}
		if seen[u.Name] {
			return fmt.Errorf("duplicate user %q", u.Name)
		}
		seen[u.Name] = true
	}
	return nil
}

func listenPort(port string) (net.Listener, error) {
	// Check loopback first. On some systems a wildcard listener would
	// otherwise make these probes collide with our own server.
	for _, host := range []string{"127.0.0.1", "::1"} {
		probe, err := net.Listen("tcp", net.JoinHostPort(host, port))
		if err != nil {
			if isAddrInUse(err) {
				return nil, fmt.Errorf("port %s is already in use", port)
			}
			continue
		}
		probe.Close()
	}

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		if isAddrInUse(err) {
			return nil, fmt.Errorf("port %s is already in use", port)
		}
		return nil, fmt.Errorf("cannot listen on port %s: %w", port, err)
	}
	return listener, nil
}

func isAddrInUse(err error) bool {
	return errors.Is(err, syscall.EADDRINUSE) ||
		strings.Contains(strings.ToLower(err.Error()), "address already in use")
}

func newHandler(cfg Config) (http.Handler, error) {
	info, err := os.Stat(cfg.Dir)
	if err != nil {
		return nil, fmt.Errorf("cannot access directory %q: %w", cfg.Dir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", cfg.Dir)
	}

	dav := &webdav.Handler{
		FileSystem: webdav.Dir(cfg.Dir),
		LockSystem: webdav.NewMemLS(),
	}

	users := make(map[string]User, len(cfg.Users))
	for _, u := range cfg.Users {
		users[u.Name] = u
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		readOnly := cfg.ReadOnly
		if len(users) > 0 {
			name, password, ok := r.BasicAuth()
			u, exists := users[name]
			if !ok || !exists || subtle.ConstantTimeCompare([]byte(password), []byte(u.Password)) != 1 {
				w.Header().Set("WWW-Authenticate", `Basic realm="WebDAV"`)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			readOnly = readOnly || u.ReadOnly
		}
		if readOnly {
			switch r.Method {
			case http.MethodGet, http.MethodHead, "PROPFIND":
				// Delegate reads to the standard WebDAV handler.
			case http.MethodOptions:
				// The default handler advertises write methods and locking.
				w.Header().Set("Allow", "OPTIONS, GET, HEAD, PROPFIND")
				w.Header().Set("DAV", "1")
				w.Header().Set("MS-Author-Via", "DAV")
				return
			default:
				http.Error(w, "Forbidden: read-only access", http.StatusForbidden)
				return
			}
		}
		dav.ServeHTTP(w, r)
	}), nil
}

// 解析命令行执行时的用户
// <username>:<password>[:readonly]
func parseUserSpec(spec string) (User, error) {
	parts := strings.Split(spec, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return User{}, fmt.Errorf("invalid user %q (expected username:password[:readonly])", spec)
	}

	u := User{Name: parts[0], Password: parts[1]}
	if len(parts) == 3 {
		switch parts[2] {
		case "":
		case "readonly":
			u.ReadOnly = true
		default:
			return User{}, fmt.Errorf("invalid permission %q for user %q (expected empty or \"readonly\")", parts[2], u.Name)
		}
	}
	if err := validateUsers([]User{u}); err != nil {
		return User{}, err
	}
	return u, nil
}

// 解析动态库用户JSON，数组或者空字符串，空字符串表示不需要登录
// 注意一定是一个数组，不接受Object对象
func parseUsersJSON(raw string) ([]User, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}

	var users []User
	if err := json.Unmarshal([]byte(trimmed), &users); err != nil {
		return nil, fmt.Errorf("invalid users JSON (expected an array of user objects): %w", err)
	}
	if users == nil {
		return nil, errors.New("invalid users JSON: expected an array of user objects")
	}

	if err := validateUsers(users); err != nil {
		return nil, err
	}
	return users, nil
}
