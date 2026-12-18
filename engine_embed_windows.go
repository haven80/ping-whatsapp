//go:build whisper && windows

package main

import _ "embed"

// Motore whisper.cpp per Windows x64 (gira anche sui PC ARM, in emulazione).
//
//go:embed engine/whisper-cli.exe
var whisperEngine []byte
