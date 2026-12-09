package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// surfaceCall sends one request through a route of CreateAPIRoute. It gives
// the message that the world got, or nil when the relay refused the request
// first, and the HTTP response.
func surfaceCall(t *testing.T, cfg helpers.APIRouteConfig, rc *helpers.RequestContext, method, target, body string) (map[string]any, *httptest.ResponseRecorder) {
	t.Helper()
	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "world1", "master1")
	pending := ws.NewPendingRequests()
	route := helpers.CreateAPIRoute(mgr, pending, cfg)

	r := withReqCtx(httptest.NewRequest(method, target, strings.NewReader(body)), rc)
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		route(w, r)
	}()

	var msg map[string]any
	select {
	case msg = <-world.msgs:
		requestID, _ := msg["requestId"].(string)
		pending.Resolve(requestID, http.StatusOK, map[string]any{"ok": true})
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("the route sent no message and gave no response")
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("the route did not return")
	}
	return msg, w
}

func errorOf(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("the response is not JSON: %q", w.Body.String())
	}
	text, _ := body["error"].(string)
	return text
}

func TestFieldPathsError(t *testing.T) {
	long := strings.Repeat("a", maxFieldPathLen+1)
	fifty := strings.TrimSuffix(strings.Repeat("a.b,", maxFieldPaths), ",")
	cases := []struct {
		name  string
		value any
		want  string
	}{
		{"absent", nil, ""},
		{"one path", "name", ""},
		{"dot paths", "name,system.attributes.hp, items.name", ""},
		{"50 paths", fifty, ""},
		{"empty paths do not count", fifty + ",,, ,", ""},
		{"51 paths", fifty + ",name", "'fields' can hold 50 paths at most"},
		{"200 characters", strings.Repeat("a", maxFieldPathLen), ""},
		{"201 characters", "name," + long, "A path in 'fields' can hold 200 characters at most"},
		{"200 characters of 4 bytes each", strings.Repeat("\U0001F600", maxFieldPathLen), ""},
		{"201 characters of 4 bytes each", strings.Repeat("\U0001F600", maxFieldPathLen+1), "A path in 'fields' can hold 200 characters at most"},
		// GET /get reads fields from the query only, thus an array cannot get to this function.
		{"array", []any{"name"}, "'fields' must be a comma list of paths or an array of strings"},
		{"number", 5.0, "'fields' must be a comma list of paths or an array of strings"},
		{"object", map[string]any{"name": true}, "'fields' must be a comma list of paths or an array of strings"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := fieldPathsError(c.value); got != c.want {
				t.Errorf("fieldPathsError = %q, want %q", got, c.want)
			}
		})
	}
}

func TestFolderPathError(t *testing.T) {
	cases := []struct {
		name string
		path string
		want string
	}{
		{"one name", "Campaign", ""},
		{"three names", "Campaign/NPCs/Town", ""},
		{"255 characters", "a/" + strings.Repeat("b", maxFolderNameLen), ""},
		{"256 characters", "a/" + strings.Repeat("b", maxFolderNameLen+1), "A folder name in 'path' can hold 255 characters at most"},
		{"empty name in the middle", "a//b", "'path' has an empty folder name. Put one '/' between two names, and none at the start or the end"},
		{"slash at the start", "/a", "'path' has an empty folder name. Put one '/' between two names, and none at the start or the end"},
		{"slash at the end", "a/", "'path' has an empty folder name. Put one '/' between two names, and none at the start or the end"},
		{"name of spaces only", "a/ /b", "'path' has an empty folder name. Put one '/' between two names, and none at the start or the end"},
		{"name of a tab and a space", "a/\t ", "'path' has an empty folder name. Put one '/' between two names, and none at the start or the end"},
		{"path of spaces only", "   ", "'path' has an empty folder name. Put one '/' between two names, and none at the start or the end"},
		{"spaces around a name", " a / b ", ""},
		{"255 characters of 4 bytes each", strings.Repeat("\U0001F600", maxFolderNameLen), ""},
		{"256 characters of 4 bytes each", strings.Repeat("\U0001F600", maxFolderNameLen+1), "A folder name in 'path' can hold 255 characters at most"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := folderPathError(c.path); got != c.want {
				t.Errorf("folderPathError(%q) = %q, want %q", c.path, got, c.want)
			}
		})
	}
}

