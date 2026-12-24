-- 032_hardware_profile_names.up.sql
-- Store node hardware under the record's names (CPUCores, RAMMB, GPUPresent,
-- StorageGB, BandwidthMbps), which metering and the marketplace read. Node
-- claim, registration and capability listings wrote the agent's wire names
-- (cpu_cores, ram_mb, ...) instead, so those readers found NULL: metering
-- failed and wrote no job_metering row, and the marketplace page failed.
--
-- Where a row holds both names for one value, the wire name wins: it was
-- written by the node itself, after the record name (seed data). Other keys
-- are kept as they are.
UPDATE nodes SET hardware_profile =
    (hardware_profile - 'cpu_cores' - 'ram_mb' - 'gpu_present' - 'storage_gb' - 'bandwidth_mbps')
    || jsonb_strip_nulls(jsonb_build_object(
        'CPUCores',      hardware_profile->'cpu_cores',
        'RAMMB',         hardware_profile->'ram_mb',
        'GPUPresent',    hardware_profile->'gpu_present',
        'StorageGB',     hardware_profile->'storage_gb',
        'BandwidthMbps', hardware_profile->'bandwidth_mbps'))
WHERE hardware_profile ?| ARRAY['cpu_cores', 'ram_mb', 'gpu_present', 'storage_gb', 'bandwidth_mbps'];
