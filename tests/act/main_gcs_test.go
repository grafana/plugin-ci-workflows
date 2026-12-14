package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"

	"github.com/grafana/plugin-ci-workflows/tests/act/internal/act"
	"github.com/grafana/plugin-ci-workflows/tests/act/internal/workflow"
	"github.com/grafana/plugin-ci-workflows/tests/act/internal/workflow/ci"
	"github.com/stretchr/testify/require"
)

func TestGCS(t *testing.T) {
	t.Parallel()

	commitHash, err := getGitCommitSHA()
	require.NoError(t, err)

	for _, tc := range []struct {
		folder           string
		id               string
		version          string
		hasBackend       bool
		privateArtifacts bool
	}{
		{
			folder:     "simple-frontend",
			id:         "grafana-simplefrontend-panel",
			version:    "1.0.0",
			hasBackend: false,
		},
		{
			folder:     "simple-backend",
			id:         "grafana-simplebackend-datasource",
			version:    "1.0.0",
			hasBackend: true,
		},
		{
			folder:           "simple-frontend",
			id:               "grafana-simplefrontend-panel",
			version:          "1.0.0",
			privateArtifacts: true,
		},
	} {
		name := tc.folder
		bucket := "integration-artifacts"
		if tc.privateArtifacts {
			name += "-private-artifacts"
			bucket = "integration-artifacts-private"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for _, event := range []act.Event{
				act.NewPushEventPayload("main"),
				act.NewPullRequestEventPayload("feature-branch"),
			} {
				t.Run(string(event.Kind), func(t *testing.T) {
					t.Parallel()

					runner, err := act.NewRunner(t)
					require.NoError(t, err)

					wf, err := ci.NewWorkflow(
						ci.WithWorkflowInputs(ci.WorkflowInputs{
							PluginDirectory:     workflow.Input(filepath.Join("tests", tc.folder)),
							DistArtifactsPrefix: workflow.Input(tc.folder + "-"),
							AllowUnsigned:       workflow.Input(true),
							// Disable some features to speed up the test
							RunPlaywright:      workflow.Input(false),
							RunTruffleHog:      workflow.Input(false),
							RunPluginValidator: workflow.Input(false),
							PrivateArtifacts:   workflow.Input(tc.privateArtifacts),
						}),

						// Mock dist so we don't spend time building the plugin
						ci.WithMockedDist(t, "dist/"+tc.folder),

						// Mock a trusted context to enable GCS upload
						ci.WithMockedWorkflowContext(t, ci.Context{
							IsTrusted: true,
						}),

						ci.MutateCIWorkflow().With(
							// Mock all GCS access
							workflow.WithMockedGCS(t),

							// No-op steps that are normally executed in a trusted context
							// but are not relevant for this test and would error out otherwise.
							workflow.WithNoOpStep(t, "test-and-build", "get-secrets"),
							workflow.WithNoOpStep(t, "test-and-build", "generate-github-token"),
						),
					)
					require.NoError(t, err)

					r, err := runner.Run(wf, event)
					require.NoError(t, err)
					require.True(t, r.Success, "workflow should succeed")

					// Assert files uploaded to GCS (commit hash)
					anyZipFn := anyZipFileName(tc.id, tc.version)
					commitBasePath := filepath.Join(bucket, tc.id, tc.version, "main", commitHash)
					latestBasePath := filepath.Join(bucket, tc.id, tc.version, "main", "latest")

					// Expect commit hash any zip
					expFiles := []string{filepath.Join(commitBasePath, anyZipFn)}
					if event.Kind == act.EventKindPush {
						// Also expect zips in the "latest" folder if the event is a push to main, rather than a PR
						expFiles = append(expFiles, filepath.Join(latestBasePath, anyZipFn))
					}
					if tc.hasBackend {
						// Expect backend zips
						for _, osArch := range osArchCombos {
							// Expect commit hash os/arch zip
							backendZipFn := osArchZipFileName(tc.id, tc.version, osArch)
							expFiles = append(expFiles, filepath.Join(commitBasePath, backendZipFn))

							if event.Kind == act.EventKindPush {
								// Also latest os/arch zip
								expFiles = append(expFiles, filepath.Join(latestBasePath, backendZipFn))
							}
						}
					}

					// For each zip file, expect the corresponding .md5 and .sha1 files
					for _, fn := range expFiles {
						expFiles = append(expFiles, fn+".md5", fn+".sha1")
					}

					// Check files in mocked GCS
					err = checkFilesExist(runner.GCS.Fs, expFiles, checkFilesExistOptions{strict: true})
					require.NoErrorf(t, err, "wrong files uploaded to GCS (commit hash)")

					// Assert job outputs (GCS URLs used later for publishing)
					// Check universal ZIP output
					latestURL := "https://storage.googleapis.com/" + bucket + "/" + tc.id + "/" + tc.version + "/main/latest/" + anyZipFn
					commitURL := "https://storage.googleapis.com/" + bucket + "/" + tc.id + "/" + tc.version + "/main/" + commitHash + "/" + anyZipFn
					for k, v := range map[string]string{
						"universal_zip_url_latest": latestURL,
						"universal_zip_url_commit": commitURL,
					} {
						rawOutput, ok := r.Outputs.Get("upload-to-gcs", "outputs", k)
						require.True(t, ok, "output %q should be present", k)
						if v != "" {
							require.Equal(t, v, rawOutput)
						}
					}

					// Check ZIP URLs outputs
					// "any" zip should always be present
					expLatestZIPURLs := []string{latestURL}
					expCommitZIPURLs := []string{commitURL}
					if tc.hasBackend {
						// If we have a backend, expect also os/arch zips
						for _, osArch := range osArchCombos {
							backendZipFn := osArchZipFileName(tc.id, tc.version, osArch)
							expLatestZIPURLs = append(expLatestZIPURLs, "https://storage.googleapis.com/"+bucket+"/"+tc.id+"/"+tc.version+"/main/latest/"+backendZipFn)
							expCommitZIPURLs = append(expCommitZIPURLs, "https://storage.googleapis.com/"+bucket+"/"+tc.id+"/"+tc.version+"/main/"+commitHash+"/"+backendZipFn)
						}
					}

					// Sort the results before comparing to avoid flakes
					slices.Sort(expLatestZIPURLs)
					slices.Sort(expCommitZIPURLs)

					// Get actual output
					for _, exp := range []struct {
						outputName          string
						expected            []string
						shouldBePresentInPR bool
					}{
						{outputName: "zip_urls_commit", expected: expCommitZIPURLs, shouldBePresentInPR: true},
						{outputName: "zip_urls_latest", expected: expLatestZIPURLs, shouldBePresentInPR: false},
					} {
						if !exp.shouldBePresentInPR && event.Kind == act.EventKindPullRequest {
							continue
						}
						jsonOutput, ok := r.Outputs.Get("upload-to-gcs", "outputs", exp.outputName)
						require.Truef(t, ok, "output %q should be present", exp.outputName)
						output := make([]string, 0, len(expLatestZIPURLs))
						err = json.Unmarshal([]byte(jsonOutput), &output)
						require.NoError(t, err)
						// Compare sorted slices
						slices.Sort(output)
						require.Equal(t, exp.expected, output)
					}
				})
			}
		})
	}
}
