package app

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/egoist/mygo"
	"github.com/inficonnect/inficonnect/app/sysproxy"
	"github.com/inficonnect/inficonnect/core"
)

type testMemSecrets struct {
	m map[string][]byte
}

func (s *testMemSecrets) Set(k string, v []byte) error {
	s.m[k] = append([]byte(nil), v...)
	return nil
}

func (s *testMemSecrets) Get(k string) ([]byte, error) {
	v, ok := s.m[k]
	if !ok {
		return nil, os.ErrNotExist
	}
	return append([]byte(nil), v...), nil
}

func (s *testMemSecrets) Delete(k string) error {
	delete(s.m, k)
	return nil
}

func containsHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

var leakedEnglishTokens = []string{
	"Disconnected",
	"Connected",
	"Connecting",
	"Auth Required",
	"Reconnecting",
	"Disconnecting",
	"Connection Error",
	"Error •",
	"active tunnels",
	"Connections Active",
	"No Profiles Configured",
	"Disconnect",
	"System Proxy",
	"Copy HTTP Proxy",
	"Copy SOCKS5 Proxy",
	"Copy Local Proxy",
	"Open InfiConnect",
	"Quit InfiConnect",
	"Import ZJU-Connect",
	"Export Sanitized Logs",
	"All Files",
	"Log Text",
	"Sign-In",
}

func assertNoEnglishLeakage(t *testing.T, label, got string) {
	t.Helper()
	for _, tok := range leakedEnglishTokens {
		if strings.Contains(got, tok) {
			t.Errorf("%s (%q) leaked English token %q in zh-CN", label, got, tok)
		}
	}
}

func TestLanguageNormalizationAndMyGoLocaleTag(t *testing.T) {
	cases := []struct {
		in       string
		wantLang string
		wantTag  string
	}{
		{"", langZhCN, "zh-Hans"},
		{"zh-CN", langZhCN, "zh-Hans"},
		{"zh-Hans", langZhCN, "zh-Hans"},
		{"en", langEn, "en"},
		{"EN", langEn, "en"},
		{"en-US", langEn, "en"},
		{"en_GB", langEn, "en"},
		{"fr", langZhCN, "zh-Hans"},
	}
	for _, tc := range cases {
		if got := normalizeLanguage(tc.in); got != tc.wantLang {
			t.Errorf("normalizeLanguage(%q) = %q, want %q", tc.in, got, tc.wantLang)
		}
		if got := mygoLocaleTag(tc.in); got != tc.wantTag {
			t.Errorf("mygoLocaleTag(%q) = %q, want %q", tc.in, got, tc.wantTag)
		}
	}
}

func TestAllStatesAndProtocolsLocalized(t *testing.T) {
	allStates := []core.State{
		core.StateIdle,
		core.StateConnecting,
		core.StateAuthenticating,
		core.StateConnected,
		core.StateReconnecting,
		core.StateDisconnecting,
		core.StateError,
	}

	zhSeen := make(map[string]core.State, len(allStates))
	enSeen := make(map[string]core.State, len(allStates))

	for _, st := range allStates {
		zh := stateLabel(langZhCN, st)
		if zh == "" || zh == string(st) {
			t.Errorf("zh-CN stateLabel(%q) = %q, expected localized text", st, zh)
		}
		if !containsHan(zh) {
			t.Errorf("zh-CN stateLabel(%q) = %q, expected Chinese characters", st, zh)
		}
		assertNoEnglishLeakage(t, "stateLabel(zh-CN)", zh)
		if prev, dup := zhSeen[zh]; dup {
			t.Errorf("duplicate zh-CN label %q for %q and %q", zh, prev, st)
		}
		zhSeen[zh] = st

		en := stateLabel(langEn, st)
		if en == "" || en == string(st) {
			t.Errorf("en stateLabel(%q) = %q, expected localized text", st, en)
		}
		if containsHan(en) {
			t.Errorf("en stateLabel(%q) = %q, unexpected Chinese characters", st, en)
		}
		if prev, dup := enSeen[en]; dup {
			t.Errorf("duplicate en label %q for %q and %q", en, prev, st)
		}
		enSeen[en] = st
	}

	for _, lang := range []string{langZhCN, langEn} {
		if got := protocolLabel(lang, core.ProtocolEasyConnect); got != "EasyConnect" {
			t.Errorf("protocolLabel(%q, easyconnect) = %q, want EasyConnect", lang, got)
		}
		if got := protocolLabel(lang, core.ProtocolATrust); got != "aTrust" {
			t.Errorf("protocolLabel(%q, atrust) = %q, want aTrust", lang, got)
		}
		if got := protocolLabel(lang, ""); got != "EasyConnect" {
			t.Errorf("protocolLabel(%q, empty) = %q, want EasyConnect", lang, got)
		}
	}
}

