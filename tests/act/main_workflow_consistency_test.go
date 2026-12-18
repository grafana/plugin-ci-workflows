package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/grafana/plugin-ci-workflows/tests/act/internal/workflow"
	"github.com/stretchr/testify/require"
)

type workflowEntry struct {
	path     string
	internal bool
}

// knownWorkflows is the list of all workflow files in .github/workflows/.
// Each entry is classified as public (used by plugin repos) or internal (used by this repo only).
// If a new workflow is added to the repo, it must be added here or the tests will fail.
var knownWorkflows = []workflowEntry{
	// Public workflows (used by plugin repos)
	{path: "ci.yml", internal: false},
	{path: "cd.yml", internal: false},
	{path: "playwright.yml", internal: false},
	{path: "playwright-docker.yml", internal: false},
	{path: "check-release-channel.yml", internal: false},

	// Internal workflows (used by this repo only)
	{path: "pr-checks-examples-readmes.yml", internal: true},
	{path: "pr-checks-lint.yml", internal: true},
	{path: "pr-checks-semantic-title.yml", internal: true},
	{path: "pr-checks-test-ci.yml", internal: true},
	{path: "pr-checks-test-results.yml", internal: true},
	{path: "pr-checks-workflow-references.yml", internal: true},
	{path: "release-please-pr-update-tagged-references.yml", internal: true},
	{path: "release-please-restore-rolling-release.yml", internal: true},
	{path: "release-please.yml", internal: true},
	{path: "renovate-approve.yml", internal: true},
}

// ciOnlyInputs lists ci.yml inputs that are CI-only and should NOT be in cd.yml.
var ciOnlyInputs = map[string]bool{
	"testing": true,
	// Publishing downloads the plugin from a GCS URL, so skipping the upload is
	// incompatible with CD.
	"disable-gcs-upload": true,
	// CD forces caching off for release builds, to avoid cache poisoning.
	"go-setup-caching":   true,
	"node-setup-caching": true,
	"go-tooling-caching": true,
	"trufflehog-caching": true,
	"playwright-caching": true,
}

func TestCDWorkflowContainsAllCIInputs(t *testing.T) {
	// Ensure that all inputs defined in ci.yml are also defined in cd.yml, so that CD can pass them through to CI.
	t.Parallel()

	ciWf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "ci.yml"))
	require.NoError(t, err)
	cdWf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "cd.yml"))
	require.NoError(t, err)

	ciInputs := ciWf.On.WorkflowCall.Inputs
	cdInputs := cdWf.On.WorkflowCall.Inputs

	for inputName := range ciInputs {
		if ciOnlyInputs[inputName] {
			continue
		}
		require.Contains(t, cdInputs, inputName, "cd.yml should contain ci.yml input %q", inputName)
	}
}

func TestCDWorkflowCIJobPassesAllInputs(t *testing.T) {
	// Ensure that CD's ci job passes all relevant inputs to CI, so that CI can function correctly when called from CD.
	t.Parallel()

	ciWf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "ci.yml"))
	require.NoError(t, err)
	cdWf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "cd.yml"))
	require.NoError(t, err)

	ciInputs := ciWf.On.WorkflowCall.Inputs

	cdCIJob := cdWf.Jobs["ci"]
	require.NotNil(t, cdCIJob, "cd.yml should have a 'ci' job")
	cdCIJobWith := cdCIJob.With

	// Forward: every CI input should be passed by CD's ci job
	t.Run("ci inputs are passed", func(t *testing.T) {
		t.Parallel()
		for inputName := range ciInputs {
			if ciOnlyInputs[inputName] {
				continue
			}
			require.Contains(t, cdCIJobWith, inputName, "cd.yml ci job should pass ci.yml input %q", inputName)
		}
	})

	// Reverse: every key in CD's ci job 'with' should be a valid CI input
	t.Run("cd ci with keys are valid", func(t *testing.T) {
		for withKey := range cdCIJobWith {
			require.Contains(t, ciInputs, withKey, "cd.yml ci job passes unknown input %q to ci.yml", withKey)
		}
	})
}

