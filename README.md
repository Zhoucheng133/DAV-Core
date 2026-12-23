# DAV Core

![License](https://img.shields.io/badge/License-MIT-dark_green)

This is the core component of [DAV Server](https://github.com/Zhoucheng133/DAV-Server), written in Go. It can also be used standalone.

> [!WARNING]
> On macOS, run `chmod +x <executable>` before launching it.

## Executable

```bash
./server -p <port> -d <dir> [-u <username:password[:readonly]>]...
```

| Option | Description |
| --- | --- |
| `-p`, `--port` | Required. Port to listen on. Checked for availability before starting. |
| `-d`, `--dir` | Required. Directory to share over WebDAV. |
| `-u`, `--user` | Optional, repeatable. User entry in the form `username:password[:readonly]`. Add `:readonly` to deny write operations. Omit all `-u` options to disable authentication. |

Example:

```bash
./server -p 8080 \
-d /Users/demo/documents \
-u root:123456 \
-u Andy:123456:readonly
```

`root` has full read/write access, while `Andy` can only read. If the port is already in use, the server refuses to start and prints an error. All feedback is in English.

## Dynamic Library

```c
void StartServer(char *port, char *path, char *users);
void StopServer(void);
```

`users` must be a JSON array of user objects (even for a single user). The `readonly` field is optional and defaults to `false`. Pass `NULL`, an empty string, or `"[]"` to disable authentication.

```json
[
  {
    "name": "root",
    "password": "123456"
  },
  {
    "name": "Andy",
    "password": "123456",
    "readonly": true
  }
]
```

`StartServer` stops any previously running server before starting a new one, and checks whether the port is occupied. Errors are printed to stderr in English.

## Build

Requires Go.

```bash
go run . -p 8080 -d /path/to/share
go build -o server   # build executable
```

Build the shared library for [DAV Server](https://github.com/Zhoucheng133/DAV-Server) or other consumers:

```bash
# macOS
go build -buildmode=c-shared -ldflags="-s -w" -o build/server.dylib
# Windows
go build -buildmode=c-shared -ldflags="-s -w" -o build/server.dll
```
