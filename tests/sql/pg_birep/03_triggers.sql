-- 03: Triggers
-- @step node=BOTH mode=exec desc=set
CREATE TABLE specobj_ts(id INT PRIMARY KEY);CREATE TABLE specobj_te(id UUID PRIMARY KEY DEFAULT gen_random_uuid(),sid INT);CREATE UNLOGGED TABLE specobj_tl(seq SERIAL PRIMARY KEY,k TEXT,r TEXT,d INT);
CREATE FUNCTION specobj_tf() RETURNS TRIGGER LANGUAGE plpgsql AS $$BEGIN INSERT INTO public.specobj_tl(k,r,d) VALUES(TG_ARGV[0],current_setting('session_replication_role'),pg_trigger_depth());RETURN NEW;END;$$;
CREATE FUNCTION specobj_ef() RETURNS TRIGGER LANGUAGE plpgsql AS $$BEGIN INSERT INTO public.specobj_te(sid) VALUES(NEW.id);RETURN NEW;END;$$;
CREATE TRIGGER specobj_ta AFTER INSERT ON specobj_ts FOR EACH ROW EXECUTE FUNCTION specobj_tf('always');ALTER TABLE specobj_ts ENABLE ALWAYS TRIGGER specobj_ta;
CREATE TRIGGER specobj_tg AFTER INSERT ON specobj_ts FOR EACH ROW EXECUTE FUNCTION specobj_ef();ALTER TABLE specobj_ts ENABLE ALWAYS TRIGGER specobj_tg;
CREATE TRIGGER specobj_to AFTER INSERT ON specobj_ts FOR EACH ROW EXECUTE FUNCTION specobj_tf('origin');
CREATE TRIGGER specobj_tr AFTER INSERT ON specobj_ts FOR EACH ROW EXECUTE FUNCTION specobj_tf('replica');ALTER TABLE specobj_ts ENABLE REPLICA TRIGGER specobj_tr;
-- @step node=BOTH mode=recover_sub desc=sync
-- @step node=N1 mode=exec desc=i1
INSERT INTO specobj_ts VALUES(1);
-- @step node=N2 mode=wait_eq expect="always:replica:1,replica:replica:1|2" desc=w2
SELECT coalesce((SELECT string_agg(k||':'||r||':'||d,',' ORDER BY seq) FROM specobj_tl),'')||'|'||(SELECT count(*) FROM specobj_te WHERE sid=1);
-- @step node=N1 mode=query_check expect="always:origin:1,origin:origin:1|1" desc=q1
SELECT string_agg(k||':'||r||':'||d,',' ORDER BY seq)||'|'||(SELECT count(*) FROM specobj_te WHERE sid=1) FROM specobj_tl;
-- @step node=BOTH mode=exec desc=grd
CREATE OR REPLACE FUNCTION specobj_ef() RETURNS TRIGGER LANGUAGE plpgsql AS $$BEGIN IF current_setting('session_replication_role')='origin' AND pg_trigger_depth()=1 THEN INSERT INTO public.specobj_te(sid) VALUES(NEW.id);END IF;RETURN NEW;END;$$;
-- @step node=N1 mode=exec desc=i2
INSERT INTO specobj_ts VALUES(2);
-- @step node=N2 mode=wait_eq expect=1 desc=g2
SELECT count(*) FROM specobj_te WHERE sid=2;
-- @step node=N1 mode=query_check expect=1 desc=g1
SELECT count(*) FROM specobj_te WHERE sid=2;
-- @step node=BOTH mode=exec desc=clr
DROP TABLE IF EXISTS specobj_ts,specobj_te,specobj_tl;DROP FUNCTION IF EXISTS specobj_tf(),specobj_ef();
-- @step node=BOTH mode=recover_sub desc=rec