func TestCDWorkflowHasNoCatalogOptOut(t *testing.T) {
	t.Parallel()

	cdWf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "cd.yml"))
	require.NoError(t, err)

	require.NotContains(t, cdWf.On.WorkflowCall.Inputs, "gcs-only", "CD must not expose a catalog opt-out")

	publishJob := cdWf.Jobs["publish-to-catalog"]
	require.NotNil(t, publishJob)
	require.NotContains(t, publishJob.If, "gcs-only", "plugin publishing must not skip the catalog")
}

func TestCIUploadToGCSWaitsForEnabledPlaywrightJobs(t *testing.T) {
	t.Parallel()

	ciWf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "ci.yml"))
	require.NoError(t, err)

	uploadToGCSJob := ciWf.Jobs["upload-to-gcs"]
	require.NotNil(t, uploadToGCSJob, "ci.yml should have an 'upload-to-gcs' job")

	require.ElementsMatch(t, []string{
		"test-and-build",
		"playwright",
		"playwright-docker",
	}, uploadToGCSJob.Needs)

	for _, condition := range []string{
		"!cancelled()",
		"needs.test-and-build.result == 'success'",
		"fromJson(needs.test-and-build.outputs.workflow-context).isTrusted",
		"(!inputs.run-playwright || needs.playwright.result == 'success')",
		"(!inputs.run-playwright-docker || needs.playwright-docker.result == 'success')",
	} {
		require.Contains(t, uploadToGCSJob.If, condition)
	}
}

func TestPlaywrightEnterpriseNightlyRegistryIsWired(t *testing.T) {
	t.Parallel()

	ciWf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "ci.yml"))
	require.NoError(t, err)
	require.Contains(t, ciWf.On.WorkflowCall.Inputs, "run-playwright-with-enterprise-nightly-registry")

	cdWf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "cd.yml"))
	require.NoError(t, err)
	require.Contains(t, cdWf.On.WorkflowCall.Inputs, "run-playwright-with-enterprise-nightly-registry")
	require.Equal(t,
		"${{ inputs.run-playwright-with-enterprise-nightly-registry }}",
		cdWf.Jobs["ci"].With["run-playwright-with-enterprise-nightly-registry"],
	)

	for _, tc := range []struct{ file, ciJob, composeFileInput, startStep, earlyStartStep string }{
		{file: "playwright.yml", ciJob: "playwright", composeFileInput: "docker-compose-file", startStep: "Start Grafana (with credentials)", earlyStartStep: "Start Grafana"},
		{file: "playwright-docker.yml", ciJob: "playwright-docker", composeFileInput: "grafana-compose-file", startStep: "Start Grafana"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			t.Parallel()

			wf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", tc.file))
			require.NoError(t, err)
			require.Contains(t, wf.On.WorkflowCall.Inputs, "enterprise-nightly-registry")

			ciJob := ciWf.Jobs[tc.ciJob]
			require.NotNil(t, ciJob)
			require.Equal(t, "${{ inputs.run-playwright-with-enterprise-nightly-registry }}", ciJob.With["enterprise-nightly-registry"])

			steps := wf.Jobs["playwright-tests"].Steps
			stepIndex := func(name string) int {
				for i, step := range steps {
					if step.Name == name {
						return i
					}
				}
				return -1
			}

			resolve := stepIndex("Resolve Grafana repository")
			login := stepIndex("Log in to enterprise nightly registry")
			check := stepIndex("Check docker-compose setup supports GRAFANA_REPOSITORY")
			start := stepIndex(tc.startStep)
			for name, idx := range map[string]int{"resolve": resolve, "login": login, "check": check, "start": start} {
				require.GreaterOrEqualf(t, idx, 0, "%s: missing %s step", tc.file, name)
			}
			require.Less(t, resolve, login, "the private repository guard must run before logging in")
			require.Less(t, login, check)
			require.Less(t, check, start, "the compose check must run before Grafana starts")

			if tc.earlyStartStep != "" {
				// Grafana is started before the npm install unless credentials are needed, which is before the
				// repository override exists. The override must delay the start to the step after the check.
				early := stepIndex(tc.earlyStartStep)
				require.GreaterOrEqual(t, early, 0, "%s: missing %s step", tc.file, tc.earlyStartStep)
				require.Less(t, early, resolve, "%s: the early start runs before the repository override", tc.file)
				require.Contains(t, steps[early].If, "inputs.enterprise-nightly-registry == ''", "the early start must be skipped when the registry is set")
				require.Contains(t, steps[start].If, "inputs.enterprise-nightly-registry != ''", "the late start must run when the registry is set")
			}

			require.Equal(t, "grafana-repository", steps[resolve].ID)
			require.Equal(t, "${{ inputs.enterprise-nightly-registry }}", steps[resolve].Env["ENTERPRISE_NIGHTLY_REGISTRY"])
			require.Equal(t, "${{ inputs.grafana-image }}", steps[resolve].Env["GRAFANA_IMAGE_INPUT"])
			require.Equal(t, "${{ github.event.repository.private }}", steps[resolve].Env["REPOSITORY_IS_PRIVATE"])
			require.Equal(t, "${{ github.event.repository.visibility }}", steps[resolve].Env["REPOSITORY_VISIBILITY"])
			require.Contains(t, steps[resolve].Run, `"${REPOSITORY_IS_PRIVATE}" != "true"`, "the guard must fail closed")
			require.Equal(t, "${{ inputs."+tc.composeFileInput+" }}", steps[check].Env["DOCKER_COMPOSE_FILE"])
		})
	}
}

