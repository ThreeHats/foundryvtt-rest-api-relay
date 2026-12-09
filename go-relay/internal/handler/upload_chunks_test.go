package handler

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/gorilla/websocket"
)

// worldTestKey is the key of the fake worlds. It has more than 8 characters,
// because AddClientWithToken logs the first 8.
const worldTestKey = "master1-upload-chunks"

// dialWorld connects a fake Foundry world with the given features query.
func dialWorld(t *testing.T, rig *wsRig, clientID, features string) *websocket.Conn {
	t.Helper()
	url := "ws" + strings.TrimPrefix(rig.srv.URL, "http") + "/?id=" + clientID + "&key=" + worldTestKey + "&features=" + features
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	waitRegistered(t, rig.mgr, clientID)
	return conn
}

func readJSONMessage(t *testing.T, conn *websocket.Conn) map[string]any {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	var m map[string]any
	if err := conn.ReadJSON(&m); err != nil {
		t.Errorf("read failed: %v", err)
		return nil
	}
	return m
}

type chunkedResult struct {
	first  map[string]any
	chunks []map[string]any
	joined []byte
}

// receiveChunked reads message 1 and every chunk, then resolves the upload.
func receiveChunked(t *testing.T, conn *websocket.Conn, pending *ws.PendingRequests) <-chan chunkedResult {
	return receiveChunkedThen(t, conn, pending, nil)
}

// receiveChunkedThen is receiveChunked, but it calls beforeResolve after the
// final chunk and before it resolves the upload.
func receiveChunkedThen(t *testing.T, conn *websocket.Conn, pending *ws.PendingRequests, beforeResolve func()) <-chan chunkedResult {
	out := make(chan chunkedResult, 1)
	go func() {
		var res chunkedResult
		defer func() { out <- res }()
		res.first = readJSONMessage(t, conn)
		if res.first == nil {
			return
		}
		for {
			m := readJSONMessage(t, conn)
			if m == nil {
				return
			}
			data, err := base64.StdEncoding.DecodeString(m["data"].(string))
			if err != nil {
				t.Errorf("chunk %v: %v", m["index"], err)
				return
			}
			delete(m, "data")
			m["decoded"] = len(data)
			res.chunks = append(res.chunks, m)
			res.joined = append(res.joined, data...)
			if m["final"] == true {
				if beforeResolve != nil {
					beforeResolve()
				}
				pending.Resolve(m["uploadId"].(string), http.StatusOK, map[string]any{"ok": true})
				return
			}
		}
	}()
	return out
}

func patternBytes(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*31 + i>>11)
	}
	return b
}

func chunkedRig(t *testing.T, clientID, features string, maxMB int) (*ws.PendingRequests, *websocket.Conn, http.HandlerFunc, *ws.ClientManager) {
	t.Helper()
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	conn := dialWorld(t, rig, clientID, features)
	return pending, conn, uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: maxMB}), mgr
}

func doUpload(handler http.HandlerFunc, clientID, query, contentType string, body io.Reader) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/upload?clientId="+clientID+query, body)
	r.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	handler(w, withReqCtx(r, scopedTestCtx(worldTestKey, clientID)))
	return w
}

func checkChunks(t *testing.T, res chunkedResult, file []byte, wantMIME string) {
	t.Helper()
	f := res.first
	if f["type"] != "upload-file" || f["transfer"] != "chunked" || f["uploadId"] != f["requestId"] {
		t.Fatalf("message 1 = %v", f)
	}
	if _, has := f["fileData"]; has {
		t.Fatal("message 1 has fileData")
	}
	wantCount := chunkCount(int64(len(file)))
	if f["size"] != float64(len(file)) || f["chunkCount"] != float64(wantCount) ||
		f["chunkBytes"] != float64(uploadChunkBytes) || f["mimeType"] != wantMIME {
		t.Fatalf("message 1 = %v", f)
	}
	if len(res.chunks) != wantCount {
		t.Fatalf("got %d chunks, want %d", len(res.chunks), wantCount)
	}
	for i, c := range res.chunks {
		final := i == wantCount-1
		if c["type"] != "upload-file-chunk" || c["uploadId"] != f["uploadId"] || c["index"] != float64(i) ||
			c["total"] != float64(wantCount) || c["final"] != final || c["bytes"] != float64(c["decoded"].(int)) {
			t.Fatalf("chunk %d = %v", i, c)
		}
		if !final && c["decoded"] != uploadChunkBytes {
			t.Fatalf("chunk %d holds %v bytes", i, c["decoded"])
		}
	}
	if !bytes.Equal(res.joined, file) {
		t.Fatal("the joined chunks differ from the file")
	}
}

