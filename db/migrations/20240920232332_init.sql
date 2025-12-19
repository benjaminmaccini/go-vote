-- migrate:up
-- Create the database tables

CREATE TABLE IF NOT EXISTS election (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    start TEXT NOT NULL,
    end TEXT NOT NULL,
    protocol TEXT NOT NULL,
    created DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted DATETIME
);

CREATE TABLE IF NOT EXISTS candidate (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    election_id TEXT,
    created DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted DATETIME,
    FOREIGN KEY (election_id) REFERENCES election(id)
);

CREATE TABLE IF NOT EXISTS voter (
    id TEXT PRIMARY KEY,
    zip TEXT,
    created DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted DATETIME
);

CREATE TABLE IF NOT EXISTS vote (
    id TEXT PRIMARY KEY,
    election_id TEXT NOT NULL,
    candidate_id TEXT NOT NULL,
    rank INTEGER,
    timestamp DATETIME NOT NULL,
    voter_id TEXT NOT NULL,
    created DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted DATETIME,
    FOREIGN KEY (election_id) REFERENCES election(id),
    FOREIGN KEY (candidate_id) REFERENCES candidate(id),
    FOREIGN KEY (voter_id) REFERENCES voter(id)
);

CREATE TABLE IF NOT EXISTS election_result (
    id TEXT PRIMARY KEY,
    election_id TEXT,
    candidate_id TEXT,
    total_votes INTEGER,
    vote_percentage REAL,
    rank INTEGER,
    created DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    deleted DATETIME,
    FOREIGN KEY (election_id) REFERENCES election(id),
    FOREIGN KEY (candidate_id) REFERENCES candidate(id)
);

-- migrate:down

DROP TABLE IF EXISTS election_result;
DROP TABLE IF EXISTS vote;
DROP TABLE IF EXISTS voter;
DROP TABLE IF EXISTS candidate;
DROP TABLE IF EXISTS election;
DROP TABLE IF EXISTS voting_system;
