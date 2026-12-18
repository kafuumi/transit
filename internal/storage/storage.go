package storage

import (
	"errors"
	"io"
)

var (
	ErrDuplicated = errors.New("duplicate object")
	ErrNotFound   = errors.New("object not Found")
)

type Option struct {
	Append bool
}

type Metadata struct {
	ContentSize int64
}

type Object interface {
	io.ReadWriteCloser
	io.Seeker
	SetMetadata(*Metadata) error
	GetMetadata() (*Metadata, error)
}

type Storage interface {
	Open(name string, opt *Option) (Object, error)
	Remove(name string, opt *Option) (*Metadata, error)
}

func DefaultOption() *Option {
	return &Option{
		Append: false,
	}
}
