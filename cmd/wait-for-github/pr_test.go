// wait-for-github
// Copyright (C) 2023, Grafana Labs

// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License as published by the Free
// Software Foundation, either version 3 of the License, or (at your option) any
// later version.

// This program is distributed in the hope that it will be useful, but WITHOUT
// ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS
// FOR A PARTICULAR PURPOSE.  See the GNU Affero General Public License for more
// details.

// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"testing"
	"time"

	"github.com/grafana/wait-for-github/internal/github"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

// fakeGithubClientPRCheck implements the checkMergedAndOverallCI interface
type fakeGithubClientPRCheck struct {
	MergedCommit string
	HeadSHA      string // returned by GetPRHeadSHA; defaults to MergedCommit if empty
	Closed       bool
	MergedAt     int64

	isPRMergedError           error
	getPRHeadSHAError         error
	checkPRMergeableError     error
	getCIStatusError          error
	rerunFailedWorkflowsError error
	mergePRError              error

	MergeableState         string
	getMergeableStateError error

	CIStatus              github.CIStatus
	Mergeable             bool
	MergeableCalledCount  int
	RerunCount            int
	HasRunsInProgress     bool
	RerunCalledCount      int
	MergeCalledCount      int
	MergeCalledWithSHA    string
	MergeCalledWithMethod string
}

func (fg *fakeGithubClientPRCheck) IsPRMergedOrClosed(ctx context.Context, owner, repo string, pr int) (string, bool, int64, error) {
	return fg.MergedCommit, fg.Closed, fg.MergedAt, fg.isPRMergedError
}

func (fg *fakeGithubClientPRCheck) GetPRMergeableState(ctx context.Context, owner, repo string, pr int) (string, error) {
	return fg.MergeableState, fg.getMergeableStateError
}

func (fg *fakeGithubClientPRCheck) GetPRHeadSHA(ctx context.Context, owner, repo string, pr int) (string, error) {
	if fg.HeadSHA != "" {
		return fg.HeadSHA, fg.getPRHeadSHAError
	}
	return fg.MergedCommit, fg.getPRHeadSHAError
}

func (fg *fakeGithubClientPRCheck) IsPRMergeable(ctx context.Context, owner, repo string, pr int) (bool, string, error) {
	fg.MergeableCalledCount++
	return fg.Mergeable, fg.MergeableState, fg.checkPRMergeableError
}

func (fg *fakeGithubClientPRCheck) GetCIStatus(ctx context.Context, owner, repo string, commitHash string, excludes []string) (github.CIStatus, error) {
	return fg.CIStatus, fg.getCIStatusError
}

func (fg *fakeGithubClientPRCheck) RerunFailedWorkflowsForCommit(ctx context.Context, owner, repo, commitHash string) (int, bool, error) {
	fg.RerunCalledCount++
	return fg.RerunCount, fg.HasRunsInProgress, fg.rerunFailedWorkflowsError
}

func (fg *fakeGithubClientPRCheck) MergePR(ctx context.Context, owner, repo string, pr int, sha, mergeMethod string) error {
	fg.MergeCalledCount++
	fg.MergeCalledWithSHA = sha
	fg.MergeCalledWithMethod = mergeMethod
	return fg.mergePRError
}