func TestChunkedUploadBinary(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	pending, conn, handler, _ := chunkedRig(t, "chunk-bin", ws.FeatureUploadChunk, 30)
	file := patternBytes(20 << 20)
	// The relay deletes the spool file after the last chunk write, before
	// the module result.
	spoolGone := make(chan bool, 1)
	got := receiveChunkedThen(t, conn, pending, func() {
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			if entries, err := os.ReadDir(tmp); err == nil && len(entries) == 0 {
				spoolGone <- true
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		spoolGone <- false
	})
	w := doUpload(handler, "chunk-bin", "&path=u&filename=a.webm&mimeType=video/webm", "application/octet-stream", bytes.NewReader(file))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
	}
	checkChunks(t, <-got, file, "video/webm")
	if !<-spoolGone {
		t.Fatal("the spool file stayed until the module result")
	}
}

func TestChunkedUploadJSON(t *testing.T) {
	pending, conn, handler, _ := chunkedRig(t, "chunk-json", ws.FeatureUploadChunk, 40)
	file := patternBytes(20 << 20)
	// The \/ escape is legal JSON for /, and a JSON encoder can write it.
	b64 := strings.ReplaceAll(base64.StdEncoding.EncodeToString(file), "/", `\/`)
	body := `{"path":"u","filename":"a.pdf","fileData":"data:application\/pdf;base64,` + b64 + `"}`
	got := receiveChunked(t, conn, pending)
	w := doUpload(handler, "chunk-json", "", "application/json", strings.NewReader(body))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
	}
	checkChunks(t, <-got, file, "application/pdf")
}

func TestChunkedUploadOneByte(t *testing.T) {
	pending, conn, handler, _ := chunkedRig(t, "chunk-one", ws.FeatureUploadChunk, 1)
	got := receiveChunked(t, conn, pending)
	w := doUpload(handler, "chunk-one", "&path=u&filename=a.txt", "text/plain", strings.NewReader("x"))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
	}
	res := <-got
	checkChunks(t, res, []byte("x"), "text/plain")
	if res.chunks[0]["final"] != true {
		t.Fatal("the only chunk is not final")
	}
}

func TestChunkedUploadEarlyResult(t *testing.T) {
	pending, conn, handler, _ := chunkedRig(t, "chunk-early", ws.FeatureUploadChunk, 30)
	finalSeen := make(chan bool, 1)
	go func() {
		first := readJSONMessage(t, conn)
		if first == nil {
			finalSeen <- false
			return
		}
		pending.Resolve(first["requestId"].(string), http.StatusForbidden, map[string]any{"error": "no permission"})
		seen := false
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		for {
			var m map[string]any
			if err := conn.ReadJSON(&m); err != nil {
				break
			}
			if m["final"] == true {
				seen = true
			}
		}
		finalSeen <- seen
	}()
	w := doUpload(handler, "chunk-early", "&path=u&filename=a.webm", "application/octet-stream", bytes.NewReader(patternBytes(20<<20)))
	if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "no permission") {
		t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
	}
	select {
	case seen := <-finalSeen:
		if seen {
			t.Fatal("the relay sent the final chunk after the early result")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the peer did not stop reading")
	}
}

func TestChunkedUploadStall(t *testing.T) {
	oldTimeout, oldGrace := chunkWriteTimeout, chunkWriteGrace
	chunkWriteTimeout, chunkWriteGrace = 300*time.Millisecond, 5*time.Second
	t.Cleanup(func() { chunkWriteTimeout, chunkWriteGrace = oldTimeout, oldGrace })

	_, conn, handler, _ := chunkedRig(t, "chunk-stall", ws.FeatureUploadChunk, 50)
	// The peer reads nothing until the handler answers, thus the socket
	// buffers fill and a chunk write cannot end.
	w := doUpload(handler, "chunk-stall", "&path=u&filename=a.webm", "application/octet-stream", bytes.NewReader(patternBytes(40<<20)))
	if w.Code != http.StatusGatewayTimeout || !strings.Contains(w.Body.String(), "Upload to Foundry stalled.") {
		t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
	}
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("no upload-file-abort before the read failed: %v", err)
		}
		if bytes.Contains(data[:min(len(data), 200)], []byte(`"type":"upload-file-abort"`)) {
			return
		}
	}
}

