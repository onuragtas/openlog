-- openlog:phase expand
-- 0124_component_problem: what is wrong with a running process, as its own /readyz?strict=1 sees it. The api leader decides with it
-- whether the whole installation works (the heartbeat to an outside service, D-168).
--
-- Mixed versions: an older binary does not write the column. NULL therefore means "did not say", '' means "nothing is wrong".
ALTER TABLE component_heartbeats ADD COLUMN IF NOT EXISTS problem text CHECK (length(problem) <= 2000);