// GET /get sends fields to the module as the caller wrote it.
func TestEntityGetForwardsFields(t *testing.T) {
	fields := "name,system.attributes.hp, items.name"
	target := "/get?clientId=world1&uuid=Actor.abc&fields=" + url.QueryEscape(fields)
	msg, w := surfaceCall(t, entityGet(), scopedTestCtx("master1", "world1"), http.MethodGet, target, "")
	if msg == nil {
		t.Fatalf("the relay refused the request: %d %s", w.Code, w.Body.String())
	}
	if msg["type"] != "entity" {
		t.Errorf("type = %v, want entity", msg["type"])
	}
	if msg["fields"] != fields {
		t.Errorf("fields = %#v, want %q", msg["fields"], fields)
	}
	if msg["uuid"] != "Actor.abc" {
		t.Errorf("uuid = %v, want Actor.abc", msg["uuid"])
	}
}

// A request with no fields sends no fields key, thus an old caller sees no change.
func TestEntityGetWithoutFieldsSendsNoKey(t *testing.T) {
	for _, target := range []string{"/get?clientId=world1&uuid=Actor.abc", "/get?clientId=world1&uuid=Actor.abc&fields="} {
		msg, w := surfaceCall(t, entityGet(), scopedTestCtx("master1", "world1"), http.MethodGet, target, "")
		if msg == nil {
			t.Fatalf("%s: the relay refused the request: %d %s", target, w.Code, w.Body.String())
		}
		if _, ok := msg["fields"]; ok {
			t.Errorf("%s: the message has fields = %#v, want no key", target, msg["fields"])
		}
	}
}

// The limits give 400 from the relay, and the module gets no message.
func TestEntityGetRefusesFieldsOverTheLimits(t *testing.T) {
	paths := make([]string, maxFieldPaths+1)
	for i := range paths {
		paths[i] = "name"
	}
	cases := []struct {
		name   string
		fields string
		want   string
	}{
		{"51 paths", strings.Join(paths, ","), "'fields' can hold 50 paths at most"},
		{"a path of 201 characters", strings.Repeat("x", maxFieldPathLen+1), "A path in 'fields' can hold 200 characters at most"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			target := "/get?clientId=world1&uuid=Actor.abc&fields=" + url.QueryEscape(c.fields)
			msg, w := surfaceCall(t, entityGet(), scopedTestCtx("master1", "world1"), http.MethodGet, target, "")
			if msg != nil {
				t.Fatalf("the module got a message: %v", msg)
			}
			if w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", w.Code)
			}
			if got := errorOf(t, w); got != c.want {
				t.Errorf("error = %q, want %q", got, c.want)
			}
		})
	}
}

// A key that is limited to a Foundry user keeps its user with fields. The
// userId of the query cannot replace it.
func TestEntityGetWithFieldsKeepsTheBoundUser(t *testing.T) {
	rc := scopedTestCtx("master1", "world1")
	rc.ScopedKey.ScopedUserID = "player1"
	target := "/get?clientId=world1&uuid=Actor.abc&fields=ownership&userId=gm1"
	msg, w := surfaceCall(t, entityGet(), rc, http.MethodGet, target, "")
	if msg == nil {
		t.Fatalf("the relay refused the request: %d %s", w.Code, w.Body.String())
	}
	if msg["userId"] != "player1" {
		t.Errorf("userId = %v, want player1", msg["userId"])
	}
	if msg["fields"] != "ownership" {
		t.Errorf("fields = %v, want ownership", msg["fields"])
	}
}