func TestChunkedUploadDisconnect(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	_, conn, handler, mgr := chunkedRig(t, "chunk-gone", ws.FeatureUploadChunk, 30)
	go func() {
		readJSONMessage(t, conn)
		readJSONMessage(t, conn)
		mgr.GetClient("chunk-gone").Disconnect()
	}()
	w := doUpload(handler, "chunk-gone", "&path=u&filename=a.webm", "application/octet-stream", bytes.NewReader(patternBytes(20<<20)))
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "Foundry disconnected during the upload.") {
		t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
	}
	entries, err := os.ReadDir(tmp)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("the spool file stayed: %v", entries)
	}
}

func TestChunkedUploadPerClientLimit(t *testing.T) {
	pending, conn, handler, mgr := chunkedRig(t, "chunk-limit", ws.FeatureUploadChunk, 1)
	// The peer resolves each upload at once.
	go func() {
		for {
			var m map[string]any
			if err := conn.ReadJSON(&m); err != nil {
				return
			}
			if m["type"] == "upload-file" {
				pending.Resolve(m["uploadId"].(string), http.StatusOK, map[string]any{"ok": true})
			}
		}
	}()
	upload := func() *httptest.ResponseRecorder {
		return doUpload(handler, "chunk-limit", "&path=u&filename=a.txt", "text/plain", strings.NewReader("x"))
	}

	// One world has one account, and the cap for each account is not larger
	// than the cap for each world. Thus the uploads of the handler cannot fill
	// the world, and the test takes the world slots directly.
	client := mgr.GetClient("chunk-limit")
	for i := 0; i < ws.MaxChunkedUploadsPerClient; i++ {
		if !client.StartChunkedUpload() {
			t.Fatalf("world slot %d was not free", i)
		}
	}
	w := upload()
	if w.Code != http.StatusServiceUnavailable || w.Header().Get("Retry-After") != "30" ||
		!strings.Contains(w.Body.String(), "Too many uploads to this world. Try again later.") {
		t.Fatalf("status = %d, Retry-After = %q (body=%s)", w.Code, w.Header().Get("Retry-After"), w.Body.String())
	}
	for i := 0; i < ws.MaxChunkedUploadsPerClient; i++ {
		client.EndChunkedUpload()
	}

	// An upload that ends gives its world slot back.
	if w := upload(); w.Code != http.StatusOK {
		t.Fatalf("upload status = %d (body=%s)", w.Code, w.Body.String())
	}
	for i := 0; i < ws.MaxChunkedUploadsPerClient; i++ {
		if !client.StartChunkedUpload() {
			t.Fatal("a slot stayed taken after the upload ended")
		}
	}
	for i := 0; i < ws.MaxChunkedUploadsPerClient; i++ {
		client.EndChunkedUpload()
	}
}

func TestOldModuleUpload(t *testing.T) {
	t.Run("over 250 MB", func(t *testing.T) {
		_, _, handler, _ := chunkedRig(t, "old-big", "", 300)
		w := doUpload(handler, "old-big", "&path=u&filename=a.webm", "application/octet-stream", &patternReader{n: 251 << 20})
		if w.Code != http.StatusRequestEntityTooLarge || !strings.Contains(w.Body.String(), oldModuleUploadError) {
			t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
		}
	})
	t.Run("20 MB is one message", func(t *testing.T) {
		pending, conn, handler, _ := chunkedRig(t, "old-small", "unknown-feature", 30)
		file := patternBytes(20 << 20)
		got := make(chan map[string]any, 1)
		go func() {
			m := readJSONMessage(t, conn)
			if m != nil {
				pending.Resolve(m["requestId"].(string), http.StatusOK, map[string]any{"ok": true})
			}
			got <- m
		}()
		w := doUpload(handler, "old-small", "&path=u&filename=a.webm", "video/webm", bytes.NewReader(file))
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
		}
		m := <-got
		if _, chunked := m["transfer"]; chunked {
			t.Fatal("the relay used chunks without the feature")
		}
		if m["fileData"] != "data:video/webm;base64,"+base64.StdEncoding.EncodeToString(file) {
			t.Fatal("fileData differs from the file")
		}
	})
}