func TestPRCheck(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name              string
		fakeClient        fakeGithubClientPRCheck
		ignoreFailedCI    bool
		actionRetries     int
		autoMerge         bool
		autoMergeMethod   string
		expectedExitCode  *int
		expectMergeCalled bool
		expectMergeSHA    string
		expectMergeMethod string
	}{
		{
			name: "PR is merged",
			fakeClient: fakeGithubClientPRCheck{
				MergedCommit: "abc123",
				MergedAt:     1234567890,
			},
			expectedExitCode: &zero,
		},
		{
			name: "PR is closed",
			fakeClient: fakeGithubClientPRCheck{
				Closed: true,
			},
			expectedExitCode: &one,
		},
		{
			name: "PR is open",
			fakeClient: fakeGithubClientPRCheck{
				Closed: false,
			},
			expectedExitCode: &one,
		},
		{
			name: "Error from IsPRMergedOrClosed",
			fakeClient: fakeGithubClientPRCheck{
				isPRMergedError: fmt.Errorf("an error occurred"),
			},
		},
		{
			name: "Not merged, but CI failed (ignore-failed-ci disabled)",
			fakeClient: fakeGithubClientPRCheck{
				CIStatus: github.CIStatusFailed,
			},
			expectedExitCode: &one,
		},
		{
			name: "Merged, CI failed",
			fakeClient: fakeGithubClientPRCheck{
				CIStatus:     github.CIStatusFailed,
				MergedCommit: "abc123",
				MergedAt:     1234567890,
			},
			expectedExitCode: &zero,
		},
		{
			name: "Closed, CI failed (ignore-failed-ci enabled)",
			fakeClient: fakeGithubClientPRCheck{
				Closed:   true,
				CIStatus: github.CIStatusFailed,
			},
			ignoreFailedCI:   true,
			expectedExitCode: &one,
		},
		{
			name: "CI failed with action-retries, workflows rerun",
			fakeClient: fakeGithubClientPRCheck{
				CIStatus:   github.CIStatusFailed,
				RerunCount: 1,
			},
			actionRetries: 2,
			// No exit code - should continue waiting after rerun
		},
		{
			name: "CI failed with action-retries, no workflows to rerun",
			fakeClient: fakeGithubClientPRCheck{
				CIStatus:   github.CIStatusFailed,
				RerunCount: 0,
			},
			actionRetries:    2,
			expectedExitCode: &one,
		},
		{
			name: "CI failed with action-retries, rerun error continues waiting",
			fakeClient: fakeGithubClientPRCheck{
				CIStatus:                  github.CIStatusFailed,
				rerunFailedWorkflowsError: fmt.Errorf("rerun failed"),
			},
			actionRetries: 2,
			// No exit code - should continue waiting and retry later
		},
		{
			name: "Not merged, getting PR head SHA failed",
			fakeClient: fakeGithubClientPRCheck{
				getPRHeadSHAError: fmt.Errorf("an error occurred"),
			},
		},
		{
			name: "Not merged, getting CI status failed",
			fakeClient: fakeGithubClientPRCheck{
				getCIStatusError: fmt.Errorf("an error occurred"),
			},
		},
		{
			name: "CI passed with auto-merge squash, merge succeeds",
			fakeClient: fakeGithubClientPRCheck{
				HeadSHA:   "abc123",
				CIStatus:  github.CIStatusPassed,
				Mergeable: true,
			},
			autoMerge:         true,
			autoMergeMethod:   "squash",
			expectMergeCalled: true,
			expectMergeSHA:    "abc123",
			expectMergeMethod: "squash",
			// No exit code - continues polling to detect merge
		},
		{
			name: "CI passed with auto-merge rebase, merge succeeds",
			fakeClient: fakeGithubClientPRCheck{
				HeadSHA:   "abc123",
				CIStatus:  github.CIStatusPassed,
				Mergeable: true,
			},
			autoMerge:         true,
			autoMergeMethod:   "rebase",
			expectMergeCalled: true,
			expectMergeSHA:    "abc123",
			expectMergeMethod: "rebase",
		},
		{
			name: "CI passed with auto-merge, default method",
			fakeClient: fakeGithubClientPRCheck{
				HeadSHA:   "abc123",
				CIStatus:  github.CIStatusPassed,
				Mergeable: true,
			},
			autoMerge:         true,
			autoMergeMethod:   "merge",
			expectMergeCalled: true,
			expectMergeSHA:    "abc123",
			expectMergeMethod: "merge",
		},
		{
			name: "CI passed with auto-merge, merge fails",
			fakeClient: fakeGithubClientPRCheck{
				HeadSHA:      "abc123",
				CIStatus:     github.CIStatusPassed,
				Mergeable:    true,
				mergePRError: fmt.Errorf("merge failed"),
			},
			autoMerge:         true,
			autoMergeMethod:   "squash",
			expectMergeCalled: true,
			expectMergeSHA:    "abc123",
			expectMergeMethod: "squash",
			// No exit code - continues polling and will retry
		},
		{
			name: "CI passed with auto-merge, PR is blocked",
			fakeClient: fakeGithubClientPRCheck{
				HeadSHA:        "abc123",
				CIStatus:       github.CIStatusPassed,
				MergeableState: "blocked",
			},
			autoMerge:       true,
			autoMergeMethod: "merge",
		},
		{
			name: "CI passed with auto-merge, mergeability check fails",
			fakeClient: fakeGithubClientPRCheck{
				HeadSHA:               "abc123",
				CIStatus:              github.CIStatusPassed,
				checkPRMergeableError: fmt.Errorf("mergeability check failed"),
			},
			autoMerge:       true,
			autoMergeMethod: "merge",
		},
		{
			name: "CI pending with auto-merge, no merge attempt",
			fakeClient: fakeGithubClientPRCheck{
				CIStatus: github.CIStatusPending,
			},
			autoMerge:       true,
			autoMergeMethod: "squash",
			// No exit code, no merge - waiting for CI to finish
		},
		{
			name: "CI passed without auto-merge, no merge attempt",
			fakeClient: fakeGithubClientPRCheck{
				CIStatus: github.CIStatusPassed,
			},
			// No exit code, no merge
		},
		{
			name: "CI unknown with auto-merge, no merge attempt",
			fakeClient: fakeGithubClientPRCheck{
				CIStatus: github.CIStatusUnknown,
			},
			autoMerge:       true,
			autoMergeMethod: "merge",
			// No exit code, no merge — only CIStatusPassed triggers auto-merge
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakePRStatusChecker := &tt.fakeClient
			cfg := &config{
				recheckInterval: 1,
				logger:          testLogger,
			}

			ctx, cancel := context.WithTimeout(context.Background(), 1)
			cancel()

			prConfig := prConfig{
				owner:           "owner",
				repo:            "repo",
				pr:              1,
				ignoreFailedCI:  tt.ignoreFailedCI,
				actionRetries:   tt.actionRetries,
				autoMerge:       tt.autoMerge,
				autoMergeMethod: tt.autoMergeMethod,
			}

			err := checkPRMerged(ctx, fakePRStatusChecker, cfg, &prConfig)
			if tt.expectedExitCode != nil {
				var exitErr cli.ExitCoder
				require.ErrorAs(t, err, &exitErr)
				require.Equal(t, *tt.expectedExitCode, exitErr.ExitCode())
			} else if err != nil {
				require.NotNil(t, err)
			}

			if tt.expectMergeCalled {
				require.Greater(t, fakePRStatusChecker.MergeCalledCount, 0, "expected MergePR to be called")
				if tt.expectMergeSHA != "" {
					require.Equal(t, tt.expectMergeSHA, fakePRStatusChecker.MergeCalledWithSHA, "expected MergePR to be called with head SHA")
				}
				if tt.expectMergeMethod != "" {
					require.Equal(t, tt.expectMergeMethod, fakePRStatusChecker.MergeCalledWithMethod, "expected MergePR to be called with merge method")
				}
			} else {
				require.Equal(t, 0, fakePRStatusChecker.MergeCalledCount, "expected MergePR not to be called")
			}
		})
	}
}