func TestExternalLoginWindowTitles(t *testing.T) {
	kinds := []core.ExternalLoginKind{
		core.ExternalLoginCAS,
		core.ExternalLoginOAuth2,
		core.ExternalLoginKind(""),
	}
	for _, kind := range kinds {
		zh := externalLoginWindowTitle(kind, langZhCN)
		if !containsHan(zh) {
			t.Errorf("zh-CN externalLoginWindowTitle(%q) = %q, want Chinese text", kind, zh)
		}
		assertNoEnglishLeakage(t, "externalLoginWindowTitle(zh-CN)", zh)

		en := externalLoginWindowTitle(kind, langEn)
		if containsHan(en) {
			t.Errorf("en externalLoginWindowTitle(%q) = %q, unexpected Chinese text", kind, en)
		}
		if !strings.Contains(en, "Sign-In") {
			t.Errorf("en externalLoginWindowTitle(%q) = %q, want Sign-In", kind, en)
		}
	}
}

func TestDialogMessages_Localization(t *testing.T) {
	zh := messagesForLanguage(langZhCN)
	for name, val := range map[string]string{
		"DialogImportTOMLTitle":    zh.DialogImportTOMLTitle,
		"DialogTOMLFilterName":     zh.DialogTOMLFilterName,
		"DialogAllFilesFilterName": zh.DialogAllFilesFilterName,
		"DialogExportLogsTitle":    zh.DialogExportLogsTitle,
		"DialogLogTextFilterName":  zh.DialogLogTextFilterName,
	} {
		if !containsHan(val) {
			t.Errorf("zh-CN %s = %q, expected Chinese text", name, val)
		}
		assertNoEnglishLeakage(t, name, val)
	}

	en := messagesForLanguage(langEn)
	for name, val := range map[string]string{
		"DialogImportTOMLTitle":    en.DialogImportTOMLTitle,
		"DialogTOMLFilterName":     en.DialogTOMLFilterName,
		"DialogAllFilesFilterName": en.DialogAllFilesFilterName,
		"DialogExportLogsTitle":    en.DialogExportLogsTitle,
		"DialogLogTextFilterName":  en.DialogLogTextFilterName,
	} {
		if val == "" || containsHan(val) {
			t.Errorf("en %s = %q, expected English text without Chinese characters", name, val)
		}
	}
}

