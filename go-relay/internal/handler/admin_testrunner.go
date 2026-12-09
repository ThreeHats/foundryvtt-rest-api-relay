package handler

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type TestRunEvent struct {
	Type      string    `json:"type"` // "stdout" | "stderr" | "error" | "complete"
	Data      string    `json:"data"`
	Timestamp time.Time `json:"timestamp"`
}

type TestRun struct {
	ID         string
	StartedAt  time.Time
	FinishedAt time.Time
	Status     string // "running" | "completed" | "failed"
	Cmd        *exec.Cmd
	cancel     context.CancelFunc

	mu     sync.RWMutex
	events []TestRunEvent
	subs   []chan TestRunEvent
}

func (r *TestRun) appendEvent(ev TestRunEvent) {
	r.mu.Lock()
	r.events = append(r.events, ev)
	for _, sub := range r.subs {
		select {
		case sub <- ev:
		default: // drop if subscriber is slow
		}
	}
	r.mu.Unlock()
}

func (r *TestRun) finalize(status string) {
	r.mu.Lock()
	r.Status = status
	r.FinishedAt = time.Now()
	for _, sub := range r.subs {
		close(sub)
	}
	r.subs = nil
	r.mu.Unlock()
}

// SnapshotAndSubscribe closes the snapshot/subscribe race, which would otherwise
// drop events appended in the gap, the complete event included.
func (r *TestRun) SnapshotAndSubscribe() ([]TestRunEvent, chan TestRunEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	events := make([]TestRunEvent, len(r.events))
	copy(events, r.events)
	ch := make(chan TestRunEvent, 2048)
	if r.Status == "running" {
		r.subs = append(r.subs, ch)
	} else {
		close(ch)
	}
	return events, ch
}

var testRunRegistry = struct {
	mu   sync.Mutex
	runs map[string]*TestRun
}{runs: make(map[string]*TestRun)}

// Only one test run or doc generation at a time.
var operationMutex sync.Mutex

// envSecretKeys never leave the relay in plaintext. GET /env sends the mask for
// them, and POST /env reads the mask back as "leave this one alone".
var envSecretKeys = map[string]bool{
	"TEST_API_KEY":        true,
	"FOUNDRY_PASSWORD":    true,
	"TEST_USER_PASSWORD":  true,
	"TEST_ADMIN_PASSWORD": true,
}

const envSecretMask = "********"

// testRunnerEnabled gates the two routes that start a process. By default an
// admin session cannot execute commands on the host.
func testRunnerEnabled() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("ADMIN_ENABLE_TEST_RUNNER")), "true")
}

var staticEnvKeys = []string{
	"TEST_BASE_URL",
	"TEST_API_KEY",
	"TEST_FOUNDRY_VERSIONS",
	"TEST_DEFAULT_WORLD",
	"USE_EXISTING_SESSION",
	"FOUNDRY_USERNAME",
	"FOUNDRY_PASSWORD",
	"TEST_USER_EMAIL",
	"TEST_USER_PASSWORD",
	"TEST_ADMIN_EMAIL",
	"TEST_ADMIN_PASSWORD",
	"TEST_SKIP_ADMIN",
	"CAPTURE_BROWSER_CONSOLE",
}

// expandedEnvKeys adds the four per-version variables for each version token in
// TEST_FOUNDRY_VERSIONS.
func expandedEnvKeys(testFoundryVersions string) []string {
	keys := make([]string, len(staticEnvKeys))
	copy(keys, staticEnvKeys)
	for _, v := range strings.Split(testFoundryVersions, ",") {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		keys = append(keys,
			"FOUNDRY_V"+v+"_URL",
			"FOUNDRY_V"+v+"_WORLD",
			"TEST_CLIENT_ID_V"+v,
			"TEST_PLAYER_USER_ID_V"+v,
		)
	}
	return keys
}

var envVersionRE = regexp.MustCompile(`^\d+$`)

var versionKeyRE = regexp.MustCompile(`^(?:FOUNDRY_V(\d+)_(?:URL|WORLD)|TEST_(?:CLIENT_ID|PLAYER_USER_ID)_V(\d+))$`)

// versionsInFile ignores TEST_FOUNDRY_VERSIONS and reports every version any key
// in the file mentions.
func versionsInFile(parsed map[string]string) []string {
	seen := map[string]bool{}
	for key := range parsed {
		m := versionKeyRE.FindStringSubmatch(key)
		if m == nil {
			continue
		}
		v := m[1]
		if v == "" {
			v = m[2]
		}
		seen[v] = true
	}
	versions := make([]string, 0, len(seen))
	for v := range seen {
		versions = append(versions, v)
	}
	sort.Strings(versions)
	return versions
}