func TestChunkedUploadBadBase64(t *testing.T) {
	_, _, handler, _ := chunkedRig(t, "chunk-bad", ws.FeatureUploadChunk, 1)
	for name, c := range map[string]struct{ fileData, want string }{
		"bad character":     {"data:text/plain;base64,QU*D", badUploadBase64Error},
		"bad length":        {"data:text/plain;base64,QUJDQ", badUploadBase64Error},
		"bad padded length": {"data:text/plain;base64,QUJ==", badUploadBase64Error},
		"inner padding":     {"data:text/plain;base64,QQ==QUJD", badUploadBase64Error},
		"escape not ASCII":  {`data:text/plain;base64,QU\u00e9D`, badUploadBase64Error},
		"no data prefix":    {"QUJD", notDataURLError},
		"text data URL":     {"data:text/plain,hello world!", badUploadBase64Error},
	} {
		t.Run(name, func(t *testing.T) {
			body := `{"path":"u","filename":"a.txt","fileData":"` + c.fileData + `"}`
			w := doUpload(handler, "chunk-bad", "", "application/json", strings.NewReader(body))
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), c.want) {
				t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
			}
		})
	}
}

// A browser decodes a data URL with the forgiving base64 rules, thus a module
// that gets the file in one message accepts these forms. The chunked transfer
// must accept them too.
func TestChunkedUploadForgivingBase64(t *testing.T) {
	file := patternBytes(100001) // not a multiple of 3, thus the base64 has padding
	std := base64.StdEncoding.EncodeToString(file)
	wrap := func(s, lineBreak string) string {
		var b strings.Builder
		for len(s) > 76 {
			b.WriteString(s[:76] + lineBreak)
			s = s[76:]
		}
		return b.String() + s + lineBreak
	}
	for name, fileData := range map[string]string{
		"lines of 76 characters": wrap(std, `\n`),
		"CRLF line breaks":       wrap(std, `\r\n`),
		"no padding":             strings.TrimRight(std, "="),
		"spaces and tabs":        std[:40] + ` \t ` + std[40:],
		"unicode escapes":        strings.NewReplacer("+", `\u002B`, "/", `\u002f`).Replace(std),
	} {
		t.Run(name, func(t *testing.T) {
			pending, conn, handler, _ := chunkedRig(t, "chunk-forgiving", ws.FeatureUploadChunk, 1)
			got := receiveChunked(t, conn, pending)
			body := `{"path":"u","filename":"a.bin","fileData":"data:image\/svg\u002Bxml;base64,` + fileData + `"}`
			w := doUpload(handler, "chunk-forgiving", "", "application/json", strings.NewReader(body))
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
			}
			checkChunks(t, <-got, file, "image/svg+xml")
		})
	}
}

// TestChunkedUploadDataURLWithNoBase64Marker: release 3.4.1 sent fileData to
// the module, which decoded the text after the first comma as base64 and did
// not look for ";base64". A caller that leaves the marker out keeps its upload.
func TestChunkedUploadDataURLWithNoBase64Marker(t *testing.T) {
	file := patternBytes(100001)
	std := base64.StdEncoding.EncodeToString(file)
	for header, wantMIME := range map[string]string{
		"data:image/png":            "image/png",
		"data:image/png;name=a.png": "image/png",
		"data:":                     "application/octet-stream",
	} {
		t.Run(header, func(t *testing.T) {
			pending, conn, handler, _ := chunkedRig(t, "chunk-nomarker", ws.FeatureUploadChunk, 1)
			got := receiveChunked(t, conn, pending)
			body := `{"path":"u","filename":"a.bin","fileData":"` + header + `,` + std + `"}`
			w := doUpload(handler, "chunk-nomarker", "", "application/json", strings.NewReader(body))
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
			}
			checkChunks(t, <-got, file, wantMIME)
		})
	}
}

