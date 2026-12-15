package gui

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"

	"github.com/nwgat/oledcontrol/internal/webos"
)

// pictureSignals holds reactive signals for all LG OLED C2 picture settings.
type pictureSignals struct {
	// Picture Mode
	pictureModeIdx state.Signal[int]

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

func (c *Controller) buildBrightnessTab(m3 *material3.Theme) widget.Widget {
	btnPainter := material3.ButtonPainter{Theme: m3}
	cbPainter := material3.CheckboxPainter{Theme: m3}

	modeCard := cardBox(
		sectionTitle("Picture Mode"),
		primitives.HBox(
			c.enumDropdown(m3, webos.PictureModeOptions, c.pic.pictureModeIdx, 320),
			button.New(
				button.Text("Apply Picture Mode"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onApplyPictureMode),
			),
		).Gap(12).CrossAlign(primitives.CrossAxisCenter),
	)

	brightnessCard := cardBox(
		sectionTitle("Brightness — Advanced Settings"),
		c.sliderRow(m3, "OLED Pixel Brightness", c.pic.backlight, 0, 100),
		c.sliderRow(m3, "Adjust Contrast", c.pic.contrast, 0, 100),
		c.sliderRow(m3, "Screen Brightness (Black Level)", c.pic.brightness, 0, 100),
		c.dropdownRow(m3, "Auto Dynamic Contrast", webos.OffLowMedHighOptions, c.pic.dynamicContrast),
		c.dropdownRow(m3, "HDR Dynamic Tone Mapping", webos.HDRToneMappingOptions, c.pic.hdrToneMapping),
		c.dropdownRow(m3, "Peak Brightness", webos.OffLowMedHighOptions, c.pic.peakBrightness),
		c.dropdownRow(m3, "Gamma (Adjust Brightness)", webos.GammaOptions, c.pic.gamma),
		c.dropdownRow(m3, "Video Range / HDMI Black Level", webos.BlackLevelOptions, c.pic.blackLevel),
		c.dropdownRow(m3, "Energy Saving", webos.EnergySavingOptions, c.pic.energySaving),
		checkbox.New(
			checkbox.LabelOpt("Motion Eye Care"),
			checkbox.CheckedSignal(c.pic.motionEyeCare),
			checkbox.DisabledSignal(c.disconnectedSig),
			checkbox.PainterOpt(cbPainter),
		),
		primitives.HBox(
			button.New(
				button.Text("Apply Brightness"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onApplyBrightness),
			),
			button.New(
				button.Text("Reload Picture Settings"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onRefreshPicture),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	)

	content := primitives.VBox(modeCard, brightnessCard).
		Padding(16).
		Gap(14).
		Background(colorOLEDBlack)

	return scrollview.New(content, scrollview.PainterOpt(material3.ScrollbarPainter{Theme: m3}))
}

func (c *Controller) buildColorTab(m3 *material3.Theme) widget.Widget {
	btnPainter := material3.ButtonPainter{Theme: m3}
	cbPainter := material3.CheckboxPainter{Theme: m3}

	colorCard := cardBox(
		sectionTitle("Color & White Balance — Advanced Settings"),
		c.sliderRow(m3, "Color Depth", c.pic.color, 0, 100),
		c.sliderRow(m3, "Tint (Red -50 / Green +50)", c.pic.tint, -50, 50),
		c.dropdownRow(m3, "Color Gamut", webos.ColorGamutOptions, c.pic.colorGamut),
		c.dropdownRow(m3, "Color Upgrade / Dynamic Color", webos.OffLowMedHighOptions, c.pic.dynamicColor),
		c.sliderRow(m3, "Color Temperature (Warm -50 / Cool +50)", c.pic.colorTemp, -50, 50),
		c.dropdownRow(m3, "White Balance Preset", webos.WhiteBalancePresetOptions, c.pic.wbPreset),
		checkbox.New(
			checkbox.LabelOpt("Reduce Blue Light (Eye Comfort Mode)"),
			checkbox.CheckedSignal(c.pic.eyeComfortMode),
			checkbox.DisabledSignal(c.disconnectedSig),
			checkbox.PainterOpt(cbPainter),
		),
		primitives.HBox(
			button.New(
				button.Text("Apply Color"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onApplyColor),
			),
			button.New(
				button.Text("Reload Picture Settings"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onRefreshPicture),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	)

	content := primitives.VBox(colorCard).
		Padding(16).
		Gap(14).
		Background(colorOLEDBlack)

	return scrollview.New(content, scrollview.PainterOpt(material3.ScrollbarPainter{Theme: m3}))
}

func (c *Controller) buildClarityAndAITab(m3 *material3.Theme) widget.Widget {
	btnPainter := material3.ButtonPainter{Theme: m3}
	cbPainter := material3.CheckboxPainter{Theme: m3}

	clarityCard := cardBox(
		sectionTitle("Clarity & TruMotion — Advanced Settings"),
		c.sliderRow(m3, "Adjust Sharpness", c.pic.sharpness, 0, 50),
		c.dropdownRow(m3, "Super Resolution", webos.OffLowMedHighOptions, c.pic.superResolution),
		c.dropdownRow(m3, "Noise Reduction", webos.NoiseReductionOptions, c.pic.noiseReduction),
		c.dropdownRow(m3, "MPEG Noise Reduction", webos.NoiseReductionOptions, c.pic.mpegNoiseRed),
		c.dropdownRow(m3, "Smooth Gradation", webos.OffLowMedHighOptions, c.pic.smoothGradation),
		checkbox.New(
			checkbox.LabelOpt("Cinema Screen (Real Cinema)"),
			checkbox.CheckedSignal(c.pic.realCinema),
			checkbox.DisabledSignal(c.disconnectedSig),
			checkbox.PainterOpt(cbPainter),
		),
		c.dropdownRow(m3, "TruMotion", webos.TruMotionModeOptions, c.pic.truMotionMode),
		c.sliderRow(m3, "TruMotion De-Judder", c.pic.truMotionJudder, 0, 10),
		c.sliderRow(m3, "TruMotion De-Blur", c.pic.truMotionBlur, 0, 10),
		c.dropdownRow(m3, "OLED Motion Pro (BFI)", webos.OffLowMedHighOptions, c.pic.motionProOLED),
		checkbox.New(
			checkbox.LabelOpt("Dolby Vision Precision Detail"),
			checkbox.CheckedSignal(c.pic.dolbyPrecision),
			checkbox.DisabledSignal(c.disconnectedSig),
			checkbox.PainterOpt(cbPainter),
		),
		button.New(
			button.Text("Apply Clarity & Motion"),
			button.VariantOpt(button.Filled),
			button.PainterOpt(btnPainter),
			button.DisabledSignal(c.disconnectedSig),
			button.OnClick(c.onApplyClarity),
		),
	)

	aspectAICard := cardBox(
		sectionTitle("Aspect Ratio & AI Picture"),
		c.dropdownRow(m3, "Aspect Ratio", webos.AspectRatioOptions, c.pic.aspectRatio),
		c.dropdownRow(m3, "Just Scan", webos.JustScanOptions, c.pic.justScan),
		checkbox.New(
			checkbox.LabelOpt("AI Picture Pro"),
			checkbox.CheckedSignal(c.pic.aiPicture),
			checkbox.DisabledSignal(c.disconnectedSig),
			checkbox.PainterOpt(cbPainter),
		),
		checkbox.New(
			checkbox.LabelOpt("AI Brightness Settings"),
			checkbox.CheckedSignal(c.pic.aiBrightness),
			checkbox.DisabledSignal(c.disconnectedSig),
			checkbox.PainterOpt(cbPainter),
		),
		checkbox.New(
			checkbox.LabelOpt("AI Genre Selection"),
			checkbox.CheckedSignal(c.pic.aiGenre),
			checkbox.DisabledSignal(c.disconnectedSig),
			checkbox.PainterOpt(cbPainter),
		),
		primitives.HBox(
			button.New(
				button.Text("Apply Aspect & AI"),
				button.VariantOpt(button.Tonal),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onApplyAspectAndAI),
			),
			button.New(
				button.Text("Apply All Picture Settings"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onApplyAllPicture),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	)

	content := primitives.VBox(clarityCard, aspectAICard).
		Padding(16).
		Gap(14).
		Background(colorOLEDBlack)

	return scrollview.New(content, scrollview.PainterOpt(material3.ScrollbarPainter{Theme: m3}))
}

func (c *Controller) sliderRow(m3 *material3.Theme, label string, sig state.Signal[float32], minVal, maxVal float32) widget.Widget {
	return primitives.HBox(
		primitives.Box(
			primitives.Text(label).FontSize(13).Color(colorTextPrimary),
		).Width(245),
		primitives.Box(
			slider.New(
				slider.Min(minVal),
				slider.Max(maxVal),
				slider.Step(1),
				slider.ValueSignal(sig),
				slider.DisabledSignal(c.disconnectedSig),
				slider.PainterOpt(material3.SliderPainter{Theme: m3}),
			),
		).Width(320),
		primitives.Box(
			primitives.TextFn(func() string {
				return fmt.Sprintf("%d", int(math.Round(float64(sig.Get()))))
			}).FontSize(13).Bold().Color(colorTextPrimary),
		).Width(45),
	).Gap(10).CrossAlign(primitives.CrossAxisCenter)
}

func (c *Controller) dropdownRow(m3 *material3.Theme, label string, opts []webos.EnumOption, sig state.Signal[int]) widget.Widget {
	return primitives.HBox(
		primitives.Box(
			primitives.Text(label).FontSize(13).Color(colorTextPrimary),
		).Width(245),
		c.enumDropdown(m3, opts, sig, 280),
	).Gap(10).CrossAlign(primitives.CrossAxisCenter)
}

func (c *Controller) enumDropdown(m3 *material3.Theme, opts []webos.EnumOption, sig state.Signal[int], width float32) widget.Widget {
	labels := make([]string, len(opts))
	for i, o := range opts {
		labels[i] = o.Label
	}
	return primitives.Box(
		dropdown.New(
			dropdown.Items(labels...),
			dropdown.SelectedSignal(sig),
			dropdown.DisabledFn(func() bool { return c.disconnectedSig.Get() }),
			dropdown.PainterOpt(material3.DropdownPainter{Theme: m3}),
		),
	).Width(width)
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

func (c *Controller) refreshPictureFromTV() {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	ps, err := c.client.GetPictureSettings(ctx)
	if err != nil {
		c.setStatus(fmt.Sprintf("Could not read picture settings: %v", err))
		return
	}
	c.pic.applyFrom(ps)
	c.requestRedraw()
}

func (c *Controller) onRefreshPicture() {
	if !c.client.Connected() {
		return
	}
	c.setStatus("Reloading picture settings from TV...")
	go func() {
		c.refreshPictureFromTV()
		c.setStatus("Reloaded picture settings from TV.")
	}()
}

func (c *Controller) onApplyPictureMode() {
	if !c.client.Connected() {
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
		c.setStatus(fmt.Sprintf("Picture mode set to %s. Reloading values...", mode))
		c.refreshPictureFromTV()
	}()
}

func (c *Controller) onApplyBrightness() {
	if !c.client.Connected() {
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
	if !c.client.Connected() {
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
	if !c.client.Connected() {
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
	if !c.client.Connected() {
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
	if !c.client.Connected() {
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
