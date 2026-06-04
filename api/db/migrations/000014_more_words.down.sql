BEGIN;
DELETE FROM words WHERE 'migration_014' = ANY(tags);
COMMIT;
