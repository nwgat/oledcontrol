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
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/fluent"
	"github.com/gogpu/ui/widget"

	"github.com/nwgat/oledcontrol/internal/profile"
	"github.com/nwgat/oledcontrol/internal/webos"
)

// pictureSignals holds reactive signals for all LG OLED C2 picture settings.
type pictureSignals struct {
	// Picture Mode
	pictureModeIdx  state.Signal[int]
	currentModeText state.Signal[string]

	// Brightness
	backlight       state.Signal[float32]
	contrast        state.Signal[float32]
	brightness      state.Signal[float32]
	dynamicContrast state.Signal[int]
	hdrToneMapping  state.Signal[int]
	peakBrightness  state.Signal[int]
	gamma           state.Signal[int]
	blackLevel      state.Signal[int]
	motionEyeCare   state.Signal[bool]
	energySaving    state.Signal[int]

	// Color
	color          state.Signal[float32]
	tint           state.Signal[float32]
	colorGamut     state.Signal[int]
	dynamicColor   state.Signal[int]
	colorTemp      state.Signal[float32]
	wbPreset       state.Signal[int]
	eyeComfortMode state.Signal[bool]

	// Clarity & Motion
	sharpness       state.Signal[float32]
	superResolution state.Signal[int]
	noiseReduction  state.Signal[int]
	mpegNoiseRed    state.Signal[int]
	smoothGradation state.Signal[int]
	realCinema      state.Signal[bool]
	truMotionMode   state.Signal[int]
	truMotionJudder state.Signal[float32]
	truMotionBlur   state.Signal[float32]
	motionProOLED   state.Signal[int]
	dolbyPrecision  state.Signal[bool]

	// Aspect Ratio & AI Picture
	aspectRatio  state.Signal[int]
	justScan     state.Signal[int]
	aiPicture    state.Signal[bool]
	aiBrightness state.Signal[bool]
	aiGenre      state.Signal[bool]
}

func newPictureSignals(ps webos.PictureSettings) pictureSignals {
	return pictureSignals{
		pictureModeIdx:  state.NewSignal(optionIndex(webos.PictureModeOptions, ps.PictureMode)),
		currentModeText: state.NewSignal("Current on TV: —"),
		backlight:       state.NewSignal(float32(ps.Backlight)),
		contrast:        state.NewSignal(float32(ps.Contrast)),
		brightness:      state.NewSignal(float32(ps.Brightness)),
		dynamicContrast: state.NewSignal(optionIndex(webos.OffLowMedHighOptions, ps.DynamicContrast)),
		hdrToneMapping:  state.NewSignal(optionIndex(webos.HDRToneMappingOptions, ps.HDRDynamicToneMapping)),
		peakBrightness:  state.NewSignal(optionIndex(webos.OffLowMedHighOptions, ps.PeakBrightness)),
		gamma:           state.NewSignal(optionIndex(webos.GammaOptions, ps.Gamma)),
		blackLevel:      state.NewSignal(optionIndex(webos.BlackLevelOptions, ps.BlackLevel)),
		motionEyeCare:   state.NewSignal(ps.MotionEyeCare),
		energySaving:    state.NewSignal(optionIndex(webos.EnergySavingOptions, ps.EnergySaving)),
		color:           state.NewSignal(float32(ps.Color)),
		tint:            state.NewSignal(float32(ps.Tint)),
		colorGamut:      state.NewSignal(optionIndex(webos.ColorGamutOptions, ps.ColorGamut)),
		dynamicColor:    state.NewSignal(optionIndex(webos.OffLowMedHighOptions, ps.DynamicColor)),
		colorTemp:       state.NewSignal(float32(ps.ColorTemperature)),
		wbPreset:        state.NewSignal(optionIndex(webos.WhiteBalancePresetOptions, ps.WhiteBalanceColorTemperature)),
		eyeComfortMode:  state.NewSignal(ps.EyeComfortMode),
		sharpness:       state.NewSignal(float32(ps.Sharpness)),
		superResolution: state.NewSignal(optionIndex(webos.OffLowMedHighOptions, ps.SuperResolution)),
		noiseReduction:  state.NewSignal(optionIndex(webos.NoiseReductionOptions, ps.NoiseReduction)),
		mpegNoiseRed:    state.NewSignal(optionIndex(webos.NoiseReductionOptions, ps.MPEGNoiseReduction)),
		smoothGradation: state.NewSignal(optionIndex(webos.OffLowMedHighOptions, ps.SmoothGradation)),
		realCinema:      state.NewSignal(ps.RealCinema),
		truMotionMode:   state.NewSignal(optionIndex(webos.TruMotionModeOptions, ps.TruMotionMode)),
		truMotionJudder: state.NewSignal(float32(ps.TruMotionJudder)),
		truMotionBlur:   state.NewSignal(float32(ps.TruMotionBlur)),
		motionProOLED:   state.NewSignal(optionIndex(webos.OffLowMedHighOptions, ps.MotionProOLED)),
		dolbyPrecision:  state.NewSignal(ps.DolbyPrecisionDetail),
		aspectRatio:     state.NewSignal(optionIndex(webos.AspectRatioOptions, ps.AspectRatio)),
		justScan:        state.NewSignal(optionIndex(webos.JustScanOptions, ps.JustScan)),
		aiPicture:       state.NewSignal(ps.AIPicture),
		aiBrightness:    state.NewSignal(ps.AIBrightness),
		aiGenre:         state.NewSignal(ps.AIGenre),
	}
}

