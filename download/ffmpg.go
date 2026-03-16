package download

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	spectrogramFormat = "png"
)

func ffmpeg(videoURL string) (string, error) {
	outDir := "out_spectrogram"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}

	// base output path
	outPath := filepath.Join(outDir, "song."+audioFormat)

	// nếu tồn tại thì thêm _1, _2... để không đè
	if _, err := os.Stat(outPath); err == nil {
		ext := filepath.Ext(outPath)
		base := strings.TrimSuffix(outPath, ext)
		for i := 1; ; i++ {
			p := fmt.Sprintf("%s_%d%s", base, i, ext)
			if _, err := os.Stat(p); os.IsNotExist(err) {
				outPath = p
				break
			}
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}

	cmd := exec.Command(
		"ffmpeg",
		"-f", "bestaudio",
		"--extract-audio",
		"--audio-format", audioFormat,
		"-o", outPath,
		videoURL,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("yt-dlp failed: %w", err)
	}
	return outPath, nil
}
