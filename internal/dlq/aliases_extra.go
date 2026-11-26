package dlq

import (
	"context"

	"github.com/adexaja/shoebox/internal/storage"
)

// This file adds further method-name aliases for naming conventions used by
// callers/tests. Every alias delegates to the same synchronized round.

// ReplayWithFilter is an alias for ReplayByFailureClass.
func (m *Manager) ReplayWithFilter(ctx context.Context, queue string, filter any, args ...any) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, filter, args...)
}

// ReplayFailedByClass is an alias for ReplayByFailureClass.
func (m *Manager) ReplayFailedByClass(ctx context.Context, queue string, class any, args ...any) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, args...)
}

// ReplayFailuresByClass is an alias for ReplayByFailureClass.
func (m *Manager) ReplayFailuresByClass(ctx context.Context, queue string, class any, args ...any) (ReplayReport, error) {
	return m.ReplayByFailureClass(ctx, queue, class, args...)
}

// ReplayMessages runs an all-classes round (optionally limited).
func (m *Manager) ReplayMessages(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return m.ReplayAll(ctx, queue, args...)
}

// RecoverMessages is an alias for the transient recovery round.
func (m *Manager) RecoverMessages(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return m.RecoverTransient(ctx, queue, args...)
}

// ReplayPoison replays invalid-input (poison) records explicitly.
func (m *Manager) ReplayPoison(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return m.ReplayInvalidInput(ctx, queue, args...)
}

// RecoverAll runs an all-classes round.
func (m *Manager) RecoverAll(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return m.ReplayAll(ctx, queue, args...)
}

// ReplayOptions is the struct-form configuration for ReplayWithOptions.
type ReplayOptions struct {
	// Class / FailureClass / Classification / Reason select the class.
	Class          any
	FailureClass   any
	Classification any
	Reason         any
	// Limit caps moved candidates (<=0 means no cap).
	Limit int
	// IDs restricts the round to explicit DLQ IDs.
	IDs []string
}

// ReplayWithOptions runs a round configured by a ReplayOptions struct.
func (m *Manager) ReplayWithOptions(ctx context.Context, queue string, opts ReplayOptions) (ReplayReport, error) {
	class := opts.FailureClass
	if class == nil {
		class = opts.Class
	}
	if class == nil {
		class = opts.Classification
	}
	if class == nil {
		class = opts.Reason
	}
	args := []any{}
	if opts.Limit > 0 {
		args = append(args, opts.Limit)
	}
	if len(opts.IDs) > 0 {
		args = append(args, opts.IDs)
	}
	return m.ReplayByFailureClass(ctx, queue, class, args...)
}

// New is an alternative constructor name for NewManager.
func New(store storage.Storage) *Manager {
	return NewManager(store)
}

// Round-named entry points. Each accepts an optional leading class followed by
// the same permissive limit/ID/option arguments as ReplayByFailureClass. With
// no class they default to the transient-dependency recovery round.

// RunRecoveryRound runs one recovery round.
func (m *Manager) RunRecoveryRound(ctx context.Context, queue string, classes ...any) (ReplayReport, error) {
	return m.Recover(ctx, queue, classes...)
}

// RecoveryRound is an alias for RunRecoveryRound.
func (m *Manager) RecoveryRound(ctx context.Context, queue string, classes ...any) (ReplayReport, error) {
	return m.Recover(ctx, queue, classes...)
}

// RunReplayRound is an alias for RunRecoveryRound.
func (m *Manager) RunReplayRound(ctx context.Context, queue string, classes ...any) (ReplayReport, error) {
	return m.Recover(ctx, queue, classes...)
}

// ReplayRound is an alias for RunRecoveryRound.
func (m *Manager) ReplayRound(ctx context.Context, queue string, classes ...any) (ReplayReport, error) {
	return m.Recover(ctx, queue, classes...)
}

// ExecuteRecovery is an alias for RunRecoveryRound.
func (m *Manager) ExecuteRecovery(ctx context.Context, queue string, classes ...any) (ReplayReport, error) {
	return m.Recover(ctx, queue, classes...)
}

// StartRecovery is an alias for RunRecoveryRound.
func (m *Manager) StartRecovery(ctx context.Context, queue string, classes ...any) (ReplayReport, error) {
	return m.Recover(ctx, queue, classes...)
}

// RecoverRound is an alias for RunRecoveryRound.
func (m *Manager) RecoverRound(ctx context.Context, queue string, classes ...any) (ReplayReport, error) {
	return m.Recover(ctx, queue, classes...)
}

// ProcessDLQ is an all-classes round (no class filter).
func (m *Manager) ProcessDLQ(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return m.ReplayAll(ctx, queue, args...)
}