func TestFormatTrayStatusLineAndTooltip_AllStates(t *testing.T) {
	cases := []struct {
		name          string
		sessions      []core.StatusSnapshot
		wantZhStatus  string
		wantEnStatus  string
		wantZhTooltip string
		wantEnTooltip string
	}{
		{
			name:          "idle_empty",
			sessions:      nil,
			wantZhStatus:  "未连接",
			wantEnStatus:  "Disconnected",
			wantZhTooltip: "InfiConnect — 未连接",
			wantEnTooltip: "InfiConnect — Disconnected",
		},
		{
			name: "idle_explicit",
			sessions: []core.StatusSnapshot{
				{State: core.StateIdle, ProfileName: "Campus"},
			},
			wantZhStatus:  "未连接",
			wantEnStatus:  "Disconnected",
			wantZhTooltip: "InfiConnect — 未连接",
			wantEnTooltip: "InfiConnect — Disconnected",
		},
		{
			name: "connecting",
			sessions: []core.StatusSnapshot{
				{State: core.StateConnecting, ProfileName: "Campus"},
			},
			wantZhStatus:  "正在连接 • Campus…",
			wantEnStatus:  "Connecting • Campus…",
			wantZhTooltip: "InfiConnect — 正在连接…",
			wantEnTooltip: "InfiConnect — Connecting…",
		},
		{
			name: "authenticating",
			sessions: []core.StatusSnapshot{
				{State: core.StateAuthenticating, ProfileName: "Campus"},
			},
			wantZhStatus:  "等待认证 • Campus…",
			wantEnStatus:  "Auth Required • Campus…",
			wantZhTooltip: "InfiConnect — 等待认证…",
			wantEnTooltip: "InfiConnect — Auth Required…",
		},
		{
			name: "connected_with_ip",
			sessions: []core.StatusSnapshot{
				{State: core.StateConnected, ProfileName: "Campus", VirtualIP: "10.0.0.2"},
			},
			wantZhStatus:  "已连接 • Campus (10.0.0.2)",
			wantEnStatus:  "Connected • Campus (10.0.0.2)",
			wantZhTooltip: "InfiConnect — 已连接 (Campus)",
			wantEnTooltip: "InfiConnect — Connected (Campus)",
		},
		{
			name: "connected_without_ip",
			sessions: []core.StatusSnapshot{
				{State: core.StateConnected, ProfileName: "Campus"},
			},
			wantZhStatus:  "已连接 • Campus",
			wantEnStatus:  "Connected • Campus",
			wantZhTooltip: "InfiConnect — 已连接 (Campus)",
			wantEnTooltip: "InfiConnect — Connected (Campus)",
		},
		{
			name: "connected_multiple",
			sessions: []core.StatusSnapshot{
				{State: core.StateConnected, ProfileName: "Campus", VirtualIP: "10.0.0.2"},
				{State: core.StateConnected, ProfileName: "Lab", VirtualIP: "10.0.1.3"},
			},
			wantZhStatus:  "已连接 • 2 条活跃隧道",
			wantEnStatus:  "Connected • 2 active tunnels",
			wantZhTooltip: "InfiConnect — 2 个连接运行中",
			wantEnTooltip: "InfiConnect — 2 Connections Active",
		},
		{
			name: "reconnecting",
			sessions: []core.StatusSnapshot{
				{State: core.StateReconnecting, ProfileName: "Campus", ReconnectAttempt: 3},
			},
			wantZhStatus:  "正在重连 • Campus (#3)…",
			wantEnStatus:  "Reconnecting • Campus (#3)…",
			wantZhTooltip: "InfiConnect — 正在重连…",
			wantEnTooltip: "InfiConnect — Reconnecting…",
		},
		{
			name: "disconnecting",
			sessions: []core.StatusSnapshot{
				{State: core.StateDisconnecting, ProfileName: "Campus"},
			},
			wantZhStatus:  "正在断开 • Campus…",
			wantEnStatus:  "Disconnecting • Campus…",
			wantZhTooltip: "InfiConnect — 正在断开…",
			wantEnTooltip: "InfiConnect — Disconnecting…",
		},
		{
			name: "error",
			sessions: []core.StatusSnapshot{
				{State: core.StateError, ProfileName: "Campus"},
			},
			wantZhStatus:  "连接出错 • Campus",
			wantEnStatus:  "Error • Campus",
			wantZhTooltip: "InfiConnect — 连接出错",
			wantEnTooltip: "InfiConnect — Connection Error",
		},
		{
			name: "busy_takes_precedence_over_error",
			sessions: []core.StatusSnapshot{
				{State: core.StateError, ProfileName: "Broken"},
				{State: core.StateConnecting, ProfileName: "Campus"},
			},
			wantZhStatus:  "正在连接 • Campus…",
			wantEnStatus:  "Connecting • Campus…",
			wantZhTooltip: "InfiConnect — 正在连接…",
			wantEnTooltip: "InfiConnect — Connecting…",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			zhStatus := formatTrayStatusLine(tc.sessions, langZhCN)
			if zhStatus != tc.wantZhStatus {
				t.Errorf("zh-CN status = %q, want %q", zhStatus, tc.wantZhStatus)
			}
			if !containsHan(zhStatus) {
				t.Errorf("zh-CN status %q missing Chinese characters", zhStatus)
			}
			assertNoEnglishLeakage(t, "zh-CN status", zhStatus)

			enStatus := formatTrayStatusLine(tc.sessions, langEn)
			if enStatus != tc.wantEnStatus {
				t.Errorf("en status = %q, want %q", enStatus, tc.wantEnStatus)
			}
			if containsHan(enStatus) {
				t.Errorf("en status %q contains unexpected Chinese characters", enStatus)
			}

			zhTip := formatTrayTooltip(tc.sessions, langZhCN)
			if zhTip != tc.wantZhTooltip {
				t.Errorf("zh-CN tooltip = %q, want %q", zhTip, tc.wantZhTooltip)
			}
			if !containsHan(zhTip) {
				t.Errorf("zh-CN tooltip %q missing Chinese characters", zhTip)
			}
			assertNoEnglishLeakage(t, "zh-CN tooltip", zhTip)

			enTip := formatTrayTooltip(tc.sessions, langEn)
			if enTip != tc.wantEnTooltip {
				t.Errorf("en tooltip = %q, want %q", enTip, tc.wantEnTooltip)
			}
			if containsHan(enTip) {
				t.Errorf("en tooltip %q contains unexpected Chinese characters", enTip)
			}
		})
	}
}

