package main

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/grafana/plugin-ci-workflows/tests/act/internal/act"
	"github.com/grafana/plugin-ci-workflows/tests/act/internal/workflow"
	"github.com/stretchr/testify/require"
)

const enterpriseNightlyRegistry = "us-docker.pkg.dev/grafanalabs-dev/docker-grafana-enterprise-dev"

var playwrightRegistryWorkflows = []string{"playwright.yml", "playwright-docker.yml"}

// playwrightRegistryStep returns a copy of the step with the given id from the playwright-tests job of the given
// workflow file. Its env is replaced with the given values and its condition is removed, so the real script
// runs on its own inside act.
func playwrightRegistryStep(t *testing.T, file, id string, env map[string]string) workflow.Step {
	t.Helper()

	wf, err := workflow.NewBaseWorkflowFromFile(filepath.Join(".github", "workflows", file))
	require.NoError(t, err)
	step := wf.Jobs["playwright-tests"].GetStep(id)
	require.NotNil(t, step, "%s has no step with id %q", file, id)

	s := *step
	s.If = ""
	s.WorkingDirectory = ""
	s.Env = env
	return s
}

// runPlaywrightRegistrySteps runs the given steps in a single act job called "test".
func runPlaywrightRegistrySteps(t *testing.T, steps ...workflow.Step) *act.RunResult {
	t.Helper()

	runner, err := act.NewRunner(t)
	require.NoError(t, err)

	wf := workflow.NewTestingWorkflow("playwright-registry", workflow.BaseWorkflow{
		Name: "Playwright registry test",
		On: workflow.On{
			Push: workflow.OnPush{
				Branches: []string{"main"},
			},
		},
		Jobs: map[string]*workflow.Job{
			"test": {
				RunsOn: "ubuntu-arm64-small",
				Steps:  steps,
			},
		},
	})
	wf.AddUUIDToAllJobsRecursive()

	r, err := runner.Run(wf, act.NewPushEventPayload("main"))
	require.NoError(t, err)
	return r
}

func requireErrorAnnotation(t *testing.T, r *act.RunResult, message string) {
	t.Helper()

	for _, a := range r.Annotations {
		if a.Level == act.AnnotationLevelError && strings.Contains(a.Message, message) {
			return
		}
	}
	require.Failf(t, "error annotation not found", "want an error containing %q, got %+v", message, r.Annotations)
}

func TestPlaywrightEnterpriseNightlyResolveStep(t *testing.T) {
	t.Parallel()

	nightly := map[string]string{"IMAGE_NAME": "grafana-enterprise", "IMAGE_VERSION": "nightly"}
	private := map[string]string{"REPOSITORY_IS_PRIVATE": "true", "REPOSITORY_VISIBILITY": "private"}

	merge := func(sets ...map[string]string) map[string]string {
		out := map[string]string{}
		for _, m := range sets {
			maps.Copy(out, m)
		}
		return out
	}
	registry := map[string]string{
		"ENTERPRISE_NIGHTLY_REGISTRY": enterpriseNightlyRegistry,
		"GRAFANA_IMAGE_INPUT":         "grafana-enterprise",
	}

	for _, tc := range []struct {
		name          string
		env           map[string]string
		expectErr     string
		expectGARHost string
		expectRepo    string
	}{
		{
			name: "registry not set does nothing",
			env:  merge(map[string]string{"REPOSITORY_IS_PRIVATE": "false", "REPOSITORY_VISIBILITY": "public"}, nightly),
		},
		{
			name:      "public repository is rejected",
			env:       merge(registry, nightly, map[string]string{"REPOSITORY_IS_PRIVATE": "false", "REPOSITORY_VISIBILITY": "public"}),
			expectErr: "private or internal repositories",
		},
		{
			name:      "missing repository metadata is rejected",
			env:       merge(registry, nightly),
			expectErr: "private or internal repositories",
		},
		{
			name:          "internal repository reported through visibility is accepted",
			env:           merge(registry, nightly, map[string]string{"REPOSITORY_IS_PRIVATE": "", "REPOSITORY_VISIBILITY": "internal"}),
			expectGARHost: "us-docker.pkg.dev",
			expectRepo:    enterpriseNightlyRegistry + "/grafana-enterprise",
		},
		{
			name:      "oss image is rejected",
			env:       merge(registry, private, nightly, map[string]string{"GRAFANA_IMAGE_INPUT": "grafana"}),
			expectErr: "only applies to the grafana-enterprise image",
		},
		{
			name:      "invalid registry is rejected",
			env:       merge(registry, private, nightly, map[string]string{"ENTERPRISE_NIGHTLY_REGISTRY": "bad value;x"}),
			expectErr: "must be a registry path",
		},
		{
			name: "stable enterprise entry keeps Docker Hub",
			env:  merge(registry, private, map[string]string{"IMAGE_NAME": "grafana-enterprise", "IMAGE_VERSION": "12.3.0"}),
		},
		{
			name: "oss nightly entry keeps Docker Hub",
			env:  merge(registry, private, map[string]string{"IMAGE_NAME": "grafana", "IMAGE_VERSION": "nightly"}),
		},
		{
			name:          "enterprise nightly entry uses the registry",
			env:           merge(registry, private, nightly),
			expectGARHost: "us-docker.pkg.dev",
			expectRepo:    enterpriseNightlyRegistry + "/grafana-enterprise",
		},
	} {
		for _, file := range playwrightRegistryWorkflows {
			t.Run(file+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				r := runPlaywrightRegistrySteps(t,
					playwrightRegistryStep(t, file, "grafana-repository", tc.env),
					// GITHUB_ENV is not part of the act results, so expose what the step wrote to it as an output
					workflow.Step{
						ID:    "report",
						Name:  "Report GRAFANA_REPOSITORY",
						Shell: "bash",
						Run:   `echo "repository=${GRAFANA_REPOSITORY}" >> "$GITHUB_OUTPUT"`,
					},
				)

				if tc.expectErr != "" {
					require.False(t, r.Success, "the resolve step should fail")
					requireErrorAnnotation(t, r, tc.expectErr)
					garHost, _ := r.Outputs.Get("test", "grafana-repository", "gar-host")
					require.Empty(t, garHost, "a rejected step should not set outputs")
					return
				}
				require.True(t, r.Success, "the resolve step should succeed")

				garHost, ok := r.Outputs.Get("test", "grafana-repository", "gar-host")
				if tc.expectGARHost != "" {
					require.True(t, ok, "the gar-host output should be set")
				}
				require.Equal(t, tc.expectGARHost, garHost)
				repository, _ := r.Outputs.Get("test", "report", "repository")
				require.Equal(t, tc.expectRepo, repository)
			})
		}
	}
}

