-- openlog:phase expand
-- 0164_host_ebpf_profiler: the whole-host profiler of a host, as its infra agent reports it in sync (docs/contracts/ebpf-profiler.md §8,
-- postgres.md "Fleet", D-191): version, who installed it, whether it runs, and why it is not updated.
--
-- Mixed versions: one column is added; an older ingest updates agent_hosts without touching it, an older api does not read it.

-- NULL when the agent does not report one.
ALTER TABLE agent_hosts ADD COLUMN IF NOT EXISTS ebpf_profiler jsonb;
