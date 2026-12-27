package main

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr string
	}{
		{name: "empty", wantErr: "at least one proxy"},
		{name: "missing listen", config: Config{Proxies: []ProxyConfig{{Target: "localhost:80"}}}, wantErr: "listen is required"},
		{name: "missing target", config: Config{Proxies: []ProxyConfig{{Listen: ":8080"}}}, wantErr: "target is required"},
		{name: "duplicate listener", config: Config{Proxies: []ProxyConfig{{Listen: ":8080", Target: "localhost:80"}, {Listen: ":8080", Target: "localhost:81"}}}, wantErr: "duplicate listen address"},
		{name: "valid multiple", config: Config{Proxies: []ProxyConfig{{Listen: ":8080", Target: "localhost:80"}, {Listen: ":8081", Target: "localhost:81"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr == "" && err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("Validate() error = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoadConfigRejectsUnknownFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"proxies":[{"listen":":8080","target":"localhost:80","typo":true}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(path); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("loadConfig() error = %v, want unknown field error", err)
	}
}

func TestProxyForwardsTCPAndHalfCloses(t *testing.T) {
	backend, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer backend.Close()

	proxyListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &proxyServer{listeners: []net.Listener{proxyListener}, conns: make(map[net.Conn]struct{})}
	config := ProxyConfig{Name: "test", Target: backend.Addr().String()}
	server.wg.Add(1)
	go func() {
		defer server.wg.Done()
		_ = server.serve(proxyListener, config)
	}()
	defer func() {
		server.close()
		server.wg.Wait()
	}()

	backendDone := make(chan error, 1)
	go func() {
		conn, acceptErr := backend.Accept()
		if acceptErr != nil {
			backendDone <- acceptErr
			return
		}
		defer conn.Close()
		request, readErr := io.ReadAll(conn)
		if readErr != nil {
			backendDone <- readErr
			return
		}
		_, writeErr := conn.Write([]byte("response:" + string(request)))
		backendDone <- writeErr
	}()

	client, err := net.Dial("tcp", proxyListener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	tcpClient := client.(*net.TCPConn)
	if _, err := tcpClient.Write([]byte("request")); err != nil {
		t.Fatal(err)
	}
	if err := tcpClient.CloseWrite(); err != nil {
		t.Fatal(err)
	}
	response, err := io.ReadAll(tcpClient)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(response), "response:request"; got != want {
		t.Fatalf("response = %q, want %q", got, want)
	}
	if err := <-backendDone; err != nil {
		t.Fatal(err)
	}
}
