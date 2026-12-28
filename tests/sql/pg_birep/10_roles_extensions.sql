-- 10: Roles & Extensions
-- @step node=N1 mode=exec desc="n1"
CREATE ROLE specobj_app_role;CREATE TABLE specobj_r(i INT PRIMARY KEY);ALTER TABLE specobj_r OWNER TO specobj_app_role;GRANT ALL ON specobj_r TO specobj_app_role;CREATE EXTENSION pg_trgm;CREATE TABLE specobj_e(i INT PRIMARY KEY,t TEXT);CREATE INDEX specobj_x ON specobj_e USING gin(t gin_trgm_ops);
-- @step node=N2 mode=exec desc="n2"
CREATE TABLE specobj_r(i INT PRIMARY KEY);CREATE TABLE specobj_e(i INT PRIMARY KEY,t TEXT);
-- @step node=N2 mode=query_check expect=0:0 desc="loc"
SELECT (SELECT count(*) FROM pg_roles WHERE rolname='specobj_app_role')||':'||(SELECT count(*) FROM pg_extension WHERE extname='pg_trgm');
-- @step node=BOTH mode=recover_sub desc="sync"
-- @step node=N1 mode=exec desc="ins"
INSERT INTO specobj_r VALUES(1);INSERT INTO specobj_e VALUES(1,'trgm');
-- @step node=N2 mode=wait_eq expect=1:postgres desc="div"
SELECT count(*)||':'||(SELECT tableowner FROM pg_tables WHERE tablename='specobj_r') FROM specobj_r;
-- @step node=N2 mode=expect_err sqlstate=42704 desc="role"
ALTER TABLE specobj_r OWNER TO specobj_app_role;
-- @step node=N2 mode=expect_err sqlstate=42704 desc="gin"
CREATE INDEX specobj_x ON specobj_e USING gin(t gin_trgm_ops);
-- @step node=N2 mode=exec desc="fix"
CREATE ROLE specobj_app_role;ALTER TABLE specobj_r OWNER TO specobj_app_role;GRANT ALL ON specobj_r TO specobj_app_role;CREATE EXTENSION pg_trgm;CREATE INDEX specobj_x ON specobj_e USING gin(t gin_trgm_ops);
-- @step node=N2 mode=wait_eq expect=specobj_app_role:1:1 desc="conv"
SELECT (SELECT tableowner FROM pg_tables WHERE tablename='specobj_r')||':'||(SELECT count(*) FROM pg_extension WHERE extname='pg_trgm')||':'||(SELECT count(*) FROM specobj_e WHERE t%'trgm');
-- @step node=BOTH mode=exec desc="clr"
DROP TABLE IF EXISTS specobj_e,specobj_r;DROP EXTENSION IF EXISTS pg_trgm;DROP ROLE IF EXISTS specobj_app_role;
-- @step node=BOTH mode=recover_sub desc="rec"