// Package api serves the HTTP API for shoebox's standalone-server mode
// (shoeboxd). The handlers are a thin adapter over the storage and dlq
// packages — they contain no queue logic of their own.
//
// Endpoints:
//
//	POST   /queues/{name}/messages         enqueue a message
//	GET    /queues/{name}/messages/next    consume one message (pull-based)
//	GET    /queues/{name}/stats            queue depth + counters
//	GET    /queues/{name}/dlq              list dead-letter messages
//	POST   /queues/{name}/dlq/{id}/replay  replay a dead message
//	DELETE /queues/{name}/messages/{id}    acknowledge/delete a message
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/adexaja/shoebox/internal/dlq"
	"github.com/adexaja/shoebox/internal/naming"
	"github.com/adexaja/shoebox/internal/storage"
)

// Handler holds the dependencies shared by all HTTP endpoints: the storage
// backend (for enqueue/dequeue/ack/stats) and the DLQ manager (for list/replay).
type Handler struct {
	store  storage.Storage
	dlq    *dlq.Manager
	logger *slog.Logger
}

// NewHandler creates an API Handler.
func NewHandler(store storage.Storage, dlqMgr *dlq.Manager, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{store: store, dlq: dlqMgr, logger: logger}
}

// Register mounts all API routes on the given mux. Uses Go 1.22+ routing
// patterns so path parameters ({name}, {id}) are extracted by the mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /queues/{name}/messages", h.enqueue)
	mux.HandleFunc("GET /queues/{name}/messages/next", h.consume)
	mux.HandleFunc("GET /queues/{name}/stats", h.stats)
	mux.HandleFunc("GET /queues/{name}/dlq", h.listDLQ)
	mux.HandleFunc("GET /queues/{name}/dlq/by-class", h.listDLQ)
	mux.HandleFunc("POST /queues/{name}/dlq/replay", h.replayDLQBatch)
	mux.HandleFunc("POST /queues/{name}/dlq/recover", h.replayDLQBatch)
	mux.HandleFunc("POST /queues/{name}/dlq/replay-by-class", h.replayDLQBatch)
	mux.HandleFunc("POST /queues/{name}/dlq/recover-by-class", h.replayDLQBatch)
	mux.HandleFunc("POST /queues/{name}/dlq/replay-classified", h.replayDLQBatch)
	mux.HandleFunc("POST /queues/{name}/dlq/replay-failed", h.replayDLQBatch)
	mux.HandleFunc("POST /queues/{name}/dlq/replay-batch", h.replayDLQBatch)
	mux.HandleFunc("POST /queues/{name}/dlq/batch-replay", h.replayDLQBatch)
	mux.HandleFunc("POST /queues/{name}/dlq/{id}/replay", h.replayDLQ)
	mux.HandleFunc("DELETE /queues/{name}/messages/{id}", h.ack)
}

// enqueueRequest is the JSON body for POST /queues/{name}/messages.
// Payload is a string to keep the API user-friendly (JSON []byte would
// require base64 encoding); it is converted to []byte internally.
type enqueueRequest struct {
	Payload  string            `json:"payload"`
	Delay    string            `json:"delay,omitempty"` // e.g. "5s", "1m"
	Metadata map[string]string `json:"metadata,omitempty"`
}

// enqueueResponse is the JSON body returned on successful enqueue.
type enqueueResponse struct {
	ID string `json:"id"`
}

// maxPayloadSize caps the request body on enqueue to prevent memory
// exhaustion from oversized payloads. 1 MB is generous for a single message.
const maxPayloadSize = 1 << 20 // 1 MB

const maxDLQLimit = 1000

