-- 01: Sequences
-- @step node=BOTH mode=exec desc=tbl
CREATE TABLE specobj_s1(id SERIAL PRIMARY KEY,s TEXT);CREATE SEQUENCE specobj_ss;SELECT current_setting('server_version_num')::int>=180000 p18\gset
\if :p18
CREATE TABLE specobj_su(id UUID PRIMARY KEY DEFAULT uuidv7(),s TEXT);
\else
CREATE TABLE specobj_su(id UUID PRIMARY KEY DEFAULT gen_random_uuid(),s TEXT);
\endif
-- @step node=N1 mode=exec desc=o1
CREATE SEQUENCE specobj_st INCREMENT 2 START 1;CREATE TABLE specobj_s2(id INT PRIMARY KEY DEFAULT nextval('specobj_st'),s TEXT);ALTER SEQUENCE specobj_st OWNED BY specobj_s2.id;
-- @step node=N2 mode=exec desc=e2
CREATE SEQUENCE specobj_st INCREMENT 2 START 2;CREATE TABLE specobj_s2(id INT PRIMARY KEY DEFAULT nextval('specobj_st'),s TEXT);ALTER SEQUENCE specobj_st OWNED BY specobj_s2.id;
-- @step node=BOTH mode=recover_sub desc=sync
-- @step node=N2 mode=exec desc=dis
ALTER SUBSCRIPTION :sub_n2 DISABLE;
-- @step node=N2 mode=wait_eq expect=0 desc=w0
SELECT count(*) FROM pg_stat_subscription WHERE subname=:'sub_n2' AND pid IS NOT NULL;
-- @step node=N1 mode=exec desc=i1
INSERT INTO specobj_s1(s) VALUES('n1');
-- @step node=N2 mode=exec desc=i2
INSERT INTO specobj_s1(s) VALUES('n2');
-- @step node=N2 mode=exec desc=en
ALTER SUBSCRIPTION :sub_n2 ENABLE;
-- @step node=N2 mode=expect_sub_err sub=sub_n2 sqlstate=23505 regex="(duplicate key|conflict=insert_exists)" desc=23505
-- @step node=N2 mode=exec desc=del
DELETE FROM specobj_s1;
-- @step node=N2 mode=wait_eq expect=n1 desc=wn1
SELECT s FROM specobj_s1 WHERE id=1;
-- @step node=N1 mode=skip_err sub=sub_n1 desc=sk1
-- @step node=BOTH mode=recover_sub desc=rec
-- @step node=N1 mode=exec desc=w1
INSERT INTO specobj_s2(s) VALUES('n1'),('n1');INSERT INTO specobj_su(s) VALUES('n1'),('n1');SELECT setval('specobj_ss',40);
-- @step node=N2 mode=exec desc=w2
INSERT INTO specobj_s2(s) VALUES('n2'),('n2');INSERT INTO specobj_su(s) VALUES('n2'),('n2');
-- @step node=BOTH mode=wait_eq expect="1,2,3,4|4" desc=su
SELECT string_agg(id::text,',' ORDER BY id)||'|'||(SELECT count(*) FROM specobj_su) FROM specobj_s2;
-- @step node=N1 mode=query_check regex="^(pg19:(t|true)|lt19:42601)$" desc=allseq
SELECT current_setting('server_version_num')::int>=190000 p\gset
\if :p
CREATE PUBLICATION specobj_ps FOR ALL SEQUENCES;SELECT 'pg19:'||puballsequences FROM pg_publication WHERE pubname='specobj_ps';
\else
DO $$ BEGIN EXECUTE 'CREATE PUBLICATION specobj_ps FOR ALL SEQUENCES';EXCEPTION WHEN syntax_error THEN PERFORM set_config('s.r',SQLSTATE,false);END $$;SELECT 'lt19:'||current_setting('s.r');
\endif
-- @step node=N2 mode=exec desc=p19s
SELECT current_setting('server_version_num')::int>=190000 p\gset
\if :p
SELECT subconninfo c FROM pg_subscription WHERE subname=:'sub_n2'\gset
CREATE SUBSCRIPTION specobj_sb CONNECTION :'c' PUBLICATION specobj_ps WITH (origin=none);
\endif
-- @step node=N2 mode=wait_eq expect=40 desc=s40
SELECT CASE WHEN current_setting('server_version_num')::int>=190000 THEN last_value ELSE 40 END FROM specobj_ss;
-- @step node=N1 mode=query_check regex="^SELECT setval\('specobj_ss',75,(t|true)\);$" desc=sv75
SELECT format('SELECT setval(%L,%s,%s);','specobj_ss',setval('specobj_ss',75),true);
-- @step node=N2 mode=query_check expect=40 desc=snap
SELECT CASE WHEN current_setting('server_version_num')::int>=190000 THEN last_value ELSE 40 END FROM specobj_ss;
-- @step node=N2 mode=exec desc=ref
SELECT current_setting('server_version_num')::int>=190000 p\gset
\if :p
ALTER SUBSCRIPTION specobj_sb REFRESH SEQUENCES;
\endif
-- @step node=N2 mode=wait_eq expect=75 desc=s75
SELECT CASE WHEN current_setting('server_version_num')::int>=190000 THEN last_value ELSE 75 END FROM specobj_ss;
-- @step node=N2 mode=exec desc=dsb
DROP SUBSCRIPTION IF EXISTS specobj_sb;
-- @step node=BOTH mode=exec desc=clr
DROP PUBLICATION IF EXISTS specobj_ps;DROP TABLE IF EXISTS specobj_s1,specobj_s2,specobj_su;DROP SEQUENCE IF EXISTS specobj_ss;
-- @step node=BOTH mode=recover_sub desc=rec