// TestPRCheckRetryWithInProgressWorkflow tests the race condition where GetCIStatus
// reports failure (a job has failed) but the workflow run hasn't concluded yet because
// other jobs are still running. RerunFailedWorkflowsForCommit returns 0 on the first
// call (no concluded runs to retry), and on the next poll the workflow has completed
// and can be retried.
func TestPRCheckRetryWithInProgressWorkflow(t *testing.T) {
	t.Parallel()

	fakeClient := &fakeGithubClientPRCheck{
		CIStatus:          github.CIStatusFailed,
		RerunCount:        0,    // Workflow run hasn't concluded yet, no runs match "failure" conclusion
		HasRunsInProgress: true, // Other jobs in the workflow are still running
	}

	pr := &prCheck{
		prConfig: prConfig{
			owner:         "owner",
			repo:          "repo",
			pr:            1,
			actionRetries: 2,
		},
		githubClient: fakeClient,
		logger:       testLogger,
	}

	// First check: CI reports failure (from a failed job), but the workflow run
	// is still in progress so RerunFailedWorkflowsForCommit finds nothing to retry.
	// Should continue waiting because runs are still in progress.
	err := pr.Check(context.Background())
	require.NoError(t, err, "should continue waiting when workflow runs are still in progress")
	require.Equal(t, 1, fakeClient.RerunCalledCount)
	require.Equal(t, 0, pr.retriesDone, "retriesDone should not increment when no workflows were rerun")

	// Simulate the workflow run completing — it now has conclusion "failure" and is retryable.
	fakeClient.RerunCount = 1
	fakeClient.HasRunsInProgress = false

	// Second check: CI still failed, workflow run now concluded and gets retried.
	err = pr.Check(context.Background())
	require.NoError(t, err, "should continue waiting after successful rerun")
	require.Equal(t, 2, fakeClient.RerunCalledCount)
	require.Equal(t, 1, pr.retriesDone, "retriesDone should increment after successful rerun")
}

type fakeFileWriter struct {
	filename string
	data     []byte
	perm     fs.FileMode

	err error
}

func (f *fakeFileWriter) WriteFile(filename string, data []byte, perm fs.FileMode) error {
	f.filename = filename
	f.data = data
	f.perm = perm

	return f.err
}

