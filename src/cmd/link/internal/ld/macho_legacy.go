// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import "internal/buildcfg"

// Keep the legacy macOS and SDK defaults for the target architecture.
// Set them before flag parsing so -macos and -macsdk can override either one.
func init() {
	if buildcfg.GOOS != "darwin" {
		return
	}
	switch buildcfg.GOARCH {
	case "amd64":
		macOS = macVersionFlag{10, 13, 0}
	case "arm64":
		macOS = macVersionFlag{11, 0, 0}
	default:
		return
	}
	macSDK = macOS
}
