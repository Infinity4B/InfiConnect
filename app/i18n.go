package app

import (
	"fmt"
	"os"
	"strings"

	"github.com/egoist/mygo"
	"github.com/inficonnect/inficonnect/core"
)

const (
	langZhCN = "zh-CN"
	langEn   = "en"
)

// backendMessages holds all user-facing strings rendered by the Go backend
// (native app menu custom items, system tray menu/tooltip/status line,
// native file dialogs, and external login child window titles).
type backendMessages struct {
	// Native application menu custom items.
	MenuFile       string
	MenuImportTOML string

	// VPN session lifecycle states (all 7 core.State enum values).
	States map[core.State]string

	// VPN protocol display names.
	Protocols map[core.Protocol]string

	// System tray menu labels.
	TrayNoProfiles             string
	TrayDisconnect             string
	TrayDisconnectAllFmt       string
	TraySystemProxy            string
	TraySystemProxyWithNameFmt string
	TrayCopyHTTPProxyFmt       string
	TrayCopySOCKS5ProxyFmt     string
	TrayCopyLocalProxy         string
	TrayOpenApp                string
	TrayQuitApp                string

	// System tray tooltip templates.
	TrayTooltipConnectedOneFmt  string
	TrayTooltipConnectedManyFmt string
	TrayTooltipConnecting       string
	TrayTooltipAuthenticating   string
	TrayTooltipReconnecting     string
	TrayTooltipDisconnecting    string
	TrayTooltipError            string
	TrayTooltipDisconnected     string

	// System tray top status line templates.
	TrayStatusConnectedIPFmt  string
	TrayStatusConnectedFmt    string
	TrayStatusConnectedMany   string
	TrayStatusConnectingFmt   string
	TrayStatusAuthRequiredFmt string
	TrayStatusReconnectingFmt string
	TrayStatusDisconnecting   string
	TrayStatusErrorFmt        string
	TrayStatusDisconnected    string

	// Native file picker dialogs.
	DialogImportTOMLTitle    string
	DialogTOMLFilterName     string
	DialogAllFilesFilterName string
	DialogExportLogsTitle    string
	DialogLogTextFilterName  string

	// External login WebView window titles.
	ExternalLoginDefaultTitle string
	ExternalLoginCASTitle     string
	ExternalLoginOAuth2Title  string
}

var zhCNMessages = backendMessages{
	MenuFile:       "文件",
	MenuImportTOML: "导入 ZJU-Connect TOML…",

	States: map[core.State]string{
		core.StateIdle:           "未连接",
		core.StateConnecting:     "正在连接",
		core.StateAuthenticating: "等待认证",
		core.StateConnected:      "已连接",
		core.StateReconnecting:   "正在重连",
		core.StateDisconnecting:  "正在断开",
		core.StateError:          "连接出错",
	},

	Protocols: map[core.Protocol]string{
		core.ProtocolEasyConnect: "EasyConnect",
		core.ProtocolATrust:      "aTrust",
	},

	TrayNoProfiles:             "尚未配置连接档案",
	TrayDisconnect:             "断开连接",
	TrayDisconnectAllFmt:       "全部断开 (%d)",
	TraySystemProxy:            "系统代理",
	TraySystemProxyWithNameFmt: "系统代理 (%s)",
	TrayCopyHTTPProxyFmt:       "复制 HTTP 代理 (%s)",
	TrayCopySOCKS5ProxyFmt:     "复制 SOCKS5 代理 (%s)",
	TrayCopyLocalProxy:         "复制本地代理",
	TrayOpenApp:                "打开 InfiConnect",
	TrayQuitApp:                "退出 InfiConnect",

	TrayTooltipConnectedOneFmt:  "InfiConnect — 已连接 (%s)",
	TrayTooltipConnectedManyFmt: "InfiConnect — %d 个连接运行中",
	TrayTooltipConnecting:       "InfiConnect — 正在连接…",
	TrayTooltipAuthenticating:   "InfiConnect — 等待认证…",
	TrayTooltipReconnecting:     "InfiConnect — 正在重连…",
	TrayTooltipDisconnecting:    "InfiConnect — 正在断开…",
	TrayTooltipError:            "InfiConnect — 连接出错",
	TrayTooltipDisconnected:     "InfiConnect — 未连接",

	TrayStatusConnectedIPFmt:  "已连接 • %s (%s)",
	TrayStatusConnectedFmt:    "已连接 • %s",
	TrayStatusConnectedMany:   "已连接 • %d 条活跃隧道",
	TrayStatusConnectingFmt:   "正在连接 • %s…",
	TrayStatusAuthRequiredFmt: "等待认证 • %s…",
	TrayStatusReconnectingFmt: "正在重连 • %s (#%d)…",
	TrayStatusDisconnecting:   "正在断开 • %s…",
	TrayStatusErrorFmt:        "连接出错 • %s",
	TrayStatusDisconnected:    "未连接",

	DialogImportTOMLTitle:    "导入 ZJU-Connect TOML 配置",
	DialogTOMLFilterName:     "TOML 配置文件",
	DialogAllFilesFilterName: "所有文件",
	DialogExportLogsTitle:    "导出脱敏日志",
	DialogLogTextFilterName:  "日志文件",

	ExternalLoginDefaultTitle: "外部登录 — InfiConnect",
	ExternalLoginCASTitle:     "CAS 统一身份认证 — InfiConnect",
	ExternalLoginOAuth2Title:  "OAuth2 外部登录 — InfiConnect",
}

