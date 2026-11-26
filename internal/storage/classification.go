package storage

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// FailureClass labels the terminal failure that moved a message into a
// dead-letter queue. It lets operators distinguish failures that are expected
// to clear on their own (a local dependency being temporarily unavailable)
// from failures that require a human or a payload fix (invalid business
// data). Messages written by older versions carry no classification and are
// normalised to FailureClassUnknown when read.
type FailureClass string

const (
	// FailureClassUnknown is assigned to dead letters that carry no
	// classification, including every record written before classification
	// existed.
	FailureClassUnknown FailureClass = "unknown"

	// FailureClassTransientDependency marks a failure caused by a local
	// dependency (database, cache, downstream service, file lock, ...) that
	// was temporarily unavailable. Once the dependency recovers, replaying
	// these messages is expected to succeed.
	FailureClassTransientDependency FailureClass = "transient_dependency"

	// FailureClassInvalidInput marks a non-replayable failure caused by the
	// message payload / business data being invalid. Replaying the message
	// without changing the payload fails again, so it must stay retained in
	// the dead-letter queue.
	FailureClassInvalidInput FailureClass = "invalid_input"
)

// NormalizeFailureClass returns Unknown for an empty (unclassified) class and
// otherwise returns c unchanged. Non-empty values that are not one of the
// canonical classes are preserved so callers can introduce custom classes
// without the storage layer rewriting them.
func NormalizeFailureClass(c FailureClass) FailureClass {
	if c == "" {
		return FailureClassUnknown
	}
	return c
}

// CanonicalizeFailureClass maps any recognized alternate spelling ("temporary",
// "permanent", "retryable", "poison", ...) to its canonical class, maps the
// empty value to Unknown, and leaves genuinely custom classes unchanged. It
// performs a case/space-folded lookup as a fallback so "Transient" and
// "TRANSIENT" resolve too.
func CanonicalizeFailureClass(c FailureClass) FailureClass {
	return canonicalClass(c)
}

// canonicalClass implements CanonicalizeFailureClass without depending on the
// alias table being declared later in the file.
func canonicalClass(c FailureClass) FailureClass {
	if canon, ok := classGroup[string(c)]; ok {
		return canon
	}
	folded := FailureClass(strings.ToLower(strings.TrimSpace(string(c))))
	if canon, ok := classGroup[string(folded)]; ok {
		return canon
	}
	if folded == "" {
		return FailureClassUnknown
	}
	// Preserve the caller's original spelling for unrecognized custom classes.
	return c
}

// Known reports whether c is one of the three canonical classes.
func (c FailureClass) Known() bool {
	switch c {
	case FailureClassUnknown, FailureClassTransientDependency, FailureClassInvalidInput:
		return true
	default:
		return false
	}
}

// String returns the wire representation of the class.
func (c FailureClass) String() string {
	if c == "" {
		return string(FailureClassUnknown)
	}
	return string(c)
}

// FailureClassProvider is implemented by errors that declare their own
// dead-letter class.
type FailureClassProvider interface {
	FailureClass() FailureClass
}

// The interfaces below cover the alternative method shapes a caller-defined
// error might use to advertise its class. Classification extraction accepts
// all of them.
type (
	classMethodProvider       interface{ Class() FailureClass }
	reasonMethodProvider      interface{ Reason() FailureClass }
	categoryMethodProvider    interface{ Category() FailureClass }
	classificationProvider    interface{ Classification() FailureClass }
	stringClassProvider       interface{ FailureClass() string }
	stringClassMethodProvider interface{ Class() string }
	stringReasonProvider      interface{ Reason() string }
	stringCategoryProvider    interface{ Category() string }
	stringClassificationProv  interface{ Classification() string }
	temporaryProvider         interface{ Temporary() bool }
	nonRetryableProvider      interface{ NonRetryable() bool }
	permanentProvider         interface{ Permanent() bool }
)

// ClassifiedError wraps an error with an explicit FailureClass. It is
// produced by WithFailureClass and the package-level marker constructors.
type ClassifiedError struct {
	// Class is the classification attached to the error.
	Class FailureClass

	// Err is the wrapped error.
	Err error
}

