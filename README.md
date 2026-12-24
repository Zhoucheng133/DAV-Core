# DAV Core

![License](https://img.shields.io/badge/License-MIT-dark_green)

This is the core component of [DAV Server](https://github.com/Zhoucheng133/DAV-Server), written in Go. It can also be used standalone.

> [!WARNING]
> On macOS, run `chmod +x <executable>` before launching it.

## Executable

```bash
./server -p <port> -d <dir> [--readonly] [-u <username:password[:readonly]>]...
```

| Option | Description |
| --- | --- |
| `-p`, `--port` | Required. Port to listen on. Checked for availability before starting. |
| `-d`, `--dir` | Required. Directory to share over WebDAV. |
| `-r`, `--readonly` | Make the entire share read-only, with or without accounts. |
| `-u`, `--user` | Optional, repeatable. User entry in the form `username:password[:readonly]`. Add `:readonly` to deny write operations. Omit all `-u` options to disable authentication. |

For anonymous read-only access, omit all accounts and pass `--readonly`.

```bash
./server -p 8080 -d /Users/demo/documents --readonly
```

Read-only clients may use `OPTIONS`, `PROPFIND`, `GET`, and `HEAD`. Other methods receive HTTP 403. Without accounts or `--readonly`, anonymous clients can still write.

For different permissions per account, use the following command.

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
char *StartServerWithOptions(char *port, char *path, char *users, int readOnly);
void FreeServerError(char *message);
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

`StartServerWithOptions` returns `NULL` after binding the listener or an allocated UTF-8 error string. Release the string with `FreeServerError`. A nonzero `readOnly` restricts everyone, including authenticated writers. Zero preserves each account's permissions. For example, to share without a password and prevent modifications, use

```c
char *error = StartServerWithOptions("8080", "/Users/demo/documents", "[]", 1);
if (error) {
    fprintf(stderr, "%s\n", error);
    FreeServerError(error);
}
```

Both functions replace any running server before binding the new listener. The original `StartServer` entry point uses `readOnly = 0` and prints errors to stderr.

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
