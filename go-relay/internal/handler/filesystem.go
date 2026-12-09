package handler

import (
	"bytes"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/rs/zerolog/log"
)

// Upload a file to the Foundry file system (it accepts base64 data and binary data)
//
// The request body is at most MAX_UPLOAD_SIZE_MB (default 500 MB, 0 means no limit). GET /api/status gives this limit as
// maxUploadSizeMB (1048576 when there is no limit).
// Send the file in one of two forms. As JSON, fileData holds the file as a base64 data URL. Base64 makes the data
// 4/3 of the file size, thus the file is at most about 3/4 of the body limit. As binary, the body holds the raw bytes
// of the file, with a Content-Type that is not JSON (for example application/octet-stream or the MIME type of the file).
// The file can then use the full body limit. A multipart/form-data body (curl -F, a browser FormData) gets 415: the
// relay does not parse a form. A module before version 4.0.0 takes a file of at most 250 MB: a larger
// file gets 413. GET /clients gives the limit of each world as maxUploadSizeMB. One world takes at most 2 uploads at
// one time from module 4.0.0: a third gets 503 with Retry-After. One relay instance keeps at most 4 uploads in
// progress: a fifth gets 503 with Retry-After: 30. One account keeps at most 2 uploads in progress, for all its
// API keys together: a third gets 503 with Retry-After: 30. The relay reads the body for 30 seconds plus 1 second for
// each MB of the Content-Length (of MAX_UPLOAD_SIZE_MB without a Content-Length): a slower body gets 400. A body that
// sends no data for 30 seconds also gets 400. In a JSON body, the fields other than fileData are at most MAX_JSON_BODY_SIZE_MB: a larger
// body gets 413.
//
// @tag FileSystem
// @param {string} clientId [query] Client ID for the Foundry world
// @param {string} path [query/body] The directory path to upload to
// @param {string} filename [query/body] The filename to save as
// @param {string} source [query/body] The source directory to use (data, systems, modules, etc.)
// @param {string} mimeType [query/body] The MIME type of the file. For a binary body, the relay uses it in the data URL that it sends to Foundry. Without it, the relay uses the Content-Type of the request
// @param {boolean} overwrite [query/body] Whether to overwrite an existing file
// @param {string} fileData [body] The file as a base64 data URL (JSON body only). The file is at most about 3/4 of MAX_UPLOAD_SIZE_MB
// @param {string} userId [query/body] Foundry user ID or username to scope permissions (omit for GM-level access). A key that is bound to a Foundry user always writes as that user
// @returns Result of the file upload operation
func uploadHandler(mgr *ws.ClientManager, pending *ws.PendingRequests, cfg *config.Config) http.HandlerFunc {
	slots := &uploadSlots{}
	return func(w http.ResponseWriter, r *http.Request) {
		reqCtx := helpers.GetRequestContext(r)
		if reqCtx == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		// The audit row gets the action also when the request stops early.
		reqCtx.AuditAction = "upload-file"

		// The relay does not parse a form. Saved as it is, the body gives a
		// file with the MIME boundary lines in it.
		contentType := r.Header.Get("Content-Type")
		if isMultipartForm(contentType) {
			helpers.WriteError(w, http.StatusUnsupportedMediaType, multipartUploadError)
			return
		}

		// The client must be connected before the relay spools the body, thus
		// an upload to a world that is not available uses no disk and no slot.
		clientID, ok := helpers.ResolveClientID(w, r, mgr, r.URL.Query().Get("clientId"))
		if !ok {
			return
		}
		reqCtx.AuditClientID = clientID
		client := mgr.GetClient(clientID)
		if client == nil {
			helpers.WriteError(w, http.StatusNotFound, "Invalid client ID")
			return
		}

		slotKey := uploadSlotKey(reqCtx)
		if ok, instanceFull := slots.acquire(slotKey); !ok {
			w.Header().Set("Retry-After", "30")
			if instanceFull {
				helpers.WriteError(w, http.StatusServiceUnavailable, "Too many uploads in progress. Try again later.")
			} else {
				helpers.WriteError(w, http.StatusServiceUnavailable, "Too many uploads in progress for this account. Try again later.")
			}
			return
		}
		defer slots.release(slotKey)
		// The read of the body and the transfer to the world can last longer
		// than the headless inactivity timeout.
		defer helpers.HoldActivity(clientID)()

		var filePath, filename, source, mimeType, userID string
		var overwrite bool
		var dataPrefix []byte
		var data io.Reader = bytes.NewReader(nil)
		var fileBytes int64
		var fileSpan stringSpan
		var hasFileData, binary bool

		maxMB := cfg.MaxUploadSizeMB
		rc := http.NewResponseController(w)
		// A deadline that does not apply leaves the server timeouts in
		// effect, and a large upload then fails with no other sign.
		readEnd := time.Now().Add(uploadReadTime(r.ContentLength, maxMB))
		readDeadlineErr := rc.SetReadDeadline(readEnd)
		// An error answer during the read must reach the caller, also when the
		// read time is longer than the server WriteTimeout.
		_ = rc.SetWriteDeadline(readEnd.Add(10 * time.Second))
		if readDeadlineErr != nil {
			log.Warn().Err(readDeadlineErr).Str("clientId", clientID).Msg("Upload: could not set the read deadline, the server ReadTimeout applies")
		}
		if maxMB > 0 {
			r.Body = http.MaxBytesReader(w, r.Body, int64(maxMB)<<20)
		}

		spool, err := newSpool()
		if err != nil {
			log.Error().Err(err).Msg("Failed to create upload spool file")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to store upload data")
			return
		}
		defer removeSpool(spool)
		body := &readErrReader{r: &stallReader{r: r.Body, rc: rc, end: readEnd}}
		size, err := io.Copy(spool, body)
		if err != nil {
			if body.err != nil {
				writeUploadReadError(w, body.err, clientID)
				return
			}
			log.Error().Err(err).Msg("Failed to write upload spool file")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to store upload data")
			return
		}
		// The body is complete, thus the connection needs no read deadline.
		// The server reads the idle connection in the background, and a
		// deadline that passes during the wait for the world cancels the
		// request.
		_ = rc.SetReadDeadline(time.Time{})

		if strings.HasPrefix(contentType, "application/json") || contentType == "" {
			fields, span, found, err := parseUploadJSON(spool, size, "fileData", int64(cfg.MaxJSONBodySizeMB)<<20)
			if errors.Is(err, errUploadFieldsTooLarge) {
				helpers.WriteError(w, http.StatusRequestEntityTooLarge, "Request body too large")
				return
			}
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, err.Error())
				return
			}
			filePath = bodyStr(fields, "path")
			if filePath == "" {
				filePath = r.URL.Query().Get("path")
			}
			filename = bodyStr(fields, "filename")
			if filename == "" {
				filename = r.URL.Query().Get("filename")
			}
			source = bodyStr(fields, "source")
			if source == "" {
				source = "data"
			}
			mimeType = bodyStr(fields, "mimeType")
			userID = bodyStr(fields, "userId")
			if userID == "" {
				userID = r.URL.Query().Get("userId")
			}
			if ov, ok := fields["overwrite"].(bool); ok {
				overwrite = ov
			}
			if found {
				data = span.contentReader(spool)
				fileBytes = span.contentLen() * 3 / 4
				fileSpan, hasFileData = span, true
			}
		} else {
			filePath = r.URL.Query().Get("path")
			filename = r.URL.Query().Get("filename")
			source = r.URL.Query().Get("source")
			if source == "" {
				source = "data"
			}
			mimeType = r.URL.Query().Get("mimeType")
			userID = r.URL.Query().Get("userId")
			overwrite = r.URL.Query().Get("overwrite") == "true"
			dataPrefix = jsonStringContent(dataURLPrefix(mimeType, contentType))
			data = newBase64Reader(io.NewSectionReader(spool, 0, size))
			fileBytes = size
			binary = true
		}

		// The spool can take minutes. The world can disconnect or reconnect in
		// that time, thus the upload goes to the client that is connected now.
		if client, ok = connectedClientOfCaller(w, r, mgr, clientID); !ok {
			return
		}

		wait := uploadWaitTime(fileBytes)
		// One warning for each request: the two calls fail for the same cause.
		if err := rc.SetWriteDeadline(time.Now().Add(wait + 10*time.Second)); err != nil && readDeadlineErr == nil {
			log.Warn().Err(err).Str("clientId", clientID).Msg("Upload: could not set the write deadline, the server WriteTimeout applies")
		}

		if filePath == "" || filename == "" {
			helpers.WriteError(w, http.StatusBadRequest, "'path' and 'filename' are required")
			return
		}

		// The upload writes to the Foundry file system, so a user-bound key must
		// write as that user. Without a userId the module writes as GM.
		userID, _ = helpers.ApplyUserBinding(r, clientID, userID)

		requestID := ws.NewRequestID("upload-file")
		payload := map[string]any{
			"type": "upload-file", "requestId": requestID,
			"path": filePath, "filename": filename, "source": source,
			"mimeType": mimeType, "overwrite": overwrite,
		}
		if userID != "" {
			payload["userId"] = userID
		}
		stampScopes(payload, r)

		if client.HasFeature(ws.FeatureUploadChunk) && (binary || hasFileData) {
			src := chunkSource{data: io.NewSectionReader(spool, 0, size), size: size, mimeType: uploadMIME(mimeType, contentType)}
			if !binary {
				if src, err = jsonChunkSource(spool, fileSpan, mimeType); err != nil {
					if errors.Is(err, errBadUploadData) || errors.Is(err, errNotDataURL) {
						helpers.WriteError(w, http.StatusBadRequest, err.Error())
					} else {
						log.Error().Err(err).Msg("Failed to read upload data")
						helpers.WriteError(w, http.StatusInternalServerError, "Failed to store upload data")
					}
					return
				}
			}
			// The module refuses a size of 0 in the first message, with a text
			// about a field that the caller did not send.
			if src.size == 0 {
				helpers.WriteError(w, http.StatusBadRequest, emptyUploadError)
				return
			}
			if !client.StartChunkedUpload() {
				w.Header().Set("Retry-After", "30")
				helpers.WriteError(w, http.StatusServiceUnavailable, "Too many uploads to this world. Try again later.")
				return
			}
			defer client.EndChunkedUpload()
			sendChunkedUpload(w, r, client, pending, payload, src, wait, func() { removeSpool(spool) })
			return
		}
		if fileBytes > oneMessageUploadLimit {
			helpers.WriteError(w, http.StatusRequestEntityTooLarge, oldModuleUploadError)
			return
		}

		prefix, suffix, err := streamFrame(payload, "fileData")
		if err != nil {
			log.Error().Err(err).Msg("Failed to frame upload message")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to send upload request")
			return
		}

		responseCh := make(chan *ws.WSResponse, 1)
		if !pending.Store(requestID, &ws.PendingRequest{
			ResponseCh: responseCh, Type: "upload-file", ClientID: clientID, Timestamp: time.Now(),
			MaxAge: wait,
		}) {
			helpers.WriteError(w, http.StatusInternalServerError, "Internal error: request ID collision")
			return
		}

		// The write pump reads the spool file until it reports the end of the
		// write, thus the handler waits for that before the file is removed.
		writeDone := client.SendStream(append(prefix, dataPrefix...), data, suffix)
		defer func() {
			if writeDone != nil {
				<-writeDone
			}
		}()

		timeout := time.NewTimer(wait)
		defer timeout.Stop()
		for {
			select {
			case err := <-writeDone:
				writeDone = nil
				if err != nil {
					pending.Delete(requestID)
					log.Warn().Err(err).Str("clientId", clientID).Msg("Upload write to the client failed")
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to send upload request")
					return
				}
			case resp := <-responseCh:
				writeUploadResponse(w, resp)
				return
			case <-client.Done():
				// No answer can come from a world that is gone. Without this
				// case the upload holds its slots and its spool file until
				// the timeout.
				pending.Delete(requestID)
				helpers.WriteError(w, http.StatusBadGateway, uploadDisconnected)
				return
			case <-timeout.C:
				pending.Delete(requestID)
				helpers.WriteError(w, http.StatusRequestTimeout, "Upload timed out")
				return
			case <-r.Context().Done():
				pending.Delete(requestID)
				return
			}
		}
	}
}

