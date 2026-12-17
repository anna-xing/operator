package images

import (
	"os"
	"sync"
)

type LockedOutput struct {
	*os.File
	mutex sync.Mutex
}

func NewLockedOutput(file *os.File) *LockedOutput {
	return &LockedOutput{File: file}
}

func (output *LockedOutput) Write(data []byte) (int, error) {
	output.mutex.Lock()
	defer output.mutex.Unlock()
	return output.File.Write(data)
}
