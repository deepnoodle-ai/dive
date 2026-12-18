# Contributing to Dive

Thank you for your interest in Dive. This page tells you how to propose a
change and what we expect from a pull request.

## Before you start

- For questions and ideas, use
  [GitHub Discussions](https://github.com/deepnoodle-ai/dive/discussions).
- For a bug or a change of more than a few lines, open an
  [issue](https://github.com/deepnoodle-ai/dive/issues) first. Agree on the
  approach there before you write the code.

## Automated contributions

At this time, Dive does not accept pull requests from fully automated
accounts or unattended agents.

You can use AI tools to write your change. But a person must:

- Read and understand each line of the change before opening the PR.
- Run the tests and show the result.
- Answer review questions on the PR.

We close pull requests that do not meet these conditions. We also close them
when the account shows the signs of an unattended agent, such as hundreds of
pull requests across unrelated repositories and no replies to reviews. When we
close a PR for this reason, we write the evidence in the closing comment. If we
use a fix from a closed PR, we credit its author with a `Co-authored-by`
trailer.

If we closed your PR by mistake, reply on the PR and tell us. We will look at
it again.

## Pull requests

- Keep each PR to one change.
- Use a [Conventional Commits](https://www.conventionalcommits.org/) title,
  such as `fix(openai): keep tool arguments from the final event`. Keep it
  under 70 characters.
- Tell the reviewer what changes for the user, why, and how to verify it.
- Add an entry under `## [Unreleased]` in [CHANGELOG.md](./CHANGELOG.md) for
  a change that users can see. Write one to three lines: a bold summary, then
  the new value, breaking change, or migration.
- Update the guides in `docs/guides/` when the change affects them.

## Code and tests

Dive is a Go library first. The CLI in `experimental/cmd/dive/` is secondary.

```bash
make fmt     # format the code
make vet     # run go vet
make test    # run the tests
```

- Add tests for each change. Use
  [`github.com/deepnoodle-ai/wonton/assert`](https://github.com/deepnoodle-ai/wonton)
  for assertions, with the expected value first.
- Some packages are separate Go modules, such as `a2a/`, `otel/`, and most
  of `providers/`. Run the tests inside each module that you change.
- Integration tests call live provider APIs. They run only when the provider's
  API key is set. CI runs them only for branches in this repository, so a
  maintainer runs them for a PR from a fork.
- Do not add a dependency without a reason in the PR description.

## License

When you contribute, you agree that your contribution is licensed under the
[Apache License 2.0](./LICENSE).
