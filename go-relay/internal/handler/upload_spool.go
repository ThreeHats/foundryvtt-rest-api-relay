package handler

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"unicode/utf8"
)

// maxSpooledUploads is the number of uploads that one instance spools to disk
// at the same time. Each one can use MAX_UPLOAD_SIZE_MB of disk.
const maxSpooledUploads = 4

// maxUploadsPerAccount is the number of these uploads that one account can
// hold at the same time, with all its API keys together, thus one account
// cannot use all of them.
const maxUploadsPerAccount = 2

// uploadSlots counts the uploads in progress on the instance and for each account.
type uploadSlots struct {
	mu     sync.Mutex
	total  int
	perKey map[string]int
}

// acquire takes a slot for key. instanceFull tells which cap stopped it.
func (s *uploadSlots) acquire(key string) (ok, instanceFull bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.total >= maxSpooledUploads {
		return false, true
	}
	if s.perKey[key] >= maxUploadsPerAccount {
		return false, false
	}
	if s.perKey == nil {
		s.perKey = make(map[string]int)
	}
	s.total++
	s.perKey[key]++
	return true, false
}

func (s *uploadSlots) release(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.total--
	if s.perKey[key] <= 1 {
		delete(s.perKey, key)
	} else {
		s.perKey[key]--
	}
}

// newSpool makes the temp file that holds an upload body while the relay
// sends it to Foundry.
func newSpool() (*os.File, error) {
	return os.CreateTemp("", "relay-upload-*")
}

func removeSpool(f *os.File) {
	f.Close()
	os.Remove(f.Name())
}

// stringSpan is the position of a JSON string in a file: start is the offset
// of the opening quote, end is the offset after the closing quote.
type stringSpan struct {
	start, end int64
}

// contentReader gives the bytes between the quotes. They are valid JSON string
// content as they are.
func (s stringSpan) contentReader(r io.ReaderAt) *io.SectionReader {
	return io.NewSectionReader(r, s.start+1, s.end-s.start-2)
}

func (s stringSpan) contentLen() int64 { return s.end - s.start - 2 }

// errUploadFieldsTooLarge tells that the JSON body without the file data is
// larger than the limit of parseUploadJSON.
var errUploadFieldsTooLarge = errors.New("the upload fields are too large")

// parseUploadJSON reads a spooled JSON body. It finds the string value of the
// top-level key field, and parses all other fields with encoding/json from the
// body with that value cut out. These other fields are held in memory, thus
// they are at most maxRest bytes, else the error is errUploadFieldsTooLarge.
// A maxRest of 0 or less means no limit.
// found is false when the key is absent or its value is not a string. An empty
// body gives a nil map.
func parseUploadJSON(f io.ReaderAt, size int64, field string, maxRest int64) (body map[string]any, span stringSpan, found bool, err error) {
	if size == 0 {
		return nil, span, false, nil
	}
	span, found, err = findTopLevelString(io.NewSectionReader(f, 0, size), field)
	if err != nil {
		return nil, span, false, fmt.Errorf("invalid JSON: %w", err)
	}
	var rest io.Reader = io.NewSectionReader(f, 0, size)
	if found {
		rest = io.MultiReader(
			io.NewSectionReader(f, 0, span.start),
			bytes.NewReader([]byte(`""`)),
			io.NewSectionReader(f, span.end, size-span.end),
		)
	}
	if maxRest > 0 {
		rest = io.LimitReader(rest, maxRest+1)
	}
	data, err := io.ReadAll(rest)
	if err != nil {
		return nil, span, false, fmt.Errorf("failed to read request body: %w", err)
	}
	if maxRest > 0 && int64(len(data)) > maxRest {
		return nil, span, false, errUploadFieldsTooLarge
	}
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, span, false, fmt.Errorf("invalid JSON: %w", err)
	}
	return body, span, found, nil
}

var (
	errNotObject   = errors.New("the body is not a JSON object")
	errBadSyntax   = errors.New("syntax error")
	errBadString   = errors.New("a string has an invalid character or escape")
	errUnexpectEOF = errors.New("unexpected end of JSON input")
)

// maxKeptKey is the length after which findTopLevelString stops to keep the
// bytes of a key. The longest form of a short key name, with each character
// as a \u escape, is 6 bytes for each character.
const maxKeptKey = 128