func TestBuildAppMenu_Localization(t *testing.T) {
	check := func(lang, wantFile, wantImport string) {
		t.Helper()
		m := buildAppMenu(nil, lang)
		items := m.Items()
		if len(items) != 5 {
			t.Fatalf("buildAppMenu(%q) top-level count = %d, want 5", lang, len(items))
		}
		if items[0].Role != mygo.RoleAppMenu {
			t.Errorf("items[0].Role = %q, want %q", items[0].Role, mygo.RoleAppMenu)
		}
		fileItem := items[1]
		if fileItem.Label != wantFile {
			t.Errorf("buildAppMenu(%q) file label = %q, want %q", lang, fileItem.Label, wantFile)
		}
		if len(fileItem.Submenu) != 3 {
			t.Fatalf("buildAppMenu(%q) file submenu count = %d, want 3", lang, len(fileItem.Submenu))
		}
		importItem := fileItem.Submenu[0]
		if importItem.Label != wantImport {
			t.Errorf("buildAppMenu(%q) import label = %q, want %q", lang, importItem.Label, wantImport)
		}
		if importItem.Accelerator != "CmdOrCtrl+I" {
			t.Errorf("buildAppMenu(%q) import accelerator = %q, want CmdOrCtrl+I", lang, importItem.Accelerator)
		}
		if fileItem.Submenu[1].Type != mygo.MenuItemSeparator {
			t.Errorf("buildAppMenu(%q) submenu[1].Type = %q, want separator", lang, fileItem.Submenu[1].Type)
		}
		if fileItem.Submenu[2].Role != mygo.RoleClose {
			t.Errorf("buildAppMenu(%q) submenu[2].Role = %q, want %q", lang, fileItem.Submenu[2].Role, mygo.RoleClose)
		}
		if items[2].Role != mygo.RoleEditMenu || items[3].Role != mygo.RoleViewMenu || items[4].Role != mygo.RoleWindowMenu {
			t.Errorf("unexpected trailing menu roles: %q, %q, %q", items[2].Role, items[3].Role, items[4].Role)
		}

		if lang == langZhCN {
			if !containsHan(fileItem.Label) || !containsHan(importItem.Label) {
				t.Errorf("zh-CN menu labels expected Chinese characters: file=%q import=%q", fileItem.Label, importItem.Label)
			}
			assertNoEnglishLeakage(t, "zh-CN menu file", fileItem.Label)
			assertNoEnglishLeakage(t, "zh-CN menu import", importItem.Label)
		} else {
			if containsHan(fileItem.Label) || containsHan(importItem.Label) {
				t.Errorf("en menu labels unexpected Chinese characters: file=%q import=%q", fileItem.Label, importItem.Label)
			}
		}
	}

	check(langZhCN, "文件", "导入 ZJU-Connect TOML…")
	check(langEn, "File", "Import ZJU-Connect TOML…")
}

