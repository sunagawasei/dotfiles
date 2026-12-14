// Package reportoutput tracks write failures while a command prints its report.
package reportoutput

import (
	"fmt"
	"io"
)

type Writer struct {
	output io.Writer
	err    error
}

func New(output io.Writer) *Writer {
	return &Writer{output: output}
}

func (w *Writer) Printf(format string, args ...any) {
	if w.err == nil {
		_, w.err = fmt.Fprintf(w.output, format, args...)
	}
}

func (w *Writer) Println(args ...any) {
	if w.err == nil {
		_, w.err = fmt.Fprintln(w.output, args...)
	}
}

func (w *Writer) Err() error {
	return w.err
}
