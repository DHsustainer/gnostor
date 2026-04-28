package migrations

import (
	_ "embed"
)

func init() {
	Registry = append(Registry, Migration{
		Version:     2,
		Description: "Complete Gnostor schema with 3-layer memory system",
		Up: `-- Layer 1: Hot (Episodic) - TTL 7 days
CREATE TABLE IF NOT EXISTS sessions (
    id          TEXT PRIMARY KEY,
    agent_id    TEXT NOT NULL,
    user_id     TEXT NOT NULL DEFAULT 'default',
    project     TEXT NOT NULL DEFAULT '',
    channel     TEXT DEFAULT 'telegram',
    goal        TEXT,
    summary     TEXT,
    mood        TEXT,
    started_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    ended_at    DATETIME
);

CREATE INDEX IF NOT EXISTS idx_sessions_agent ON sessions(agent_id, user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_started ON sessions(started_at);

CREATE TABLE IF NOT EXISTS episodes (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id  TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    agent_id    TEXT NOT NULL,
    user_id     TEXT NOT NULL DEFAULT 'default',
    project     TEXT NOT NULL DEFAULT '',
    title       TEXT NOT NULL,
    type        TEXT NOT NULL DEFAULT 'discovery',
    content     TEXT NOT NULL,
    topic_key   TEXT,
    importance  INTEGER DEFAULT 5,
    emotion     TEXT,
    privacy_tier TEXT DEFAULT 'public',
    language    TEXT DEFAULT 'es',
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    expires_at  DATETIME DEFAULT (datetime('now', '+7 days'))
);

CREATE TABLE IF NOT EXISTS episode_tags (
    episode_id  INTEGER NOT NULL REFERENCES episodes(id) ON DELETE CASCADE,
    tag         TEXT NOT NULL,
    PRIMARY KEY (episode_id, tag)
);
CREATE INDEX IF NOT EXISTS idx_etags_tag ON episode_tags(tag);

-- FTS5 for episodes
CREATE VIRTUAL TABLE IF NOT EXISTS episodes_fts USING fts5(
    title, content, type, topic_key,
    content='episodes', content_rowid='id',
    tokenize='unicode61'
);

-- Triggers to keep FTS in sync
CREATE TRIGGER IF NOT EXISTS episodes_ai AFTER INSERT ON episodes BEGIN
    INSERT INTO episodes_fts(rowid, title, content, type, topic_key)
    VALUES (new.id, new.title, new.content, new.type, new.topic_key);
END;

CREATE TRIGGER IF NOT EXISTS episodes_ad AFTER DELETE ON episodes BEGIN
    INSERT INTO episodes_fts(episodes_fts, rowid, title, content, type, topic_key)
    VALUES ('delete', old.id, old.title, old.content, old.type, old.topic_key);
END;

CREATE INDEX IF NOT EXISTS idx_episodes_session ON episodes(session_id);
CREATE INDEX IF NOT EXISTS idx_episodes_agent ON episodes(agent_id, user_id);
CREATE INDEX IF NOT EXISTS idx_episodes_expires ON episodes(expires_at);
CREATE INDEX IF NOT EXISTS idx_episodes_topic ON episodes(topic_key);
CREATE INDEX IF NOT EXISTS idx_episodes_type ON episodes(type);
CREATE INDEX IF NOT EXISTS idx_episodes_importance ON episodes(importance DESC);

-- Layer 2: Warm (Semantic) - Indefinite
CREATE TABLE IF NOT EXISTS facts (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    agent_id    TEXT NOT NULL,
    user_id     TEXT NOT NULL DEFAULT 'default',
    project     TEXT NOT NULL DEFAULT '',
    title       TEXT NOT NULL,
    type        TEXT NOT NULL DEFAULT 'pattern',
    content     TEXT NOT NULL,
    topic_key   TEXT UNIQUE,
    importance  INTEGER DEFAULT 5,
    revision    INTEGER DEFAULT 0,
    source_count INTEGER DEFAULT 1,
    source_ids  TEXT DEFAULT '[]',
    confidence  REAL DEFAULT 1.0,
    tags        TEXT DEFAULT '[]',
    privacy_tier TEXT DEFAULT 'public',
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS fact_tags (
    fact_id     INTEGER NOT NULL REFERENCES facts(id) ON DELETE CASCADE,
    tag         TEXT NOT NULL,
    PRIMARY KEY (fact_id, tag)
);
CREATE INDEX IF NOT EXISTS idx_ftags_tag ON fact_tags(tag);

-- FTS5 for facts
CREATE VIRTUAL TABLE IF NOT EXISTS facts_fts USING fts5(
    title, content, type, topic_key,
    content='facts', content_rowid='id',
    tokenize='unicode61'
);

-- Triggers for facts FTS
CREATE TRIGGER IF NOT EXISTS facts_ai AFTER INSERT ON facts BEGIN
    INSERT INTO facts_fts(rowid, title, content, type, topic_key)
    VALUES (new.id, new.title, new.content, new.type, new.topic_key);
END;

CREATE TRIGGER IF NOT EXISTS facts_ad AFTER DELETE ON facts BEGIN
    INSERT INTO facts_fts(facts_fts, rowid, title, content, type, topic_key)
    VALUES ('delete', old.id, old.title, old.content, old.type, old.topic_key);
END;

CREATE TRIGGER IF NOT EXISTS facts_au AFTER UPDATE ON facts BEGIN
    INSERT INTO facts_fts(facts_fts, rowid, title, content, type, topic_key)
    VALUES ('delete', old.id, old.title, old.content, old.type, old.topic_key);
    INSERT INTO facts_fts(rowid, title, content, type, topic_key)
    VALUES (new.id, new.title, new.content, new.type, new.topic_key);
END;

-- Vector embeddings for facts (using sqlite-vec)
CREATE VIRTUAL TABLE IF NOT EXISTS facts_vec USING vec0(
    fact_id INTEGER PRIMARY KEY,
    embedding float[384]
);

CREATE INDEX IF NOT EXISTS idx_facts_agent ON facts(agent_id, user_id);
CREATE INDEX IF NOT EXISTS idx_facts_topic ON facts(topic_key);
CREATE INDEX IF NOT EXISTS idx_facts_type ON facts(type);
CREATE INDEX IF NOT EXISTS idx_facts_importance ON facts(importance DESC);

-- Knowledge Graph (relationships between entities)
CREATE TABLE IF NOT EXISTS relationships (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    subject     TEXT NOT NULL,
    predicate   TEXT NOT NULL,
    object      TEXT NOT NULL,
    source_id   INTEGER,
    confidence  REAL DEFAULT 1.0,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_rel_subject ON relationships(subject);
CREATE INDEX IF NOT EXISTS idx_rel_predicate ON relationships(predicate);
CREATE INDEX IF NOT EXISTS idx_rel_object ON relationships(object);

-- Layer 3: Cold (Identity) - Permanent
CREATE TABLE IF NOT EXISTS identities (
    agent_id      TEXT PRIMARY KEY,
    user_id       TEXT NOT NULL DEFAULT 'default',
    name          TEXT NOT NULL DEFAULT 'Gnostor',
    born_at       DATETIME DEFAULT CURRENT_TIMESTAMP,
    last_seen     DATETIME DEFAULT CURRENT_TIMESTAMP,
    session_count INTEGER DEFAULT 0,
    traits        TEXT DEFAULT '{}',
    skills        TEXT DEFAULT '[]',
    preferences   TEXT DEFAULT '{}',
    summary       TEXT DEFAULT '',
    personality   TEXT DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS user_profiles (
    user_id        TEXT PRIMARY KEY,
    name           TEXT NOT NULL,
    nickname       TEXT,
    language       TEXT DEFAULT 'es',
    timezone       TEXT DEFAULT 'America/Bogota',
    city           TEXT,
    country        TEXT DEFAULT 'Colombia',
    occupation     TEXT,
    company        TEXT,
    born_at        DATETIME DEFAULT CURRENT_TIMESTAMP,
    last_updated   DATETIME DEFAULT CURRENT_TIMESTAMP,
    preferences    TEXT DEFAULT '{}',
    values         TEXT DEFAULT '[]',
    health_notes   TEXT DEFAULT '[]',
    routine        TEXT DEFAULT '{}',
    relationships  TEXT DEFAULT '[]',
    goals          TEXT DEFAULT '[]',
    summary        TEXT DEFAULT ''
);

CREATE TABLE IF NOT EXISTS core_memories (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    agent_id    TEXT NOT NULL,
    user_id     TEXT NOT NULL DEFAULT 'default',
    title       TEXT NOT NULL,
    content     TEXT NOT NULL,
    topic_key   TEXT,
    importance  INTEGER DEFAULT 7,
    source      TEXT DEFAULT 'synthesis',
    emotion     TEXT,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS core_memory_tags (
    core_id     INTEGER NOT NULL REFERENCES core_memories(id) ON DELETE CASCADE,
    tag         TEXT NOT NULL,
    PRIMARY KEY (core_id, tag)
);

-- FTS5 for core memories
CREATE VIRTUAL TABLE IF NOT EXISTS core_fts USING fts5(
    title, content, topic_key,
    content='core_memories', content_rowid='id',
    tokenize='unicode61'
);

CREATE TRIGGER IF NOT EXISTS core_ai AFTER INSERT ON core_memories BEGIN
    INSERT INTO core_fts(rowid, title, content, topic_key)
    VALUES (new.id, new.title, new.content, new.topic_key);
END;

-- Vector embeddings for core memories
CREATE VIRTUAL TABLE IF NOT EXISTS core_vec USING vec0(
    core_id INTEGER PRIMARY KEY,
    embedding float[384]
);

CREATE INDEX IF NOT EXISTS idx_core_agent ON core_memories(agent_id, user_id);
CREATE INDEX IF NOT EXISTS idx_core_importance ON core_memories(importance DESC);

-- Shared (Multi-agent)
CREATE TABLE IF NOT EXISTS shared_facts (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    agent_id    TEXT NOT NULL,
    user_id     TEXT NOT NULL DEFAULT 'default',
    project     TEXT NOT NULL DEFAULT '',
    title       TEXT NOT NULL,
    type        TEXT NOT NULL DEFAULT 'pattern',
    content     TEXT NOT NULL,
    topic_key   TEXT,
    visibility  TEXT DEFAULT 'team',
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- FTS5 for shared facts
CREATE VIRTUAL TABLE IF NOT EXISTS shared_fts USING fts5(
    title, content, type, topic_key,
    content='shared_facts', content_rowid='id',
    tokenize='unicode61'
);

-- Vector embeddings for shared facts
CREATE VIRTUAL TABLE IF NOT EXISTS shared_vec USING vec0(
    shared_id INTEGER PRIMARY KEY,
    embedding float[384]
);

-- Update schema version
INSERT INTO schema_version (version, description) VALUES (2, 'Complete Gnostor 3-layer memory schema');`,
		Down: `DROP TABLE IF EXISTS shared_vec;
DROP TABLE IF EXISTS shared_fts;
DROP TABLE IF EXISTS shared_facts;
DROP TABLE IF EXISTS core_vec;
DROP TABLE IF EXISTS core_fts;
DROP TABLE IF EXISTS core_memory_tags;
DROP TABLE IF EXISTS core_memories;
DROP TABLE IF EXISTS user_profiles;
DROP TABLE IF EXISTS identities;
DROP TABLE IF EXISTS relationships;
DROP TABLE IF EXISTS facts_vec;
DROP TABLE IF EXISTS facts_fts;
DROP TABLE IF EXISTS fact_tags;
DROP TABLE IF EXISTS facts;
DROP TRIGGER IF EXISTS episodes_ad;
DROP TRIGGER IF EXISTS episodes_ai;
DROP TABLE IF EXISTS episodes_fts;
DROP TABLE IF EXISTS episode_tags;
DROP INDEX IF EXISTS idx_episodes_importance;
DROP INDEX IF EXISTS idx_episodes_type;
DROP INDEX IF EXISTS idx_episodes_topic;
DROP INDEX IF EXISTS idx_episodes_expires;
DROP INDEX IF EXISTS idx_episodes_agent;
DROP INDEX IF EXISTS idx_episodes_session;
DROP TABLE IF EXISTS episodes;
DROP INDEX IF EXISTS idx_sessions_started;
DROP INDEX IF EXISTS idx_sessions_agent;
DROP TABLE IF EXISTS sessions;
DELETE FROM schema_version WHERE version = 2;`,
	})
}