// The module refuses a size of 0 with a text about the size field of the
// transfer. The relay must answer first, and must send nothing to the world.
func TestChunkedUploadEmptyFile(t *testing.T) {
	_, conn, handler, mgr := chunkedRig(t, "chunk-empty", ws.FeatureUploadChunk, 1)
	cases := []struct {
		name, query, contentType, body string
	}{
		{"binary", "&path=u&filename=a.txt", "text/plain", ""},
		{"json", "", "application/json", `{"path":"u","filename":"a.txt","fileData":"data:text/plain;base64,"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := doUpload(handler, "chunk-empty", c.query, c.contentType, strings.NewReader(c.body))
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), emptyUploadError) {
				t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
			}
		})
	}
	// A message to the world would be the next one that it reads.
	mgr.GetClient("chunk-empty").Send(map[string]any{"type": "marker"})
	if m := readJSONMessage(t, conn); m["type"] != "marker" {
		t.Fatalf("the relay sent %v to the world for an empty file", m)
	}
}

// A module with no chunked transfer gets the file in one message. When its
// world disconnects after that message, no answer can come. The handler must
// end then, and not hold its slots and the spool file until the timeout.
func TestOldModuleUploadDisconnect(t *testing.T) {
	_, conn, handler, mgr := chunkedRig(t, "old-gone", "", 30)
	go func() {
		readJSONMessage(t, conn)
		mgr.GetClient("old-gone").Disconnect()
	}()
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		done <- doUpload(handler, "old-gone", "&path=u&filename=a.webm", "video/webm", bytes.NewReader(patternBytes(1<<20)))
	}()
	select {
	case w := <-done:
		if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), uploadDisconnected) {
			t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the upload still waits after the world disconnected")
	}
}

var finalChunkPattern = regexp.MustCompile(`"final":true,.*"uploadId":"([^"]+)"`)

// TestChunkedUploadMemory: a 100 MB upload allocates about two chunks (the
// raw and the base64 buffer, 14 MiB), not memory in proportion to the file.
func TestChunkedUploadMemory(t *testing.T) {
	const fileSize = 100 << 20
	pending, conn, handler, _ := chunkedRig(t, "chunk-mem", ws.FeatureUploadChunk, 110)
	received := make(chan int64, 1)
	go func() {
		var total int64
		for {
			_, rd, err := conn.NextReader()
			if err != nil {
				received <- -1
				return
			}
			tail := &tailWriter{max: 512}
			n, _ := io.Copy(tail, rd)
			total += n
			if m := finalChunkPattern.FindSubmatch(tail.buf); m != nil {
				pending.Resolve(string(m[1]), http.StatusOK, map[string]any{"ok": true})
				received <- total
				return
			}
		}
	}()

	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	w := doUpload(handler, "chunk-mem", "&path=u&filename=a.webm", "application/octet-stream", &patternReader{n: fileSize})
	runtime.ReadMemStats(&after)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
	}
	if n := <-received; n < int64(base64.StdEncoding.EncodedLen(fileSize)) {
		t.Fatalf("peer got %d bytes, want more than %d", n, base64.StdEncoding.EncodedLen(fileSize))
	}
	alloc := after.TotalAlloc - before.TotalAlloc
	t.Logf("the upload allocated %d KB", alloc>>10)
	if alloc > 20<<20 {
		t.Fatalf("the upload allocated %d MB, want at most 20 MB", alloc>>20)
	}
}

// TestChunkMessagesAreNotTunnelActions: the chunk and abort messages are
// relay-internal, thus /batch refuses them as unknown actions.
func TestChunkMessagesAreNotTunnelActions(t *testing.T) {
	sk := &helpers.ScopedKeyInfo{Scopes: []string{"file:write"}}
	for _, action := range []string{"upload-file-chunk", "upload-file-abort"} {
		err := validateTunnelAction(action, sk)
		if err == nil || !strings.Contains(err.Error(), "unknown action type") {
			t.Fatalf("%s: err = %v, want unknown action type", action, err)
		}
	}
}

func TestClientsMaxUploadSize(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	dialWorld(t, rig, "size-new", ws.FeatureUploadChunk)
	dialWorld(t, rig, "size-old", "")

	handler := clientsHandler(mgr, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 500}, nil)
	w := httptest.NewRecorder()
	handler(w, withReqCtx(httptest.NewRequest(http.MethodGet, "/clients", nil), scopedTestCtx(worldTestKey)))
	var body struct {
		Clients []struct {
			ClientID        string `json:"clientId"`
			MaxUploadSizeMB int    `json:"maxUploadSizeMB"`
		} `json:"clients"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("bad JSON: %v (%s)", err, w.Body.String())
	}
	want := map[string]int{"size-new": 500, "size-old": 250}
	if len(body.Clients) != len(want) {
		t.Fatalf("clients = %+v", body.Clients)
	}
	for _, c := range body.Clients {
		if c.MaxUploadSizeMB != want[c.ClientID] {
			t.Fatalf("%s: maxUploadSizeMB = %d, want %d", c.ClientID, c.MaxUploadSizeMB, want[c.ClientID])
		}
	}
}

// With no upload limit, GET /clients gives a value that a client can compare
// with a file size. A 0 would read as "no file is permitted".
func TestClientsMaxUploadSizeWithNoLimit(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	dialWorld(t, rig, "size-new", ws.FeatureUploadChunk)
	dialWorld(t, rig, "size-old", "")

	handler := clientsHandler(mgr, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 0}, nil)
	w := httptest.NewRecorder()
	handler(w, withReqCtx(httptest.NewRequest(http.MethodGet, "/clients", nil), scopedTestCtx(worldTestKey)))
	var body struct {
		Clients []struct {
			ClientID        string `json:"clientId"`
			MaxUploadSizeMB int    `json:"maxUploadSizeMB"`
		} `json:"clients"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("bad JSON: %v (%s)", err, w.Body.String())
	}
	want := map[string]int{"size-new": config.NoUploadLimitMB, "size-old": 250}
	if len(body.Clients) != len(want) {
		t.Fatalf("clients = %+v", body.Clients)
	}
	for _, c := range body.Clients {
		if c.MaxUploadSizeMB != want[c.ClientID] {
			t.Fatalf("%s: maxUploadSizeMB = %d, want %d", c.ClientID, c.MaxUploadSizeMB, want[c.ClientID])
		}
	}
}

