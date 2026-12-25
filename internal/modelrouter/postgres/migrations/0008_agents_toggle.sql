-- The Agents toggle under the one switch (D-212). It has no row, so it is off, until the owner turns it on.
ALTER TABLE modelrouter.feature_toggles DROP CONSTRAINT feature_toggles_feature_check;
ALTER TABLE modelrouter.feature_toggles ADD CONSTRAINT feature_toggles_feature_check
    CHECK (feature IN ('ask', 'maintainer', 'mcp', 'agents'));