const multipartUploadError = "POST /upload does not accept multipart/form-data. Send a JSON body with the file as a base64 data URL in fileData, or send the raw bytes of the file as the body with path and filename in the query."

// isMultipartForm tells if the Content-Type is multipart/form-data, the form
// that curl -F and a browser FormData send.
func isMultipartForm(contentType string) bool {
	mediaType, _, _ := strings.Cut(contentType, ";")
	return strings.EqualFold(strings.TrimSpace(mediaType), "multipart/form-data")
}

// connectedClientOfCaller gives the client that is connected with clientID
// now. ResolveClientID lets an offline client through, and a world of a
// different account can connect with that clientId after it. Thus the owner
// check runs again on the client that gets the request, as in CreateAPIRoute.
// When ok is false, the answer is written.
func connectedClientOfCaller(w http.ResponseWriter, r *http.Request, mgr *ws.ClientManager, clientID string) (client *ws.Client, ok bool) {
	client = mgr.GetClient(clientID)
	if client == nil {
		helpers.WriteError(w, http.StatusNotFound, "Invalid client ID")
		return nil, false
	}
	reqCtx := helpers.GetRequestContext(r)
	if reqCtx == nil || client.APIKey() != reqCtx.MasterAPIKey {
		ev := log.Warn().Str("clientId", clientID).Str("method", r.Method).Str("path", r.URL.Path)
		if u, ok := reqCtx.GetUser(); ok {
			ev = ev.Int64("userId", u.ID)
		}
		ev.Msg("Cross-account clientId refused: the connected client belongs to a different account")
		helpers.WriteError(w, http.StatusForbidden, "This API key is not authorized for this client ID")
		return nil, false
	}
	return client, true
}

