//go:build !whisper || !(windows || (linux && amd64))

package main

// Build senza motore di trascrizione (compilazione locale senza -tags whisper).
var whisperEngine []byte
