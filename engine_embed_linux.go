//go:build whisper && linux && amd64

package main

import _ "embed"

//go:embed engine/whisper-cli-linux-x86_64
var whisperEngine []byte
