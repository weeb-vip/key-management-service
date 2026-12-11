-- Deliberately does nothing. The keys table holds live public keys that the
-- .NET service (and any rollback to it) also relies on; rolling back this
-- service's migrations must never drop it.
SELECT 1;
