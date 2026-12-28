-- 02: Primary Keys & REPLICA IDENTITY
-- @step node=BOTH mode=exec desc=tbl
CREATE TABLE specobj_nk(k INT,v TEXT);CREATE TABLE specobj_ix(c TEXT NOT NULL,v INT);CREATE UNIQUE INDEX specobj_ix_u ON specobj_ix(c);ALTER TABLE specobj_ix REPLICA IDENTITY USING INDEX specobj_ix_u;CREATE TABLE specobj_no(id INT PRIMARY KEY,v TEXT);ALTER TABLE specobj_no REPLICA IDENTITY NOTHING;
-- @step node=BOTH mode=recover_sub desc=sync
-- @step node=N1 mode=exec desc=ins
INSERT INTO specobj_nk VALUES(1,'a');INSERT INTO specobj_ix VALUES('k1',10);INSERT INTO specobj_no VALUES(1,'x');
-- @step node=N2 mode=wait_eq expect="1|10|1" desc=w1
SELECT (SELECT count(*) FROM specobj_nk)||'|'||(SELECT v FROM specobj_ix WHERE c='k1')||'|'||(SELECT count(*) FROM specobj_no);
-- @step node=N1 mode=expect_err sqlstate=55000 desc=ku
UPDATE specobj_nk SET v='b' WHERE k=1;
-- @step node=N1 mode=expect_err sqlstate=55000 desc=kd
DELETE FROM specobj_nk WHERE k=1;
-- @step node=BOTH mode=exec desc=full
ALTER TABLE specobj_nk REPLICA IDENTITY FULL;
-- @step node=N1 mode=exec desc=fux
UPDATE specobj_nk SET v='b' WHERE k=1;DELETE FROM specobj_nk WHERE k=1;UPDATE specobj_ix SET v=20 WHERE c='k1';
-- @step node=N2 mode=wait_eq expect="0|20" desc=w2
SELECT (SELECT count(*) FROM specobj_nk)||'|'||(SELECT v FROM specobj_ix WHERE c='k1');
-- @step node=N1 mode=expect_err sqlstate=55000 desc=nu
UPDATE specobj_no SET v='y' WHERE id=1;
-- @step node=N2 mode=query_check regex="^(0|([1-9][0-9]*))\|[01]\|[0-9]+$" desc=st
SELECT count(*) FILTER(WHERE attname LIKE 'confl%')||'|'||count(*) FILTER(WHERE attname='sync_seq_error_count')||'|'||(SELECT apply_error_count FROM pg_stat_subscription_stats WHERE subname=:'sub_n2') FROM pg_attribute WHERE attrelid='pg_stat_subscription_stats'::regclass;
-- @step node=BOTH mode=exec desc=clr
DROP TABLE IF EXISTS specobj_nk,specobj_ix,specobj_no;
-- @step node=BOTH mode=recover_sub desc=rec
