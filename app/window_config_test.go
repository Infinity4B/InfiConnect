package app

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/egoist/mygo"
)

// macTrafficLightButtonHeight is the frame height AppKit gives the stock
// macOS window buttons; MyGo reserves button height + 2*TrafficLightPosition.Y
// as the title-bar strip it reports to the page.
const macTrafficLightButtonHeight = 14

func TestMainWindowOptionsTitleBar(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		opts := mainWindowOptions(hidden)

		if opts.Hidden != hidden {
			t.Errorf("Hidden = %v, want %v", opts.Hidden, hidden)
		}
		if opts.TitleBarStyle != mygo.TitleBarHidden {
			t.Errorf("TitleBarStyle = %q, want %q", opts.TitleBarStyle, mygo.TitleBarHidden)
		}
		if opts.TitleBarHeight != mainTopBarHeight {
			t.Errorf("TitleBarHeight = %d, want %d", opts.TitleBarHeight, mainTopBarHeight)
		}
		if mainTopBarHeight != 44 {
			t.Errorf("mainTopBarHeight = %d, want 44 to match the CSS top bars", mainTopBarHeight)
		}

		pos := opts.TrafficLightPosition
		if pos == nil {
			t.Fatal("TrafficLightPosition is nil, so the traffic lights stay in their default compact spot")
		}
		if pos.X != 16 {
			t.Errorf("TrafficLightPosition.X = %v, want 16", pos.X)
		}
		if pos.Y != 15 {
			t.Errorf("TrafficLightPosition.Y = %v, want 15", pos.Y)
		}
		if got := 2*pos.Y + macTrafficLightButtonHeight; got != opts.TitleBarHeight {
			t.Errorf("traffic-light strip = %dpx, want %dpx so the lights are centered in the top bar", got, opts.TitleBarHeight)
		}
	}
}

func TestStylesTitleBarDragContract(t *testing.T) {
	css := readRepoFile(t, filepath.Join("frontend", "src", "styles.css"))

	titlebar := cssRule(t, css, ".titlebar-drag")
	assertContainsAll(t, ".titlebar-drag", titlebar, []string{
		"--app-region: drag;",
		"-webkit-app-region: drag;",
		"-webkit-user-select: none;",
		"user-select: none;",
		"border-bottom: 1px solid var(--border-subtle);",
		"--mygo-titlebar-inset-left",
	})
	if !strings.Contains(titlebar, "44px") {
		t.Errorf(".titlebar-drag should keep the 44px height that matches the window title bar:\n%s", titlebar)
	}

	topbar := cssRule(t, css, ".main-topbar")
	assertContainsAll(t, ".main-topbar", topbar, []string{
		"--app-region: drag;",
		"-webkit-app-region: drag;",
		"-webkit-user-select: none;",
		"user-select: none;",
		"border-bottom: 1px solid var(--border-subtle);",
		"--mygo-titlebar-inset-right",
	})

	actions := cssRule(t, css, ".main-topbar-actions")
	assertContainsAll(t, ".main-topbar-actions", actions, []string{
		"--app-region: no-drag;",
		"-webkit-app-region: no-drag;",
	})

	root := cssRule(t, css, "html,\nbody,\n#root")
	assertContainsAll(t, "html, body, #root", root, []string{
		"-webkit-user-select: none;",
		"user-select: none;",
	})

	textual := cssRule(t, css, "input,\ntextarea,\ncode,\npre,\n.selectable")
	assertContainsAll(t, "input, textarea, code, pre, .selectable", textual, []string{
		"-webkit-user-select: text;",
		"user-select: text;",
	})

	captcha := cssRule(t, css, ".captcha-stage img")
	assertContainsAll(t, ".captcha-stage img", captcha, []string{
		"-webkit-user-select: none;",
		"user-select: none;",
	})

	// The asynchronous isMac class must not drive the title-bar inset anymore:
	// the --mygo-titlebar-* variables handle every platform on the first frame.
	if strings.Contains(css, ".sidebar.macos") {
		t.Error("styles.css still overrides .sidebar.macos .titlebar-drag padding; use --mygo-titlebar-inset-left instead")
	}
	if strings.Contains(css, "padding-left: 80px") {
		t.Error("styles.css still hardcodes the macOS 80px title-bar inset")
	}
}

func TestStylesUserSelectPairsArePresent(t *testing.T) {
	css := readRepoFile(t, filepath.Join("frontend", "src", "styles.css"))

	// Match only whole declarations, so "-webkit-user-select: none;" does not
	// also count as "user-select: none;".
	countDecl := func(prop, value string) int {
		re := regexp.MustCompile(`(?m)^\s*-?` + regexp.QuoteMeta(prop) + `:\s*` + value + `\s*;`)
		return len(re.FindAllString(css, -1))
	}

	for _, value := range []string{"none", "text"} {
		webkit := countDecl("-webkit-user-select", value)
		standard := countDecl("user-select", value)
		if webkit == 0 {
			t.Errorf("no -webkit-user-select: %s; declarations; WebKit ignores the unprefixed property", value)
		}
		if webkit != standard {
			t.Errorf("-webkit-user-select: %s; appears %d times but user-select: %s; %d times; declare them in pairs", value, webkit, value, standard)
		}
	}
}

func readRepoFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	// Windows checkouts may convert the file to CRLF; match selectors on LF.
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// cssRule returns the declaration block of the first top-level rule whose
// selector is exactly selector.
func cssRule(t *testing.T, css, selector string) string {
	t.Helper()
	marker := "\n" + selector + " {"
	idx := strings.Index(css, marker)
	if idx < 0 {
		t.Fatalf("styles.css has no rule for %q", selector)
	}
	rest := css[idx+len(marker):]
	end := strings.Index(rest, "}")
	if end < 0 {
		t.Fatalf("rule %q is not closed", selector)
	}
	return rest[:end]
}

func assertContainsAll(t *testing.T, name, block string, want []string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(block, s) {
			t.Errorf("%s is missing %q:\n%s", name, s, block)
		}
	}
}