func AdminTestRunnerRouter(db *database.DB, cfg *config.Config) chi.Router {
	r := chi.NewRouter()

	r.Post("/run", func(w http.ResponseWriter, req *http.Request) {
		if !testRunnerEnabled() {
			helpers.WriteError(w, http.StatusForbidden, "The test runner is off. Set ADMIN_ENABLE_TEST_RUNNER=true to turn it on.")
			return
		}
		if !operationMutex.TryLock() {
			helpers.WriteError(w, http.StatusConflict, "An operation is already in progress")
			return
		}

		run, err := startTestRun()
		if err != nil {
			operationMutex.Unlock()
			helpers.WriteError(w, http.StatusInternalServerError, err.Error())
			return
		}

		go func(r *TestRun) { <-waitForRunComplete(r); operationMutex.Unlock() }(run)

		auditAdmin(req, db, "tests.run", "test_run", run.ID, "full")
		helpers.WriteJSON(w, http.StatusAccepted, map[string]any{
			"runId":  run.ID,
			"status": run.Status,
		})
	})

	r.Post("/docs/run", func(w http.ResponseWriter, req *http.Request) {
		if !testRunnerEnabled() {
			helpers.WriteError(w, http.StatusForbidden, "The test runner is off. Set ADMIN_ENABLE_TEST_RUNNER=true to turn it on.")
			return
		}
		if !operationMutex.TryLock() {
			helpers.WriteError(w, http.StatusConflict, "An operation is already in progress")
			return
		}

		run, err := startDocsRun()
		if err != nil {
			operationMutex.Unlock()
			helpers.WriteError(w, http.StatusInternalServerError, err.Error())
			return
		}

		go func(r *TestRun) { <-waitForRunComplete(r); operationMutex.Unlock() }(run)

		auditAdmin(req, db, "tests.docs", "docs_run", run.ID, "full")
		helpers.WriteJSON(w, http.StatusAccepted, map[string]any{
			"runId":  run.ID,
			"status": run.Status,
		})
	})

	r.Get("/runs", func(w http.ResponseWriter, req *http.Request) {
		testRunRegistry.mu.Lock()
		defer testRunRegistry.mu.Unlock()
		out := make([]map[string]any, 0, len(testRunRegistry.runs))
		for _, run := range testRunRegistry.runs {
			out = append(out, map[string]any{
				"id":         run.ID,
				"status":     run.Status,
				"startedAt":  run.StartedAt,
				"finishedAt": run.FinishedAt,
			})
		}
		sort.Slice(out, func(i, j int) bool {
			return out[i]["startedAt"].(time.Time).After(out[j]["startedAt"].(time.Time))
		})
		helpers.WriteJSON(w, http.StatusOK, map[string]any{"runs": out})
	})

	r.Get("/run/{id}/stream", func(w http.ResponseWriter, req *http.Request) {
		id := chi.URLParam(req, "id")
		testRunRegistry.mu.Lock()
		run, ok := testRunRegistry.runs[id]
		testRunRegistry.mu.Unlock()
		if !ok {
			helpers.WriteError(w, http.StatusNotFound, "Run not found")
			return
		}

		flusher, ok := w.(http.Flusher)
		if !ok {
			helpers.WriteError(w, http.StatusInternalServerError, "Streaming not supported")
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		events, ch := run.SnapshotAndSubscribe()

		// Skip what a reconnecting EventSource already saw, per Last-Event-ID.
		startFrom := 0
		if lastID := req.Header.Get("Last-Event-ID"); lastID != "" {
			if n, err := strconv.Atoi(lastID); err == nil && n >= 0 {
				startFrom = n + 1
			}
		}
		for i := startFrom; i < len(events); i++ {
			writeSSEWithID(w, events[i], i)
		}
		flusher.Flush()

		ctx := req.Context()
		baseIdx := len(events)
		for i := 0; ; i++ {
			select {
			case ev, ok := <-ch:
				if !ok {
					return // channel closed = run finished
				}
				writeSSEWithID(w, ev, baseIdx+i)
				flusher.Flush()
			case <-ctx.Done():
				return // client disconnected
			}
		}
	})

	r.Post("/run/{id}/cancel", func(w http.ResponseWriter, req *http.Request) {
		id := chi.URLParam(req, "id")
		testRunRegistry.mu.Lock()
		run, ok := testRunRegistry.runs[id]
		testRunRegistry.mu.Unlock()
		if !ok {
			helpers.WriteError(w, http.StatusNotFound, "Run not found")
			return
		}
		if run.Status != "running" {
			helpers.WriteError(w, http.StatusConflict, "Run is not running")
			return
		}
		if run.cancel != nil {
			run.cancel()
		}
		if run.Cmd != nil && run.Cmd.Process != nil {
			_ = run.Cmd.Process.Signal(syscall.SIGTERM)
			time.AfterFunc(5*time.Second, func() {
				_ = run.Cmd.Process.Kill()
			})
		}
		auditAdmin(req, db, "tests.cancel", "test_run", id, "")
		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "Cancellation requested"})
	})

	// Covers every version the file mentions, not only those in
	// TEST_FOUNDRY_VERSIONS, so the UI can pre-populate a re-added version.
	r.Get("/env", func(w http.ResponseWriter, req *http.Request) {
		root, err := projectRoot()
		if err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, err.Error())
			return
		}
		parsed := parseDotEnv(filepath.Join(root, ".env.test"))

		keys := expandedEnvKeys(parsed["TEST_FOUNDRY_VERSIONS"])

		keySet := make(map[string]bool, len(keys))
		for _, k := range keys {
			keySet[k] = true
		}
		for _, v := range versionsInFile(parsed) {
			for _, k := range []string{
				"FOUNDRY_V" + v + "_URL",
				"FOUNDRY_V" + v + "_WORLD",
				"TEST_CLIENT_ID_V" + v,
				"TEST_PLAYER_USER_ID_V" + v,
			} {
				if !keySet[k] {
					keys = append(keys, k)
					keySet[k] = true
				}
			}
		}

		result := make(map[string]string, len(keys))
		for _, key := range keys {
			if envSecretKeys[key] && parsed[key] != "" {
				result[key] = envSecretMask
				continue
			}
			result[key] = parsed[key]
		}
		helpers.WriteJSON(w, http.StatusOK, result)
	})

	r.Post("/env", func(w http.ResponseWriter, req *http.Request) {
		var body map[string]string
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			helpers.WriteError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}
		// A version token becomes part of a key name, thus it must be a number.
		for _, v := range strings.Split(body["TEST_FOUNDRY_VERSIONS"], ",") {
			if v = strings.TrimSpace(v); v != "" && !envVersionRE.MatchString(v) {
				helpers.WriteError(w, http.StatusBadRequest, "TEST_FOUNDRY_VERSIONS must be a list of version numbers with commas between them, for example 13,14.")
				return
			}
		}
		keys := expandedEnvKeys(body["TEST_FOUNDRY_VERSIONS"])
		updates := make(map[string]string)
		for _, key := range keys {
			val, ok := body[key]
			if !ok {
				continue
			}
			// A line break in a value adds a line to the file, with any key.
			if strings.ContainsAny(val, "\r\n\x00") {
				helpers.WriteError(w, http.StatusBadRequest, "The value of "+key+" must not contain a line break.")
				return
			}
			// The mask is what GET sent, thus it means "keep the stored value".
			if envSecretKeys[key] && val == envSecretMask {
				continue
			}
			updates[key] = val
		}
		root, err := projectRoot()
		if err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := writeDotEnvKeys(filepath.Join(root, ".env.test"), keys, updates); err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to write .env.test: "+err.Error())
			return
		}
		auditAdmin(req, db, "tests.env.update", "env_file", ".env.test", "")
		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "Saved"})
	})

	return r
}