func TestPlaywrightGrafanaImageIsPassedToE2EVersion(t *testing.T) {
	t.Parallel()

	ciWf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "ci.yml"))
	require.NoError(t, err)

	for _, tc := range []struct{ file, ciJob string }{
		{file: "playwright.yml", ciJob: "playwright"},
		{file: "playwright-docker.yml", ciJob: "playwright-docker"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			t.Parallel()

			wf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", tc.file))
			require.NoError(t, err)
			require.Contains(t, wf.On.WorkflowCall.Inputs, "grafana-image")

			ciJob := ciWf.Jobs[tc.ciJob]
			require.NotNil(t, ciJob)
			require.Equal(t, "${{ inputs.run-playwright-with-grafana-image }}", ciJob.With["grafana-image"])

			var resolved int
			for _, step := range wf.Jobs["resolve-versions"].Steps {
				if !strings.HasPrefix(step.Uses, "grafana/plugin-actions/e2e-version@") {
					continue
				}
				resolved++
				require.Equal(t, "${{ inputs.grafana-image }}", step.With["grafana-image"])
			}
			require.Equal(t, 1, resolved, "%s should have one e2e-version step", tc.file)
		})
	}
}

func TestDockerPlaywrightUsesMatrixImageForAllSteps(t *testing.T) {
	t.Parallel()

	wf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "playwright-docker.yml"))
	require.NoError(t, err)
	job := wf.Jobs["playwright-tests"]
	require.NotNil(t, job)
	require.Equal(t, "${{ matrix.GRAFANA_IMAGE.name }}", job.Env["GRAFANA_IMAGE"])
	require.Equal(t, "${{ matrix.GRAFANA_IMAGE.version }}", job.Env["GRAFANA_VERSION"])
}

func TestPlaywrightStatusChecksAllRequiredJobs(t *testing.T) {
	t.Parallel()

	for _, file := range []string{"playwright.yml", "playwright-docker.yml"} {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			wf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", file))
			require.NoError(t, err)
			check := wf.Jobs["check-playwright-status"]
			require.NotNil(t, check)
			require.ElementsMatch(t, []string{"resolve-versions", "playwright-tests"}, check.Needs)
			require.Equal(t, "always()", check.If)
			require.Len(t, check.Steps, 1)
			require.Equal(t, "${{ join(needs.*.result, ',') }}", check.Steps[0].With["results"])
		})
	}
}

