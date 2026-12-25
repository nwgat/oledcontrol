package gui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/radio"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/theme/fluent"
	"github.com/gogpu/ui/widget"

	"github.com/nwgat/oledcontrol/internal/config"
	"github.com/nwgat/oledcontrol/internal/webos"
)

func (c *Controller) presetsDir() string {
	return config.PresetsDir(c.cfgPath)
}

func (c *Controller) presetsDirLabel() string {
	dir := c.presetsDir()
	if dir == "" {
		return "Presets folder: (unavailable)"
	}
	return "JSON presets folder: " + dir
}

// loadJSONPresetsFromDisk merges any *.json preset files from the presets/
// directory next to config.json into the controller's in-memory preset list.
func (c *Controller) loadJSONPresetsFromDisk(reportStatus bool) {
	dir := c.presetsDir()
	if dir == "" {
		return
	}
	loaded, err := config.LoadPresetsFromDir(dir)
	if err != nil {
		if reportStatus {
			c.setStatus("Failed to load JSON presets: " + err.Error())
		}
		return
	}
	if len(loaded) == 0 {
		if reportStatus {
			c.setStatus("No JSON preset files found in " + dir)
		}
		c.rebuildSimplePresets()
		return
	}

	c.mu.Lock()
	for _, p := range loaded {
		c.cfg.UpsertPreset(p)
	}
	names := presetNames(c.cfg.Presets)
	c.mu.Unlock()

	c.saveConfig()
	c.presetNamesSig.Set(names)
	if c.presetIdxSig.Get() < 0 && len(names) > 0 {
		c.presetIdxSig.Set(0)
		c.presetNameSig.Set(names[0])
	}
	c.rebuildSimplePresets()
	c.syncWidgetsFromSignals()

	if reportStatus {
		c.setStatus(fmt.Sprintf("Loaded %d JSON preset(s) from %s.", len(loaded), dir))
	}
}

