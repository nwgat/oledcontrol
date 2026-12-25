package gui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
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
	"github.com/gogpu/ui/theme/fluent"
	"github.com/gogpu/ui/widget"

	"github.com/nwgat/oledcontrol/internal/config"
	"github.com/nwgat/oledcontrol/internal/profile"
	"github.com/nwgat/oledcontrol/internal/webos"
)

type dropdownBinding struct {
	widget *dropdown.Widget
	sig    state.Signal[int]
}

type textfieldBinding struct {
	widget *textfield.Widget
	sig    state.Signal[string]
}

type probeRow struct {
	Category  string
	Key       string
	Value     string
	Supported bool
}

type presetTargetMode struct {
	Value string
	Label string
}

var presetTargetModes = []presetTargetMode{
	// SDR modes
	{Value: "game", Label: "Game (SDR)"},
	{Value: "filmMaker", Label: "Filmmaker (SDR)"},
	{Value: "cinema", Label: "Cinema (SDR)"},
	{Value: "expert1", Label: "ISF Bright (SDR)"},
	{Value: "expert2", Label: "ISF Dark (SDR)"},
	{Value: "normal", Label: "Standard (SDR)"},
	{Value: "vivid", Label: "Vivid (SDR)"},
	{Value: "eco", Label: "Eco (SDR)"},
	{Value: "sports", Label: "Sports (SDR)"},
	// HDR modes
	{Value: "hdrGame", Label: "Game (HDR)"},
	{Value: "hdrFilmMaker", Label: "Filmmaker (HDR)"},
	{Value: "hdrCinema", Label: "Cinema (HDR)"},
	{Value: "hdrCinemaBright", Label: "Cinema Home (HDR)"},
	{Value: "hdrStandard", Label: "Standard (HDR)"},
	{Value: "hdrVivid", Label: "Vivid (HDR)"},
	// Dolby Vision modes
	{Value: "dolbyHdrGame", Label: "Game (DV)"},
	{Value: "dolbyHdrCinema", Label: "Cinema (DV)"},
	{Value: "dolbyHdrCinemaBright", Label: "Cinema Home (DV)"},
}

// Controller owns the LG webOS client, persisted config, and reactive UI signals.
type Controller struct {
	mu              sync.Mutex
	client          *webos.Client
	cfg             config.Config
	cfgPath         string
	gogpuApp        *gogpu.App
	inputsByID      map[string]webos.ExternalInput
	hdmiSettings    map[int]webos.HDMIInputSettings
	activeInput     string
	syncingUI       atomic.Bool
	debounceTimers  map[string]*time.Timer
	lastPortClick   int
	lastPortClickAt time.Time

	// Widget sync registries (gogpu/ui dropdown caches selectedIndex internally).
	dropdowns  []dropdownBinding
	textfields []textfieldBinding

	// Connection & mode signals
	hostSig            state.Signal[string]
	statusSig          state.Signal[string]
	readOnlySig        state.Signal[bool]
	autoApplySig       state.Signal[bool]
	busySig            state.Signal[bool]
	discoveringSig     state.Signal[bool]
	disconnectedSig    state.Signal[bool]
	connectBtnTextSig  state.Signal[string]
	uiModeSig          state.Signal[string]
	modeSubtitleSig    state.Signal[string]
	connectionBadgeSig state.Signal[string]
	readOnlyBadgeSig   state.Signal[string]

	// Main layout containers for Simple / Advanced mode switching
	uiTheme          *fluent.Theme
	mainContentBox   *primitives.BoxWidget
	simpleView       widget.Widget
	advancedView     widget.Widget
	simplePresetsBox *primitives.BoxWidget

	// Selected HDMI & sidebar labels
	selectedPortSig state.Signal[int]
	portTitleSig    state.Signal[string]
	hdmiLabels      [4]state.Signal[string]

	// Read-only probe list state (rendered inside a scrollview to avoid listview tab bleed).
	allProbeRows    []probeRow
	probeTheme      *fluent.Theme
	probeRowsBox    *primitives.BoxWidget
	probeScroll     *scrollview.Widget
	probeFilterSig  state.Signal[string]
	probeSummarySig state.Signal[string]

	// Selected HDMI editable signals
	presetNamesSig     state.Signal[[]string]
	presetIdxSig       state.Signal[int]
	presetNameSig      state.Signal[string]
	presetRangeSig     state.Signal[string]
	presetModeSigs     map[string]state.Signal[bool]
	iconIdxSig         state.Signal[int]
	labelSig           state.Signal[string]
	deepColorSig       state.Signal[bool]
	pcModeSig          state.Signal[bool]
	gameOptimizerSig   state.Signal[bool]
	instantGameRespSig state.Signal[bool]
	freeSyncSig        state.Signal[bool]

	// Picture Mode & Advanced Picture signals
	pic pictureSignals
}

// Run launches the GoGPU desktop window following the system/Windows Fluent theme.
func Run() error {
	cfgPath, _ := config.DefaultPath()
	cfg := config.Default()
	if cfgPath != "" {
		if loaded, err := config.Load(cfgPath); err == nil {
			cfg = loaded
		}
	}

	gogpuApp := gogpu.NewApp(gogpu.DefaultConfig().
		WithTitle("OLED Control").
		WithSize(1080, 760))

	fl := detectSystemTheme(gogpuApp)

	uiApp := app.New(
		app.WithWindowProvider(gogpuApp),
		app.WithPlatformProvider(gogpuApp),
		app.WithEventSource(gogpuApp.EventSource()),
		app.WithTheme(fl.AsTheme()),
	)

	ctrl := newController(cfg, cfgPath, gogpuApp)
	defer ctrl.Close()

	uiApp.SetRoot(ctrl.buildRoot(fl))
	ctrl.loadJSONPresetsFromDisk(false)

	if strings.TrimSpace(cfg.TVHost) == "" {
		ctrl.onDetectTV()
	}

	return desktop.Run(gogpuApp, uiApp)
}

