package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Error codes of the platform error envelope.
const (
	CodeBadRequest           = "bad_request"
	CodeManifestInvalid      = "manifest_invalid"
	CodeAccessDenied         = "access_denied"
	CodeUnauthorized         = "unauthorized"
	CodeTokenExpired         = "token_expired"
	CodeNoProviderKey        = "no_provider_key"
	CodeBudgetExceeded       = "budget_exceeded"
	CodeAIDisabled           = "ai_disabled"
	CodeConcurrencyLimited   = "concurrency_limited"
	CodeForbidden            = "forbidden"
	CodeScopeMissing         = "scope_missing"
	CodeOutsideReach         = "outside_reach"
	CodeTokenKindUnsupported = "token_kind_unsupported"
	CodeModuleDisabled       = "module_disabled"
	CodeSeatLimit            = "seat_limit"
	CodeNotFound             = "not_found"
	CodeRepoNotConnected     = "repo_not_connected"
	CodeConflict             = "conflict"
	CodeLeaseHeld            = "lease_held"
	CodeLeaseLost            = "lease_lost"
	CodePlanStale            = "plan_stale"
	CodeRunNotRunning        = "run_not_running"
	CodeBranchNotAuthority   = "branch_not_authoritative"
	CodeRunIsDry             = "run_is_dry"
	CodePageLocked           = "page_locked"
	CodeLockedByOther        = "locked_by_other"
	CodeSlugTaken            = "slug_taken"
	CodeProductMismatch      = "product_mismatch"
	CodeRepoArchived         = "repo_archived"
	CodeExpiredToken         = "expired_token"
	CodePayloadTooLarge      = "payload_too_large"
	CodeUnsupportedMedia     = "unsupported_media_type"
	CodeRateLimited          = "rate_limited"
	CodeProviderError        = "provider_error"
	CodeLanguageNotEnabled   = "language_not_enabled"
	CodeSourceNotFound       = "source_not_found"
	CodeSourceNotVerbatim    = "source_not_verbatim"
	CodeSourcePending        = "source_pending_adoption"
	CodeTranslationTaken     = "translation_taken"
	CodeModelUnavailable     = "model_unavailable"
	CodeModelConflict        = "model_conflict"
	CodeBundleRequired       = "bundle_required"
	CodeContextTooLarge      = "context_too_large"
	CodeProviderBadRequest   = "provider_bad_request"
	CodeDraftNotFound        = "draft_not_found"
	CodeDraftNotOpen         = "draft_not_open"
	CodeDraftPageMismatch    = "draft_page_mismatch"
	CodeDraftNotParticipant  = "draft_not_participant"
)

// Reasons of a model_unavailable refusal (details.reason).
const (
	ModelReasonNotEnabled         = "not_enabled"
	ModelReasonNoKey              = "no_key"
	ModelReasonCatalogUnavailable = "catalog_unavailable"
)

// Sentinels matched by errors.Is against an *APIError.
var (
	ErrLeaseLost     = errors.New("run lease lost")
	ErrRunNotRunning = errors.New("run not running")
	ErrLeaseHeld     = errors.New("run lease held")
	ErrPlanStale     = errors.New("plan stale")
	ErrNotConnected  = errors.New("repository not connected")
	ErrUnauthorized  = errors.New("unauthorized")
)