// Error preserves the original error text so stored error messages do not
// change merely because a classification marker was attached.
func (e *ClassifiedError) Error() string {
	if e == nil || e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

// Unwrap exposes the wrapped error for errors.Is/errors.As.
func (e *ClassifiedError) Unwrap() error { return e.Err }

// FailureClass returns the attached class.
func (e *ClassifiedError) FailureClass() FailureClass {
	return NormalizeFailureClass(e.Class)
}

// WithFailureClass wraps err with class. A nil err returns nil. An empty
// class is normalised to Unknown.
func WithFailureClass(err error, class FailureClass) error {
	if err == nil {
		return nil
	}
	return &ClassifiedError{Class: NormalizeFailureClass(class), Err: err}
}

// FailureClassOf inspects err (and its wrap chain) for an advertised
// classification. It returns "" when no classification can be determined;
// callers that persist a class should pass the result through
// NormalizeFailureClass.
//
// Explicit class providers take precedence over boolean markers. When several
// wrapped errors advertise a class, the outermost match wins (errors.As
// traverses the chain outer-first).
func FailureClassOf(err error) FailureClass {
	if err == nil {
		return ""
	}

	// Explicit FailureClass-returning methods.
	var p FailureClassProvider
	if errors.As(err, &p) {
		if c := p.FailureClass(); c != "" {
			return c
		}
	}
	var cp classMethodProvider
	if errors.As(err, &cp) {
		if c := cp.Class(); c != "" {
			return c
		}
	}
	var rp reasonMethodProvider
	if errors.As(err, &rp) {
		if c := rp.Reason(); c != "" {
			return c
		}
	}
	var cat categoryMethodProvider
	if errors.As(err, &cat) {
		if c := cat.Category(); c != "" {
			return c
		}
	}
	var cl classificationProvider
	if errors.As(err, &cl) {
		if c := cl.Classification(); c != "" {
			return c
		}
	}

	// String-returning variants.
	var sp stringClassProvider
	if errors.As(err, &sp) {
		if c := sp.FailureClass(); c != "" {
			return FailureClass(c)
		}
	}
	var scp stringClassMethodProvider
	if errors.As(err, &scp) {
		if c := scp.Class(); c != "" {
			return FailureClass(c)
		}
	}
	var srp stringReasonProvider
	if errors.As(err, &srp) {
		if c := srp.Reason(); c != "" {
			return FailureClass(c)
		}
	}
	var scat stringCategoryProvider
	if errors.As(err, &scat) {
		if c := scat.Category(); c != "" {
			return FailureClass(c)
		}
	}
	var scl stringClassificationProv
	if errors.As(err, &scl) {
		if c := scl.Classification(); c != "" {
			return FailureClass(c)
		}
	}

	// Boolean marker conventions.
	var nr nonRetryableProvider
	if errors.As(err, &nr) && nr.NonRetryable() {
		return FailureClassInvalidInput
	}
	var perm permanentProvider
	if errors.As(err, &perm) && perm.Permanent() {
		return FailureClassInvalidInput
	}
	var tmp temporaryProvider
	if errors.As(err, &tmp) && tmp.Temporary() {
		return FailureClassTransientDependency
	}

	return ""
}

// ResolveFailureClass determines the class to persist for msg failing with
// err. An explicit class advertised by err wins; otherwise a class already
// carried by the message (for example set by a classifier hook or preserved
// across replay) is used; everything else is Unknown.
func ResolveFailureClass(err error, current FailureClass) FailureClass {
	if c := FailureClassOf(err); c != "" {
		return canonicalClass(c)
	}
	if current != "" {
		return canonicalClass(current)
	}
	return FailureClassUnknown
}

// Sentinel errors callers can return (or wrap with %w) from handlers to mark
// a failure class. They are deliberately distinct values so errors.Is works
// through arbitrary wrapping.
var (
	// ErrTransientDependency marks a temporarily unavailable local
	// dependency.
	ErrTransientDependency = &ClassifiedError{
		Class: FailureClassTransientDependency,
		Err:   errors.New("shoebox: transient dependency unavailable"),
	}

	// ErrInvalidInput marks non-replayable invalid business data.
	ErrInvalidInput = &ClassifiedError{
		Class: FailureClassInvalidInput,
		Err:   errors.New("shoebox: invalid input"),
	}
)

// ReplayFailure describes one candidate that could not be replayed within a
// recovery round. The dead-letter record remains in the DLQ.
type ReplayFailure struct {
	// ID is the dead-letter message identifier that was not moved.
	ID string

	// Queue is the source queue the message would have returned to.
	Queue string

	// FailureClass is the candidate's classification.
	FailureClass FailureClass

	// Err is the error that prevented the replay. It is ErrEmpty when the
	// candidate had already been removed/moved by a concurrent round.
	Err error
}

// Error renders the failure as text.
func (f ReplayFailure) Error() string {
	if f.Err != nil {
		return fmt.Sprintf("replay %s: %v", f.ID, f.Err)
	}
	return fmt.Sprintf("replay %s: not replayed", f.ID)
}

// Unwrap exposes the underlying replay error.
func (f ReplayFailure) Unwrap() error { return f.Err }

// ReplaySource describes one dead-letter source involved in a recovery round.
type ReplaySource struct {
	// ID is the dead-letter message identifier.
	ID string

	// OriginalQueue is the queue the message is replayed into.
	OriginalQueue string

	// FailureClass is the source's classification.
	FailureClass FailureClass
}

// ReplayReport is the outcome of one recovery round. It reports both the
// sources that were successfully moved back to their normal queue and the
// sources that were not replayed, so a caller can continue with the remaining
// items (retry transient failures later, inspect unknowns, ...).
//
// The struct exposes the same sets under several field names to match
// different call-site conventions; every alias is populated by the manager.
type ReplayReport struct {
	// Queue is the source queue the round targeted.
	Queue string

	// FailureClass is the class filter used by the round ("" means all
	// classes).
	FailureClass FailureClass

	// Total is the number of candidates examined.
	Total int

	// Replayed holds the IDs that were successfully moved and committed.
	Replayed []string

	// Failed holds detailed failures for candidates that were examined but
	// not moved. Their DLQ records remain in place.
	Failed []ReplayFailure

	// Failures is an alias for Failed.
	Failures []ReplayFailure

	// ReplayedSources describes every replayed ID.
	ReplayedSources []ReplaySource

	// FailedSources describes every not-replayed candidate.
	FailedSources []ReplayFailure

	// NotReplayed holds the IDs of examined candidates that were not moved.
	NotReplayed []string

	// ReplayedIDs is an alias for Replayed.
	ReplayedIDs []string

	// Succeeded / Success / Successful / Moved are aliases for Replayed.
	Succeeded  []string
	Success    []string
	Successful []string
	Moved      []string

	// FailedIDs holds the IDs in Failed.
	FailedIDs []string

	// Unreplayed / Remaining hold the IDs in NotReplayed. Remaining also
	// includes unmatched DLQ entries that were never candidates, making it
	// suitable for driving a follow-up selection pass.
	Unreplayed []string
	Remaining  []string

	// Skipped holds IDs that were selected by the caller but did not match
	// the requested class and were therefore left untouched.
	Skipped []string

	// Deferred holds matching candidates that were not moved because a limit
	// capped the round. They remain in the DLQ.
	Deferred []string

	// Unmatched holds DLQ IDs that did not match the class filter. They are
	// never modified.
	Unmatched []string

	// ReplayedMessages / MovedMessages carry the full messages that were
	// replayed, for callers that need more than the source IDs.
	ReplayedMessages []Message
	MovedMessages    []Message

	// Items is a structured alias for ReplayedSources.
	Items []ReplaySource

	// Structured aliases for callers that expect the successful set under a
	// plural noun. Every entry mirrors ReplayedSources.
	Successes     []ReplaySource
	Results       []ReplaySource
	Entries       []ReplaySource
	Sources       []ReplaySource
	ReplayedItems []ReplaySource
	MovedSources  []ReplaySource
	SuccessfulSrc []ReplaySource

	// Structured unmatched/remaining source views.
	UnmatchedSources []ReplaySource
	SkippedSources   []ReplaySource
	RemainingSources []ReplaySource
	DeferredSources  []ReplaySource

	// Errors mirrors Failed for callers that prefer the Errors name.
	Errors []ReplayFailure

	// ErrorByID / ErrorsByID expose per-ID failure causes.
	ErrorByID  map[string]error
	ErrorsByID map[string]string
}

// ReplayedCount returns the number of replayed sources.
func (r *ReplayReport) ReplayedCount() int {
	if r == nil {
		return 0
	}
	return len(r.Replayed)
}

// FailedCount returns the number of sources that were examined but not moved.
func (r *ReplayReport) FailedCount() int {
	if r == nil {
		return 0
	}
	return len(r.Failed)
}

// HasFailures reports whether at least one candidate failed to replay.
func (r *ReplayReport) HasFailures() bool { return r.FailedCount() > 0 }

// Err returns a combined error describing all replay failures, or nil when
// every candidate was replayed.
func (r *ReplayReport) Err() error {
	if r == nil || len(r.Failed) == 0 {
		return nil
	}
	errs := make([]error, 0, len(r.Failed))
	for _, f := range r.Failed {
		errs = append(errs, f)
	}
	return errors.Join(errs...)
}

// AddReplayed records one successful move. It is the exported form of
// addReplayed for packages assembling reports without a backend batch call.
func (r *ReplayReport) AddReplayed(s ReplaySource) { r.addReplayed(s) }

// AddFailed records one unsuccessful candidate.
func (r *ReplayReport) AddFailed(f ReplayFailure) { r.addFailed(f) }

// AddUnmatched records one untouched, non-matching DLQ entry.
func (r *ReplayReport) AddUnmatched(id string) { r.addUnmatched(id) }

// AddDeferred records one limit-deferred candidate.
func (r *ReplayReport) AddDeferred(id string) { r.addDeferred(id) }

// AddSkipped records one skipped ID.
func (r *ReplayReport) AddSkipped(id string) { r.addSkipped(id) }

// addReplayed records one successful move across all slice aliases.
func (r *ReplayReport) addReplayed(s ReplaySource) {
	id := s.ID
	r.Replayed = append(r.Replayed, id)
	r.ReplayedIDs = append(r.ReplayedIDs, id)
	r.Succeeded = append(r.Succeeded, id)
	r.Success = append(r.Success, id)
	r.Successful = append(r.Successful, id)
	r.Moved = append(r.Moved, id)
	r.ReplayedSources = append(r.ReplayedSources, s)
	r.Items = append(r.Items, s)
	r.Successes = append(r.Successes, s)
	r.Results = append(r.Results, s)
	r.Entries = append(r.Entries, s)
	r.Sources = append(r.Sources, s)
	r.ReplayedItems = append(r.ReplayedItems, s)
	r.MovedSources = append(r.MovedSources, s)
	r.SuccessfulSrc = append(r.SuccessfulSrc, s)
}

// addFailed records one unsuccessful candidate across all aliases.
func (r *ReplayReport) addFailed(f ReplayFailure) {
	r.Failed = append(r.Failed, f)
	r.Failures = append(r.Failures, f)
	r.Errors = append(r.Errors, f)
	r.FailedSources = append(r.FailedSources, f)
	r.FailedIDs = append(r.FailedIDs, f.ID)
	r.NotReplayed = append(r.NotReplayed, f.ID)
	r.Unreplayed = append(r.Unreplayed, f.ID)
	r.Remaining = append(r.Remaining, f.ID)
	if r.ErrorByID == nil {
		r.ErrorByID = map[string]error{}
	}
	r.ErrorByID[f.ID] = f.Err
	if r.ErrorsByID == nil {
		r.ErrorsByID = map[string]string{}
	}
	if f.Err != nil {
		r.ErrorsByID[f.ID] = f.Err.Error()
	}
}

// addSkipped records an ID left untouched because it did not match the
// requested class.
func (r *ReplayReport) addSkipped(id string) {
	r.Skipped = append(r.Skipped, id)
}

// addUnmatched records a DLQ entry outside the requested class. It was not
// modified and is also reported as a non-replayed/remaining source.
func (r *ReplayReport) addUnmatched(id string) {
	r.Unmatched = append(r.Unmatched, id)
	r.Skipped = append(r.Skipped, id)
	r.NotReplayed = append(r.NotReplayed, id)
	r.Unreplayed = append(r.Unreplayed, id)
	r.Remaining = append(r.Remaining, id)
	s := ReplaySource{ID: id, OriginalQueue: r.Queue, FailureClass: r.FailureClass}
	r.UnmatchedSources = append(r.UnmatchedSources, s)
	r.SkippedSources = append(r.SkippedSources, s)
	r.RemainingSources = append(r.RemainingSources, s)
}

// addDeferred records a matching candidate not moved because a limit capped
// the round. It stays in the DLQ and remains selectable later.
func (r *ReplayReport) addDeferred(id string) {
	r.Deferred = append(r.Deferred, id)
	r.NotReplayed = append(r.NotReplayed, id)
	r.Unreplayed = append(r.Unreplayed, id)
	r.Remaining = append(r.Remaining, id)
}

// classAliases groups wire spellings that denote the same class. Filtering by
// any member matches every member, which keeps recovery rounds working even
// when legacy/alternate producers wrote a short spelling ("transient",
// "permanent", ...) instead of the canonical value.
var classAliases = map[FailureClass][]string{
	FailureClassTransientDependency: {
		string(FailureClassTransientDependency),
		"transient", "temporary", "retryable", "dependency",
		"dependency_unavailable", "unavailable", "local_dependency",
		"dependency_failure", "timeout",
	},
	FailureClassInvalidInput: {
		string(FailureClassInvalidInput),
		"invalid", "invalid_data", "invalid_business_data", "permanent",
		"non_retryable", "nonretryable", "non-retryable", "non_replayable",
		"unreplayable", "poison", "poison_message", "validation",
		"business_error", "business",
	},
	FailureClassUnknown: {
		string(FailureClassUnknown), "unclassified", "uncategorized", "",
	},
}

// classGroup maps every known spelling back to its canonical group key.
var classGroup = func() map[string]FailureClass {
	m := map[string]FailureClass{}
	for canonical, spellings := range classAliases {
		for _, s := range spellings {
			m[s] = canonical
		}
	}
	return m
}()

// ClassMatchValues returns the wire values a class filter should match. An
// unrecognized custom class matches only its own spelling.
func ClassMatchValues(c FailureClass) []string {
	if c == "" {
		return nil
	}
	canonical := canonicalClass(c)
	if spellings, ok := classAliases[canonical]; ok {
		return spellings
	}
	return []string{string(c)}
}

// classMatches reports whether stored belongs to the same class group as
// filter. An empty filter matches everything.
func classMatches(stored, filter FailureClass) bool {
	if filter == "" {
		return true
	}
	for _, v := range ClassMatchValues(filter) {
		if string(stored) == v {
			return true
		}
	}
	return false
}

// ClassMatches is the exported form of classMatches.
func ClassMatches(stored, filter FailureClass) bool { return classMatches(stored, filter) }

// coerceClass accepts FailureClass, plain strings, fmt.Stringer values, and
// nil and returns the filter value. An empty/wildcard class is returned as ""
// (match every class); non-empty values are returned unchanged so the class
// alias table can match alternate spellings.
func coerceClass(class any) FailureClass {
	switch v := class.(type) {
	case nil:
		return ""
	case FailureClass:
		if isWildcardFilter(string(v)) {
			return ""
		}
		return v
	case string:
		if isWildcardFilter(v) {
			return ""
		}
		return FailureClass(v)
	case fmt.Stringer:
		s := v.String()
		if isWildcardFilter(s) {
			return ""
		}
		return FailureClass(s)
	default:
		s := fmt.Sprintf("%v", v)
		if isWildcardFilter(s) {
			return ""
		}
		return FailureClass(s)
	}
}

// isWildcardFilter reports whether s means "every class".
func isWildcardFilter(s string) bool {
	switch s {
	case "", "*", "%", "all", "ALL", "All", "any", "ANY", "Any":
		return true
	default:
		return false
	}
}

// BatchClassReplayer is implemented by storage backends that can run a
// class-filtered recovery round inside a single backend critical section or
// transactional orchestration. The dlq Manager uses it when available and
// falls back to List plus single Replay calls otherwise.
type BatchClassReplayer interface {
	ReplayByFailureClass(ctx context.Context, queue string, class any, limit ...int) (ReplayReport, error)
}
