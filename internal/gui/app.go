package gui

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "github.com/gogpu/gg/gpu" // enable GPU SDF acceleration

	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/radio"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/core/tabview"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/desktop"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"

	"github.com/nwgat/oledcontrol/internal/config"
	"github.com/nwgat/oledcontrol/internal/webos"
)

var (
	colorOLEDBlack   = widget.Hex(0x0B0D10)
	colorCardBG      = widget.Hex(0x161920)
	colorCardBorder  = widget.Hex(0x282D38)
	colorTextPrimary = widget.Hex(0xF2F4F8)
	colorTextMuted   = widget.Hex(0x9AA3B2)
	colorAccent      = widget.Hex(0xC8102E) // LG OLED crimson accent
)

// Controller owns the LG webOS client, persisted config, and reactive UI signals.
type Controller struct {
	mu         sync.Mutex
	client     *webos.Client
	cfg        config.Config
	cfgPath    string
	gogpuApp   *gogpu.App
	inputsByID map[string]webos.ExternalInput

	// Connection & HDMI input signals
	hostSig         state.Signal[string]
	statusSig       state.Signal[string]
	activeInputSig  state.Signal[string]
	selectedPortSig state.Signal[string]
	iconIdxSig      state.Signal[int]
	labelSig        state.Signal[string]

	deepColorSig       state.Signal[bool]
	pcModeSig          state.Signal[bool]
	gameOptimizerSig   state.Signal[bool]
	instantGameRespSig state.Signal[bool]
	freeSyncSig        state.Signal[bool]

	busySig         state.Signal[bool]
	disconnectedSig state.Signal[bool]

	// Picture Mode & Advanced Picture signals
	pic pictureSignals
}

// Run launches the GoGPU desktop window for LG OLED C2 input and picture control.
func Run() error {
	cfgPath, _ := config.DefaultPath()
	cfg := config.Default()
	if cfgPath != "" {
		if loaded, err := config.Load(cfgPath); err == nil {
			cfg = loaded
		}
	}

	m3 := material3.NewDark(colorAccent)

	gogpuApp := gogpu.NewApp(gogpu.DefaultConfig().
		WithTitle("OLED Control — LG webOS C2 Input & Picture Settings").
		WithSize(800, 880))

	uiApp := app.New(
		app.WithWindowProvider(gogpuApp),
		app.WithPlatformProvider(gogpuApp),
		app.WithEventSource(gogpuApp.EventSource()),
		app.WithTheme(m3.AsTheme()),
	)

	ctrl := newController(cfg, cfgPath, gogpuApp)
	defer ctrl.Close()

	uiApp.SetRoot(ctrl.buildRoot(m3))

	return desktop.Run(gogpuApp, uiApp)
}

func newController(cfg config.Config, cfgPath string, gogpuApp *gogpu.App) *Controller {
	portStr := strconv.Itoa(cfg.SelectedHDMI)
	return &Controller{
		client:             webos.NewClient(),
		cfg:                cfg,
		cfgPath:            cfgPath,
		gogpuApp:           gogpuApp,
		inputsByID:         make(map[string]webos.ExternalInput),
		hostSig:            state.NewSignal(cfg.TVHost),
		statusSig:          state.NewSignal("Disconnected — enter your LG OLED C2 IP address and click Connect."),
		activeInputSig:     state.NewSignal("Active TV Input: —"),
		selectedPortSig:    state.NewSignal(portStr),
		iconIdxSig:         state.NewSignal(0),
		labelSig:           state.NewSignal("PC"),
		deepColorSig:       state.NewSignal(true),
		pcModeSig:          state.NewSignal(false),
		gameOptimizerSig:   state.NewSignal(false),
		instantGameRespSig: state.NewSignal(false),
		freeSyncSig:        state.NewSignal(false),
		busySig:            state.NewSignal(false),
		disconnectedSig:    state.NewSignal(true),
		pic:                newPictureSignals(webos.DefaultPictureSettings()),
	}
}

