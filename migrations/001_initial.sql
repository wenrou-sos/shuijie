-- PostgreSQL-compatible reference schema; development uses the in-memory adapter.
create table if not exists readings (site_id text, sensor_id text, sequence bigint, metric text, value double precision, collected_at timestamptz, received_at timestamptz, primary key(site_id, sensor_id, sequence));
create table if not exists alerts (id text primary key, site_id text, rule text, window_end timestamptz, status text, severity text, version bigint, unique(site_id, rule, window_end));
