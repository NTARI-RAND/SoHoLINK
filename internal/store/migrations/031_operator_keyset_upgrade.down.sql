ALTER TABLE conformance_runs
    DROP CONSTRAINT complete_operator_keyset_upgrade,
    DROP COLUMN upgrade_thresholds,
    DROP COLUMN upgrade_source_hash,
    DROP COLUMN upgrade_keys;
