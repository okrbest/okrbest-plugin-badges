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

## Spec Kit execution adapter

Read `.specify/implementation-discipline.md` before implementation or remediation.
Spec Kit owns spec.md, plan.md, and tasks.md. Use those files as the implementation plan input
for Superpowers. Do not invoke writing-plans to create a competing plan. Keep original task IDs,
dependencies, and completion state in tasks.md; record execution and review evidence in verification.md.
Native helpers that expect "### Task N:" cannot consume Spec Kit checklists unchanged. If needed,
derive disposable execution briefs under .superpowers/ with source paths and task ID mappings,
or execute tasks directly using the same discipline. Never treat scratch as a second source of truth.

Explicitly load the applicable Superpowers skills from the current agent registry:
1. using-git-worktrees: create or verify isolation before editing implementation code. Reuse an
   existing isolated workspace. Commit specification artifacts before moving to another worktree;
   verify the active feature path there. Never discard user changes to prepare isolation.
2. subagent-driven-development when supported and delegation is authorized; otherwise executing-plans
   for sequential execution of the same tasks. Respect dependencies and avoid concurrent file edits.
3. test-driven-development: observe RED, implement GREEN, then REFACTOR. Load systematic-debugging
   for unexpected failures. Documentation-only edits need relevant checks, not artificial tests.
4. requesting-code-review and receiving-code-review: check spec compliance and code quality, verify
   feedback, resolve Critical and Important issues, and rerun checks. Without a reviewer capability,
   perform a sequential diff review and explicitly record the lack of independent review.
5. verification-before-completion: run current quality gates, quickstart.md, and SC-### checks.
6. speckit-converge: assess implementation against the spec and return remaining work to tasks.md.
   Do not finish the branch while tasks, important review findings, or required checks remain open.
7. finishing-a-development-branch: only after verification and convergence, perform the authorized
   merge, PR, or keep-work action. Use --ff-only or rebase merge instead of a generic merge commit.

These adapter rules replace native writing-plans prerequisites and any premature finish handoff.
During a converge assessment, stay read-only; resume the execution steps only for implementation
of the resulting tasks. Do not create a worktree merely to assess an existing implementation.
If a skill or capability is unavailable, record that and follow the documented equivalent.
Do not persist plugin cache paths. Compare checks with the recorded baseline. Never report unrun
checks, unavailable delegation, or a self-review as successful independent execution or review.
