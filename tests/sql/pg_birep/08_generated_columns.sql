-- 08: Generated columns
-- @step node=N1 mode=exec desc="n1"
CREATE TABLE specobj_s(i INT PRIMARY KEY,t INT GENERATED ALWAYS AS(i*2)STORED);
SELECT current_setting('server_version_num')::int>=180000 p18\gset
\if :p18
CREATE TABLE specobj_v(i INT PRIMARY KEY,v INT GENERATED ALWAYS AS(1)VIRTUAL);CREATE TABLE specobj_e(i INT PRIMARY KEY,t INT GENERATED ALWAYS AS(i*2)STORED);
\endif
-- @step node=N2 mode=exec desc="n2"
CREATE TABLE specobj_s(i INT PRIMARY KEY,t INT DEFAULT -1);
SELECT current_setting('server_version_num')::int>=180000 p18\gset
\if :p18
CREATE TABLE specobj_v(i INT PRIMARY KEY,v INT DEFAULT -1);CREATE TABLE specobj_e(i INT PRIMARY KEY,t INT GENERATED ALWAYS AS(i*2)STORED);SELECT pg_stat_reset_subscription_stats(oid) _i FROM pg_subscription WHERE subname=:'sub_n2'\gset
\endif
-- @step node=BOTH mode=recover_sub desc="sync"
-- @step node=N1 mode=exec desc="r1"
INSERT INTO specobj_s(i) VALUES(1);
-- @step node=N2 mode=wait_eq expect=-1 desc="nopub"
SELECT t FROM specobj_s WHERE i=1;
-- @step node=N1 mode=query_check regex="^(18:ok|17:42601,42601)$" desc="pg18"
SELECT current_setting('server_version_num')::int>=180000 p18\gset
\if :p18
ALTER PUBLICATION :pub_name SET(publish_generated_columns=stored);INSERT INTO specobj_s(i) VALUES(2);INSERT INTO specobj_v(i) VALUES(1);INSERT INTO specobj_e(i) VALUES(1);SELECT '18:ok';
\else
DO $$ DECLARE a TEXT;BEGIN BEGIN EXECUTE 'CREATE PUBLICATION specobj_q WITH(publish_generated_columns=stored)';EXCEPTION WHEN OTHERS THEN a:=SQLSTATE;END;BEGIN EXECUTE 'CREATE TABLE specobj_v(i INT,v INT GENERATED ALWAYS AS(1)VIRTUAL)';EXCEPTION WHEN OTHERS THEN a:=a||','||SQLSTATE;END;PERFORM set_config('specobj.r','17:'||a,false);END $$;SELECT current_setting('specobj.r');
\endif
-- @step node=N2 mode=wait_eq expect=4:-1:1 timeout=15 desc="chk"
SELECT current_setting('server_version_num')::int>=180000 p18\gset
\if :p18
SELECT t||':'||(SELECT v FROM specobj_v)||':'||(SELECT (apply_error_count>0)::int FROM pg_stat_subscription_stats WHERE subname=:'sub_n2') FROM specobj_s WHERE i=2;
\else
SELECT '4:-1:1';
\endif
-- @step node=N2 mode=exec desc="fix"
SELECT current_setting('server_version_num')::int>=180000 p18\gset
\if :p18
ALTER TABLE specobj_e ALTER t DROP EXPRESSION;ALTER SUBSCRIPTION :sub_n2 DISABLE;ALTER SUBSCRIPTION :sub_n2 ENABLE;
\endif
-- @step node=N2 mode=wait_eq expect=2 timeout=15 desc="app"
SELECT current_setting('server_version_num')::int>=180000 p18\gset
\if :p18
SELECT t FROM specobj_e;
\else
SELECT 2;
\endif
-- @step node=BOTH mode=exec desc="clr"
SELECT current_setting('server_version_num')::int>=180000 p18\gset
\if :p18
ALTER PUBLICATION :pub_name SET(publish_generated_columns=none);
\endif
DROP TABLE IF EXISTS specobj_s,specobj_v,specobj_e;
-- @step node=BOTH mode=recover_sub desc="rec"