// Package domain holds the identity module's entities, value objects and
// invariants. It imports only the standard library: no database, no HTTP, no
// clock. Every rule here is enforced again by a database constraint, so a
// write that bypasses the domain still cannot store an illegal state.
package domain

import "errors"

// Domain errors. The app layer maps each one to a problem code; handlers never
// inspect them directly.
var (
	// Users.
	ErrUserNotFound         = errors.New("identity: user not found")
	ErrUserNotActive        = errors.New("identity: user is not active")
	ErrEmailInvalid         = errors.New("identity: email is invalid")
	ErrDisplayNameInvalid   = errors.New("identity: display name is invalid")
	ErrLocaleInvalid        = errors.New("identity: locale is not ar or en")
	ErrTimezoneInvalid      = errors.New("identity: timezone is not a known IANA zone")
	ErrStatusInvalid        = errors.New("identity: unknown user status")
	ErrRoleInvalid          = errors.New("identity: unknown role")
	ErrIdentityInvalid      = errors.New("identity: unknown sign-in provider")
	ErrIdentitySubjectEmpty = errors.New("identity: sign-in subject is empty")

	// Handles (domain rules §2).
	ErrHandleInvalid  = errors.New("identity: handle must be 3-30 lowercase letters, digits or hyphens")
	ErrHandleReserved = errors.New("identity: handle is reserved")
	ErrHandleTaken    = errors.New("identity: handle is already taken")
	ErrHandleLocked   = errors.New("identity: handle can change once every 30 days")

	// Profiles.
	ErrProfileNotFound       = errors.New("identity: profile not found")
	ErrVersionConflict       = errors.New("identity: profile version is stale")
	ErrStudyYearInvalid      = errors.New("identity: study year must be 1-7")
	ErrGraduationYearInvalid = errors.New("identity: graduation year must be 2000-2100")
	ErrWeeklyHoursInvalid    = errors.New("identity: weekly hours must be 1-80")
	ErrGoalInvalid           = errors.New("identity: unknown study goal")
	ErrBioTooLong            = errors.New("identity: bio is longer than 1000 characters")
	ErrMentorKindInvalid     = errors.New("identity: unknown mentor kind")
	ErrMentorLevelInvalid    = errors.New("identity: mentor level must be mid or senior")
	ErrCareerFieldsMissing   = errors.New("identity: a career mentor needs a level and years of experience")
	ErrAcademicProofMissing  = errors.New("identity: an academic mentor needs at least one course or topic")
	ErrHeadlineInvalid       = errors.New("identity: headline must be 1-120 characters")
	ErrSessionsInvalid       = errors.New("identity: sessions per week must be 1-40")
	ErrVerificationInvalid   = errors.New("identity: unknown verification level")
	ErrOnboardingIncomplete  = errors.New("identity: onboarding needs university, study year and goal")

	// Mentor applications.
	ErrApplicationNotFound     = errors.New("identity: mentor application not found")
	ErrApplicationDecided      = errors.New("identity: mentor application is already decided")
	ErrApplicationStateInvalid = errors.New("identity: unknown mentor application state")
	ErrRejectionNeedsCause     = errors.New("identity: a rejection needs a reason")

	// Email authentication.
	ErrPasswordInvalid    = errors.New("identity: password must be 8-72 characters")
	ErrEmailTaken         = errors.New("identity: email is already registered")
	ErrInvalidCredentials = errors.New("identity: email or password is incorrect")
	ErrEmailNotVerified   = errors.New("identity: email is not verified")
	ErrEmailTokenInvalid  = errors.New("identity: email token is invalid or expired")
	ErrCredentialNotFound = errors.New("identity: email credential not found")

	// Refresh tokens.
	ErrTokenNotFound = errors.New("identity: refresh token not found")
	ErrTokenExpired  = errors.New("identity: refresh token expired")
	ErrTokenRevoked  = errors.New("identity: refresh token revoked")
	ErrTokenUsed     = errors.New("identity: refresh token already used")
)
