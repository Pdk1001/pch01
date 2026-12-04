#!/usr/bin/env python3
"""
PCH01 Session Knowledge Base Manager
Purpose: Lightweight SQLite-based session knowledge retention
Created: 2026-11-02 07:04 SAST
"""

import sqlite3
import json
import sys
from datetime import datetime, timedelta
from pathlib import Path
import argparse

class SessionKnowledgeBase:
    def __init__(self, db_path: str = "session_knowledge.db"):
        self.db_path = Path(db_path)
        self.db_path.parent.mkdir(parents=True, exist_ok=True)
        self.conn = None
        self.connect()
    
    def connect(self):
        """Connect to or create the database."""
        self.conn = sqlite3.connect(str(self.db_path))
        self.conn.row_factory = sqlite3.Row
        self._init_schema()
    
    def _init_schema(self):
        """Initialize the database schema."""
        cursor = self.conn.cursor()
        
        # Create tables
        cursor.executescript("""
        -- Pivots (major workstreams)
        CREATE TABLE IF NOT EXISTS pivots (
            id INTEGER PRIMARY KEY,
            name TEXT UNIQUE NOT NULL,
            description TEXT,
            started_at TIMESTAMP NOT NULL,
            ended_at TIMESTAMP,
            status TEXT CHECK(status IN ('active', 'paused', 'completed', 'archived')),
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );
        
        -- Sessions
        CREATE TABLE IF NOT EXISTS sessions (
            id INTEGER PRIMARY KEY,
            session_id TEXT UNIQUE NOT NULL,
            started_at TIMESTAMP NOT NULL,
            ended_at TIMESTAMP,
            objective TEXT,
            status TEXT CHECK(status IN ('in_progress', 'completed', 'blocked', 'interrupted')),
            summary TEXT,
            active_pivot_id INTEGER,
            workspace_path TEXT,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY(active_pivot_id) REFERENCES pivots(id)
        );
        
        -- Findings and decisions
        CREATE TABLE IF NOT EXISTS findings (
            id INTEGER PRIMARY KEY,
            session_id INTEGER NOT NULL,
            pivot_id INTEGER,
            category TEXT CHECK(category IN ('decision', 'finding', 'blocker', 'success', 'failure', 'learning')),
            title TEXT NOT NULL,
            description TEXT,
            context TEXT,
            related_files TEXT,
            timestamp TIMESTAMP NOT NULL,
            is_resolved BOOLEAN DEFAULT 0,
            resolution_notes TEXT,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY(session_id) REFERENCES sessions(id),
            FOREIGN KEY(pivot_id) REFERENCES pivots(id)
        );
        
        -- Blockers and issues
        CREATE TABLE IF NOT EXISTS blockers (
            id INTEGER PRIMARY KEY,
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
        
        -- Document history
        CREATE TABLE IF NOT EXISTS documents (
            id INTEGER PRIMARY KEY,
            session_id INTEGER NOT NULL,
            pivot_id INTEGER,
            file_path TEXT NOT NULL,
            file_type TEXT,
            operation TEXT CHECK(operation IN ('created', 'modified', 'archived', 'deleted')),
            purpose TEXT,
            key_updates TEXT,
            timestamp TIMESTAMP NOT NULL,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY(session_id) REFERENCES sessions(id),
            FOREIGN KEY(pivot_id) REFERENCES pivots(id)
        );
        
        -- Git commits
        CREATE TABLE IF NOT EXISTS code_changes (
            id INTEGER PRIMARY KEY,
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
        
        -- Create indexes
        CREATE INDEX IF NOT EXISTS idx_sessions_started ON sessions(started_at DESC);
        CREATE INDEX IF NOT EXISTS idx_sessions_pivot ON sessions(active_pivot_id);
        CREATE INDEX IF NOT EXISTS idx_findings_pivot ON findings(pivot_id);
        CREATE INDEX IF NOT EXISTS idx_findings_timestamp ON findings(timestamp DESC);
        CREATE INDEX IF NOT EXISTS idx_blockers_status ON blockers(status);
        CREATE INDEX IF NOT EXISTS idx_pivots_status ON pivots(status);
        """)
        
        self.conn.commit()
    
    def new_pivot(self, name: str, description: str = None, status: str = "active") -> int:
        """Create a new pivot."""
        cursor = self.conn.cursor()
        cursor.execute(
            "INSERT INTO pivots (name, description, started_at, status) VALUES (?, ?, ?, ?)",
            (name, description, datetime.now().isoformat(), status)
        )
        self.conn.commit()
        return cursor.lastrowid
    
    def start_session(self, session_id: str, objective: str, pivot_name: str = None, workspace: str = None) -> int:
        """Start a new session."""
        cursor = self.conn.cursor()
        
        pivot_id = None
        if pivot_name:
            cursor.execute("SELECT id FROM pivots WHERE name = ?", (pivot_name,))
            row = cursor.fetchone()
            if row:
                pivot_id = row['id']
        
        cursor.execute(
            "INSERT INTO sessions (session_id, started_at, objective, status, active_pivot_id, workspace_path) VALUES (?, ?, ?, ?, ?, ?)",
            (session_id, datetime.now().isoformat(), objective, 'in_progress', pivot_id, workspace or str(Path.cwd()))
        )
        self.conn.commit()
        print(f"✓ Session started: {session_id}")
        return cursor.lastrowid
    
    def end_session(self, session_id: str, status: str = "completed", summary: str = None):
        """End a session."""
        cursor = self.conn.cursor()
        cursor.execute(
            "UPDATE sessions SET ended_at = ?, status = ?, summary = ? WHERE session_id = ?",
            (datetime.now().isoformat(), status, summary, session_id)
        )
        self.conn.commit()
        print(f"✓ Session ended: {session_id}")
    
    def add_finding(self, session_id: str, category: str, title: str, description: str = None, pivot_name: str = None, context: str = None):
        """Log a finding or decision."""
        cursor = self.conn.cursor()
        
        cursor.execute("SELECT id FROM sessions WHERE session_id = ?", (session_id,))
        session_row = cursor.fetchone()
        if not session_row:
            print(f"ERROR: Session not found: {session_id}")
            return
        
        pivot_id = None
        if pivot_name:
            cursor.execute("SELECT id FROM pivots WHERE name = ?", (pivot_name,))
            pivot_row = cursor.fetchone()
            if pivot_row:
                pivot_id = pivot_row['id']
        
        cursor.execute(
            "INSERT INTO findings (session_id, pivot_id, category, title, description, context, timestamp) VALUES (?, ?, ?, ?, ?, ?, ?)",
            (session_row['id'], pivot_id, category, title, description, context, datetime.now().isoformat())
        )
        self.conn.commit()
        print(f"✓ Finding logged: [{category}] {title}")
    
    def add_blocker(self, session_id: str, title: str, severity: str, description: str = None, pivot_name: str = None):
        """Log a blocker."""
        cursor = self.conn.cursor()
        
        cursor.execute("SELECT id FROM sessions WHERE session_id = ?", (session_id,))
        session_row = cursor.fetchone()
        if not session_row:
            print(f"ERROR: Session not found: {session_id}")
            return
        
        pivot_id = None
        if pivot_name:
            cursor.execute("SELECT id FROM pivots WHERE name = ?", (pivot_name,))
            pivot_row = cursor.fetchone()
            if pivot_row:
                pivot_id = pivot_row['id']
        
        cursor.execute(
            "INSERT INTO blockers (session_id, pivot_id, title, description, severity, status) VALUES (?, ?, ?, ?, ?, ?)",
            (session_row['id'], pivot_id, title, description, severity, 'active')
        )
        self.conn.commit()
        print(f"✓ Blocker logged: [{severity}] {title}")
    
    def get_recent_findings(self, days: int = 30, pivot_name: str = None):
        """Get recent findings."""
        cursor = self.conn.cursor()
        
        cutoff = (datetime.now() - timedelta(days=days)).isoformat()
        
        if pivot_name:
            cursor.execute("""
                SELECT f.timestamp, p.name as pivot, f.category, f.title, f.is_resolved
                FROM findings f
                LEFT JOIN pivots p ON f.pivot_id = p.id
                WHERE f.timestamp >= ? AND p.name = ?
                ORDER BY f.timestamp DESC
            """, (cutoff, pivot_name))
        else:
            cursor.execute("""
                SELECT f.timestamp, p.name as pivot, f.category, f.title, f.is_resolved
                FROM findings f
                LEFT JOIN pivots p ON f.pivot_id = p.id
                WHERE f.timestamp >= ?
                ORDER BY f.timestamp DESC
            """, (cutoff,))
        
        rows = cursor.fetchall()
        print(f"\n📚 Recent Findings (Last {days} days):")
        print(f"{'When':<20} {'Pivot':<20} {'Type':<12} {'Title':<40} {'Status':<10}")
        print("-" * 102)
        for row in rows:
            status = "RESOLVED" if row['is_resolved'] else "OPEN"
            print(f"{row['timestamp'][:19]:<20} {(row['pivot'] or '-'):<20} {row['category']:<12} {row['title'][:40]:<40} {status:<10}")
    
    def get_active_blockers(self, pivot_name: str = None):
        """Get active blockers."""
        cursor = self.conn.cursor()
        
        if pivot_name:
            cursor.execute("""
                SELECT b.severity, p.name as pivot, b.title, b.status
                FROM blockers b
                LEFT JOIN pivots p ON b.pivot_id = p.id
                WHERE b.status IN ('active', 'waiting') AND p.name = ?
                ORDER BY 
                    CASE b.severity WHEN 'critical' THEN 1 WHEN 'high' THEN 2 WHEN 'medium' THEN 3 ELSE 4 END,
                    b.created_at DESC
            """, (pivot_name,))
        else:
            cursor.execute("""
                SELECT b.severity, p.name as pivot, b.title, b.status
                FROM blockers b
                LEFT JOIN pivots p ON b.pivot_id = p.id
                WHERE b.status IN ('active', 'waiting')
                ORDER BY 
                    CASE b.severity WHEN 'critical' THEN 1 WHEN 'high' THEN 2 WHEN 'medium' THEN 3 ELSE 4 END,
                    b.created_at DESC
            """)
        
        rows = cursor.fetchall()
        print(f"\n🚧 Active Blockers:")
        print(f"{'Severity':<12} {'Pivot':<20} {'Title':<40} {'Status':<10}")
        print("-" * 82)
        for row in rows:
            print(f"{row['severity']:<12} {(row['pivot'] or '-'):<20} {row['title'][:40]:<40} {row['status']:<10}")
    
    def get_recent_sessions(self, days: int = 30):
        """Get recent sessions."""
        cursor = self.conn.cursor()
        
        cutoff = (datetime.now() - timedelta(days=days)).isoformat()
        
        cursor.execute("""
            SELECT s.started_at, s.active_pivot_id, p.name as pivot, s.objective, s.status, s.ended_at
            FROM sessions s
            LEFT JOIN pivots p ON s.active_pivot_id = p.id
            WHERE s.started_at >= ?
            ORDER BY s.started_at DESC
        """, (cutoff,))
        
        rows = cursor.fetchall()
        print(f"\n📋 Recent Sessions (Last {days} days):")
        print(f"{'Started':<20} {'Pivot':<20} {'Objective':<40} {'Status':<12}")
        print("-" * 92)
        for row in rows:
            print(f"{row['started_at'][:19]:<20} {(row['pivot'] or '-'):<20} {row['objective'][:40]:<40} {row['status']:<12}")
    
    def get_pivots(self):
        """Get all pivots."""
        cursor = self.conn.cursor()
        cursor.execute("""
            SELECT name, status, started_at, ended_at
            FROM pivots
            ORDER BY started_at DESC
        """)
        
        rows = cursor.fetchall()
        print(f"\n🎯 Project Pivots:")
        print(f"{'Name':<30} {'Status':<12} {'Started':<20} {'Ended':<20}")
        print("-" * 82)
        for row in rows:
            ended = row['ended_at'][:19] if row['ended_at'] else "Active"
            print(f"{row['name']:<30} {row['status']:<12} {row['started_at'][:19]:<20} {ended:<20}")
    
    def startup_summary(self, days: int = 30):
        """Show startup summary."""
        print("\n" + "=" * 80)
        print("PCH01 SESSION KNOWLEDGE BASE - STARTUP SUMMARY")
        print(f"Last {days} days")
        print("=" * 80)
        
        self.get_pivots()
        self.get_recent_sessions(days)
        self.get_active_blockers()
        self.get_recent_findings(days)
        
        print("\n" + "=" * 80 + "\n")


