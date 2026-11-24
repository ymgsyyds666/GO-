package main

import (
	"fmt"
	"os"
)

type Sender interface {
	Send(msg string) error
}

type ConsoleSender struct{}

func (c ConsoleSender) Send(msg string) error {
	fmt.Println("[console]", msg)
	return nil
}

type FileSender struct {
	path string
}

func (f *FileSender) Send(msg string) error {
	return os.WriteFile(f.path, []byte(msg), 0644)
}

type FileOption func(*FileSender)

func WithPath(p string) FileOption {
	return func(fs *FileSender) {
		fs.path = p
	}
}

func NewFileSender(opts ...FileOption) *FileSender {
	fs := &FileSender{
		path: "output.log",
	}
	for _, o := range opts {
		o(fs)
	}
	return fs
}

func Notify(sender Sender, msg string) error {
	return sender.Send(msg)
}

func main() {
	Notify(ConsoleSender{}, "hello console")

	sender := NewFileSender(WithPath("message.log"))
	Notify(sender, "hello file")
}