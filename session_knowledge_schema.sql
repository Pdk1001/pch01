-- PCH01 Session Knowledge Base Schema
-- Purpose: Retain timestamped session information for cross-session continuity
-- Created: 2026-11-02 07:04 SAST

-- Metadata and versioning
CREATE TABLE IF NOT EXISTS schema_info (
  key TEXT PRIMARY KEY,
  value TEXT,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT OR IGNORE INTO schema_info (key, value) VALUES ('version', '1.0.0');
INSERT OR IGNORE INTO schema_info (key, value) VALUES ('created', '2026-11-02 07:04 SAST');

-- Session records
CREATE TABLE IF NOT EXISTS sessions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  session_id TEXT UNIQUE NOT NULL,  -- UUID or session identifier
  started_at TIMESTAMP NOT NULL,
  ended_at TIMESTAMP,
  objective TEXT,
  status TEXT CHECK(status IN ('in_progress', 'completed', 'blocked', 'interrupted')),
  summary TEXT,
  active_pivot TEXT,  -- Primary workstream focus
  workspace_path TEXT,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sessions_started ON sessions(started_at DESC);
CREATE INDEX IF NOT EXISTS idx_sessions_pivot ON sessions(active_pivot);

-- Work pivots (major topic areas with lifespan)
CREATE TABLE IF NOT EXISTS pivots (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT UNIQUE NOT NULL,  -- e.g., "Off-site Dashboard", "Utilities Tracking"
  description TEXT,
  started_at TIMESTAMP NOT NULL,
  ended_at TIMESTAMP,
  status TEXT CHECK(status IN ('active', 'paused', 'completed', 'archived')),
  parent_pivot_id INTEGER,  -- For hierarchical pivots
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY(parent_pivot_id) REFERENCES pivots(id)
);

CREATE INDEX IF NOT EXISTS idx_pivots_status ON pivots(status);
CREATE INDEX IF NOT EXISTS idx_pivots_started ON pivots(started_at DESC);

-- Key decisions and findings
CREATE TABLE IF NOT EXISTS findings (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  session_id INTEGER NOT NULL,
  pivot_id INTEGER,
  category TEXT CHECK(category IN ('decision', 'finding', 'blocker', 'success', 'failure', 'learning')),
  title TEXT NOT NULL,
  description TEXT,
  context TEXT,  -- Additional context or code snippets
  related_files TEXT,  -- JSON array of file paths
  timestamp TIMESTAMP NOT NULL,
  is_resolved BOOLEAN DEFAULT 0,
  resolution_notes TEXT,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY(session_id) REFERENCES sessions(id),
  FOREIGN KEY(pivot_id) REFERENCES pivots(id)
);

CREATE INDEX IF NOT EXISTS idx_findings_pivot ON findings(pivot_id);
CREATE INDEX IF NOT EXISTS idx_findings_category ON findings(category);
CREATE INDEX IF NOT EXISTS idx_findings_timestamp ON findings(timestamp DESC);

-- Blockers and issues
CREATE TABLE IF NOT EXISTS blockers (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  session_id INTEGER NOT NULL,
  pivot_id INTEGER,
  title TEXT NOT NULL,
  description TEXT,
  severity TEXT CHECK(severity IN ('critical', 'high', 'medium', 'low')),
  status TEXT CHECK(status IN ('active', 'resolved', 'deferred', 'waiting')),
  blocked_until_date TIMESTAMP,
  resolution TEXT,
  resolved_at TIMESTAMP,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY(session_id) REFERENCES sessions(id),
  FOREIGN KEY(pivot_id) REFERENCES pivots(id)
);

CREATE INDEX IF NOT EXISTS idx_blockers_status ON blockers(status);
CREATE INDEX IF NOT EXISTS idx_blockers_severity ON blockers(severity);

-- Document history and references
CREATE TABLE IF NOT EXISTS documents (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  session_id INTEGER NOT NULL,
  pivot_id INTEGER,
  file_path TEXT NOT NULL,
  file_type TEXT,  -- 'markdown', 'code', 'config', 'log', etc.
  operation TEXT CHECK(operation IN ('created', 'modified', 'archived', 'deleted')),
  purpose TEXT,  -- Why it was created/modified
  key_updates TEXT,  -- Summary of changes
  timestamp TIMESTAMP NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY(session_id) REFERENCES sessions(id),
  FOREIGN KEY(pivot_id) REFERENCES pivots(id)
);

CREATE INDEX IF NOT EXISTS idx_documents_file ON documents(file_path);
CREATE INDEX IF NOT EXISTS idx_documents_pivot ON documents(pivot_id);
CREATE INDEX IF NOT EXISTS idx_documents_timestamp ON documents(timestamp DESC);

-- Git commits and code changes
CREATE TABLE IF NOT EXISTS code_changes (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  session_id INTEGER NOT NULL,
  pivot_id INTEGER,
  commit_hash TEXT,
  commit_message TEXT,
  files_changed INTEGER,
  insertions INTEGER,
  deletions INTEGER,
  author TEXT,
  timestamp TIMESTAMP NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY(session_id) REFERENCES sessions(id),
  FOREIGN KEY(pivot_id) REFERENCES pivots(id)
);

CREATE INDEX IF NOT EXISTS idx_code_changes_pivot ON code_changes(pivot_id);
CREATE INDEX IF NOT EXISTS idx_code_changes_timestamp ON code_changes(timestamp DESC);

-- Dependencies between sessions or pivots
CREATE TABLE IF NOT EXISTS dependencies (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  from_session_id INTEGER,
  to_session_id INTEGER,
  from_pivot_id INTEGER,
  to_pivot_id INTEGER,
  dependency_type TEXT CHECK(dependency_type IN ('blocks', 'depends_on', 'related_to', 'supersedes')),
  description TEXT,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY(from_session_id) REFERENCES sessions(id),
  FOREIGN KEY(to_session_id) REFERENCES sessions(id),
  FOREIGN KEY(from_pivot_id) REFERENCES pivots(id),
  FOREIGN KEY(to_pivot_id) REFERENCES pivots(id)
);

-- Tags for cross-cutting concerns
CREATE TABLE IF NOT EXISTS tags (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT UNIQUE NOT NULL,
  description TEXT,
  color TEXT DEFAULT '#808080'
);

CREATE TABLE IF NOT EXISTS tagged_items (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  tag_id INTEGER NOT NULL,
  item_type TEXT CHECK(item_type IN ('session', 'pivot', 'finding', 'blocker')),
  item_id INTEGER NOT NULL,
  FOREIGN KEY(tag_id) REFERENCES tags(id)
);

CREATE INDEX IF NOT EXISTS idx_tagged_items_tag ON tagged_items(tag_id);

-- Quick access view for "last 30 days" findings by pivot
CREATE VIEW IF NOT EXISTS recent_findings_by_pivot AS
SELECT 
  p.name as pivot_name,
  f.category,
  f.title,
  f.description,
  f.timestamp,
  f.is_resolved,
  f.resolution_notes
FROM findings f
JOIN pivots p ON f.pivot_id = p.id
WHERE f.timestamp >= datetime('now', '-30 days')
ORDER BY p.name, f.timestamp DESC;

-- Quick access view for active blockers
CREATE VIEW IF NOT EXISTS active_blockers_by_pivot AS
SELECT 
  p.name as pivot_name,
  b.severity,
  b.title,
  b.description,
  b.status,
  b.blocked_until_date
FROM blockers b
JOIN pivots p ON b.pivot_id = p.id
WHERE b.status IN ('active', 'waiting')
ORDER BY b.severity DESC, b.created_at DESC;
