package script

import (
	"errors"
	"fmt"
	"strings"
)

// ErrKeyTaken is returned by PutDefinition when a definition is to take a key
// the file already defines another one under.
var ErrKeyTaken = errors.New("the file already defines something under that key")

// ErrUnreadable is returned by PutDefinition for a file the parser had to read
// past something in.
var ErrUnreadable = errors.New("the file could not be read as it is, so it is left alone")

// PutDefinition puts a definition into the contents of a script file and
// returns the new contents, for a tool that writes what it edits back into the
// files of a game or a mod.
//
// definition is the whole of it, from its key to its closing brace, written
// with "\n" between its lines; it takes the file's own line breaks. It takes
// the place of the top level block defined under replace, where it stands, so
// that everything around it, comments and variables included, stays as it
// was. A file that defines nothing under replace gets the definition at its
// end, a blank line apart from what comes before, and an empty file gets it
// alone, after the byte order mark the games' files start with.
//
// key is the key the definition is written under. When it is not replace, the
// definition renames the one it replaces, and a file that already defines
// something else under key is refused with ErrKeyTaken, since the games would
// read only one of the two. Where a key is defined more than once, the last
// definition is the one meant, as it is the one the games read.
//
// Parsing never fails, but a file it had to read past something in is refused
// with ErrUnreadable: a block left open by a missing brace runs to the end of
// the file, and replacing it would take everything after it along.
func PutDefinition(file, replace, key, definition string) (merged string, replaced bool, err error) {
	lineBreak := "\n"
	if strings.Contains(file, "\r\n") {
		lineBreak = "\r\n"
	}

	// A definition written with "\r\n" already does not get them doubled.
	written := strings.ReplaceAll(strings.ReplaceAll(definition, "\r\n", "\n"), "\n", lineBreak)

	if strings.TrimSpace(strings.TrimPrefix(file, byteOrderMark)) == "" {
		return byteOrderMark + written + lineBreak, false, nil
	}

	document := Parse(file)
	if len(document.Warnings) > 0 {
		return "", false, fmt.Errorf("%w: %s", ErrUnreadable, document.Warnings[0])
	}

	if key != replace && lastDefinition(document, key) >= 0 {
		return "", false, fmt.Errorf("%w: %s", ErrKeyTaken, key)
	}

	if index := lastDefinition(document, replace); index >= 0 {
		field := document.Fields[index]

		return file[:field.Start] + written + file[field.End:], true, nil
	}

	trimmed := strings.TrimRight(file, " \t\r\n")

	return trimmed + lineBreak + lineBreak + written + lineBreak, false, nil
}

// PutMember puts a definition into a top level block of the contents of a
// script file, as one member of it, and returns the new contents: a portrait
// modifier into its group, or into an INJECT: block of the group.
//
// definition is the whole member, from its key to its closing brace, written
// with "\n" between its lines and indented as though it stood at the top; it
// takes the file's own line breaks, and the indentation of the members beside
// it. It takes the place of the block's last member under its key where that
// stands, and otherwise is added after the block's last member, a blank line
// apart. A file that defines no block under the key gets one at its end
// holding the member alone, as PutDefinition adds a definition. key is the
// member's key, which the definition is written under.
//
// A file the parser had to read past something in is refused with
// ErrUnreadable, as by PutDefinition.
func PutMember(file, block, key, definition string) (merged string, err error) {
	lineBreak := "\n"
	if strings.Contains(file, "\r\n") {
		lineBreak = "\r\n"
	}

	unit := indentUnit(file)
	definition = retabbed(strings.ReplaceAll(definition, "\r\n", "\n"), unit)

	document := Parse(file)
	if len(document.Warnings) > 0 {
		return "", fmt.Errorf("%w: %s", ErrUnreadable, document.Warnings[0])
	}

	index := lastDefinition(document, block)
	if index < 0 {
		wrapped := block + " = {\n" + indented(definition, unit, "\n") + "\n}"
		merged, _, err := PutDefinition(file, block, block, wrapped)

		return merged, err
	}

	field := document.Fields[index]

	// A member of the key is replaced where it stands, its first line at its
	// key and the lines after it at the indentation of its line.
	member := -1

	for at, inner := range field.Value.Fields {
		if inner.Key == key && inner.Value.IsBlock() {
			member = at
		}
	}

	if member >= 0 {
		inner := field.Value.Fields[member]
		indent := lineIndent(file, inner.Start)
		written := strings.TrimPrefix(indented(definition, indent, lineBreak), indent)

		return file[:inner.Start] + written + file[inner.End:], nil
	}

	// Otherwise the member goes after the last one, at the indentation of
	// the members there are, or one step in from the block's own line, and
	// the closing brace on a line of its own at the block's indentation.
	outer := lineIndent(file, field.Start)
	indent := outer + unit

	if members := field.Value.Fields; len(members) > 0 {
		indent = lineIndent(file, members[0].Start)
	}

	closing := field.End - 1
	before := strings.TrimRight(file[:closing], " \t\r\n")

	gap := lineBreak
	if len(field.Value.Fields) > 0 || len(field.Value.Items) > 0 {
		gap = lineBreak + lineBreak
	}

	return before + gap + indented(definition, indent, lineBreak) + lineBreak + outer + "}" + file[field.End:], nil
}

// indented indents every line of text that is not empty by indent, and joins
// the lines with lineBreak.
func indented(text, indent, lineBreak string) string {
	lines := strings.Split(text, "\n")

	for index, line := range lines {
		if strings.TrimSpace(line) != "" {
			lines[index] = indent + line
		}
	}

	return strings.Join(lines, lineBreak)
}

// retabbed writes each tab a line of text is indented by as one step of unit,
// so that a definition indented with tabs takes the steps of a file indented
// with spaces.
func retabbed(text, unit string) string {
	if unit == "\t" {
		return text
	}

	lines := strings.Split(text, "\n")

	for index, line := range lines {
		trimmed := strings.TrimLeft(line, "\t")
		lines[index] = strings.Repeat(unit, len(line)-len(trimmed)) + trimmed
	}

	return strings.Join(lines, "\n")
}

// lineIndent is the spaces and tabs the line holding offset starts with, up
// to offset.
func lineIndent(file string, offset int) string {
	start := strings.LastIndexByte(file[:offset], '\n') + 1
	line := file[start:offset]

	return line[:len(line)-len(strings.TrimLeft(line, " \t"))]
}

// indentUnit is one step of indentation as the file writes it: a tab where an
// indented line of it starts with one, as the games' files mostly do, and
// four spaces otherwise.
func indentUnit(file string) string {
	if strings.Contains(file, "\n    ") && !strings.Contains(file, "\n\t") {
		return "    "
	}

	return "\t"
}

// Defines reports whether the contents of a script file define a block at the
// top under a key.
func Defines(file, key string) bool {
	return lastDefinition(Parse(file), key) >= 0
}

// lastDefinition returns the index of the last top level block defined under
// a key, or minus one.
func lastDefinition(document *Document, key string) int {
	found := -1

	for index, field := range document.Fields {
		if field.Key == key && field.Value.IsBlock() {
			found = index
		}
	}

	return found
}
