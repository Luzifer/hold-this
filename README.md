# Luzifer / hold-this

Hold This serves a directory over HTTP. Use `curl` to upload, download, or delete files by path. If you omit `--root-dir`, the server creates a fresh temporary directory on each startup.

## Quick start

From a checkout with Go 1.26 or newer:

```sh
go run . --listen 127.0.0.1:3000 --root-dir ./files
```

In a second terminal:

```sh
printf 'Hello from Hold This!\n' > hello.txt
curl --fail --upload-file hello.txt http://127.0.0.1:3000/notes/hello.txt
curl --fail http://127.0.0.1:3000/notes/hello.txt
curl --fail -X DELETE http://127.0.0.1:3000/notes/hello.txt
```

The server creates `files/notes` on upload if needed. It has no built-in authentication, so the example binds to localhost.

## Docker

Build the image from the checkout and expose it on localhost:

```sh
docker build -t hold-this .
docker run --rm -p 127.0.0.1:3000:3000 hold-this
```

When mounting a storage directory and passing `--root-dir`, make sure the directory is writable by the container's UID and GID (`1000:1000`).

## HTTP API

The URL path selects the file relative to the storage directory. Uploads use the raw request body.

| Method | Result | Status |
| --- | --- | --- |
| `PUT`, `POST` | Create or replace a file | `201 Created` |
| `GET` | Download a file | `200 OK` or `404 Not Found` |
| `DELETE` | Delete a file if it exists | `204 No Content` |

An upload is written to a temporary file in the destination directory. After the server finishes writing and closes the file, it atomically renames it to the requested path on Linux. A failed upload leaves any existing destination file intact. Uploaded files have mode `0600`.

## Configuration

| Flag | Default | Description |
| --- | --- | --- |
| `--listen` | `:3000` | Address and port to listen on |
| `--root-dir`, `-r` | Fresh temporary directory | Directory used for file storage |
| `--gzip` | `true` | Enable gzip compression |
| `--cors` | `false` | Enable CORS headers and `OPTIONS` handling |
| `--log-level` | `info` | Set log verbosity |
| `--version` | `false` | Print the version and exit |
