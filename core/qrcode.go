package core

import (
	"strings"

	"github.com/skip2/go-qrcode"
)

const qrQuietZone = 2

// RenderQRCodeAscii generates a compact half-block ASCII QR code using Low
// error correction and a 2-module quiet zone so that long VLESS Reality links
// fit cleanly inside terminal modals while remaining crisp and scannable.
func RenderQRCodeAscii(link string) (string, error) {
	qr, err := qrcode.New(link, qrcode.Low)
	if err != nil {
		return "", err
	}
	qr.DisableBorder = true
	bits := qr.Bitmap()
	if len(bits) == 0 || len(bits[0]) == 0 {
		return "", nil
	}

	rawH := len(bits)
	rawW := len(bits[0])
	totalH := rawH + qrQuietZone*2
	totalW := rawW + qrQuietZone*2

	isDark := func(y, x int) bool {
		if y < qrQuietZone || y >= qrQuietZone+rawH || x < qrQuietZone || x >= qrQuietZone+rawW {
			return false
		}
		return bits[y-qrQuietZone][x-qrQuietZone]
	}

	var buf strings.Builder
	for y := 0; y < totalH; y += 2 {
		for x := 0; x < totalW; x++ {
			topDark := isDark(y, x)
			bottomDark := true // below the bottom quiet zone renders as dark terminal background
			if y+1 < totalH {
				bottomDark = isDark(y+1, x)
			}

			switch {
			case topDark && bottomDark:
				buf.WriteByte(' ')
			case !topDark && !bottomDark:
				buf.WriteRune('█')
			case !topDark && bottomDark:
				buf.WriteRune('▀')
			default: // topDark && !bottomDark
				buf.WriteRune('▄')
			}
		}
		if y+2 < totalH {
			buf.WriteByte('\n')
		}
	}

	return buf.String(), nil
}