var enMessages = backendMessages{
	MenuFile:       "File",
	MenuImportTOML: "Import ZJU-Connect TOML…",

	States: map[core.State]string{
		core.StateIdle:           "Disconnected",
		core.StateConnecting:     "Connecting",
		core.StateAuthenticating: "Auth Required",
		core.StateConnected:      "Connected",
		core.StateReconnecting:   "Reconnecting",
		core.StateDisconnecting:  "Disconnecting",
		core.StateError:          "Connection Error",
	},

	Protocols: map[core.Protocol]string{
		core.ProtocolEasyConnect: "EasyConnect",
		core.ProtocolATrust:      "aTrust",
	},

	TrayNoProfiles:             "No Profiles Configured",
	TrayDisconnect:             "Disconnect",
	TrayDisconnectAllFmt:       "Disconnect All (%d)",
	TraySystemProxy:            "System Proxy",
	TraySystemProxyWithNameFmt: "System Proxy (%s)",
	TrayCopyHTTPProxyFmt:       "Copy HTTP Proxy (%s)",
	TrayCopySOCKS5ProxyFmt:     "Copy SOCKS5 Proxy (%s)",
	TrayCopyLocalProxy:         "Copy Local Proxy",
	TrayOpenApp:                "Open InfiConnect",
	TrayQuitApp:                "Quit InfiConnect",

	TrayTooltipConnectedOneFmt:  "InfiConnect — Connected (%s)",
	TrayTooltipConnectedManyFmt: "InfiConnect — %d Connections Active",
	TrayTooltipConnecting:       "InfiConnect — Connecting…",
	TrayTooltipAuthenticating:   "InfiConnect — Auth Required…",
	TrayTooltipReconnecting:     "InfiConnect — Reconnecting…",
	TrayTooltipDisconnecting:    "InfiConnect — Disconnecting…",
	TrayTooltipError:            "InfiConnect — Connection Error",
	TrayTooltipDisconnected:     "InfiConnect — Disconnected",

	TrayStatusConnectedIPFmt:  "Connected • %s (%s)",
	TrayStatusConnectedFmt:    "Connected • %s",
	TrayStatusConnectedMany:   "Connected • %d active tunnels",
	TrayStatusConnectingFmt:   "Connecting • %s…",
	TrayStatusAuthRequiredFmt: "Auth Required • %s…",
	TrayStatusReconnectingFmt: "Reconnecting • %s (#%d)…",
	TrayStatusDisconnecting:   "Disconnecting • %s…",
	TrayStatusErrorFmt:        "Error • %s",
	TrayStatusDisconnected:    "Disconnected",

	DialogImportTOMLTitle:    "Import ZJU-Connect TOML Configuration",
	DialogTOMLFilterName:     "TOML Configuration",
	DialogAllFilesFilterName: "All Files",
	DialogExportLogsTitle:    "Export Sanitized Logs",
	DialogLogTextFilterName:  "Log Text",

	ExternalLoginDefaultTitle: "External Sign-In — InfiConnect",
	ExternalLoginCASTitle:     "CAS Sign-In — InfiConnect",
	ExternalLoginOAuth2Title:  "OAuth2 Sign-In — InfiConnect",
}