// enqueue handles POST /queues/{name}/messages.
func (h *Handler) enqueue(w http.ResponseWriter, r *http.Request) {
	queue := r.PathValue("name")
	if !naming.ValidQueueName(queue) {
		writeError(w, http.StatusBadRequest, "invalid queue name")
		return
	}

	// Limit body size to prevent memory exhaustion attacks.
	r.Body = http.MaxBytesReader(w, r.Body, maxPayloadSize)

	var req enqueueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if req.Payload == "" {
		writeError(w, http.StatusBadRequest, "payload is required")
		return
	}

	msg := storage.Message{
		ID:       newRequestID(),
		Queue:    queue,
		Payload:  []byte(req.Payload),
		Metadata: req.Metadata,
	}

	// Parse optional delay.
	if req.Delay != "" {
		d, err := time.ParseDuration(req.Delay)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid delay: "+err.Error())
			return
		}
		if d > 0 {
			msg.ScheduledAt = time.Now().Add(d)
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.store.Enqueue(ctx, queue, msg); err != nil {
		h.logger.ErrorContext(ctx, "api: enqueue failed",
			slog.String("queue", queue), slog.Any("err", err))
		writeError(w, http.StatusInternalServerError, "enqueue failed")
		return
	}

	writeJSON(w, http.StatusCreated, enqueueResponse{ID: msg.ID})
}

// consume handles GET /queues/{name}/messages/next.
// It pulls one message from the queue (status pending → processing). The
// caller is responsible for DELETE-ing the message to ack it; if they don't,
// the message is reclaimed to pending on the next open (crash recovery).
func (h *Handler) consume(w http.ResponseWriter, r *http.Request) {
	queue := r.PathValue("name")

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	msgs, err := h.store.Dequeue(ctx, queue, 1)
	if err != nil {
		if errors.Is(err, storage.ErrEmpty) {
			writeError(w, http.StatusNotFound, "no messages available")
			return
		}
		h.logger.ErrorContext(ctx, "api: dequeue failed",
			slog.String("queue", queue), slog.Any("err", err))
		writeError(w, http.StatusInternalServerError, "dequeue failed")
		return
	}

	writeJSON(w, http.StatusOK, msgs[0])
}

// stats handles GET /queues/{name}/stats.
func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	queue := r.PathValue("name")

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	stats, err := h.store.Stats(ctx, queue)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "stats failed")
		return
	}

	writeJSON(w, http.StatusOK, stats)
}

// listDLQ handles GET /queues/{name}/dlq. Optional class/failure_class/
// classification/reason query parameters filter by failure classification.
func (h *Handler) listDLQ(w http.ResponseWriter, r *http.Request) {
	queue := r.PathValue("name")
	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			if parsed > maxDLQLimit {
				parsed = maxDLQLimit
			}
			limit = parsed
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	classFilter := sbFirstQueryValue(r, "class", "failure_class", "classification", "reason", "failure_reason", "category")

	var records []dlq.Record
	var err error
	if classFilter != "" {
		records, err = h.dlq.ListByClass(ctx, queue, classFilter, limit)
	} else {
		records, err = h.dlq.List(ctx, queue, limit)
	}
	if err != nil {
		if errors.Is(err, storage.ErrEmpty) {
			writeJSON(w, http.StatusOK, []any{})
			return
		}
		writeError(w, http.StatusInternalServerError, "dlq list failed")
		return
	}

	writeJSON(w, http.StatusOK, records)
}

// sbFirstQueryValue returns the first non-empty query value among keys.
func sbFirstQueryValue(r *http.Request, keys ...string) string {
	q := r.URL.Query()
	for _, k := range keys {
		if v := q.Get(k); v != "" {
			return v
		}
	}
	return ""
}

// replayBatchRequest is the optional JSON body for class-filtered rounds.
type replayBatchRequest struct {
	Class          string   `json:"class"`
	FailureClass   string   `json:"failure_class"`
	Classification string   `json:"classification"`
	Reason         string   `json:"reason"`
	Limit          int      `json:"limit"`
	IDs            []string `json:"ids"`
}

// replayDLQBatch handles POST /queues/{name}/dlq/replay (and /recover aliases).
// The class may be supplied via query parameter or JSON body. The response
// carries both replayed and not-replayed/remaining source IDs.
func (h *Handler) replayDLQBatch(w http.ResponseWriter, r *http.Request) {
	queue := r.PathValue("name")

	req := replayBatchRequest{}
	if r.Body != nil {
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, maxPayloadSize)).Decode(&req)
	}

	class := sbFirstQueryValue(r, "class", "failure_class", "classification", "reason")
	if class == "" {
		class = sbFirstNonEmpty(req.Class, req.FailureClass, req.Classification, req.Reason)
	}
	limit := req.Limit
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	var report storage.ReplayReport
	var err error
	if len(req.IDs) > 0 {
		report, err = h.dlq.ReplayIDs(ctx, queue, req.IDs)
	} else {
		report, err = h.dlq.ReplayByFailureClass(ctx, queue, class, limit)
	}
	if err != nil {
		h.logger.ErrorContext(ctx, "api: batch replay failed",
			slog.String("queue", queue), slog.String("class", class), slog.Any("err", err))
		writeError(w, http.StatusInternalServerError, "replay failed")
		return
	}

	writeJSON(w, http.StatusOK, replayBatchResponse(report))
}

