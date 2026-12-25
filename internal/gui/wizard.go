package gui

import (
	"context"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"time"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/fluent"
	"github.com/gogpu/ui/widget"

	"github.com/nwgat/oledcontrol/internal/config"
	"github.com/nwgat/oledcontrol/internal/profile"
	"github.com/nwgat/oledcontrol/internal/webos"
)

func (c *Controller) buildWizardView(fl *fluent.Theme) widget.Widget {
	btnPainter := fluent.ButtonPainter{Theme: fl}

	step1 := c.buildWizardStep1(fl)
	step2 := c.buildWizardStep2(fl)
	step3 := c.buildWizardStep3(fl)

	stepBar := primitives.HBox(
		button.New(
			button.Text("1. Picture Modes"),
			button.VariantOpt(button.Tonal),
			button.PainterOpt(btnPainter),
			button.OnClick(func() { c.setWizardStep(1) }),
		),
		primitives.Text("→").FontSize(13).Color(fl.Colors.OnSurfaceSecond),
		button.New(
			button.Text("2. Advanced Settings"),
			button.VariantOpt(button.Tonal),
			button.PainterOpt(btnPainter),
			button.OnClick(func() { c.setWizardStep(2) }),
		),
		primitives.Text("→").FontSize(13).Color(fl.Colors.OnSurfaceSecond),
		button.New(
			button.Text("3. Save & Export JSON"),
			button.VariantOpt(button.Tonal),
			button.PainterOpt(btnPainter),
			button.OnClick(func() { c.setWizardStep(3) }),
		),
		primitives.Expanded(primitives.HBox()),
		primitives.Text("").
			ContentSignal(c.wizardStepLabelSig).
			FontSize(12).
			Bold().
			Color(fl.Colors.Accent),
	).
		PaddingXY(20, 10).
		Gap(8).
		CrossAlign(primitives.CrossAxisCenter).
		Background(fl.Colors.SurfaceSecondary).
		BorderStyle(1, fl.Colors.StrokeDefault)

	host := primitives.VBox(
		primitives.Expanded(step1),
	).CrossAlign(primitives.CrossAxisStretch).Background(fl.Colors.Surface)

	c.mu.Lock()
	c.wizardHost = host
	c.wizardStepViews = [3]widget.Widget{step1, step2, step3}
	c.mu.Unlock()

	return primitives.VBox(
		stepBar,
		primitives.Expanded(host),
	).CrossAlign(primitives.CrossAxisStretch).Background(fl.Colors.Surface)
}

func (c *Controller) setWizardStep(step int) {
	if step < 1 {
		step = 1
	}
	if step > 3 {
		step = 3
	}

	c.wizardStepSig.Set(step)
	switch step {
	case 1:
		c.wizardStepLabelSig.Set("Step 1 of 3 · Pick Modes")
	case 2:
		c.wizardStepLabelSig.Set("Step 2 of 3 · Advanced Settings")
	case 3:
		c.wizardStepLabelSig.Set("Step 3 of 3 · Save & Export")
	}

	c.mu.Lock()
	host := c.wizardHost
	view := c.wizardStepViews[step-1]
	c.mu.Unlock()

	if host != nil && view != nil {
		host.ClearChildren()
		host.AddChild(primitives.Expanded(view))
		host.SetNeedsRedraw(true)
	}
	c.requestRedraw()
}

