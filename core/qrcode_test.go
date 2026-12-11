package core

import (
	"strings"
	"testing"

	"github.com/skip2/go-qrcode"
)

func TestRenderQRCodeAsciiMatchesBitmapWithCompactQuietZone(t *testing.T) {
	link := "vless://12345678-1234-1234-1234-1234567890ab@203.0.113.100:443?encryption=none&flow=xtls-rprx-vision&fp=chrome&pbk=AbCdEfGhIjKlMnOpQrStUvWxYz0123456789_-AbCdE&security=reality&sid=0123456789abcdef&sni=www.kernel.org&spx=%2F&type=tcp#Reality-alice"

	ascii, err := RenderQRCodeAscii(link)
	if err != nil {
		t.Fatalf("RenderQRCodeAscii failed: %v", err)
	}
	if strings.HasSuffix(ascii, "\n") {
		t.Fatalf("expected no trailing newline")
	}

	lines := strings.Split(ascii, "\n")

	qr, err := qrcode.New(link, qrcode.Low)
	if err != nil {
		t.Fatalf("qrcode.New failed: %v", err)
	}
	qr.DisableBorder = true
	raw := qr.Bitmap()
	expectedModules := len(raw) + qrQuietZone*2
	expectedLines := (expectedModules + 1) / 2

	if len(lines) != expectedLines {
		t.Fatalf("expected %d lines, got %d", expectedLines, len(lines))
	}
	if len(lines) > 31 {
		t.Fatalf("expected compact QR code <= 31 lines for typical VLESS link, got %d", len(lines))
	}

	// Decode half-block glyphs back to dark/light modules and verify exact match.
	for rowIdx, line := range lines {
		runes := []rune(line)
		if len(runes) != expectedModules {
			t.Fatalf("line %d: expected %d cols, got %d", rowIdx, expectedModules, len(runes))
		}
		topY := rowIdx * 2
		botY := topY + 1

		for x, r := range runes {
			var gotTopDark, gotBotDark bool
			switch r {
			case ' ':
				gotTopDark, gotBotDark = true, true
			case '█':
				gotTopDark, gotBotDark = false, false
			case '▀':
				gotTopDark, gotBotDark = false, true
			case '▄':
				gotTopDark, gotBotDark = true, false
			default:
				t.Fatalf("unexpected rune %q at (%d,%d)", r, x, rowIdx)
			}

			wantTopDark := false
			if topY >= qrQuietZone && topY < qrQuietZone+len(raw) && x >= qrQuietZone && x < qrQuietZone+len(raw[0]) {
				wantTopDark = raw[topY-qrQuietZone][x-qrQuietZone]
			}
			if gotTopDark != wantTopDark {
				t.Fatalf("top module mismatch at (%d,%d): got %v, want %v", x, topY, gotTopDark, wantTopDark)
			}

			wantBotDark := true // past bottom border renders as dark background
			if botY < expectedModules {
				wantBotDark = false
				if botY >= qrQuietZone && botY < qrQuietZone+len(raw) && x >= qrQuietZone && x < qrQuietZone+len(raw[0]) {
					wantBotDark = raw[botY-qrQuietZone][x-qrQuietZone]
				}
			}
			if gotBotDark != wantBotDark {
				t.Fatalf("bottom module mismatch at (%d,%d): got %v, want %v", x, botY, gotBotDark, wantBotDark)
			}
		}
	}
}
