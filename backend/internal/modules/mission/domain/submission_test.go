package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func missionWithDeliverables() Mission {
	return Mission{
		ID:   uuid.New(),
		Kind: KindIndividual,
		Deliverables: []Deliverable{
			{Key: "repo", Type: DeliverableRepo, Required: true},
			{Key: "demo", Type: DeliverableDemo, Required: true},
			{Key: "notes", Type: DeliverableFile, Required: false},
		},
	}
}

func TestValidateSubmissionAcceptsAFullSubmission(t *testing.T) {
	m := missionWithDeliverables()
	summary := "Built the API"
	repo := "https://github.com/user/repo"
	sha := "9fceb02"
	err := ValidateSubmission(CreateInput{
		MissionID: m.ID,
		Summary:   &summary,
		RepoURL:   &repo,
		CommitSHA: &sha,
		Artifacts: []Artifact{{MediaID: uuid.New(), DeliverableKey: "demo"}},
	}, m)
	require.NoError(t, err)
}

func TestValidateSubmissionRequiresDeliverables(t *testing.T) {
	m := missionWithDeliverables()
	repo := "https://github.com/user/repo"
	sha := "9fceb02"

	noDemo := CreateInput{MissionID: m.ID, RepoURL: &repo, CommitSHA: &sha}
	require.ErrorIs(t, ValidateSubmission(noDemo, m), ErrDeliverableMissing)

	noRepo := CreateInput{MissionID: m.ID, Artifacts: []Artifact{{MediaID: uuid.New(), DeliverableKey: "demo"}}}
	require.ErrorIs(t, ValidateSubmission(noRepo, m), ErrDeliverableMissing)

	noSHA := CreateInput{MissionID: m.ID, RepoURL: &repo, Artifacts: []Artifact{{MediaID: uuid.New(), DeliverableKey: "demo"}}}
	require.ErrorIs(t, ValidateSubmission(noSHA, m), ErrDeliverableMissing)
}

func TestValidateSubmissionRejectsUnknownDeliverable(t *testing.T) {
	m := missionWithDeliverables()
	repo := "https://github.com/user/repo"
	sha := "9fceb02"
	in := CreateInput{
		MissionID: m.ID,
		RepoURL:   &repo,
		CommitSHA: &sha,
		Artifacts: []Artifact{
			{MediaID: uuid.New(), DeliverableKey: "demo"},
			{MediaID: uuid.New(), DeliverableKey: "other"},
		},
	}
	require.ErrorIs(t, ValidateSubmission(in, m), ErrDeliverableMissing)
}

func TestRepoHost(t *testing.T) {
	for raw, want := range map[string]string{
		"https://github.com/user/repo":     "github.com",
		"https://GitLab.com/user/repo.git": "gitlab.com",
		"http://bitbucket.org/team/repo":   "bitbucket.org",
	} {
		host, err := RepoHost(raw)
		require.NoError(t, err, raw)
		require.Equal(t, want, host, raw)
	}
	for _, raw := range []string{
		"https://example.com/user/repo",
		"https://github.com.evil.test/user/repo",
		"ftp://github.com/user/repo",
		"github.com/user/repo",
		"",
	} {
		_, err := RepoHost(raw)
		require.ErrorIs(t, err, ErrRepoURLInvalid, raw)
	}
}

func TestValidateCommitSHA(t *testing.T) {
	require.NoError(t, ValidateCommitSHA("9fceb02"))
	require.NoError(t, ValidateCommitSHA(" 9fceb02d3a4b5c6d7e8f90a1b2c3d4e5f6071829 "))
	for _, sha := range []string{"", "9fceb0", "zzzzzzz", "9fceb02d3a4b5c6d7e8f90a1b2c3d4e5f60718293"} {
		require.ErrorIs(t, ValidateCommitSHA(sha), ErrCommitSHAInvalid, sha)
	}
}

func TestCanResubmit(t *testing.T) {
	ok := Submission{State: SubmissionNeedsRevision, Attempt: 1}
	require.NoError(t, ok.CanResubmit())

	wrongState := Submission{State: SubmissionVerified, Attempt: 1}
	require.ErrorIs(t, wrongState.CanResubmit(), ErrResubmitState)

	exhausted := Submission{State: SubmissionNeedsRevision, Attempt: MaxAttempts}
	require.ErrorIs(t, exhausted.CanResubmit(), ErrAttemptLimit)
}
