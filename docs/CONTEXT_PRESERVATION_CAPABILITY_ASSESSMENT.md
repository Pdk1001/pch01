# Context Preservation Capability Assessment

**Created:** 2026-10-12 08:09 SAST  
**Last verified:** 2026-10-12 08:55 SAST  
**Status:** In Progress  
**Author:** PCH01 Engineering Team

---

## 1. Purpose

This document evaluates how much of the proposed context-preservation system can work with the PCH01 Production Monitoring workspace as it exists today.

The proposal being assessed is [`context_system_spec.md`](../context_system_spec.md). It describes a two-layer model:

1. A small active ledger containing current project state and next actions.
2. Detailed session records containing historical investigation details, outputs, decisions, and abandoned approaches.

This assessment is intentionally practical and conservative. It distinguishes:

- Capabilities already available
- Capabilities that can be implemented with repository-visible files and VS Code customization
- Capabilities that require additional automation
- Capabilities that are unsafe, unreliable, or unsuitable in the current environment

No implementation is proposed or performed by this document.

## 2. Executive assessment

The proposed model is viable, but not in its current automation form.

The repository already has enough infrastructure to support approximately 60-70% of the intended workflow:

- A project-wide instruction file
- A session-start prompt
- A revision ledger
- A documentation index
- Timestamp conventions
- Copilot memory and session artifacts
- Existing safety rules for live production systems

The missing central capability is a concise, repository-visible **active context ledger**. The proposal calls this `master.md`. That concept is useful and should be added only after its ownership and update rules are agreed.

The proposed global Git `commit-msg` hook should not be adopted as written. It would make ordinary commits depend on conversational lifecycle labels, create a global developer-machine behavior, and automatically stage generated files. Those effects are disproportionate to the benefit and are not required to prove the context-preservation model.

### Overall recommendation

Adopt the architecture as a **document and prompt workflow first**:

```text
.instructions.md
    defines rules and safety constraints

New Session prompt
    loads and summarizes current context

master.md
    contains the current active state

REVISIONS.md
    records implementation and configuration changes

sessions/
    stores detailed session conclusions

Copilot memory
    provides supplemental local continuity
```

Defer hooks and other automatic mutation until the manual workflow has been tested across several real sessions.

## 3. Current situation

### 3.1 Repository-visible context mechanisms

The workspace currently contains the following relevant mechanisms.

#### [` .instructions.md`](../.instructions.md)

This is the project-wide operating guide. It currently defines:

- The required project-context documents
- Live-server safety rules
- Documentation requirements
- The expectation that the assistant summarizes state and constraints before acting

It is the correct location for non-negotiable project rules. It is not a good location for frequently changing session state.

#### [`REVISIONS.md`](../REVISIONS.md)

This is a chronological implementation ledger. It records:

- What changed
- Why it changed
- Which files were modified
- Verification steps
- Follow-up work

It is valuable historical context, but it is not a compact active-state ledger. Reading the complete file at every session start will become increasingly expensive and will eventually introduce stale or competing facts.

#### [`DOCUMENTATION_INDEX.md`](../DOCUMENTATION_INDEX.md)

This is the navigation and freshness layer. It records dated documents and points readers to the correct project plans, deployment instructions, and historical references.

It should remain an index rather than become an operational status document.

#### [`New Session.prompt.md`](../.github/prompts/New%20Session.prompt.md)

The workspace prompt provides a repeatable session bootstrap. A corresponding user-level prompt also exists under the VS Code user profile.

The prompt currently:

- Requests project memory and session notes
- Loads core project documents
- Requires a state and constraint summary
- Requires live-server safety to be called out

This is a good workflow entry point, but it currently repeats part of the instruction file and has no formal output schema.

### 3.2 Local Copilot memory and session artifacts

The local VS Code Copilot workspace contains memory artifacts including:

- Technical architecture context
- Session conclusions
- Deployment decisions
- Known issues and workarounds

These records demonstrate that the environment can preserve context outside the repository. They are useful, but they are not a reliable project source of truth because they are:

- Stored outside the repository
- Tied to a local VS Code workspace identity
- Not automatically available to another developer
- Difficult to review in a normal Git change
- Potentially unavailable if the workspace storage is reset or moved

