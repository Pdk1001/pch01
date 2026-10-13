# Session History Policy

**Created:** 2026-10-12 08:55 SAST  
**Last verified:** 2026-10-12 08:55 SAST  
**Status:** Active  
**Author:** PCH01 Engineering Team

---

## Purpose

This directory contains detailed, repository-visible session conclusions for the PCH01 Production Monitoring project.

## Naming

Use:

```text
YYYY-MM-DD-01_topic.md
```

Use a new sequence number for separate meaningful sessions on the same date.

## When to create a session record

Create a record when:

- A meaningful objective is completed
- Work is interrupted or blocked
- The active objective changes
- An architectural or operational decision is made
- The user requests a session closeout

Do not create a file only because the calendar day changed.

## Required summary sections

Every session record must begin with:

1. Status and timestamps
2. Executive summary
3. Decisions
4. Open issues and blockers
5. Exact next action

Detailed technical notes may follow those sections. Keep raw terminal output and large diagnostics outside the automatically read summary sections.

## Reading policy

At session start:

- Read the compact summaries of the last three meaningful sessions.
- Read detailed sections only when relevant to the current task.
- Do not read the entire historical directory automatically.

## Monthly archives

At the start of a new month, summarize the previous month's meaningful work in `sessions/_monthly/YYYY-MM.md`. Archive detailed records only after the monthly summary links to them. Monthly archives are on-demand and are not part of normal session-start ingestion.
