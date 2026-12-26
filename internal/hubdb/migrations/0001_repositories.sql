-- Each folder the hub knows, with its project and its repository name
-- (design.md of change 98, D2 and D4; draft ADR 0029).
CREATE TABLE repositories (
	id INTEGER PRIMARY KEY,
	folder TEXT NOT NULL UNIQUE, -- the main working folder
	project TEXT NOT NULL,
	name TEXT NOT NULL
);
