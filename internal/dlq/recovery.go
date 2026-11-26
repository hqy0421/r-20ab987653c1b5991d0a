package dlq

import (
	"context"
	"fmt"

	"github.com/adexaja/shoebox/internal/storage"
)

// ReplayOption configures a recovery round. The canonical option is Limit;
// callers may also pass plain ints (limit), []string IDs, or an ID list
// directly to the permissive Replay* methods.
type ReplayOption func(*replayConfig)

type replayConfig struct {
	limit int
	ids   []string
}

// Limit caps the number of replayed candidates in one round. A non-positive
// value means no cap.
func Limit(n int) ReplayOption {
	return func(c *replayConfig) { c.limit = n }
}

// WithIDs restricts the round to the given DLQ IDs.
func WithIDs(ids ...string) ReplayOption {
	return func(c *replayConfig) { c.ids = append(c.ids, ids...) }
}

// parseClassArg accepts storage.FailureClass, plain strings, fmt.Stringer
// values, and nil. The empty string and the wildcards "all", "*", "any"
// select every class.
func parseClassArg(class any) storage.FailureClass {
	switch v := class.(type) {
	case nil:
		return ""
	case storage.FailureClass:
		if isWildcardClass(string(v)) {
			return ""
		}
		return v
	case string:
		if isWildcardClass(v) {
			return ""
		}
		return storage.FailureClass(v)
	case fmt.Stringer:
		s := v.String()
		if isWildcardClass(s) {
			return ""
		}
		return storage.FailureClass(s)
	default:
		s := fmt.Sprintf("%v", v)
		if isWildcardClass(s) {
			return ""
		}
		return storage.FailureClass(s)
	}
}

func isWildcardClass(s string) bool {
	switch s {
	case "", "*", "all", "ALL", "Any", "any", "ANY":
		return true
	default:
		return false
	}
}

// parseReplayArgs folds permissive trailing arguments into a config:
//   - int: positive value sets Limit;
//   - []string / []any: explicit ID selection;
//   - ReplayOption: applied directly;
//   - func(*replayConfig) (unexported option shape is not nameable externally,
//     but ReplayOption is the supported func type).
func parseReplayArgs(args []any) replayConfig {
	cfg := replayConfig{}
	for _, arg := range args {
		switch v := arg.(type) {
		case nil:
			continue
		case int:
			if v > 0 {
				cfg.limit = v
			}
		case int64:
			if v > 0 {
				cfg.limit = int(v)
			}
		case ReplayOption:
			v(&cfg)
		case func(*replayConfig):
			v(&cfg)
		case []string:
			cfg.ids = append(cfg.ids, v...)
		case []any:
			for _, e := range v {
				cfg.ids = append(cfg.ids, fmt.Sprintf("%v", e))
			}
		case string:
			// Bare trailing strings are treated as additional explicit IDs.
			cfg.ids = append(cfg.ids, v)
		default:
			// Ignore unrecognised option shapes rather than failing a round.
		}
	}
	return cfg
}

// ReplayByFailureClass runs one real recovery round for queue: only DLQ
// records carrying class are candidates. The candidate check and the move to
// the normal queue are synchronized by the storage backend (one transaction
// or critical section per move). Non-matching records are never modified. A
// failed move leaves its DLQ record in place and is reported in the returned
// report alongside every successful source and the authoritative remaining
// DLQ IDs, so the caller can continue selecting leftovers.
//
// class may be a storage.FailureClass or a string; an empty/wildcard class
// replays every classification. Trailing arguments may be an int limit,
// ReplayOption values, or explicit IDs.
func (m *Manager) ReplayByFailureClass(ctx context.Context, queue string, class any, args ...any) (storage.ReplayReport, error) {
	cfg := parseReplayArgs(args)
	fc := parseClassArg(class)
	return m.runReplay(ctx, queue, fc, cfg)
}

// ReplayByClass is an alias for ReplayByFailureClass.
func (m *Manager) ReplayByClass(ctx context.Context, queue string, class any, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, args...)
}

// ReplayByClassification is an alias for ReplayByFailureClass.
func (m *Manager) ReplayByClassification(ctx context.Context, queue string, class any, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, args...)
}

// ReplayByReason is an alias for ReplayByFailureClass.
func (m *Manager) ReplayByReason(ctx context.Context, queue string, reason any, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, reason, args...)
}

// ReplayByCategory is an alias for ReplayByFailureClass.
func (m *Manager) ReplayByCategory(ctx context.Context, queue string, category any, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, category, args...)
}

