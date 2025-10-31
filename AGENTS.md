# Repository Guidelines

## Project Structure & Module Organization
The Go module lives at the repository root (`go.mod`). Individual problem solutions are grouped by day (for example, `day1/two_sum` and `day1/three_sum`). Each problem directory must include a solution file exporting the target function, a `*_test.go` companion with full coverage, and a `README.md` summarizing the prompt plus at least one worked example. Use `solution_template.go` or `TEMPLATE.md` when seeding new exercises to keep layout consistent.

## Build, Test, and Development Commands
- `go test ./...` — run the entire suite across every package.
- `go test ./day1/two_sum` — focus on a single solution while iterating.
- `go vet ./...` — catch common Go misuses before submitting.
- `go run ./cmd/...` — use if you introduce runnable helpers; keep any new `cmd` entry points under a dedicated directory.

## Coding Style & Naming Conventions
Rely on `gofmt` (auto-run by most editors or manually via `gofmt -w <file>`) to enforce formatting, including tabs for indentation and canonical import ordering. Package names should be short, lower snake (e.g., `two_sum`) and exported identifiers should follow Go’s PascalCase. Keep functions small and solution-focused; add comments only when the algorithm is non-obvious.

## Testing Guidelines
All new solutions require a matching `*_test.go` file using Go’s `testing` package. Name tests `TestFunctionName_Scenario` to document edge cases (e.g., `TestTwoSum_NoSolution`). Favor table-driven tests for variations, and ensure they cover typical, boundary, and failure inputs. Run `go test ./...` before pushing to guarantee green tests.

## Commit & Pull Request Guidelines
The repository does not yet have a commit history; mirror conventional commits (e.g., `feat: add day2 fizz buzz solution`) so changes read well in aggregate. Each pull request should include: a concise summary of the problem tackled, notes on algorithmic complexity or trade-offs, references to related issues (if any), and confirmation that `go test ./...` passes. Screenshots are optional but welcome when adding diagrams or README updates.
