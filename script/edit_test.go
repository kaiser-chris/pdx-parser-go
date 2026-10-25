package script

import (
	"errors"
	"strings"
	"testing"
)

const kept = `@size = 2
# The first flag.
first = { size = @size }

second = {
	size = 1
} # second's comment
third = { size = 3 }
`

// A definition takes the place of the one of its key where it stands, and
// everything around it stays as it was.
func TestPutDefinitionReplaces(t *testing.T) {
	merged, replaced, err := PutDefinition(kept, "second", "second", "second = {\n\tsize = 5\n}")
	if err != nil || !replaced {
		t.Fatalf("replaced %v, err %v", replaced, err)
	}

	want := strings.Replace(kept, "second = {\n\tsize = 1\n}", "second = {\n\tsize = 5\n}", 1)
	if merged != want {
		t.Errorf("merged\n%s\nwant\n%s", merged, want)
	}
}

// A key the file does not define gets the definition at the end, a blank line
// apart, and an empty file gets it alone after a byte order mark.
func TestPutDefinitionAdds(t *testing.T) {
	merged, replaced, err := PutDefinition(kept, "fourth", "fourth", "fourth = { size = 4 }")
	if err != nil || replaced {
		t.Fatalf("replaced %v, err %v", replaced, err)
	}

	if want := strings.TrimRight(kept, "\n") + "\n\nfourth = { size = 4 }\n"; merged != want {
		t.Errorf("merged\n%q\nwant\n%q", merged, want)
	}

	for _, empty := range []string{"", byteOrderMark, " \n\n"} {
		merged, replaced, err := PutDefinition(empty, "first", "first", "first = {\n}")
		if err != nil || replaced || merged != byteOrderMark+"first = {\n}\n" {
			t.Errorf("into %q: %q, replaced %v, err %v", empty, merged, replaced, err)
		}
	}
}

// A renamed definition takes the place of the one it was read as, and is
// refused a key another definition already has.
func TestPutDefinitionRenames(t *testing.T) {
	merged, replaced, err := PutDefinition(kept, "second", "renamed", "renamed = { size = 2 }")
	if err != nil || !replaced || !strings.Contains(merged, "\nrenamed = { size = 2 } # second's comment") || Defines(merged, "second") {
		t.Errorf("renamed: %q, replaced %v, err %v", merged, replaced, err)
	}

	if _, _, err := PutDefinition(kept, "second", "third", "third = { size = 2 }"); !errors.Is(err, ErrKeyTaken) {
		t.Errorf("renamed to a key the file has: err %v, want ErrKeyTaken", err)
	}
}

// The file's own line breaks are kept, and its byte order mark.
func TestPutDefinitionKeepsLineBreaks(t *testing.T) {
	file := byteOrderMark + strings.ReplaceAll(kept, "\n", "\r\n")

	merged, _, err := PutDefinition(file, "fourth", "fourth", "fourth = {\n\tsize = 4\n}")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(merged, byteOrderMark) || strings.Count(merged, "\n") != strings.Count(merged, "\r\n") {
		t.Errorf("merged %q, want the byte order mark and \r\n throughout", merged)
	}
}

// A file the parser had to read past something in is left alone.
func TestPutDefinitionRefusesBrokenFiles(t *testing.T) {
	if _, _, err := PutDefinition("first = {\n\tsize = 1\n", "first", "first", "first = { }"); !errors.Is(err, ErrUnreadable) {
		t.Errorf("err %v, want ErrUnreadable", err)
	}
}

const group = byteOrderMark + "clothes = {\n\tusage = game\n\n\tfirst = {\n\t\tweight = { base = 1 }\n\t}\n\n\tsecond = {\n\t\tweight = { base = 2 }\n\t}\n}\n\nheadgear = {\n\tusage = game\n}\n"

// A member takes the place of the one of its key in the block, indented as
// it was, and everything around it stays as it was.
func TestPutMemberReplaces(t *testing.T) {
	merged, err := PutMember(group, "clothes", "first", "first = {\n\tweight = { base = 5 }\n}")
	if err != nil {
		t.Fatal(err)
	}

	want := strings.Replace(group, "first = {\n\t\tweight = { base = 1 }\n\t}", "first = {\n\t\tweight = { base = 5 }\n\t}", 1)
	if merged != want {
		t.Errorf("merged\n%q\nwant\n%q", merged, want)
	}
}

