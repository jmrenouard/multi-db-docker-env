-- 09: Views & Matviews
-- @step node=BOTH mode=exec desc="base"
CREATE TABLE specobj_b(i INT PRIMARY KEY,g TEXT,v INT);
-- @step node=BOTH mode=recover_sub desc="sync"
-- @step node=N1 mode=exec desc="n1"
INSERT INTO specobj_b VALUES(1,'a',10);CREATE VIEW specobj_v AS SELECT g,sum(v)s FROM specobj_b GROUP BY g;CREATE MATERIALIZED VIEW specobj_mv AS SELECT * FROM specobj_v;CREATE UNIQUE INDEX specobj_i ON specobj_mv(g);CREATE PUBLICATION specobj_p;
-- @step node=N2 mode=wait_eq expect=1:0 desc="b1"
SELECT (SELECT count(*) FROM specobj_b)||':'||(SELECT count(*) FROM pg_class WHERE relname IN('specobj_v','specobj_mv'));
-- @step node=N1 mode=query_check expect=0 desc="excl"
SELECT count(*) FROM pg_publication_tables WHERE pubname=:'pub_name' AND tablename='specobj_mv';
-- @step node=N1 mode=expect_err sqlstate=22023 desc="22023"
ALTER PUBLICATION specobj_p ADD TABLE specobj_mv;
-- @step node=N2 mode=exec desc="n2"
CREATE VIEW specobj_v AS SELECT g,sum(v)s FROM specobj_b GROUP BY g;CREATE MATERIALIZED VIEW specobj_mv AS SELECT * FROM specobj_v;CREATE UNIQUE INDEX specobj_i ON specobj_mv(g);
-- @step node=N1 mode=query_check expect=25 desc="ref1"
DROP PUBLICATION specobj_p;INSERT INTO specobj_b VALUES(2,'a',15);REFRESH MATERIALIZED VIEW CONCURRENTLY specobj_mv;SELECT s FROM specobj_mv;
-- @step node=N2 mode=wait_eq expect=25:10 desc="stale"
SELECT (SELECT s FROM specobj_v)||':'||(SELECT s FROM specobj_mv);
-- @step node=N2 mode=query_check expect=25 desc="ref2"
REFRESH MATERIALIZED VIEW CONCURRENTLY specobj_mv;SELECT s FROM specobj_mv;
-- @step node=BOTH mode=exec desc="clr"
DROP TABLE IF EXISTS specobj_b CASCADE;
-- @step node=BOTH mode=recover_sub desc="rec"