// Resumable uploads in upload-cloud-storage fail on small files such as the .sha1/.md5 checksums with
// "the offset is lower than the number of bytes written", even though the object is written.
// See https://github.com/grafana/plugin-ci-workflows/issues/775.
func TestGCSUploadsAreNotResumable(t *testing.T) {
	t.Parallel()

	for _, fn := range []string{"ci.yml", "cd.yml"} {
		wf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", fn))
		require.NoError(t, err)

		var uploads int
		for jobID, job := range wf.Jobs {
			for _, step := range job.Steps {
				if !strings.HasPrefix(step.Uses, workflow.GCSUploadAction+"@") {
					continue
				}
				uploads++
				require.Equalf(t, false, step.With["resumable"], "%s: job %q step %q must set `resumable: false`", fn, jobID, step.Name)
			}
		}
		require.NotZerof(t, uploads, "%s should have GCS upload steps", fn)
	}
}

const (
	distArtifactsName        = "${{ inputs.dist-artifacts-prefix }}dist-artifacts"
	downloadArtifactAction   = "actions/download-artifact@"
	checkDistArtifactsID     = "check-dist-artifacts"
	checkDistArtifactsAction = "grafana/plugin-ci-workflows/actions/internal/plugins/check-dist-artifacts@main"
)

// isDistArtifactsDownload reports whether the step downloads the plugin's dist-artifacts GitHub artifact.
func isDistArtifactsDownload(step workflow.Step) bool {
	name, _ := step.With["name"].(string)
	return strings.HasPrefix(step.Uses, downloadArtifactAction) && strings.HasSuffix(name, "dist-artifacts")
}

// When ci.yml and cd.yml run in the same workflow run, each one uploads a dist-artifacts artifact.
// They only stay apart if every download uses the dist-artifacts-prefix input.
func TestDistArtifactsDownloadsUsePrefix(t *testing.T) {
	t.Parallel()

	for _, fn := range []string{"ci.yml", "cd.yml", "playwright.yml", "playwright-docker.yml"} {
		t.Run(fn, func(t *testing.T) {
			t.Parallel()

			wf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", fn))
			require.NoError(t, err)
			_, ok := wf.On.WorkflowCall.Inputs["dist-artifacts-prefix"]
			require.True(t, ok, "should have a dist-artifacts-prefix input")

			var downloads int
			for jobID, job := range wf.Jobs {
				for _, step := range job.Steps {
					if !isDistArtifactsDownload(step) {
						continue
					}
					downloads++
					require.Equalf(t, distArtifactsName, step.With["name"], "job %q step %q", jobID, step.Name)
				}
			}
			require.NotZero(t, downloads, "should download dist-artifacts")
		})
	}

	t.Run("ci.yml passes the prefix to the playwright workflows", func(t *testing.T) {
		t.Parallel()

		ciWf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "ci.yml"))
		require.NoError(t, err)
		for _, jobID := range []string{"playwright", "playwright-docker"} {
			require.Equalf(t, "${{ inputs.dist-artifacts-prefix }}", ciWf.Jobs[jobID].With["dist-artifacts-prefix"], "job %q", jobID)
		}
	})
}

// A download by name returns one of the artifacts when two share a name, so the jobs that upload,
// attest or release the zips check that they got the artifact of their own build.
func TestDistArtifactsDownloadsAreChecked(t *testing.T) {
	t.Parallel()

	for _, fn := range []string{"ci.yml", "cd.yml"} {
		wf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", fn))
		require.NoError(t, err)

		for jobID, job := range wf.Jobs {
			for i, step := range job.Steps {
				if !isDistArtifactsDownload(step) {
					continue
				}
				checked := false
				for _, next := range job.Steps[i+1:] {
					if next.ID == checkDistArtifactsID {
						require.Equalf(t, checkDistArtifactsAction, next.Uses, "%s: job %q", fn, jobID)
						checked = true
						break
					}
				}
				require.Truef(t, checked, "%s: job %q downloads dist-artifacts without a %q step after it", fn, jobID, checkDistArtifactsID)
			}
		}
	}
}