// GET /search sends each player filter as a boolean.
func TestSearchForwardsThePlayerFilters(t *testing.T) {
	target := "/search?clientId=world1&filter=Actor&hasPlayerOwner=true&ownerActive=false&assignedCharacter=TRUE"
	msg, w := surfaceCall(t, searchGet(), scopedTestCtx("master1", "world1"), http.MethodGet, target, "")
	if msg == nil {
		t.Fatalf("the relay refused the request: %d %s", w.Code, w.Body.String())
	}
	if msg["type"] != "search" {
		t.Errorf("type = %v, want search", msg["type"])
	}
	want := map[string]bool{"hasPlayerOwner": true, "ownerActive": false, "assignedCharacter": true}
	for name, value := range want {
		if got, ok := msg[name].(bool); !ok || got != value {
			t.Errorf("%s = %#v, want the boolean %v", name, msg[name], value)
		}
	}
}

func TestSearchWithoutThePlayerFiltersSendsNoKey(t *testing.T) {
	msg, w := surfaceCall(t, searchGet(), scopedTestCtx("master1", "world1"), http.MethodGet, "/search?clientId=world1&query=a", "")
	if msg == nil {
		t.Fatalf("the relay refused the request: %d %s", w.Code, w.Body.String())
	}
	for _, name := range []string{"hasPlayerOwner", "ownerActive", "assignedCharacter"} {
		if _, ok := msg[name]; ok {
			t.Errorf("the message has %s = %#v, want no key", name, msg[name])
		}
	}
}

func TestSearchRefusesAFilterThatIsNotABoolean(t *testing.T) {
	for _, name := range []string{"hasPlayerOwner", "ownerActive", "assignedCharacter"} {
		t.Run(name, func(t *testing.T) {
			target := "/search?clientId=world1&query=a&" + name + "=yes"
			msg, w := surfaceCall(t, searchGet(), scopedTestCtx("master1", "world1"), http.MethodGet, target, "")
			if msg != nil {
				t.Fatalf("the module got a message: %v", msg)
			}
			if w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", w.Code)
			}
			if got, want := errorOf(t, w), "'"+name+"' must be a valid boolean"; got != want {
				t.Errorf("error = %q, want %q", got, want)
			}
		})
	}
}

// POST /create-folder sends path as it is, and no name.
func TestCreateFolderForwardsPath(t *testing.T) {
	cases := []struct {
		name   string
		target string
		body   string
	}{
		{"path in the body", "/create-folder?clientId=world1", `{"folderType":"Actor","path":"Campaign/NPCs/Town","parentFolderId":"parent1"}`},
		{"path in the query", "/create-folder?clientId=world1&folderType=Actor&parentFolderId=parent1&path=" + url.QueryEscape("Campaign/NPCs/Town"), ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			msg, w := surfaceCall(t, createFolderRoute(), scopedTestCtx("master1", "world1"), http.MethodPost, c.target, c.body)
			if msg == nil {
				t.Fatalf("the relay refused the request: %d %s", w.Code, w.Body.String())
			}
			if msg["type"] != "create-folder" {
				t.Errorf("type = %v, want create-folder", msg["type"])
			}
			if msg["path"] != "Campaign/NPCs/Town" {
				t.Errorf("path = %#v, want Campaign/NPCs/Town", msg["path"])
			}
			if msg["folderType"] != "Actor" || msg["parentFolderId"] != "parent1" {
				t.Errorf("folderType = %v, parentFolderId = %v", msg["folderType"], msg["parentFolderId"])
			}
			if _, ok := msg["name"]; ok {
				t.Errorf("the message has name = %#v, want no key", msg["name"])
			}
		})
	}
}

// The relay does not change path. The module removes the outer spaces of a name.
func TestCreateFolderForwardsPathWithItsSpaces(t *testing.T) {
	msg, w := surfaceCall(t, createFolderRoute(), scopedTestCtx("master1", "world1"), http.MethodPost,
		"/create-folder?clientId=world1", `{"folderType":"Actor","path":" Campaign / NPCs "}`)
	if msg == nil {
		t.Fatalf("the relay refused the request: %d %s", w.Code, w.Body.String())
	}
	if msg["path"] != " Campaign / NPCs " {
		t.Errorf("path = %#v, want the path with its spaces", msg["path"])
	}
}

