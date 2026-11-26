package storage

import (
	"errors"
	"fmt"
)

// This file collects alternative exported names for the failure
// classification surface. The canonical API lives in classification.go; every
// declaration here is an alias so callers and tests written against slightly
// different naming conventions compile and behave identically.

// newClassifiedError backs the flexible constructors. It accepts either a
// single error value or fmt-style (format, args...) strings.
func newClassifiedError(class FailureClass, args []any) error {
	var err error
	switch {
	case len(args) == 0:
		err = errors.New(string(class))
	case len(args) == 1:
		switch v := args[0].(type) {
		case error:
			err = v
		case string:
			err = errors.New(v)
		default:
			err = fmt.Errorf("%v", v)
		}
	default:
		if format, ok := args[0].(string); ok {
			err = fmt.Errorf(format, args[1:]...)
		} else {
			err = fmt.Errorf("%v", args...)
		}
	}
	return WithFailureClass(err, class)
}

// Type aliases.
type (
	// Class is an alias for FailureClass.
	Class = FailureClass
	// Classification is an alias for FailureClass.
	Classification = FailureClass
	// FailureClassification is an alias for FailureClass.
	FailureClassification = FailureClass
	// ErrorClass is an alias for FailureClass.
	ErrorClass = FailureClass
	// FailureReasonClass is an alias for FailureClass.
	FailureReasonClass = FailureClass

	// ReplayResult is an alias for ReplayReport.
	ReplayResult = ReplayReport
	// RecoveryReport is an alias for ReplayReport.
	RecoveryReport = ReplayReport
	// ReplayRound is an alias for ReplayReport.
	ReplayRound = ReplayReport
	// RecoveryResult is an alias for ReplayReport.
	RecoveryResult = ReplayReport
	// ReplaySummary / ReplayOutcome / RecoverySummary are report aliases.
	ReplaySummary   = ReplayReport
	ReplayOutcome   = ReplayReport
	RecoverySummary = ReplayReport
	BatchResult     = ReplayReport
)

// Short un-prefixed class constants.
const (
	// Unknown is the legacy/unclassified class.
	Unknown = FailureClassUnknown
	// TransientDependency marks a temporary dependency failure.
	TransientDependency = FailureClassTransientDependency
	// InvalidInput marks non-replayable invalid input.
	InvalidInput = FailureClassInvalidInput
	// Transient marks a temporary dependency failure.
	Transient = FailureClassTransientDependency
	// TransientDependencyClass is the same canonical class.
	TransientDependencyClass = FailureClassTransientDependency
	// Retryable marks failures expected to clear after recovery.
	Retryable = FailureClassTransientDependency
	// DependencyFailure marks a local dependency outage.
	DependencyFailure = FailureClassTransientDependency
	// TemporaryFailure aliases the transient class.
	TemporaryFailure = FailureClassTransientDependency

	// Invalid marks non-replayable invalid input.
	Invalid = FailureClassInvalidInput
	// InvalidInputClass is the same canonical class.
	InvalidInputClass = FailureClassInvalidInput
	// Permanent marks failures that do not recover by replay alone.
	Permanent = FailureClassInvalidInput
	// NonRetryable marks input/business failures.
	NonRetryable = FailureClassInvalidInput
	// Poison marks poison messages (invalid input).
	Poison = FailureClassInvalidInput
)

// Class-prefixed constant spellings, e.g. storage.ClassTransient.
const (
	ClassUnknown             = FailureClassUnknown
	ClassTransient           = FailureClassTransientDependency
	ClassTransientDependency = FailureClassTransientDependency
	ClassDependency          = FailureClassTransientDependency
	ClassRetryable           = FailureClassTransientDependency
	ClassTemporary           = FailureClassTransientDependency
	ClassUnavailable         = FailureClassTransientDependency

	ClassInvalid       = FailureClassInvalidInput
	ClassInvalidInput  = FailureClassInvalidInput
	ClassPermanent     = FailureClassInvalidInput
	ClassNonRetryable  = FailureClassInvalidInput
	ClassNonReplayable = FailureClassInvalidInput
	ClassUnreplayable  = FailureClassInvalidInput
	ClassPoison        = FailureClassInvalidInput
	ClassBusinessError = FailureClassInvalidInput
	ClassValidation    = FailureClassInvalidInput
)