func (p *pictureSignals) applyFrom(ps webos.PictureSettings) {
	p.pictureModeIdx.Set(optionIndex(webos.PictureModeOptions, ps.PictureMode))
	p.currentModeText.Set(formatPictureModeStatus(ps.PictureMode))
	p.backlight.Set(float32(ps.Backlight))
	p.contrast.Set(float32(ps.Contrast))
	p.brightness.Set(float32(ps.Brightness))
	p.dynamicContrast.Set(optionIndex(webos.OffLowMedHighOptions, ps.DynamicContrast))
	p.hdrToneMapping.Set(optionIndex(webos.HDRToneMappingOptions, ps.HDRDynamicToneMapping))
	p.peakBrightness.Set(optionIndex(webos.OffLowMedHighOptions, ps.PeakBrightness))
	p.gamma.Set(optionIndex(webos.GammaOptions, ps.Gamma))
	p.blackLevel.Set(optionIndex(webos.BlackLevelOptions, ps.BlackLevel))
	p.motionEyeCare.Set(ps.MotionEyeCare)
	p.energySaving.Set(optionIndex(webos.EnergySavingOptions, ps.EnergySaving))

	p.color.Set(float32(ps.Color))
	p.tint.Set(float32(ps.Tint))
	p.colorGamut.Set(optionIndex(webos.ColorGamutOptions, ps.ColorGamut))
	p.dynamicColor.Set(optionIndex(webos.OffLowMedHighOptions, ps.DynamicColor))
	p.colorTemp.Set(float32(ps.ColorTemperature))
	p.wbPreset.Set(optionIndex(webos.WhiteBalancePresetOptions, ps.WhiteBalanceColorTemperature))
	p.eyeComfortMode.Set(ps.EyeComfortMode)

	p.sharpness.Set(float32(ps.Sharpness))
	p.superResolution.Set(optionIndex(webos.OffLowMedHighOptions, ps.SuperResolution))
	p.noiseReduction.Set(optionIndex(webos.NoiseReductionOptions, ps.NoiseReduction))
	p.mpegNoiseRed.Set(optionIndex(webos.NoiseReductionOptions, ps.MPEGNoiseReduction))
	p.smoothGradation.Set(optionIndex(webos.OffLowMedHighOptions, ps.SmoothGradation))
	p.realCinema.Set(ps.RealCinema)
	p.truMotionMode.Set(optionIndex(webos.TruMotionModeOptions, ps.TruMotionMode))
	p.truMotionJudder.Set(float32(ps.TruMotionJudder))
	p.truMotionBlur.Set(float32(ps.TruMotionBlur))
	p.motionProOLED.Set(optionIndex(webos.OffLowMedHighOptions, ps.MotionProOLED))
	p.dolbyPrecision.Set(ps.DolbyPrecisionDetail)

	p.aspectRatio.Set(optionIndex(webos.AspectRatioOptions, ps.AspectRatio))
	p.justScan.Set(optionIndex(webos.JustScanOptions, ps.JustScan))
	p.aiPicture.Set(ps.AIPicture)
	p.aiBrightness.Set(ps.AIBrightness)
	p.aiGenre.Set(ps.AIGenre)
}