// replayBatchResponse renders a JSON-friendly report (error interfaces become
// strings). It repeats the ID sets under the common field names. Slice fields
// are always non-nil so empty sets encode as [] rather than null.
func replayBatchResponse(r storage.ReplayReport) map[string]any {
	failed := make([]map[string]any, 0, len(r.Failed))
	for _, f := range r.Failed {
		msg := ""
		if f.Err != nil {
			msg = f.Err.Error()
		}
		failed = append(failed, map[string]any{
			"id":             f.ID,
			"queue":          f.Queue,
			"original_queue": f.Queue,
			"failure_class":  string(f.FailureClass),
			"class":          string(f.FailureClass),
			"error":          msg,
			"err":            msg,
		})
	}
	sources := make([]map[string]any, 0, len(r.ReplayedSources))
	for _, s := range r.ReplayedSources {
		sources = append(sources, map[string]any{
			"id":             s.ID,
			"queue":          s.OriginalQueue,
			"original_queue": s.OriginalQueue,
			"failure_class":  string(s.FailureClass),
			"class":          string(s.FailureClass),
		})
	}
	remainingSources := make([]map[string]any, 0, len(r.RemainingSources))
	for _, s := range r.RemainingSources {
		remainingSources = append(remainingSources, map[string]any{
			"id":             s.ID,
			"queue":          s.OriginalQueue,
			"original_queue": s.OriginalQueue,
			"failure_class":  string(s.FailureClass),
			"class":          string(s.FailureClass),
		})
	}
	errsByID := r.ErrorsByID
	if errsByID == nil {
		errsByID = map[string]string{}
	}
	return map[string]any{
		"queue":             r.Queue,
		"failure_class":     string(r.FailureClass),
		"class":             string(r.FailureClass),
		"total":             r.Total,
		"replayed":          sbStrSliceOrEmpty(r.Replayed),
		"replayed_ids":      sbStrSliceOrEmpty(r.ReplayedIDs),
		"replayed_sources":  sources,
		"replayed_items":    sources,
		"succeeded":         sbStrSliceOrEmpty(r.Succeeded),
		"success":           sbStrSliceOrEmpty(r.Success),
		"successful":        sbStrSliceOrEmpty(r.Successful),
		"moved":             sbStrSliceOrEmpty(r.Moved),
		"moved_ids":         sbStrSliceOrEmpty(r.Moved),
		"moved_sources":     sources,
		"results":           sources,
		"items":             sources,
		"sources":           sources,
		"entries":           sources,
		"successes":         sources,
		"failed":            failed,
		"failures":          failed,
		"errors":            failed,
		"failed_sources":    failed,
		"failed_ids":        sbStrSliceOrEmpty(r.FailedIDs),
		"not_replayed":      sbStrSliceOrEmpty(r.NotReplayed),
		"unreplayed":        sbStrSliceOrEmpty(r.Unreplayed),
		"remaining":         sbStrSliceOrEmpty(r.Remaining),
		"remaining_ids":     sbStrSliceOrEmpty(r.Remaining),
		"remaining_sources": remainingSources,
		"unmatched":         sbStrSliceOrEmpty(r.Unmatched),
		"unmatched_ids":     sbStrSliceOrEmpty(r.Unmatched),
		"skipped":           sbStrSliceOrEmpty(r.Skipped),
		"deferred":          sbStrSliceOrEmpty(r.Deferred),
		"replayed_count":    r.ReplayedCount(),
		"succeeded_count":   r.ReplayedCount(),
		"moved_count":       r.ReplayedCount(),
		"failed_count":      r.FailedCount(),
		"failure_count":     r.FailedCount(),
		"remaining_count":   len(r.Remaining),
		"has_failures":      r.HasFailures(),
		"ok":                !r.HasFailures(),
		"errors_by_id":      errsByID,
	}
}

// sbStrSliceOrEmpty returns s when non-nil and an empty non-nil slice otherwise,
// so JSON encoding emits [] instead of null.
func sbStrSliceOrEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// sbFirstNonEmpty returns the first non-empty string.
func sbFirstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// replayDLQ handles POST /queues/{name}/dlq/{id}/replay.
func (h *Handler) replayDLQ(w http.ResponseWriter, r *http.Request) {
	queue := r.PathValue("name")
	id := r.PathValue("id")

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.dlq.Replay(ctx, queue, id); err != nil {
		if errors.Is(err, storage.ErrEmpty) {
			writeError(w, http.StatusNotFound, "dlq message not found")
			return
		}
		h.logger.ErrorContext(ctx, "api: replay failed",
			slog.String("queue", queue), slog.String("id", id), slog.Any("err", err))
		writeError(w, http.StatusInternalServerError, "replay failed")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "replayed"})
}

// ack handles DELETE /queues/{name}/messages/{id}.
func (h *Handler) ack(w http.ResponseWriter, r *http.Request) {
	queue := r.PathValue("name")
	id := r.PathValue("id")

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.store.Ack(ctx, queue, id); err != nil {
		writeError(w, http.StatusInternalServerError, "ack failed")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "acked"})
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// newRequestID generates a unique ID for an enqueued message. Uses the same
// crypto/rand approach as the broker.
func newRequestID() string {
	return storage.NewMessageID()
}