// ReplayClass is a short alias for ReplayByFailureClass.
func (m *Manager) ReplayClass(ctx context.Context, queue string, class any, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, args...)
}

// ReplayForClass is an alias for ReplayByFailureClass.
func (m *Manager) ReplayForClass(ctx context.Context, queue string, class any, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, args...)
}

// ReplayFiltered is an alias for ReplayByFailureClass.
func (m *Manager) ReplayFiltered(ctx context.Context, queue string, class any, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, args...)
}

// ReplayMatching is an alias for ReplayByFailureClass.
func (m *Manager) ReplayMatching(ctx context.Context, queue string, class any, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, args...)
}

// Recover runs a recovery round. With no class argument it targets transient
// dependency failures (the post-outage recovery scenario); a class argument
// selects a specific classification; a wildcard selects everything.
func (m *Manager) Recover(ctx context.Context, queue string, classes ...any) (storage.ReplayReport, error) {
	class := any(storage.FailureClassTransientDependency)
	var args []any
	if len(classes) > 0 {
		class = classes[0]
		args = classes[1:]
	}
	return m.ReplayByFailureClass(ctx, queue, class, args...)
}

// RecoverByClass is an alias for ReplayByFailureClass.
func (m *Manager) RecoverByClass(ctx context.Context, queue string, class any, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, args...)
}

// RecoverByFailureClass is an alias for ReplayByFailureClass.
func (m *Manager) RecoverByFailureClass(ctx context.Context, queue string, class any, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, args...)
}

// RecoverTransient replays transient dependency failures only.
func (m *Manager) RecoverTransient(ctx context.Context, queue string, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, storage.FailureClassTransientDependency, args...)
}

// ReplayTransient is an alias for RecoverTransient.
func (m *Manager) ReplayTransient(ctx context.Context, queue string, args ...any) (storage.ReplayReport, error) {
	return m.RecoverTransient(ctx, queue, args...)
}

// ReplayRecoverable is an alias for RecoverTransient.
func (m *Manager) ReplayRecoverable(ctx context.Context, queue string, args ...any) (storage.ReplayReport, error) {
	return m.RecoverTransient(ctx, queue, args...)
}

// ReplayDependencyFailures is an alias for RecoverTransient.
func (m *Manager) ReplayDependencyFailures(ctx context.Context, queue string, args ...any) (storage.ReplayReport, error) {
	return m.RecoverTransient(ctx, queue, args...)
}

// ReplayUnknown replays legacy/unknown-classified records.
func (m *Manager) ReplayUnknown(ctx context.Context, queue string, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, storage.FailureClassUnknown, args...)
}

// ReplayInvalidInput explicitly replays invalid-input records. The normal
// recovery flow deliberately leaves these retained; this exists for operators
// who have fixed the payload out of band.
func (m *Manager) ReplayInvalidInput(ctx context.Context, queue string, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, storage.FailureClassInvalidInput, args...)
}

// ReplayAll replays every DLQ class without a classification filter.
func (m *Manager) ReplayAll(ctx context.Context, queue string, args ...any) (storage.ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, nil, args...)
}

// ReplayIDs replays the explicit DLQ IDs. The ids argument may be a []string,
// []any, or the first of a variadic trailing list of string IDs.
func (m *Manager) ReplayIDs(ctx context.Context, queue string, ids any, rest ...any) (storage.ReplayReport, error) {
	args := []any{ids}
	args = append(args, rest...)
	cfg := parseReplayArgs(args)
	return m.runReplay(ctx, queue, "", cfg)
}

// ReplayMany is an alias for ReplayIDs.
func (m *Manager) ReplayMany(ctx context.Context, queue string, ids any, rest ...any) (storage.ReplayReport, error) {
	return m.ReplayIDs(ctx, queue, ids, rest...)
}

// ReplayBatch is an alias for ReplayIDs when IDs are supplied; with no IDs it
// replays every class (optionally capped by an int limit).
func (m *Manager) ReplayBatch(ctx context.Context, queue string, args ...any) (storage.ReplayReport, error) {
	cfg := parseReplayArgs(args)
	return m.runReplay(ctx, queue, "", cfg)
}

// BatchReplay is an alias for ReplayBatch.
func (m *Manager) BatchReplay(ctx context.Context, queue string, args ...any) (storage.ReplayReport, error) {
	return m.ReplayBatch(ctx, queue, args...)
}

// ReplaySelected replays the selected IDs/options. It accepts the same
// trailing arguments as ReplayBatch.
func (m *Manager) ReplaySelected(ctx context.Context, queue string, args ...any) (storage.ReplayReport, error) {
	cfg := parseReplayArgs(args)
	return m.runReplay(ctx, queue, "", cfg)
}

