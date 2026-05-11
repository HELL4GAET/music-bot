package ytdlp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"music-bot-v2/internal/music"
)

const (
	defaultBinaryPath = "yt-dlp"
	defaultTempDir    = "/tmp"
	defaultTimeoutSec = 60
	audioFormat       = "bestaudio[ext=m4a]/bestaudio[acodec^=mp4a]/bestaudio[ext=mp3]"
)

type Client struct {
	binaryPath string
	tempDir    string
	timeoutSec int
}

func NewClient(binaryPath string, tempDir string, timeoutSec int) *Client {
	if strings.TrimSpace(binaryPath) == "" {
		binaryPath = defaultBinaryPath
	}
	if strings.TrimSpace(tempDir) == "" {
		tempDir = defaultTempDir
	}
	if timeoutSec <= 0 {
		timeoutSec = defaultTimeoutSec
	}

	return &Client{
		binaryPath: binaryPath,
		tempDir:    tempDir,
		timeoutSec: timeoutSec,
	}
}

func (c *Client) DownloadMP3(ctx context.Context, id string) (music.DownloadResult, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return music.DownloadResult{}, errors.New("id is empty")
	}

	ctxWithTimeout, cancel := context.WithTimeout(ctx, time.Duration(c.timeoutSec)*time.Second)
	defer cancel()

	return c.downloadToFile(ctxWithTimeout, id)
}

func (c *Client) downloadToFile(ctx context.Context, id string) (music.DownloadResult, error) {
	tempDir, err := os.MkdirTemp(c.tempDir, "music-bot-ytdlp-*")
	if err != nil {
		return music.DownloadResult{}, fmt.Errorf("create temp dir: %w", err)
	}

	cleanup := func() {
		_ = os.RemoveAll(tempDir)
	}

	outputTemplate := filepath.Join(tempDir, "%(id)s.%(ext)s")
	videoURL := buildVideoURL(id)
	args := []string{
		"--no-progress",
		"--no-playlist",
		"--format", audioFormat,
		"--output", outputTemplate,
		videoURL,
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd := exec.CommandContext(ctx, c.binaryPath, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		cleanup()
		return music.DownloadResult{}, fmt.Errorf("run yt-dlp: %w: %s", err, commandOutput(stdout.String(), stderr.String()))
	}

	filePath, err := findDownloadedFile(tempDir)
	if err != nil {
		cleanup()
		return music.DownloadResult{}, err
	}

	return music.DownloadResult{
		FilePath: filePath,
		TempDir:  tempDir,
	}, nil
}

func buildVideoURL(id string) string {
	return "https://www.youtube.com/watch?v=" + id
}

func findDownloadedFile(tempDir string) (string, error) {
	entries, err := os.ReadDir(tempDir)
	if err != nil {
		return "", fmt.Errorf("read temp dir: %w", err)
	}

	var fallbackPath string

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		path := filepath.Join(tempDir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			return "", fmt.Errorf("read downloaded file info: %w", err)
		}
		if info.Size() == 0 {
			continue
		}

		if strings.EqualFold(filepath.Ext(entry.Name()), ".mp3") {
			return path, nil
		}

		if fallbackPath == "" {
			fallbackPath = path
		}
	}

	if fallbackPath != "" {
		return fallbackPath, nil
	}

	return "", errors.New("yt-dlp did not produce an audio file")
}

func commandOutput(stdout string, stderr string) string {
	output := strings.TrimSpace(stderr)
	if output != "" {
		return output
	}

	output = strings.TrimSpace(stdout)
	if output != "" {
		return output
	}

	return "no command output"
}
