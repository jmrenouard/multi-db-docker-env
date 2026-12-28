-- 04: Large Objects vs BYTEA
-- @step node=BOTH mode=exec desc=tbl
CREATE TABLE specobj_lo(id INT PRIMARY KEY,p BYTEA);
-- @step node=BOTH mode=recover_sub desc=sync
-- @step node=N1 mode=exec desc=ins
SELECT lo_unlink(oid) FROM pg_largeobject_metadata WHERE oid=99101;SELECT lo_from_bytea(99101,repeat('x',4096)::bytea);INSERT INTO specobj_lo VALUES(1,repeat('x',4096)::bytea);
-- @step node=N2 mode=wait_eq expect="0|4096|true" desc=w2
SELECT (SELECT count(*) FROM pg_largeobject_metadata WHERE oid=99101)||'|'||coalesce((SELECT octet_length(p)||'|'||(md5(p)=md5(repeat('x',4096)::bytea)) FROM specobj_lo WHERE id=1),'m');
-- @step node=N1 mode=query_check expect="1|4096|true" desc=q1
SELECT (SELECT count(*) FROM pg_largeobject_metadata WHERE oid=99101)||'|'||octet_length(p)||'|'||(md5(p)=md5(repeat('x',4096)::bytea)) FROM specobj_lo WHERE id=1;
-- @step node=N1 mode=exec desc=ul
SELECT lo_unlink(99101);
-- @step node=BOTH mode=exec desc=clr
DROP TABLE IF EXISTS specobj_lo;
-- @step node=BOTH mode=recover_sub desc=rec