func newController(cfg config.Config, cfgPath string, gogpuApp *gogpu.App) *Controller {
	port := cfg.SelectedHDMI
	if port < 1 || port > 4 {
		port = 1
	}
	initialPresetIdx := -1
	initialPresetName := ""
	if len(cfg.Presets) > 0 {
		initialPresetIdx = 0
		initialPresetName = cfg.Presets[0].Name
	}
	initialMode := "advanced"
	initialModeSubtitle := "Advanced Mode · Full TV Controls & Probe"
	if cfg.SimpleMode {
		initialMode = "simple"
		initialModeSubtitle = "Simple Mode · Quick JSON Presets"
	}
	ctrl := &Controller{
		client:             webos.NewClient(),
		cfg:                cfg,
		cfgPath:            cfgPath,
		gogpuApp:           gogpuApp,
		inputsByID:         make(map[string]webos.ExternalInput),
		hdmiSettings:       make(map[int]webos.HDMIInputSettings, 4),
		debounceTimers:     make(map[string]*time.Timer),
		hostSig:            state.NewSignal(cfg.TVHost),
		statusSig:          state.NewSignal("Disconnected — enter your LG OLED IP or click Detect to find your TV."),
		readOnlySig:        state.NewSignal(true),
		autoApplySig:       state.NewSignal(false),
		busySig:            state.NewSignal(false),
		discoveringSig:     state.NewSignal(false),
		disconnectedSig:    state.NewSignal(true),
		connectBtnTextSig:  state.NewSignal("Connect"),
		uiModeSig:          state.NewSignal(initialMode),
		modeSubtitleSig:    state.NewSignal(initialModeSubtitle),
		connectionBadgeSig: state.NewSignal("Offline"),
		readOnlyBadgeSig:   state.NewSignal("Read-Only"),
		selectedPortSig:    state.NewSignal(port),
		portTitleSig:       state.NewSignal(fmt.Sprintf("HDMI %d", port)),
		probeFilterSig:     state.NewSignal(""),
		probeSummarySig:    state.NewSignal("Connect to TV to probe all settings (read-only)."),
		presetNamesSig:     state.NewSignal(presetNames(cfg.Presets)),
		presetIdxSig:       state.NewSignal(initialPresetIdx),
		presetNameSig:      state.NewSignal(initialPresetName),
		presetRangeSig:     state.NewSignal("sdr"),
		presetModeSigs:     make(map[string]state.Signal[bool], len(presetTargetModes)),
		iconIdxSig:         state.NewSignal(0),
		labelSig:           state.NewSignal("PC"),
		deepColorSig:       state.NewSignal(true),
		pcModeSig:          state.NewSignal(false),
		gameOptimizerSig:   state.NewSignal(false),
		instantGameRespSig: state.NewSignal(false),
		freeSyncSig:        state.NewSignal(false),
		pic:                newPictureSignals(webos.DefaultPictureSettings()),
	}
	for _, m := range presetTargetModes {
		ctrl.presetModeSigs[m.Value] = state.NewSignal(false)
	}
	for i := 0; i < 4; i++ {
		ctrl.hdmiLabels[i] = state.NewSignal(fmt.Sprintf("HDMI %d", i+1))
	}
	return ctrl
}

// Close disconnects the TV client cleanly.
func (c *Controller) Close() {
	c.mu.Lock()
	for k, t := range c.debounceTimers {
		t.Stop()
		delete(c.debounceTimers, k)
	}
	c.mu.Unlock()
	if c.client != nil {
		_ = c.client.Close()
	}
}

func (c *Controller) isWriteLocked() bool {
	return c.disconnectedSig.Get() || c.readOnlySig.Get()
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
	p := c.selectedPortSig.Get()
	if p < 1 || p > 4 {
		return 1
	}
	return p
}

// scheduleAutoApply triggers fn after delay when "Apply Instantly" is enabled,
// the app is connected & unlocked, and we are not currently syncing UI from TV.
// Repeated calls for the same section reset the debounce timer.
func (c *Controller) scheduleAutoApply(section string, delay time.Duration, fn func()) {
	if !c.autoApplySig.Get() || c.isWriteLocked() || c.syncingUI.Load() {
		return
	}
	c.mu.Lock()
	if prev, ok := c.debounceTimers[section]; ok {
		prev.Stop()
	}
	c.debounceTimers[section] = time.AfterFunc(delay, func() {
		if c.autoApplySig.Get() && !c.isWriteLocked() && !c.syncingUI.Load() {
			fn()
		}
	})
	c.mu.Unlock()
}

func (c *Controller) registerDropdown(w *dropdown.Widget, sig state.Signal[int]) *dropdown.Widget {
	c.mu.Lock()
	c.dropdowns = append(c.dropdowns, dropdownBinding{widget: w, sig: sig})
	c.mu.Unlock()
	return w
}

func (c *Controller) registerTextField(w *textfield.Widget, sig state.Signal[string]) *textfield.Widget {
	c.mu.Lock()
	c.textfields = append(c.textfields, textfieldBinding{widget: w, sig: sig})
	c.mu.Unlock()
	return w
}

// syncWidgetsFromSignals pushes current signal values into dropdown and
// textfield widgets whose internal state is cached rather than read live on Draw.
func (c *Controller) syncWidgetsFromSignals() {
	c.syncingUI.Store(true)
	defer c.syncingUI.Store(false)

	c.mu.Lock()
	dds := append([]dropdownBinding(nil), c.dropdowns...)
	tfs := append([]textfieldBinding(nil), c.textfields...)
	c.mu.Unlock()

	for _, b := range dds {
		if b.widget != nil {
			b.widget.SetSelectedIndex(b.sig.Get())
		}
	}
	for _, b := range tfs {
		if b.widget != nil {
			if want := b.sig.Get(); b.widget.Text() != want {
				b.widget.SetText(want)
			}
		}
	}
	c.requestRedraw()
}

func (c *Controller) divider(fl *fluent.Theme) *primitives.BoxWidget {
	return primitives.HBox().
		BorderStyle(1, fl.Colors.StrokeDefault)
}

