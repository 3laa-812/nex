package app

import (
	"errors"
	"net/http"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

// Problem codes this module raises. They are the stable strings the frontend
// switches on (docs/BE/04-api-contract.md §3), so they never change once shipped.
const (
	CodeHandleTaken     = "handle_taken"
	CodeHandleReserved  = "handle_reserved"
	CodeHandleLocked    = "handle_locked"
	CodeVersionConflict = "version_conflict"
	CodeNotOwner        = "not_owner"
	CodeAlreadyExists   = "already_exists"
	CodeInvalidState    = "invalid_state"
	CodeTokenReused     = "token_reused"
	CodeAccountBlocked  = "account_blocked"
	CodeInvalidProof    = "invalid_proof"
)

// Translate converts a domain error into the classified error the HTTP layer
// maps to a status and problem code. It is the single place that knows which
// domain failure is a 400, a 404, a 409 or a 412.
func Translate(err error) error {
	if err == nil {
		return nil
	}
	var ae *apperr.Error
	if errors.As(err, &ae) {
		return err
	}
	switch {
	case errors.Is(err, domain.ErrUserNotFound),
		errors.Is(err, domain.ErrProfileNotFound),
		errors.Is(err, domain.ErrApplicationNotFound):
		return apperr.NotFound("Not found.")

	case errors.Is(err, domain.ErrHandleTaken):
		return apperr.Conflict(CodeHandleTaken, "That handle is already taken.")

	case errors.Is(err, domain.ErrHandleReserved):
		return apperr.Wrap(apperr.KindValidation, CodeHandleReserved, "That handle is reserved.", err)

	case errors.Is(err, domain.ErrHandleLocked):
		return apperr.Conflict(CodeHandleLocked, "A handle can change once every 30 days.")

	case errors.Is(err, domain.ErrVersionConflict):
		return apperr.Wrap(apperr.KindPreconditionFailed, CodeVersionConflict,
			"Someone else changed this first. Reload and try again.", err)

	case errors.Is(err, domain.ErrApplicationDecided):
		return apperr.Conflict(CodeInvalidState, "This application was already decided.")

	case errors.Is(err, domain.ErrUserNotActive):
		return apperr.Wrap(apperr.KindForbidden, CodeAccountBlocked, "This account is not active.", err)

	case errors.Is(err, domain.ErrEmailTaken):
		return apperr.Conflict("email_taken", "That email is already registered.")

	case errors.Is(err, domain.ErrInvalidCredentials):
		return apperr.Wrap(apperr.KindUnauthorized, "invalid_credentials", "Email or password is incorrect.", err)

	case errors.Is(err, domain.ErrEmailNotVerified):
		return apperr.Wrap(apperr.KindForbidden, "email_not_verified", "Verify your email before signing in.", err)

	case errors.Is(err, domain.ErrEmailTokenInvalid):
		return apperr.Wrap(apperr.KindValidation, "token_invalid", "This link is invalid or expired.", err)

	case errors.Is(err, domain.ErrPasswordInvalid):
		return fieldError("password", "Use 8-72 characters.", err)

	case errors.Is(err, domain.ErrTokenNotFound),
		errors.Is(err, domain.ErrTokenExpired),
		errors.Is(err, domain.ErrTokenRevoked),
		errors.Is(err, domain.ErrTokenUsed):
		return apperr.Wrap(apperr.KindUnauthorized, CodeTokenReused, "Sign in again.", err)

	case errors.Is(err, domain.ErrHandleInvalid):
		return fieldError("handle", "Use 3-30 lowercase letters, digits or hyphens.", err)

	case errors.Is(err, domain.ErrDisplayNameInvalid):
		return fieldError("displayName", "Enter a name of 1-80 characters.", err)

	case errors.Is(err, domain.ErrEmailInvalid):
		return fieldError("email", "Enter a valid email address.", err)

	case errors.Is(err, domain.ErrLocaleInvalid):
		return fieldError("locale", "Choose ar or en.", err)

	case errors.Is(err, domain.ErrTimezoneInvalid):
		return fieldError("timezone", "Choose a valid time zone.", err)

	case errors.Is(err, domain.ErrStudyYearInvalid):
		return fieldError("studyYear", "Study year must be between 1 and 7.", err)

	case errors.Is(err, domain.ErrGraduationYearInvalid):
		return fieldError("graduationYear", "Graduation year must be between 2000 and 2100.", err)

	case errors.Is(err, domain.ErrWeeklyHoursInvalid):
		return fieldError("weeklyHours", "Weekly hours must be between 1 and 80.", err)

	case errors.Is(err, domain.ErrGoalInvalid):
		return fieldError("goal", "Choose one of the listed goals.", err)

	case errors.Is(err, domain.ErrBioTooLong):
		return fieldError("bio", "Shorten the text.", err)

	case errors.Is(err, domain.ErrOnboardingIncomplete):
		return fieldError("onboardingDone", "Complete university, study year and goal before finishing onboarding.", err)

	case errors.Is(err, domain.ErrMentorKindInvalid):
		return fieldError("kind", "Choose one of the listed mentor kinds.", err)

	case errors.Is(err, domain.ErrMentorLevelInvalid):
		return fieldError("level", "Choose mid or senior.", err)

	case errors.Is(err, domain.ErrCareerFieldsMissing):
		return fieldError("level", "A career mentor needs a level and years of experience.", err)

	case errors.Is(err, domain.ErrAcademicProofMissing):
		return fieldError("topics", "An academic mentor needs at least one course or topic.", err)

	case errors.Is(err, domain.ErrHeadlineInvalid):
		return fieldError("headline", "Enter a headline of 1-120 characters.", err)

	case errors.Is(err, domain.ErrSessionsInvalid):
		return fieldError("maxSessionsPerWeek", "Sessions per week must be between 1 and 40.", err)

	case errors.Is(err, domain.ErrRejectionNeedsCause):
		return fieldError("reason", "A rejection needs a reason.", err)

	case errors.Is(err, domain.ErrStatusInvalid):
		return fieldError("status", "Unknown account status.", err)

	case errors.Is(err, domain.ErrRoleInvalid):
		return fieldError("role", "Unknown role.", err)

	case errors.Is(err, domain.ErrIdentityInvalid):
		return fieldError("provider", "Unknown sign-in provider.", err)

	case errors.Is(err, domain.ErrIdentitySubjectEmpty):
		return fieldError("idToken", "The sign-in proof is empty.", err)

	default:
		return err
	}
}

func fieldError(field, msg string, cause error) error {
	ae := apperr.Validation(map[string]string{field: msg})
	ae.Err = cause
	return ae
}

// StatusOf is a helper for tests and logs: the HTTP status a translated error
// produces. It keeps the mapping in one place.
func StatusOf(err error) int {
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		return http.StatusInternalServerError
	}
	return statusFor(ae.Kind)
}

func statusFor(k apperr.Kind) int {
	switch k {
	case apperr.KindValidation:
		return http.StatusBadRequest
	case apperr.KindUnauthorized:
		return http.StatusUnauthorized
	case apperr.KindForbidden:
		return http.StatusForbidden
	case apperr.KindNotFound:
		return http.StatusNotFound
	case apperr.KindConflict:
		return http.StatusConflict
	case apperr.KindPreconditionFailed:
		return http.StatusPreconditionFailed
	case apperr.KindRateLimited:
		return http.StatusTooManyRequests
	case apperr.KindUnavailable:
		return http.StatusServiceUnavailable
	case apperr.KindNotImplemented:
		return http.StatusNotImplemented
	default:
		return http.StatusInternalServerError
	}
}
