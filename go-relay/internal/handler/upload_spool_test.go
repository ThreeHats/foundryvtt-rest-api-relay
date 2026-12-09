package handler

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/gorilla/websocket"
)

func TestFindTopLevelString(t *testing.T) {
	cases := []struct {
		name      string
		body      string
		wantFound bool
		want      string // the raw string content between the quotes
		wantErr   bool
	}{
		{name: "first", body: `{"fileData":"data:x;base64,QQ==","path":"a"}`, wantFound: true, want: "data:x;base64,QQ=="},
		{name: "last", body: `{"path":"a","filename":"b","fileData":"QUJD"}`, wantFound: true, want: "QUJD"},
		{name: "middle", body: `{ "path" : "a" , "fileData" : "QUJD" , "overwrite" : true }`, wantFound: true, want: "QUJD"},
		{name: "escapes", body: `{"fileData":"a\"b\\c\/dé\n","x":1}`, wantFound: true, want: `a\"b\\c\/dé\n`},
		{name: "escaped key", body: `{"file\u0044ata":"QUJD"}`, wantFound: true, want: "QUJD"},
		{name: "escaped key of a different name", body: `{"file\u0045ata":"QUJD"}`},
		{name: "utf8", body: `{"fileData":"hé héllo 日本 🎲"}`, wantFound: true, want: `hé héllo 日本 🎲`},
		{name: "nested key is not top level", body: `{"meta":{"fileData":"inner","list":[{"fileData":"x"}]},"path":"a"}`},
		{name: "nested then top level", body: `{"meta":{"fileData":"inner"},"fileData":"outer"}`, wantFound: true, want: "outer"},
		{name: "string with braces before", body: `{"note":"},{\"fileData\":\"fake\"","fileData":"real"}`, wantFound: true, want: "real"},
		{name: "last duplicate wins", body: `{"fileData":"one","fileData":"two"}`, wantFound: true, want: "two"},
		{name: "later non-string wins", body: `{"fileData":"one","fileData":5}`},
		{name: "missing", body: `{"path":"a","filename":"b"}`},
		{name: "empty object", body: `{}`},
		{name: "non-string value", body: `{"fileData":null}`},
		{name: "truncated string", body: `{"path":"a","fileData":"QUJ`, wantErr: true},
		{name: "truncated after string", body: `{"fileData":"QUJD"`, wantErr: true},
		{name: "raw control character", body: "{\"fileData\":\"a\nb\"}", wantErr: true},
		{name: "bad escape", body: `{"fileData":"a\qb"}`, wantErr: true},
		{name: "short unicode escape", body: `{"fileData":"\u00g0"}`, wantErr: true},
		{name: "invalid utf8", body: "{\"fileData\":\"a\xff\"}", wantErr: true},
		{name: "truncated utf8", body: "{\"fileData\":\"a\xe6\x97\"}", wantErr: true},
		{name: "not an object", body: `["fileData","x"]`, wantErr: true},
		{name: "missing colon", body: `{"fileData" "x"}`, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			span, found, err := findTopLevelString(strings.NewReader(c.body), "fileData")
			if c.wantErr {
				if err == nil {
					t.Fatalf("err = nil, want an error (found=%v)", found)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if found != c.wantFound {
				t.Fatalf("found = %v, want %v", found, c.wantFound)
			}
			if !found {
				return
			}
			if c.body[span.start] != '"' || c.body[span.end-1] != '"' {
				t.Fatalf("span %d..%d does not hold a string: %q", span.start, span.end, c.body[span.start:span.end])
			}
			if got := c.body[span.start+1 : span.end-1]; got != c.want {
				t.Fatalf("value = %q, want %q", got, c.want)
			}
		})
	}
}

func TestFindTopLevelStringDeepNesting(t *testing.T) {
	const depth = 1 << 20
	body := `{"a":` + strings.Repeat("[", depth) + strings.Repeat("]", depth) + `,"fileData":"QQ=="}`
	_, found, err := findTopLevelString(strings.NewReader(body), "fileData")
	if err != nil || !found {
		t.Fatalf("found = %v, err = %v", found, err)
	}
}

func TestParseUploadJSON(t *testing.T) {
	body := `{"path":"up","fileData":"QUJD","overwrite":true,"filename":"f.txt"}`
	fields, span, found, err := parseUploadJSON(strings.NewReader(body), int64(len(body)), "fileData", 1<<20)
	if err != nil || !found {
		t.Fatalf("found = %v, err = %v", found, err)
	}
	if fields["path"] != "up" || fields["filename"] != "f.txt" || fields["overwrite"] != true {
		t.Fatalf("fields = %v", fields)
	}
	if fields["fileData"] != "" {
		t.Fatalf("fileData was not cut out: %v", fields["fileData"])
	}
	content, _ := io.ReadAll(span.contentReader(strings.NewReader(body)))
	if string(content) != "QUJD" {
		t.Fatalf("content = %q", content)
	}

	bad := `{"path":"up","fileData":"QUJD"} trailing`
	if _, _, _, err := parseUploadJSON(strings.NewReader(bad), int64(len(bad)), "fileData", 1<<20); err == nil {
		t.Fatal("trailing data: err = nil, want invalid JSON")
	}
	if fields, _, found, err := parseUploadJSON(strings.NewReader(""), 0, "fileData", 1<<20); err != nil || found || fields != nil {
		t.Fatalf("empty body: fields=%v found=%v err=%v", fields, found, err)
	}
}

func TestStreamFrameMatchesMarshal(t *testing.T) {
	payload := map[string]any{
		"type": "upload-file", "requestId": "upload-file_1_2-ab", "path": "a<b>&c",
		"filename": "f.png", "source": "data", "mimeType": "", "overwrite": true,
		"_scopes": []string{"file:write"}, "userId": "u1",
	}
	prefix, suffix, err := streamFrame(payload, "fileData")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := payload["fileData"]; ok {
		t.Fatal("streamFrame changed the payload")
	}
	content := "data:image/png;base64,iVBORw0KGgo="
	got := append(append(append([]byte{}, prefix...), content...), suffix...)
	withData := map[string]any{"fileData": content}
	for k, v := range payload {
		withData[k] = v
	}
	want, _ := json.Marshal(withData)
	if !bytes.Equal(got, want) {
		t.Fatalf("framed message differs from json.Marshal:\n got %s\nwant %s", got, want)
	}
}

func TestBase64Reader(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 4, 3*16<<10 - 1, 3 * 16 << 10, 3*16<<10 + 1, 200001} {
		src := make([]byte, n)
		for i := range src {
			src[i] = byte(i * 7)
		}
		got, err := io.ReadAll(newBase64Reader(bytes.NewReader(src)))
		if err != nil {
			t.Fatalf("n=%d: %v", n, err)
		}
		if want := base64.StdEncoding.EncodeToString(src); string(got) != want {
			t.Fatalf("n=%d: encoding differs", n)
		}
	}
}

