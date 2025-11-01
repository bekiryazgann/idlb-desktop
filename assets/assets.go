//go:build windows

package assets

import _ "embed"

//go:embed icon.ico
var Icon []byte

//go:embed bin/agent.exe
var AgentExe []byte

//go:embed bin/tray.exe
var TrayExe []byte
