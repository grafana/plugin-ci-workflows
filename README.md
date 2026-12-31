# Plugin CI/CD Workflows

This repository contains reusable GitHub Actions workflows and individual actions for building, testing, and deploying Grafana plugins. It provides a standardized CI/CD pipeline that can be easily integrated into any Grafana plugin repository. This repository mostly contains workflows that are relevant to Grafana Labs **internal** teams working on plugins.

For github actions that are suited for external developers see [plugin-actions](https://github.com/grafana/plugin-actions) repository.

## 🎯 Purpose

The plugin-ci-workflows repository centralizes and standardizes the CI/CD process for Grafana plugins, providing:

- **Consistent Build Process**: Standardized frontend and backend build steps
- **Automated Testing**: Unit tests, E2E tests with Playwright, and documentation testing
- **Security Scanning**: Integrated Trufflehog secret scanning
- **Plugin Packaging**: Automated signing and ZIP packaging for multiple architectures
- **Deployment Pipeline**: Automated publishing to Grafana Plugin Catalog and Grafana Cloud
- **Documentation Publishing**: Automated docs publishing to Grafana website
- **Catalog Docs**: Validates and packages multi-page plugin catalog docs when `docsPath` is set in `plugin.json`


## 🚀 Quick Start

### 1. Basic CI Setup
Start with [examples of how this workflows can be used](https://github.com/grafana/plugin-ci-workflows/tree/main/examples/base).


### 2. Extra CI helpers
Can be [found here](https://github.com/grafana/plugin-ci-workflows/tree/main/examples/extra)

### Publish Playwright reports

Grafana plugin repositories can publish their E2E reports to the private
`grafana-e2e-test-artifacts` bucket. Enable `upload-playwright-artifacts: true`
on your existing CI or CD job, then add this sibling under `jobs`. Set `needs`
to the job that produces your artifacts.

```yaml
  publish-playwright-reports:
    needs: ci
    if: ${{ !cancelled() && (needs.ci.result == 'success' || needs.ci.result == 'failure') }}
    uses: grafana/plugin-ci-workflows/.github/workflows/playwright-publish-reports.yml@main
    permissions:
      actions: read
      id-token: write
      pull-requests: write
```

Use `@main` for the pilot, or pin the workflow to a protected
`ci-cd-workflows/vX.Y.Z` release containing the publisher. These refs match
the Google workload identity binding. A custom test job can also upload a ZIP
artifact using `actions/upload-artifact` on its HTML report **directory**.
Use the name `playwright-report-<matrix-label>-${{ github.run_id }}`, with
`index.html` at the artifact root and its assets alongside it. Give each
matrix leg a unique label using letters, digits, dots, underscores, plus or minus.

The publisher links the available artifacts in the job summary, including
reports from failed tests. On eligible same-repository PRs it also updates one
comment. Pushes and schedules on the default branch publish to the summary.
Fork PRs, unsupported events and bots outside the CI allowlist skip publishing.
Test status comes from the test jobs. An upload or comment failure is recorded
in the publisher job summary.

Anyone with Grafana Workspace read access to the bucket can view the reports,
including screenshots, videos and traces. Review what your tests capture
before enabling this. The bucket has a 30-day deletion lifecycle.
For rollout, verify a failed report opens from the PR, its screenshot and trace
load after Grafana sign-in, and an external account cannot access its assets.

## 📖 Documentation

- **EngHub Documentation**: [Plugins CI GitHub Actions](https://enghub.grafana-ops.net/docs/default/component/grafana-plugins-platform/plugins-ci-github-actions/010-plugins-ci-github-actions)
- **Examples**: See `examples/` and `./.github/workflows` directories for complete workflow examples
- **Action Documentation**: Each action includes detailed input/output documentation

## 🤝 Contributing

This repository is maintained by the Grafana Catalog team (`@grafana/grafana-catalog`).

### Development Workflow

1. Make changes to workflows or actions
2. Run `make actionlint` for workflow changes; use `make act-lint` and `make act-test` for relevant act-test changes
3. Follow the [act testing guide](tests/act/CLAUDE.md) when workflow or action behavior needs automated coverage
4. Submit a pull request with your changes
5. Automated release via release-please upon merge

### Release Process

- Uses [release-please](https://github.com/googleapis/release-please) for automated releases
- Follows semantic versioning
- Separate versioning for different components
- Automatic changelog generation


## 🔗 Related Resources

- [Grafana Plugin Development Portal](https://grafana.com/developers/plugin-tools)

## 📄 License

This project follows Grafana's licensing terms. Please refer to the repository's license file for details.