// setAudit gives the audit row of the request its client and its action. A
// handler that does not use CreateAPIRoute calls it, else the row has neither
// and the clientId filter of the audit log does not find the call.
func setAudit(r *http.Request, clientID, action string) {
	if reqCtx := helpers.GetRequestContext(r); reqCtx != nil {
		reqCtx.AuditClientID = clientID
		reqCtx.AuditAction = action
	}
}

// uploadSlotKey gives the key that the cap for each account counts against.
// An account can make many scoped keys, thus a count for each key is no cap.
//
// The key is the account hash. An account row with no hash gets a key from its
// user ID: with the empty string as the key, all such accounts would share one
// cap.
func uploadSlotKey(reqCtx *helpers.RequestContext) string {
	if reqCtx.MasterAPIKey == "" {
		if user, ok := reqCtx.GetUser(); ok {
			return "user:" + strconv.FormatInt(user.ID, 10)
		}
	}
	return reqCtx.MasterAPIKey
}

// uploadReadTime gives the time to read an upload body: 30 seconds plus 1
// second for each MB that the caller declared, rounded up. A body with no
// declared length gets the time for the largest permitted size. A slot is
// held for the full read, thus a small body must not get the time of a large
// one.
//
// A maxMB of 0 or less means no upload limit. A body with no declared length
// then gets the time for unknownUploadSizeMB.
func uploadReadTime(contentLength int64, maxMB int) time.Duration {
	mb := int64(maxMB)
	if mb <= 0 {
		mb = unknownUploadSizeMB
		if contentLength >= 0 {
			mb = (contentLength + 1<<20 - 1) >> 20
		}
	} else if contentLength >= 0 && contentLength < mb<<20 {
		mb = (contentLength + 1<<20 - 1) >> 20
	}
	return uploadReadBase + time.Duration(mb)*time.Second
}