func TestExportedWorkflowsInSyncWithReleasePlease(t *testing.T) {
	t.Parallel()

	knownSet := make(map[string]struct{}, len(knownWorkflows))
	for _, w := range knownWorkflows {
		knownSet[w.path] = struct{}{}
	}

	var publicPaths []string
	for _, w := range knownWorkflows {
		if !w.internal {
			publicPaths = append(publicPaths, filepath.Join(".github", "workflows", w.path))
		}
	}

	t.Run("all workflows are classified", func(t *testing.T) {
		t.Parallel()

		files, err := filepath.Glob(filepath.Join(".github", "workflows", "*.yml"))
		require.NoError(t, err)

		for _, f := range files {
			name := filepath.Base(f)
			// Skip temporary act workflow files generated by the test framework
			if strings.HasPrefix(name, "act-") {
				continue
			}
			require.Contains(t, knownSet, name, "workflow file %q is not classified as public or internal; please add it to knownWorkflows", name)
		}
	})

	type switchRefSource struct {
		name   string
		file   string
		job    string
		stepID string
	}

	sources := []switchRefSource{
		{
			name:   "pr-checks-workflow-references",
			file:   "pr-checks-workflow-references.yml",
			job:    "check-references",
			stepID: "switch-references",
		},
		{
			name:   "release-please-pr-update-tagged-references",
			file:   "release-please-pr-update-tagged-references.yml",
			job:    "update-tagged-references",
			stepID: "switch-references",
		},
		{
			name:   "release-please-restore-rolling-release",
			file:   "release-please-restore-rolling-release.yml",
			job:    "update-tagged-references",
			stepID: "switch-references",
		},
	}

	for _, src := range sources {
		t.Run(src.name, func(t *testing.T) {
			t.Parallel()

			wf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", src.file))
			require.NoError(t, err)

			job := wf.Jobs[src.job]
			require.NotNilf(t, job, "job %q not found in %s", src.job, src.file)

			step := job.GetStep(src.stepID)
			require.NotNilf(t, step, "step %q not found in job %q of %s", src.stepID, src.job, src.file)

			pathsRaw, ok := step.With["paths"]
			require.True(t, ok, "step %q in job %q of %s should have 'paths' in with", src.stepID, src.job, src.file)

			pathsStr, ok := pathsRaw.(string)
			require.True(t, ok, "'paths' should be a string, got %T", pathsRaw)

			var paths []string
			for _, line := range strings.Split(pathsStr, "\n") {
				trimmed := strings.TrimSpace(line)
				if trimmed != "" {
					paths = append(paths, trimmed)
				}
			}

			require.Contains(t, paths, "actions/plugins/**", "%s should contain 'actions/plugins/**' in switch-references paths", src.file)
			for _, publicPath := range publicPaths {
				require.Contains(t, paths, publicPath, "%s switch-references paths should contain public workflow %q", src.file, publicPath)
			}
		})
	}
}

func TestPluginActionsInReleasePleaseConfig(t *testing.T) {
	// Ensure that all public plugin actions (those not under actions/internal/) are registered
	// in release-please-config.json's "packages" section.
	t.Parallel()

	// Discover all action directories under actions/ that are NOT under actions/internal/.
	// An action directory is one that contains action.yml or action.yaml.
	actionDirs, err := findPluginActionDirs("actions")
	require.NoError(t, err)
	require.NotEmpty(t, actionDirs, "should find at least one plugin action")

	// Parse release-please-config.json to get the packages map.
	configBytes, err := os.ReadFile("release-please-config.json")
	require.NoError(t, err)

	var config struct {
		Packages map[string]json.RawMessage `json:"packages"`
	}
	require.NoError(t, json.Unmarshal(configBytes, &config))

	for _, actionDir := range actionDirs {
		require.Contains(t, config.Packages, actionDir, "action %q should be listed in release-please-config.json packages", actionDir)
	}
}

// findPluginActionDirs walks the given root and returns directories that contain
// an action.yml or action.yaml file, excluding anything under actions/internal/.
func findPluginActionDirs(root string) ([]string, error) {
	var dirs []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// Skip the actions/internal subtree entirely.
		if info.IsDir() && path == filepath.Join("actions", "internal") {
			return filepath.SkipDir
		}
		if info.IsDir() {
			return nil
		}
		base := filepath.Base(path)
		if base == "action.yml" || base == "action.yaml" {
			dirs = append(dirs, filepath.Dir(path))
		}
		return nil
	})
	return dirs, err
}

