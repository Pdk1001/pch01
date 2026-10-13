# Context Engineering System: Dual-Layer Session Architecture

This comprehensive specification outlines the **Dual-Layer Context Engineering System** designed to eliminate context rot, attention degradation, and stale documentation in AI-assisted coding sessions. It enforces absolute state continuity across multiple projects, accommodating both **Python** and **Go** ecosystems.

---

## 🏗️ 1. System Architecture Blueprint

The system divides project context into two distinct operational layers: an active/high-level ledger in the root repository and verbose historical deep dives inside an isolated directory.

```text
your-repository/
├── master.md                       # The active context anchor & chronological index
├── .cursorrules                   # System constraints forcing AI compliance
└── sessions/
    ├── 2026-10-11-01_auth-log.md   # Chronological detailed session logs
    └── 2026-10-11-02_go-ledger.md  # Detailed logs (untracked by active prompts)
```

### Layer 1: The Active Ledger (`master.md`)
* **Active Context Anchor (Top Component):** A high-density snapshot providing the current state, active blocker lists, and the explicit next step. This is overwritten at every transition.
* **Chronological Index (Bottom Component):** An append-only list mapping every closed workspace session to relative Markdown links (`./sessions/YYYY-MM-DD-SS_topic.md`).

### Layer 2: Detailed Logs (`/sessions/`)
* Houses large compiler diagnostics, terminal outputs, raw data structures, and abandoned paths.
* Keeps verbose token clutter isolated so your AI coding window stays lightweight.

---

## 🤖 2. AI Agent System Rules (`.cursorrules`)

Place this file in the root directory of your project to explicitly force AI tools (Cursor, Claude Code, Aider) to natively ingest, maintain, and respect the tracking system.

```markdown
# Context Engineering & State Tracking System Rules

## INVARIANT PRIORITY #1: Context Ingestion
Before executing any file modifications, terminal tasks, or code generation, you MUST read the `master.md` file located at the repository root. Absorb the active objective, architectural flags, and prior constraints. Do not request info already defined there.

## Lifecycle Enforcement Keywords
You must structure your workspace operations around two lifecycle states driven by your commit messages:

1. **Session Recap** (Prefix: `Session Recap:` or `Recap:`)
   - Run this at the start of a session or when re-orienting goals.
   - Action: Update the "Active Context Anchor" section at the top of `master.md` with the current objective, current status, and a bulleted list of next technical steps.

2. **Session Conclude** (Prefix: `Session Conclude:` or `Conclude:`)
   - Run this before terminating work or switching features.
   - Action: Generate a deep-dive file inside `sessions/YYYY-MM-DD-SS_topic.md` containing full context logs, modified files, and blockades.
   - Action: Wipe the active anchor in `master.md` and append a timestamped line with a relative path markdown link to the new session file.

## Output Session File Template Format
All files generated inside `sessions/` must use this explicit structure:
# Session Log: [YYYY-MM-DD-SS] [Brief Descriptive Topic]
- **Operational Status:** [Complete / Interrupted / Blocked]
- **Staged Code Changes:** [File paths and high-level summaries]
- **Deep-Dive Technical Background:** [Architecture decisions, API quirks, or compiler logs]
- **Next Transition Anchor:** [Exact line, function, or file to touch next]
```

---

## ⚙️ 3. Polyglot Git Automation Script

Save the following file as `init_context_enforcer.py` and execute it to globally configure your local workstation environment.

