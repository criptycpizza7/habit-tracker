DROP INDEX users_tg_id_confirmed_unique;
ALTER TABLE users DROP COLUMN tg_id;

DROP INDEX tg_link_code_code_available_unique;
DROP TABLE tg_link_codes;