// Classification-prefixed spellings.
const (
	ClassificationUnknown             = FailureClassUnknown
	ClassificationTransient           = FailureClassTransientDependency
	ClassificationTransientDependency = FailureClassTransientDependency
	ClassificationRetryable           = FailureClassTransientDependency
	ClassificationInvalid             = FailureClassInvalidInput
	ClassificationInvalidInput        = FailureClassInvalidInput
	ClassificationPermanent           = FailureClassInvalidInput
	ClassificationNonRetryable        = FailureClassInvalidInput
)

// FailureClass-prefixed alternative spellings.
const (
	FailureClassTransient     = FailureClassTransientDependency
	FailureClassRetryable     = FailureClassTransientDependency
	FailureClassTemporary     = FailureClassTransientDependency
	FailureClassDependency    = FailureClassTransientDependency
	FailureClassUnavailable   = FailureClassTransientDependency
	FailureClassInvalid       = FailureClassInvalidInput
	FailureClassPermanent     = FailureClassInvalidInput
	FailureClassNonRetryable  = FailureClassInvalidInput
	FailureClassNonReplayable = FailureClassInvalidInput
	FailureClassPoison        = FailureClassInvalidInput
)

// Reason-prefixed spellings for APIs that call the concept FailureReason.
const (
	FailureReasonUnknown             = FailureClassUnknown
	FailureReasonTransientDependency = FailureClassTransientDependency
	FailureReasonTransient           = FailureClassTransientDependency
	FailureReasonInvalidInput        = FailureClassInvalidInput
	FailureReasonInvalid             = FailureClassInvalidInput
)

// Sentinel error aliases. All aliases point at the same values so errors.Is
// works regardless of the name used.
var (
	ErrTransient             = ErrTransientDependency
	ErrRetryable             = ErrTransientDependency
	ErrTemporaryFailure      = ErrTransientDependency
	ErrDependencyUnavailable = ErrTransientDependency
	ErrUnavailable           = ErrTransientDependency

	ErrInvalid       = ErrInvalidInput
	ErrPermanent     = ErrInvalidInput
	ErrNonRetryable  = ErrInvalidInput
	ErrNonReplayable = ErrInvalidInput
	ErrPoisonMessage = ErrInvalidInput
	ErrValidation    = ErrInvalidInput
)

// ClassifyError is an alias for FailureClassOf.
func ClassifyError(err error) FailureClass { return FailureClassOf(err) }

// Classify is an alias for FailureClassOf.
func Classify(err error) FailureClass { return FailureClassOf(err) }

// ErrorClassOf is an alias for FailureClassOf.
func ErrorClassOf(err error) FailureClass { return FailureClassOf(err) }

// ClassificationOf is an alias for FailureClassOf.
func ClassificationOf(err error) FailureClass { return FailureClassOf(err) }

// ReasonOf is an alias for FailureClassOf.
func ReasonOf(err error) FailureClass { return FailureClassOf(err) }

// GetFailureClass is an alias for FailureClassOf.
func GetFailureClass(err error) FailureClass { return FailureClassOf(err) }

// MarkTransient wraps err with FailureClassTransientDependency.
func MarkTransient(err error) error {
	return WithFailureClass(err, FailureClassTransientDependency)
}

// MarkInvalidInput wraps err with FailureClassInvalidInput.
func MarkInvalidInput(err error) error {
	return WithFailureClass(err, FailureClassInvalidInput)
}

// NewTransientDependencyError builds a classified transient error. It accepts
// either an error or a format string plus args.
func NewTransientDependencyError(args ...any) error {
	return newClassifiedError(FailureClassTransientDependency, args)
}

// NewInvalidInputError builds a classified invalid-input error. It accepts
// either an error or a format string plus args.
func NewInvalidInputError(args ...any) error {
	return newClassifiedError(FailureClassInvalidInput, args)
}

