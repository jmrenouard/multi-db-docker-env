-- 06: TRUNCATE
-- @step node=BOTH mode=exec desc="fk"
CREATE TABLE specobj_p(i INT PRIMARY KEY);CREATE TABLE specobj_c(i INT PRIMARY KEY,p INT REFERENCES specobj_p(i));
-- @step node=N1 mode=exec desc="s1"
CREATE SEQUENCE specobj_s INCREMENT BY 2 START WITH 1;CREATE TABLE specobj_i(i INT PRIMARY KEY DEFAULT nextval('specobj_s'));ALTER SEQUENCE specobj_s OWNED BY specobj_i.i;
-- @step node=N2 mode=exec desc="s2"
CREATE SEQUENCE specobj_s INCREMENT BY 2 START WITH 2;CREATE TABLE specobj_i(i INT PRIMARY KEY DEFAULT nextval('specobj_s'));ALTER SEQUENCE specobj_s OWNED BY specobj_i.i;
-- @step node=BOTH mode=recover_sub desc="sync"
-- @step node=N1 mode=exec desc="n1"
INSERT INTO specobj_p VALUES(1);INSERT INTO specobj_c VALUES(1,1);INSERT INTO specobj_i DEFAULT VALUES;
-- @step node=N2 mode=exec desc="n2"
INSERT INTO specobj_i DEFAULT VALUES;
-- @step node=N2 mode=wait_eq expect=1:2 desc="w1"
SELECT (SELECT count(*) FROM specobj_c)||':'||(SELECT count(*) FROM specobj_i);
-- @step node=N1 mode=expect_err sqlstate=0A000 desc="e0"
TRUNCATE specobj_p;
-- @step node=N1 mode=exec desc="casc"
TRUNCATE specobj_p CASCADE;TRUNCATE specobj_i;
-- @step node=N2 mode=wait_eq expect=0:2:true desc="seq"
SELECT (SELECT count(*)+(SELECT count(*) FROM specobj_i) FROM specobj_c)||':'||last_value||':'||is_called FROM specobj_s;
-- @step node=N1 mode=query_check expect=1:false desc="r1"
INSERT INTO specobj_i DEFAULT VALUES;TRUNCATE specobj_i RESTART IDENTITY;SELECT last_value||':'||is_called FROM specobj_s;
-- @step node=N2 mode=wait_eq expect=2:false desc="r2"
SELECT last_value||':'||is_called FROM specobj_s;
-- @step node=N2 mode=exec desc="haz"
ALTER SEQUENCE specobj_s START WITH 1;CREATE UNLOGGED TABLE specobj_u(i INT PRIMARY KEY,p INT REFERENCES specobj_p(i));
-- @step node=N1 mode=exec desc="brk"
INSERT INTO specobj_p VALUES(2);TRUNCATE specobj_i RESTART IDENTITY;
-- @step node=N2 mode=wait_eq expect=1:false desc="hit"
SELECT last_value||':'||is_called FROM specobj_s;
-- @step node=N2 mode=query_check expect=2:false desc="fix"
ALTER SEQUENCE specobj_s START WITH 2;SELECT setval('specobj_s',2,false) _i\gset
SELECT last_value||':'||is_called FROM specobj_s;
-- @step node=N1 mode=exec desc="excl"
TRUNCATE specobj_p CASCADE;
-- @step node=N2 mode=expect_sub_err sub=sub_n2 sqlstate=0A000 timeout=15 desc="err"
-- @step node=N2 mode=exec desc="drop"
DROP TABLE specobj_u;ALTER SUBSCRIPTION :sub_n2 DISABLE;ALTER SUBSCRIPTION :sub_n2 ENABLE;
-- @step node=N2 mode=wait_eq expect=0 timeout=20 desc="end"
SELECT count(*) FROM specobj_p;
-- @step node=BOTH mode=exec desc="clr"
DROP TABLE IF EXISTS specobj_u,specobj_c,specobj_p,specobj_i;
-- @step node=BOTH mode=recover_sub desc="rec"