func TestPlaywrightTestResultsReportingIsWired(t *testing.T) {
	t.Parallel()

	const input = "report-test-results"

	ciWf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "ci.yml"))
	require.NoError(t, err)
	require.Contains(t, ciWf.On.WorkflowCall.Inputs, input)
	require.Equal(t, true, ciWf.On.WorkflowCall.Inputs[input].Default)
	require.Equal(t,
		"${{ inputs.report-test-results && fromJson(needs.test-and-build.outputs.workflow-context).isTestResultsReportingAllowed }}",
		ciWf.Jobs["playwright"].With[input],
	)

	cdWf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "cd.yml"))
	require.NoError(t, err)
	require.Contains(t, cdWf.On.WorkflowCall.Inputs, input)
	require.Equal(t, true, cdWf.On.WorkflowCall.Inputs[input].Default)
	require.Equal(t, "${{ inputs.report-test-results }}", cdWf.Jobs["ci"].With[input])

	dockerWf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "playwright-docker.yml"))
	require.NoError(t, err)
	require.NotContains(t, dockerWf.On.WorkflowCall.Inputs, input, "dockerized tests can't load the reporter")

	wf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", "playwright.yml"))
	require.NoError(t, err)
	require.Contains(t, wf.On.WorkflowCall.Inputs, input)
	require.Equal(t, false, wf.On.WorkflowCall.Inputs[input].Default, "the reusable workflow is opt-in, ci.yml opts in")

	job := wf.Jobs["playwright-tests"]
	require.NotNil(t, job)
	require.NotContains(t, job.Env, "PW_TEST_REPORTER")
	require.NotContains(t, job.Env, "TESTOBS_TOKEN")

	index := map[string]int{}
	for i, step := range job.Steps {
		if step.ID != "" {
			index[step.ID] = i
		}
		if step.ID != "run-tests" {
			require.NotContains(t, step.Env, "PW_TEST_REPORTER", "step %q", step.Name)
			require.NotContains(t, step.Env, "TESTOBS_TOKEN", "step %q", step.Name)
		}
		require.NotContains(t, step.Run, "TESTOBS_TOKEN", "the token must not be written anywhere by step %q", step.Name)
	}
	for _, id := range []string{"testobs", "testobs-secrets", "run-tests"} {
		require.Contains(t, index, id)
	}
	require.Less(t, index["testobs"], index["run-tests"])
	require.Less(t, index["testobs-secrets"], index["run-tests"])

	setup := job.Steps[index["testobs"]]
	require.Equal(t, "inputs.report-test-results", setup.If)
	require.True(t, setup.ContinueOnError, "a missing reporter must never fail the job")
	require.Equal(t, "grafana/plugin-ci-workflows/actions/internal/plugins/test-results@main", setup.Uses)

	secrets := job.Steps[index["testobs-secrets"]]
	require.Equal(t, "inputs.report-test-results", secrets.If)
	require.True(t, secrets.ContinueOnError, "a Vault problem must never fail the job")
	require.True(t, strings.HasPrefix(secrets.Uses, "grafana/shared-workflows/actions/get-vault-secrets@"))
	require.Equal(t, map[string]any{"common_secrets": "TESTOBS_TOKEN=plugins/test-observability:write-token"}, secrets.With,
		"only common secrets, so Vault uses its open role on every ref")

	run := job.Steps[index["run-tests"]]
	require.Equal(t, "${{ inputs.report-test-results && steps.testobs.outputs.reporter-path || '' }}", run.Env["PW_TEST_REPORTER"])
	require.Equal(t,
		"${{ inputs.report-test-results && steps.testobs-secrets.outcome == 'success' && fromJSON(steps.testobs-secrets.outputs.secrets).TESTOBS_TOKEN || '' }}",
		run.Env["TESTOBS_TOKEN"],
	)
	require.Equal(t, "${{ matrix.GRAFANA_IMAGE.NAME }}", run.Env["TESTOBS_GRAFANA_IMAGE"])
	require.Equal(t, "${{ matrix.GRAFANA_IMAGE.VERSION }}", run.Env["TESTOBS_GRAFANA_VERSION"])
}
