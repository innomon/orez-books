# DISPATCH: Survey Explorer 1

## Identity
- Archetype: teamwork_preview_explorer
- Role: Codebase Package & Style Inventory Explorer
- Working directory: /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/explorer_survey_1/
- Parent Orchestrator: 7b3561e5-a131-4722-836b-f6f36a0a998b

## Task
1. Read `/home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/ORIGINAL_REQUEST.md`.
2. Discover and enumerate every single Go package, source file (`*.go`), and test file across `pkg/`, `cmd/`, and `tests/`.
3. Check `conductor/code_styleguides/general.md`, `conductor/code_styleguides/go.md`, `conductor/product.md`, and `conductor/tech-stack.md` to inventory all style and architecture guidelines that must be evaluated.
4. Check user rules (e.g. no spf13/Cobra/Pflag, workspace-root relative paths in md).
5. Produce a comprehensive report at `/home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/explorer_survey_1/handoff.md` with:
   - Full list of all packages in `pkg/`, `cmd/`, and `tests/` with exact directory paths and brief summaries of their roles.
   - Total file and LOC count per package.
   - High-level package dependency graph and layering.
   - Key styleguide rules from conductor to check in the review.
6. When complete, send a message to parent with completion status.


## 2026-09-28T06:18:13Z
You are Survey Explorer 1.
Your working directory is: /.agents/teamwork/explorer_survey_1/
Read your task instructions in: /.agents/teamwork/explorer_survey_1/DISPATCH.md
Also read /.agents/teamwork/ORIGINAL_REQUEST.md.

Task:
1. Discover and enumerate every single Go package, source file (*.go), and test file (*_test.go) across pkg/, cmd/, and tests/.
2. Check conductor/code_styleguides/general.md, conductor/code_styleguides/go.md, conductor/product.md, and conductor/tech-stack.md to extract all style/architecture rules.
3. Check user rules (e.g. no spf13/Cobra/Pflag, workspace-root relative paths in md).
4. Write your comprehensive survey report to /.agents/teamwork/explorer_survey_1/handoff.md.
5. Update your progress.md regularly.
6. When done, send a message to parent (id: 7b3561e5-a131-4722-836b-f6f36a0a998b) summarizing your findings and report path.
