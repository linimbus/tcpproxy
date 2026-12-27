package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

type Config struct {
	Proxies []ProxyConfig `json:"proxies"`
}

type ProxyConfig struct {
	Name   string `json:"name"`
	Listen string `json:"listen"`
	Target string `json:"target"`
}

func loadConfig(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config: %w", err)
	}
	defer file.Close()

	var config Config
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return Config{}, errors.New("decode config: multiple JSON values")
		}
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	if err := config.Validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func (c Config) Validate() error {
	if len(c.Proxies) == 0 {
		return errors.New("config must contain at least one proxy")
	}
	seen := make(map[string]struct{}, len(c.Proxies))
	for i, proxy := range c.Proxies {
		if proxy.Listen == "" {
			return fmt.Errorf("proxies[%d].listen is required", i)
		}
		if proxy.Target == "" {
			return fmt.Errorf("proxies[%d].target is required", i)
		}
		if _, exists := seen[proxy.Listen]; exists {
			return fmt.Errorf("duplicate listen address %q", proxy.Listen)
		}
		seen[proxy.Listen] = struct{}{}
	}
	return nil
}

type proxyServer struct {
	listeners []net.Listener
	mu        sync.Mutex
	conns     map[net.Conn]struct{}
	wg        sync.WaitGroup
}

func run(ctx context.Context, config Config) error {
	if err := config.Validate(); err != nil {
		return err
	}
	server := &proxyServer{conns: make(map[net.Conn]struct{})}

	for _, proxy := range config.Proxies {
		listener, err := net.Listen("tcp", proxy.Listen)
		if err != nil {
			server.closeListeners()
			return fmt.Errorf("listen on %s: %w", proxy.Listen, err)
		}
		server.listeners = append(server.listeners, listener)
		log.Printf("%s: listening on %s, forwarding to %s", proxy.Name, listener.Addr(), proxy.Target)
	}

	errs := make(chan error, len(config.Proxies))
	for i, proxy := range config.Proxies {
		server.wg.Add(1)
		go func(proxy ProxyConfig, listener net.Listener) {
			defer server.wg.Done()
			errs <- server.serve(listener, proxy)
		}(proxy, server.listeners[i])
	}

	select {
	case <-ctx.Done():
	case err := <-errs:
		if err != nil {
			server.close()
			server.wg.Wait()
			return err
		}
	}
	server.close()
	server.wg.Wait()
	return nil
}

func (s *proxyServer) serve(listener net.Listener, proxy ProxyConfig) error {
	for {
		client, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return fmt.Errorf("accept on %s: %w", listener.Addr(), err)
		}
		s.track(client, true)
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			defer s.track(client, false)
			s.forward(client, proxy)
		}()
	}
}

func (s *proxyServer) forward(client net.Conn, proxy ProxyConfig) {
	upstream, err := net.Dial("tcp", proxy.Target)
	if err != nil {
		log.Printf("%s: connect to %s: %v", proxy.Name, proxy.Target, err)
		client.Close()
		return
	}
	s.track(upstream, true)
	defer s.track(upstream, false)

	type copyResult struct {
		err error
	}
	done := make(chan copyResult, 2)
	copyDirection := func(dst, src net.Conn) {
		_, copyErr := io.Copy(dst, src)
		if closer, ok := dst.(interface{ CloseWrite() error }); ok {
			_ = closer.CloseWrite()
		}
		done <- copyResult{err: copyErr}
	}
	go copyDirection(upstream, client)
	go copyDirection(client, upstream)
	first := <-done
	if first.err != nil {
		_ = client.Close()
		_ = upstream.Close()
	}
	second := <-done
	if second.err != nil {
		log.Printf("%s: copy connection: %v", proxy.Name, second.err)
	}
}

func (s *proxyServer) track(conn net.Conn, add bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if add {
		s.conns[conn] = struct{}{}
		return
	}
	delete(s.conns, conn)
	_ = conn.Close()
}

func (s *proxyServer) closeListeners() {
	for _, listener := range s.listeners {
		_ = listener.Close()
	}
}

func (s *proxyServer) close() {
	s.closeListeners()
	s.mu.Lock()
	defer s.mu.Unlock()
	for conn := range s.conns {
		_ = conn.Close()
	}
}

func main() {
	configPath := flag.String("config", "config.json", "path to the JSON configuration file")
	flag.Parse()

	config, err := loadConfig(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, config); err != nil {
		log.Fatal(err)
	}
}
