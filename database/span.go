package database

import (
	"fmt"
	"os"
)

// Span is where a field is written: the file it was read from, the line and
// column its key starts on, and the bytes of the file it spans, from the
// start of its key to the end of its value. It is what a tool needs to show a
// field as it is written, comments and all, such as the weight of a portrait
// modifier, which a decoder keeps as script rather than reading.
type Span struct {
	Origin       Origin
	Line, Column int
	Start, End   int
}

// Span returns where the field at index is written.
func (r *Reader) Span(index int) Span {
	fields := r.Fields()
	if index < 0 || index >= len(fields) {
		return Span{Origin: r.originOf(index)}
	}

	field := fields[index]

	return Span{Origin: r.originOf(index), Line: field.Line, Column: field.Column, Start: field.Start, End: field.End}
}

// Text reads the span from its file as it is written. It fails when the file
// cannot be read or is shorter than the span, as when it has changed since it
// was read.
func (s Span) Text() (string, error) {
	data, err := os.ReadFile(s.Origin.Path)
	if err != nil {
		return "", err
	}

	if s.Start < 0 || s.End < s.Start || s.End > len(data) {
		return "", fmt.Errorf("%s has changed since it was read: bytes %d to %d are not in it", s.Origin.File, s.Start, s.End)
	}

	return string(data[s.Start:s.End]), nil
}
