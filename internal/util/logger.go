package util

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/rs/zerolog"
)

const (
	colorBlack = iota + 30
	colorRed
	colorGreen
	colorYellow
	colorBlue
	colorMagenta
	colorCyan
	colorWhite

	colorBold     = 1
	colorDarkGray = 90

	unknownLevel = "???"
)

// Stores logs from all loggers. Used to write logs to a file when WriteGlobalLogBufferToFile is called.
// What was written to the file is removed from it.
//
// Every logger NewLogger hands out writes here, from whichever goroutine is logging, so the buffer
// guards itself. The mutex below used to be taken only by the drain, leaving the writes themselves
// racing — which the race detector reports against any two goroutines that log at the same time.
var logBuffer syncBuffer

// maxLogBufferBytes limits the log buffer when nothing drains it: the mobile app has no log
// file and only reads the tail for crash reports, and writing the file can keep failing. The
// server drains it every few seconds, long before it is full.
const maxLogBufferBytes = 8 << 20

// syncBuffer is a bytes.Buffer that is safe for concurrent writers and limited in size.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n, err := b.buf.Write(p)
	if b.buf.Len() > maxLogBufferBytes {
		b.dropOldest()
	}
	return n, err
}

// dropOldest halves the buffer, so that the next lines do not each have to make room, and
// keeps it starting with a whole line.
func (b *syncBuffer) dropOldest() {
	b.buf.Next(b.buf.Len() - maxLogBufferBytes/2)
	if i := bytes.IndexByte(b.buf.Bytes(), '\n'); i >= 0 {
		b.buf.Next(i + 1)
	}
}

// WriteTo drains the buffer into w. What could not be written stays in the buffer.
func (b *syncBuffer) WriteTo(w io.Writer) (int64, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.WriteTo(w)
}

// Tail returns a copy of the last n bytes without consuming them.
func (b *syncBuffer) Tail(n int) []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	data := b.buf.Bytes()
	if len(data) > n {
		data = data[len(data)-n:]
	}
	return bytes.Clone(data)
}

func NewLogger() *zerolog.Logger {

	timeFormat := fmt.Sprintf("%s", time.DateTime)
	fieldsOrder := []string{"method", "status", "error", "uri", "latency_human"}
	fieldsExclude := []string{"host", "latency", "referer", "remote_ip", "user_agent", "bytes_in", "bytes_out", "file"}

	// Set up logger
	consoleOutput := zerolog.ConsoleWriter{
		// Wrapped because zerolog closes writers that implement io.Closer on Fatal
		Out:           struct{ io.Writer }{os.Stdout},
		TimeFormat:    timeFormat,
		FormatLevel:   ZerologFormatLevelPretty,
		FormatMessage: ZerologFormatMessagePretty,
		FieldsExclude: fieldsExclude,
		FieldsOrder:   fieldsOrder,
	}

	fileOutput := zerolog.ConsoleWriter{
		Out:           &logBuffer,
		TimeFormat:    timeFormat,
		FormatMessage: ZerologFormatMessageSimple,
		FormatLevel:   ZerologFormatLevelSimple,
		NoColor:       true, // Needed to prevent color codes from being written to the file
		FieldsExclude: fieldsExclude,
		FieldsOrder:   fieldsOrder,
	}

	multi := zerolog.MultiLevelWriter(consoleOutput, fileOutput)
	logger := zerolog.New(multi).With().Timestamp().Logger()
	return &logger
}

func WriteGlobalLogBufferToFile(file *os.File) {
	defer HandlePanicInModuleThen("util/WriteGlobalLogBufferToFile", func() {})

	if file == nil {
		return
	}
	if _, err := logBuffer.WriteTo(file); err != nil {
		fmt.Print("Failed to write log buffer to file")
	}
}

// GlobalLogBufferTail returns a copy of the last n bytes of the log buffer without consuming it.
func GlobalLogBufferTail(n int) []byte {
	return logBuffer.Tail(n)
}

func SetupLoggerSignalHandling(file *os.File) {
	if file == nil {
		return
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		log.Trace().Msgf("Received signal: %s", sig)
		// Flush log buffer to the log file when the app exits
		WriteGlobalLogBufferToFile(file)
		_ = file.Close()
		os.Exit(0)
	}()
}

func ZerologFormatMessagePretty(i interface{}) string {
	if msg, ok := i.(string); ok {
		if bytes.ContainsRune([]byte(msg), ':') {
			parts := strings.SplitN(msg, ":", 2)
			if len(parts) > 1 {
				return colorizeb(parts[0], colorCyan) + colorizeb(" >", colorDarkGray) + parts[1]
			}
		}
		return msg
	}
	return ""
}

func ZerologFormatMessageSimple(i interface{}) string {
	if msg, ok := i.(string); ok {
		if bytes.ContainsRune([]byte(msg), ':') {
			parts := strings.SplitN(msg, ":", 2)
			if len(parts) > 1 {
				return parts[0] + " >" + parts[1]
			}
		}
		return msg
	}
	return ""
}

func ZerologFormatLevelPretty(i interface{}) string {
	if ll, ok := i.(string); ok {
		s := strings.ToLower(ll)
		switch s {
		case "debug":
			s = "DBG" + colorizeb(" -", colorDarkGray)
		case "info":
			s = fmt.Sprint(colorizeb("INF", colorBold)) + colorizeb(" -", colorDarkGray)
		case "warn":
			s = colorizeb("WRN", colorYellow) + colorizeb(" -", colorDarkGray)
		case "trace":
			s = colorizeb("TRC", colorDarkGray) + colorizeb(" -", colorDarkGray)
		case "error":
			s = colorizeb("ERR", colorRed) + colorizeb(" -", colorDarkGray)
		case "fatal":
			s = colorizeb("FTL", colorRed) + colorizeb(" -", colorDarkGray)
		case "panic":
			s = colorizeb("PNC", colorRed) + colorizeb(" -", colorDarkGray)
		}
		return fmt.Sprint(s)
	}
	return ""
}

func ZerologFormatLevelSimple(i interface{}) string {
	if ll, ok := i.(string); ok {
		s := strings.ToLower(ll)
		switch s {
		case "debug":
			s = "|DBG|"
		case "info":
			s = "|INF|"
		case "warn":
			s = "|WRN|"
		case "trace":
			s = "|TRC|"
		case "error":
			s = "|ERR|"
		case "fatal":
			s = "|FTL|"
		case "panic":
			s = "|PNC|"
		}
		return fmt.Sprint(s)
	}
	return ""
}

func colorizeb(s interface{}, c int) string {
	return fmt.Sprintf("\x1b[%dm%v\x1b[0m", c, s)
}
