package webui

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

var (
	haScriptTagRe   = regexp.MustCompile(`(?is)<script\b[^>]*>(?:.*?</script\s*>|.*$)`)
	haInlineEventRe = regexp.MustCompile(`(?is)([\s/]+)on[a-z]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)`)
	haURLAttrRe     = regexp.MustCompile(`(?is)((?:href|src|action|formaction)\s*=\s*)(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	haHTTPGet       = defaultHAHTTPGet
)

type haProxyFetchOpts struct {
	ctr, hostURL, path              string
	intPort                         int
	isTLS, csvMode, useStatsFetcher bool
	useUnix, useWget                bool
	httpGet                         func(context.Context, string) (string, error)
}

func defaultHAHTTPGet(ctx context.Context, targetURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := (&http.Client{Timeout: time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("stats HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	return string(b), err
}

func stripHTTPHeaders(raw string) string {
	if _, body, ok := strings.Cut(raw, "\r\n\r\n"); ok {
		return body
	}
	if _, body, ok := strings.Cut(raw, "\n\n"); ok {
		return body
	}
	return raw
}

// sanitizeHAProxyHTML strips script tags, inline event handlers, and active URL schemes.
func sanitizeHAProxyHTML(raw string) string {
	s := haScriptTagRe.ReplaceAllString(raw, "")
	s = haInlineEventRe.ReplaceAllStringFunc(s, func(m string) string {
		if strings.HasPrefix(m, "/") {
			return " "
		}
		return ""
	})
	return haURLAttrRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := haURLAttrRe.FindStringSubmatch(m)
		if len(sub) < 5 {
			return m
		}
		norm := strings.Map(func(r rune) rune {
			if r <= ' ' {
				return -1
			}
			return r
		}, strings.ToLower(html.UnescapeString(sub[2]+sub[3]+sub[4])))
		if strings.HasPrefix(norm, "javascript:") || strings.HasPrefix(norm, "vbscript:") || strings.HasPrefix(norm, "data:text/html") {
			return sub[1] + `"#"`
		}
		return m
	})
}

// fetchHAProxy retrieves stats via StatsFetcher, HTTP, socat TCP, unix socket, or wget.
func (s *Server) fetchHAProxy(ctx context.Context, opts haProxyFetchOpts) (string, string, error) {
	if opts.useStatsFetcher && s.cfg.StatsFetcher != nil {
		b, err := s.cfg.StatsFetcher(ctx, opts.hostURL)
		return b, "stats_fetcher", err
	}
	valid := func(b string) bool { return b != "" && (!opts.csvMode || strings.Contains(b, "pxname")) }
	var lastErr error
	tryCmd := func(stdin []byte, strip, wantCSV bool, args ...string) (string, bool) {
		out, se, code, err := s.cfg.Runner.Run(ctx, stdin, "docker", args...)
		if err != nil || code != 0 {
			lastErr = errors.New(errMsg(se, err))
			return "", false
		}
		b := string(out)
		if strip {
			b = stripHTTPHeaders(b)
		}
		if (wantCSV && !strings.Contains(b, "pxname")) || (!wantCSV && !valid(b)) {
			lastErr = errors.New("invalid HAProxy response")
			return "", false
		}
		return b, true
	}
	httpFn := opts.httpGet
	if httpFn == nil {
		httpFn = haHTTPGet
	}
	if !opts.isTLS && opts.hostURL != "" {
		if b, err := httpFn(ctx, opts.hostURL); err == nil && valid(b) {
			return b, "http", nil
		} else if lastErr = err; err == nil {
			lastErr = errors.New("invalid HAProxy response")
		}
	}
	if opts.intPort > 0 && opts.ctr != "" {
		target := fmt.Sprintf("TCP:127.0.0.1:%d,shut-none", opts.intPort)
		if opts.isTLS {
			target = fmt.Sprintf("OPENSSL:127.0.0.1:%d,verify=0", opts.intPort)
		}
		req := fmt.Sprintf("GET %s HTTP/1.0\r\nHost: localhost\r\nConnection: close\r\n\r\n", opts.path)
		if b, ok := tryCmd([]byte(req), true, false, "exec", "-i", opts.ctr, "socat", "-", target); ok {
			return b, "socat", nil
		}
	}
	if opts.useUnix && opts.csvMode && opts.ctr != "" {
		if b, ok := tryCmd([]byte("show stat\n"), false, true, "exec", "-i", opts.ctr, "socat", "-", "UNIX-CONNECT:/tmp/haproxy.sock"); ok {
			return b, "unix_socket", nil
		}
	}
	if opts.useWget && opts.intPort > 0 && opts.ctr != "" {
		args, url := []string{"exec", opts.ctr, "wget"}, fmt.Sprintf("http://127.0.0.1:%d%s", opts.intPort, opts.path)
		if opts.isTLS {
			args = append(args, "--no-check-certificate")
			url = fmt.Sprintf("https://127.0.0.1:%d%s", opts.intPort, opts.path)
		}
		if b, ok := tryCmd(nil, false, false, append(args, "-qO-", url)...); ok {
			return b, "wget", nil
		}
	}
	if lastErr != nil {
		return "", "", fmt.Errorf("HAProxy stats unreachable: %w", lastErr)
	}
	return "", "", errors.New("HAProxy stats unreachable")
}

func (s *Server) fetchHAProxyPath(ctx context.Context, p string) (string, error) {
	u := s.cfg.StatsURL
	if u == "" || p == "/" {
		u = s.directStatsURL() + strings.TrimPrefix(p, "/")
	}
	px, _ := catalog.PrimaryProxy(s.env)
	b, _, err := s.fetchHAProxy(ctx, haProxyFetchOpts{
		ctr: px.Container, hostURL: u, intPort: s.statsPort,
		path: p, csvMode: p == "/;csv", useStatsFetcher: true, useUnix: p == "/;csv", useWget: true,
	})
	return b, err
}

func parseHAProxyCSV(raw string) ([]HAProxyFrontend, []HAProxyBackend, error) {
	r := csv.NewReader(strings.NewReader(raw))
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	var idx map[string]int
	fe, be := []HAProxyFrontend{}, []HAProxyBackend{}
	col := func(rec []string, k string) string {
		if i, ok := idx[k]; ok && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	num := func(rec []string, k string) int64 { v, _ := strconv.ParseInt(col(rec, k), 10, 64); return v }
	for _, rec := range rows {
		if len(rec) < 2 {
			continue
		}
		if idx == nil {
			if strings.TrimSpace(strings.TrimPrefix(rec[0], "#")) == "pxname" {
				idx = make(map[string]int, len(rec))
				for i, h := range rec {
					idx[strings.TrimSpace(strings.TrimPrefix(h, "#"))] = i
				}
			}
			continue
		}
		px, sv := col(rec, "pxname"), col(rec, "svname")
		if px == "" || sv == "" || sv == "BACKEND" {
			continue
		}
		if sv == "FRONTEND" {
			fe = append(fe, HAProxyFrontend{px, col(rec, "status"), num(rec, "scur"), num(rec, "smax"), num(rec, "stot"), num(rec, "bin"), num(rec, "bout")})
		} else {
			be = append(be, HAProxyBackend{px, sv, col(rec, "status"), col(rec, "check_status"), num(rec, "check_duration"), num(rec, "scur"), num(rec, "smax"), num(rec, "stot"), num(rec, "bin"), num(rec, "bout"), num(rec, "downtime")})
		}
	}
	if idx == nil {
		return nil, nil, errors.New("missing HAProxy CSV header")
	}
	return fe, be, nil
}
