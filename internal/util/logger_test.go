package util

import (
	"bytes"
	"os"
	"sync"
	"testing"
)

func TestGlobalLogBufferConcurrentWrites(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()

	var wg sync.WaitGroup
	done := make(chan struct{})

	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			line := bytes.Repeat([]byte("x"), 512)
			for range 20000 {
				_, _ = logBuffer.Write(line)
			}
		}()
	}

	go func() {
		wg.Wait()
		close(done)
	}()

	for {
		select {
		case <-done:
			WriteGlobalLogBufferToFile(file)
			return
		default:
			WriteGlobalLogBufferToFile(file)
		}
	}
}

func TestGlobalLogBufferTail(t *testing.T) {
	logBuffer.Reset()
	if _, err := logBuffer.Write([]byte("first\nsecond\n")); err != nil {
		t.Fatal(err)
	}

	if got := string(GlobalLogBufferTail(7)); got != "second\n" {
		t.Fatalf("unexpected tail %q", got)
	}
	if got := string(GlobalLogBufferTail(100)); got != "first\nsecond\n" {
		t.Fatalf("unexpected tail %q", got)
	}

	remaining := len(GlobalLogBufferTail(100))
	logBuffer.Reset()

	if remaining != len("first\nsecond\n") {
		t.Fatalf("tail consumed the buffer, %d bytes left", remaining)
	}
}
