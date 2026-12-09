package handler

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/rs/zerolog/log"
)

const (
	// uploadChunkBytes is the raw size of each chunk but the last. Its base64
	// form is 8 MiB.
	uploadChunkBytes = 6291456

	// oneMessageUploadLimit is the largest file that the relay sends to a
	// module with no chunked transfer. Its one message stays under the Chrome
	// string limit.
	oneMessageUploadLimit = 250 << 20

	oldModuleUploadError = "The connected Foundry module accepts uploads of at most 250 MB. Update the module to 4.0.0 or later."
	badUploadBase64Error = "fileData is not valid base64."
	notDataURLError      = "fileData must be a base64 data URL, for example data:image/png;base64,iVBORw0KGgo="
	emptyUploadError     = "The file is empty."
	uploadDisconnected   = "Foundry disconnected during the upload."
)

var (
	// chunkWriteTimeout is the time that each chunk write has to end.
	chunkWriteTimeout = 60 * time.Second
	// chunkWriteGrace is the extra time that the write pump gives a chunk
	// after the handler stops to wait for it. The handler can then queue the
	// abort before a failed write closes the connection.
	chunkWriteGrace = 10 * time.Second
)

var (
	errBadUploadData = errors.New(badUploadBase64Error)
	errNotDataURL    = errors.New(notDataURLError)
)

// chunkSource is the file of a chunked upload: data gives its raw bytes.
type chunkSource struct {
	data     io.Reader
	size     int64
	mimeType string
}

// jsonChunkSource reads the fileData data URL of a JSON body, from the JSON
// string content in span. It checks the data before the first message, thus
// a later read gives no decode error.
//
// A browser decodes a data URL with the "forgiving base64" rules: ASCII white
// space is ignored and the padding is optional. A module that gets the file in
// one message decodes it in the browser, thus the relay accepts the same
// input here. A caller that made fileData with a tool that wraps lines keeps
// its upload.
func jsonChunkSource(spool io.ReaderAt, span stringSpan, mimeType string) (chunkSource, error) {
	content := span.contentReader(spool)
	header, headerLen, err := readDataURLHeader(content)
	if err != nil {
		return chunkSource{}, err
	}
	urlType, ok := strings.CutPrefix(header, "data:")
	if !ok {
		return chunkSource{}, errNotDataURL
	}
	// The ";base64" marker is optional. The module of release 3.4.1 decoded
	// the text after the comma as base64 and did not look for the marker, thus
	// a caller that leaves it out keeps its upload.
	urlType = strings.TrimSuffix(urlType, ";base64")
	dataOffset := span.start + 1 + headerLen
	dataLen := span.contentLen() - headerLen
	size, err := base64DataSize(io.NewSectionReader(spool, dataOffset, dataLen))
	if err != nil {
		return chunkSource{}, err
	}
	data := &base64Chars{br: bufio.NewReaderSize(io.NewSectionReader(spool, dataOffset, dataLen), 64<<10)}
	return chunkSource{
		// base64Chars gives no padding, and a browser ignores the unused bits
		// of the last character, as the raw encoding does.
		data:     base64.NewDecoder(base64.RawStdEncoding, data),
		size:     size,
		mimeType: uploadMIME(mimeType, urlType, ""),
	}, nil
}

// readDataURLHeader reads the JSON string content up to the first comma. It
// gives the header without the comma, and the number of raw bytes up to and
// with the comma.
func readDataURLHeader(r io.Reader) (string, int64, error) {
	const maxHeader = 512
	br := bufio.NewReaderSize(r, maxHeader)
	raw, err := br.Peek(maxHeader)
	if err != nil && err != io.EOF {
		return "", 0, err
	}
	i := bytes.IndexByte(raw, ',')
	if i < 0 {
		return "", 0, errNotDataURL
	}
	hr := bufio.NewReader(bytes.NewReader(raw[:i]))
	header := make([]byte, 0, i)
	for {
		b, err := readJSONStringByte(hr)
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", 0, errNotDataURL
		}
		header = append(header, b)
	}
	return string(header), int64(i + 1), nil
}

