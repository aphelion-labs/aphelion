package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// value is a JSON value of the hub's answer as a tool returns it. An object
// keeps the order of its fields, so that notice stays first (requirement
// "The statement about a coming replacement stays at the top"), and a list
// or a text can be shown in part (budget.go).
type value struct {
	kind  byte     // '{', '[' or '"'; 0 for a number, true, false or null
	keys  []string // an object's names, in order
	vals  []*value // an object's values, in the order of keys
	items []*value // a list's items
	shown int      // how many items the answer holds, from the first
	text  string   // a text
	keep  int      // how many bytes of text the answer holds, from the first
	raw   string   // a number, true, false or null, as the hub wrote it
	gone  bool     // the answer leaves this field out

	// Where the answer stands in a list or a text that comes in parts.
	before int   // the items or bytes before the first one here
	more   int   // the items after the last one here that the tool did not ask for again
	page   *rest // names the items of a list that the tool goes on in with start; nil for another list

	// How many bytes it takes as JSON, for budget.go, which tries many ways to
	// shorten an answer and so counts instead of writing each.
	full, size int      // the characters of a text, all and those that the answer holds
	says       int      // of a list or a text, the sentence of cut about it at most
	own, whole int      // without and with the items of the lists in it, and with a comma after it
	said       int      // the sentences of cut about the texts in own at most
	lists      []*value // the lists in it, but not those in their items
	long       bool     // a text that does not fit beside the least of everything else
}

// errMoreThanOne is the hub's answer holding more than one JSON value.
var errMoreThanOne = errors.New("the hub's answer holds more than one value")

// parse reads the hub's answer b.
func parse(b []byte) (*value, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	v, err := parseValue(d)
	if err != nil {
		return nil, err
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return nil, errMoreThanOne
	}
	return v, nil
}

func parseValue(d *json.Decoder) (*value, error) {
	t, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch t := t.(type) {
	case json.Delim:
		v := &value{kind: byte(t)}
		for d.More() {
			if v.kind == '{' {
				k, err := d.Token()
				if err != nil {
					return nil, err
				}
				v.keys = append(v.keys, k.(string)) // a decoder gives the name of a field as a string
			}
			e, err := parseValue(d)
			if err != nil {
				return nil, err
			}
			if v.kind == '{' {
				v.vals = append(v.vals, e)
			} else {
				v.items = append(v.items, e)
			}
		}
		v.shown = len(v.items)
		_, err = d.Token() // the closing delimiter
		return v, err
	case string:
		return &value{kind: '"', text: t, keep: len(t)}, nil
	case json.Number:
		return &value{raw: t.String()}, nil
	case bool:
		return &value{raw: strconv.FormatBool(t)}, nil
	default:
		return &value{raw: "null"}, nil
	}
}

// get returns the field key of an object, or nil.
func (v *value) get(key string) *value {
	for i, k := range v.keys {
		if k == key {
			return v.vals[i]
		}
	}
	return nil
}

// drop removes the field key of an object.
func (v *value) drop(key string) {
	for i, k := range v.keys {
		if k == key {
			v.keys = append(v.keys[:i], v.keys[i+1:]...)
			v.vals = append(v.vals[:i], v.vals[i+1:]...)
			return
		}
	}
}

// from leaves out the items of a list before start, a place counted from 1
// as the hub counts it (kb.ParsePlace); 0 is the first. cut then says to go
// on in the list with start, and names what was left out with one and many
// (design.md, D4, "Where the rest is").
func (v *value) from(start int, one, many string) {
	v.items = v.items[min(max(start, 1)-1, len(v.items)):]
	v.shown = len(v.items)
	v.goesOn(start, one, many)
}

// goesOn is from for a list whose items before start the hub left out.
func (v *value) goesOn(start int, one, many string) {
	v.before, v.page = max(start, 1)-1, &rest{one: one, many: many}
}

// measure sets own, whole, said and lists of v and everything in it, from the
// size of each text. The names of the hub's fields hold nothing that is
// escaped.
func (v *value) measure() {
	n := len(v.raw) + len(",")
	v.said, v.lists = 0, v.lists[:0]
	switch v.kind {
	case '{':
		n += len("{}")
	case '[':
		n += len("[]")
		v.lists = append(v.lists, v)
	case '"':
		n += len(`""`) + v.size
		if v.keep < len(v.text) {
			v.said = v.says
		}
	}
	v.own, v.whole = n, n
	for i, k := range v.keys {
		e := v.vals[i]
		if e.gone {
			continue
		}
		e.measure()
		name := len(`"":`) + len(k)
		v.own, v.whole, v.said = v.own+name+e.own, v.whole+name+e.whole, v.said+e.said
		v.lists = append(v.lists, e.lists...)
	}
	for _, e := range v.items {
		e.measure()
		v.whole += e.whole
	}
	for _, sum := range []*int{&v.own, &v.whole} {
		if *sum > n {
			*sum -= len(",") // none after the last one
		}
	}
}