// Close disconnects the TV client cleanly.
func (c *Controller) Close() {
	if c.client != nil {
		_ = c.client.Close()
	}
}

func (c *Controller) requestRedraw() {
	if c.gogpuApp != nil {
		c.gogpuApp.RequestRedraw()
	}
}

func (c *Controller) setStatus(msg string) {
	c.statusSig.Set(msg)
	c.requestRedraw()
}

func (c *Controller) selectedPort() int {
	n, err := strconv.Atoi(c.selectedPortSig.Get())
	if err != nil || n < 1 || n > 4 {
		return 1
	}
	return n
}

func (c *Controller) buildRoot(m3 *material3.Theme) widget.Widget {
	btnPainter := material3.ButtonPainter{Theme: m3}
	tfPainter := material3.TextFieldPainter{Theme: m3}

	header := primitives.VBox(
		primitives.Text("LG OLED C2 — Input & Picture Control").
			FontSize(22).
			Bold().
			Color(colorTextPrimary),
		primitives.Text("").
			ContentSignal(c.statusSig).
			FontSize(13).
			Color(colorTextMuted),
		primitives.HBox(
			primitives.Box(
				textfield.New(
					textfield.Placeholder("TV IP address (e.g. 192.168.1.50)"),
					textfield.ValueSignal(c.hostSig),
					textfield.PainterOpt(tfPainter),
					textfield.OnSubmit(func(_ string) { c.onConnect() }),
				),
			).Width(290),
			button.New(
				button.Text("Connect"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.busySig),
				button.OnClick(c.onConnect),
			),
			button.New(
				button.Text("Disconnect"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onDisconnect),
			),
			button.New(
				button.Text("Refresh"),
				button.VariantOpt(button.Tonal),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onRefresh),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	).PaddingXY(20, 16).Gap(8).Background(colorCardBG).BorderStyle(1, colorCardBorder)

	tabs := tabview.New(
		[]tabview.Tab{
			{Label: "HDMI Inputs", Content: c.buildHDMIInputsTab(m3)},
			{Label: "Brightness", Content: c.buildBrightnessTab(m3)},
			{Label: "Color", Content: c.buildColorTab(m3)},
			{Label: "Clarity & AI", Content: c.buildClarityAndAITab(m3)},
		},
		tabview.PositionOpt(tabview.Top),
		tabview.PainterOpt(material3.TabViewPainter{Theme: m3}),
	)

	return primitives.VBox(
		header,
		primitives.Box(tabs).Height(720),
	).Background(colorOLEDBlack)
}

func (c *Controller) buildHDMIInputsTab(m3 *material3.Theme) widget.Widget {
	btnPainter := material3.ButtonPainter{Theme: m3}
	tfPainter := material3.TextFieldPainter{Theme: m3}
	cbPainter := material3.CheckboxPainter{Theme: m3}
	ddPainter := material3.DropdownPainter{Theme: m3}
	radioPainter := material3.RadioPainter{Theme: m3}

	// Card 1: HDMI Port Selection & Input Switching
	inputSwitchCard := cardBox(
		sectionTitle("HDMI Port"),
		primitives.HBox(
			radio.NewGroup(
				radio.Items(
					radio.ItemDef{Value: "1", Label: "HDMI 1"},
					radio.ItemDef{Value: "2", Label: "HDMI 2"},
					radio.ItemDef{Value: "3", Label: "HDMI 3"},
					radio.ItemDef{Value: "4", Label: "HDMI 4"},
				),
				radio.SelectedSignal(c.selectedPortSig),
				radio.DirectionOpt(radio.Horizontal),
				radio.GroupPainter(radioPainter),
				radio.OnChange(func(val string) {
					c.onPortSelected(val)
				}),
			),
		).Gap(12).CrossAlign(primitives.CrossAxisCenter),
		primitives.HBox(
			button.New(
				button.Text("Switch TV to Selected HDMI"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onSwitchInput),
			),
			primitives.Text("").
				ContentSignal(c.activeInputSig).
				FontSize(13).
				Color(colorTextMuted),
		).Gap(14).CrossAlign(primitives.CrossAxisCenter),
	)

	// Card 2: Input Icon & Label (PC Mode / Console / etc.)
	iconLabels := make([]string, len(webos.InputIconPresets))
	for i, p := range webos.InputIconPresets {
		iconLabels[i] = p.DisplayName
	}

	deviceInfoCard := cardBox(
		sectionTitle("Input Icon & Label (PC Mode)"),
		primitives.Text("Setting the input icon to PC enables full 4:4:4 chroma subsampling and low-latency PC Mode on LG OLED C2.").
			FontSize(12).
			Color(colorTextMuted),
		primitives.HBox(
			primitives.Box(
				dropdown.New(
					dropdown.Items(iconLabels...),
					dropdown.SelectedSignal(c.iconIdxSig),
					dropdown.DisabledFn(func() bool { return c.disconnectedSig.Get() }),
					dropdown.PainterOpt(ddPainter),
					dropdown.OnChange(func(index int, _ string) {
						if index >= 0 && index < len(webos.InputIconPresets) {
							c.labelSig.Set(webos.InputIconPresets[index].DefaultLabel)
							c.requestRedraw()
						}
					}),
				),
			).Width(310),
			primitives.Box(
				textfield.New(
					textfield.Placeholder("Custom input label"),
					textfield.ValueSignal(c.labelSig),
					textfield.PainterOpt(tfPainter),
				),
			).Width(220),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
		primitives.HBox(
			button.New(
				button.Text("Apply Icon & Label"),
				button.VariantOpt(button.Tonal),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onApplyDeviceInfo),
			),
			button.New(
				button.Text("One-Click PC Monitor Preset"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onApplyPCPreset),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	)

	// Card 3: Per-HDMI Signal & Gaming Settings
	hdmiSettingsCard := cardBox(
		sectionTitle("HDMI Signal & Gaming Settings"),
		checkbox.New(
			checkbox.LabelOpt("HDMI Deep Color (4K / HDR)"),
			checkbox.CheckedSignal(c.deepColorSig),
			checkbox.DisabledSignal(c.disconnectedSig),
			checkbox.PainterOpt(cbPainter),
		),
		checkbox.New(
			checkbox.LabelOpt("HDMI PC Mode"),
			checkbox.CheckedSignal(c.pcModeSig),
			checkbox.DisabledSignal(c.disconnectedSig),
			checkbox.PainterOpt(cbPainter),
		),
		checkbox.New(
			checkbox.LabelOpt("Game Optimizer"),
			checkbox.CheckedSignal(c.gameOptimizerSig),
			checkbox.DisabledSignal(c.disconnectedSig),
			checkbox.PainterOpt(cbPainter),
		),
		checkbox.New(
			checkbox.LabelOpt("Instant Game Response (VRR / G-Sync / ALLM)"),
			checkbox.CheckedSignal(c.instantGameRespSig),
			checkbox.DisabledSignal(c.disconnectedSig),
			checkbox.PainterOpt(cbPainter),
		),
		checkbox.New(
			checkbox.LabelOpt("AMD FreeSync Premium"),
			checkbox.CheckedSignal(c.freeSyncSig),
			checkbox.DisabledSignal(c.disconnectedSig),
			checkbox.PainterOpt(cbPainter),
		),
		primitives.HBox(
			button.New(
				button.Text("Apply HDMI Settings"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onApplyHDMISettings),
			),
			button.New(
				button.Text("Reload from TV"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.DisabledSignal(c.disconnectedSig),
				button.OnClick(c.onRefresh),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	)

	content := primitives.VBox(
		inputSwitchCard,
		deviceInfoCard,
		hdmiSettingsCard,
	).Padding(16).Gap(14).Background(colorOLEDBlack)

	return scrollview.New(
		content,
		scrollview.PainterOpt(material3.ScrollbarPainter{Theme: m3}),
	)
}

func cardBox(children ...widget.Widget) *primitives.BoxWidget {
	return primitives.VBox(children...).
		Padding(18).
		Gap(12).
		Background(colorCardBG).
		Rounded(12).
		BorderStyle(1, colorCardBorder)
}

func sectionTitle(title string) *primitives.TextWidget {
	return primitives.Text(title).
		FontSize(16).
		Bold().
		Color(colorTextPrimary)
}

func (c *Controller) saveConfig() {
	c.mu.Lock()
	cfg := c.cfg
	path := c.cfgPath
	c.mu.Unlock()
	if path != "" {
		_ = config.Save(path, cfg)
	}
}

func (c *Controller) onConnect() {
	host := strings.TrimSpace(c.hostSig.Get())
	if host == "" {
		c.setStatus("Please enter your LG OLED C2 IP address first.")
		return
	}
	if c.busySig.Get() {
		return
	}

	c.busySig.Set(true)
	c.setStatus(fmt.Sprintf("Connecting to %s...", host))

	go func() {
		defer func() {
			c.busySig.Set(false)
			c.requestRedraw()
		}()

		c.mu.Lock()
		savedKey := c.cfg.ClientKey(host)
		c.mu.Unlock()

		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()

		newKey, err := c.client.Connect(ctx, host, savedKey, func() {
			c.setStatus("Pairing requested — please accept the prompt on your LG OLED TV.")
		})
		if err != nil {
			c.disconnectedSig.Set(true)
			c.setStatus("Connection failed: " + err.Error())
			return
		}

		c.mu.Lock()
		c.cfg.TVHost = host
		if newKey != "" {
			c.cfg.SetClientKey(host, newKey)
		}
		c.mu.Unlock()
		c.saveConfig()

		c.disconnectedSig.Set(false)
		c.setStatus(fmt.Sprintf("Connected to %s. Loading HDMI & picture settings...", host))
		c.refreshFromTV()
	}()
}

func (c *Controller) onDisconnect() {
	_ = c.client.Close()
	c.disconnectedSig.Set(true)
	c.activeInputSig.Set("Active TV Input: —")
	c.setStatus("Disconnected.")
}

func (c *Controller) onPortSelected(val string) {
	port, err := strconv.Atoi(val)
	if err != nil || port < 1 || port > 4 {
		return
	}
	c.mu.Lock()
	c.cfg.SelectedHDMI = port
	c.mu.Unlock()
	c.saveConfig()

	if c.client.Connected() {
		go c.refreshPortSettings(port)
	}
}

func (c *Controller) onRefresh() {
	if !c.client.Connected() {
		return
	}
	go c.refreshFromTV()
}

func (c *Controller) refreshFromTV() {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	if inputs, err := c.client.GetExternalInputs(ctx); err == nil {
		c.mu.Lock()
		c.inputsByID = make(map[string]webos.ExternalInput, len(inputs))
		for _, in := range inputs {
			c.inputsByID[in.ID] = in
		}
		c.mu.Unlock()
	}

	if active, err := c.client.GetActiveInput(ctx); err == nil && active != "" {
		c.activeInputSig.Set("Active TV Input: " + active)
	}

	c.refreshPortSettings(c.selectedPort())
	c.refreshPictureFromTV()
}

func (c *Controller) refreshPortSettings(port int) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	inputID, err := webos.InputID(port)
	if err != nil {
		return
	}

	// Sync icon & label from cached external inputs.
	c.mu.Lock()
	ext, hasExt := c.inputsByID[inputID]
	c.mu.Unlock()
	if hasExt {
		if ext.Label != "" {
			c.labelSig.Set(ext.Label)
		}
		iconBase := strings.TrimSuffix(strings.ToLower(ext.Icon), ".png")
		for i, preset := range webos.InputIconPresets {
			if strings.ToLower(preset.ID) == iconBase {
				c.iconIdxSig.Set(i)
				break
			}
		}
	}

	settings, err := c.client.GetHDMIInputSettings(ctx, port)
	if err != nil {
		c.setStatus(fmt.Sprintf("Connected (could not read HDMI %d settings: %v)", port, err))
		return
	}

	c.deepColorSig.Set(settings.UHDDeepColor)
	c.pcModeSig.Set(settings.HDMIPCMode)
	c.gameOptimizerSig.Set(settings.GameOptimizer)
	c.instantGameRespSig.Set(settings.InstantGameResponse)
	c.freeSyncSig.Set(settings.FreeSyncOLED)
	c.setStatus(fmt.Sprintf("Loaded HDMI %d and picture settings.", port))
}

func (c *Controller) onSwitchInput() {
	if !c.client.Connected() {
		return
	}
	port := c.selectedPort()
	inputID, err := webos.InputID(port)
	if err != nil {
		return
	}

	c.setStatus(fmt.Sprintf("Switching TV to %s...", inputID))
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()

		if err := c.client.SwitchInput(ctx, inputID); err != nil {
			c.setStatus("Failed to switch input: " + err.Error())
			return
		}
		c.activeInputSig.Set("Active TV Input: " + inputID)
		c.setStatus(fmt.Sprintf("Switched TV to %s.", inputID))
		c.refreshPictureFromTV()
	}()
}

func (c *Controller) onApplyDeviceInfo() {
	if !c.client.Connected() {
		return
	}
	port := c.selectedPort()
	inputID, err := webos.InputID(port)
	if err != nil {
		return
	}

	idx := c.iconIdxSig.Get()
	if idx < 0 || idx >= len(webos.InputIconPresets) {
		idx = 0
	}
	preset := webos.InputIconPresets[idx]
	label := strings.TrimSpace(c.labelSig.Get())
	if label == "" {
		label = preset.DefaultLabel
	}

	c.setStatus(fmt.Sprintf("Updating %s icon to %q (%s)...", inputID, preset.ID, label))
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := c.client.SetDeviceInfo(ctx, inputID, preset.ID, label); err != nil {
			c.setStatus("Failed to update input icon/label: " + err.Error())
			return
		}
		c.setStatus(fmt.Sprintf("Updated %s to %s (%s).", inputID, label, preset.ID))
	}()
}

func (c *Controller) onApplyHDMISettings() {
	if !c.client.Connected() {
		return
	}
	port := c.selectedPort()
	settings := webos.HDMIInputSettings{
		Port:                port,
		UHDDeepColor:        c.deepColorSig.Get(),
		HDMIPCMode:          c.pcModeSig.Get(),
		GameOptimizer:       c.gameOptimizerSig.Get(),
		InstantGameResponse: c.instantGameRespSig.Get(),
		FreeSyncOLED:        c.freeSyncSig.Get(),
	}

	c.setStatus(fmt.Sprintf("Applying HDMI %d settings...", port))
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := c.client.SetHDMIInputSettings(ctx, settings); err != nil {
			c.setStatus("Failed to apply HDMI settings: " + err.Error())
			return
		}
		c.setStatus(fmt.Sprintf("Applied HDMI %d settings.", port))
	}()
}

func (c *Controller) onApplyPCPreset() {
	if !c.client.Connected() {
		return
	}
	port := c.selectedPort()
	c.setStatus(fmt.Sprintf("Applying PC Monitor preset to HDMI %d...", port))

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()

		if err := c.client.ApplyPCGamingPreset(ctx, port); err != nil {
			c.setStatus("Failed to apply PC preset: " + err.Error())
			return
		}

		c.iconIdxSig.Set(0) // "pc"
		c.labelSig.Set("PC")
		c.deepColorSig.Set(true)
		c.pcModeSig.Set(true)
		c.gameOptimizerSig.Set(true)
		c.instantGameRespSig.Set(true)
		c.freeSyncSig.Set(false)
		c.setStatus(fmt.Sprintf("Applied PC Monitor preset to HDMI %d (PC icon, Deep Color, PC Mode, Game Optimizer, VRR).", port))
	}()
}