func (p *pictureSignals) snapshot() webos.PictureSettings {
	return webos.PictureSettings{
		PictureMode:                  optionValue(webos.PictureModeOptions, p.pictureModeIdx.Get()),
		Backlight:                    int(math.Round(float64(p.backlight.Get()))),
		Contrast:                     int(math.Round(float64(p.contrast.Get()))),
		Brightness:                   int(math.Round(float64(p.brightness.Get()))),
		DynamicContrast:              optionValue(webos.OffLowMedHighOptions, p.dynamicContrast.Get()),
		HDRDynamicToneMapping:        optionValue(webos.HDRToneMappingOptions, p.hdrToneMapping.Get()),
		PeakBrightness:               optionValue(webos.OffLowMedHighOptions, p.peakBrightness.Get()),
		Gamma:                        optionValue(webos.GammaOptions, p.gamma.Get()),
		BlackLevel:                   optionValue(webos.BlackLevelOptions, p.blackLevel.Get()),
		MotionEyeCare:                p.motionEyeCare.Get(),
		EnergySaving:                 optionValue(webos.EnergySavingOptions, p.energySaving.Get()),
		Color:                        int(math.Round(float64(p.color.Get()))),
		Tint:                         int(math.Round(float64(p.tint.Get()))),
		ColorGamut:                   optionValue(webos.ColorGamutOptions, p.colorGamut.Get()),
		DynamicColor:                 optionValue(webos.OffLowMedHighOptions, p.dynamicColor.Get()),
		ColorTemperature:             int(math.Round(float64(p.colorTemp.Get()))),
		WhiteBalanceColorTemperature: optionValue(webos.WhiteBalancePresetOptions, p.wbPreset.Get()),
		EyeComfortMode:               p.eyeComfortMode.Get(),
		Sharpness:                    int(math.Round(float64(p.sharpness.Get()))),
		SuperResolution:              optionValue(webos.OffLowMedHighOptions, p.superResolution.Get()),
		NoiseReduction:               optionValue(webos.NoiseReductionOptions, p.noiseReduction.Get()),
		MPEGNoiseReduction:           optionValue(webos.NoiseReductionOptions, p.mpegNoiseRed.Get()),
		SmoothGradation:              optionValue(webos.OffLowMedHighOptions, p.smoothGradation.Get()),
		RealCinema:                   p.realCinema.Get(),
		TruMotionMode:                optionValue(webos.TruMotionModeOptions, p.truMotionMode.Get()),
		TruMotionJudder:              int(math.Round(float64(p.truMotionJudder.Get()))),
		TruMotionBlur:                int(math.Round(float64(p.truMotionBlur.Get()))),
		MotionProOLED:                optionValue(webos.OffLowMedHighOptions, p.motionProOLED.Get()),
		DolbyPrecisionDetail:         p.dolbyPrecision.Get(),
		AspectRatio:                  optionValue(webos.AspectRatioOptions, p.aspectRatio.Get()),
		JustScan:                     optionValue(webos.JustScanOptions, p.justScan.Get()),
		AIPicture:                    p.aiPicture.Get(),
		AIBrightness:                 p.aiBrightness.Get(),
		AIGenre:                      p.aiGenre.Get(),
	}
}