func collectMenuLabels(items []*mygo.MenuItem) []string {
	var out []string
	for _, it := range items {
		if it.Type == mygo.MenuItemSeparator {
			continue
		}
		out = append(out, it.Label)
		if len(it.Submenu) > 0 {
			out = append(out, collectMenuLabels(it.Submenu)...)
		}
	}
	return out
}

func TestTrayBuildMenu_Localization(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(dir, &testMemSecrets{m: make(map[string][]byte)})
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	manager := core.NewSessionManager(func() core.Engine {
		return core.NewInProcessEngine(core.InProcessOptions{
			SessionFactory: core.NewLoopbackMockSessionFactory(),
		})
	})
	defer func() { _ = manager.Close() }()
	sp := sysproxy.NewManager(dir)
	svc := NewAppService(manager, store, sp)
	defer svc.close()

	tc := &TrayController{svc: svc}

	// 1. Empty profiles: verify zh-CN and en labels have zero cross-language leakage.
	zhEmpty := collectMenuLabels(tc.buildMenuFor(langZhCN).Items())
	wantZhEmpty := []string{"未连接", "尚未配置连接档案", "系统代理", "打开 InfiConnect", "退出 InfiConnect"}
	if strings.Join(zhEmpty, "|") != strings.Join(wantZhEmpty, "|") {
		t.Errorf("zh-CN empty tray labels = %v, want %v", zhEmpty, wantZhEmpty)
	}
	for _, lbl := range zhEmpty {
		assertNoEnglishLeakage(t, "zh-CN empty tray", lbl)
	}

	enEmpty := collectMenuLabels(tc.buildMenuFor(langEn).Items())
	wantEnEmpty := []string{"Disconnected", "No Profiles Configured", "System Proxy", "Open InfiConnect", "Quit InfiConnect"}
	if strings.Join(enEmpty, "|") != strings.Join(wantEnEmpty, "|") {
		t.Errorf("en empty tray labels = %v, want %v", enEmpty, wantEnEmpty)
	}
	for _, lbl := range enEmpty {
		if containsHan(lbl) {
			t.Errorf("en empty tray label %q contains unexpected Chinese characters", lbl)
		}
	}

	// 2. Add two profiles and connect both via mock engine to exercise connected + multi-session proxy submenu.
	p1, err := store.SaveProfile(SaveProfileInput{
		Profile: core.Profile{
			Name:          "Campus",
			Protocol:      core.ProtocolATrust,
			ServerAddress: "vpn1.example.edu",
			ServerPort:    443,
			SocksBind:     "127.0.0.1:0",
			HTTPBind:      "127.0.0.1:0",
		},
	})
	if err != nil {
		t.Fatalf("SaveProfile p1: %v", err)
	}
	p2, err := store.SaveProfile(SaveProfileInput{
		Profile: core.Profile{
			Name:          "Lab",
			Protocol:      core.ProtocolEasyConnect,
			ServerAddress: "vpn2.example.edu",
			ServerPort:    443,
			SocksBind:     "127.0.0.1:0",
			HTTPBind:      "127.0.0.1:0",
		},
	})
	if err != nil {
		t.Fatalf("SaveProfile p2: %v", err)
	}

	// Disconnected profiles should show formatted protocol names (aTrust / EasyConnect), not raw lowercase.
	zhIdleProfs := strings.Join(collectMenuLabels(tc.buildMenuFor(langZhCN).Items()), "\n")
	if !strings.Contains(zhIdleProfs, "Campus (aTrust)") || !strings.Contains(zhIdleProfs, "Lab (EasyConnect)") {
		t.Errorf("expected formatted protocol names in tray menu, got:\n%s", zhIdleProfs)
	}

	// Connect single profile.
	if err := svc.Connect(context.Background(), p1.ID); err != nil {
		t.Fatalf("Connect p1: %v", err)
	}
	waitForConnected := func(id string) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if manager.Status(id).State == core.StateConnected {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("profile %s did not reach connected state, got %q", id, manager.Status(id).State)
	}
	waitForConnected(p1.ID)

	zhSingle := collectMenuLabels(tc.buildMenuFor(langZhCN).Items())
	zhSingleJoined := strings.Join(zhSingle, "\n")
	for _, want := range []string{"已连接 • Campus", "断开连接", "复制 HTTP 代理 (", "复制 SOCKS5 代理 (", "打开 InfiConnect", "退出 InfiConnect"} {
		if !strings.Contains(zhSingleJoined, want) {
			t.Errorf("zh-CN single-connected tray missing %q:\n%s", want, zhSingleJoined)
		}
	}
	for _, lbl := range zhSingle {
		assertNoEnglishLeakage(t, "zh-CN single-connected tray", lbl)
	}

	enSingle := collectMenuLabels(tc.buildMenuFor(langEn).Items())
	enSingleJoined := strings.Join(enSingle, "\n")
	for _, want := range []string{"Connected • Campus", "Disconnect", "Copy HTTP Proxy (", "Copy SOCKS5 Proxy (", "Open InfiConnect", "Quit InfiConnect"} {
		if !strings.Contains(enSingleJoined, want) {
			t.Errorf("en single-connected tray missing %q:\n%s", want, enSingleJoined)
		}
	}
	for _, lbl := range enSingle {
		if containsHan(lbl) {
			t.Errorf("en single-connected tray label %q contains unexpected Chinese characters", lbl)
		}
	}

	// Connect second profile to verify multi-connection labels ("全部断开 (2)", "复制本地代理").
	if err := svc.Connect(context.Background(), p2.ID); err != nil {
		t.Fatalf("Connect p2: %v", err)
	}
	waitForConnected(p2.ID)

	zhMulti := collectMenuLabels(tc.buildMenuFor(langZhCN).Items())
	zhMultiJoined := strings.Join(zhMulti, "\n")
	for _, want := range []string{"已连接 • 2 条活跃隧道", "全部断开 (2)", "复制本地代理"} {
		if !strings.Contains(zhMultiJoined, want) {
			t.Errorf("zh-CN multi-connected tray missing %q:\n%s", want, zhMultiJoined)
		}
	}
	for _, lbl := range zhMulti {
		assertNoEnglishLeakage(t, "zh-CN multi-connected tray", lbl)
	}

	enMulti := collectMenuLabels(tc.buildMenuFor(langEn).Items())
	enMultiJoined := strings.Join(enMulti, "\n")
	for _, want := range []string{"Connected • 2 active tunnels", "Disconnect All (2)", "Copy Local Proxy"} {
		if !strings.Contains(enMultiJoined, want) {
			t.Errorf("en multi-connected tray missing %q:\n%s", want, enMultiJoined)
		}
	}
	for _, lbl := range enMulti {
		if containsHan(lbl) {
			t.Errorf("en multi-connected tray label %q contains unexpected Chinese characters", lbl)
		}
	}

	// Verify profile busy-state formatting in tray.
	busyLblZh := formatProfileTrayLabel(p1, core.StatusSnapshot{State: core.StateAuthenticating}, true, langZhCN)
	if busyLblZh != "Campus — 等待认证" {
		t.Errorf("busyLblZh = %q, want %q", busyLblZh, "Campus — 等待认证")
	}
	busyLblEn := formatProfileTrayLabel(p1, core.StatusSnapshot{State: core.StateAuthenticating}, true, langEn)
	if busyLblEn != "Campus — Auth Required" {
		t.Errorf("busyLblEn = %q, want %q", busyLblEn, "Campus — Auth Required")
	}
}

