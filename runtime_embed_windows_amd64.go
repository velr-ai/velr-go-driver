package velr

import _ "embed"

//go:embed runtime/win32-x64-msvc/prebuilt/velrc.dll.gz
var embeddedRuntime []byte

//go:embed runtime/win32-x64-msvc/prebuilt/velrc.dll.sha256
var embeddedRuntimeSHA256 string