// Package-level hooks allowing unit tests to verify locale/menu/theme updates
// without launching a native GUI event loop.
var (
	setAppLocaleFn = func(tag string) { mygo.App.SetLocale(tag) }
	setAppMenuFn   = func(m *mygo.Menu) { mygo.App.SetMenu(m) }
	applyThemeFn   = func(theme string) {
		if !mygo.App.IsReady() {
			return
		}
		applyTheme(theme)
	}
)

// normalizeLanguage canonicalizes an app language setting to "zh-CN" or "en".
func normalizeLanguage(lang string) string {
	trimmed := strings.ToLower(strings.TrimSpace(lang))
	if trimmed == "en" || strings.HasPrefix(trimmed, "en-") || strings.HasPrefix(trimmed, "en_") {
		return langEn
	}
	return langZhCN
}

// mygoLocaleTag maps InfiConnect's language setting to the BCP 47 tag
// registered with mygo.App.SetLanguages("zh-Hans", "en").
func mygoLocaleTag(lang string) string {
	if normalizeLanguage(lang) == langEn {
		return "en"
	}
	return "zh-Hans"
}

// messagesForLanguage returns the backend translation table for lang.
func messagesForLanguage(lang string) backendMessages {
	if normalizeLanguage(lang) == langEn {
		return enMessages
	}
	return zhCNMessages
}

// stateLabel returns the localized display name for st in lang.
func stateLabel(lang string, st core.State) string {
	msgs := messagesForLanguage(lang)
	if label, ok := msgs.States[st]; ok {
		return label
	}
	return string(st)
}

// protocolLabel returns the formatted display name for proto in lang.
func protocolLabel(lang string, proto core.Protocol) string {
	msgs := messagesForLanguage(lang)
	if label, ok := msgs.Protocols[proto]; ok {
		return label
	}
	if proto == "" {
		return msgs.Protocols[core.ProtocolEasyConnect]
	}
	return string(proto)
}

// externalLoginWindowTitle returns the localized child window title for an external login flow.
func externalLoginWindowTitle(kind core.ExternalLoginKind, lang string) string {
	msgs := messagesForLanguage(lang)
	switch kind {
	case core.ExternalLoginCAS:
		return msgs.ExternalLoginCASTitle
	case core.ExternalLoginOAuth2:
		return msgs.ExternalLoginOAuth2Title
	default:
		return msgs.ExternalLoginDefaultTitle
	}
}

// formatProfileTrayLabel formats a single profile menu entry in the system tray.
func formatProfileTrayLabel(p core.Profile, sess core.StatusSnapshot, hasSess bool, lang string) string {
	isActive := hasSess && isSessionActiveState(sess.State)
	if hasSess && sess.State == core.StateConnected && sess.VirtualIP != "" {
		return fmt.Sprintf("%s (%s)", p.Name, sess.VirtualIP)
	}
	if hasSess && isActive && sess.State != core.StateConnected {
		return fmt.Sprintf("%s — %s", p.Name, stateLabel(lang, sess.State))
	}
	return fmt.Sprintf("%s (%s)", p.Name, protocolLabel(lang, p.Protocol))
}

// applyLanguage synchronizes the active mygo locale to lang.
func applyLanguage(lang string) {
	setAppLocaleFn(mygoLocaleTag(lang))
}

// applyStartupLanguage synchronizes the saved language setting during startup
// without overriding an explicit MYGO_LOCALE debug environment variable.
func applyStartupLanguage(lang string) {
	if strings.TrimSpace(os.Getenv("MYGO_LOCALE")) != "" {
		return
	}
	applyLanguage(lang)
}