They should therefore be treated as a supplemental cache. Important conclusions need to be promoted into repository-visible files.

### 3.3 What is not currently present

The following components from the proposal were not found in the repository at assessment time:

- `master.md`
- A repository-level `sessions/` directory
- A dedicated session-closeout prompt
- A repository or global `commit-msg` hook for context enforcement
- A formal schema for active context state

The current worktree also contains unfinished modifications and untracked context-related documents. This confirms that the context system must record worktree state explicitly rather than assuming every session ends in a clean commit.

## 4. Capability matrix

| Proposed capability | Current evidence | Feasibility | Honest assessment |
|---|---|---:|---|
| Read project instructions at session start | [` .instructions.md`](../.instructions.md), session prompt | High | Already works conceptually |
| Read recent implementation history | [`REVISIONS.md`](../REVISIONS.md) | High | Already works, but history will grow |
| Navigate dated documentation | [`DOCUMENTATION_INDEX.md`](../DOCUMENTATION_INDEX.md) | High | Already works |
| Preserve detailed session conclusions | Copilot session artifacts | Medium | Works locally, not portable enough |
| Keep a compact current-state anchor | No current `master.md` | High | Straightforward repository addition |
| Maintain an append-only session history | No repository `sessions/` directory | High | Straightforward, but requires discipline |
| Automatically know when a session begins | New Session prompt | Medium | Works when explicitly invoked |
| Automatically know when a session ends | No closeout workflow | Low/Medium | Requires prompt or explicit user action |
| Automatically capture all relevant work | No reliable mechanism | Low | Cannot be inferred safely from chat or Git alone |
| Enforce lifecycle through Git commits | Proposed hook only | Low | Technically possible but operationally undesirable |
| Preserve context across machines | Repository files | High | Works if files are committed and maintained |
| Preserve context across VS Code workspaces | External Copilot memory | Low/Medium | Not guaranteed |
| Prevent stale context from being used | No formal precedence rules | Medium | Requires source-of-truth and freshness rules |
| Keep active context small | Not currently enforced | Medium | Requires a strict ledger size/content policy |
| Preserve raw diagnostic output | Session logs/artifacts | Medium | Possible, but should be selectively linked |
| Protect production safety constraints | [` .instructions.md`](../.instructions.md) | High | Already well established |

## 5. What the proposed system can realistically preserve

### 5.1 Current objective and next action

This is the strongest use case for an active ledger. A properly maintained `master.md` can make the following available immediately:

- The feature or recovery objective currently being worked on
- The current implementation status
- The next concrete action
- Known blockers
- Relevant files
- Safety constraints
- The last completed session

This information is currently spread across the revision ledger, instructions, project documents, and session memories. A single active ledger would reduce orientation time substantially.

### 5.2 Architectural decisions

Architecture decisions can be preserved well when they are recorded with:

- Decision date
- Decision statement
- Reason
- Alternatives rejected
- Consequences
- Link to the detailed session record

The existing technical memory already demonstrates that this information is valuable. The weakness is not the content; it is that the content is not consistently promoted into a stable repository location.

### 5.3 Deployment and safety state

The system can preserve production safety information reliably because the project already has explicit rules:

- `10.109.10.8` is live production
- No unapproved restarts or deployments
- Rollback planning is required
- Development should remain on the local machine

These should remain in the instruction layer and may be summarized in `master.md`. The active ledger should link to the authoritative safety instructions rather than silently replacing them.

### 5.4 Test and verification state

Session logs can preserve:

- Commands executed
- Test results
- Service health checks
- Known failures
- Unverified assumptions

The context system cannot guarantee that a test result is still current. Every verification entry therefore needs a timestamp and scope, such as “local only” or “verified on development machine; not deployed.”

### 5.5 Abandoned approaches and failed investigations

Detailed session files are well suited to preserving:

- Failed implementation approaches
- Root-cause investigations
- Rejected design options
- Tool limitations
- Temporary workarounds

This information should not be placed in the active ledger except as a short linked warning. Otherwise, the active context will become noisy and attention will degrade—the exact problem the proposal is intended to solve.

## 6. What the proposed system cannot reliably preserve

### 6.1 Complete conversational history

