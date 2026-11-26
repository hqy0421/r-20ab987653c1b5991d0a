package dlq

import "github.com/adexaja/shoebox/internal/storage"

// FailureClass is the dlq-package view of storage.FailureClass.
type FailureClass = storage.FailureClass

// Re-exported classification type aliases.
type (
	Class                 = storage.Class
	Classification        = storage.Classification
	FailureClassification = storage.FailureClassification
	ErrorClass            = storage.ErrorClass
	ReplayReport          = storage.ReplayReport
	ReplayResult          = storage.ReplayResult
	RecoveryReport        = storage.RecoveryReport
	ReplaySummary         = storage.ReplaySummary
	ReplayOutcome         = storage.ReplayOutcome
	RecoverySummary       = storage.RecoverySummary
	BatchResult           = storage.BatchResult
	ReplayFailure         = storage.ReplayFailure
	ReplaySource          = storage.ReplaySource
	BatchClassReplayer    = storage.BatchClassReplayer
	ClassifiedError       = storage.ClassifiedError
)

// Canonical class constants.
const (
	Unknown             = storage.Unknown
	TransientDependency = storage.FailureClassTransientDependency
	InvalidInput        = storage.FailureClassInvalidInput
)

// Fully prefixed canonical constants.
const (
	FailureClassUnknown             = storage.FailureClassUnknown
	FailureClassTransientDependency = storage.FailureClassTransientDependency
	FailureClassInvalidInput        = storage.FailureClassInvalidInput
)

// Alternative class constant spellings.
const (
	Transient         = storage.Transient
	Retryable         = storage.Retryable
	TemporaryFailure  = storage.TemporaryFailure
	DependencyFailure = storage.DependencyFailure
	Invalid           = storage.Invalid
	Permanent         = storage.Permanent
	NonRetryable      = storage.NonRetryable
	Poison            = storage.Poison
)

// Class-prefixed spellings.
const (
	ClassUnknown             = storage.ClassUnknown
	ClassTransient           = storage.ClassTransient
	ClassTransientDependency = storage.ClassTransientDependency
	ClassDependency          = storage.ClassDependency
	ClassRetryable           = storage.ClassRetryable
	ClassTemporary           = storage.ClassTemporary
	ClassUnavailable         = storage.ClassUnavailable
	ClassInvalid             = storage.ClassInvalid
	ClassInvalidInput        = storage.ClassInvalidInput
	ClassPermanent           = storage.ClassPermanent
	ClassNonRetryable        = storage.ClassNonRetryable
	ClassNonReplayable       = storage.ClassNonReplayable
	ClassPoison              = storage.ClassPoison
)

// Sentinel errors.
var (
	ErrTransientDependency   = storage.ErrTransientDependency
	ErrInvalidInput          = storage.ErrInvalidInput
	ErrTransient             = storage.ErrTransient
	ErrRetryable             = storage.ErrRetryable
	ErrDependencyUnavailable = storage.ErrDependencyUnavailable
	ErrInvalid               = storage.ErrInvalid
	ErrPermanent             = storage.ErrPermanent
	ErrNonRetryable          = storage.ErrNonRetryable
	ErrPoisonMessage         = storage.ErrPoisonMessage
)

// Classification helper aliases.
var (
	NormalizeClass    = storage.NormalizeFailureClass
	NormalizeFailure  = storage.NormalizeFailureClass
	CanonicalizeClass = storage.CanonicalizeFailureClass
	Canonicalize      = storage.CanonicalizeFailureClass
	ClassOf           = storage.FailureClassOf
	FailureClassOf    = storage.FailureClassOf
	ClassifyError     = storage.ClassifyError
	Classify          = storage.Classify
	ResolveClass      = storage.ResolveFailureClass
	WithClass         = storage.WithFailureClass
	MarkTransient     = storage.MarkTransient
	MarkInvalidInput  = storage.MarkInvalidInput
)
