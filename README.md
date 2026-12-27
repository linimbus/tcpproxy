# tcpproxy

A small TCP port-forwarding tool written in Go. It reads a JSON file containing one or more listeners and forwards each accepted connection to its configured TCP target.

## Run from source

```sh
go run . -config config.example.json
```

For each entry, `listen` and `target` must be TCP addresses in `host:port` format. `name` is an optional label used in logs.

```json
{
  "proxies": [
    { "name": "web", "listen": "127.0.0.1:8080", "target": "127.0.0.1:80" },
    { "name": "database", "listen": "127.0.0.1:13306", "target": "10.0.0.12:3306" }
  ]
}
```

Stop with Ctrl+C. The listener and active connections are closed on shutdown. Only bind to trusted interfaces and control access with firewall rules.

## Release packages

Push a version tag such as `v1.0.0` to publish ZIP skill packages for Windows, Linux, and macOS on x64 and arm64. Each archive is named `tcpproxy-<os>-<version>-<arch>.zip` and contains a `tcpproxy/` directory with the platform executable and `skill.md`.
