-- 05: DDL & wal_level
-- @step node=BOTH mode=exec desc=tbl
CREATE TABLE specobj_ddl(id INT PRIMARY KEY,v TEXT);
-- @step node=BOTH mode=recover_sub desc=sync
-- @step node=N1 mode=exec desc=i1
INSERT INTO specobj_ddl VALUES(1,'a');
-- @step node=N2 mode=wait_eq expect=1 desc=w1
SELECT count(*) FROM specobj_ddl WHERE id=1;
-- @step node=N1 mode=exec desc=add
ALTER TABLE specobj_ddl ADD extra TEXT DEFAULT 'v1';
-- @step node=N2 mode=query_check expect=0 desc=q0
SELECT count(*) FROM pg_attribute WHERE attrelid='specobj_ddl'::regclass AND attname='extra';
-- @step node=N1 mode=exec desc=i2
INSERT INTO specobj_ddl VALUES(2,'b','v2');
-- @step node=N2 mode=expect_sub_err sub=sub_n2 regex="missing.*replicated column" desc=err
-- @step node=N2 mode=exec desc=fix
ALTER TABLE specobj_ddl ADD extra TEXT DEFAULT 'v1';ALTER SUBSCRIPTION :sub_n2 REFRESH PUBLICATION WITH (copy_data=false);
-- @step node=N2 mode=wait_eq expect=v2 desc=w2
SELECT extra FROM specobj_ddl WHERE id=2;
-- @step node=N1 mode=query_check regex="^logical\|(logical|n/a)$" desc=wl
SELECT current_setting('wal_level')||'|'||CASE WHEN current_setting('server_version_num')::int>=190000 THEN current_setting('effective_wal_level') ELSE 'n/a' END;
-- @step node=BOTH mode=exec desc=clr
DROP TABLE IF EXISTS specobj_ddl;
-- @step node=BOTH mode=recover_sub desc=rec