// TestClientsMaxUploadSizeOnPeerInstance: GET /clients on one instance gives
// the full limit for a world with upload-chunk-v1 that is connected to
// another instance. It needs a real Redis:
//
//	REDIS_TEST_URL=redis://127.0.0.1:6379/15 go test ./internal/handler/ -run ClientsMaxUploadSizeOnPeerInstance
func TestClientsMaxUploadSizeOnPeerInstance(t *testing.T) {
	url := os.Getenv("REDIS_TEST_URL")
	if url == "" {
		t.Skip("set REDIS_TEST_URL to run the cross-instance check")
	}
	rc, err := config.NewRedisClient(&config.Config{RedisURL: url})
	if err != nil {
		t.Fatalf("redis: %v", err)
	}
	t.Cleanup(func() { rc.Close() })

	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	peer := ws.NewClientManager(rc, "peer-instance")
	rig := newWSRig(t, peer)
	ids := map[string]string{"peer-size-new": ws.FeatureUploadChunk, "peer-size-old": ""}
	for id, features := range ids {
		dialWorld(t, rig, id, features)
		t.Cleanup(func() { peer.RemoveClient(id) })
		if err := db.KnownClientStore().Upsert(context.Background(), &model.KnownClient{UserID: user.ID, ClientID: id}); err != nil {
			t.Fatalf("create known client: %v", err)
		}
	}

	// An old key can have fewer than 8 characters. The world must still
	// register in Redis.
	rig.connect(t, "peer-short-key", "short1")
	t.Cleanup(func() { peer.RemoveClient("peer-short-key") })

	local := ws.NewClientManager(rc, "local-instance")
	handler := clientsHandler(local, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 500}, db)
	list := func() map[string][2]any {
		rc := scopedTestCtx(worldTestKey)
		rc.User = user
		w := httptest.NewRecorder()
		handler(w, withReqCtx(httptest.NewRequest(http.MethodGet, "/clients", nil), rc))
		var body struct {
			Clients []struct {
				ClientID        string `json:"clientId"`
				IsOnline        bool   `json:"isOnline"`
				MaxUploadSizeMB int    `json:"maxUploadSizeMB"`
			} `json:"clients"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("bad JSON: %v (%s)", err, w.Body.String())
		}
		got := make(map[string][2]any, len(body.Clients))
		for _, c := range body.Clients {
			got[c.ClientID] = [2]any{c.IsOnline, c.MaxUploadSizeMB}
		}
		return got
	}

	got := list()
	if got["peer-size-new"] != [2]any{true, 500} || got["peer-size-old"] != [2]any{true, 250} {
		t.Fatalf("clients = %v", got)
	}

	// The pong handler must keep the features key alive as long as the
	// instance key, or a long session falls back to the old limit.
	ctx := context.Background()
	featuresKey := "client:peer-size-new:features"
	if err := rc.SafeExpire(ctx, featuresKey, 5*time.Second); err != nil {
		t.Fatalf("expire: %v", err)
	}
	peer.UpdateClientLastSeen("peer-size-new")
	if ttl := rc.Client().TTL(ctx, featuresKey).Val(); ttl < time.Hour {
		t.Fatalf("features key TTL after pong = %v, want it renewed", ttl)
	}

	peer.RemoveClient("peer-size-new")
	if got := list(); got["peer-size-new"] != [2]any{false, 250} {
		t.Fatalf("after disconnect: clients = %v", got)
	}
}