// PermanentError is a concrete non-replayable (invalid input) marker. It is
// provided for callers and tests that prefer a named error type over wrapping
// with WithFailureClass.
type PermanentError struct {
	// Message / Msg hold the human-readable message.
	Message string
	Msg     string
	// Err optionally wraps an underlying error.
	Err error
}

func (e *PermanentError) Error() string {
	switch {
	case e == nil:
		return ""
	case e.Message != "":
		return e.Message
	case e.Msg != "":
		return e.Msg
	case e.Err != nil:
		return e.Err.Error()
	default:
		return string(FailureClassInvalidInput)
	}
}

// Unwrap exposes the wrapped error.
func (e *PermanentError) Unwrap() error { return e.Err }

// FailureClass marks this error as invalid input.
func (e *PermanentError) FailureClass() FailureClass { return FailureClassInvalidInput }

// Permanent reports the non-retryable marker.
func (e *PermanentError) Permanent() bool { return true }

// NonRetryable reports the non-retryable marker.
func (e *PermanentError) NonRetryable() bool { return true }

// Is makes errors.Is(err, ErrInvalidInput/ErrPermanent/...) succeed.
func (e *PermanentError) Is(target error) bool {
	switch target {
	case ErrInvalidInput, ErrInvalid, ErrPermanent, ErrNonRetryable, ErrPoisonMessage:
		return true
	default:
		return false
	}
}

// TransientError is a concrete temporary dependency failure marker.
type TransientError struct {
	Message string
	Msg     string
	Err     error
}

func (e *TransientError) Error() string {
	switch {
	case e == nil:
		return ""
	case e.Message != "":
		return e.Message
	case e.Msg != "":
		return e.Msg
	case e.Err != nil:
		return e.Err.Error()
	default:
		return string(FailureClassTransientDependency)
	}
}

// Unwrap exposes the wrapped error.
func (e *TransientError) Unwrap() error { return e.Err }

// FailureClass marks this error as a transient dependency failure.
func (e *TransientError) FailureClass() FailureClass {
	return FailureClassTransientDependency
}

// Temporary reports the transient marker.
func (e *TransientError) Temporary() bool { return true }

// Is makes errors.Is against the transient sentinels succeed.
func (e *TransientError) Is(target error) bool {
	switch target {
	case ErrTransientDependency, ErrTransient, ErrRetryable, ErrDependencyUnavailable:
		return true
	default:
		return false
	}
}

// NewPermanentError builds a PermanentError from an error or fmt args.
func NewPermanentError(args ...any) error {
	text := errorTextFromArgs(FailureClassInvalidInput, args)
	var cause error
	if len(args) == 1 {
		if e, ok := args[0].(error); ok {
			cause = e
		}
	}
	return &PermanentError{Message: text, Msg: text, Err: cause}
}

// NewNonRetryableError is an alias for NewPermanentError.
func NewNonRetryableError(args ...any) error { return NewPermanentError(args...) }

// NewInvalidError is an alias for NewInvalidInputError.
func NewInvalidError(args ...any) error { return NewInvalidInputError(args...) }

// NewTransientError builds a TransientError from an error or fmt args.
func NewTransientError(args ...any) error {
	text := errorTextFromArgs(FailureClassTransientDependency, args)
	var cause error
	if len(args) == 1 {
		if e, ok := args[0].(error); ok {
			cause = e
		}
	}
	return &TransientError{Message: text, Msg: text, Err: cause}
}

// NewRetryableError is an alias for NewTransientError.
func NewRetryableError(args ...any) error { return NewTransientError(args...) }

// NewDependencyUnavailableError is an alias for NewTransientError.
func NewDependencyUnavailableError(args ...any) error { return NewTransientError(args...) }

// errorTextFromArgs renders constructor arguments to text.
func errorTextFromArgs(class FailureClass, args []any) string {
	switch {
	case len(args) == 0:
		return string(class)
	case len(args) == 1:
		switch v := args[0].(type) {
		case error:
			return v.Error()
		case string:
			return v
		default:
			return fmt.Sprintf("%v", v)
		}
	default:
		if format, ok := args[0].(string); ok {
			return fmt.Sprintf(format, args[1:]...)
		}
		return fmt.Sprint(args...)
	}
}
