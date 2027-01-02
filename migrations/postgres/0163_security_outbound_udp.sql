-- openlog:phase expand
-- 0163_security_outbound_udp: when a host's outgoing UDP was first seen (docs/contracts/security-sensor.md §6, D-190).
--
-- Mixed versions: one column is added. A destination of UDP stands in security_outbound_seen and security_outbound_rules with "udp:" in front, so the keys of both tables and
-- every row about TCP stay as they are, and an older openlog-alert, which takes the text for an address it cannot read, allows and reports nothing because of it.

-- UDP is learned for itself: most hosts had learned their TCP connections long before their sensor could see UDP.
ALTER TABLE security_sensors ADD COLUMN IF NOT EXISTS udp_learning_since timestamptz;
