package app

import (
	"slices"
	"strconv"
	"testing"

	"github.com/inficonnect/inficonnect/core"
)

func TestLogWindow(t *testing.T) {
	s := &AppService{}
	levels := []core.LogLevel{core.LogDebug, core.LogInfo, core.LogWarn, core.LogError, "custom"}
	var all []core.LogEntry
	for i := 0; i <= 2*maxLogBuffer+3; i++ {
		if i == 0 || i == 13 || i == maxLogBuffer || i == maxLogBuffer+1 || i == 2*maxLogBuffer+3 {
			window := all[max(0, len(all)-maxLogBuffer):]
			for _, tc := range []struct {
				level string
				rank  int
			}{
				{"debug", 0}, {"INFO", 1}, {"unrecognized", 1}, {"warn", 2}, {"error", 3},
			} {
				var ranked []core.LogEntry
				for _, e := range window {
					if logLevelRank(e.Level) >= tc.rank {
						ranked = append(ranked, e)
					}
				}
				for _, limit := range []int{-2, 0, 1, 17, maxLogBuffer - 1, maxLogBuffer, maxLogBuffer + 1} {
					want := ranked
					if limit > 0 && limit < len(want) {
						want = want[len(want)-limit:]
					}
					got := s.GetLogs(tc.level, limit)
					if got == nil || !slices.Equal(got, want) {
						t.Fatalf("written=%d level=%s limit=%d: mismatched rows/order", i, tc.level, limit)
					}
					if len(got) > 0 {
						got[0].Message = "changed by snapshot reader"
					}
				}
			}
		}
		e := core.LogEntry{Level: levels[i%len(levels)], Source: "fixture", ProfileID: "example", ProfileName: "profile", Message: strconv.Itoa(i)}
		s.appendLog(e)
		all = append(all, e)
	}
	before := s.GetLogs("debug", 0)
	s.ClearLogs()
	if got := s.GetLogs("debug", 0); got == nil || len(got) != 0 {
		t.Fatal("clear must return an empty non-nil view")
	}
	s.appendLog(core.LogEntry{Message: "after clear"})
	if got := s.GetLogs("info", 2); len(got) != 1 || got[0].Message != "after clear" || before[0].Message == got[0].Message {
		t.Fatal("clear/reuse or snapshot isolation failed")
	}
}

func BenchmarkLogWindow(b *testing.B) {
	for _, tc := range []struct {
		name, level         string
		limit, want, writes int
	}{
		{"append-full", "", 0, 0, 1},
		{"snapshot-500", "debug", 500, 500, 0}, // frontend startup
		{"recent-warnings-3", "warn", 3, 3, 0},
		{"read-all", "debug", 0, maxLogBuffer, 0},
		{"burst-and-read", "debug", 500, 500, 50},
	} {
		b.Run(tc.name, func(b *testing.B) {
			s := &AppService{}
			levels := []core.LogLevel{core.LogInfo, core.LogInfo, core.LogWarn, core.LogDebug}
			for i := range maxLogBuffer {
				s.appendLog(core.LogEntry{Level: levels[i%len(levels)], Message: strconv.Itoa(i)})
			}
			event := core.LogEntry{Level: core.LogInfo, Source: "core", Message: "Connection state updated"}
			b.ReportAllocs()
			for b.Loop() {
				for range tc.writes {
					s.appendLog(event)
				}
				if tc.level != "" && len(s.GetLogs(tc.level, tc.limit)) != tc.want {
					b.Fatal("unexpected snapshot size")
				}
			}
		})
	}
}