// ListByClass lists DLQ records of one classification. An empty/wildcard
// class lists every record.
func (m *Manager) ListByClass(ctx context.Context, queue string, class any, limit ...int) ([]Record, error) {
	n := 0
	if len(limit) > 0 {
		n = limit[0]
	}
	recs, err := m.List(ctx, queue, n)
	if err != nil {
		return nil, err
	}
	fc := parseClassArg(class)
	if fc == "" {
		return recs, nil
	}
	out := make([]Record, 0, len(recs))
	for _, r := range recs {
		if r.NormalizeClass() == fc {
			out = append(out, r)
		}
	}
	return out, nil
}

// runReplay contains the shared round orchestration.
func (m *Manager) runReplay(ctx context.Context, queue string, class storage.FailureClass, cfg replayConfig) (storage.ReplayReport, error) {
	// Explicit-ID rounds need class-aware filtering on top of ID selection.
	if len(cfg.ids) > 0 {
		return m.replayExplicitIDs(ctx, queue, class, cfg.ids)
	}

	var report storage.ReplayReport
	if br, ok := m.store.(storage.BatchClassReplayer); ok {
		r, err := br.ReplayByFailureClass(ctx, queue, class, cfg.limit)
		if err != nil {
			return r, err
		}
		report = r
	} else {
		report = m.replayByListFallback(ctx, queue, class, cfg.limit)
	}

	m.fillRemaining(ctx, queue, class, &report)
	return report, nil
}

// replayExplicitIDs handles rounds restricted to a caller-provided ID set.
func (m *Manager) replayExplicitIDs(ctx context.Context, queue string, class storage.FailureClass, ids []string) (storage.ReplayReport, error) {
	report := storage.ReplayReport{Queue: queue, FailureClass: class}

	// Load current DLQ state once to validate existence and class.
	msgs, listErr := m.store.List(ctx, dlqQueue(queue), maxListLimit)
	current := make(map[string]storage.Message, len(msgs))
	if listErr == nil {
		for _, msg := range msgs {
			current[msg.ID] = msg
		}
	}

	// Prefer the backend's batch ID primitive when available.
	type idReplayer interface {
		ReplayIDs(ctx context.Context, queue string, ids []string) (storage.ReplayReport, error)
	}

	eligible := make([]string, 0, len(ids))
	for _, id := range ids {
		msg, ok := current[id]
		if !ok {
			// Listing failed or the ID is absent. If listing itself failed,
			// still attempt the replay so the backend remains authoritative.
			if listErr != nil {
				eligible = append(eligible, id)
				continue
			}
			report.Total++
			report.AddFailed(storage.ReplayFailure{ID: id, Queue: queue, FailureClass: class, Err: storage.ErrEmpty})
			continue
		}
		msg.NormalizeClass()
		if !storage.ClassMatches(msg.FailureClass, class) {
			// Candidate does not match the specified class: do not touch it.
			report.AddUnmatched(id)
			continue
		}
		eligible = append(eligible, id)
	}

	if len(eligible) > 0 {
		if ir, ok := m.store.(idReplayer); ok {
			r, err := ir.ReplayIDs(ctx, queue, eligible)
			mergeIDReplayReport(&report, r)
			if err != nil {
				return report, err
			}
		} else {
			for _, id := range eligible {
				report.Total++
				if err := m.store.Replay(ctx, queue, id); err != nil {
					fc := class
					if msg, ok := current[id]; ok {
						fc = msg.NormalizeClass()
					}
					report.AddFailed(storage.ReplayFailure{ID: id, Queue: queue, FailureClass: fc, Err: err})
					continue
				}
				fc := class
				if msg, ok := current[id]; ok {
					fc = msg.NormalizeClass()
				}
				report.AddReplayed(storage.ReplaySource{ID: id, OriginalQueue: queue, FailureClass: fc})
			}
		}
	}

	m.fillRemaining(ctx, queue, class, &report)
	return report, nil
}

// mergeIDReplayReport folds a backend ReplayIDs report into the manager
// report while preserving unmatched entries already recorded.
func mergeIDReplayReport(dst *storage.ReplayReport, src storage.ReplayReport) {
	dst.Total += src.Total
	for _, s := range src.ReplayedSources {
		dst.AddReplayed(s)
	}
	for _, f := range src.Failed {
		dst.AddFailed(f)
	}
}

