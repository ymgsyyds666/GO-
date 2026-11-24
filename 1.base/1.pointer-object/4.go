package main

import (
	"fmt"
	"time"
)

type Server struct {
	addr    string
	timeout time.Duration
}

type Option func(*Server)

func WithAddr(a string) Option {
	return func(s *Server) {
		s.addr = a
	}
}

func WithTimeout(d time.Duration) Option {
	return func(s *Server) {
		s.timeout = d
	}
}

func NewServer(opts ...Option) *Server {
	s := &Server{
		addr:    ":8080",
		timeout: 3 * time.Second,
	}

	for _, o := range opts {
		o(s)
	}

	return s
}

func main() {
	srv := NewServer(
		WithAddr(":9090"),
		WithTimeout(10*time.Second),
	)

	fmt.Println(srv.addr, srv.timeout)
}//闭包+函数式选项