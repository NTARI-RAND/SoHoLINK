ALTER TABLE conformance_runs
    ADD COLUMN upgrade_keys BYTEA[],
    ADD COLUMN upgrade_source_hash BYTEA,
    ADD COLUMN upgrade_thresholds INTEGER[],
    ADD CONSTRAINT complete_operator_keyset_upgrade CHECK (
        (upgrade_keys IS NULL AND upgrade_source_hash IS NULL AND upgrade_thresholds IS NULL)
        OR
        (upgrade_keys IS NOT NULL AND cardinality(upgrade_keys) = 7
         AND upgrade_source_hash IS NOT NULL AND octet_length(upgrade_source_hash) = 32
         AND upgrade_thresholds IS NOT NULL AND cardinality(upgrade_thresholds) = 7)
    );
