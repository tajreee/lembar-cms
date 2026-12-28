# Repository Guidelines

## Project Structure

This personal CMS (Lembar) publishes articles to the owner's portfolio. It has a Go and PostgreSQL service, a Vue panel, and Indonesian-language planning documents.

- [PRD.md](PRD.md) defines the product scope, including a single owner who publishes articles for multiple applications.
- [SPEC.md](SPEC.md) describes features F1–F6 through user stories, edge cases, and acceptance criteria.
- [TASKS.md](TASKS.md) breaks implementation into tasks T1–T8. Check each task’s dependencies before starting work on the Go service, PostgreSQL storage, or Vue panel.
- [backend/](backend/README.md) holds the Go service, the HTTP contract, and its tests. `schema.sql` creates missing tables on startup. `mcp.go` holds the tools for AI assistants, which may only write drafts.
- [frontend/](frontend/README.md) holds the Vue panel with unit and browser tests.
- [design/](design/README.md) holds the FigCraft prototype. The `v2` pages match the current panel.
- [tests/](tests/README.md) holds the T7 publication check against two API clients.
- [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) describes the container, GitHub Actions, and server setup.

## Development Commands

Start PostgreSQL with `docker compose -f compose.dev.yaml up -d --wait`, then run `go run .` and `go test ./...` in `backend/` with the variables from [backend/README.md](backend/README.md). Run `npm ci`, `npm run dev`, `npm test`, and `npm run test:e2e` in `frontend/`. Run `bash deploy/smoke-test.sh IMAGE` after changing the Dockerfile. Set `PLAYWRIGHT_CHANNEL=msedge` to use an installed Edge. Use `rg -n '^## (F[0-9]+|T[0-9]+) -' SPEC.md TASKS.md` from the root to locate feature and task headings.

## Style and Naming

Write updates to the planning documents in Indonesian. Preserve heading patterns such as `## F4 - …` and `## T4 - …` so references remain valid. Use the specified status values `draft` and `publish` in schemas, code, and examples. Preserve line breaks and indentation in stored Markdown, including fenced code and Mermaid blocks. Source indentation and linting conventions have yet to be established.

## Testing Guidelines

Use the acceptance criteria of the affected feature and task as the test plan. For publication changes, follow T7 using two independent API clients. Verify that both clients see a published revision under the original ID, that a failed withdrawal leaves the article readable, and that a successful withdrawal returns 404 for its detail endpoint. The backend uses Go's `testing` package. The panel uses `node --test` and Playwright. No coverage threshold is configured.

## Commits and Pull Requests

Use a short, imperative subject such as `Filter article reads by publish status`. In a pull request, reference the relevant feature or task, describe the observable change, and record which acceptance criteria you verified.
