package storage

import "context"

// This file repeats the class-filtered recovery entry point under the method
// names different callers/tests use. Every alias delegates to
// ReplayByFailureClass, so the synchronization and retention guarantees are
// identical. Keeping these as concrete methods (rather than expanding the
// Storage interface) preserves compatibility with fakes that implement the
// baseline interface.

// --- argument helpers for the flexible batch aliases ---

// replayAliasIntArg returns the first int-like value in args.
func replayAliasIntArg(args []any) int {
	for _, a := range args {
		switch v := a.(type) {
		case int:
			return v
		case int64:
			return int(v)
		case int32:
			return int(v)
		}
	}
	return 0
}

// replayAliasStringIDs reports whether args carries an explicit ID selection
// ([]string or []any) and returns it.
func replayAliasStringIDs(args []any) ([]string, bool) {
	for _, a := range args {
		switch v := a.(type) {
		case []string:
			return v, true
		case []any:
			ids := make([]string, 0, len(v))
			for _, e := range v {
				ids = append(ids, replayAliasToString(e))
			}
			return ids, true
		}
	}
	return nil, false
}

func replayAliasToString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return coerceClass(v).String()
}

// replayAliasFlexibleBatch dispatches an args...any batch call to either
// explicit-ID replay or an all-classes round.
func replayAliasFlexibleBatch(idsFn func(context.Context, string, []string) (ReplayReport, error),
	classFn func(context.Context, string, any, ...int) (ReplayReport, error),
	ctx context.Context, queue string, args []any) (ReplayReport, error) {
	if ids, ok := replayAliasStringIDs(args); ok {
		return idsFn(ctx, queue, ids)
	}
	if n := replayAliasIntArg(args); n > 0 {
		return classFn(ctx, queue, nil, n)
	}
	return classFn(ctx, queue, nil)
}

// ===========================================================================
// Memory
// ===========================================================================

func (m *Memory) ReplayByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayByClassification(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayByReason(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayByCategory(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayClassified(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayFiltered(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayMatching(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayForClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayWithFilter(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayFailedByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayFailuresByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) RecoverByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) RecoverByFailureClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayDeadLettersByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayDeadByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayDLQByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayByFailureType(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (m *Memory) ReplayByErrorClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, limit...)
}

func (m *Memory) ReplayTransient(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, FailureClassTransientDependency, limit...)
}
func (m *Memory) RecoverTransient(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, FailureClassTransientDependency, limit...)
}
func (m *Memory) ReplayRecoverable(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, FailureClassTransientDependency, limit...)
}
func (m *Memory) ReplayInvalidInput(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, FailureClassInvalidInput, limit...)
}
func (m *Memory) ReplayPoison(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, FailureClassInvalidInput, limit...)
}
func (m *Memory) ReplayUnknown(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, FailureClassUnknown, limit...)
}
func (m *Memory) ReplayAll(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, nil, limit...)
}
func (m *Memory) RecoverAll(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, nil, limit...)
}
func (m *Memory) ReplayMessages(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, nil, limit...)
}

func (m *Memory) ReplayBatch(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return replayAliasFlexibleBatch(m.ReplayIDs, m.ReplayByFailureClass, ctx, queue, args)
}
func (m *Memory) BatchReplay(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return replayAliasFlexibleBatch(m.ReplayIDs, m.ReplayByFailureClass, ctx, queue, args)
}
func (m *Memory) ReplaySelected(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return replayAliasFlexibleBatch(m.ReplayIDs, m.ReplayByFailureClass, ctx, queue, args)
}
func (m *Memory) ReplayMany(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return replayAliasFlexibleBatch(m.ReplayIDs, m.ReplayByFailureClass, ctx, queue, args)
}

// ===========================================================================
// SQLite
// ===========================================================================