// A request with name only is the 3.4.1 request, and it goes out as before.
func TestCreateFolderWithNameSendsNoPath(t *testing.T) {
	msg, w := surfaceCall(t, createFolderRoute(), scopedTestCtx("master1", "world1"), http.MethodPost,
		"/create-folder?clientId=world1&name=A%2FB&folderType=Scene", "")
	if msg == nil {
		t.Fatalf("the relay refused the request: %d %s", w.Code, w.Body.String())
	}
	if msg["name"] != "A/B" || msg["folderType"] != "Scene" {
		t.Errorf("name = %v, folderType = %v", msg["name"], msg["folderType"])
	}
	if _, ok := msg["path"]; ok {
		t.Errorf("the message has path = %#v, want no key", msg["path"])
	}
}

func TestCreateFolderRefusesABadRequest(t *testing.T) {
	longName := strings.Repeat("n", maxFolderNameLen+1)
	cases := []struct {
		name string
		body string
		want string
	}{
		{"name and path", `{"folderType":"Actor","name":"a","path":"a/b"}`, "Give 'name' or 'path', not the two"},
		{"no name and no path", `{"folderType":"Actor"}`, "'name' or 'path' is required"},
		{"no folderType", `{"path":"a/b"}`, "'folderType' is required"},
		{"path is not a string", `{"folderType":"Actor","path":["a","b"]}`, "'path' must be a string"},
		{"empty folder name", `{"folderType":"Actor","path":"a//b"}`, "'path' has an empty folder name. Put one '/' between two names, and none at the start or the end"},
		{"folder name of spaces only", `{"folderType":"Actor","path":"a/ /b"}`, "'path' has an empty folder name. Put one '/' between two names, and none at the start or the end"},
		{"long folder name", `{"folderType":"Actor","path":"a/` + longName + `"}`, "A folder name in 'path' can hold 255 characters at most"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			msg, w := surfaceCall(t, createFolderRoute(), scopedTestCtx("master1", "world1"), http.MethodPost, "/create-folder?clientId=world1", c.body)
			if msg != nil {
				t.Fatalf("the module got a message: %v", msg)
			}
			if w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", w.Code)
			}
			if got := errorOf(t, w); got != c.want {
				t.Errorf("error = %q, want %q", got, c.want)
			}
		})
	}
}

// POST /create sends data as it is, thus the folder field inside data gets to
// the module. The folder parameter goes out beside it.
func TestEntityCreateKeepsTheFolderInsideData(t *testing.T) {
	body := `{"entityType":"Actor","folder":"topFolder","data":{"name":"A","type":"npc","folder":"dataFolder"}}`
	msg, w := surfaceCall(t, entityCreate(), scopedTestCtx("master1", "world1"), http.MethodPost, "/create?clientId=world1", body)
	if msg == nil {
		t.Fatalf("the relay refused the request: %d %s", w.Code, w.Body.String())
	}
	if msg["folder"] != "topFolder" {
		t.Errorf("folder = %v, want topFolder", msg["folder"])
	}
	data, _ := msg["data"].(map[string]any)
	if data["folder"] != "dataFolder" {
		t.Errorf("data.folder = %v, want dataFolder", data["folder"])
	}

	body = `{"entityType":"Actor","data":{"name":"A","type":"npc","folder":"dataFolder"}}`
	msg, w = surfaceCall(t, entityCreate(), scopedTestCtx("master1", "world1"), http.MethodPost, "/create?clientId=world1", body)
	if msg == nil {
		t.Fatalf("the relay refused the request: %d %s", w.Code, w.Body.String())
	}
	if _, ok := msg["folder"]; ok {
		t.Errorf("the message has folder = %#v, want no key", msg["folder"])
	}
	data, _ = msg["data"].(map[string]any)
	if data["folder"] != "dataFolder" {
		t.Errorf("data.folder = %v, want dataFolder", data["folder"])
	}
}
