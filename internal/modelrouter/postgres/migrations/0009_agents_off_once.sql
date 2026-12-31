-- Agents run from this version on (D-261). Before it, nothing did and the core refused the toggle, but an earlier core could
-- store it as on. No owner has asked for agents that run, so the toggle is off until they turn it on.
DELETE FROM modelrouter.feature_toggles WHERE feature = 'agents';