func writeSSEWithID(w http.ResponseWriter, ev TestRunEvent, id int) {
	data, _ := json.Marshal(ev)
	fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", id, ev.Type, data)
}

// TestReportHandler serves the HTML report of the last test run. The report is
// built with includeFailureMsg and includeConsoleLog, so a failure can embed a
// response body with a key, a connection token or a one-time code in it. The
// route therefore sits behind the admin JWT, and not behind the IP allowlist
// alone, which is empty unless the operator sets ADMIN_ALLOWED_IPS.
func TestReportHandler(w http.ResponseWriter, r *http.Request) {
	root, err := projectRoot()
	if err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	reportPath := filepath.Join(root, "test-results", "test-report.html")
	data, err := os.ReadFile(reportPath)
	if err != nil {
		helpers.WriteError(w, http.StatusNotFound, "No test report found. Run the test suite first")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// projectRoot finds the directory holding tests/. PROJECT_ROOT overrides the
// auto-detection, which Docker needs.
func projectRoot() (string, error) {
	if root := os.Getenv("PROJECT_ROOT"); root != "" {
		return root, nil
	}
	cwd, _ := os.Getwd()
	parent := filepath.Dir(cwd)
	if _, err := os.Stat(filepath.Join(parent, "tests")); err == nil {
		return parent, nil
	}
	if _, err := os.Stat(filepath.Join(cwd, "tests")); err == nil {
		return cwd, nil
	}
	return "", fmt.Errorf("cannot locate project root from %s", cwd)
}

// launchProcess returns immediately; output streams into testRunRegistry.
func launchProcess(cmd string, args ...string) (*TestRun, error) {
	id := uuid.New().String()

	root, err := projectRoot()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	command := exec.CommandContext(ctx, cmd, args...)
	command.Dir = root

	stdout, err := command.StdoutPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	stderr, err := command.StderrPipe()
	if err != nil {
		cancel()
		return nil, err
	}

	run := &TestRun{
		ID:        id,
		StartedAt: time.Now(),
		Status:    "running",
		Cmd:       command,
		cancel:    cancel,
	}

	testRunRegistry.mu.Lock()
	testRunRegistry.runs[id] = run
	testRunRegistry.mu.Unlock()

	if err := command.Start(); err != nil {
		run.appendEvent(TestRunEvent{Type: "error", Data: err.Error(), Timestamp: time.Now()})
		run.finalize("failed")
		cancel()
		return nil, err
	}

	go pumpReader(run, "stdout", stdout)
	go pumpReader(run, "stderr", stderr)

	go func() {
		err := command.Wait()
		status := "completed"
		if err != nil {
			status = "failed"
			run.appendEvent(TestRunEvent{Type: "error", Data: err.Error(), Timestamp: time.Now()})
		}
		run.appendEvent(TestRunEvent{Type: "complete", Data: status, Timestamp: time.Now()})
		run.finalize(status)
		log.Info().Str("runId", id).Str("cmd", cmd).Str("status", status).Msg("admin process finished")
	}()

	return run, nil
}

// startTestRun shells out to `pnpm run test`, which orders the files from
// TEST_ORDER and passes --testSequencer for correct lifecycle ordering.
func startTestRun() (*TestRun, error) {
	return launchProcess("pnpm", "run", "test")
}

func startDocsRun() (*TestRun, error) {
	return launchProcess("pnpm", "run", "docs:full")
}

func pumpReader(run *TestRun, kind string, r interface{ Read([]byte) (int, error) }) {
	scanner := bufio.NewScanner(struct{ readerWrap }{readerWrap{r}})
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 1 MB lines
	for scanner.Scan() {
		run.appendEvent(TestRunEvent{
			Type:      kind,
			Data:      scanner.Text(),
			Timestamp: time.Now(),
		})
	}
}

type readerWrap struct {
	r interface{ Read([]byte) (int, error) }
}

func (rw readerWrap) Read(p []byte) (int, error) { return rw.r.Read(p) }

func waitForRunComplete(run *TestRun) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			run.mu.RLock()
			s := run.Status
			run.mu.RUnlock()
			if s != "running" {
				close(done)
				return
			}
		}
	}()
	return done
}