// connectRaw registers a fake Foundry world that reports each message as the
// raw bytes of the frame.
func (rig *wsRig) connectRaw(t *testing.T, clientID, apiKey string) <-chan []byte {
	t.Helper()
	url := "ws" + strings.TrimPrefix(rig.srv.URL, "http") + "/?id=" + clientID + "&key=" + apiKey
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	msgs := make(chan []byte, 4)
	go func() {
		defer close(msgs)
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			msgs <- data
		}
	}()
	waitRegistered(t, rig.mgr, clientID)
	return msgs
}

func waitRegistered(t *testing.T, mgr *ws.ClientManager, clientID string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for mgr.GetClient(clientID) == nil {
		if time.Now().After(deadline) {
			t.Fatalf("client %s never registered", clientID)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestUploadStreamSameBytesAsMarshal: the streamed message is byte for byte
// the message that json.Marshal makes from the same payload.
func TestUploadStreamSameBytesAsMarshal(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	msgs := rig.connectRaw(t, "upload-raw-world", "master1")
	handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 1})

	cases := []struct {
		name, contentType, query, body, wantFileData string
	}{
		{"json", "application/json", "",
			`{"path":"uploads","filename":"t.png","overwrite":true,"fileData":"data:image/png;base64,` +
				base64.StdEncoding.EncodeToString(pngBytes) + `","mimeType":"image/png"}`,
			"data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)},
		{"binary", "image/png", "&path=uploads&filename=t.png&overwrite=true", string(pngBytes),
			"data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)},
		{"json without fileData", "application/json", "", `{"path":"uploads","filename":"t.png"}`, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := make(chan []byte, 1)
			go func() {
				raw := <-msgs
				got <- raw
				var m map[string]any
				_ = json.Unmarshal(raw, &m)
				reqID, _ := m["requestId"].(string)
				pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
			}()
			r := httptest.NewRequest(http.MethodPost, "/upload?clientId=upload-raw-world"+c.query, strings.NewReader(c.body))
			r.Header.Set("Content-Type", c.contentType)
			w := httptest.NewRecorder()
			handler(w, withReqCtx(r, scopedTestCtx("master1", "upload-raw-world")))
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
			}
			raw := <-got
			var m map[string]any
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatalf("message is not JSON: %v: %s", err, raw)
			}
			if m["fileData"] != c.wantFileData {
				t.Fatalf("fileData = %v, want %v", m["fileData"], c.wantFileData)
			}
			if want, _ := json.Marshal(m); !bytes.Equal(raw, want) {
				t.Fatalf("streamed bytes differ from json.Marshal:\n got %s\nwant %s", raw, want)
			}
		})
	}
}