func TestWriteCommitInfoFile(t *testing.T) {
	prConfig := prConfig{
		owner: "owner",
		repo:  "repo",
		pr:    1,

		commitInfoFile: "commit_info_file",
		writer:         &fakeFileWriter{},
	}

	prCheck := &prCheck{
		prConfig: prConfig,

		githubClient: &fakeGithubClientPRCheck{
			MergedCommit: "abc123",
			MergedAt:     1234567890,
		},
		logger: testLogger,
	}

	err := prCheck.Check(context.TODO())
	var cliExitErr cli.ExitCoder
	require.ErrorAs(t, err, &cliExitErr)
	require.Equal(t, 0, cliExitErr.ExitCode())

	ffw := prConfig.writer.(*fakeFileWriter)

	var gotCommitInfo commitInfo
	err = json.Unmarshal(ffw.data, &gotCommitInfo)
	require.NoError(t, err)

	require.Equal(t, "commit_info_file", ffw.filename)
	require.Equal(t, commitInfo{
		Owner:    "owner",
		Repo:     "repo",
		Commit:   "abc123",
		MergedAt: 1234567890,
	}, gotCommitInfo)
	require.Equal(t, fs.FileMode(0644), ffw.perm)
}

var erroringFileWriter *fakeFileWriter = &fakeFileWriter{
	err: fmt.Errorf("error"),
}

func TestWriteCommitInfoFileError(t *testing.T) {
	prConfig := prConfig{
		owner: "owner",
		repo:  "repo",
		pr:    1,

		commitInfoFile: "commit_info_file",
		writer:         erroringFileWriter,
	}

	prCheck := &prCheck{
		prConfig: prConfig,

		githubClient: &fakeGithubClientPRCheck{
			MergedCommit: "abc123",
			MergedAt:     1234567890,
		},
		logger: testLogger,
	}

	err := prCheck.Check(context.Background())
	require.Error(t, err)
}

// rateLimitThenMergedClient embeds fakeGithubClientPRCheck but overrides
// IsPRMergedOrClosed to return a GitHubRateLimitError on the first call and a
// merged PR on the second, exercising the rate-limit retry path end-to-end.
type rateLimitThenMergedClient struct {
	fakeGithubClientPRCheck
	calls int
}

func (c *rateLimitThenMergedClient) IsPRMergedOrClosed(ctx context.Context, owner, repo string, pr int) (string, bool, int64, error) {
	c.calls++
	if c.calls == 1 {
		return "", false, 0, &github.GitHubRateLimitError{
			Operation: "GetPullRequest",
			ResetTime: time.Now().Add(50 * time.Millisecond),
		}
	}
	return "abc123", false, 1234567890, nil
}

// TestPRCheckRateLimitRetry verifies that checkPRMerged does not exit with a
// rate-limit error. It should wait until ResetTime and retry, ultimately
// returning exit code 0 when the PR is found to be merged.
func TestPRCheckRateLimitRetry(t *testing.T) {
	t.Parallel()

	client := &rateLimitThenMergedClient{}
	cfg := &config{
		recheckInterval: 10 * time.Millisecond,
		logger:          testLogger,
	}
	prConf := &prConfig{owner: "owner", repo: "repo", pr: 1}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := checkPRMerged(ctx, client, cfg, prConf)

	var exitErr cli.ExitCoder
	require.ErrorAs(t, err, &exitErr)
	require.Equal(t, 0, exitErr.ExitCode(), "expected exit code 0 (PR merged), not a rate limit error")
	require.Equal(t, 2, client.calls, "expected exactly two calls: one rate-limited, one successful")
}

type unavailableCIThenMergedClient struct {
	fakeGithubClientPRCheck
	polls int
}

func (c *unavailableCIThenMergedClient) IsPRMergedOrClosed(ctx context.Context, owner, repo string, pr int) (string, bool, int64, error) {
	c.polls++
	if c.polls == 1 {
		return "", false, 0, nil
	}
	return "abc123", true, 1234567890, nil
}

func TestPRCheckContinuesWhenCIQueryFails(t *testing.T) {
	t.Parallel()

	client := &unavailableCIThenMergedClient{fakeGithubClientPRCheck: fakeGithubClientPRCheck{
		HeadSHA:          "def456",
		getCIStatusError: fmt.Errorf("CI status unavailable"),
		Mergeable:        true,
	}}
	cfg := &config{logger: testLogger, recheckInterval: time.Millisecond}
	prConf := &prConfig{owner: "owner", repo: "repo", pr: 1, autoMerge: true}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	err := checkPRMerged(ctx, client, cfg, prConf)

	var exitErr cli.ExitCoder
	require.ErrorAs(t, err, &exitErr)
	require.Zero(t, exitErr.ExitCode())
	require.Equal(t, 2, client.polls)
	require.Zero(t, client.MergeCalledCount)
}

