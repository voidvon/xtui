package ui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"xtui/core"
)

func TestQRModalResponsiveLayout(t *testing.T) {
	link := "vless://12345678-1234-1234-1234-1234567890ab@203.0.113.100:443?encryption=none&flow=xtls-rprx-vision&fp=chrome&pbk=AbCdEfGhIjKlMnOpQrStUvWxYz0123456789_-AbCdE&security=reality&sid=0123456789abcdef&sni=www.kernel.org&spx=%2F&type=tcp#Reality-alice"
	qrAscii, err := core.RenderQRCodeAscii(link)
	if err != nil {
		t.Fatalf("RenderQRCodeAscii failed: %v", err)
	}

	infoText := "[green]节点详细参数:[-]\n• 协议: VLESS"

	tests := []struct {
		name           string
		w, h           int
		wantSideBySide bool
		wantOverflow   bool
	}{
		{"wide desktop 120x36", 120, 36, true, false},
		{"wide exact fit 110x33", 110, 33, true, false},
		{"wide tight height 110x31", 110, 31, true, true},
		{"narrow medium 80x34", 80, 34, false, false},
		{"narrow tall 80x50", 80, 50, false, false},
		{"tiny short 80x24", 80, 24, false, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				t.Fatalf("screen.Init: %v", err)
			}
			defer screen.Fini()
			screen.SetSize(tc.w, tc.h)

			closed := false
			m := newQRModal(" 📱 Test QR ", qrAscii, infoText, link, func() {
				closed = true
			})
			m.SetRect(0, 0, tc.w, tc.h)
			m.Draw(screen)

			if m.sideBySide != tc.wantSideBySide {
				t.Errorf("sideBySide = %v, want %v", m.sideBySide, tc.wantSideBySide)
			}
			if m.qrOverflows != tc.wantOverflow {
				t.Errorf("qrOverflows = %v, want %v", m.qrOverflows, tc.wantOverflow)
			}

			fx, fy, fw, fh := m.frame.GetRect()
			if fx < 0 || fy < 0 || fx+fw > tc.w || fy+fh > tc.h {
				t.Errorf("modal frame (%d,%d,%d,%d) out of screen bounds %dx%d", fx, fy, fw, fh, tc.w, tc.h)
			}

			if !tc.wantOverflow {
				_, _, _, ih := m.frame.GetInnerRect()
				if ih < m.qrLines {
					t.Errorf("inner height %d < qrLines %d; QR code would be clipped", ih, m.qrLines)
				}
			}

			if tc.wantSideBySide && !tc.wantOverflow {
				_, _, qw, qh := m.qrView.GetRect()
				if qw != m.qrCols || qh != m.qrLines {
					t.Errorf("qrView rect size %dx%d, want %dx%d", qw, qh, m.qrCols, m.qrLines)
				}
			}
			if tc.wantOverflow {
				if !strings.Contains(m.frame.GetTitle(), "窗口偏矮") {
					t.Errorf("expected short-window warning in title, got %q", m.frame.GetTitle())
				}
			}

			// Verify Esc closes modal
			handler := m.InputHandler()
			handler(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone), func(p tview.Primitive) {})
			if !closed {
				t.Errorf("expected Escape key to close modal")
			}
		})
	}
}
