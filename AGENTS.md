# Repository Guidelines

## Project Structure

This personal CMS is in the planning stage. The root contains three Indonesian-language Markdown documents. Application source, tests, and assets have yet to be added.

- [PRD.md](PRD.md) defines the product scope, including a single owner who publishes articles for multiple applications.
- [SPEC.md](SPEC.md) describes features F1–F5 through user stories, edge cases, and acceptance criteria.
- [TASKS.md](TASKS.md) breaks implementation into tasks T1–T7. Check each task’s dependencies before starting work on the Go service, SQLite storage, or Vue panel.

## Development Commands

The repository has no build, local run, or test command yet. Use `rg -n '^## (F[0-9]+|T[0-9]+) -' SPEC.md TASKS.md` from the root to locate feature and task headings. When adding the first runnable component, document its working directory and the commands used to start, build, and test it.

## Style and Naming

Write updates to the planning documents in Indonesian. Preserve heading patterns such as `## F4 - …` and `## T4 - …` so references remain valid. Use the specified status values `draft` and `publish` in schemas, code, and examples. Preserve line breaks and indentation in stored Markdown, including fenced code and Mermaid blocks. Source indentation and linting conventions have yet to be established.

## Testing Guidelines

Use the acceptance criteria of the affected feature and task as the test plan. For publication changes, follow T7 using two independent API clients. Verify that both clients see a published revision under the original ID, that a failed withdrawal leaves the article readable, and that a successful withdrawal returns 404 for its detail endpoint. No test framework, naming convention, or coverage threshold is configured.

## Commits and Pull Requests

This checkout has no Git history to establish a commit convention. Use a short, imperative subject such as `Filter article reads by publish status`. In a pull request, reference the relevant feature or task, describe the observable change, and record which acceptance criteria you verified.
