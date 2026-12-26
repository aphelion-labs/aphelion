-- Replacements as this version stores them (draft ADR 0045; design.md of
-- change 106, D9 and D11). The version before left a node superseded when its
-- replacement was retracted before it started, so that it would leave every
-- search on the day on which the retracted one was to start; and its replaces
-- links did not say whether and from when they hold.

-- A replaces link holds from the end of the node that it leads to.
UPDATE links SET valid_from = o.valid_to FROM nodes o
WHERE o.id = links.dst AND links.label = 'replaces' AND o.valid_to IS NOT NULL;

-- The link of a replacement that was retracted before it started expired with
-- the retract.
UPDATE links SET expired_at = m.expired_at FROM nodes m
WHERE m.id = links.src AND links.label = 'replaces' AND m.status = 'retracted' AND m.expired_at < m.valid_from;

-- A superseded node that no such link replaces any more is active again.
UPDATE nodes SET status = 'active', valid_to = NULL, expired_at = NULL
WHERE status = 'superseded'
	AND NOT EXISTS (SELECT 1 FROM links l WHERE l.dst = nodes.id AND l.label = 'replaces' AND l.expired_at IS NULL);