No repository Markdown workflow can reliably preserve every useful detail from a long chat. Important conclusions must be deliberately summarized. The system should optimize for decision and state preservation, not transcript capture.

### 6.2 Implicit user intent

The system cannot safely infer whether the user has:

- Changed priorities
- Abandoned a feature
- Authorized deployment
- Changed a safety boundary
- Accepted a workaround

Those transitions must be explicit in the active ledger or in a closeout record.

### 6.3 True real-time system state

A ledger can record the last verified state, but it cannot make that state live. Service status, database contents, PLC connectivity, and production behavior must still be checked when relevant.

Every operational claim should be understood as:

> Last known state at a specific time, verified by a specific method and scope.

### 6.4 Automatic completeness

A Git hook can detect commit messages and files. It cannot know:

- Which reasoning mattered
- Which assumptions were disproven
- Whether a blocker is still active
- Whether a user decision is pending
- Whether the next action is still correct

Automatic generation can create structure, but it cannot replace a deliberate closeout.

## 7. Evaluation of the proposed Git automation

### 7.1 Benefits

The proposed hook would provide:

- A predictable lifecycle signal
- Automatic file creation
- A standard naming convention
- A reminder that session state should be recorded

### 7.2 Risks

The proposed hook also introduces significant risks:

1. **Global scope**  
   The installer changes the developer machine’s global Git behavior rather than only this repository.

2. **Commit rejection**  
   Normal commits would be blocked unless they use one of two conversational prefixes.

3. **Incorrect lifecycle assumptions**  
   A commit is not necessarily the start or end of a session.

4. **Automatic staging**  
   The hook stages generated files without a separate review step.

5. **Generic generated content**  
   The generated closeout contains metadata but cannot capture the actual technical outcome.

6. **Fragile text parsing**  
   Splitting `master.md` by exact headings will fail if headings are changed, duplicated, or reordered.

7. **Cross-platform concerns**  
   The proposed Python hook assumes executable permissions and a particular environment. Windows behavior, Python availability, and Git hook configuration need explicit validation.

8. **Repository contamination**  
   Global hooks could affect unrelated repositories and create unexpected context files.

### 7.3 Assessment

The hook is suitable as a later optional validator, for example checking that a closeout file has required fields. It is not suitable as the primary lifecycle controller.

## 8. Recommended source-of-truth hierarchy

When records disagree, the following precedence should apply:

1. Explicit current user instruction
2. Current verified operational state
3. Current `master.md` active anchor
4. Current project instructions and safety rules
5. Recent session conclusion
6. `REVISIONS.md`
7. Older project documentation
8. Copilot memory artifacts
9. Unverified or undated notes

This hierarchy requires one important rule:

> Copilot memory may suggest context, but repository-visible records and current verification determine what is authoritative.

## 9. Recommended formal workflow

### 9.1 Session start

The session-start workflow should:

1. Read `master.md`, once it exists.
2. Read the current top section of `REVISIONS.md`.
3. Read only the relevant recent session records.
4. Read [` .instructions.md`](../.instructions.md).
5. Read [`DOCUMENTATION_INDEX.md`](../DOCUMENTATION_INDEX.md) when the task involves documentation or project architecture.
6. Check the Git worktree state.
7. Produce a concise state recap.

It should not automatically read every historical session file.

### 9.2 During the session

Context should be updated when one of these events occurs:

- Objective changes
- Blocker changes
- Architecture decision is made
- Verification result changes confidence
- Deployment state changes
- Safety authorization changes
- A workaround becomes permanent

Routine tool calls and ordinary discussion do not need a context entry.

### 9.3 Session closeout

A dedicated closeout workflow should record:

- Session identifier and timestamps
- Objective
- Outcome
- Files changed
- Tests run
- Decisions made
- Blockers
- Unverified assumptions
- Exact next action
- Whether the worktree is clean, dirty, or partially staged

The closeout workflow should update the active ledger only after the session record has been written successfully.

## 10. Proposed acceptance criteria

The context-preservation system should not be considered successful until it demonstrates the following:

### Continuity

- A new session can identify the current objective within one context-loading pass.
- The next technical action is explicit.
- The last session conclusion is discoverable without searching the whole repository.