func (c *Controller) buildPictureModeCard(fl *fluent.Theme) widget.Widget {
	btnPainter := fluent.ButtonPainter{Theme: fl}
	autoMode := func() { c.scheduleAutoApply("mode", 80*time.Millisecond, c.onApplyPictureMode) }

	return c.cardBox(fl,
		c.sectionTitle(fl, "Picture Mode"),
		primitives.Text("").
			ContentSignal(c.pic.currentModeText).
			FontSize(12).
			Color(fl.Colors.OnSurfaceSecond),
		primitives.HBox(
			c.enumDropdown(fl, webos.PictureModeOptions, c.pic.pictureModeIdx, 300, autoMode),
			button.New(
				button.Text("Apply Mode"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledFn(c.isWriteLocked),
				button.OnClick(c.onApplyPictureMode),
			),
		).Gap(12).CrossAlign(primitives.CrossAxisCenter),
		primitives.HBox(
			button.New(
				button.Text("Export Picture JSON"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.OnClick(c.onExportPictureSettings),
			),
			button.New(
				button.Text("Import Picture JSON"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.OnClick(c.onImportPictureSettings),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	)
}

func (c *Controller) buildBrightnessTab(fl *fluent.Theme) widget.Widget {
	btnPainter := fluent.ButtonPainter{Theme: fl}
	cbPainter := fluent.CheckboxPainter{Theme: fl}
	autoBrightnessSlider := func() { c.scheduleAutoApply("brightness", 250*time.Millisecond, c.onApplyBrightness) }
	autoBrightnessInstant := func() { c.scheduleAutoApply("brightness", 80*time.Millisecond, c.onApplyBrightness) }

	brightnessCard := c.cardBox(fl,
		c.sectionTitle(fl, "Brightness — Advanced Settings"),
		c.sliderRow(fl, "OLED Pixel Brightness", c.pic.backlight, 0, 100, autoBrightnessSlider),
		c.sliderRow(fl, "Adjust Contrast", c.pic.contrast, 0, 100, autoBrightnessSlider),
		c.sliderRow(fl, "Screen Brightness (Black Level)", c.pic.brightness, 0, 100, autoBrightnessSlider),
		c.dropdownRow(fl, "Auto Dynamic Contrast", webos.OffLowMedHighOptions, c.pic.dynamicContrast, autoBrightnessInstant),
		c.dropdownRow(fl, "HDR Dynamic Tone Mapping", webos.HDRToneMappingOptions, c.pic.hdrToneMapping, autoBrightnessInstant),
		c.dropdownRow(fl, "Peak Brightness", webos.OffLowMedHighOptions, c.pic.peakBrightness, autoBrightnessInstant),
		c.dropdownRow(fl, "Gamma (Adjust Brightness)", webos.GammaOptions, c.pic.gamma, autoBrightnessInstant),
		c.dropdownRow(fl, "Video Range / Black Level", webos.BlackLevelOptions, c.pic.blackLevel, autoBrightnessInstant),
		c.dropdownRow(fl, "Energy Saving", webos.EnergySavingOptions, c.pic.energySaving, autoBrightnessInstant),
		checkbox.New(
			checkbox.LabelOpt("Motion Eye Care"),
			checkbox.CheckedSignal(c.pic.motionEyeCare),
			checkbox.DisabledFn(c.isWriteLocked),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(_ bool) { autoBrightnessInstant() }),
		),
		primitives.HBox(
			button.New(
				button.Text("Apply Brightness"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledFn(c.isWriteLocked),
				button.OnClick(c.onApplyBrightness),
			),
			button.New(
				button.Text("Re-Probe"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onProbeAll),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	)

	content := primitives.VBox(brightnessCard).
		CrossAlign(primitives.CrossAxisStretch).
		Padding(16).
		Gap(14).
		Background(fl.Colors.Surface)

	return scrollview.New(content, scrollview.PainterOpt(fluent.ScrollbarPainter{Theme: fl}))
}

func (c *Controller) buildColorTab(fl *fluent.Theme) widget.Widget {
	btnPainter := fluent.ButtonPainter{Theme: fl}
	cbPainter := fluent.CheckboxPainter{Theme: fl}
	autoColorSlider := func() { c.scheduleAutoApply("color", 250*time.Millisecond, c.onApplyColor) }
	autoColorInstant := func() { c.scheduleAutoApply("color", 80*time.Millisecond, c.onApplyColor) }

	colorCard := c.cardBox(fl,
		c.sectionTitle(fl, "Color & White Balance"),
		c.sliderRow(fl, "Color Depth", c.pic.color, 0, 100, autoColorSlider),
		c.sliderRow(fl, "Tint (Red -50 / Green +50)", c.pic.tint, -50, 50, autoColorSlider),
		c.dropdownRow(fl, "Color Gamut", webos.ColorGamutOptions, c.pic.colorGamut, autoColorInstant),
		c.dropdownRow(fl, "Dynamic Color", webos.OffLowMedHighOptions, c.pic.dynamicColor, autoColorInstant),
		c.sliderRow(fl, "Color Temp (Warm -50 / Cool +50)", c.pic.colorTemp, -50, 50, autoColorSlider),
		c.dropdownRow(fl, "White Balance Preset", webos.WhiteBalancePresetOptions, c.pic.wbPreset, autoColorInstant),
		checkbox.New(
			checkbox.LabelOpt("Reduce Blue Light (Eye Comfort Mode)"),
			checkbox.CheckedSignal(c.pic.eyeComfortMode),
			checkbox.DisabledFn(c.isWriteLocked),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(_ bool) { autoColorInstant() }),
		),
		primitives.HBox(
			button.New(
				button.Text("Apply Color"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledFn(c.isWriteLocked),
				button.OnClick(c.onApplyColor),
			),
			button.New(
				button.Text("Re-Probe"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onProbeAll),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	)

	content := primitives.VBox(colorCard).
		CrossAlign(primitives.CrossAxisStretch).
		Padding(16).
		Gap(14).
		Background(fl.Colors.Surface)

	return scrollview.New(content, scrollview.PainterOpt(fluent.ScrollbarPainter{Theme: fl}))
}

func (c *Controller) buildClarityAndAITab(fl *fluent.Theme) widget.Widget {
	btnPainter := fluent.ButtonPainter{Theme: fl}
	cbPainter := fluent.CheckboxPainter{Theme: fl}
	autoClaritySlider := func() { c.scheduleAutoApply("clarity", 250*time.Millisecond, c.onApplyClarity) }
	autoClarityInstant := func() { c.scheduleAutoApply("clarity", 80*time.Millisecond, c.onApplyClarity) }
	autoAspectAI := func() { c.scheduleAutoApply("aspect_ai", 80*time.Millisecond, c.onApplyAspectAndAI) }

	clarityCard := c.cardBox(fl,
		c.sectionTitle(fl, "Clarity & TruMotion"),
		c.sliderRow(fl, "Adjust Sharpness", c.pic.sharpness, 0, 50, autoClaritySlider),
		c.dropdownRow(fl, "Super Resolution", webos.OffLowMedHighOptions, c.pic.superResolution, autoClarityInstant),
		c.dropdownRow(fl, "Noise Reduction", webos.NoiseReductionOptions, c.pic.noiseReduction, autoClarityInstant),
		c.dropdownRow(fl, "MPEG Noise Reduction", webos.NoiseReductionOptions, c.pic.mpegNoiseRed, autoClarityInstant),
		c.dropdownRow(fl, "Smooth Gradation", webos.OffLowMedHighOptions, c.pic.smoothGradation, autoClarityInstant),
		checkbox.New(
			checkbox.LabelOpt("Cinema Screen (Real Cinema)"),
			checkbox.CheckedSignal(c.pic.realCinema),
			checkbox.DisabledFn(c.isWriteLocked),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(_ bool) { autoClarityInstant() }),
		),
		c.dropdownRow(fl, "TruMotion", webos.TruMotionModeOptions, c.pic.truMotionMode, autoClarityInstant),
		c.sliderRow(fl, "TruMotion De-Judder", c.pic.truMotionJudder, 0, 10, autoClaritySlider),
		c.sliderRow(fl, "TruMotion De-Blur", c.pic.truMotionBlur, 0, 10, autoClaritySlider),
		c.dropdownRow(fl, "OLED Motion Pro (BFI)", webos.OffLowMedHighOptions, c.pic.motionProOLED, autoClarityInstant),
		checkbox.New(
			checkbox.LabelOpt("Dolby Vision Precision Detail"),
			checkbox.CheckedSignal(c.pic.dolbyPrecision),
			checkbox.DisabledFn(c.isWriteLocked),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(_ bool) { autoClarityInstant() }),
		),
		button.New(
			button.Text("Apply Clarity & Motion"),
			button.VariantOpt(button.Filled),
			button.PainterOpt(btnPainter),
			button.DisabledFn(c.isWriteLocked),
			button.OnClick(c.onApplyClarity),
		),
	)

	aspectAICard := c.cardBox(fl,
		c.sectionTitle(fl, "Aspect Ratio & AI Picture"),
		c.dropdownRow(fl, "Aspect Ratio", webos.AspectRatioOptions, c.pic.aspectRatio, autoAspectAI),
		c.dropdownRow(fl, "Just Scan", webos.JustScanOptions, c.pic.justScan, autoAspectAI),
		checkbox.New(
			checkbox.LabelOpt("AI Picture Pro"),
			checkbox.CheckedSignal(c.pic.aiPicture),
			checkbox.DisabledFn(c.isWriteLocked),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(_ bool) { autoAspectAI() }),
		),
		checkbox.New(
			checkbox.LabelOpt("AI Brightness Settings"),
			checkbox.CheckedSignal(c.pic.aiBrightness),
			checkbox.DisabledFn(c.isWriteLocked),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(_ bool) { autoAspectAI() }),
		),
		checkbox.New(
			checkbox.LabelOpt("AI Genre Selection"),
			checkbox.CheckedSignal(c.pic.aiGenre),
			checkbox.DisabledFn(c.isWriteLocked),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(_ bool) { autoAspectAI() }),
		),
		primitives.HBox(
			button.New(
				button.Text("Apply Aspect & AI"),
				button.VariantOpt(button.Tonal),
				button.PainterOpt(btnPainter),
				button.DisabledFn(c.isWriteLocked),
				button.OnClick(c.onApplyAspectAndAI),
			),
			button.New(
				button.Text("Apply All Picture Settings"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledFn(c.isWriteLocked),
				button.OnClick(c.onApplyAllPicture),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
		primitives.HBox(
			button.New(
				button.Text("Export Picture JSON"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.OnClick(c.onExportPictureSettings),
			),
			button.New(
				button.Text("Import Picture JSON"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.OnClick(c.onImportPictureSettings),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	)

	content := primitives.VBox(clarityCard, aspectAICard).
		CrossAlign(primitives.CrossAxisStretch).
		Padding(16).
		Gap(14).
		Background(fl.Colors.Surface)

	return scrollview.New(content, scrollview.PainterOpt(fluent.ScrollbarPainter{Theme: fl}))
}

func (c *Controller) sliderRow(fl *fluent.Theme, label string, sig state.Signal[float32], minVal, maxVal float32, onAutoApply func()) widget.Widget {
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
				slider.DisabledFn(c.isWriteLocked),
				slider.PainterOpt(fluent.SliderPainter{Theme: fl}),
				slider.OnChange(func(_ float32) {
					if onAutoApply != nil {
						onAutoApply()
					}
				}),
			),
		).Width(300),
		primitives.Box(
			primitives.TextFn(func() string {
				return fmt.Sprintf("%d", int(math.Round(float64(sig.Get()))))
			}).FontSize(13).Bold().Color(fl.Colors.OnSurface),
		).Width(44),
	).Gap(12).CrossAlign(primitives.CrossAxisCenter)
}

func (c *Controller) dropdownRow(fl *fluent.Theme, label string, opts []webos.EnumOption, sig state.Signal[int], onAutoApply func()) widget.Widget {
	return primitives.HBox(
		primitives.Box(
			primitives.Text(label).FontSize(13).Color(fl.Colors.OnSurface),
		).Width(230),
		c.enumDropdown(fl, opts, sig, 270, onAutoApply),
	).Gap(12).CrossAlign(primitives.CrossAxisCenter)
}

func (c *Controller) enumDropdown(fl *fluent.Theme, opts []webos.EnumOption, sig state.Signal[int], width float32, onAutoApply func()) widget.Widget {
	labels := make([]string, len(opts))
	for i, o := range opts {
		labels[i] = o.Label
	}
	return primitives.Box(
		c.registerDropdown(
			dropdown.New(
				dropdown.Items(labels...),
				dropdown.SelectedSignal(sig),
				dropdown.DisabledFn(c.isWriteLocked),
				dropdown.PainterOpt(fluent.DropdownPainter{Theme: fl}),
				dropdown.OnChange(func(_ int, _ string) {
					if onAutoApply != nil {
						onAutoApply()
					}
				}),
			),
			sig,
		),
	).Width(width)
}

func formatPictureModeStatus(mode string) string {
	mode = strings.TrimSpace(mode)
	if mode == "" {
		return "Current on TV: —"
	}
	for _, o := range webos.PictureModeOptions {
		if strings.EqualFold(o.Value, mode) {
			return fmt.Sprintf("Current on TV: %s (%s)", o.Label, mode)
		}
	}
	return fmt.Sprintf("Current on TV: %s", mode)
}

func optionIndex(opts []webos.EnumOption, value string) int {
	for i, o := range opts {
		if strings.EqualFold(o.Value, value) {
			return i
		}
	}
	return 0
}

func optionValue(opts []webos.EnumOption, idx int) string {
	if idx < 0 || idx >= len(opts) {
		if len(opts) == 0 {
			return ""
		}
		return opts[0].Value
	}
	return opts[idx].Value
}

func (c *Controller) onApplyPictureMode() {
	if c.isWriteLocked() {
		return
	}
	mode := optionValue(webos.PictureModeOptions, c.pic.pictureModeIdx.Get())
	c.setStatus(fmt.Sprintf("Setting picture mode to %s...", mode))
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := c.client.SetPictureMode(ctx, mode); err != nil {
			c.setStatus("Failed to set picture mode: " + err.Error())
			return
		}
		c.setStatus(fmt.Sprintf("Picture mode set to %s. Re-probing...", mode))
		c.probeAllFromTV()
	}()
}

func (c *Controller) onApplyBrightness() {
	if c.isWriteLocked() {
		return
	}
	ps := c.pic.snapshot()
	c.setStatus("Applying Brightness settings...")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := c.client.SetBrightnessSettings(ctx, ps); err != nil {
			c.setStatus("Failed to apply Brightness settings: " + err.Error())
			return
		}
		c.setStatus("Applied Brightness settings.")
	}()
}

func (c *Controller) onApplyColor() {
	if c.isWriteLocked() {
		return
	}
	ps := c.pic.snapshot()
	c.setStatus("Applying Color settings...")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := c.client.SetColorSettings(ctx, ps); err != nil {
			c.setStatus("Failed to apply Color settings: " + err.Error())
			return
		}
		c.setStatus("Applied Color settings.")
	}()
}

func (c *Controller) onApplyClarity() {
	if c.isWriteLocked() {
		return
	}
	ps := c.pic.snapshot()
	c.setStatus("Applying Clarity & TruMotion settings...")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := c.client.SetClaritySettings(ctx, ps); err != nil {
			c.setStatus("Failed to apply Clarity settings: " + err.Error())
			return
		}
		c.setStatus("Applied Clarity & TruMotion settings.")
	}()
}

func (c *Controller) onApplyAspectAndAI() {
	if c.isWriteLocked() {
		return
	}
	ps := c.pic.snapshot()
	c.setStatus("Applying Aspect Ratio & AI Picture settings...")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := c.client.SetAspectAndAISettings(ctx, ps); err != nil {
			c.setStatus("Failed to apply Aspect/AI settings: " + err.Error())
			return
		}
		c.setStatus("Applied Aspect Ratio & AI Picture settings.")
	}()
}

func (c *Controller) onApplyAllPicture() {
	if c.isWriteLocked() {
		return
	}
	ps := c.pic.snapshot()
	c.setStatus("Applying all Picture Mode & Advanced settings...")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := c.client.SetAllPictureSettings(ctx, ps); err != nil {
			c.setStatus("Failed to apply all picture settings: " + err.Error())
			return
		}
		c.setStatus("Applied all Picture Mode & Advanced settings.")
	}()
}

func (c *Controller) onExportPictureSettings() {
	go func() {
		path, ok, err := pickSaveProfilePath("oledcontrol-picture-settings.json")
		if err != nil {
			c.setStatus("Export picture settings dialog failed: " + err.Error())
			return
		}
		if !ok || path == "" {
			return
		}

		p := profile.NewPictureProfile(c.hostSig.Get(), c.pic.snapshot())
		if err := profile.SavePicture(path, p); err != nil {
			c.setStatus("Failed to export picture settings: " + err.Error())
			return
		}
		c.setStatus(fmt.Sprintf("Exported all picture settings to %s.", filepath.Base(path)))
	}()
}

func (c *Controller) onImportPictureSettings() {
	go func() {
		path, ok, err := pickOpenProfilePath()
		if err != nil {
			c.setStatus("Import picture settings dialog failed: " + err.Error())
			return
		}
		if !ok || path == "" {
			return
		}

		p, err := profile.LoadPicture(path)
		if err != nil {
			c.setStatus("Failed to import picture settings: " + err.Error())
			return
		}

		c.pic.applyFrom(p.Picture)
		c.syncWidgetsFromSignals()

		if c.isWriteLocked() {
			c.setStatus(fmt.Sprintf("Imported picture settings from %s into UI (Read-Only — uncheck Read-Only and click Apply to write to TV).", filepath.Base(path)))
			return
		}

		c.setStatus(fmt.Sprintf("Applying imported picture settings from %s to TV...", filepath.Base(path)))
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := c.client.SetAllPictureSettings(ctx, p.Picture); err != nil {
			c.setStatus(fmt.Sprintf("Imported into UI, but failed to apply picture settings: %v", err))
			return
		}
		c.setStatus(fmt.Sprintf("Imported and applied picture settings from %s to TV.", filepath.Base(path)))
		c.probeAllFromTV()
	}()
}