func TestApplyStartupLanguage_RespectsMyGoLocaleEnv(t *testing.T) {
	origSetLocale := setAppLocaleFn
	t.Cleanup(func() { setAppLocaleFn = origSetLocale })

	var calls []string
	setAppLocaleFn = func(tag string) {
		calls = append(calls, tag)
	}

	// Without MYGO_LOCALE: startup language should be applied.
	t.Setenv("MYGO_LOCALE", "")
	applyStartupLanguage(langZhCN)
	applyStartupLanguage(langEn)
	if len(calls) != 2 || calls[0] != "zh-Hans" || calls[1] != "en" {
		t.Fatalf("without MYGO_LOCALE calls = %v, want [zh-Hans en]", calls)
	}

	// With MYGO_LOCALE set: startup language must NOT override the env var.
	calls = nil
	t.Setenv("MYGO_LOCALE", "en")
	applyStartupLanguage(langZhCN)
	if len(calls) != 0 {
		t.Fatalf("with MYGO_LOCALE set, applyStartupLanguage should not override, got calls = %v", calls)
	}

	// Explicit user switch via applyLanguage still applies even if MYGO_LOCALE was set at launch.
	applyLanguage(langZhCN)
	if len(calls) != 1 || calls[0] != "zh-Hans" {
		t.Fatalf("explicit applyLanguage calls = %v, want [zh-Hans]", calls)
	}
}