### Freshness

- Every active-state claim has a verification timestamp.
- Stale facts are marked as stale or superseded.
- Current operational checks are not replaced by historical notes.

### Traceability

- Every major decision links to a detailed record.
- Every session record identifies changed files and verification.
- Every revision entry can be connected to a session or implementation change.

### Safety

- Production restrictions remain visible before any implementation work.
- The system never implies that local verification equals production deployment.
- No automation can restart, reconfigure, or deploy to live systems.

### Portability

- A second developer can understand the active state from repository files alone.
- The workflow does not depend on one user’s VS Code storage.
- Copilot memory loss does not destroy project continuity.

### Attention control

- The active ledger remains short enough to read quickly.
- Historical detail is linked rather than copied into the active ledger.
- Session-start reading is selective and bounded.

## 11. Proposed staged evaluation

### Stage 1: Manual proof of concept

Use repository-visible files and prompts only:

- Add the active ledger
- Add a session directory
- Define a closeout template
- Run the workflow manually for several sessions

No Git hooks or background automation should be used.

### Stage 2: Consistency review

After several sessions, assess:

- Whether the ledger stayed current
- Whether session records were actually useful
- Whether the same facts were duplicated
- Whether closeout was too burdensome
- Whether users trusted the records

### Stage 3: Optional validation

Only after the manual workflow is stable, consider:

- A linter for required headings
- A check for missing timestamps
- A check for broken session links
- A reminder when `master.md` is stale

These checks should warn before they block work.

### Stage 4: Automation decision

Only after evidence exists should the project decide whether automation should:

- Generate templates
- Update indexes
- Validate metadata
- Integrate with Git

Automatic staging and global commit blocking should remain out of scope unless there is a compelling, demonstrated need.

## 12. Proposed decision record

For evaluation purposes, the current recommended decisions are:

| Decision | Recommendation |
|---|---|
| Add an active ledger | Yes |
| Name it `master.md` | Acceptable; `CONTEXT.md` would also be clearer to some users |
| Add repository `sessions/` | Yes |
| Keep `REVISIONS.md` | Yes |
| Keep Copilot memory | Yes, as supplemental memory |
| Add a session-closeout prompt | Yes |
| Require special commit prefixes | No |
| Install a global Git hook | No |
| Automatically stage generated context files | No |
| Commit detailed session logs | Yes, unless a log contains sensitive or excessively large raw output |
| Store raw terminal dumps in the active ledger | No |
| Let memory override repository records | No |
| Add validation later | Yes, after manual proof |

## 13. Conclusion

The proposed context-preservation system can work with the current PCH01 environment, but its useful core is the information architecture—not the commit hook.

The current project already proves that context can be preserved through instructions, revision records, documentation indexes, prompts, and Copilot memory. What is missing is a single current-state anchor and a consistent closeout record.

The honest capability boundary is:

- **Strong:** preserving current objectives, decisions, safety rules, file references, and verified outcomes when explicitly recorded.
- **Moderate:** preserving detailed session history and technical investigation through repository logs.
- **Weak:** automatically inferring session boundaries, user intent, freshness, or the meaning of conversational history.
- **Unsafe:** enforcing the entire model through a global Git hook that blocks ordinary commits and stages files automatically.

The next appropriate step is not coding the automation. It is agreeing on the active-ledger schema, closeout schema, source-of-truth hierarchy, and manual evaluation period.

## 14. Initial implementation status

The first repository-visible implementation has now been established:

- [`master.md`](../master.md) is the active context anchor.
- [`sessions/README.md`](../sessions/README.md) defines session naming, summary requirements, and monthly archiving.
- [`New Session.prompt.md`](../.github/prompts/New%20Session.prompt.md) requires ledger-first startup and bounded recent-session reading.
- [`Session Closeout.prompt.md`](../.github/prompts/Session%20Closeout.prompt.md) defines the closeout procedure.
- [` .instructions.md`](../.instructions.md) makes the workflow mandatory for this workspace.

This is a procedural implementation, not an automated enforcement layer. It deliberately does not install global Git hooks, reject ordinary commits, or automatically stage context files. The workflow should be evaluated across several real sessions before adding validation or automation.
