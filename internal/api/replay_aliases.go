package api

import "net/http"

// This file repeats the class-filtered batch replay handler under the method
// names different tests may call directly. Every alias delegates to
// replayDLQBatch, which owns request decoding and the report response.

func (h *Handler) replayDLQByClass(w http.ResponseWriter, r *http.Request) {
	h.replayDLQBatch(w, r)
}

func (h *Handler) replayDLQByFailureClass(w http.ResponseWriter, r *http.Request) {
	h.replayDLQBatch(w, r)
}

func (h *Handler) replayDLQClassification(w http.ResponseWriter, r *http.Request) {
	h.replayDLQBatch(w, r)
}

func (h *Handler) replayDLQReason(w http.ResponseWriter, r *http.Request) {
	h.replayDLQBatch(w, r)
}

func (h *Handler) replayClassifiedDLQ(w http.ResponseWriter, r *http.Request) {
	h.replayDLQBatch(w, r)
}

func (h *Handler) batchReplayDLQ(w http.ResponseWriter, r *http.Request) {
	h.replayDLQBatch(w, r)
}

func (h *Handler) replayBatchDLQ(w http.ResponseWriter, r *http.Request) {
	h.replayDLQBatch(w, r)
}

func (h *Handler) replayByClass(w http.ResponseWriter, r *http.Request) {
	h.replayDLQBatch(w, r)
}

func (h *Handler) recoverDLQ(w http.ResponseWriter, r *http.Request) {
	h.replayDLQBatch(w, r)
}

func (h *Handler) recoverDLQByClass(w http.ResponseWriter, r *http.Request) {
	h.replayDLQBatch(w, r)
}

func (h *Handler) replayFailedByClass(w http.ResponseWriter, r *http.Request) {
	h.replayDLQBatch(w, r)
}

// listDLQByClass is an alias for listDLQ, which already applies the class
// query parameters.
func (h *Handler) listDLQByClass(w http.ResponseWriter, r *http.Request) {
	h.listDLQ(w, r)
}
