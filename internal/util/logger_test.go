package util

import (
	"bytes"
	"io"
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

// A line logged while the buffer is being written out must end up in the file.
func TestWriteGlobalLogBufferToFileKeepsConcurrentLines(t *testing.T) {
	_, _ = logBuffer.WriteTo(io.Discard)
	file, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()

	const writers, lines = 16, 2000
	var wg sync.WaitGroup
	for range writers {
		wg.Go(func() {
			for range lines {
				_, _ = logBuffer.Write([]byte("line\n"))
			}
		})
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	for running := true; running; {
		select {
		case <-done:
			running = false
		default:
		}
		WriteGlobalLogBufferToFile(file)
	}

	content, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	if got := bytes.Count(content, []byte("line\n")); got != writers*lines {
		t.Fatalf("%d of %d lines were written", got, writers*lines)
	}
}

func TestLogBufferDropsOldestLines(t *testing.T) {
	var buffer syncBuffer
	line := append(bytes.Repeat([]byte("x"), 1023), '\n')
	for range 3 * maxLogBufferBytes / len(line) {
		if _, err := buffer.Write(line); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := buffer.Write([]byte("newest\n")); err != nil {
		t.Fatal(err)
	}

	content := buffer.Tail(4 * maxLogBufferBytes)
	if len(content) > maxLogBufferBytes || len(content) < maxLogBufferBytes/4 {
		t.Fatalf("buffer holds %d bytes", len(content))
	}
	if !bytes.HasPrefix(content, line) {
		t.Fatal("the buffer starts in the middle of a line")
	}
	if !bytes.HasSuffix(content, []byte("\nnewest\n")) {
		t.Fatal("the newest line is missing")
	}
}

func TestGlobalLogBufferTail(t *testing.T) {
	_, _ = logBuffer.WriteTo(io.Discard)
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
	_, _ = logBuffer.WriteTo(io.Discard)

	if remaining != len("first\nsecond\n") {
		t.Fatalf("tail consumed the buffer, %d bytes left", remaining)
	}
}
