//go:build !windows && !linux

package main

func decodeAudioPlatform(path string) (*audioClip, error) { return nil, errNoAudioDecoder }