// A new member goes after the block's last one, a blank line apart, at the
// indentation of the members beside it.
func TestPutMemberAdds(t *testing.T) {
	merged, err := PutMember(group, "clothes", "third", "third = {\n\tweight = { base = 3 }\n}")
	if err != nil {
		t.Fatal(err)
	}

	want := strings.Replace(group, "\t\tweight = { base = 2 }\n\t}\n}", "\t\tweight = { base = 2 }\n\t}\n\n\tthird = {\n\t\tweight = { base = 3 }\n\t}\n}", 1)
	if merged != want {
		t.Errorf("merged\n%q\nwant\n%q", merged, want)
	}

	// A block of nothing, written on one line, opens up to hold it.
	merged, err = PutMember("INJECT:clothes = { }\n", "INJECT:clothes", "third", "third = { }")
	if err != nil || merged != "INJECT:clothes = {\n\tthird = { }\n}\n" {
		t.Errorf("into an empty block: %q, err %v", merged, err)
	}
}

// A file without the block gets one at its end holding the member, and an
// empty file gets it alone after a byte order mark.
func TestPutMemberAddsTheBlock(t *testing.T) {
	merged, err := PutMember(kept, "INJECT:clothes", "third", "third = {\n\tbase = 3\n}")
	if err != nil {
		t.Fatal(err)
	}

	if want := strings.TrimRight(kept, "\n") + "\n\nINJECT:clothes = {\n\tthird = {\n\t\tbase = 3\n\t}\n}\n"; merged != want {
		t.Errorf("merged\n%q\nwant\n%q", merged, want)
	}

	merged, err = PutMember("", "INJECT:clothes", "third", "third = { }")
	if err != nil || merged != byteOrderMark+"INJECT:clothes = {\n\tthird = { }\n}\n" {
		t.Errorf("into an empty file: %q, err %v", merged, err)
	}
}

// The file's own line breaks and indentation are kept, and a file the parser
// had to read past something in is left alone.
func TestPutMemberKeepsTheFile(t *testing.T) {
	file := strings.ReplaceAll(strings.ReplaceAll(group, "\t", "    "), "\n", "\r\n")

	merged, err := PutMember(file, "headgear", "hat", "hat = {\n\tbase = 1\n}")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(merged, "\r\n\r\n    hat = {\r\n        base = 1\r\n    }\r\n}") || strings.Count(merged, "\n") != strings.Count(merged, "\r\n") {
		t.Errorf("merged %q, want the member at four spaces with \\r\\n throughout", merged)
	}

	if _, err := PutMember("clothes = {\n\tfirst = {\n", "clothes", "first", "first = { }"); !errors.Is(err, ErrUnreadable) {
		t.Errorf("err %v, want ErrUnreadable", err)
	}
}

func FuzzPutMember(f *testing.F) {
	f.Add(group, "clothes", "third")
	f.Add("a = { b = {", "a", "b")

	f.Fuzz(func(t *testing.T, file, block, key string) {
		if !IsKey(block) || !IsKey(key) {
			return
		}

		merged, err := PutMember(file, block, key, key+" = { }")
		if err != nil {
			return
		}

		document := Parse(merged)
		if index := lastDefinition(document, block); index < 0 {
			t.Errorf("%q does not define %q after putting a member in", merged, block)
		} else if _, ok := document.Fields[index].Value.Get(key); !ok {
			t.Errorf("%q has no %q in %q after putting it in", merged, key, block)
		}
	})
}

func FuzzPutDefinition(f *testing.F) {
	f.Add(kept, "second", "renamed")
	f.Add("a = {", "a", "a")

	f.Fuzz(func(t *testing.T, file, replace, key string) {
		merged, _, err := PutDefinition(file, replace, key, key+" = { }")
		if err == nil && !Defines(merged, key) && IsKey(key) {
			t.Errorf("%q does not define %q after putting it in", merged, key)
		}
	})
}