// findTopLevelString scans a JSON object and gives the span of the string
// value of the top-level key field. When the key occurs more than one time,
// the last one counts, as in encoding/json. It checks that this value is one
// complete JSON string with valid UTF-8. It checks the rest of the syntax
// only as far as it must to find the top-level keys: encoding/json checks the
// rest. It does not recurse, thus deep nesting cannot use up the stack.
func findTopLevelString(r io.Reader, field string) (span stringSpan, found bool, err error) {
	s := &jsonScanner{r: bufio.NewReaderSize(r, 64<<10)}
	b, err := s.nonSpace()
	if err != nil {
		return span, false, err
	}
	if b != '{' {
		return span, false, errNotObject
	}
	if b, err = s.nonSpace(); err != nil {
		return span, false, err
	}
	if b == '}' {
		return span, false, nil
	}
	for {
		if b != '"' {
			return span, false, errBadSyntax
		}
		key, err := s.str(maxKeptKey)
		if err != nil {
			return span, false, err
		}
		if b, err = s.nonSpace(); err != nil {
			return span, false, err
		}
		if b != ':' {
			return span, false, errBadSyntax
		}
		if b, err = s.nonSpace(); err != nil {
			return span, false, err
		}
		isField := keyEquals(key, field)
		if b == '"' {
			start := s.pos - 1
			if _, err := s.str(0); err != nil {
				return span, false, err
			}
			if isField {
				span, found = stringSpan{start: start, end: s.pos}, true
			}
		} else {
			if isField {
				found = false
			}
			if err := s.skipValue(b); err != nil {
				return span, false, err
			}
		}
		if b, err = s.nonSpace(); err != nil {
			return span, false, err
		}
		switch b {
		case '}':
			return span, found, nil
		case ',':
			if b, err = s.nonSpace(); err != nil {
				return span, false, err
			}
		default:
			return span, false, errBadSyntax
		}
	}
}

// keyEquals compares the raw bytes of a key, escapes included, with name.
func keyEquals(raw []byte, name string) bool {
	if raw == nil {
		return false
	}
	if bytes.IndexByte(raw, '\\') < 0 {
		return string(raw) == name
	}
	var key string
	if err := json.Unmarshal(append(append([]byte{'"'}, raw...), '"'), &key); err != nil {
		return false
	}
	return key == name
}

type jsonScanner struct {
	r   *bufio.Reader
	pos int64
}

func (s *jsonScanner) next() (byte, error) {
	b, err := s.r.ReadByte()
	if err != nil {
		if err == io.EOF {
			err = errUnexpectEOF
		}
		return 0, err
	}
	s.pos++
	return b, nil
}

func (s *jsonScanner) unread() {
	s.r.UnreadByte()
	s.pos--
}

func (s *jsonScanner) nonSpace() (byte, error) {
	for {
		b, err := s.next()
		if err != nil {
			return 0, err
		}
		switch b {
		case ' ', '\t', '\n', '\r':
		default:
			return b, nil
		}
	}
}

// str reads the rest of a string after its opening quote and checks it. It
// gives the raw bytes when they are at most keep bytes long, else nil.
func (s *jsonScanner) str(keep int) ([]byte, error) {
	var raw []byte
	if keep > 0 {
		raw = make([]byte, 0, 16)
	}
	var seq [utf8.UTFMax]byte
	for {
		b, err := s.next()
		if err != nil {
			return nil, err
		}
		if b == '"' {
			return raw, nil
		}
		switch {
		case b == '\\':
			e, err := s.next()
			if err != nil {
				return nil, err
			}
			raw = keepByte(raw, keep, b)
			raw = keepByte(raw, keep, e)
			switch e {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
			case 'u':
				for i := 0; i < 4; i++ {
					h, err := s.next()
					if err != nil {
						return nil, err
					}
					if !isHex(h) {
						return nil, errBadString
					}
					raw = keepByte(raw, keep, h)
				}
			default:
				return nil, errBadString
			}
		case b < 0x20:
			return nil, errBadString
		case b < utf8.RuneSelf:
			raw = keepByte(raw, keep, b)
		default:
			n := utf8SeqLen(b)
			if n == 0 {
				return nil, errBadString
			}
			seq[0] = b
			for i := 1; i < n; i++ {
				if seq[i], err = s.next(); err != nil {
					return nil, err
				}
			}
			if !utf8.Valid(seq[:n]) {
				return nil, errBadString
			}
			for _, c := range seq[:n] {
				raw = keepByte(raw, keep, c)
			}
		}
	}
}