// patternReader gives n bytes of a fixed pattern and allocates nothing.
type patternReader struct{ n int64 }

func (p *patternReader) Read(b []byte) (int, error) {
	if p.n <= 0 {
		return 0, io.EOF
	}
	if int64(len(b)) > p.n {
		b = b[:p.n]
	}
	for i := range b {
		b[i] = byte(i)
	}
	p.n -= int64(len(b))
	return len(b), nil
}

var requestIDPattern = regexp.MustCompile(`"requestId":"([^"]+)"`)

// TestUploadStreamMemory: a 50 MB upload does not make the relay allocate
// memory in proportion to the file.
func TestUploadStreamMemory(t *testing.T) {
	const fileSize = 50 << 20
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	url := "ws" + strings.TrimPrefix(rig.srv.URL, "http") + "/?id=upload-mem-world&key=master1"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	received := make(chan int64, 1)
	go func() {
		_, rd, err := conn.NextReader()
		if err != nil {
			received <- -1
			return
		}
		tail := &tailWriter{max: 4096}
		n, _ := io.Copy(io.MultiWriter(io.Discard, tail), rd)
		if m := requestIDPattern.FindSubmatch(tail.buf); m != nil {
			pending.Resolve(string(m[1]), http.StatusOK, map[string]any{"ok": true})
		}
		received <- n
	}()
	waitRegistered(t, mgr, "upload-mem-world")
	handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 60})

	r := httptest.NewRequest(http.MethodPost, "/upload?clientId=upload-mem-world&path=uploads&filename=big.bin",
		&patternReader{n: fileSize})
	r.Header.Set("Content-Type", "application/octet-stream")
	w := httptest.NewRecorder()

	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	handler(w, withReqCtx(r, scopedTestCtx("master1", "upload-mem-world")))
	runtime.ReadMemStats(&after)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
	}
	if n := <-received; n < int64(base64.StdEncoding.EncodedLen(fileSize)) {
		t.Fatalf("peer got %d bytes, want more than %d", n, base64.StdEncoding.EncodedLen(fileSize))
	}
	alloc := after.TotalAlloc - before.TotalAlloc
	t.Logf("the upload allocated %d KB", alloc>>10)
	if alloc > 8<<20 {
		t.Fatalf("the upload allocated %d MB, want at most 8 MB", alloc>>20)
	}
}

// tailWriter keeps the last max bytes written to it.
type tailWriter struct {
	buf []byte
	max int
}

