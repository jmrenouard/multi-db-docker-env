#!/usr/bin/env bash
# PG bidirectional special-objects live SQL runner (PG 17/18/19).
set -euo pipefail
[ -f .env ]&&{ set -a;. ./.env;set +a; }
U="${PG_USER:-postgres}"; D="${PG_DB:-labdb}"; P="${DB_ROOT_PASSWORD:-rootpass}"
SD="$(cd "$(dirname "${BASH_SOURCE[0]}")"&&pwd)/sql/pg_birep"
PASS=0; FAIL=0; REP=""; N1=""; N2=""; PUB=""; O1=0; O2=0
log(){ echo "$1"; [ -n "$REP" ]&&printf '%s\n' "$1">>"$REP"||true; }
ok(){ PASS=$((PASS+1)); log "[PASS] $1"; }
bad(){ FAIL=$((FAIL+1)); log "[FAIL] $1"; }
die(){ bad "$1"; return 1; }
up(){ docker ps --format '{{.Names}}' 2>/dev/null|grep -qx "$1"; }
stk(){ case "$1" in pg-birep) N1=pg_birep_node1;N2=pg_birep_node2;PUB=pub_birep;; pg18-birep) N1=pg18_birep_node1;N2=pg18_birep_node2;PUB=pub_pg18_birep;; pg19-birep) N1=pg19_birep_node1;N2=pg19_birep_node2;PUB=pub_pg19_birep;; *) echo "Usage: $0 [pg-birep|pg18-birep|pg19-birep|all]" >&2;exit 1;; esac; }
q(){ printf '%s\n' "$2"|docker exec -i -e PGPASSWORD="$P" "$1" psql -qtA -v ON_ERROR_STOP=1 -v VERBOSITY=verbose -v pub_name="$PUB" -v sub_n1=sub_from_node2 -v sub_n2=sub_from_node1 -U "$U" -d "$D"; }
rs(){ case "$1" in sub_n1) echo sub_from_node2;; sub_n2) echo sub_from_node1;; *) echo "$1";; esac; }
rn(){ case "$1" in N1) echo "$N1";; N2) echo "$N2";; BOTH) echo "$N1 $N2";; *) return 1;; esac; }
ns(){ [ "$1" = "$N1" ]&&echo sub_from_node2||echo sub_from_node1; }
goff(){ [ "$1" = "$N1" ]&&echo "$O1"||echo "$O2"; }
soff(){ local c; c="$(docker logs "$1" 2>&1|wc -l|tr -d '[:space:]')"; [ "$1" = "$N1" ]&&O1="${c:-0}"||O2="${c:-0}"; }
gsql(){ sed -n 's/.*ERROR: *\([0-9A-Z]\{5\}\):.*/\1/p'<<<"$1"|head -n 1||true; }
srq(){ echo "SELECT count(*) FROM pg_subscription_rel WHERE srsubstate<>'r';"; }
swq(){ echo "SELECT count(*) FROM pg_stat_subscription WHERE subname='$1' AND relid IS NULL AND leader_pid IS NULL AND pid IS NOT NULL;"; }
rf(){ q "$1" "ALTER SUBSCRIPTION $2 REFRESH PUBLICATION WITH (copy_data=false);"; }
flog(){ local n o e l; for n in "$N1" "$N2"; do o="$(goff "$n")"; e="$(docker logs "$n" 2>&1|tail -n +"$((o+1))"|grep -E 'ERROR: +[0-9A-Z]{5}:'||true)"; [ -z "$e" ]||while IFS= read -r l; do [ -n "$l" ]&&[ -n "$REP" ]&&printf '  [LOG %s] %s\n' "$n" "$l">>"$REP"; done<<<"$e"; soff "$n"; done; }
weq(){ local n="$1" s="$2" e="$3" t="${4:-20}" i=0 g=""; while [ "$i" -lt "$t" ]; do g="$(q "$n" "$s" 2>/dev/null|tr -d '\r'||true)"; [ "$g" = "$e" ]&&{ printf '%s' "$g"; return 0; }; sleep 1; i=$((i+1)); done; printf '%s' "$g"; return 1; }
sk(){ local n="$1" s="$2" o l="" i=0; o="$(goff "$n")"; while [ "$i" -lt 6 ]; do l="$(docker logs "$n" 2>&1|tail -n +"$((o+1))"|sed -n 's/.*finished at \([0-9A-F]\+\/[0-9A-F]\+\).*/\1/p'|tail -n 1||true)"; [ -n "$l" ]&&{ q "$n" "ALTER SUBSCRIPTION $s SKIP (lsn='$l');" >/dev/null 2>&1||true; soff "$n"; return 0; }; sleep 1; i=$((i+1)); done; }
rec(){ local n s; flog; for n in $(rn "$1"); do s="$(ns "$n")"; q "$n" "ALTER SUBSCRIPTION $s ENABLE;">/dev/null 2>&1||true; rf "$n" "$s">/dev/null; weq "$n" "$(srq)" 0 20 >/dev/null||return 1; weq "$n" "$(swq "$s")" 1 20 >/dev/null||return 1; done; }
clr(){
  [ -n "$N1" ]&&[ -n "$N2" ]&&up "$N1"&&up "$N2"||return 0
  local n s w sql='DROP SUBSCRIPTION IF EXISTS specobj_sb;DROP PUBLICATION IF EXISTS specobj_ps,specobj_p,specobj_q;ALTER PUBLICATION :pub_name SET(publish_via_partition_root=false);
SELECT current_setting('\''server_version_num'\'')::int>=180000 p18\gset
\if :p18
ALTER PUBLICATION :pub_name SET(publish_generated_columns=none);
\endif
DO $$ DECLARE r RECORD;BEGIN FOR r IN SELECT relname,relkind FROM pg_class WHERE relnamespace='\''public'\''::regnamespace AND relname LIKE '\''specobj_%'\'' AND relkind IN('\''m'\'','\''v'\'','\''r'\'','\''p'\'','\''S'\'') LOOP EXECUTE format('\''DROP %s IF EXISTS %I CASCADE'\'',CASE r.relkind WHEN '\''m'\'' THEN '\''MATERIALIZED VIEW'\'' WHEN '\''v'\'' THEN '\''VIEW'\'' WHEN '\''S'\'' THEN '\''SEQUENCE'\'' ELSE '\''TABLE'\'' END,r.relname);END LOOP;END $$;
DROP FUNCTION IF EXISTS specobj_tf(),specobj_ef() CASCADE;DROP EXTENSION IF EXISTS pg_trgm;DROP ROLE IF EXISTS specobj_app_role;SELECT lo_unlink(oid) FROM pg_largeobject_metadata WHERE oid=99101;'
  for n in "$N1" "$N2"; do q "$n" "$sql">/dev/null 2>&1||true; done
  for n in "$N1" "$N2"; do s="$(ns "$n")"; q "$n" "ALTER SUBSCRIPTION $s ENABLE;">/dev/null 2>&1||true; w="$(q "$n" "$(swq "$s")" 2>/dev/null||echo 0)"; [ "$w" = 1 ]||sk "$n" "$s">/dev/null 2>&1||true; rf "$n" "$s">/dev/null 2>&1||true; weq "$n" "$(srq)" 0 15 >/dev/null||true; q "$n" "SELECT pg_stat_reset_subscription_stats(oid) FROM pg_subscription;">/dev/null 2>&1||true; done
}
trap clr EXIT
pstep(){ local s="${1#-- @step }" k v; SN="" SM="" SD="" SE="" SR="" SS="" SUB="" STO=20; while [ -n "$s" ]; do s="${s#"${s%%[![:space:]]*}"}"; [ -z "$s" ]&&break; k="${s%%=*}"; s="${s#*=}"; if [[ "$s" == \"* ]]; then s="${s#\"}"; v="${s%%\"*}"; s="${s#*\"}"; else v="${s%%[[:space:]]*}"; [ "$v" = "$s" ]&&s=""||s="${s#"$v"}"; fi; case "$k" in node) SN="$v";; mode) SM="$v";; desc) SD="$v";; expect) SE="$v";; regex) SR="$v";; sqlstate) SS="$v";; sub) SUB="$v";; timeout) STO="$v";; esac; done; }
estep(){
  local sql="$2" lbl="$1 [$SN/$SM] $SD" n out rc sub off i okm el cl gs; [ -n "$SM" ]||return 0
  case "$SM" in
    exec) for n in $(rn "$SN"); do rc=0; out="$(q "$n" "$sql" 2>&1)"||rc=$?; [ "$rc" -eq 0 ]||die "$lbl ($n): $out"; done; ok "$lbl";;
    query_check) for n in $(rn "$SN"); do rc=0; out="$(q "$n" "$sql" 2>&1|tr -d '\r')"||rc=$?; [ "$rc" -eq 0 ]||die "$lbl ($n): $out"; [ -z "$SE" ]||[ "$out" = "$SE" ]||die "$lbl ($n): '$out'!='$SE'"; [ -z "$SR" ]||[[ "$out" =~ $SR ]]||die "$lbl ($n): '$SR'!='$out'"; ok "$lbl ($n->$out)"; done;;
    wait_eq) for n in $(rn "$SN"); do out="$(weq "$n" "$sql" "$SE" "$STO")"&&ok "$lbl ($n->$out)"||die "$lbl ($n): to=$STO '$out'!='$SE'"; done;;
    expect_err) for n in $(rn "$SN"); do rc=0; out="$(q "$n" "$sql" 2>&1|tr -d '\r')"||rc=$?; [ "$rc" -ne 0 ]||die "$lbl ($n): no err ($SS)"; gs="$(gsql "$out")"; el="$(grep -m1 'ERROR:'<<<"$out"||true)"; [ -z "$SS" ]||[ "$gs" = "$SS" ]||die "$lbl ($n): '$gs'!='$SS' ($el)"; [ -z "$SR" ]||[[ "$out" =~ $SR ]]||die "$lbl ($n): '$SR' ($el)"; ok "$lbl ($n SQLSTATE=${gs:-none}|$el)"; done;;
    expect_sub_err) sub="$(rs "$SUB")"; for n in $(rn "$SN"); do off="$(goff "$n")"; i=0; okm=""; while [ "$i" -lt "$STO" ]; do out="$(docker logs "$n" 2>&1|tail -n +"$((off+1))"|tr -d '\r')"; el="$(grep -E 'ERROR: +[0-9A-Z]{5}:'<<<"$out"|tail -n 1||true)"; if [ -n "$el" ]; then gs="$(gsql "$el")"; if { [ -z "$SS" ]||[ "$gs" = "$SS" ]; }&&{ [ -z "$SR" ]||[[ "$out" =~ $SR ]]; }; then cl="$(grep -A2 -F "$el"<<<"$out"|grep -m1 'CONTEXT:'||true)"; okm=1; break; fi; fi; sleep 1; i=$((i+1)); done; [ -n "$okm" ]||die "$lbl ($n/$sub): miss '$SS' '$SR'"; soff "$n"; ok "$lbl ($n/$sub SQLSTATE=${gs:-none}|$el|$cl)"; done;;
    skip_err) sub="$(rs "$SUB")"; for n in $(rn "$SN"); do sk "$n" "$sub"; ok "$lbl ($n/$sub)"; done;;
    recover_sub) rec "$SN"&&ok "$lbl"||die "$lbl: rec fail";;
    *) die "$lbl: bad mode '$SM'";;
  esac
}
run_sql(){ local f="$1" m l sql=""; m="$(basename "$f" .sql)"; SN="" SM="" SD="" SE="" SR="" SS="" SUB="" STO=20; soff "$N1"; soff "$N2"; while IFS= read -r l||[ -n "$l" ]; do l="${l%$'\r'}"; if [[ "$l" == "-- @step "* ]]; then estep "$m" "$sql"||return 1; pstep "$l"; sql=""; elif [ -n "$SM" ]; then sql+="${l}"$'\n'; fi; done<"$f"; estep "$m" "$sql"||return 1; flog; }
run_stk(){
  local st="$1" ver f p1 p2; stk "$st"; up "$N1"&&up "$N2"||{ echo "[ERROR] Stack '$st' down." >&2; return 1; }; PASS=0; FAIL=0; mkdir -p reports; REP="reports/test_pg_birep_special_objects_${st}_$(date +%Y%m%d_%H%M%S).md"
  ver="$(q "$N1" "SELECT version();" 2>/dev/null||echo unknown)"; printf '# %s\n- UTC: %s\n- Nodes: %s,%s (%s)\n- Ver: %s\n\n' "$st" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$N1" "$N2" "$PUB" "$ver">"$REP"
  clr; for f in "${SD}"/[0-9][0-9]_*.sql; do log "## $(basename "$f")"; run_sql "$f"||{ log "[ABORT] $(basename "$f")"; clr; }; log ""; done; clr
  p1="$(q "$N1" "SELECT count(*) FROM pg_publication_tables WHERE pubname='$PUB';" 2>/dev/null||echo ?)"; p2="$(q "$N2" "SELECT count(*) FROM pg_publication_tables WHERE pubname='$PUB';" 2>/dev/null||echo ?)"
  [ "$p1" = 1 ]&&[ "$p2" = 1 ]&&ok "Parity ($p1/$p2)"||bad "Pub: $p1/$p2"; log "$st: PASS=$PASS FAIL=$FAIL ($REP)"; [ "$FAIL" -eq 0 ]
}
S=(); if [ "$#" -eq 0 ]; then up pg_birep_node1&&S+=(pg-birep); up pg18_birep_node1&&S+=(pg18-birep); up pg19_birep_node1&&S+=(pg19-birep); [ "${#S[@]}" -gt 0 ]||{ echo "[ERROR] No active bidirectional PG stack found." >&2; exit 1; }
elif [ "$#" -eq 1 ]; then case "$1" in all) S=(pg-birep pg18-birep pg19-birep);; pg-birep|pg18-birep|pg19-birep) S=("$1");; *) stk "$1";; esac
else echo "Usage: $0 [pg-birep|pg18-birep|pg19-birep|all]" >&2; exit 1; fi
rc=0; for st in "${S[@]}"; do run_stk "$st"||rc=1; done; exit "$rc"