func (c *Controller) buildRoot(fl *fluent.Theme) widget.Widget {
	btnPainter := fluent.ButtonPainter{Theme: fl}
	tfPainter := fluent.TextFieldPainter{Theme: fl}
	cbPainter := fluent.CheckboxPainter{Theme: fl}

	// Single crisp Windows-style command bar above the main content area.
	commandBar := primitives.HBox(
		primitives.Box(
			c.registerTextField(
				textfield.New(
					textfield.Placeholder("TV IP (e.g. 192.168.1.10)"),
					textfield.ValueSignal(c.hostSig),
					textfield.PainterOpt(tfPainter),
					textfield.OnSubmit(func(_ string) {
						if !c.client.Connected() {
							c.onConnect()
						}
					}),
				),
				c.hostSig,
			),
		).Width(185),
		button.New(
			button.Text("Detect"),
			button.VariantOpt(button.Outlined),
			button.PainterOpt(btnPainter),
			button.DisabledSignal(c.discoveringSig),
			button.OnClick(c.onDetectTV),
		),
		button.New(
			button.TextSignal(c.connectBtnTextSig),
			button.VariantOpt(button.Filled),
			button.PainterOpt(btnPainter),
			button.DisabledSignal(c.busySig),
			button.OnClick(c.onToggleConnect),
		),
		button.New(
			button.Text("Probe"),
			button.VariantOpt(button.Tonal),
			button.PainterOpt(btnPainter),
			button.DisabledSignal(c.disconnectedSig),
			button.OnClick(c.onProbeAll),
		),
		primitives.Expanded(primitives.HBox()),
		checkbox.New(
			checkbox.LabelOpt("Read-Only"),
			checkbox.CheckedSignal(c.readOnlySig),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(ro bool) {
				if ro {
					c.readOnlyBadgeSig.Set("Read-Only")
					c.setStatus("Read-Only mode enabled — writes are locked.")
				} else {
					c.readOnlyBadgeSig.Set("Edit Mode")
					c.setStatus("Edit mode enabled — controls unlocked.")
				}
			}),
		),
		checkbox.New(
			checkbox.LabelOpt("Auto-Apply"),
			checkbox.CheckedSignal(c.autoApplySig),
			checkbox.DisabledFn(c.isWriteLocked),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(on bool) {
				if on {
					c.setStatus("Auto-Apply enabled — changes are sent to the TV automatically.")
				} else {
					c.setStatus("Auto-Apply disabled — click Apply to send changes.")
				}
			}),
		),
	).PaddingXY(20, 10).Gap(10).CrossAlign(primitives.CrossAxisCenter).Background(fl.Colors.SurfaceSecondary).BorderStyle(1, fl.Colors.StrokeDefault)

	// Left Navigation Rail (Windows 11 NavigationView style)
	sidebar := c.buildHDMISidebar(fl)

	// Windows 11 Settings-style page header
	detailHeader := primitives.VBox(
		primitives.Text("").
			ContentSignal(c.portTitleSig).
			FontSize(20).
			Bold().
			Color(fl.Colors.OnSurface),
		primitives.Text("").
			ContentSignal(c.modeSubtitleSig).
			FontSize(12).
			Color(fl.Colors.OnSurfaceSecond),
	).PaddingXY(20, 12).Gap(2).Background(fl.Colors.Surface)

	// Build both Simple Mode and Advanced Mode views and mount the active one.
	advancedTabs := tabview.New(
		[]tabview.Tab{
			{Label: "Overview & Probe", Content: c.buildProbeTab(fl)},
			{Label: "Input & Presets", Content: c.buildInputSettingsTab(fl)},
			{Label: "Brightness", Content: c.buildBrightnessTab(fl)},
			{Label: "Color", Content: c.buildColorTab(fl)},
			{Label: "Clarity & AI", Content: c.buildClarityAndAITab(fl)},
		},
		tabview.PositionOpt(tabview.Top),
		tabview.PainterOpt(fluent.TabViewPainter{Theme: fl}),
	)
	simpleView := c.buildSimpleView(fl)

	var initialContent widget.Widget = advancedTabs
	if c.cfg.SimpleMode {
		initialContent = simpleView
	}
	mainContentBox := primitives.VBox(
		primitives.Expanded(initialContent),
	).CrossAlign(primitives.CrossAxisStretch).Background(fl.Colors.Surface)

	c.mu.Lock()
	c.uiTheme = fl
	c.simpleView = simpleView
	c.advancedView = advancedTabs
	c.mainContentBox = mainContentBox
	c.mu.Unlock()

	rightPane := primitives.VBox(
		commandBar,
		detailHeader,
		primitives.Expanded(mainContentBox),
	).CrossAlign(primitives.CrossAxisStretch).Background(fl.Colors.Surface)

	body := primitives.HBox(
		sidebar,
		primitives.Expanded(rightPane),
	).CrossAlign(primitives.CrossAxisStretch).Background(fl.Colors.Surface)

	// Classic Windows bottom status bar
	statusBar := primitives.HBox(
		primitives.Expanded(
			primitives.Text("").
				ContentSignal(c.statusSig).
				FontSize(11).
				Color(fl.Colors.OnSurfaceSecond),
		),
		primitives.Text("").
			ContentSignal(c.readOnlyBadgeSig).
			FontSize(11).
			Bold().
			Color(fl.Colors.OnSurfaceSecond),
		primitives.Text("·").
			FontSize(11).
			Color(fl.Colors.OnSurfaceSecond),
		primitives.Text("").
			ContentSignal(c.connectionBadgeSig).
			FontSize(11).
			Bold().
			Color(fl.Colors.Accent),
	).PaddingXY(16, 6).Gap(8).CrossAlign(primitives.CrossAxisCenter).Background(fl.Colors.SurfaceSecondary).BorderStyle(1, fl.Colors.StrokeDefault)

	return primitives.VBox(
		primitives.Expanded(body),
		statusBar,
	).CrossAlign(primitives.CrossAxisStretch).Background(fl.Colors.Surface)
}

func (c *Controller) buildHDMISidebar(fl *fluent.Theme) widget.Widget {
	btnPainter := fluent.ButtonPainter{Theme: fl}

	children := []widget.Widget{
		primitives.VBox(
			primitives.Text("OLED Control").
				FontSize(18).
				Bold().
				Color(fl.Colors.OnSurface),
			primitives.Text("LG webOS TV Manager").
				FontSize(11).
				Color(fl.Colors.OnSurfaceSecond),
		).Gap(2),
		c.divider(fl),
		primitives.Text("VIEW MODE").
			FontSize(10).
			Bold().
			Color(fl.Colors.OnSurfaceSecond),
		radio.NewGroup(
			radio.Items(
				radio.ItemDef{Value: "simple", Label: "Simple"},
				radio.ItemDef{Value: "advanced", Label: "Advanced"},
			),
			radio.SelectedSignal(c.uiModeSig),
			radio.DirectionOpt(radio.Horizontal),
			radio.GroupPainter(fluent.RadioPainter{Theme: fl}),
			radio.OnChange(func(val string) {
				c.setUIMode(val)
			}),
		),
		c.divider(fl),
		primitives.Text("HDMI INPUTS").
			FontSize(10).
			Bold().
			Color(fl.Colors.OnSurfaceSecond),
	}

	for port := 1; port <= 4; port++ {
		p := port
		btn := button.New(
			button.TextSignal(c.hdmiLabels[p-1]),
			button.VariantOpt(button.Tonal),
			button.PainterOpt(btnPainter),
			button.OnClick(func() { c.onSelectPort(p) }),
		)
		children = append(children, btn)
	}

	children = append(children,
		primitives.Text("Click to view · Double-click to switch.").
			FontSize(10).
			Color(fl.Colors.OnSurfaceSecond),
		primitives.Expanded(primitives.HBox()),
		c.divider(fl),
		primitives.Text("TOOLS & DATA").
			FontSize(10).
			Bold().
			Color(fl.Colors.OnSurfaceSecond),
		button.New(
			button.Text("Import Profile JSON"),
			button.VariantOpt(button.Outlined),
			button.PainterOpt(btnPainter),
			button.OnClick(c.onImportProfile),
		),
		button.New(
			button.Text("Export Profile JSON"),
			button.VariantOpt(button.Outlined),
			button.PainterOpt(btnPainter),
			button.OnClick(c.onExportProfile),
		),
		button.New(
			button.Text("Export Diagnostics JSON"),
			button.VariantOpt(button.Tonal),
			button.PainterOpt(btnPainter),
			button.OnClick(c.onExportDiagnostics),
		),
	)

	return primitives.VBox(children...).
		Width(250).
		CrossAlign(primitives.CrossAxisStretch).
		Padding(16).
		Gap(8).
		Background(fl.Colors.SurfaceSecondary).
		BorderStyle(1, fl.Colors.StrokeDefault)
}