```python
#!/usr/bin/env python3
import os
import subprocess
import sys

HOOK_CODE = """#!/usr/bin/env python3
import os
import sys
import subprocess
from datetime import datetime

commit_msg_file = sys.argv[1]
with open(commit_msg_file, 'r') as f:
    commit_msg = f.read().strip()

# Normalise message check
is_recap = commit_msg.lower().startswith(('session recap', 'recap'))
is_conclude = commit_msg.lower().startswith(('session conclude', 'conclude'))

if not (is_recap or is_conclude):
    print("[CONTEXT ENFORCER ERROR]: Commit blocked!")
    print("Your commit message must begin with 'Session Recap' or 'Session Conclude'.")
    print("Example: git commit -m \"Session Recap: Implemented user engine\"")
    sys.exit(1)

# Ensure architecture components exist
os.makedirs('sessions', exist_ok=True)
if not os.path.exists('master.md'):
    with open('master.md', 'w') as f:
        f.write("# Project Master Context Ledger\n\n## Active Context Anchor\nNone\n\n## History Index\n")

timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
date_prefix = datetime.now().strftime("%Y-%m-%d")

# Check environment characteristics
is_go_project = os.path.exists('go.mod')

if is_recap:
    # Handle Active Anchor Initialization
    with open('master.md', 'r') as f:
        content = f.read()
    
    anchor_header = "## Active Context Anchor"
    history_header = "## History Index"
    
    if anchor_header in content and history_header in content:
        parts = content.split(anchor_header)
        sub_parts = parts[1].split(history_header)
        
        new_anchor = f"\\n- **Initialized:** {timestamp}\\n- **Goal:** {commit_msg}\\n\\n"
        updated_content = f"{parts[0]}{anchor_header}{new_anchor}{history_header}{sub_parts[1]}"
        
        with open('master.md', 'w') as f:
            f.write(updated_content)

elif is_conclude:
    # Compute sequence suffix safely
    existing = [f for f in os.listdir('sessions') if f.startswith(date_prefix)]
    seq = len(existing) + 1
    sanitised_topic = "".join([c if c.isalnum() else "_" for c in commit_msg.split(":")[-1].strip()]).lower()[:30]
    session_filename = f"sessions/{date_prefix}-{seq:02d}_{sanitised_topic}.md"
    
    # Document detailed session history
    with open(session_filename, 'w') as f:
        f.write(f"# Session Log: {date_prefix}-{seq:02d}\\n")
        f.write(f"- **Concluded At:** {timestamp}\\n")
        f.write(f"- **Summary:** {commit_msg}\\n")
        f.write(f"- **Ecosystem Environment:** {'Go / Golang' if is_go_project else 'Python / Default'}\\n\\n")
        f.write("## Context Log & Notes\\nGenerated via automation. Add stack traces here.\\n")
    
    # Append index pointer and clean active anchor block
    with open('master.md', 'r') as f:
        content = f.read()
        
    parts = content.split("## Active Context Anchor")
    sub_parts = parts[1].split("## History Index")
    
    history_entry = f"\\n* [{timestamp}] [{commit_msg}]({session_filename})"
    updated_content = f"{parts[0]}## Active Context Anchor\\n- **Status:** Standby. Ready for next session recap.\\n\\n## History Index{history_entry}{sub_parts[1]}"
    
    with open('master.md', 'w') as f:
        f.write(updated_content)
        
    # Auto-stage generated tracking components
    subprocess.run(['git', 'add', 'master.md', session_filename], stdout=subprocess.DEVNULL)

sys.exit(0)
"""

def install_global_hooks():
    # Fetch user git core hooks path configuration
    try:
        global_template_dir = subprocess.check_output(
            ['git', 'config', '--global', 'core.hooksPath'], 
            stderr=subprocess.STDOUT
        ).decode().strip()
    except subprocess.CalledProcessError:
        # Default fallback folder path if unset
        home = os.path.expanduser("~")
        global_template_dir = os.path.join(home, ".git_templates", "hooks")
        subprocess.run(['git', 'config', '--global', 'core.hooksPath', global_template_dir])

    os.makedirs(global_template_dir, exist_ok=True)
    hook_path = os.path.join(global_template_dir, "commit-msg")
    
    with open(hook_path, 'w') as f:
        f.write(HOOK_CODE)
        
    os.chmod(hook_path, 0o755)
    print(f"[SUCCESS]: Global context enforcer successfully linked at: {hook_path}")
    print("Run 'git init' inside existing repositories to instantly apply changes.")

if __name__ == "__main__":
    install_global_hooks()
```

---

## 🚀 4. How to Use the Operational Lifecycle

Follow these steps during your normal daily routine to maintain a pristine context trail:

```text
[Start Session] ──> git commit --allow-empty -m "Recap: Adding Go gRPC engine"
                        │
                        ▼ (Automation triggers: master.md top anchor updates)
                [Work with AI Assistant / Code Modifications]
                        │
                        ▼ (When complete or changing tasks)
[End Session]   ──> git commit -am "Conclude: Authentication layer verified"
                        │
                        ▼ (Automation triggers: Creates session doc & appends ledger link)
```

1. **Step 1: Open the Session Workspace**
   Run an empty recap commit to signal your objective to the framework:
   ```bash
   git commit --allow-empty -m "Session Recap: Designing ledger schema"
   ```
2. **Step 2: Prompt your Assistant**
   Your coding agent reads the modified `master.md` and immediately has full context without wasting tokens on back-and-forth chat history.
3. **Step 3: Freeze and Conclude State**
   Commit your files at the milestone using the conclude keyword:
   ```bash
   git commit -am "Session Conclude: Database tables established and tested"
   ```
   The engine automatically archives your logs, files a index reference, and pre-stages the updated documentation files instantly.