func (c *Controller) buildWizardStep1(fl *fluent.Theme) widget.Widget {
	btnPainter := fluent.ButtonPainter{Theme: fl}

	var sdrModes, hdrModes, dvModes []presetTargetMode
	for _, m := range presetTargetModes {
		lower := strings.ToLower(m.Value)
		switch {
		case strings.HasPrefix(lower, "dolby"):
			dvModes = append(dvModes, m)
		case strings.HasPrefix(lower, "hdr"):
			hdrModes = append(hdrModes, m)
		default:
			sdrModes = append(sdrModes, m)
		}
	}

	sdrCard := c.cardBox(fl,
		c.sectionTitle(fl, "SDR Picture Modes"),
		c.buildModeCheckboxGrid(fl, sdrModes),
	)
	hdrCard := c.cardBox(fl,
		c.sectionTitle(fl, "HDR10 Picture Modes"),
		c.buildModeCheckboxGrid(fl, hdrModes),
	)
	dvCard := c.cardBox(fl,
		c.sectionTitle(fl, "Dolby Vision Picture Modes"),
		c.buildModeCheckboxGrid(fl, dvModes),
	)

	headerCard := c.cardBox(fl,
		primitives.HBox(
			primitives.Expanded(
				primitives.VBox(
					c.sectionTitle(fl, "Step 1: Choose Picture Modes"),
					primitives.Text("Pick the picture modes you want your settings applied to, then continue to adjust advanced picture settings.").
						FontSize(12).
						Color(fl.Colors.OnSurfaceSecond),
				).Gap(2),
			),
			primitives.TextFn(func() string {
				count := len(c.selectedTargetModes())
				if count == 0 {
					return "0 selected (current mode only)"
				}
				return fmt.Sprintf("%d mode(s) selected", count)
			}).FontSize(12).Bold().Color(fl.Colors.Accent),
		).Gap(12).CrossAlign(primitives.CrossAxisCenter),
		primitives.HBox(
			button.New(
				button.Text("Select All"),
				button.VariantOpt(button.Tonal),
				button.PainterOpt(btnPainter),
				button.OnClick(func() { c.selectWizardModes("all") }),
			),
			button.New(
				button.Text("SDR Only"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.OnClick(func() { c.selectWizardModes("sdr") }),
			),
			button.New(
				button.Text("HDR & DV"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.OnClick(func() { c.selectWizardModes("hdr") }),
			),
			button.New(
				button.Text("Clear"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.OnClick(c.onClearTargetModes),
			),
		).Gap(8).CrossAlign(primitives.CrossAxisCenter),
	)

	navRow := primitives.HBox(
		primitives.Expanded(primitives.HBox()),
		button.New(
			button.Text("Next: Advanced Settings →"),
			button.VariantOpt(button.Filled),
			button.PainterOpt(btnPainter),
			button.OnClick(func() { c.setWizardStep(2) }),
		),
	).Gap(10).CrossAlign(primitives.CrossAxisCenter)

	content := primitives.VBox(headerCard, sdrCard, hdrCard, dvCard, navRow).
		CrossAlign(primitives.CrossAxisStretch).
		PaddingXY(20, 14).
		Gap(14).
		Background(fl.Colors.Surface)

	return scrollview.New(content, scrollview.PainterOpt(fluent.ScrollbarPainter{Theme: fl}))
}

func (c *Controller) buildModeCheckboxGrid(fl *fluent.Theme, modes []presetTargetMode) widget.Widget {
	cbPainter := fluent.CheckboxPainter{Theme: fl}
	rows := make([]widget.Widget, 0, (len(modes)+2)/3)
	for i := 0; i < len(modes); i += 3 {
		var cells []widget.Widget
		for j := i; j < i+3 && j < len(modes); j++ {
			m := modes[j]
			sig := c.presetModeSigs[m.Value]
			cells = append(cells,
				primitives.Box(
					checkbox.New(
						checkbox.LabelOpt(m.Label),
						checkbox.CheckedSignal(sig),
						checkbox.PainterOpt(cbPainter),
					),
				).Width(200),
			)
		}
		rows = append(rows, primitives.HBox(cells...).Gap(8).CrossAlign(primitives.CrossAxisCenter))
	}
	return primitives.VBox(rows...).Gap(6)
}

func (c *Controller) selectWizardModes(group string) {
	for _, m := range presetTargetModes {
		sig, ok := c.presetModeSigs[m.Value]
		if !ok {
			continue
		}
		lower := strings.ToLower(m.Value)
		isHDR := strings.HasPrefix(lower, "hdr") || strings.HasPrefix(lower, "dolby")
		switch group {
		case "all":
			sig.Set(true)
		case "sdr":
			sig.Set(!isHDR)
		case "hdr":
			sig.Set(isHDR)
		default:
			sig.Set(false)
		}
	}
	c.requestRedraw()
}

func (c *Controller) buildWizardStep2(fl *fluent.Theme) widget.Widget {
	btnPainter := fluent.ButtonPainter{Theme: fl}
	cbPainter := fluent.CheckboxPainter{Theme: fl}

	banner := c.cardBox(fl,
		primitives.HBox(
			primitives.Expanded(
				primitives.VBox(
					c.sectionTitle(fl, "Step 2: Configure Advanced Picture Settings"),
					primitives.TextFn(func() string {
						return "Applying to: " + c.selectedTargetModeSummary()
					}).FontSize(12).Color(fl.Colors.OnSurfaceSecond),
				).Gap(2),
			),
			button.New(
				button.Text("Import JSON"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.OnClick(c.onImportProfile),
			),
		).Gap(12).CrossAlign(primitives.CrossAxisCenter),
	)

	brightnessCard := c.cardBox(fl,
		c.sectionTitle(fl, "Brightness"),
		c.wizardSliderRow(fl, "OLED Pixel Brightness", c.pic.backlight, 0, 100),
		c.wizardSliderRow(fl, "Adjust Contrast", c.pic.contrast, 0, 100),
		c.wizardSliderRow(fl, "Screen Brightness (Black Level)", c.pic.brightness, 0, 100),
		c.wizardDropdownRow(fl, "Auto Dynamic Contrast", webos.OffLowMedHighOptions, c.pic.dynamicContrast),
		c.wizardDropdownRow(fl, "HDR Dynamic Tone Mapping", webos.HDRToneMappingOptions, c.pic.hdrToneMapping),
		c.wizardDropdownRow(fl, "Peak Brightness", webos.OffLowMedHighOptions, c.pic.peakBrightness),
		c.wizardDropdownRow(fl, "Gamma (Adjust Brightness)", webos.GammaOptions, c.pic.gamma),
		c.wizardDropdownRow(fl, "Video Range / Black Level", webos.BlackLevelOptions, c.pic.blackLevel),
		c.wizardDropdownRow(fl, "Energy Saving", webos.EnergySavingOptions, c.pic.energySaving),
		checkbox.New(
			checkbox.LabelOpt("Motion Eye Care"),
			checkbox.CheckedSignal(c.pic.motionEyeCare),
			checkbox.PainterOpt(cbPainter),
		),
	)

	colorCard := c.cardBox(fl,
		c.sectionTitle(fl, "Color & White Balance"),
		c.wizardSliderRow(fl, "Color Depth", c.pic.color, 0, 100),
		c.wizardSliderRow(fl, "Tint (Red -50 / Green +50)", c.pic.tint, -50, 50),
		c.wizardDropdownRow(fl, "Color Gamut", webos.ColorGamutOptions, c.pic.colorGamut),
		c.wizardDropdownRow(fl, "Dynamic Color", webos.OffLowMedHighOptions, c.pic.dynamicColor),
		c.wizardSliderRow(fl, "Color Temp (Warm -50 / Cool +50)", c.pic.colorTemp, -50, 50),
		c.wizardDropdownRow(fl, "White Balance Preset", webos.WhiteBalancePresetOptions, c.pic.wbPreset),
		checkbox.New(
			checkbox.LabelOpt("Reduce Blue Light (Eye Comfort Mode)"),
			checkbox.CheckedSignal(c.pic.eyeComfortMode),
			checkbox.PainterOpt(cbPainter),
		),
	)

	clarityCard := c.cardBox(fl,
		c.sectionTitle(fl, "Clarity & TruMotion"),
		c.wizardSliderRow(fl, "Adjust Sharpness", c.pic.sharpness, 0, 50),
		c.wizardDropdownRow(fl, "Super Resolution", webos.OffLowMedHighOptions, c.pic.superResolution),
		c.wizardDropdownRow(fl, "Noise Reduction", webos.NoiseReductionOptions, c.pic.noiseReduction),
		c.wizardDropdownRow(fl, "MPEG Noise Reduction", webos.NoiseReductionOptions, c.pic.mpegNoiseRed),
		c.wizardDropdownRow(fl, "Smooth Gradation", webos.OffLowMedHighOptions, c.pic.smoothGradation),
		checkbox.New(
			checkbox.LabelOpt("Cinema Screen (Real Cinema)"),
			checkbox.CheckedSignal(c.pic.realCinema),
			checkbox.PainterOpt(cbPainter),
		),
		c.wizardDropdownRow(fl, "TruMotion", webos.TruMotionModeOptions, c.pic.truMotionMode),
		c.wizardSliderRow(fl, "TruMotion De-Judder", c.pic.truMotionJudder, 0, 10),
		c.wizardSliderRow(fl, "TruMotion De-Blur", c.pic.truMotionBlur, 0, 10),
		c.wizardDropdownRow(fl, "OLED Motion Pro (BFI)", webos.OffLowMedHighOptions, c.pic.motionProOLED),
		checkbox.New(
			checkbox.LabelOpt("Dolby Vision Precision Detail"),
			checkbox.CheckedSignal(c.pic.dolbyPrecision),
			checkbox.PainterOpt(cbPainter),
		),
	)

	aspectAICard := c.cardBox(fl,
		c.sectionTitle(fl, "Aspect Ratio & AI Picture"),
		c.wizardDropdownRow(fl, "Aspect Ratio", webos.AspectRatioOptions, c.pic.aspectRatio),
		c.wizardDropdownRow(fl, "Just Scan", webos.JustScanOptions, c.pic.justScan),
		checkbox.New(
			checkbox.LabelOpt("AI Picture Pro"),
			checkbox.CheckedSignal(c.pic.aiPicture),
			checkbox.PainterOpt(cbPainter),
		),
		checkbox.New(
			checkbox.LabelOpt("AI Brightness Settings"),
			checkbox.CheckedSignal(c.pic.aiBrightness),
			checkbox.PainterOpt(cbPainter),
		),
		checkbox.New(
			checkbox.LabelOpt("AI Genre Selection"),
			checkbox.CheckedSignal(c.pic.aiGenre),
			checkbox.PainterOpt(cbPainter),
		),
	)

	navRow := primitives.HBox(
		button.New(
			button.Text("← Back: Picture Modes"),
			button.VariantOpt(button.Outlined),
			button.PainterOpt(btnPainter),
			button.OnClick(func() { c.setWizardStep(1) }),
		),
		primitives.Expanded(primitives.HBox()),
		button.New(
			button.Text("Next: Save & Export JSON →"),
			button.VariantOpt(button.Filled),
			button.PainterOpt(btnPainter),
			button.OnClick(func() { c.setWizardStep(3) }),
		),
	).Gap(10).CrossAlign(primitives.CrossAxisCenter)

	content := primitives.VBox(banner, brightnessCard, colorCard, clarityCard, aspectAICard, navRow).
		CrossAlign(primitives.CrossAxisStretch).
		PaddingXY(20, 14).
		Gap(14).
		Background(fl.Colors.Surface)

	return scrollview.New(content, scrollview.PainterOpt(fluent.ScrollbarPainter{Theme: fl}))
}

func (c *Controller) buildWizardStep3(fl *fluent.Theme) widget.Widget {
	btnPainter := fluent.ButtonPainter{Theme: fl}
	tfPainter := fluent.TextFieldPainter{Theme: fl}

	nameCard := c.cardBox(fl,
		c.sectionTitle(fl, "Step 3: Save & Export JSON Profile"),
		primitives.Text("Give your profile a name, then export it as a JSON file, save it as a Quick Preset, or apply it directly to your TV.").
			FontSize(12).
			Color(fl.Colors.OnSurfaceSecond),
		primitives.HBox(
			primitives.Box(
				primitives.Text("Profile Name").FontSize(13).Bold().Color(fl.Colors.OnSurface),
			).Width(120),
			primitives.Box(
				c.registerTextField(
					textfield.New(
						textfield.Placeholder("e.g. Gaming HDR, Movie Night, PC Work"),
						textfield.ValueSignal(c.presetNameSig),
						textfield.PainterOpt(tfPainter),
					),
					c.presetNameSig,
				),
			).Width(320),
		).Gap(12).CrossAlign(primitives.CrossAxisCenter),
	)

	summaryCard := c.cardBox(fl,
		c.sectionTitle(fl, "Profile Summary"),
		primitives.VBox(
			primitives.Text("Target Picture Modes").FontSize(12).Bold().Color(fl.Colors.OnSurface),
			primitives.TextFn(func() string {
				return c.selectedTargetModeSummary()
			}).FontSize(12).Color(fl.Colors.OnSurfaceSecond),
		).Gap(2),
		c.divider(fl),
		primitives.VBox(
			primitives.Text("Brightness").FontSize(12).Bold().Color(fl.Colors.OnSurface),
			primitives.TextFn(func() string {
				ps := c.pic.snapshot()
				return fmt.Sprintf("OLED Pixel Brightness: %d  ·  Contrast: %d  ·  Black Level: %d  ·  DTM: %s  ·  Peak: %s  ·  Gamma: %s  ·  Range: %s  ·  Energy Saving: %s  ·  Motion Eye Care: %v",
					ps.Backlight, ps.Contrast, ps.Brightness, ps.HDRDynamicToneMapping, ps.PeakBrightness, ps.Gamma, ps.BlackLevel, ps.EnergySaving, ps.MotionEyeCare)
			}).FontSize(12).Color(fl.Colors.OnSurfaceSecond),
		).Gap(2),
		primitives.VBox(
			primitives.Text("Color & White Balance").FontSize(12).Bold().Color(fl.Colors.OnSurface),
			primitives.TextFn(func() string {
				ps := c.pic.snapshot()
				return fmt.Sprintf("Color Depth: %d  ·  Tint: %d  ·  Gamut: %s  ·  Dynamic Color: %s  ·  Color Temp: %d  ·  WB: %s  ·  Eye Comfort: %v",
					ps.Color, ps.Tint, ps.ColorGamut, ps.DynamicColor, ps.ColorTemperature, ps.WhiteBalanceColorTemperature, ps.EyeComfortMode)
			}).FontSize(12).Color(fl.Colors.OnSurfaceSecond),
		).Gap(2),
		primitives.VBox(
			primitives.Text("Clarity, Motion & AI").FontSize(12).Bold().Color(fl.Colors.OnSurface),
			primitives.TextFn(func() string {
				ps := c.pic.snapshot()
				return fmt.Sprintf("Sharpness: %d  ·  Super Res: %s  ·  NR: %s  ·  MPEG NR: %s  ·  Smooth Grad: %s  ·  Real Cinema: %v  ·  TruMotion: %s (J:%d B:%d)  ·  OLED Motion Pro: %s  ·  DV Precision: %v  ·  Aspect: %s  ·  Just Scan: %s  ·  AI: Picture=%v Brightness=%v Genre=%v",
					ps.Sharpness, ps.SuperResolution, ps.NoiseReduction, ps.MPEGNoiseReduction, ps.SmoothGradation, ps.RealCinema, ps.TruMotionMode, ps.TruMotionJudder, ps.TruMotionBlur, ps.MotionProOLED, ps.DolbyPrecisionDetail, ps.AspectRatio, ps.JustScan, ps.AIPicture, ps.AIBrightness, ps.AIGenre)
			}).FontSize(12).Color(fl.Colors.OnSurfaceSecond),
		).Gap(2),
	)

	actionsCard := c.cardBox(fl,
		c.sectionTitle(fl, "Export & Apply"),
		primitives.HBox(
			button.New(
				button.Text("Export JSON Profile"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.OnClick(c.onExportWizardProfile),
			),
			button.New(
				button.Text("Save as Preset"),
				button.VariantOpt(button.Tonal),
				button.PainterOpt(btnPainter),
				button.OnClick(c.onSaveWizardPreset),
			),
			button.New(
				button.Text("Apply to TV"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.DisabledFn(c.isWriteLocked),
				button.OnClick(c.onApplyWizardToTV),
			),
			button.New(
				button.Text("Start Over"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.OnClick(func() { c.setWizardStep(1) }),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	)

	navRow := primitives.HBox(
		button.New(
			button.Text("← Back: Advanced Settings"),
			button.VariantOpt(button.Outlined),
			button.PainterOpt(btnPainter),
			button.OnClick(func() { c.setWizardStep(2) }),
		),
		primitives.Expanded(primitives.HBox()),
	).Gap(10).CrossAlign(primitives.CrossAxisCenter)

	content := primitives.VBox(nameCard, summaryCard, actionsCard, navRow).
		CrossAlign(primitives.CrossAxisStretch).
		PaddingXY(20, 14).
		Gap(14).
		Background(fl.Colors.Surface)

	return scrollview.New(content, scrollview.PainterOpt(fluent.ScrollbarPainter{Theme: fl}))
}

func (c *Controller) wizardSliderRow(fl *fluent.Theme, label string, sig state.Signal[float32], minVal, maxVal float32) widget.Widget {
	return primitives.HBox(
		primitives.Box(
			primitives.Text(label).FontSize(13).Color(fl.Colors.OnSurface),
		).Width(230),
		primitives.Box(
			slider.New(
				slider.Min(minVal),
				slider.Max(maxVal),
				slider.Step(1),
				slider.ValueSignal(sig),
				slider.PainterOpt(fluent.SliderPainter{Theme: fl}),
			),
		).Width(300),
		primitives.Box(
			primitives.TextFn(func() string {
				return fmt.Sprintf("%d", int(math.Round(float64(sig.Get()))))
			}).FontSize(13).Bold().Color(fl.Colors.OnSurface),
		).Width(44),
	).Gap(12).CrossAlign(primitives.CrossAxisCenter)
}

func (c *Controller) wizardDropdownRow(fl *fluent.Theme, label string, opts []webos.EnumOption, sig state.Signal[int]) widget.Widget {
	return primitives.HBox(
		primitives.Box(
			primitives.Text(label).FontSize(13).Color(fl.Colors.OnSurface),
		).Width(230),
		c.wizardEnumDropdown(fl, opts, sig, 270),
	).Gap(12).CrossAlign(primitives.CrossAxisCenter)
}

func (c *Controller) wizardEnumDropdown(fl *fluent.Theme, opts []webos.EnumOption, sig state.Signal[int], width float32) widget.Widget {
	labels := make([]string, len(opts))
	for i, o := range opts {
		labels[i] = o.Label
	}
	return primitives.Box(
		c.registerDropdown(
			dropdown.New(
				dropdown.Items(labels...),
				dropdown.SelectedSignal(sig),
				dropdown.PainterOpt(fluent.DropdownPainter{Theme: fl}),
			),
			sig,
		),
	).Width(width)
}

func (c *Controller) selectedTargetModeSummary() string {
	var labels []string
	for _, m := range presetTargetModes {
		if sig, ok := c.presetModeSigs[m.Value]; ok && sig.Get() {
			labels = append(labels, m.Label)
		}
	}
	if len(labels) == 0 {
		return "Current TV picture mode only (no specific modes selected)"
	}
	return strings.Join(labels, ", ")
}

func (c *Controller) onExportWizardProfile() {
	name := strings.TrimSpace(c.presetNameSig.Get())
	defaultName := "oledcontrol-profile.json"
	if name != "" {
		defaultName = config.PresetFileName(name)
	}
	targetModes := c.selectedTargetModes()

	go func() {
		path, ok, err := pickSaveProfilePath(defaultName)
		if err != nil {
			c.setStatus("Export dialog failed: " + err.Error())
			return
		}
		if !ok || path == "" {
			return
		}

		p := c.buildCurrentProfile(name, targetModes)
		if err := profile.Save(path, p); err != nil {
			c.setStatus("Failed to export JSON profile: " + err.Error())
			return
		}
		if len(targetModes) > 0 {
			c.setStatus(fmt.Sprintf("Exported JSON profile (%d picture mode(s)) to %s.", len(targetModes), filepath.Base(path)))
		} else {
			c.setStatus(fmt.Sprintf("Exported JSON profile to %s.", filepath.Base(path)))
		}
	}()
}

func (c *Controller) onSaveWizardPreset() {
	name := strings.TrimSpace(c.presetNameSig.Get())
	if name == "" {
		c.setStatus("Enter a profile name before saving as a preset.")
		return
	}
	p := c.currentInputPreset(name)
	pic := c.pic.snapshot()
	targetModes := c.selectedTargetModes()
	if len(targetModes) > 0 {
		for _, m := range targetModes {
			lower := strings.ToLower(m)
			if strings.HasPrefix(lower, "hdr") || strings.HasPrefix(lower, "dolby") {
				p.SetPictureForRange("hdr", pic)
			} else {
				p.SetPictureForRange("sdr", pic)
			}
		}
	}

	c.mu.Lock()
	idx := c.cfg.UpsertPreset(p)
	names := presetNames(c.cfg.Presets)
	c.mu.Unlock()

	if idx < 0 {
		return
	}
	c.saveConfig()
	c.presetNamesSig.Set(names)
	c.presetIdxSig.Set(idx)
	c.rebuildSimplePresets()
	c.syncWidgetsFromSignals()
	c.setStatus(fmt.Sprintf("Saved profile %q to Quick Presets.", p.Name))
}

func (c *Controller) onApplyWizardToTV() {
	if c.isWriteLocked() {
		return
	}
	port := c.selectedPort()
	targetModes := c.selectedTargetModes()
	pic := c.pic.snapshot()

	if len(targetModes) == 0 {
		c.setStatus("Applying advanced picture settings to current TV picture mode...")
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if err := c.client.SetAllPictureSettings(ctx, pic); err != nil {
				c.setStatus("Failed to apply picture settings: " + err.Error())
				return
			}
			c.setStatus("Applied picture settings to current TV mode.")
			c.probeAllFromTV()
		}()
		return
	}

	c.setStatus(fmt.Sprintf("Applying picture settings to %d mode(s) on HDMI %d...", len(targetModes), port))
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		tvInputs := []string{fmt.Sprintf("hdmi%d", port)}
		if c.pcModeSig.Get() {
			tvInputs = append(tvInputs, fmt.Sprintf("hdmi%d_pc", port))
		}
		for _, mode := range targetModes {
			for _, tvIn := range tvInputs {
				if err := c.client.SetPictureSettingsForMode(ctx, mode, tvIn, pic); err != nil {
					c.setStatus(fmt.Sprintf("Failed applying settings to %s (%s): %v", mode, tvIn, err))
					return
				}
			}
		}
		if err := c.client.SetAspectAndAISettings(ctx, pic); err != nil {
			c.setStatus("Applied picture settings, but failed Aspect/AI: " + err.Error())
			return
		}
		c.setStatus(fmt.Sprintf("Applied picture settings to %d mode(s) on HDMI %d.", len(targetModes), port))
		c.probeAllFromTV()
	}()
}

func (c *Controller) buildCurrentProfile(name string, targetModes []string) profile.Profile {
	port := c.selectedPort()
	id := fmt.Sprintf("HDMI_%d", port)
	idx := c.iconIdxSig.Get()
	iconID := ""
	if idx >= 0 && idx < len(webos.InputIconPresets) {
		iconID = webos.InputIconPresets[idx].ID
	}

	c.mu.Lock()
	inputsCopy := make(map[string]webos.ExternalInput, len(c.inputsByID)+1)
	for k, v := range c.inputsByID {
		inputsCopy[k] = v
	}
	curExt := inputsCopy[id]
	curExt.ID = id
	curExt.Port = port
	if lbl := strings.TrimSpace(c.labelSig.Get()); lbl != "" {
		curExt.Label = lbl
	}
	if iconID != "" {
		curExt.Icon = iconID + ".png"
	}
	inputsCopy[id] = curExt

	hdmiCopy := make(map[int]webos.HDMIInputSettings, len(c.hdmiSettings)+1)
	for k, v := range c.hdmiSettings {
		hdmiCopy[k] = v
	}
	hdmiCopy[port] = webos.HDMIInputSettings{
		Port:                port,
		UHDDeepColor:        c.deepColorSig.Get(),
		HDMIPCMode:          c.pcModeSig.Get(),
		GameOptimizer:       c.gameOptimizerSig.Get(),
		InstantGameResponse: c.instantGameRespSig.Get(),
		FreeSyncOLED:        c.freeSyncSig.Get(),
	}
	c.mu.Unlock()

	p := profile.New(c.hostSig.Get(), port, inputsCopy, hdmiCopy, c.pic.snapshot())
	p.Name = strings.TrimSpace(name)
	if len(targetModes) > 0 {
		p.TargetModes = append([]string(nil), targetModes...)
	}
	return p
}