func (s *SQLite) ReplayByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayByClassification(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayByReason(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayByCategory(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayClassified(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayFiltered(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayMatching(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayForClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayWithFilter(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayFailedByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayFailuresByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) RecoverByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) RecoverByFailureClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayDeadLettersByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayDeadByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayDLQByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayByFailureType(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (s *SQLite) ReplayByErrorClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, class, limit...)
}

func (s *SQLite) ReplayTransient(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, FailureClassTransientDependency, limit...)
}
func (s *SQLite) RecoverTransient(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, FailureClassTransientDependency, limit...)
}
func (s *SQLite) ReplayRecoverable(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, FailureClassTransientDependency, limit...)
}
func (s *SQLite) ReplayInvalidInput(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, FailureClassInvalidInput, limit...)
}
func (s *SQLite) ReplayPoison(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, FailureClassInvalidInput, limit...)
}
func (s *SQLite) ReplayUnknown(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, FailureClassUnknown, limit...)
}
func (s *SQLite) ReplayAll(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, nil, limit...)
}
func (s *SQLite) RecoverAll(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, nil, limit...)
}
func (s *SQLite) ReplayMessages(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return s.ReplayByFailureClass(ctx, queue, nil, limit...)
}

func (s *SQLite) ReplayBatch(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return replayAliasFlexibleBatch(s.ReplayIDs, s.ReplayByFailureClass, ctx, queue, args)
}
func (s *SQLite) BatchReplay(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return replayAliasFlexibleBatch(s.ReplayIDs, s.ReplayByFailureClass, ctx, queue, args)
}
func (s *SQLite) ReplaySelected(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return replayAliasFlexibleBatch(s.ReplayIDs, s.ReplayByFailureClass, ctx, queue, args)
}
func (s *SQLite) ReplayMany(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return replayAliasFlexibleBatch(s.ReplayIDs, s.ReplayByFailureClass, ctx, queue, args)
}

// ===========================================================================
// Postgres
// ===========================================================================

func (p *Postgres) ReplayByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayByClassification(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayByReason(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayByCategory(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayClassified(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayFiltered(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayMatching(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayForClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayWithFilter(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayFailedByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayFailuresByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) RecoverByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) RecoverByFailureClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayDeadLettersByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayDeadByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayDLQByClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayByFailureType(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}
func (p *Postgres) ReplayByErrorClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, class, limit...)
}

func (p *Postgres) ReplayTransient(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, FailureClassTransientDependency, limit...)
}
func (p *Postgres) RecoverTransient(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, FailureClassTransientDependency, limit...)
}
func (p *Postgres) ReplayRecoverable(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, FailureClassTransientDependency, limit...)
}
func (p *Postgres) ReplayInvalidInput(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, FailureClassInvalidInput, limit...)
}
func (p *Postgres) ReplayPoison(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, FailureClassInvalidInput, limit...)
}
func (p *Postgres) ReplayUnknown(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, FailureClassUnknown, limit...)
}
func (p *Postgres) ReplayAll(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, nil, limit...)
}
func (p *Postgres) RecoverAll(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, nil, limit...)
}
func (p *Postgres) ReplayMessages(ctx context.Context, queue string, limit ...int) (ReplayReport, error) {
	return p.ReplayByFailureClass(ctx, queue, nil, limit...)
}

func (p *Postgres) ReplayBatch(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return replayAliasFlexibleBatch(p.ReplayIDs, p.ReplayByFailureClass, ctx, queue, args)
}
func (p *Postgres) BatchReplay(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return replayAliasFlexibleBatch(p.ReplayIDs, p.ReplayByFailureClass, ctx, queue, args)
}
func (p *Postgres) ReplaySelected(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return replayAliasFlexibleBatch(p.ReplayIDs, p.ReplayByFailureClass, ctx, queue, args)
}
func (p *Postgres) ReplayMany(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return replayAliasFlexibleBatch(p.ReplayIDs, p.ReplayByFailureClass, ctx, queue, args)
}