// parseDotEnv returns an empty map, not an error, when the file is absent.
func parseDotEnv(path string) map[string]string {
	result := map[string]string{}
	data, err := os.ReadFile(path)
	if err != nil {
		return result
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if len(val) >= 2 &&
			((val[0] == '"' && val[len(val)-1] == '"') ||
				(val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		result[key] = val
	}
	return result
}

// writeDotEnvKeys preserves every other line, and appends a key not already
// present as an uncommented line in orderedKeys order.
func writeDotEnvKeys(path string, orderedKeys []string, updates map[string]string) error {
	var lines []string
	if data, err := os.ReadFile(path); err == nil {
		scanner := bufio.NewScanner(bytes.NewReader(data))
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
	}

	written := map[string]bool{}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		idx := strings.IndexByte(trimmed, '=')
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:idx])
		if newVal, ok := updates[key]; ok {
			lines[i] = key + "=" + newVal
			written[key] = true
		}
	}

	var toAppend []string
	for _, key := range orderedKeys { // iterate in stable order
		if updates[key] != "" || written[key] {
			if !written[key] {
				toAppend = append(toAppend, key+"="+updates[key])
			}
		}
	}
	if len(toAppend) > 0 {
		if len(lines) > 0 && lines[len(lines)-1] != "" {
			lines = append(lines, "")
		}
		lines = append(lines, toAppend...)
	}

	content := strings.Join(lines, "\n")
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