func TestPRCheckCIFailureGracePeriod(t *testing.T) {
	t.Parallel()

	client := &fakeGithubClientPRCheck{CIStatus: github.CIStatusFailed, RerunCount: 1}
	pr := &prCheck{
		prConfig:               prConfig{actionRetries: 1},
		githubClient:           client,
		logger:                 testLogger,
		ciFailureGraceDeadline: time.Now().Add(10 * time.Minute),
	}

	require.NoError(t, pr.Check(t.Context()))
	require.Equal(t, 1, client.RerunCalledCount)
	require.NoError(t, pr.Check(t.Context()))
	require.Equal(t, 1, client.RerunCalledCount)

	pr.ciFailureGraceDeadline = time.Now().Add(-time.Second)
	var exitErr cli.ExitCoder
	require.ErrorAs(t, pr.Check(t.Context()), &exitErr)
	require.Equal(t, 1, exitErr.ExitCode())
}

func TestPRCheckPreservesCIQueryRateLimits(t *testing.T) {
	t.Parallel()

	for _, rateLimit := range []error{&github.GitHubRateLimitError{}, &github.GitHubAbuseRateLimitError{}} {
		pr := &prCheck{
			githubClient: &fakeGithubClientPRCheck{getCIStatusError: fmt.Errorf("checking CI: %w", rateLimit)},
			logger:       testLogger,
		}
		require.ErrorIs(t, pr.Check(t.Context()), rateLimit)
	}
}

func TestParsePRArguments(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		args    []string
		want    prConfig
		wantErr error
	}{
		{
			name: "Valid pull request URL",
			args: []string{"https://github.com/owner/repo/pull/1"},
			want: prConfig{
				owner:          "owner",
				repo:           "repo",
				pr:             1,
				ignoreFailedCI: false,
				writer:         osFileWriter{},
			},
		},
		{
			name: "Valid arguments owner, repo, pr",
			args: []string{"owner", "repo", "1"},
			want: prConfig{
				owner:          "owner",
				repo:           "repo",
				pr:             1,
				ignoreFailedCI: false,
				writer:         osFileWriter{},
			},
		},
		{
			name:    "Invalid pull request URL",
			args:    []string{"https://invalid_url"},
			wantErr: ErrInvalidPRURL{},
		},
		{
			name:    "Invalid number of arguments",
			args:    []string{"owner", "repo"},
			wantErr: cli.Exit("invalid number of arguments", 1),
		},
		{
			name:    "Invalid PR number",
			args:    []string{"owner", "repo", "invalid"},
			wantErr: cli.Exit("invalid PR number", 1),
		},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			rootCmd := &cli.Command{}
			prCmd := &cli.Command{
				Name: "pr",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "ignore-failed-ci",
						Value: false,
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					got, err := parsePRArguments(ctx, cmd, testLogger)
					if tt.wantErr != nil {
						require.ErrorAs(t, err, &tt.wantErr)
						require.Equal(t, err, tt.wantErr)
					}
					require.Equal(t, tt.want, got)
					return nil
				},
			}
			rootCmd.Commands = []*cli.Command{
				prCmd,
			}
			finalArgs := make([]string, 0, len(tt.args)+1)
			finalArgs = append(finalArgs, "root", "pr")
			finalArgs = append(finalArgs, tt.args...)
			_ = rootCmd.Run(ctx, finalArgs)
		})
	}
}

func TestPRCheckExitOnConflict(t *testing.T) {
	t.Parallel()

	fakeClient := &fakeGithubClientPRCheck{
		MergeableState: "dirty",
		CIStatus:       github.CIStatusPending,
	}

	pr := &prCheck{
		prConfig: prConfig{
			owner:          "owner",
			repo:           "repo",
			pr:             1,
			exitOnConflict: true,
			ignoreFailedCI: true,
		},
		githubClient: fakeClient,
		logger:       testLogger,
	}

	// The first two dirty observations keep waiting, the third exits.
	for i := 0; i < 2; i++ {
		if err := pr.Check(context.Background()); err != nil {
			t.Fatalf("poll %d: want continue, got %v", i+1, err)
		}
	}
	err := pr.Check(context.Background())
	exitErr, ok := err.(cli.ExitCoder)
	if !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("want exit code 1 after three dirty polls, got %v", err)
	}

	// A clean observation resets the counter.
	pr.dirtyPolls = 2
	fakeClient.MergeableState = "clean"
	if err := pr.Check(context.Background()); err != nil {
		t.Fatalf("clean poll: want continue, got %v", err)
	}
	if pr.dirtyPolls != 0 {
		t.Fatalf("want dirtyPolls reset to 0, got %d", pr.dirtyPolls)
	}
}