func (tw *tailWriter) Write(p []byte) (int, error) {
	tw.buf = append(tw.buf, p...)
	if len(tw.buf) > tw.max {
		tw.buf = append(tw.buf[:0], tw.buf[len(tw.buf)-tw.max:]...)
	}
	return len(p), nil
}

// keyCtx gives a request context for the scoped key id on world w.
func keyCtx(id int64) *helpers.RequestContext {
	rc := scopedTestCtx("master1", "w")
	rc.ScopedKey.ID = id
	return rc
}

// holdUpload starts an upload whose body stays open, thus it holds a slot
// until the returned writer is closed.
func holdUpload(t *testing.T, handler http.HandlerFunc, rc *helpers.RequestContext, done chan<- int) *io.PipeWriter {
	t.Helper()
	pr, pw := io.Pipe()
	go func() {
		w := httptest.NewRecorder()
		handler(w, newSlotReq(pr, rc))
		done <- w.Code
	}()
	// The write returns when the handler reads it, thus it holds a slot.
	if _, err := pw.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	return pw
}

func newSlotReq(body io.Reader, rc *helpers.RequestContext) *http.Request {
	r := httptest.NewRequest(http.MethodPost,
		"/upload?clientId="+rc.ScopedKey.ScopedClientID+"&path=uploads&filename=t.bin", body)
	r.Header.Set("Content-Type", "application/octet-stream")
	return withReqCtx(r, rc)
}

func wantUploadBusy(t *testing.T, w *httptest.ResponseRecorder, msg string) {
	t.Helper()
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (body=%s)", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Retry-After"); got != "30" {
		t.Fatalf("Retry-After = %q, want 30", got)
	}
	if !strings.Contains(w.Body.String(), msg) {
		t.Fatalf("body = %s, want %q", w.Body.String(), msg)
	}
}

// acctCtx gives the context of key id of the account that owns one world.
func acctCtx(master, world string, id int64) *helpers.RequestContext {
	rc := scopedTestCtx(master, world)
	rc.ScopedKey.ID = id
	return rc
}

// TestUploadSlots: four uploads spool at one time. The fifth gets 503 with
// Retry-After, and a slot is free again when an upload ends.
func TestUploadSlots(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	autoRespond(pending, rig.connect(t, "w", "master1"))
	autoRespond(pending, rig.connect(t, "w2", "master2"))
	autoRespond(pending, rig.connect(t, "w3", "master3"))
	handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 1})

	writers := make([]*io.PipeWriter, 0, maxSpooledUploads)
	done := make(chan int, maxSpooledUploads)
	for i := 0; i < maxSpooledUploads; i++ {
		rc := keyCtx(1)
		if i >= maxUploadsPerAccount {
			rc = acctCtx("master2", "w2", 1)
		}
		writers = append(writers, holdUpload(t, handler, rc, done))
	}

	third := acctCtx("master3", "w3", 1)
	w := httptest.NewRecorder()
	handler(w, newSlotReq(strings.NewReader("x"), third))
	wantUploadBusy(t, w, "Too many uploads in progress. Try again later.")

	for _, pw := range writers {
		pw.Close()
	}
	for range writers {
		<-done
	}
	w = httptest.NewRecorder()
	handler(w, newSlotReq(strings.NewReader("x"), third))
	if w.Code == http.StatusServiceUnavailable {
		t.Fatal("a slot stayed taken after the uploads ended")
	}
}