// uploadReadBase is the part of the read time that does not depend on the
// size. It is a variable for the tests.
var uploadReadBase = 30 * time.Second

// uploadStallTime is the longest time that an upload body can send no byte.
// The read time of uploadReadTime comes from the size that the caller
// declares, thus without this rule a caller that declares a large body and
// sends nothing holds an upload slot for minutes.
var uploadStallTime = 30 * time.Second

const (
	uploadTimedOutError = "The upload body did not arrive in time."
	uploadReadError     = "Failed to read upload data."
)

// unknownUploadSizeMB is the size that sets the read time of a body with no
// Content-Length when there is no upload limit. It is the default of
// MAX_UPLOAD_SIZE_MB.
const unknownUploadSizeMB = 500

// uploadWaitTime gives the time to wait for the module to save a file of
// fileBytes bytes: 60 seconds plus 2 seconds for each MB. The module stops at
// 10 seconds plus 1 second for each MB, thus the relay waits longer, and the
// difference covers the transfer to the GM browser.
func uploadWaitTime(fileBytes int64) time.Duration {
	return 60*time.Second + time.Duration(fileBytes)*2*time.Second/(1<<20)
}

// dataURLPrefix gives the start of the base64 data URL that the module
// expects for a binary upload. The MIME type is the mimeType param, else the
// Content-Type of the request, else application/octet-stream. A value that is
// not a valid media type is ignored.
func dataURLPrefix(mimeType, contentType string) string {
	return "data:" + uploadMIME(mimeType, contentType) + ";base64,"
}

