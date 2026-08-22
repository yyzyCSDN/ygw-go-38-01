package edge

import (
	"fmt"
	"io"
)

// Logger records request handling events.
type Logger func(format string, args ...any)

// NopLogger discards all log lines.
func NopLogger() Logger {
	return func(string, ...any) {}
}

// TextLogger writes log lines to out.
func TextLogger(out io.Writer) Logger {
	return func(format string, args ...any) {
		fmt.Fprintf(out, format+"\n", args...)
	}
}