// ErrorDetail is one entry of the envelope's details list.
type ErrorDetail struct {
	Path    string `json:"path,omitempty"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// LeaseHolder identifies the run holding a lease.
type LeaseHolder struct {
	RunID     string `json:"runId"`
	HeadSHA   string `json:"headSha"`
	ExpiresAt string `json:"expiresAt"`
}

// APIError is the decoded error envelope of a non-2xx response.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	Details    []ErrorDetail
	Fields     map[string]any
	Module     string
	RetryAfter int
	Holder     *LeaseHolder
	Method     string
	Path       string
	TokenKind  string
}

func (e *APIError) Error() string {
	msg := e.Message
	if msg == "" {
		msg = http.StatusText(e.StatusCode)
	}
	if len(e.Details) > 0 {
		parts := make([]string, 0, len(e.Details))
		for _, d := range e.Details {
			switch {
			case d.Path != "" && d.Message != "":
				parts = append(parts, d.Path+": "+d.Message)
			case d.Message != "":
				parts = append(parts, d.Message)
			}
		}
		if len(parts) > 0 && !strings.Contains(msg, parts[0]) {
			msg += " (" + strings.Join(parts, "; ") + ")"
		}
	}
	if extra := e.fieldSummary(); extra != "" && !strings.Contains(msg, extra) {
		msg += " (" + extra + ")"
	}
	if hint := e.hint(); hint != "" {
		msg += "; " + hint
	}
	if e.Code != "" {
		return fmt.Sprintf("%s [%d %s]", msg, e.StatusCode, e.Code)
	}
	return fmt.Sprintf("%s [%d]", msg, e.StatusCode)
}

// Field returns details.<key> of an object-shaped details envelope as a string.
func (e *APIError) Field(key string) string {
	switch v := e.Fields[key].(type) {
	case string:
		return v
	case nil:
		return ""
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	default:
		buf, err := json.Marshal(v)
		if err != nil {
			return ""
		}
		return string(buf)
	}
}

// Reason is details.reason of an object-shaped details envelope.
func (e *APIError) Reason() string { return e.Field("reason") }

// Param is details.param of an object-shaped details envelope.
func (e *APIError) Param() string { return e.Field("param") }

// Requested is details.requested of an object-shaped details envelope.
func (e *APIError) Requested() string { return e.Field("requested") }

func (e *APIError) fieldSummary() string {
	var parts []string
	if r := e.Requested(); r != "" {
		parts = append(parts, "model "+r)
	}
	if r := e.Reason(); r != "" {
		parts = append(parts, "reason: "+r)
	}
	if p := e.Param(); p != "" {
		parts = append(parts, "param: "+p)
	}
	return strings.Join(parts, ", ")
}

func (e *APIError) hint() string {
	switch e.Code {
	case CodeTokenExpired:
		if e.saysHowToRenew() {
			return ""
		}
		return RenewHint(e.TokenKind)
	case CodeRepoNotConnected:
		return "run `gravity setup` to connect this repository"
	case CodeModelUnavailable:
		switch e.Reason() {
		case ModelReasonNoKey:
			return "add the provider key in Gravity's AI settings, or choose another model with --model"
		case ModelReasonNotEnabled:
			return "enable the model in Gravity's AI settings, or choose another model with --model"
		case ModelReasonCatalogUnavailable:
			return "the model catalog is unreachable; retry later or pin an enabled model"
		}
		return "check Gravity's AI settings, or choose another model with --model"
	case CodeModelConflict:
		return "this run pass already uses another model; start a new run to change it"
	case CodeBundleRequired:
		return "the instructions bundle must be fetched before the first model call of a run pass"
	case CodeNoProviderKey:
		return "add an LLM provider key in Gravity's AI settings"
	case CodeBudgetExceeded:
		return "ask an organization admin to raise the cap in Gravity › AI usage"
	}
	if e.StatusCode == http.StatusUnauthorized && e.Code == "" {
		return "check the token or run `gravity login`"
	}
	return ""
}

func (e *APIError) saysHowToRenew() bool {
	for _, marker := range []string{"gravity login", "gravity ci setup", "CLI & tokens"} {
		if strings.Contains(e.Message, marker) {
			return true
		}
	}
	return false
}

// RenewHint says how to replace an expired or expiring token of the given kind; an unknown kind gets the generic advice.
func RenewHint(kind string) string {
	switch kind {
	case TokenKindRepo:
		return "run `gravity ci setup` to mint a new one, or mint one under CLI & tokens › Repo tokens in the app, then update the CI secret GRAVITY_REPO_TOKEN"
	case TokenKindUser:
		return "run `gravity login` to renew it"
	case TokenKindOrg:
		return "mint a new one under CLI & tokens in the app and replace the one in use"
	}
	return "run `gravity login`, or mint a new token under CLI & tokens in the app"
}

// Is matches the package sentinels by envelope code.
func (e *APIError) Is(target error) bool {
	switch target {
	case ErrLeaseLost:
		return e.Code == CodeLeaseLost
	case ErrRunNotRunning:
		return e.Code == CodeRunNotRunning
	case ErrLeaseHeld:
		return e.Code == CodeLeaseHeld
	case ErrPlanStale:
		return e.Code == CodePlanStale
	case ErrNotConnected:
		return e.Code == CodeRepoNotConnected
	case ErrUnauthorized:
		return e.StatusCode == http.StatusUnauthorized
	}
	return false
}

// IsAuth reports an authentication or authorization refusal that is not a license refusal.
func (e *APIError) IsAuth() bool {
	if e.Code == CodeModuleDisabled || e.Code == CodeSeatLimit || e.Code == CodeAIDisabled {
		return false
	}
	return e.StatusCode == http.StatusUnauthorized || e.StatusCode == http.StatusForbidden
}

// HasCode reports whether err carries an *APIError with the given envelope code.
func HasCode(err error, code string) bool {
	var e *APIError
	return errors.As(err, &e) && e.Code == code
}

// DraftRefused reports whether the platform refused the draftId of a request: the draft is gone, closed, of another page or not writable by this caller.
func DraftRefused(err error) bool {
	var e *APIError
	if !errors.As(err, &e) {
		return false
	}
	for _, code := range []string{CodeDraftNotFound, CodeDraftNotOpen, CodeDraftPageMismatch, CodeDraftNotParticipant} {
		if e.Code == code || e.Reason() == code {
			return true
		}
	}
	return false
}

// HaltsRun reports whether err must halt the whole run: no new task or pass starts, in-flight work is canceled, and the run is finished as failed.
func HaltsRun(err error) bool {
	return HasCode(err, CodeBudgetExceeded) || HasCode(err, CodeNoProviderKey) || HasCode(err, CodeAIDisabled)
}

// StopsRun reports whether err means the run must stop immediately without calling finish: a lost lease, an ended run or a rejected token.
func StopsRun(err error) bool {
	return errors.Is(err, ErrLeaseLost) || errors.Is(err, ErrRunNotRunning) || errors.Is(err, ErrUnauthorized)
}