// readJSONStringByte gives the next character of JSON string content, with
// its escape decoded. Some JSON encoders escape characters that need no escape
// (\/ for a slash, \u002B for a plus sign), and a line break in the data is
// always an escape. A data URL and base64 are ASCII, thus a character above
// 0x7F is an error.
func readJSONStringByte(br *bufio.Reader) (byte, error) {
	b, err := br.ReadByte()
	if err != nil || b != '\\' {
		return b, err
	}
	if b, err = br.ReadByte(); err != nil {
		return 0, errBadUploadData
	}
	switch b {
	case '"', '\\', '/':
		return b, nil
	case 'b':
		return '\b', nil
	case 'f':
		return '\f', nil
	case 'n':
		return '\n', nil
	case 'r':
		return '\r', nil
	case 't':
		return '\t', nil
	case 'u':
		var hex [4]byte
		if _, err := io.ReadFull(br, hex[:]); err != nil {
			return 0, errBadUploadData
		}
		v, err := strconv.ParseUint(string(hex[:]), 16, 16)
		if err != nil || v > 0x7f {
			return 0, errBadUploadData
		}
		return byte(v), nil
	}
	return 0, errBadUploadData
}

// isBase64Space tells if b is ASCII white space, which the forgiving base64
// rules ignore.
func isBase64Space(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\f' || b == '\r'
}

// base64DataSize checks base64 data in JSON string content and gives the
// size of the decoded bytes. It applies the forgiving base64 rules: white
// space is ignored, and the data can have its padding or no padding.
func base64DataSize(r io.Reader) (int64, error) {
	br := bufio.NewReaderSize(r, 64<<10)
	var n, pad int64
	for {
		b, err := readJSONStringByte(br)
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, err
		}
		switch {
		case isBase64Space(b):
		case b == '=':
			pad++
			if pad > 2 {
				return 0, errBadUploadData
			}
		case pad > 0:
			return 0, errBadUploadData
		case 'A' <= b && b <= 'Z', 'a' <= b && b <= 'z', '0' <= b && b <= '9', b == '+', b == '/':
			n++
		default:
			return 0, errBadUploadData
		}
	}
	// Padding, when present, must make the length a multiple of 4. One
	// character more than a multiple of 4 holds less than one byte.
	if (pad > 0 && (n+pad)%4 != 0) || n%4 == 1 {
		return 0, errBadUploadData
	}
	return n * 3 / 4, nil
}

// base64Chars gives only the base64 characters of JSON string content: it
// decodes each escape, and drops the white space and the padding.
// base64DataSize has already refused every other character.
type base64Chars struct{ br *bufio.Reader }

func (c *base64Chars) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		b, err := readJSONStringByte(c.br)
		if err != nil {
			return n, err
		}
		if isBase64Space(b) || b == '=' {
			continue
		}
		p[n] = b
		n++
	}
	return n, nil
}

// uploadMIME gives the first valid media type of the mimeType param, the
// type of the data URL and the Content-Type, else application/octet-stream.
func uploadMIME(candidates ...string) string {
	for _, c := range candidates {
		if mt, _, err := mime.ParseMediaType(c); err == nil && mt != "" {
			return mt
		}
	}
	return "application/octet-stream"
}

func chunkCount(size int64) int {
	if size <= 0 {
		return 1
	}
	return int((size + uploadChunkBytes - 1) / uploadChunkBytes)
}

// writeUploadResponse gives the module answer to the caller. nil means that
// the pending request expired.
func writeUploadResponse(w http.ResponseWriter, resp *ws.WSResponse) {
	if resp == nil {
		helpers.WriteError(w, http.StatusGatewayTimeout, "Upload timed out")
		return
	}
	if resp.RawData != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		w.Write(resp.RawData)
		return
	}
	helpers.WriteJSON(w, resp.StatusCode, resp.Data)
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

