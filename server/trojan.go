package main

import (
	"crypto/tls"
	"fmt"
	"net"
)

func (s *Server) startTrojan() (netListener, error) {
	cfg := s.cfg.Trojan
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		return nil, err
	}

	var listener net.Listener = ln
	if cfg.TLS.Cert != "" && cfg.TLS.Key != "" {
		cert, err := tls.LoadX509KeyPair(cfg.TLS.Cert, cfg.TLS.Key)
		if err != nil {
			ln.Close()
			return nil, fmt.Errorf("trojan: load cert: %w", err)
		}
		tlsConfig := &tls.Config{Certificates: []tls.Certificate{cert}}
		listener = tls.NewListener(ln, tlsConfig)
	}

	expectedHash := sha224Hex(cfg.Password)

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go s.handleTrojan(conn, expectedHash)
		}
	}()

	logPrintf("Trojan server listening on :%d (TLS=%v)", cfg.Port, cfg.TLS.Cert != "")
	return ln, nil
}

func (s *Server) handleTrojan(conn net.Conn, expectedHash string) {
	defer conn.Close()

	host, port, err := readTrojanAddr(conn, expectedHash)
	if err != nil {
		return
	}

	target := fmt.Sprintf("%s:%d", host, port)
	dst, err := net.Dial("tcp", target)
	if err != nil {
		return
	}
	defer dst.Close()

	relay(conn, dst)
}