func TestSaveSettings_LanguageSwitchRefreshesLocaleMenuAndTray(t *testing.T) {
	origSetLocale := setAppLocaleFn
	origSetMenu := setAppMenuFn
	origApplyTheme := applyThemeFn
	t.Cleanup(func() {
		setAppLocaleFn = origSetLocale
		setAppMenuFn = origSetMenu
		applyThemeFn = origApplyTheme
	})

	var (
		localeCalls []string
		menuCalls   []*mygo.Menu
		trayLangs   []string
	)
	setAppLocaleFn = func(tag string) { localeCalls = append(localeCalls, tag) }
	setAppMenuFn = func(m *mygo.Menu) { menuCalls = append(menuCalls, m) }
	applyThemeFn = func(string) {}

	dir := t.TempDir()
	store, err := OpenStore(dir, &testMemSecrets{m: make(map[string][]byte)})
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	manager := core.NewSessionManager(func() core.Engine {
		return core.NewInProcessEngine(core.InProcessOptions{
			SessionFactory: core.NewLoopbackMockSessionFactory(),
		})
	})
	defer func() { _ = manager.Close() }()
	sp := sysproxy.NewManager(dir)
	svc := NewAppService(manager, store, sp)
	defer svc.close()

	svc.onTrayRefresh = func() {
		trayLangs = append(trayLangs, svc.currentLanguage())
	}

	// 1. Switch from default zh-CN -> en.
	cfg := store.GetSettings()
	cfg.Language = langEn
	saved, err := svc.SaveSettings(cfg)
	if err != nil {
		t.Fatalf("SaveSettings(en): %v", err)
	}
	if saved.Language != langEn {
		t.Fatalf("saved.Language = %q, want %q", saved.Language, langEn)
	}
	if len(localeCalls) != 1 || localeCalls[0] != "en" {
		t.Fatalf("localeCalls = %v, want [en]", localeCalls)
	}
	if len(menuCalls) != 1 || menuCalls[0].Items()[1].Label != "File" {
		t.Fatalf("expected English app menu rebuilt on switch, got %d calls", len(menuCalls))
	}
	if len(trayLangs) != 1 || trayLangs[0] != langEn {
		t.Fatalf("trayLangs = %v, want [en]", trayLangs)
	}

	// 2. Saving unrelated setting (no language change) must not redundantly switch locale/menu/tray.
	cfg.CloseToTray = !cfg.CloseToTray
	if _, err := svc.SaveSettings(cfg); err != nil {
		t.Fatalf("SaveSettings(no lang change): %v", err)
	}
	if len(localeCalls) != 1 || len(menuCalls) != 1 || len(trayLangs) != 1 {
		t.Fatalf("unexpected refresh when language unchanged: locale=%d menu=%d tray=%d",
			len(localeCalls), len(menuCalls), len(trayLangs))
	}

	// 3. Switch back en -> zh-CN.
	cfg.Language = langZhCN
	if _, err := svc.SaveSettings(cfg); err != nil {
		t.Fatalf("SaveSettings(zh-CN): %v", err)
	}
	if len(localeCalls) != 2 || localeCalls[1] != "zh-Hans" {
		t.Fatalf("localeCalls = %v, want [en zh-Hans]", localeCalls)
	}
	if len(menuCalls) != 2 || menuCalls[1].Items()[1].Label != "文件" {
		t.Fatalf("expected zh-CN app menu rebuilt on switch")
	}
	if len(trayLangs) != 2 || trayLangs[1] != langZhCN {
		t.Fatalf("trayLangs = %v, want [en zh-CN]", trayLangs)
	}
}