func keepByte(raw []byte, keep int, b byte) []byte {
	if raw == nil || len(raw) >= keep {
		return nil
	}
	return append(raw, b)
}

func isHex(b byte) bool {
	return '0' <= b && b <= '9' || 'a' <= b && b <= 'f' || 'A' <= b && b <= 'F'
}

// utf8SeqLen gives the length of the UTF-8 sequence that starts with b, or 0
// when b cannot start a sequence.
func utf8SeqLen(b byte) int {
	switch {
	case b&0xE0 == 0xC0:
		return 2
	case b&0xF0 == 0xE0:
		return 3
	case b&0xF8 == 0xF0:
		return 4
	}
	return 0
}

// skipValue skips a value that is not a string. b is its first byte. It
// counts the depth of objects and arrays, and stops before the comma or the
// closing brace that ends the value.
func (s *jsonScanner) skipValue(b byte) error {
	depth := 0
	for {
		switch b {
		case '"':
			if _, err := s.str(0); err != nil {
				return err
			}
		case '{', '[':
			depth++
		case '}', ']':
			if depth == 0 {
				s.unread()
				return nil
			}
			depth--
		case ',':
			if depth == 0 {
				s.unread()
				return nil
			}
		}
		var err error
		if b, err = s.next(); err != nil {
			return err
		}
	}
}

// streamFrame splits the JSON of payload around the string value of field.
// prefix ends with the opening quote of the value and suffix starts with its
// closing quote. prefix, the JSON string content of the value and suffix
// together are the bytes that json.Marshal gives for the payload.
func streamFrame(payload map[string]any, field string) (prefix, suffix []byte, err error) {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, nil, err
	}
	marker := "stream-" + hex.EncodeToString(nonce[:])
	framed := make(map[string]any, len(payload)+1)
	for k, v := range payload {
		framed[k] = v
	}
	framed[field] = marker
	data, err := json.Marshal(framed)
	if err != nil {
		return nil, nil, err
	}
	key, _ := json.Marshal(field)
	needle := append(append(key, ':', '"'), marker...)
	i := bytes.Index(data, needle)
	if i < 0 {
		return nil, nil, errors.New("stream marker not found")
	}
	cut := i + len(key) + 2
	return data[:cut:cut], data[cut+len(marker):], nil
}

// jsonStringContent gives s as JSON string content, without the quotes.
func jsonStringContent(s string) []byte {
	data, _ := json.Marshal(s)
	return data[1 : len(data)-1]
}

// base64Reader gives the standard base64 encoding of the bytes of src. Only
// the last block has padding, thus the output is one valid base64 string.
type base64Reader struct {
	src io.Reader
	in  []byte
	out []byte
	buf []byte
	err error
}

func newBase64Reader(src io.Reader) *base64Reader {
	const block = 3 * 16 << 10
	return &base64Reader{
		src: src,
		in:  make([]byte, block),
		buf: make([]byte, base64.StdEncoding.EncodedLen(block)),
	}
}

func (b *base64Reader) Read(p []byte) (int, error) {
	for len(b.out) == 0 {
		if b.err != nil {
			return 0, b.err
		}
		n, err := io.ReadFull(b.src, b.in)
		if n > 0 {
			base64.StdEncoding.Encode(b.buf, b.in[:n])
			b.out = b.buf[:base64.StdEncoding.EncodedLen(n)]
		}
		switch err {
		case nil:
		case io.EOF, io.ErrUnexpectedEOF:
			b.err = io.EOF
		default:
			b.err = err
		}
	}
	n := copy(p, b.out)
	b.out = b.out[n:]
	return n, nil
}

// readErrReader keeps the first read error that is not io.EOF. It tells a
// read error from a write error after io.Copy.
type readErrReader struct {
	r   io.Reader
	err error
}

func (e *readErrReader) Read(p []byte) (int, error) {
	n, err := e.r.Read(p)
	if err != nil && err != io.EOF && e.err == nil {
		e.err = err
	}
	return n, err
}
