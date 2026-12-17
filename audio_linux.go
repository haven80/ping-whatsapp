package main

import (
	"os/exec"
	"time"
)

// decodeAudioPlatform: M4A/AAC e gli altri formati audio con ffmpeg, se è installato.
func decodeAudioPlatform(path string) (*audioClip, error) {
	if !hasCmd("ffmpeg") {
		return nil, errNoAudioDecoder
	}
	ctx, cancel := withTimeout(2 * time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-i", path, "-t", "1800",
		"-f", "s16le", "-ac", "2", "-ar", "48000", "-").Output()
	if err != nil || len(out) < audioFrame {
		return nil, errNoAudioDecoder
	}
	return &audioClip{pcm: out[:len(out)/audioFrame*audioFrame]}, nil
}