// TestUploadSlotsPerAccount: one account holds at most maxUploadsPerAccount
// slots, with all its keys together. Its next upload gets 503 with each of its
// keys, and a second account still gets a slot.
func TestUploadSlotsPerAccount(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	autoRespond(pending, rig.connect(t, "w", "master1"))
	autoRespond(pending, rig.connect(t, "w2", "master2"))
	handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 1})

	done := make(chan int, maxUploadsPerAccount)
	writers := make([]*io.PipeWriter, 0, maxUploadsPerAccount)
	for i := 0; i < maxUploadsPerAccount; i++ {
		writers = append(writers, holdUpload(t, handler, keyCtx(int64(1+i)), done))
	}

	for _, id := range []int64{1, 99} {
		w := httptest.NewRecorder()
		handler(w, newSlotReq(strings.NewReader("x"), keyCtx(id)))
		wantUploadBusy(t, w, "Too many uploads in progress for this account. Try again later.")
	}

	w := httptest.NewRecorder()
	handler(w, newSlotReq(strings.NewReader("x"), acctCtx("master2", "w2", 1)))
	if w.Code != http.StatusOK {
		t.Fatalf("second account: status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}

	for _, pw := range writers {
		pw.Close()
	}
	for range writers {
		<-done
	}
}

// TestUploadOfflineClientTakesNoSlot: an upload to a world that is not
// connected gets 404 before the relay reads the body.
func TestUploadOfflineClientTakesNoSlot(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 1})

	pr, pw := io.Pipe()
	defer pw.Close()
	w := httptest.NewRecorder()
	handler(w, newSlotReq(pr, keyCtx(1)))
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 (body=%s)", w.Code, w.Body.String())
	}
}

// TestUploadLargeOtherField: the fields other than fileData stay in memory,
// thus they are limited to MAX_JSON_BODY_SIZE_MB. A body under the upload limit
// with a larger field, or with a second fileData key, gets 413.
func TestUploadLargeOtherField(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	world := newWSRig(t, mgr).connect(t, "w", "master1")
	autoRespond(pending, world)
	handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 1, MaxUploadSizeMB: 4})
	pad := strings.Repeat("a", 2<<20)

	cases := map[string]string{
		"pad field":         `{"path":"uploads","filename":"t.txt","fileData":"QUJD","pad":"` + pad + `"}`,
		"repeated fileData": `{"path":"uploads","filename":"t.txt","fileData":"` + pad + `","fileData":"QUJD"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/upload?clientId=w", strings.NewReader(body))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			handler(w, withReqCtx(r, keyCtx(1)))
			if w.Code != http.StatusRequestEntityTooLarge || !strings.Contains(w.Body.String(), "Request body too large") {
				t.Fatalf("status = %d, want 413 (body=%s)", w.Code, w.Body.String())
			}
		})
	}

	if _, _, _, err := parseUploadJSON(strings.NewReader(cases["pad field"]), int64(len(cases["pad field"])), "fileData", 1<<20); err != errUploadFieldsTooLarge {
		t.Fatalf("parseUploadJSON err = %v, want errUploadFieldsTooLarge", err)
	}
}

// TestUploadWorldChangesDuringSpool: the handler looks up the world again
// after it reads the body. A world that disconnected gives 404, and a world
// that reconnected gets the upload on its new connection. A world that a
// different account reconnected gives 403, as in CreateAPIRoute, and gets no
// upload.
func TestUploadWorldChangesDuringSpool(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	rig.connect(t, "w", "master1")
	handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 1})
	drop := func() {
		old := mgr.GetClient("w")
		mgr.RemoveClient("w")
		old.Disconnect()
	}

	done := make(chan int, 1)
	pw := holdUpload(t, handler, keyCtx(1), done)
	drop()
	pw.Close()
	if code := <-done; code != http.StatusNotFound {
		t.Fatalf("disconnected: status = %d, want 404", code)
	}

	rig.connect(t, "w", "master1")
	pw = holdUpload(t, handler, keyCtx(1), done)
	drop()
	captured := autoRespond(pending, rig.connect(t, "w", "master1"))
	pw.Close()
	if code := <-done; code != http.StatusOK {
		t.Fatalf("reconnected: status = %d, want 200", code)
	}
	select {
	case m := <-captured:
		if m["type"] != "upload-file" {
			t.Fatalf("reconnected world got %v", m["type"])
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the reconnected world got no upload")
	}

	pw = holdUpload(t, handler, keyCtx(1), done)
	drop()
	other := autoRespond(pending, rig.connect(t, "w", "master2"))
	pw.Close()
	if code := <-done; code != http.StatusForbidden {
		t.Fatalf("other account: status = %d, want 403", code)
	}
	select {
	case m := <-other:
		t.Fatalf("the other account's world got %v", m["type"])
	case <-time.After(200 * time.Millisecond):
	}
}