func (c *Controller) buildProbeTab(fl *fluent.Theme) widget.Widget {
	tfPainter := fluent.TextFieldPainter{Theme: fl}
	btnPainter := fluent.ButtonPainter{Theme: fl}

	filterBar := primitives.HBox(
		primitives.Box(
			textfield.New(
				textfield.Placeholder("Filter probed settings (e.g. hdmi, picture, hdr, skipped)..."),
				textfield.ValueSignal(c.probeFilterSig),
				textfield.PainterOpt(tfPainter),
				textfield.OnChange(func(query string) {
					c.applyProbeFilter(query)
				}),
			),
		).Width(330),
		primitives.Expanded(
			primitives.Text("").
				ContentSignal(c.probeSummarySig).
				FontSize(12).
				Color(fl.Colors.OnSurfaceSecond),
		),
		button.New(
			button.Text("Export Diagnostics"),
			button.VariantOpt(button.Outlined),
			button.PainterOpt(btnPainter),
			button.OnClick(c.onExportDiagnostics),
		),
	).Gap(10).CrossAlign(primitives.CrossAxisCenter)

	headerRow := primitives.HBox(
		primitives.Box(
			primitives.Text("Category").FontSize(12).Bold().Color(fl.Colors.OnSurfaceSecond),
		).Width(110),
		primitives.Box(
			primitives.Text("Setting / Key").FontSize(12).Bold().Color(fl.Colors.OnSurfaceSecond),
		).Width(250),
		primitives.Expanded(
			primitives.Text("Value").FontSize(12).Bold().Color(fl.Colors.OnSurfaceSecond),
		),
	).PaddingXY(12, 8).Gap(10).Background(fl.Colors.SurfaceSecondary).BorderStyle(1, fl.Colors.StrokeDefault)

	rowsBox := primitives.VBox(
		primitives.Box(
			primitives.Text("Connect to TV to probe all settings (read-only).").
				FontSize(12).
				Color(fl.Colors.OnSurfaceSecond),
		).Padding(12),
	).
		CrossAlign(primitives.CrossAxisStretch).
		Background(fl.Colors.SurfaceSecondary)

	scroll := scrollview.New(
		rowsBox,
		scrollview.PainterOpt(fluent.ScrollbarPainter{Theme: fl}),
	)

	c.mu.Lock()
	c.probeTheme = fl
	c.probeRowsBox = rowsBox
	c.probeScroll = scroll
	c.mu.Unlock()

	return primitives.VBox(
		filterBar,
		headerRow,
		primitives.Expanded(scroll),
	).CrossAlign(primitives.CrossAxisStretch).PaddingXY(20, 14).Gap(8).Background(fl.Colors.Surface)
}