// sendChunkedUpload sends the file to a client with upload-chunk-v1: first
// payload as the upload-file message, then the chunks. It reads and encodes
// a chunk only after the write of the one before it ends, thus it holds one
// chunk in memory. It calls release after the last chunk write, because the
// file is then not necessary. It writes the answer to w.
func sendChunkedUpload(w http.ResponseWriter, r *http.Request, client *ws.Client, pending *ws.PendingRequests,
	payload map[string]any, src chunkSource, wait time.Duration, release func()) {
	requestID, _ := payload["requestId"].(string)
	total := chunkCount(src.size)
	payload["transfer"] = "chunked"
	payload["uploadId"] = requestID
	payload["size"] = src.size
	payload["chunkCount"] = total
	payload["chunkBytes"] = uploadChunkBytes
	payload["mimeType"] = src.mimeType
	first, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("Failed to encode upload message")
		helpers.WriteError(w, http.StatusInternalServerError, "Failed to send upload request")
		return
	}

	responseCh := make(chan *ws.WSResponse, 1)
	if !pending.Store(requestID, &ws.PendingRequest{
		ResponseCh: responseCh, Type: "upload-file", ClientID: client.ID(), Timestamp: time.Now(),
		MaxAge: wait,
	}) {
		helpers.WriteError(w, http.StatusInternalServerError, "Internal error: request ID collision")
		return
	}
	defer pending.Delete(requestID)
	deadline := time.NewTimer(wait)
	defer deadline.Stop()

	fail := func(status int, msg, reason string) {
		client.Send(map[string]any{"type": "upload-file-abort", "uploadId": requestID, "reason": reason})
		if status != 0 {
			helpers.WriteError(w, status, msg)
		}
	}
	// The pending cleanup can expire the request just before the deadline
	// timer fires. Both are the end of the wait.
	answer := func(resp *ws.WSResponse) {
		if resp != nil && resp.Expired {
			fail(http.StatusGatewayTimeout, "Upload timed out", "timeout")
			return
		}
		writeUploadResponse(w, resp)
	}

	raw := make([]byte, uploadChunkBytes)
	enc := make([]byte, base64.StdEncoding.EncodedLen(uploadChunkBytes))
	writeDone := client.SendStreamWithin(first, bytes.NewReader(nil), nil, chunkWriteTimeout+chunkWriteGrace)
	var remaining = src.size
	for index := 0; ; index++ {
		stall := time.NewTimer(chunkWriteTimeout)
		select {
		case err := <-writeDone:
			stall.Stop()
			if err != nil {
				log.Warn().Err(err).Str("clientId", client.ID()).Msg("Upload chunk write failed")
				if isTimeout(err) {
					fail(http.StatusGatewayTimeout, "Upload to Foundry stalled.", "stalled")
				} else {
					fail(http.StatusBadGateway, uploadDisconnected, "write failed")
				}
				return
			}
		case resp := <-responseCh:
			stall.Stop()
			answer(resp)
			return
		case <-client.Done():
			stall.Stop()
			helpers.WriteError(w, http.StatusBadGateway, uploadDisconnected)
			return
		case <-r.Context().Done():
			stall.Stop()
			fail(0, "", "caller gone")
			return
		case <-deadline.C:
			stall.Stop()
			fail(http.StatusGatewayTimeout, "Upload timed out", "timeout")
			return
		case <-stall.C:
			fail(http.StatusGatewayTimeout, "Upload to Foundry stalled.", "stalled")
			return
		}
		// An early result stops the chunks.
		select {
		case resp := <-responseCh:
			answer(resp)
			return
		default:
		}
		if index == total {
			release()
			break
		}

		n := int(min(remaining, uploadChunkBytes))
		if _, err := io.ReadFull(src.data, raw[:n]); err != nil {
			log.Error().Err(err).Msg("Failed to read upload chunk")
			fail(http.StatusInternalServerError, "Failed to send upload request", "read failed")
			return
		}
		remaining -= int64(n)
		encLen := base64.StdEncoding.EncodedLen(n)
		base64.StdEncoding.Encode(enc, raw[:n])
		prefix, suffix, err := streamFrame(map[string]any{
			"type": "upload-file-chunk", "uploadId": requestID,
			"index": index, "total": total, "final": index == total-1, "bytes": n,
		}, "data")
		if err != nil {
			log.Error().Err(err).Msg("Failed to frame upload chunk")
			fail(http.StatusInternalServerError, "Failed to send upload request", "send failed")
			return
		}
		writeDone = client.SendStreamWithin(prefix, bytes.NewReader(enc[:encLen]), suffix, chunkWriteTimeout+chunkWriteGrace)
	}

	select {
	case resp := <-responseCh:
		answer(resp)
	case <-client.Done():
		helpers.WriteError(w, http.StatusBadGateway, uploadDisconnected)
	case <-r.Context().Done():
		fail(0, "", "caller gone")
	case <-deadline.C:
		fail(http.StatusGatewayTimeout, "Upload timed out", "timeout")
	}
}
