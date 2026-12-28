-- 07: Partitioned tables
-- @step node=BOTH mode=exec desc="parts"
CREATE TABLE specobj_p(k INT PRIMARY KEY)PARTITION BY LIST(k);CREATE TABLE specobj_p1 PARTITION OF specobj_p FOR VALUES IN(1);CREATE TABLE specobj_p2 PARTITION OF specobj_p FOR VALUES IN(2);
-- @step node=BOTH mode=recover_sub desc="sync"
-- @step node=N1 mode=query_check expect=f desc="seed"
INSERT INTO specobj_p VALUES(1),(2);SELECT pubviaroot FROM pg_publication WHERE pubname=:'pub_name';
-- @step node=N2 mode=wait_eq expect=2:1 desc="leaf"
SELECT count(*)||':'||(SELECT count(*) FROM specobj_p2) FROM specobj_p;
-- @step node=N1 mode=exec desc="att1"
CREATE TABLE specobj_p3(k INT PRIMARY KEY);ALTER TABLE specobj_p ATTACH PARTITION specobj_p3 FOR VALUES IN(3);
-- @step node=N2 mode=query_check expect=2 desc="noddl"
SELECT count(*) FROM pg_inherits WHERE inhparent='specobj_p'::regclass;
-- @step node=N2 mode=exec desc="att2"
CREATE TABLE specobj_p3(k INT PRIMARY KEY);ALTER TABLE specobj_p ATTACH PARTITION specobj_p3 FOR VALUES IN(3);
-- @step node=BOTH mode=recover_sub desc="sync3"
-- @step node=N1 mode=exec desc="ins3"
INSERT INTO specobj_p VALUES(3);
-- @step node=N2 mode=wait_eq expect=3 desc="wait3"
SELECT count(*) FROM specobj_p;
-- @step node=N1 mode=exec desc="root1"
ALTER PUBLICATION :pub_name SET(publish_via_partition_root=true);CREATE TABLE specobj_d(k INT PRIMARY KEY)PARTITION BY LIST(k);CREATE TABLE specobj_a PARTITION OF specobj_d FOR VALUES IN(1);CREATE TABLE specobj_b PARTITION OF specobj_d FOR VALUES IN(2);
-- @step node=N2 mode=exec desc="diff2"
ALTER PUBLICATION :pub_name SET(publish_via_partition_root=true);CREATE TABLE specobj_d(k INT PRIMARY KEY)PARTITION BY LIST(k);CREATE TABLE specobj_x PARTITION OF specobj_d FOR VALUES IN(1,2);
-- @step node=BOTH mode=recover_sub desc="syncd"
-- @step node=N1 mode=query_check expect=0:1 desc="mov"
INSERT INTO specobj_d VALUES(1);UPDATE specobj_d SET k=2;ALTER TABLE specobj_p DETACH PARTITION specobj_p3;SELECT(SELECT count(*) FROM specobj_a)||':'||(SELECT count(*) FROM specobj_b);
-- @step node=N2 mode=wait_eq expect=2:3 desc="mvd"
SELECT k||':'||(SELECT count(*) FROM pg_inherits WHERE inhparent='specobj_p'::regclass) FROM specobj_x;
-- @step node=BOTH mode=exec desc="clr"
ALTER PUBLICATION :pub_name SET(publish_via_partition_root=false);DROP TABLE IF EXISTS specobj_p,specobj_p3,specobj_d;
-- @step node=BOTH mode=recover_sub desc="rec"