func (c *Controller) buildInputSettingsTab(fl *fluent.Theme) widget.Widget {
	btnPainter := fluent.ButtonPainter{Theme: fl}
	tfPainter := fluent.TextFieldPainter{Theme: fl}
	cbPainter := fluent.CheckboxPainter{Theme: fl}
	ddPainter := fluent.DropdownPainter{Theme: fl}

	hasNoPresets := func() bool {
		return len(c.presetNamesSig.Get()) == 0
	}

	// Build a clean 3-column grid of target picture mode checkboxes.
	modeRows := make([]widget.Widget, 0, (len(presetTargetModes)+2)/3)
	for i := 0; i < len(presetTargetModes); i += 3 {
		var rowCells []widget.Widget
		for j := i; j < i+3 && j < len(presetTargetModes); j++ {
			m := presetTargetModes[j]
			sig := c.presetModeSigs[m.Value]
			rowCells = append(rowCells,
				primitives.Box(
					checkbox.New(
						checkbox.LabelOpt(m.Label),
						checkbox.CheckedSignal(sig),
						checkbox.PainterOpt(cbPainter),
					),
				).Width(185),
			)
		}
		modeRows = append(modeRows, primitives.HBox(rowCells...).Gap(8).CrossAlign(primitives.CrossAxisCenter))
	}

	presetsCard := c.cardBox(fl,
		c.sectionTitle(fl, "Saved Presets (Input + SDR / HDR Picture)"),
		primitives.Text("Save your settings as a preset, then optionally check picture modes below to apply your preset to all selected modes.").
			FontSize(12).
			Color(fl.Colors.OnSurfaceSecond),
		primitives.HBox(
			primitives.Box(
				c.registerDropdown(
					dropdown.New(
						dropdown.Placeholder("No saved presets yet"),
						dropdown.ItemsSignal(c.presetNamesSig),
						dropdown.SelectedSignal(c.presetIdxSig),
						dropdown.DisabledFn(hasNoPresets),
						dropdown.PainterOpt(ddPainter),
						dropdown.OnChange(func(index int, _ string) {
							c.onSelectPreset(index)
						}),
					),
					c.presetIdxSig,
				),
			).Width(250),
			primitives.Box(
				c.registerTextField(
					textfield.New(
						textfield.Placeholder("Preset name (e.g. My PC)"),
						textfield.ValueSignal(c.presetNameSig),
						textfield.PainterOpt(tfPainter),
					),
					c.presetNameSig,
				),
			).Width(240),
		).Gap(12).CrossAlign(primitives.CrossAxisCenter),
		primitives.HBox(
			primitives.Text("Edit Range:").FontSize(13).Bold().Color(fl.Colors.OnSurface),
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
		primitives.Text("Target Picture Modes (leave unchecked to apply to current mode only):").
			FontSize(12).
			Bold().
			Color(fl.Colors.OnSurface),
		primitives.VBox(modeRows...).Gap(6),
		primitives.HBox(
			button.New(
				button.Text("Apply Preset"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledFn(func() bool { return c.isWriteLocked() || hasNoPresets() }),
				button.OnClick(c.onApplyPreset),
			),
			button.New(
				button.Text("Save Preset"),
				button.VariantOpt(button.Tonal),
				button.PainterOpt(btnPainter),
				button.OnClick(c.onSavePreset),
			),
			button.New(
				button.Text("Delete Preset"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.DisabledFn(hasNoPresets),
				button.OnClick(c.onDeletePreset),
			),
			button.New(
				button.Text("Clear Modes"),
				button.VariantOpt(button.Outlined),
				button.PainterOpt(btnPainter),
				button.OnClick(c.onClearTargetModes),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	)

	pictureModeCard := c.buildPictureModeCard(fl)

	iconLabels := make([]string, len(webos.InputIconPresets))
	for i, p := range webos.InputIconPresets {
		iconLabels[i] = p.DisplayName
	}

	deviceInfoCard := c.cardBox(fl,
		c.sectionTitle(fl, "Input Icon & Label (PC Mode)"),
		primitives.Text("Setting the icon to PC (4:4:4) enables 4:4:4 chroma and low-latency PC Mode on LG OLED C2.").
			FontSize(12).
			Color(fl.Colors.OnSurfaceSecond),
		primitives.HBox(
			primitives.Box(
				c.registerDropdown(
					dropdown.New(
						dropdown.Items(iconLabels...),
						dropdown.SelectedSignal(c.iconIdxSig),
						dropdown.DisabledFn(c.isWriteLocked),
						dropdown.PainterOpt(ddPainter),
						dropdown.OnChange(func(index int, _ string) {
							if index >= 0 && index < len(webos.InputIconPresets) {
								c.labelSig.Set(webos.InputIconPresets[index].DefaultLabel)
								c.syncWidgetsFromSignals()
								c.scheduleAutoApply("device_info", 80*time.Millisecond, c.onApplyDeviceInfo)
							}
						}),
					),
					c.iconIdxSig,
				),
			).Width(250),
			primitives.Box(
				c.registerTextField(
					textfield.New(
						textfield.Placeholder("Custom input label"),
						textfield.ValueSignal(c.labelSig),
						textfield.DisabledFn(c.isWriteLocked),
						textfield.PainterOpt(tfPainter),
					),
					c.labelSig,
				),
			).Width(240),
		).Gap(12).CrossAlign(primitives.CrossAxisCenter),
		primitives.HBox(
			button.New(
				button.Text("Apply Icon & Label"),
				button.VariantOpt(button.Tonal),
				button.PainterOpt(btnPainter),
				button.DisabledFn(c.isWriteLocked),
				button.OnClick(c.onApplyDeviceInfo),
			),
		).Gap(10).CrossAlign(primitives.CrossAxisCenter),
	)

	hdmiCard := c.cardBox(fl,
		c.sectionTitle(fl, "HDMI Signal & Gaming"),
		checkbox.New(
			checkbox.LabelOpt("HDMI Deep Color (4K / HDR)"),
			checkbox.CheckedSignal(c.deepColorSig),
			checkbox.DisabledFn(c.isWriteLocked),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(_ bool) {
				c.scheduleAutoApply("hdmi", 80*time.Millisecond, c.onApplyHDMISettings)
			}),
		),
		checkbox.New(
			checkbox.LabelOpt("HDMI PC Mode"),
			checkbox.CheckedSignal(c.pcModeSig),
			checkbox.DisabledFn(c.isWriteLocked),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(_ bool) {
				c.scheduleAutoApply("hdmi", 80*time.Millisecond, c.onApplyHDMISettings)
			}),
		),
		checkbox.New(
			checkbox.LabelOpt("Game Optimizer"),
			checkbox.CheckedSignal(c.gameOptimizerSig),
			checkbox.DisabledFn(c.isWriteLocked),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(_ bool) {
				c.scheduleAutoApply("hdmi", 80*time.Millisecond, c.onApplyHDMISettings)
			}),
		),
		checkbox.New(
			checkbox.LabelOpt("Instant Game Response (VRR / G-Sync / ALLM)"),
			checkbox.CheckedSignal(c.instantGameRespSig),
			checkbox.DisabledFn(c.isWriteLocked),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(_ bool) {
				c.scheduleAutoApply("hdmi", 80*time.Millisecond, c.onApplyHDMISettings)
			}),
		),
		checkbox.New(
			checkbox.LabelOpt("AMD FreeSync Premium"),
			checkbox.CheckedSignal(c.freeSyncSig),
			checkbox.DisabledFn(c.isWriteLocked),
			checkbox.PainterOpt(cbPainter),
			checkbox.OnToggle(func(checked bool) {
				if checked {
					c.deepColorSig.Set(true)
					c.gameOptimizerSig.Set(true)
					c.requestRedraw()
				}
				c.scheduleAutoApply("hdmi", 80*time.Millisecond, c.onApplyHDMISettings)
			}),
		),
		primitives.HBox(
			button.New(
				button.Text("Apply HDMI Settings"),
				button.VariantOpt(button.Filled),
				button.PainterOpt(btnPainter),
				button.DisabledFn(c.isWriteLocked),
				button.OnClick(c.onApplyHDMISettings),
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

	content := primitives.VBox(presetsCard, pictureModeCard, deviceInfoCard, hdmiCard).
		CrossAlign(primitives.CrossAxisStretch).
		Padding(16).
		Gap(14).
		Background(fl.Colors.Surface)

	return scrollview.New(content, scrollview.PainterOpt(fluent.ScrollbarPainter{Theme: fl}))
}

func (c *Controller) cardBox(fl *fluent.Theme, children ...widget.Widget) *primitives.BoxWidget {
	return primitives.VBox(children...).
		Padding(16).
		Gap(12).
		Background(fl.Colors.SurfaceSecondary).
		Rounded(8).
		BorderStyle(1, fl.Colors.StrokeDefault)
}

func (c *Controller) sectionTitle(fl *fluent.Theme, title string) *primitives.TextWidget {
	return primitives.Text(title).
		FontSize(14).
		Bold().
		Color(fl.Colors.OnSurface)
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

func (c *Controller) onDetectTV() {
	if c.discoveringSig.Get() {
		return
	}
	c.discoveringSig.Set(true)
	c.setStatus("Scanning local network for LG webOS TVs (SSDP)...")

	go func() {
		defer func() {
			c.discoveringSig.Set(false)
			c.requestRedraw()
		}()

		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()

		tvs, err := webos.DiscoverTVs(ctx, 3*time.Second)
		if err != nil {
			c.setStatus("TV auto-detect failed: " + err.Error())
			return
		}
		if len(tvs) == 0 {
			c.setStatus("No LG webOS TV found on network. Make sure the TV is powered on and on the same LAN.")
			return
		}

		c.hostSig.Set(tvs[0].Host)
		c.syncWidgetsFromSignals()
		if len(tvs) == 1 {
			c.setStatus(fmt.Sprintf("Detected %s — click Connect to probe.", tvs[0].DisplayLabel()))
			return
		}

		labels := make([]string, len(tvs))
		for i, tv := range tvs {
			labels[i] = tv.DisplayLabel()
		}
		c.setStatus(fmt.Sprintf("Detected %d LG TVs (selected %s): %s", len(tvs), tvs[0].Host, strings.Join(labels, "; ")))
	}()
}

func (c *Controller) onToggleConnect() {
	if c.client.Connected() {
		c.onDisconnect()
		return
	}
	c.onConnect()
}

func (c *Controller) onConnect() {
	host := strings.TrimSpace(c.hostSig.Get())
	if host == "" {
		c.setStatus("Please enter your LG OLED C2 IP address or click Detect.")
		return
	}
	if c.busySig.Get() {
		return
	}

	c.busySig.Set(true)
	c.connectBtnTextSig.Set("Connecting...")
	c.connectionBadgeSig.Set("Connecting...")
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
			c.connectBtnTextSig.Set("Connect")
			c.connectionBadgeSig.Set("Offline")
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
		c.connectBtnTextSig.Set("Disconnect")
		c.connectionBadgeSig.Set("Connected")
		c.setStatus(fmt.Sprintf("Connected to %s — probing all settings (read-only)...", host))
		c.probeAllFromTV()
	}()
}

func (c *Controller) onDisconnect() {
	_ = c.client.Close()
	c.disconnectedSig.Set(true)
	c.connectBtnTextSig.Set("Connect")
	c.connectionBadgeSig.Set("Offline")
	c.setStatus("Disconnected.")
}

func (c *Controller) onProbeAll() {
	if !c.client.Connected() {
		return
	}
	c.setStatus("Probing all TV settings (read-only)...")
	go c.probeAllFromTV()
}

func (c *Controller) onSelectPort(port int) {
	if port < 1 || port > 4 {
		return
	}

	now := time.Now()
	c.mu.Lock()
	isDoubleClick := c.lastPortClick == port && now.Sub(c.lastPortClickAt) <= 450*time.Millisecond
	if isDoubleClick {
		c.lastPortClick = 0
		c.lastPortClickAt = time.Time{}
	} else {
		c.lastPortClick = port
		c.lastPortClickAt = now
	}
	c.cfg.SelectedHDMI = port
	c.mu.Unlock()

	c.selectedPortSig.Set(port)
	c.saveConfig()
	c.syncSelectedPortUI(port)

	if isDoubleClick && c.client.Connected() {
		if c.readOnlySig.Get() {
			c.setStatus("Read-Only mode — uncheck Read-Only to switch TV input.")
			return
		}
		c.onSwitchInput()
	}
}

func (c *Controller) probeAllFromTV() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	res, err := c.client.ProbeAllSettings(ctx)
	if err != nil {
		c.setStatus("Probe failed: " + err.Error())
		return
	}

	c.mu.Lock()
	c.inputsByID = make(map[string]webos.ExternalInput, len(res.ExternalInputs))
	for _, in := range res.ExternalInputs {
		c.inputsByID[in.ID] = in
	}
	c.hdmiSettings = res.HDMISettings
	c.activeInput = res.ActiveInput
	c.mu.Unlock()

	// Update sidebar labels with real TV names and active indicator.
	for port := 1; port <= 4; port++ {
		id := fmt.Sprintf("HDMI_%d", port)
		label := fmt.Sprintf("HDMI %d", port)
		if ext, ok := c.inputsByID[id]; ok && ext.Label != "" && !strings.EqualFold(ext.Label, label) {
			label = fmt.Sprintf("HDMI %d — %s", port, ext.Label)
		}
		if res.ActiveInput == id {
			label += " [Active]"
		}
		c.hdmiLabels[port-1].Set(label)
	}

	c.pic.applyFrom(res.Picture)
	c.syncSelectedPortUI(c.selectedPort())
	c.updateProbeReadout(res)

	modeNote := "Read-Only"
	if !c.readOnlySig.Get() {
		modeNote = "Edit Mode"
	}
	c.setStatus(fmt.Sprintf("Probed %d settings (%d skipped by TV). Active: %s [%s]",
		len(res.Entries)-len(res.Unsupported), len(res.Unsupported), valueOrDash(res.ActiveInput), modeNote))
}

func (c *Controller) syncSelectedPortUI(port int) {
	id := fmt.Sprintf("HDMI_%d", port)

	c.mu.Lock()
	ext, hasExt := c.inputsByID[id]
	hs, hasHS := c.hdmiSettings[port]
	active := c.activeInput
	c.mu.Unlock()

	title := fmt.Sprintf("HDMI %d", port)
	if hasExt && ext.Label != "" && !strings.EqualFold(ext.Label, title) {
		title = fmt.Sprintf("HDMI %d — %s", port, ext.Label)
	}
	if active == id {
		title += " (Active on TV)"
	}
	c.portTitleSig.Set(title)

	if hasExt {
		if ext.Label != "" {
			c.labelSig.Set(ext.Label)
		}
		iconBase := strings.ToLower(webos.IconName(ext.Icon))
		for i, preset := range webos.InputIconPresets {
			if strings.ToLower(preset.ID) == iconBase {
				c.iconIdxSig.Set(i)
				break
			}
		}
	}

	if hasHS {
		c.deepColorSig.Set(hs.UHDDeepColor)
		c.pcModeSig.Set(hs.HDMIPCMode)
		c.gameOptimizerSig.Set(hs.GameOptimizer)
		c.instantGameRespSig.Set(hs.InstantGameResponse)
		c.freeSyncSig.Set(hs.FreeSyncOLED)
	}

	c.syncWidgetsFromSignals()
}

func (c *Controller) updateProbeReadout(res webos.ProbeResult) {
	rows := make([]probeRow, 0, len(res.ExternalInputs)+len(res.Entries)+2)

	rows = append(rows, probeRow{
		Category:  "tv",
		Key:       "activeInput",
		Value:     valueOrDash(res.ActiveInput),
		Supported: true,
	})

	for _, ext := range res.ExternalInputs {
		connText := "disconnected"
		if ext.Connected {
			connText = "connected"
		}
		iconName := webos.IconName(ext.Icon)
		if iconName == "" {
			iconName = ext.Icon
		}
		rows = append(rows, probeRow{
			Category:  "input",
			Key:       ext.ID,
			Value:     fmt.Sprintf("%s  (icon: %s, %s)", ext.Label, iconName, connText),
			Supported: true,
		})
	}

	// Supported settings first, then firmware-skipped keys at the bottom.
	var skipped []probeRow
	for _, e := range res.Entries {
		r := probeRow{
			Category:  e.Category,
			Key:       e.Key,
			Value:     e.Value,
			Supported: e.Supported,
		}
		if e.Supported {
			rows = append(rows, r)
		} else {
			r.Category = "skipped"
			r.Key = e.Category + "." + e.Key
			skipped = append(skipped, r)
		}
	}
	rows = append(rows, skipped...)

	c.mu.Lock()
	c.allProbeRows = rows
	c.mu.Unlock()

	c.applyProbeFilter(c.probeFilterSig.Get())
}

func (c *Controller) applyProbeFilter(query string) {
	q := strings.ToLower(strings.TrimSpace(query))

	c.mu.Lock()
	total := len(c.allProbeRows)
	filtered := make([]probeRow, 0, total)
	for _, r := range c.allProbeRows {
		if q == "" ||
			strings.Contains(strings.ToLower(r.Category), q) ||
			strings.Contains(strings.ToLower(r.Key), q) ||
			strings.Contains(strings.ToLower(r.Value), q) {
			filtered = append(filtered, r)
		}
	}
	rowsBox := c.probeRowsBox
	probeScroll := c.probeScroll
	fl := c.probeTheme
	c.mu.Unlock()

	if rowsBox != nil && fl != nil {
		rowsBox.ClearChildren()
		for i, row := range filtered {
			catColor := fl.Colors.Accent
			valColor := fl.Colors.OnSurface
			if !row.Supported {
				catColor = fl.Colors.OnSurfaceSecond
				valColor = fl.Colors.OnSurfaceSecond
			}
			rowBG := fl.Colors.SurfaceSecondary
			if i%2 == 1 {
				rowBG = fl.Colors.Surface
			}
			rowWidget := primitives.HBox(
				primitives.Box(
					primitives.Text(row.Category).FontSize(12).Bold().Color(catColor),
				).Width(110),
				primitives.Box(
					primitives.Text(row.Key).FontSize(12).Color(fl.Colors.OnSurface),
				).Width(250),
				primitives.Expanded(
					primitives.Text(row.Value).FontSize(12).Color(valColor),
				),
			).PaddingXY(12, 7).Gap(10).CrossAlign(primitives.CrossAxisCenter).Background(rowBG)
			rowsBox.AddChild(rowWidget)
		}
		if probeScroll != nil {
			probeScroll.SetNeedsRedraw(true)
		}
	}

	if total == 0 {
		c.probeSummarySig.Set("Connect to TV to probe all settings (read-only).")
	} else if q == "" {
		c.probeSummarySig.Set(fmt.Sprintf("Showing all %d probed items", total))
	} else {
		c.probeSummarySig.Set(fmt.Sprintf("Showing %d of %d probed items", len(filtered), total))
	}
	c.requestRedraw()
}

func (c *Controller) onSwitchInput() {
	if c.isWriteLocked() {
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
		c.setStatus(fmt.Sprintf("Switched TV to %s. Re-probing...", inputID))
		c.probeAllFromTV()
	}()
}

func (c *Controller) onApplyDeviceInfo() {
	if c.isWriteLocked() {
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
		c.probeAllFromTV()
	}()
}

func (c *Controller) onApplyHDMISettings() {
	if c.isWriteLocked() {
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
		c.probeAllFromTV()
	}()
}

func presetNames(presets []config.InputPreset) []string {
	names := make([]string, len(presets))
	for i, p := range presets {
		names[i] = p.Name
	}
	return names
}

func (c *Controller) onSelectPreset(index int) {
	if c.syncingUI.Load() {
		return
	}
	c.loadPresetIntoUI(index, c.presetRangeSig.Get())
}

func (c *Controller) onSelectPresetRange(rangeVal string) {
	if c.syncingUI.Load() {
		return
	}
	c.loadPresetIntoUI(c.presetIdxSig.Get(), rangeVal)
}

func (c *Controller) loadPresetIntoUI(index int, rangeVal string) {
	c.mu.Lock()
	if index < 0 || index >= len(c.cfg.Presets) {
		c.mu.Unlock()
		return
	}
	p := c.cfg.Presets[index]
	c.mu.Unlock()

	if !strings.EqualFold(rangeVal, "hdr") {
		rangeVal = "sdr"
	}

	c.presetNameSig.Set(p.Name)
	if p.Label != "" {
		c.labelSig.Set(p.Label)
	}
	if p.Icon != "" {
		iconBase := strings.ToLower(webos.IconName(p.Icon))
		for i, preset := range webos.InputIconPresets {
			if strings.ToLower(preset.ID) == iconBase {
				c.iconIdxSig.Set(i)
				break
			}
		}
	}
	c.deepColorSig.Set(p.UHDDeepColor)
	c.pcModeSig.Set(p.HDMIPCMode)
	c.gameOptimizerSig.Set(p.GameOptimizer)
	c.instantGameRespSig.Set(p.InstantGameResponse)
	c.freeSyncSig.Set(p.FreeSyncOLED)

	// Load full SDR or HDR Brightness, Color, Clarity/AI, and Picture Mode into all tabs.
	c.pic.applyFrom(p.PictureForRange(rangeVal))
	c.syncWidgetsFromSignals()
	c.setStatus(fmt.Sprintf("Loaded preset %q (%s) into Input, Brightness, Color, and Clarity/AI tabs.", p.Name, strings.ToUpper(rangeVal)))
}

func (c *Controller) currentInputPreset(name string) config.InputPreset {
	name = strings.TrimSpace(name)
	rangeVal := c.presetRangeSig.Get()
	if !strings.EqualFold(rangeVal, "hdr") {
		rangeVal = "sdr"
	}

	// Preserve the other dynamic range (SDR or HDR) from an existing preset with
	// the same name (or the currently selected preset) when saving.
	var base config.InputPreset
	c.mu.Lock()
	found := false
	for _, existing := range c.cfg.Presets {
		if strings.EqualFold(existing.Name, name) {
			base = existing
			found = true
			break
		}
	}
	if !found {
		if idx := c.presetIdxSig.Get(); idx >= 0 && idx < len(c.cfg.Presets) {
			base = c.cfg.Presets[idx]
		}
	}
	c.mu.Unlock()

	idx := c.iconIdxSig.Get()
	icon := "pc"
	if idx >= 0 && idx < len(webos.InputIconPresets) {
		icon = webos.InputIconPresets[idx].ID
	}
	label := strings.TrimSpace(c.labelSig.Get())
	if label == "" && idx >= 0 && idx < len(webos.InputIconPresets) {
		label = webos.InputIconPresets[idx].DefaultLabel
	}

	base.Name = name
	base.Icon = icon
	base.Label = label
	base.UHDDeepColor = c.deepColorSig.Get()
	base.HDMIPCMode = c.pcModeSig.Get()
	base.GameOptimizer = c.gameOptimizerSig.Get()
	base.InstantGameResponse = c.instantGameRespSig.Get()
	base.FreeSyncOLED = c.freeSyncSig.Get()
	base.SetPictureForRange(rangeVal, c.pic.snapshot())
	return base
}

func (c *Controller) onSavePreset() {
	name := strings.TrimSpace(c.presetNameSig.Get())
	if name == "" {
		c.setStatus("Enter a preset name before saving.")
		return
	}
	rangeVal := strings.ToUpper(c.presetRangeSig.Get())
	if rangeVal != "HDR" {
		rangeVal = "SDR"
	}
	p := c.currentInputPreset(name)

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
	c.setStatus(fmt.Sprintf("Saved %s settings for preset %q (Input + Brightness/Color/Clarity/AI).", rangeVal, p.Name))
}

func (c *Controller) onDeletePreset() {
	idx := c.presetIdxSig.Get()

	c.mu.Lock()
	if idx < 0 || idx >= len(c.cfg.Presets) {
		c.mu.Unlock()
		return
	}
	removedName := c.cfg.Presets[idx].Name
	c.cfg.DeletePreset(idx)
	nextIdx := idx
	nextName := ""
	if len(c.cfg.Presets) == 0 {
		nextIdx = -1
	} else {
		if nextIdx >= len(c.cfg.Presets) {
			nextIdx = len(c.cfg.Presets) - 1
		}
		nextName = c.cfg.Presets[nextIdx].Name
	}
	names := presetNames(c.cfg.Presets)
	c.mu.Unlock()

	c.saveConfig()
	c.presetNamesSig.Set(names)
	c.presetIdxSig.Set(nextIdx)
	c.presetNameSig.Set(nextName)
	c.rebuildSimplePresets()
	c.syncWidgetsFromSignals()
	c.setStatus(fmt.Sprintf("Deleted preset %q.", removedName))
}

func (c *Controller) onClearTargetModes() {
	for _, m := range presetTargetModes {
		if sig, ok := c.presetModeSigs[m.Value]; ok {
			sig.Set(false)
		}
	}
	c.setStatus("Cleared target picture mode selection.")
}

func (c *Controller) selectedTargetModes() []string {
	var modes []string
	for _, m := range presetTargetModes {
		if sig, ok := c.presetModeSigs[m.Value]; ok && sig.Get() {
			modes = append(modes, m.Value)
		}
	}
	return modes
}

func (c *Controller) onApplyPreset() {
	if c.isWriteLocked() {
		return
	}
	port := c.selectedPort()
	inputID, err := webos.InputID(port)
	if err != nil {
		return
	}
	rangeVal := c.presetRangeSig.Get()
	if !strings.EqualFold(rangeVal, "hdr") {
		rangeVal = "sdr"
	}
	p := c.currentInputPreset(c.presetNameSig.Get())
	targetModes := c.selectedTargetModes()
	presetLabel := p.Name
	if presetLabel == "" {
		presetLabel = "Selected Preset"
	}

	if len(targetModes) > 0 {
		c.setStatus(fmt.Sprintf("Applying preset %q to %d picture mode(s) on %s...", presetLabel, len(targetModes), inputID))
	} else {
		c.setStatus(fmt.Sprintf("Applying preset %q (%s) to %s (Input + Brightness/Color/Clarity/AI)...", presetLabel, strings.ToUpper(rangeVal), inputID))
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if p.Icon != "" || p.Label != "" {
			if err := c.client.SetDeviceInfo(ctx, inputID, p.Icon, p.Label); err != nil {
				c.setStatus("Failed to apply preset icon/label: " + err.Error())
				return
			}
		}
		if err := c.client.SetHDMIInputSettings(ctx, webos.HDMIInputSettings{
			Port:                port,
			UHDDeepColor:        p.UHDDeepColor,
			HDMIPCMode:          p.HDMIPCMode,
			GameOptimizer:       p.GameOptimizer,
			InstantGameResponse: p.InstantGameResponse,
			FreeSyncOLED:        p.FreeSyncOLED,
		}); err != nil {
			c.setStatus("Failed to apply preset HDMI settings: " + err.Error())
			return
		}

		if len(targetModes) == 0 {
			picSettings := p.PictureForRange(rangeVal)
			if err := c.client.SetAllPictureSettings(ctx, picSettings); err != nil {
				c.setStatus("Applied HDMI settings, but failed to apply picture settings: " + err.Error())
				return
			}
			c.setStatus(fmt.Sprintf("Applied preset %q (%s) to %s.", presetLabel, strings.ToUpper(rangeVal), inputID))
			c.probeAllFromTV()
			return
		}

		// Apply preset picture settings to every checked picture mode on this HDMI port.
		tvInputs := []string{fmt.Sprintf("hdmi%d", port)}
		if p.HDMIPCMode || strings.EqualFold(webos.IconName(p.Icon), "pc") {
			tvInputs = append(tvInputs, fmt.Sprintf("hdmi%d_pc", port))
		}

		sdrPic := p.PictureForRange("sdr")
		hdrPic := p.PictureForRange("hdr")
		for _, mode := range targetModes {
			modePic := sdrPic
			lower := strings.ToLower(mode)
			if strings.HasPrefix(lower, "hdr") || strings.HasPrefix(lower, "dolby") {
				modePic = hdrPic
			}
			for _, tvIn := range tvInputs {
				if err := c.client.SetPictureSettingsForMode(ctx, mode, tvIn, modePic); err != nil {
					c.setStatus(fmt.Sprintf("Failed applying preset to %s (%s): %v", mode, tvIn, err))
					return
				}
			}
		}

		// Also apply Aspect Ratio & AI Picture from the active range.
		if err := c.client.SetAspectAndAISettings(ctx, p.PictureForRange(rangeVal)); err != nil {
			c.setStatus("Applied mode picture settings, but failed Aspect/AI: " + err.Error())
			return
		}

		c.setStatus(fmt.Sprintf("Applied preset %q to %d mode(s) on %s (%s).", presetLabel, len(targetModes), inputID, strings.Join(targetModes, ", ")))
		c.probeAllFromTV()
	}()
}

func (c *Controller) onExportProfile() {
	go func() {
		path, ok, err := pickSaveProfilePath("oledcontrol-profile.json")
		if err != nil {
			c.setStatus("Export dialog failed: " + err.Error())
			return
		}
		if !ok || path == "" {
			return
		}

		// Capture the currently edited HDMI port into the snapshot before exporting.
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
		if err := profile.Save(path, p); err != nil {
			c.setStatus("Failed to export profile: " + err.Error())
			return
		}
		c.setStatus(fmt.Sprintf("Exported settings profile to %s.", filepath.Base(path)))
	}()
}

func (c *Controller) onImportProfile() {
	go func() {
		path, ok, err := pickOpenProfilePath()
		if err != nil {
			c.setStatus("Import dialog failed: " + err.Error())
			return
		}
		if !ok || path == "" {
			return
		}

		p, err := profile.Load(path)
		if err != nil {
			c.setStatus("Failed to import profile: " + err.Error())
			return
		}

		c.mu.Lock()
		for _, hp := range p.HDMIInputs {
			if hp.Port < 1 || hp.Port > 4 {
				continue
			}
			id := fmt.Sprintf("HDMI_%d", hp.Port)
			ext := c.inputsByID[id]
			ext.ID = id
			ext.Port = hp.Port
			if hp.Label != "" {
				ext.Label = hp.Label
			}
			if hp.Icon != "" {
				ext.Icon = strings.TrimSuffix(hp.Icon, ".png") + ".png"
			}
			c.inputsByID[id] = ext

			c.hdmiSettings[hp.Port] = webos.HDMIInputSettings{
				Port:                hp.Port,
				UHDDeepColor:        hp.UHDDeepColor,
				HDMIPCMode:          hp.HDMIPCMode,
				GameOptimizer:       hp.GameOptimizer,
				InstantGameResponse: hp.InstantGameResponse,
				FreeSyncOLED:        hp.FreeSyncOLED,
			}
		}
		active := c.activeInput
		c.mu.Unlock()

		for port := 1; port <= 4; port++ {
			id := fmt.Sprintf("HDMI_%d", port)
			label := fmt.Sprintf("HDMI %d", port)
			c.mu.Lock()
			ext, hasExt := c.inputsByID[id]
			c.mu.Unlock()
			if hasExt && ext.Label != "" && !strings.EqualFold(ext.Label, label) {
				label = fmt.Sprintf("HDMI %d — %s", port, ext.Label)
			}
			if active == id {
				label += " [Active]"
			}
			c.hdmiLabels[port-1].Set(label)
		}

		c.pic.applyFrom(p.Picture)
		c.selectedPortSig.Set(p.SelectedHDMI)
		c.syncSelectedPortUI(p.SelectedHDMI)

		// If read-only or disconnected, load into UI without writing to the TV.
		if c.isWriteLocked() {
			c.setStatus(fmt.Sprintf("Imported %s into UI (Read-Only — uncheck Read-Only and click Apply to write to TV).", filepath.Base(path)))
			return
		}

		// Connected & Edit mode unlocked: apply imported settings to the TV.
		c.setStatus(fmt.Sprintf("Applying imported profile %s to TV...", filepath.Base(path)))
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		for _, hp := range p.HDMIInputs {
			if hp.Port < 1 || hp.Port > 4 {
				continue
			}
			id := fmt.Sprintf("HDMI_%d", hp.Port)
			if hp.Icon != "" || hp.Label != "" {
				icon := hp.Icon
				if icon == "" {
					icon = id
				}
				label := hp.Label
				if label == "" {
					label = fmt.Sprintf("HDMI %d", hp.Port)
				}
				if err := c.client.SetDeviceInfo(ctx, id, icon, label); err != nil {
					c.setStatus(fmt.Sprintf("Imported UI, but failed to set %s icon/label: %v", id, err))
					return
				}
			}
			if err := c.client.SetHDMIInputSettings(ctx, webos.HDMIInputSettings{
				Port:                hp.Port,
				UHDDeepColor:        hp.UHDDeepColor,
				HDMIPCMode:          hp.HDMIPCMode,
				GameOptimizer:       hp.GameOptimizer,
				InstantGameResponse: hp.InstantGameResponse,
				FreeSyncOLED:        hp.FreeSyncOLED,
			}); err != nil {
				c.setStatus(fmt.Sprintf("Imported UI, but failed to apply HDMI %d settings: %v", hp.Port, err))
				return
			}
		}

		if err := c.client.SetAllPictureSettings(ctx, p.Picture); err != nil {
			c.setStatus(fmt.Sprintf("Imported HDMI settings, but failed to apply picture settings: %v", err))
			return
		}

		c.setStatus(fmt.Sprintf("Imported and applied %s to TV.", filepath.Base(path)))
		c.probeAllFromTV()
	}()
}

func valueOrDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}