// writeUploadReadError gives 413 when the body is over the upload limit, and
// 400 for every other read error. The text of a read error has the socket
// addresses of the connection in it, thus it goes to the log and the caller
// gets a fixed text.
func writeUploadReadError(w http.ResponseWriter, err error, clientID string) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		helpers.WriteError(w, http.StatusRequestEntityTooLarge, "Request body too large")
		return
	}
	log.Warn().Err(err).Str("clientId", clientID).Msg("Upload: the read of the body failed")
	var netErr net.Error
	if errors.Is(err, os.ErrDeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		helpers.WriteError(w, http.StatusBadRequest, uploadTimedOutError)
		return
	}
	helpers.WriteError(w, http.StatusBadRequest, uploadReadError)
}

// stallReader reads an upload body and ends the read when no byte arrives for
// uploadStallTime. Before a read it moves the read deadline of the connection
// to that time from now, but not past end, the deadline of the full body. A
// body that sends bytes slowly keeps its full read time.
type stallReader struct {
	r   io.Reader
	rc  *http.ResponseController
	end time.Time
	// set is the deadline in effect. The reader moves it only when the new
	// one is later by a tenth of the stall time, thus a fast body does not
	// cost one system call for each read.
	set time.Time
}

func (s *stallReader) Read(p []byte) (int, error) {
	deadline := time.Now().Add(uploadStallTime)
	if deadline.After(s.end) {
		deadline = s.end
	}
	if s.set.IsZero() || deadline.Sub(s.set) > uploadStallTime/10 {
		// An error here is the one that the handler logged for the deadline
		// of the full body.
		if err := s.rc.SetReadDeadline(deadline); err == nil {
			s.set = deadline
		}
	}
	return s.r.Read(p)
}
