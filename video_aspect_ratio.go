package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
)

func getVideoAspectRatio(filePath string) (string, error) {
	cmd := exec.Command("ffprobe", "-v", "error",
		"-print_format", "json", "-show_streams", filePath)

	var stdout bytes.Buffer
	cmd.Stdout = &stdout

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("run ffprobe: %w", err)
	}

	var probe struct {
		Streams []struct {
			Width  int `json:"width"`
			Height int `json:"height"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &probe); err != nil {
		return "", fmt.Errorf("decode ffprobe output: %w", err)
	}

	if len(probe.Streams) == 0 {
		return "", fmt.Errorf("ffprobe found no streams")
	}

	width, height := probe.Streams[0].Width, probe.Streams[0].Height
	if width <= 0 || height <= 0 {
		return "", fmt.Errorf("first stream has invalid dimensions")
	}

	ratio := float64(width) / float64(height)
	const tolerance = 0.01

	switch {
	case ratio >= 16.0/9.0-tolerance && ratio <= 16.0/9.0+tolerance:
		return "16:9", nil
	case ratio >= 9.0/16.0-tolerance && ratio <= 9.0/16.0+tolerance:
		return "9:16", nil
	default:
		return "other", nil
	}
}
