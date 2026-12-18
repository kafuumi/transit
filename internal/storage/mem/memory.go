package mem

import (
	"sync"

	"github.com/kafuumi/transit/internal/storage"
)

type storeContent struct {
	mu      sync.RWMutex
	name    string
	meta    storage.Metadata
	content []byte
}

func (c *storeContent) write(p []byte) (int, error) {
	c.content = append(c.content, p...)
	return len(p), nil
}

func createMemObject(name string) *storeContent {
	return &storeContent{
		name:    name,
		meta:    storage.Metadata{},
		content: nil,
	}
}

var _ storage.Storage = (*Memory)(nil)

type Memory struct {
	sync.RWMutex
	data map[string]*storeContent
}

func (m *Memory) setOption(opt *storage.Option) *storage.Option {
	if opt == nil {
		return storage.DefaultOption()
	}
	return opt
}

func (m *Memory) Open(name string, opt *storage.Option) (storage.Object, error) {
	opt = m.setOption(opt)
	m.RLock()
	obj, found := m.data[name]
	m.RUnlock()
	if found {
		return &objReadWriter{
			c:      obj,
			offset: 0,
		}, nil
	}
	if !opt.Append {
		return nil, storage.ErrNotFound
	}
	// create
	m.Lock()
	defer m.Unlock()
	obj, found = m.data[name]
	if found {
		return &objReadWriter{
			c:      obj,
			offset: 0,
		}, nil
	}
	obj = createMemObject(name)
	m.data[name] = obj
	return &objReadWriter{
		c:      obj,
		offset: 0,
	}, nil
}

func (m *Memory) Remove(name string, opt *storage.Option) (*storage.Metadata, error) {
	opt = m.setOption(opt)
	return nil, nil
}

func New(limit int64) *Memory {
	return &Memory{
		RWMutex: sync.RWMutex{},
		data:    make(map[string]*storeContent),
	}
}
