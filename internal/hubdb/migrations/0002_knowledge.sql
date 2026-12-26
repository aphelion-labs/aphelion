-- The knowledge base: nodes, links, tags, retractions, the words of each
-- repository and the search index (design.md of change 3, D5 and D8; ADR
-- 0006; draft ADRs 0030 and 0034). Nothing is ever deleted. Labels are
-- checked by the hub, not here, so that the lists can grow without a
-- migration (D4). Times are UTC RFC 3339 text to the second (D6).
-- repository_id is the row in repositories that the node was written from,
-- or for every other table the row of the call that added it.

CREATE TABLE nodes (
	id INTEGER PRIMARY KEY,
	repository_id INTEGER NOT NULL REFERENCES repositories (id),
	label TEXT NOT NULL,
	title TEXT NOT NULL, -- the name of a thing
	is_file INTEGER NOT NULL,
	body TEXT NOT NULL,
	status TEXT NOT NULL,
	valid_from TEXT NOT NULL,
	valid_to TEXT,
	recorded_at TEXT NOT NULL,
	expired_at TEXT,
	agent TEXT NOT NULL,
	session TEXT NOT NULL,
	machine TEXT NOT NULL,
	branch TEXT NOT NULL,
	commit_sha TEXT NOT NULL,
	source TEXT NOT NULL
);

-- Things are unique by repository, is_file and name (D8).
CREATE UNIQUE INDEX nodes_things ON nodes (repository_id, is_file, title) WHERE label = 'thing';

CREATE TABLE links (
	id INTEGER PRIMARY KEY,
	src INTEGER NOT NULL REFERENCES nodes (id),
	label TEXT NOT NULL,
	dst INTEGER NOT NULL REFERENCES nodes (id),
	valid_from TEXT NOT NULL,
	valid_to TEXT,
	recorded_at TEXT NOT NULL,
	expired_at TEXT,
	repository_id INTEGER NOT NULL REFERENCES repositories (id),
	agent TEXT NOT NULL,
	session TEXT NOT NULL,
	machine TEXT NOT NULL,
	branch TEXT NOT NULL,
	commit_sha TEXT NOT NULL,
	source TEXT NOT NULL,
	UNIQUE (src, label, dst)
);

-- The links that end at a node, for neighbors and for what depends on it.
CREATE INDEX links_dst ON links (dst);

CREATE TABLE tags (
	node_id INTEGER NOT NULL REFERENCES nodes (id),
	tag TEXT NOT NULL,
	recorded_at TEXT NOT NULL,
	repository_id INTEGER NOT NULL REFERENCES repositories (id),
	agent TEXT NOT NULL,
	session TEXT NOT NULL,
	machine TEXT NOT NULL,
	branch TEXT NOT NULL,
	commit_sha TEXT NOT NULL,
	source TEXT NOT NULL,
	PRIMARY KEY (node_id, tag)
);

CREATE TABLE retractions (
	node_id INTEGER PRIMARY KEY REFERENCES nodes (id),
	recorded_at TEXT NOT NULL,
	repository_id INTEGER NOT NULL REFERENCES repositories (id),
	agent TEXT NOT NULL,
	session TEXT NOT NULL,
	machine TEXT NOT NULL,
	branch TEXT NOT NULL,
	commit_sha TEXT NOT NULL,
	source TEXT NOT NULL
);

-- Every different word of a repository's nodes, folded but with its ending,
-- for the beginnings and slips of the search (D5).
CREATE TABLE words (
	repository_id INTEGER NOT NULL REFERENCES repositories (id),
	word TEXT NOT NULL,
	PRIMARY KEY (repository_id, word)
) WITHOUT ROWID;

-- The search index, one row for each node with the node's id as its rowid
-- (D5). hidden holds what the tokenizer misses and is never answered.
CREATE VIRTUAL TABLE nodes_fts USING fts5 (
	title, body, tags, hidden,
	tokenize = 'porter unicode61 remove_diacritics 2'
);