// now is how many bytes v takes with the items that are shown, with a comma
// after it, and the sentences of cut about what is in it at most. It adds up
// what measure found, so that a try costs only the lists that are shown.
func (v *value) now() (n, said int) {
	n, said = v.own, v.said
	for _, l := range v.lists {
		for _, e := range l.items[:l.shown] {
			en, es := e.now()
			n, said = n+en, said+es
		}
		if l.shown > 0 {
			n -= len(",") // none after the last one
		}
		if l.shown < len(l.items) || l.more > 0 {
			said += l.says
		}
	}
	return n, said
}

// encode writes v as the answer shows it.
func (v *value) encode() []byte {
	var b bytes.Buffer
	v.write(&b)
	return b.Bytes()
}

func (v *value) write(b *bytes.Buffer) {
	switch v.kind {
	case '{':
		b.WriteByte('{')
		n := 0
		for i, k := range v.keys {
			if v.vals[i].gone {
				continue
			}
			if n++; n > 1 {
				b.WriteByte(',')
			}
			writeText(b, k)
			b.WriteByte(':')
			v.vals[i].write(b)
		}
		b.WriteByte('}')
	case '[':
		b.WriteByte('[')
		for i, e := range v.items[:v.shown] {
			if i > 0 {
				b.WriteByte(',')
			}
			e.write(b)
		}
		b.WriteByte(']')
	case '"':
		writeText(b, v.text[:v.keep])
	default:
		b.WriteString(v.raw)
	}
}

// writeText writes s as a JSON string. A decoder has made s valid UTF-8,
// and a text is only cut between two characters.
func writeText(b *bytes.Buffer, s string) {
	b.WriteByte('"')
	for _, r := range s {
		writeRune(b, r)
	}
	b.WriteByte('"')
}

// writeRune writes r as a JSON string holds it.
func writeRune(b *bytes.Buffer, r rune) {
	switch {
	case r == '"' || r == '\\':
		b.WriteByte('\\')
		b.WriteRune(r)
	case r == '\n':
		b.WriteString(`\n`)
	case r == '\r':
		b.WriteString(`\r`)
	case r == '\t':
		b.WriteString(`\t`)
	case r < ' ' || unseen(r):
		writeEscape(b, r)
	default:
		b.WriteRune(r)
	}
}

// unseen reports whether r is a character that a reader cannot see, which
// an answer holds as its escape: what the hub's notice escapes, the
// characters that strconv.IsPrint rejects and the rest of Unicode's
// Default_Ignorable_Code_Point (kb's quoted; design.md, D5; requirement
// "Text in an answer is tidy").
func unseen(r rune) bool {
	return !strconv.IsPrint(r) || r > unicode.MaxASCII && unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

// tidyError is the error s with each character that a reader cannot see
// written as its JSON escape, but line breaks, which an error may hold.
func tidyError(s string) string {
	var b bytes.Buffer
	for _, r := range s {
		if r != '\n' && unseen(r) {
			writeEscape(&b, r)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// escapedRuneLen is how many bytes writeRune writes for r.
func escapedRuneLen(r rune) int {
	switch {
	case r == '"' || r == '\\' || r == '\n' || r == '\r' || r == '\t':
		return len(`\n`)
	case r < ' ' || unseen(r):
		return len(`\u0000`) * utf16.RuneLen(r)
	default:
		return utf8.RuneLen(r)
	}
}

// escapedLen is how many bytes writeText writes for s, without the quotes.
func escapedLen(s string) int {
	n := 0
	for _, r := range s {
		n += escapedRuneLen(r)
	}
	return n
}

// writeEscape writes r as a JSON escape: \uXXXX, or two of them, a UTF-16
// surrogate pair, above U+FFFF (RFC 8259, section 7).
func writeEscape(b *bytes.Buffer, r rune) {
	if r1, r2 := utf16.EncodeRune(r); r1 != '\uFFFD' {
		_, _ = fmt.Fprintf(b, `\u%04x\u%04x`, r1, r2)
		return
	}
	_, _ = fmt.Fprintf(b, `\u%04x`, r)
}
