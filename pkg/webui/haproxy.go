package webui

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	haScriptTagRe   = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script\s*>`)
	haInlineEventRe = regexp.MustCompile(`(?is)\s+on[a-z]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)`)
)

type haProxyFetchOpts struct {
	ctr             string
	hostURL         string
	intPort         int
	path            string
	isTLS           bool
	csvMode         bool
	useStatsFetcher bool
	useUnix         bool
	useWget         bool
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

// sanitizeHAProxyHTML strips script tags and inline event handlers before serving proxy HTML.
func sanitizeHAProxyHTML(raw string) string {
	return haInlineEventRe.ReplaceAllString(haScriptTagRe.ReplaceAllString(raw, ""), "")
}

// fetchHAProxy retrieves stats via StatsFetcher, direct HTTP, container socat, unix socket, or wget.
func (s *Server) fetchHAProxy(ctx context.Context, opts haProxyFetchOpts) (string, string, error) {
	if opts.useStatsFetcher && s.cfg.StatsFetcher != nil {
		body, err := s.cfg.StatsFetcher(ctx, opts.hostURL)
		return body, "stats_fetcher", err
	}
	valid := func(body string) bool {
		return body != "" && (!opts.csvMode || strings.Contains(body, "pxname"))
	}
	if !opts.isTLS && opts.hostURL != "" {
		if body, err := opsHTTPGet(ctx, opts.hostURL); err == nil && valid(body) {
			return body, "http", nil
		}
	}
	if !opts.isTLS && opts.intPort > 0 && opts.ctr != "" {
		req := fmt.Sprintf("GET %s HTTP/1.0\r\nHost: localhost\r\n\r\n", opts.path)
		if out, _, code, err := s.cfg.Runner.Run(ctx, []byte(req), "docker", "exec", "-i", opts.ctr, "socat", "-", fmt.Sprintf("TCP:127.0.0.1:%d", opts.intPort)); err == nil && code == 0 {
			if body := stripHTTPHeaders(string(out)); valid(body) {
				return body, "socat", nil
			}
		}
	}
	if opts.useUnix && opts.csvMode && opts.ctr != "" {
		if out, _, code, err := s.cfg.Runner.Run(ctx, []byte("show stat\n"), "docker", "exec", "-i", opts.ctr, "socat", "-", "UNIX-CONNECT:/tmp/haproxy.sock"); err == nil && code == 0 && strings.Contains(string(out), "pxname") {
			return string(out), "unix_socket", nil
		}
	}
	if !opts.isTLS && opts.useWget && opts.intPort > 0 && opts.ctr != "" {
		cmd := fmt.Sprintf("wget -qO- 'http://127.0.0.1:%d%s'\n", opts.intPort, opts.path)
		if out, _, code, err := s.cfg.Runner.Run(ctx, []byte(cmd), "docker", "exec", "-i", opts.ctr, "sh"); err == nil && code == 0 && valid(string(out)) {
			return string(out), "wget", nil
		}
	}
	return "", "", errors.New("HAProxy stats unreachable")
}

func (s *Server) fetchHAProxyPath(ctx context.Context, p string) (string, error) {
	targetURL := s.cfg.StatsURL
	if targetURL == "" || p == "/" {
		targetURL = s.directStatsURL() + strings.TrimPrefix(p, "/")
	}
	body, _, err := s.fetchHAProxy(ctx, haProxyFetchOpts{
		ctr: s.profile.ProxyContainer, hostURL: targetURL, intPort: s.profile.StatsPort,
		path: p, csvMode: p == "/;csv", useStatsFetcher: true, useUnix: p == "/;csv", useWget: true,
	})
	return body, err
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