func (c *Controller) buildSimpleView(fl *fluent.Theme) widget.Widget {
	btnPainter := fluent.ButtonPainter{Theme: fl}
	cbPainter := fluent.CheckboxPainter{Theme: fl}

	presetsListBox := primitives.VBox().
		CrossAlign(primitives.CrossAxisStretch).
		Gap(8)

	c.mu.Lock()
	c.simplePresetsBox = presetsListBox
	c.uiTheme = fl
	c.mu.Unlock()

	presetsCard := c.cardBox(fl,
		primitives.HBox(
			primitives.Expanded(
				primitives.VBox(
					c.sectionTitle(fl, "Quick Presets (JSON)"),
					primitives.Text("Apply saved or imported JSON presets to the selected HDMI port in one click.").
						FontSize(12).
						Color(fl.Colors.OnSurfaceSecond),
				).Gap(2),
			),
			radio.NewGroup(
				radio.Items(
					radio.ItemDef{Value: "sdr", Label: "SDR"},
					radio.ItemDef{Value: "hdr", Label: "HDR"},
				),
				radio.SelectedSignal(c.presetRangeSig),
				radio.DirectionOpt(radio.Horizontal),
				radio.GroupPainter(fluent.RadioPainter{Theme: fl}),
				radio.OnChange(func(val string) {
					c.onSelectPresetRange(val)
				}),
			),
		).Gap(12).CrossAlign(primitives.CrossAxisCenter),
		primitives.HBox(
			button.New(
				button.Text("Import Preset JSON"),
				button.VariantOpt(button.Tonal),
				button.PainterOpt(btnPainter),
				button.OnClick(c.onImportPresetJSON),
			),
			button.New(
				button.Text("Reload Folder"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.OnClick(func() {
					c.loadJSONPresetsFromDisk(true)
				}),
			),
			button.New(
				button.Text("Export Selected JSON"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.DisabledFn(func() bool { return len(c.presetNamesSig.Get()) == 0 }),
				button.OnClick(c.onExportPresetJSON),
			),
		).Gap(8).CrossAlign(primitives.CrossAxisCenter),
		primitives.Text(c.presetsDirLabel()).
			FontSize(11).
			Color(fl.Colors.OnSurfaceSecond),
		c.divider(fl),
		presetsListBox,
	)

	quickSignalCard := c.cardBox(fl,
		c.sectionTitle(fl, "Quick HDMI Signal"),
		primitives.Text("Fast toggles for the selected HDMI port. Switch to Advanced Mode for all picture sliders and tabs.").
			FontSize(12).
			Color(fl.Colors.OnSurfaceSecond),
		primitives.HBox(
			primitives.Box(
				checkbox.New(
					checkbox.LabelOpt("HDMI Deep Color (4K / HDR)"),
					checkbox.CheckedSignal(c.deepColorSig),
					checkbox.DisabledFn(c.isWriteLocked),
					checkbox.PainterOpt(cbPainter),
					checkbox.OnToggle(func(_ bool) {
						c.scheduleAutoApply("hdmi", 80*time.Millisecond, c.onApplyHDMISettings)
					}),
				),
			).Width(240),
			primitives.Box(
				checkbox.New(
					checkbox.LabelOpt("HDMI PC Mode (4:4:4)"),
					checkbox.CheckedSignal(c.pcModeSig),
					checkbox.DisabledFn(c.isWriteLocked),
					checkbox.PainterOpt(cbPainter),
					checkbox.OnToggle(func(_ bool) {
						c.scheduleAutoApply("hdmi", 80*time.Millisecond, c.onApplyHDMISettings)
					}),
				),
			).Width(210),
		).Gap(12).CrossAlign(primitives.CrossAxisCenter),
		primitives.HBox(
			primitives.Box(
				checkbox.New(
					checkbox.LabelOpt("Game Optimizer"),
					checkbox.CheckedSignal(c.gameOptimizerSig),
					checkbox.DisabledFn(c.isWriteLocked),
					checkbox.PainterOpt(cbPainter),
					checkbox.OnToggle(func(_ bool) {
						c.scheduleAutoApply("hdmi", 80*time.Millisecond, c.onApplyHDMISettings)
					}),
				),
			).Width(240),
			primitives.Box(
				checkbox.New(
					checkbox.LabelOpt("VRR / G-Sync / ALLM"),
					checkbox.CheckedSignal(c.instantGameRespSig),
					checkbox.DisabledFn(c.isWriteLocked),
					checkbox.PainterOpt(cbPainter),
					checkbox.OnToggle(func(_ bool) {
						c.scheduleAutoApply("hdmi", 80*time.Millisecond, c.onApplyHDMISettings)
					}),
				),
			).Width(210),
		).Gap(12).CrossAlign(primitives.CrossAxisCenter),
		primitives.HBox(
			button.New(
				button.Text("Apply HDMI Settings"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledFn(c.isWriteLocked),
				button.OnClick(c.onApplyHDMISettings),
			),
			button.New(
				button.Text("Switch TV to Port"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.DisabledFn(c.isWriteLocked),
				button.OnClick(c.onSwitchInput),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	)

	diagCard := c.cardBox(fl,
		primitives.HBox(
			primitives.Expanded(
				primitives.VBox(
					c.sectionTitle(fl, "Diagnostics & Debug Logs"),
					primitives.Text("Export TV system info, probed settings, unsupported firmware keys, and redacted protocol logs to a JSON file.").
						FontSize(12).
						Color(fl.Colors.OnSurfaceSecond),
				).Gap(2),
			),
			button.New(
				button.Text("Export Diagnostics JSON"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.OnClick(c.onExportDiagnostics),
			),
		).Gap(12).CrossAlign(primitives.CrossAxisCenter),
	)

	c.rebuildSimplePresets()

	content := primitives.VBox(presetsCard, quickSignalCard, diagCard).
		CrossAlign(primitives.CrossAxisStretch).
		PaddingXY(20, 14).
		Gap(14).
		Background(fl.Colors.Surface)

	return scrollview.New(content, scrollview.PainterOpt(fluent.ScrollbarPainter{Theme: fl}))
}

func (c *Controller) rebuildSimplePresets() {
	c.mu.Lock()
	box := c.simplePresetsBox
	fl := c.uiTheme
	presets := append([]config.InputPreset(nil), c.cfg.Presets...)
	c.mu.Unlock()

	if box == nil || fl == nil {
		return
	}

	btnPainter := fluent.ButtonPainter{Theme: fl}
	box.ClearChildren()

	if len(presets) == 0 {
		empty := primitives.VBox(
			primitives.Text("No presets loaded yet").
				FontSize(13).
				Bold().
				Color(fl.Colors.OnSurface),
			primitives.Text("Click \"Import Preset JSON\" above, drop .json files into your presets folder and click \"Reload Folder\", or switch to Advanced Mode to create and save one.").
				FontSize(12).
				Color(fl.Colors.OnSurfaceSecond),
		).
			Padding(14).
			Gap(4).
			Background(fl.Colors.Surface).
			Rounded(6).
			BorderStyle(1, fl.Colors.StrokeDefault)
		box.AddChild(empty)
		box.SetNeedsRedraw(true)
		c.requestRedraw()
		return
	}

	for i, preset := range presets {
		idx := i
		p := preset
		row := primitives.HBox(
			primitives.Expanded(
				primitives.VBox(
					primitives.Text(p.Name).
						FontSize(13).
						Bold().
						Color(fl.Colors.OnSurface),
					primitives.Text(config.PresetSummary(p)).
						FontSize(11).
						Color(fl.Colors.OnSurfaceSecond),
				).Gap(3),
			),
			button.New(
				button.Text("Edit"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.OnClick(func() {
					c.presetIdxSig.Set(idx)
					c.loadPresetIntoUI(idx, c.presetRangeSig.Get())
					c.setUIMode("advanced")
				}),
			),
			button.New(
				button.Text("Apply"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledFn(c.isWriteLocked),
				button.OnClick(func() {
					c.presetIdxSig.Set(idx)
					c.loadPresetIntoUI(idx, c.presetRangeSig.Get())
					c.onApplyPreset()
				}),
			),
		).
			PaddingXY(14, 12).
			Gap(10).
			CrossAlign(primitives.CrossAxisCenter).
			Background(fl.Colors.Surface).
			Rounded(6).
			BorderStyle(1, fl.Colors.StrokeDefault)
		box.AddChild(row)
	}

	box.SetNeedsRedraw(true)
	c.requestRedraw()
}

func (c *Controller) setUIMode(mode string) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "simple":
		mode = "simple"
	case "advanced":
		mode = "advanced"
	default:
		mode = "wizard"
	}

	c.mu.Lock()
	c.cfg.SimpleMode = mode == "simple"
	host := c.mainContentBox
	wizardView := c.wizardView
	simpleView := c.simpleView
	advancedView := c.advancedView
	c.mu.Unlock()

	c.uiModeSig.Set(mode)
	switch mode {
	case "wizard":
		c.modeSubtitleSig.Set("Profile Wizard · Pick Modes → Advanced Settings → Export JSON")
	case "simple":
		c.modeSubtitleSig.Set("Simple Mode · Quick JSON Presets")
	default:
		c.modeSubtitleSig.Set("Advanced Mode · Full TV Controls & Probe")
	}

	if host != nil {
		host.ClearChildren()
		switch mode {
		case "wizard":
			if wizardView != nil {
				host.AddChild(primitives.Expanded(wizardView))
			}
		case "simple":
			if simpleView != nil {
				c.rebuildSimplePresets()
				host.AddChild(primitives.Expanded(simpleView))
			}
		default:
			if advancedView != nil {
				host.AddChild(primitives.Expanded(advancedView))
			}
		}
		host.SetNeedsRedraw(true)
	}
	c.saveConfig()
	c.requestRedraw()
}

func (c *Controller) onImportPresetJSON() {
	go func() {
		path, ok, err := pickOpenJSONPath("Import Preset JSON")
		if err != nil {
			c.setStatus("Import preset dialog failed: " + err.Error())
			return
		}
		if !ok || path == "" {
			return
		}

		loaded, err := config.LoadPresetJSON(path)
		if err != nil {
			c.setStatus("Failed to import preset JSON: " + err.Error())
			return
		}

		c.mu.Lock()
		lastIdx := -1
		for _, p := range loaded {
			lastIdx = c.cfg.UpsertPreset(p)
		}
		names := presetNames(c.cfg.Presets)
		c.mu.Unlock()

		c.saveConfig()
		c.presetNamesSig.Set(names)
		if lastIdx >= 0 {
			c.presetIdxSig.Set(lastIdx)
			c.presetNameSig.Set(loaded[len(loaded)-1].Name)
		}
		c.rebuildSimplePresets()
		c.syncWidgetsFromSignals()
		c.setStatus(fmt.Sprintf("Imported %d preset(s) from %s.", len(loaded), filepath.Base(path)))
	}()
}

func (c *Controller) onExportPresetJSON() {
	idx := c.presetIdxSig.Get()
	c.mu.Lock()
	if idx < 0 || idx >= len(c.cfg.Presets) {
		c.mu.Unlock()
		c.setStatus("Select a preset before exporting.")
		return
	}
	p := c.cfg.Presets[idx]
	c.mu.Unlock()

	go func() {
		defaultName := config.PresetFileName(p.Name)
		path, ok, err := pickSaveJSONPath("Export Preset JSON", defaultName)
		if err != nil {
			c.setStatus("Export preset dialog failed: " + err.Error())
			return
		}
		if !ok || path == "" {
			return
		}
		if err := config.SavePresetJSON(path, p); err != nil {
			c.setStatus("Failed to export preset JSON: " + err.Error())
			return
		}
		c.setStatus(fmt.Sprintf("Exported preset %q to %s.", p.Name, filepath.Base(path)))
	}()
}

func (c *Controller) onExportDiagnostics() {
	go func() {
		defaultName := fmt.Sprintf("oledcontrol-diagnostics-%s.json", time.Now().Format("20060102-150405"))
		path, ok, err := pickSaveJSONPath("Export TV Debug / Diagnostics Logs (JSON)", defaultName)
		if err != nil {
			c.setStatus("Diagnostics export dialog failed: " + err.Error())
			return
		}
		if !ok || path == "" {
			return
		}

		if c.client.Connected() {
			c.setStatus("Collecting TV diagnostics and debug logs...")
		} else {
			c.setStatus("Collecting local diagnostics and connection logs...")
		}

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		report := c.client.CollectDiagnostics(ctx, c.hostSig.Get())
		if err := webos.SaveDiagnostics(path, report); err != nil {
			c.setStatus("Failed to save diagnostics JSON: " + err.Error())
			return
		}
		logCount := len(report.ProtocolLogs)
		if report.Connected {
			c.setStatus(fmt.Sprintf("Exported TV diagnostics (%d log entries) to %s.", logCount, filepath.Base(path)))
		} else {
			c.setStatus(fmt.Sprintf("Exported offline diagnostics (%d log entries) to %s.", logCount, filepath.Base(path)))
		}
	}()
}
