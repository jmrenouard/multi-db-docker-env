package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jmrenouard/multi-db-docker-env/pkg/docker"
)

func TestResolveWSLPath(t *testing.T) {
	ctx := context.Background()

	t.Run("custom wslpath output", func(t *testing.T) {
		mock := &docker.MockCommandRunner{Output: []byte("/c/work/repo\n")}
		got := resolveWSLPath(ctx, mock, `C:\work\repo`)
		if got != "/c/work/repo" {
			t.Fatalf("got %q, want /c/work/repo", got)
		}
		if len(mock.Calls) != 1 || strings.Join(mock.Calls[0], " ") != `wsl.exe wslpath -u C:\work\repo` {
			t.Fatalf("unexpected calls: %v", mock.Calls)
		}
	})

	t.Run("fallback when wsl.exe errors", func(t *testing.T) {
		mock := &docker.MockCommandRunner{Err: errors.New("wsl.exe not found"), ExitCode: 1}
		got := resolveWSLPath(ctx, mock, `C:\work\repo`)
		if got != "/mnt/c/work/repo" {
			t.Fatalf("got %q, want /mnt/c/work/repo", got)
		}
	})

	t.Run("linux path passthrough", func(t *testing.T) {
		mock := &docker.MockCommandRunner{Output: []byte("/should/not/run\n")}
		got := resolveWSLPath(ctx, mock, "/home/dev/repo")
		if got != "/home/dev/repo" {
			t.Fatalf("got %q, want /home/dev/repo", got)
		}
		if len(mock.Calls) != 0 {
			t.Fatalf("expected no wsl.exe call for Linux path, got %v", mock.Calls)
		}
	})
}

func TestRunAlpineCleanup(t *testing.T) {
	ctx := context.Background()

	t.Run("native mount succeeds", func(t *testing.T) {
		mock := &docker.MockCommandRunner{}
		client := docker.NewClientWithRunner(mock)
		if err := runAlpineCleanup(ctx, client, "/work/repo", []string{"datadir_01"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(mock.Calls) != 1 || !strings.Contains(strings.Join(mock.Calls[0], " "), "type=bind,source=/work/repo,target=/workspace") {
			t.Fatalf("unexpected calls: %v", mock.Calls)
		}
	})

	t.Run("native fails and wslpath retry succeeds", func(t *testing.T) {
		mock := &docker.MockCommandRunner{
			Custom: func(_ context.Context, name string, args ...string) ([]byte, []byte, int, error) {
				if name == "wsl.exe" {
					return []byte("/c/work/repo\n"), nil, 0, nil
				}
				joined := strings.Join(args, " ")
				if strings.Contains(joined, `source=C:\work\repo`) {
					return nil, []byte("invalid mount"), 125, errors.New("win mount failed")
				}
				return nil, nil, 0, nil
			},
		}
		client := docker.NewClientWithRunner(mock)
		if err := runAlpineCleanup(ctx, client, `C:\work\repo`, []string{"datadir_01"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(mock.Calls) != 3 {
			t.Fatalf("expected 3 calls (docker, wsl.exe, docker), got %d: %v", len(mock.Calls), mock.Calls)
		}
		if !strings.Contains(strings.Join(mock.Calls[2], " "), "type=bind,source=/c/work/repo,target=/workspace") {
			t.Fatalf("expected wslpath retry mount, got %v", mock.Calls[2])
		}
	})

	t.Run("both native and wsl retry fail", func(t *testing.T) {
		mock := &docker.MockCommandRunner{
			Custom: func(_ context.Context, name string, _ ...string) ([]byte, []byte, int, error) {
				if name == "wsl.exe" {
					return nil, []byte("wsl missing"), 1, errors.New("not found")
				}
				return nil, []byte("permission denied"), 1, errors.New("docker failed")
			},
		}
		client := docker.NewClientWithRunner(mock)
		err := runAlpineCleanup(ctx, client, `C:\work\repo`, []string{"datadir_01"})
		if err == nil || !strings.Contains(err.Error(), "cleanup failed (1): permission denied") {
			t.Fatalf("expected cleanup failure error, got %v", err)
		}
		if len(mock.Calls) != 3 || !strings.Contains(strings.Join(mock.Calls[2], " "), "type=bind,source=/mnt/c/work/repo,target=/workspace") {
			t.Fatalf("expected fallback /mnt/c retry before error, got %v", mock.Calls)
		}
	})
}
