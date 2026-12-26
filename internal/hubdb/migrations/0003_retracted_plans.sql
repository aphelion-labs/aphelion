-- A node whose replacement was retracted before it started is active again.
-- From this version on the retract does that itself (draft ADR 0045); the
-- version before left the old node superseded, so that it would leave every
-- search on the day on which the retracted one was to start (design.md of
-- change 106, D9).
UPDATE nodes SET status = 'active', valid_to = NULL, expired_at = NULL
WHERE status = 'superseded' AND EXISTS (
	SELECT 1 FROM links l JOIN nodes m ON m.id = l.src
	WHERE l.id = (SELECT max(id) FROM links WHERE dst = nodes.id AND label = 'replaces')
		AND m.status = 'retracted' AND m.expired_at < m.valid_from
);
