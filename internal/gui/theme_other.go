//go:build !windows

package gui

import (
	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/theme/fluent"
)

// detectSystemTheme follows the OS dark/light preference using Fluent Design.
func detectSystemTheme(gogpuApp *gogpu.App) *fluent.Theme {
	if gogpuApp != nil && gogpuApp.DarkMode() {
		return fluent.NewDarkTheme()
	}
	return fluent.NewTheme()
}