def main():
    parser = argparse.ArgumentParser(description="PCH01 Session Knowledge Base Manager")
    subparsers = parser.add_subparsers(dest="command", help="Commands")
    
    # init
    subparsers.add_parser("init", help="Initialize the database")
    
    # start
    start_parser = subparsers.add_parser("start", help="Start a session")
    start_parser.add_argument("session_id", help="Session identifier")
    start_parser.add_argument("objective", help="Session objective")
    start_parser.add_argument("--pivot", help="Active pivot name")
    start_parser.add_argument("--workspace", help="Workspace path")
    
    # end
    end_parser = subparsers.add_parser("end", help="End a session")
    end_parser.add_argument("session_id", help="Session identifier")
    end_parser.add_argument("--status", default="completed", help="Session status")
    end_parser.add_argument("--summary", help="Session summary")
    
    # finding
    finding_parser = subparsers.add_parser("finding", help="Log a finding")
    finding_parser.add_argument("session_id", help="Session identifier")
    finding_parser.add_argument("category", choices=["decision", "finding", "blocker", "success", "failure", "learning"])
    finding_parser.add_argument("title", help="Finding title")
    finding_parser.add_argument("--description", help="Detailed description")
    finding_parser.add_argument("--pivot", help="Pivot name")
    finding_parser.add_argument("--context", help="Context or code snippet")
    
    # blocker
    blocker_parser = subparsers.add_parser("blocker", help="Log a blocker")
    blocker_parser.add_argument("session_id", help="Session identifier")
    blocker_parser.add_argument("title", help="Blocker title")
    blocker_parser.add_argument("severity", choices=["critical", "high", "medium", "low"])
    blocker_parser.add_argument("--description", help="Detailed description")
    blocker_parser.add_argument("--pivot", help="Pivot name")
    
    # new-pivot
    pivot_parser = subparsers.add_parser("new-pivot", help="Create a new pivot")
    pivot_parser.add_argument("name", help="Pivot name")
    pivot_parser.add_argument("--description", help="Pivot description")
    pivot_parser.add_argument("--status", default="active", help="Pivot status")
    
    # queries
    subparsers.add_parser("pivots", help="Show all pivots")
    
    findings_parser = subparsers.add_parser("findings", help="Show recent findings")
    findings_parser.add_argument("--pivot", help="Filter by pivot")
    findings_parser.add_argument("--days", type=int, default=30, help="Days lookback")
    
    blockers_parser = subparsers.add_parser("blockers", help="Show active blockers")
    blockers_parser.add_argument("--pivot", help="Filter by pivot")
    
    sessions_parser = subparsers.add_parser("sessions", help="Show recent sessions")
    sessions_parser.add_argument("--days", type=int, default=30, help="Days lookback")
    
    summary_parser = subparsers.add_parser("summary", help="Show startup summary")
    summary_parser.add_argument("--days", type=int, default=30, help="Days lookback")
    
    args = parser.parse_args()
    
    kb = SessionKnowledgeBase()
    
    if args.command == "init":
        print("✓ Database initialized")
    elif args.command == "start":
        kb.start_session(args.session_id, args.objective, args.pivot, args.workspace)
    elif args.command == "end":
        kb.end_session(args.session_id, args.status, args.summary)
    elif args.command == "finding":
        kb.add_finding(args.session_id, args.category, args.title, args.description, args.pivot, args.context)
    elif args.command == "blocker":
        kb.add_blocker(args.session_id, args.title, args.severity, args.description, args.pivot)
    elif args.command == "new-pivot":
        kb.new_pivot(args.name, args.description, args.status)
    elif args.command == "pivots":
        kb.get_pivots()
    elif args.command == "findings":
        kb.get_recent_findings(args.days, args.pivot)
    elif args.command == "blockers":
        kb.get_active_blockers(args.pivot)
    elif args.command == "sessions":
        kb.get_recent_sessions(args.days)
    elif args.command == "summary":
        kb.startup_summary(args.days)
    else:
        parser.print_help()


if __name__ == "__main__":
    main()