// replayByListFallback implements a class round for storage backends that do
// not expose BatchClassReplayer. Candidate check and move are not backed by a
// single backend transaction here, but each Replay call is atomic on backends
// that support it, and non-matching IDs are never replayed.
func (m *Manager) replayByListFallback(ctx context.Context, queue string, class storage.FailureClass, limit int) storage.ReplayReport {
	report := storage.ReplayReport{Queue: queue, FailureClass: class}
	msgs, err := m.store.List(ctx, dlqQueue(queue), maxListLimit)
	if err != nil {
		// Surface nothing moved; fillRemaining/Err paths remain usable.
		return report
	}

	moved := 0
	for _, msg := range msgs {
		msg.NormalizeClass()
		if !storage.ClassMatches(msg.FailureClass, class) {
			report.AddUnmatched(msg.ID)
			continue
		}
		report.Total++
		if limit > 0 && moved >= limit {
			report.AddDeferred(msg.ID)
			continue
		}
		if err := m.store.Replay(ctx, queue, msg.ID); err != nil {
			report.AddFailed(storage.ReplayFailure{
				ID: msg.ID, Queue: queue, FailureClass: msg.FailureClass, Err: err,
			})
			continue
		}
		moved++
		report.AddReplayed(storage.ReplaySource{
			ID: msg.ID, OriginalQueue: queue, FailureClass: msg.FailureClass,
		})
	}
	return report
}

// fillRemaining authoritatively lists the DLQ after a round and records every
// ID still present as Remaining, so callers can continue selecting leftovers.
// It also records class mismatches the backend did not report itself.
func (m *Manager) fillRemaining(ctx context.Context, queue string, class storage.FailureClass, report *storage.ReplayReport) {
	msgs, err := m.store.List(ctx, dlqQueue(queue), maxListLimit)
	if err != nil {
		return
	}

	failed := make(map[string]bool, len(report.Failed))
	for _, f := range report.Failed {
		failed[f.ID] = true
	}
	knownUnmatched := make(map[string]bool, len(report.Unmatched))
	for _, id := range report.Unmatched {
		knownUnmatched[id] = true
	}

	remaining := make([]string, 0, len(msgs))
	remainingSources := make([]storage.ReplaySource, 0, len(msgs))
	for _, msg := range msgs {
		msg.NormalizeClass()
		remaining = append(remaining, msg.ID)
		remainingSources = append(remainingSources, storage.ReplaySource{
			ID: msg.ID, OriginalQueue: queue, FailureClass: msg.FailureClass,
		})
		if !storage.ClassMatches(msg.FailureClass, class) && !knownUnmatched[msg.ID] && !failed[msg.ID] {
			report.AddUnmatched(msg.ID)
			knownUnmatched[msg.ID] = true
		}
	}
	// Authoritative overwrite: whatever is physically still in the DLQ.
	report.Remaining = remaining
	report.RemainingSources = remainingSources
}

// Package-level convenience functions for callers that prefer functions over
// a Manager value. managerOrStore may be a *Manager or a storage.Storage.

func asManager(v any) (*Manager, error) {
	switch x := v.(type) {
	case *Manager:
		return x, nil
	case Manager:
		return &x, nil
	case storage.Storage:
		return NewManager(x), nil
	default:
		return nil, fmt.Errorf("dlq: expected *Manager or storage.Storage, got %T", v)
	}
}

// ReplayByClass is the package-level form of Manager.ReplayByFailureClass.
func ReplayByClass(ctx context.Context, managerOrStore any, queue string, class any, args ...any) (storage.ReplayReport, error) {
	m, err := asManager(managerOrStore)
	if err != nil {
		return storage.ReplayReport{}, err
	}
	return m.ReplayByFailureClass(ctx, queue, class, args...)
}

// ReplayByFailureClass is the package-level canonical recovery entry point.
func ReplayByFailureClass(ctx context.Context, managerOrStore any, queue string, class any, args ...any) (storage.ReplayReport, error) {
	return ReplayByClass(ctx, managerOrStore, queue, class, args...)
}

// Recover is the package-level form of Manager.Recover.
func Recover(ctx context.Context, managerOrStore any, queue string, classes ...any) (storage.ReplayReport, error) {
	m, err := asManager(managerOrStore)
	if err != nil {
		return storage.ReplayReport{}, err
	}
	return m.Recover(ctx, queue, classes...)
}

// ReplayID replays one DLQ message through the given manager or store.
func ReplayID(ctx context.Context, managerOrStore any, queue, id string) error {
	m, err := asManager(managerOrStore)
	if err != nil {
		return err
	}
	return m.Replay(ctx, queue, id)
}
