<!-- spec-workflow v1.4.0: project -->
## Project workflow

Read `.specify/memory/constitution.md` and `spec-docs/workflow.md` from the repository root.
Write artifacts in Korean with repository-relative paths; preserve identifiers and commands.
Create or verify the existing work branch before editing. Do not assume spec-kit creates Git branches.
Preserve existing project instructions and user changes.

### Request routing

Apply the request classification in the operating guide before editing. Announce the classification,
reason, and execution path without adding an approval gate. Read-only questions and reviews stay
read-only. Resume existing spec/plan/tasks at the unfinished step when they cover the request;
update affected artifacts first when scope changes. Honor an explicitly requested stage and check
its prerequisites instead of restarting the whole workflow. Simple edits require unchanged behavior,
contracts, data, permissions, and compatibility with bounded impact and clear checks. Local bug fixes
restore established behavior and still require isolation, regression tests, review, and verification.
New requirements or design/contract changes use the combined flow. If a short path reveals broader
impact, stop implementation, explain the reclassification, and update spec/plan/tasks before resuming.
Keep upstream sync decisions and constitution changes on their dedicated paths in the operating guide.
Preserve completed valid work; clarify only missing user decisions.

Project rules refine the generic steps below and take precedence over any exemption in them.
