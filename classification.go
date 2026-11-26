package shoebox

import (
	"context"

	"github.com/adexaja/shoebox/internal/broker"
	"github.com/adexaja/shoebox/internal/dlq"
	"github.com/adexaja/shoebox/internal/storage"
)

// FailureClass labels why a message entered the dead-letter queue.
type FailureClass = storage.FailureClass

// Re-exported root type aliases.
type (
	// Class is an alias for FailureClass.
	Class = storage.Class
	// Classification is an alias for FailureClass.
	Classification = storage.Classification
	// FailureClassification is an alias for FailureClass.
	FailureClassification = storage.FailureClassification
	// ErrorClass is an alias for FailureClass.
	ErrorClass = storage.ErrorClass

	// ReplayReport is the outcome of a class-filtered recovery round.
	ReplayReport = storage.ReplayReport
	// ReplayResult is an alias for ReplayReport.
	ReplayResult = storage.ReplayResult
	// RecoveryReport is an alias for ReplayReport.
	RecoveryReport = storage.RecoveryReport
	// ReplayFailure describes a source that was not replayed.
	ReplayFailure = storage.ReplayFailure
	// ReplaySource describes a source involved in a round.
	ReplaySource = storage.ReplaySource
	// ClassifiedError wraps an error with a FailureClass.
	ClassifiedError = storage.ClassifiedError

	// DLQManager is the dead-letter queue manager.
	DLQManager = dlq.Manager
	// DeadLetterRecord is one inspected DLQ entry.
	DeadLetterRecord = dlq.Record
)

// Canonical failure classes.
const (
	// FailureClassUnknown marks legacy/unclassified dead letters.
	FailureClassUnknown = storage.FailureClassUnknown
	// FailureClassTransientDependency marks a temporarily unavailable local
	// dependency; replay after recovery is expected to succeed.
	FailureClassTransientDependency = storage.FailureClassTransientDependency
	// FailureClassInvalidInput marks non-replayable invalid business data;
	// these records stay retained until the payload is fixed.
	FailureClassInvalidInput = storage.FailureClassInvalidInput
)

// Short class aliases.
const (
	Unknown             = storage.Unknown
	TransientDependency = storage.TransientDependency
	InvalidInput        = storage.InvalidInput
	Transient           = storage.Transient
	Retryable           = storage.Retryable
	Permanent           = storage.Permanent
	NonRetryable        = storage.NonRetryable
	Invalid             = storage.Invalid
)

// Class-prefixed aliases.
const (
	ClassUnknown             = storage.ClassUnknown
	ClassTransient           = storage.ClassTransient
	ClassTransientDependency = storage.ClassTransientDependency
	ClassRetryable           = storage.ClassRetryable
	ClassInvalid             = storage.ClassInvalid
	ClassInvalidInput        = storage.ClassInvalidInput
	ClassPermanent           = storage.ClassPermanent
	ClassNonRetryable        = storage.ClassNonRetryable
)

// Sentinel errors handlers can wrap (fmt.Errorf("...: %w", shoebox.ErrTransientDependency))
// to declare a failure class at dead-letter time.
var (
	ErrTransientDependency   = storage.ErrTransientDependency
	ErrInvalidInput          = storage.ErrInvalidInput
	ErrTransient             = storage.ErrTransient
	ErrRetryable             = storage.ErrRetryable
	ErrDependencyUnavailable = storage.ErrDependencyUnavailable
	ErrInvalid               = storage.ErrInvalid
	ErrPermanent             = storage.ErrPermanent
	ErrNonRetryable          = storage.ErrNonRetryable
)

// Classification helper aliases.
var (
	NormalizeFailureClass = storage.NormalizeFailureClass
	CanonicalizeClass     = storage.CanonicalizeFailureClass
	CanonicalizeFailure   = storage.CanonicalizeFailureClass
	FailureClassOf        = storage.FailureClassOf
	ClassifyError         = storage.ClassifyError
	WithFailureClass      = storage.WithFailureClass
	MarkTransient         = storage.MarkTransient
	MarkInvalidInput      = storage.MarkInvalidInput
	NewTransientError     = storage.NewTransientError
	NewInvalidInputError  = storage.NewInvalidInputError
	NewPermanentError     = storage.NewPermanentError
)

// ErrorClassifier is the canonical classifier function type.
type ErrorClassifier = broker.ErrorClassifier

// ErrorClassifierFunc is an alias for ErrorClassifier.
type ErrorClassifierFunc = broker.ErrorClassifier

// firstRootClassifier returns the first non-nil public classifier option. It is
// passed through to the broker, which coerces the various accepted func
// shapes.
func firstRootClassifier(opts ...any) any {
	for _, c := range opts {
		if c != nil {
			return c
		}
	}
	return nil
}

// DLQ returns a dead-letter queue manager backed by this Queue's store.
func (q *Queue) DLQ() *dlq.Manager {
	return dlq.NewManager(q.b.Store())
}

// NewDLQManager builds a dead-letter manager over any storage backend. It is
// the package-level constructor mirroring dlq.NewManager.
func NewDLQManager(store storage.Storage) *dlq.Manager {
	return dlq.NewManager(store)
}

// NewDLQ is an alias for NewDLQManager.
func NewDLQ(store storage.Storage) *dlq.Manager {
	return dlq.NewManager(store)
}

// DLQFromStore is an alias for NewDLQManager.
func DLQFromStore(store storage.Storage) *dlq.Manager {
	return dlq.NewManager(store)
}

// ReplayDLQByClass runs one class-filtered recovery round against queue's DLQ.
// See dlq.Manager.ReplayByFailureClass for the report semantics.
func (q *Queue) ReplayDLQByClass(ctx context.Context, queue string, class any, args ...any) (ReplayReport, error) {
	return q.DLQ().ReplayByFailureClass(ctx, queue, class, args...)
}

// ReplayDLQByFailureClass is the canonical alias of ReplayDLQByClass.
func (q *Queue) ReplayDLQByFailureClass(ctx context.Context, queue string, class any, args ...any) (ReplayReport, error) {
	return q.DLQ().ReplayByFailureClass(ctx, queue, class, args...)
}

// RecoverDLQ runs a recovery round, defaulting to transient dependency
// failures when no class is supplied.
func (q *Queue) RecoverDLQ(ctx context.Context, queue string, classes ...any) (ReplayReport, error) {
	return q.DLQ().Recover(ctx, queue, classes...)
}

// ReplayTransientDLQ replays only transient-dependency dead letters.
func (q *Queue) ReplayTransientDLQ(ctx context.Context, queue string, args ...any) (ReplayReport, error) {
	return q.DLQ().RecoverTransient(ctx, queue, args...)
}

// ReplayDLQIDs replays the given DLQ IDs and reports per-ID outcomes.
func (q *Queue) ReplayDLQIDs(ctx context.Context, queue string, ids any, rest ...any) (ReplayReport, error) {
	return q.DLQ().ReplayIDs(ctx, queue, ids, rest...)
}

// ListDLQByClass lists class-filtered dead-letter records.
func (q *Queue) ListDLQByClass(ctx context.Context, queue string, class any, limit ...int) ([]dlq.Record, error) {
	return q.DLQ().ListByClass(ctx, queue, class, limit...)
}
