package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/grafana/plugin-ci-workflows/tests/act/internal/act"
	"github.com/grafana/plugin-ci-workflows/tests/act/internal/workflow"
	"github.com/grafana/plugin-ci-workflows/tests/act/internal/workflow/ci"
	"github.com/stretchr/testify/require"
)

func TestContext(t *testing.T) {
	t.Parallel()

	const (
		testAndBuild    = "test-and-build"
		workflowContext = "workflow-context"
	)

	t.Run("push", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			actor                            string
			branch                           string
			testingInput                     bool
			expIsTrusted                     bool
			expIsTestResultsReportingAllowed bool
		}{
			// Non-testing mode: trust only trusted actors
			{actor: "dependabot[bot]", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: true},
			{actor: "renovate-sh-app[bot]", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: true},
			{actor: "grafana-plugins-platform-bot[bot]", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: true},
			{actor: "github-merge-queue[bot]", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: true},
			{actor: "renovate-auto-merger[bot]", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: true},
			{actor: "hacker[bot]", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: false},

			// Merge queue branches are never trusted, even for a trusted actor
			{actor: "github-merge-queue[bot]", branch: "gh-readonly-queue/main/pr-1-0123456789abcdef0123456789abcdef01234567", testingInput: false, expIsTestResultsReportingAllowed: false, expIsTrusted: false},

			// In testing mode, context is never trusted
			{actor: "dependabot[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false},
			{actor: "renovate-sh-app[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false},
			{actor: "grafana-plugins-platform-bot[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false},
			{actor: "github-merge-queue[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false},
			{actor: "renovate-auto-merger[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false},
			{actor: "hacker[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false},
		} {
			branch := cmp.Or(tc.branch, "main")
			t.Run(fmt.Sprintf("%s on %s testing=%t", tc.actor, branch, tc.testingInput), func(t *testing.T) {
				t.Parallel()

				runner, err := act.NewRunner(t)
				require.NoError(t, err)

				wf, err := ci.NewWorkflow(
					ci.WithWorkflowInputs(ci.WorkflowInputs{
						PluginDirectory:     workflow.Input(filepath.Join("tests", "simple-frontend")),
						DistArtifactsPrefix: workflow.Input("simple-frontend-"),
						// Eventually disable testing mode, otherwise context is never trusted
						Testing: workflow.Input(tc.testingInput),
					}),
					// Only run test-and-build job and stop after workflow-context step
					// (no need to build the plugin, etc, for this test)
					ci.MutateCIWorkflow().With(
						workflow.WithOnlyOneJob(t, testAndBuild, false),
						workflow.WithRemoveAllStepsAfter(t, testAndBuild, workflowContext),
					),
				)
				require.NoError(t, err)

				r, err := runner.Run(wf, act.NewPushEventPayload(branch, act.WithEventActor(tc.actor)))
				require.NoError(t, err)
				require.True(t, r.Success, "workflow should succeed")

				contextPayload, ok := r.Outputs.Get(testAndBuild, workflowContext, "result")
				require.True(t, ok, "output result should be present")
				var context struct {
					IsTrusted                     bool `json:"isTrusted"`
					IsForkPR                      bool `json:"isForkPR"`
					IsTestResultsReportingAllowed bool `json:"isTestResultsReportingAllowed"`
				}
				require.NoError(t, json.Unmarshal([]byte(contextPayload), &context))
				require.Equalf(t, tc.expIsTrusted, context.IsTrusted, "workflow trust status mismatch for %q actor on %q", tc.actor, branch)
				require.Equalf(t, tc.expIsTestResultsReportingAllowed, context.IsTestResultsReportingAllowed, "test results reporting status mismatch")
				require.False(t, context.IsForkPR, "push event should not be a fork PR")
			})
		}
	})

	t.Run("pull_request", func(t *testing.T) {
		t.Parallel()
		// Test non-fork pull_request events
		for _, tc := range []struct {
			name                             string
			actor                            string
			testingInput                     bool
			expIsTrusted                     bool
			expIsTestResultsReportingAllowed bool
			expIsForkPR                      bool
		}{
			// Non-fork PR from regular user (not a bot) - should be trusted if not testing
			{name: "non-fork from regular user", actor: "regular-user", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: true, expIsForkPR: false},
			{name: "non-fork from regular user (testing)", actor: "regular-user", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false, expIsForkPR: false},

			// Non-fork PR from trusted bot - should be trusted if not testing
			{name: "non-fork from trusted bot", actor: "dependabot[bot]", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: true, expIsForkPR: false},
			{name: "non-fork from trusted bot (testing)", actor: "dependabot[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false, expIsForkPR: false},
			{name: "non-fork from databases-frontend-ci-bot", actor: "databases-frontend-ci-bot[bot]", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: true, expIsForkPR: false},
			{name: "non-fork from databases-frontend-ci-bot (testing)", actor: "databases-frontend-ci-bot[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false, expIsForkPR: false},

			// Non-fork PR from untrusted bot - should NOT be trusted
			{name: "non-fork from untrusted bot", actor: "hacker[bot]", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: false, expIsForkPR: false},
			{name: "non-fork from untrusted bot (testing)", actor: "hacker[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false, expIsForkPR: false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				runner, err := act.NewRunner(t)
				require.NoError(t, err)

				wf, err := ci.NewWorkflow(
					ci.WithWorkflowInputs(ci.WorkflowInputs{
						PluginDirectory:     workflow.Input(filepath.Join("tests", "simple-frontend")),
						DistArtifactsPrefix: workflow.Input("simple-frontend-"),
						Testing:             workflow.Input(tc.testingInput),
					}),
					ci.MutateCIWorkflow().With(
						workflow.WithOnlyOneJob(t, testAndBuild, false),
						workflow.WithRemoveAllStepsAfter(t, testAndBuild, workflowContext),
					),
				)
				require.NoError(t, err)

				// Create a non-fork PR event (head repo same as base repo)
				// NewPullRequestEventPayload already sets this up by default
				prEvent := act.NewPullRequestEventPayload("feature-branch", act.WithEventActor(tc.actor))

				r, err := runner.Run(wf, prEvent)
				require.NoError(t, err)
				require.True(t, r.Success, "workflow should succeed")

				contextPayload, ok := r.Outputs.Get(testAndBuild, workflowContext, "result")
				require.True(t, ok, "output result should be present")
				var context struct {
					IsTrusted                     bool `json:"isTrusted"`
					IsForkPR                      bool `json:"isForkPR"`
					IsTestResultsReportingAllowed bool `json:"isTestResultsReportingAllowed"`
				}
				require.NoError(t, json.Unmarshal([]byte(contextPayload), &context))
				require.Equalf(t, tc.expIsTrusted, context.IsTrusted, "workflow trust status mismatch")
				require.Equalf(t, tc.expIsTestResultsReportingAllowed, context.IsTestResultsReportingAllowed, "test results reporting status mismatch")
				require.Equalf(t, tc.expIsForkPR, context.IsForkPR, "fork PR status mismatch")
			})
		}

		// Test fork pull_request events - should never be trusted
		for _, tc := range []struct {
			name                             string
			actor                            string
			testingInput                     bool
			expIsTrusted                     bool
			expIsTestResultsReportingAllowed bool
			expIsForkPR                      bool
		}{
			{name: "fork from regular user", actor: "fork-user", testingInput: false, expIsTestResultsReportingAllowed: false, expIsTrusted: false, expIsForkPR: true},
			{name: "fork from regular user (testing)", actor: "fork-user", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false, expIsForkPR: true},
			{name: "fork from trusted bot", actor: "dependabot[bot]", testingInput: false, expIsTestResultsReportingAllowed: false, expIsTrusted: false, expIsForkPR: true},
			{name: "fork from trusted bot (testing)", actor: "dependabot[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false, expIsForkPR: true},
			{name: "fork from untrusted bot", actor: "hacker[bot]", testingInput: false, expIsTestResultsReportingAllowed: false, expIsTrusted: false, expIsForkPR: true},
			{name: "fork from untrusted bot (testing)", actor: "hacker[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false, expIsForkPR: true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				runner, err := act.NewRunner(t)
				require.NoError(t, err)

				wf, err := ci.NewWorkflow(
					ci.WithWorkflowInputs(ci.WorkflowInputs{
						PluginDirectory:     workflow.Input(filepath.Join("tests", "simple-frontend")),
						DistArtifactsPrefix: workflow.Input("simple-frontend-"),
						Testing:             workflow.Input(tc.testingInput),
					}),
					ci.MutateCIWorkflow().With(
						workflow.WithOnlyOneJob(t, testAndBuild, false),
						workflow.WithRemoveAllStepsAfter(t, testAndBuild, workflowContext),
					),
				)
				require.NoError(t, err)

				// Create a fork PR event (head repo different from base repo)
				prEvent := act.NewPullRequestEventPayload("feature-branch", act.WithEventActor(tc.actor), act.WithForkPR())

				r, err := runner.Run(wf, prEvent)
				require.NoError(t, err)
				require.True(t, r.Success, "workflow should succeed")

				contextPayload, ok := r.Outputs.Get(testAndBuild, workflowContext, "result")
				require.True(t, ok, "output result should be present")
				var context struct {
					IsTrusted                     bool `json:"isTrusted"`
					IsForkPR                      bool `json:"isForkPR"`
					IsTestResultsReportingAllowed bool `json:"isTestResultsReportingAllowed"`
				}
				require.NoError(t, json.Unmarshal([]byte(contextPayload), &context))
				require.Equalf(t, tc.expIsTrusted, context.IsTrusted, "fork PR should never be trusted")
				require.Equalf(t, tc.expIsTestResultsReportingAllowed, context.IsTestResultsReportingAllowed, "test results reporting status mismatch")
				require.Equalf(t, tc.expIsForkPR, context.IsForkPR, "should be detected as fork PR")
			})
		}
	})

	t.Run("pull_request_target", func(t *testing.T) {
		t.Parallel()
		// pull_request_target events should never be trusted (not in trusted events list)
		for _, tc := range []struct {
			name                             string
			actor                            string
			testingInput                     bool
			expIsTrusted                     bool
			expIsTestResultsReportingAllowed bool
			expIsForkPR                      bool
		}{
			{name: "from regular user", actor: "regular-user", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: false, expIsForkPR: false},
			{name: "from regular user (testing)", actor: "regular-user", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false, expIsForkPR: false},
			{name: "from trusted bot", actor: "dependabot[bot]", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: false, expIsForkPR: false},
			{name: "from trusted bot (testing)", actor: "dependabot[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false, expIsForkPR: false},
			{name: "from untrusted bot", actor: "hacker[bot]", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: false, expIsForkPR: false},
			{name: "from untrusted bot (testing)", actor: "hacker[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false, expIsForkPR: false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				runner, err := act.NewRunner(t)
				require.NoError(t, err)

				wf, err := ci.NewWorkflow(
					ci.WithWorkflowInputs(ci.WorkflowInputs{
						PluginDirectory:     workflow.Input(filepath.Join("tests", "simple-frontend")),
						DistArtifactsPrefix: workflow.Input("simple-frontend-"),
						Testing:             workflow.Input(tc.testingInput),
					}),
					ci.MutateCIWorkflow().With(
						workflow.WithOnlyOneJob(t, testAndBuild, false),
						workflow.WithRemoveAllStepsAfter(t, testAndBuild, workflowContext),
					),
					ci.MutateTestingWorkflow().With(
						workflow.WithPullRequestTargetTrigger([]string{"main"}),
					),
				)
				require.NoError(t, err)

				prTargetEvent := act.NewEventPayload(act.EventKindPullRequestTarget, map[string]any{
					"action": "opened",
					"repository": map[string]any{
						"full_name": "grafana/plugin-ci-workflows",
					},
					"pull_request": map[string]any{
						"head": map[string]any{
							"ref": "feature-branch",
							"repo": map[string]any{
								"full_name": "grafana/plugin-ci-workflows",
							},
						},
						"base": map[string]any{
							"ref": "main",
						},
					},
				}, act.WithEventActor(tc.actor))

				r, err := runner.Run(wf, prTargetEvent)
				require.NoError(t, err)
				require.True(t, r.Success, "workflow should succeed")

				contextPayload, ok := r.Outputs.Get(testAndBuild, workflowContext, "result")
				require.True(t, ok, "output result should be present")
				var context struct {
					IsTrusted                     bool `json:"isTrusted"`
					IsForkPR                      bool `json:"isForkPR"`
					IsTestResultsReportingAllowed bool `json:"isTestResultsReportingAllowed"`
				}
				require.NoError(t, json.Unmarshal([]byte(contextPayload), &context))
				require.Equalf(t, tc.expIsTrusted, context.IsTrusted, "pull_request_target should never be trusted")
				require.Equalf(t, tc.expIsTestResultsReportingAllowed, context.IsTestResultsReportingAllowed, "test results reporting status mismatch")
				require.Equalf(t, tc.expIsForkPR, context.IsForkPR, "pull_request_target should not be detected as fork PR")
			})
		}
	})

	t.Run("release", func(t *testing.T) {
		t.Parallel()
		// Release events are trusted (like push), so trust depends on actor + testing mode
		for _, tc := range []struct {
			name                             string
			actor                            string
			testingInput                     bool
			expIsTrusted                     bool
			expIsTestResultsReportingAllowed bool
		}{
			{name: "from regular user", actor: "regular-user", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: true},
			{name: "from regular user (testing)", actor: "regular-user", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false},
			{name: "from trusted bot", actor: "dependabot[bot]", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: true},
			{name: "from trusted bot (testing)", actor: "dependabot[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false},
			{name: "from untrusted bot", actor: "hacker[bot]", testingInput: false, expIsTestResultsReportingAllowed: true, expIsTrusted: false},
			{name: "from untrusted bot (testing)", actor: "hacker[bot]", testingInput: true, expIsTestResultsReportingAllowed: false, expIsTrusted: false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				runner, err := act.NewRunner(t)
				require.NoError(t, err)

				wf, err := ci.NewWorkflow(
					ci.WithWorkflowInputs(ci.WorkflowInputs{
						PluginDirectory:     workflow.Input(filepath.Join("tests", "simple-frontend")),
						DistArtifactsPrefix: workflow.Input("simple-frontend-"),
						Testing:             workflow.Input(tc.testingInput),
					}),
					ci.MutateCIWorkflow().With(
						workflow.WithOnlyOneJob(t, testAndBuild, false),
						workflow.WithRemoveAllStepsAfter(t, testAndBuild, workflowContext),
					),
					ci.MutateTestingWorkflow().With(
						workflow.WithReleaseTrigger([]string{"published"}),
					),
				)
				require.NoError(t, err)

				releaseEvent := act.NewEventPayload(act.EventKindRelease, map[string]any{
					"action": "published",
					"release": map[string]any{
						"tag_name": "v1.0.0",
					},
				}, act.WithEventActor(tc.actor))

				r, err := runner.Run(wf, releaseEvent)
				require.NoError(t, err)
				require.True(t, r.Success, "workflow should succeed")

				contextPayload, ok := r.Outputs.Get(testAndBuild, workflowContext, "result")
				require.True(t, ok, "output result should be present")
				var context struct {
					IsTrusted                     bool `json:"isTrusted"`
					IsForkPR                      bool `json:"isForkPR"`
					IsTestResultsReportingAllowed bool `json:"isTestResultsReportingAllowed"`
				}
				require.NoError(t, json.Unmarshal([]byte(contextPayload), &context))
				require.Equalf(t, tc.expIsTrusted, context.IsTrusted, "release event trust status mismatch")
				require.Equalf(t, tc.expIsTestResultsReportingAllowed, context.IsTestResultsReportingAllowed, "test results reporting status mismatch")
				require.False(t, context.IsForkPR, "release event should not be a fork PR")
			})
		}
	})
}
