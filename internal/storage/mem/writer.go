package mem

import (
	"io"
	"sync"

	"github.com/kafuumi/transit/internal/storage"
)

var _ storage.Object = (*objReadWriter)(nil)

type objReadWriter struct {
	mu     sync.Mutex
	c      *storeContent
	offset int64
}

func (o *objReadWriter) Close() error {
	return nil
}

func (o *objReadWriter) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	o.c.mu.Lock()
	defer o.c.mu.Unlock()
	return o.c.write(p)
}

func (o *objReadWriter) Read(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	o.c.mu.RLock()
	defer o.c.mu.RUnlock()
	contentLen := int64(len(o.c.content))
	offset := o.offset
	if offset >= contentLen {
		return 0, io.EOF
	}
	readSize := min(int64(len(p)), contentLen)
	copy(p, o.c.content[offset:offset+readSize])
	o.offset += readSize
	return int(readSize), nil
}

func (o *objReadWriter) SetMetadata(meta *storage.Metadata) error {
	o.c.mu.Lock()
	defer o.c.mu.Unlock()

	o.c.meta = *meta
	return nil
}

func (o *objReadWriter) GetMetadata() (*storage.Metadata, error) {
	o.c.mu.RLock()
	defer o.c.mu.RUnlock()
	meta := o.c.meta
	return &meta, nil
}

func (o *objReadWriter) Seek(offset int64, whence int) (int64, error) {
	return 0, nil
}