func TestPlaywrightEnterpriseNightlyComposeProbe(t *testing.T) {
	t.Parallel()

	const probeDir = "/tmp/compose-probe"
	const compose = `services:
  grafana:
    build:
      context: .
      args:
        grafana_image: ${GRAFANA_IMAGE:-grafana}
%s        grafana_version: ${GRAFANA_VERSION:-latest}
`
	const repositoryArg = "        grafana_repository: ${GRAFANA_REPOSITORY:-}\n"

	for _, tc := range []struct {
		name       string
		args       string
		dockerfile string
		expectErr  string
	}{
		{
			name:       "compose and Dockerfile both use GRAFANA_REPOSITORY",
			args:       repositoryArg,
			dockerfile: "ARG grafana_repository\nFROM ${grafana_repository:-grafana/${grafana_image}}:${grafana_version}\n",
		},
		{
			name:       "compose passes GRAFANA_REPOSITORY but the Dockerfile hard-codes the repository",
			args:       repositoryArg,
			dockerfile: "ARG grafana_repository\nFROM grafana/${grafana_image}:${grafana_version}\n",
			expectErr:  "does not use grafana_repository in its FROM line",
		},
		{
			name:       "compose ignores GRAFANA_REPOSITORY",
			dockerfile: "FROM grafana/${grafana_image}:${grafana_version}\n",
			expectErr:  "does not pass GRAFANA_REPOSITORY to the Grafana build",
		},
	} {
		for _, file := range playwrightRegistryWorkflows {
			t.Run(file+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				r := runPlaywrightRegistrySteps(t,
					workflow.Step{
						Name:  "Write the docker-compose setup",
						Shell: "bash",
						Run: "mkdir -p " + probeDir + "\n" +
							"cat > " + probeDir + "/docker-compose.yaml <<'EOF'\n" + strings.Replace(compose, "%s", tc.args, 1) + "EOF\n" +
							"cat > " + probeDir + "/Dockerfile <<'EOF'\n" + tc.dockerfile + "EOF\n",
					},
					playwrightRegistryStep(t, file, "grafana-repository-probe", map[string]string{
						"DOCKER_COMPOSE_FILE": probeDir + "/docker-compose.yaml",
					}),
				)

				if tc.expectErr != "" {
					require.False(t, r.Success, "the probe step should fail")
					requireErrorAnnotation(t, r, tc.expectErr)
					return
				}
				require.True(t, r.Success, "the probe step should succeed")
			})
		}
	}
}
