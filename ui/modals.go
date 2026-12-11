package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"xtui/config"
	"xtui/core"
	"xtui/pkg/keys"
)

// centerModal centers a primitive on screen with specified width and height.
func centerModal(p tview.Primitive, width, height int) tview.Primitive {
	return tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(p, height, 1, true).
			AddItem(nil, 0, 1, false), width, 1, true).
		AddItem(nil, 0, 1, false)
}

// ShowAddUserModal displays a form to add a new VLESS Reality user.
func ShowAddUserModal(pages *tview.Pages, backend core.Backend, onDone func()) {
	form := tview.NewForm()
	form.SetBorder(true).
		SetTitle(" ➕ 添加新用户 (Add User) ").
		SetTitleAlign(tview.AlignCenter).
		SetBorderColor(tcell.ColorCadetBlue)

	var email string
	customUUID := keys.GenerateUUID()
	flow := "xtls-rprx-vision"
	var limitStr string = "0"
	var daysStr string = "0"

	form.AddInputField("用户名 / 邮箱", "", 24, nil, func(text string) {
		email = strings.TrimSpace(text)
	})
	form.AddInputField("用户 UUID", customUUID, 38, nil, func(text string) {
		customUUID = strings.TrimSpace(text)
	})
	form.AddDropDown("流控 (Flow)", []string{"xtls-rprx-vision", "none"}, 0, func(option string, index int) {
		flow = option
	})
	form.AddInputField("流量配额 (GB, 0为不限)", "0", 12, nil, func(text string) {
		limitStr = strings.TrimSpace(text)
	})
	form.AddInputField("有效期 (天, 0为永久)", "0", 12, nil, func(text string) {
		daysStr = strings.TrimSpace(text)
	})

	form.AddButton("创建用户", func() {
		if email == "" {
			ShowAlertModal(pages, "提示", "用户名不能为空")
			return
		}
		limitGB, _ := strconv.ParseFloat(limitStr, 64)
		validDays, _ := strconv.Atoi(daysStr)

		_, err := backend.AddUser(email, limitGB, validDays, customUUID, flow)
		if err != nil {
			ShowAlertModal(pages, "错误", err.Error())
			return
		}
		pages.RemovePage("modal")
		if onDone != nil {
			onDone()
		}
	})

	form.AddButton("取消", func() {
		pages.RemovePage("modal")
	})

	pages.AddPage("modal", centerModal(form, 64, 18), true, true)
}

// ShowEditUserModal displays a form to modify an existing user.
func ShowEditUserModal(pages *tview.Pages, backend core.Backend, userIndex int, onDone func()) {
	cfg := backend.GetConfig()
	if userIndex < 0 || userIndex >= len(cfg.Users) {
		return
	}
	user := cfg.Users[userIndex]

	form := tview.NewForm()
	form.SetBorder(true).
		SetTitle(fmt.Sprintf(" ✏️ 修改用户: [%s] ", user.Email)).
		SetTitleAlign(tview.AlignCenter).
		SetBorderColor(tcell.ColorCadetBlue)

	email := user.Email
	uuidStr := user.ID
	flow := user.Flow
	if flow == "" {
		flow = "xtls-rprx-vision"
	}
	enabled := user.Enabled

	limitGB := float64(user.LimitBytes) / (1024 * 1024 * 1024)
	limitStr := fmt.Sprintf("%.2f", limitGB)
	if user.LimitBytes == 0 {
		limitStr = "0"
	}

	daysStr := "0" // 0 preserves or permanent

	form.AddInputField("用户名 / 邮箱", email, 24, nil, func(text string) {
		email = strings.TrimSpace(text)
	})
	form.AddInputField("UUID", uuidStr, 38, nil, func(text string) {
		uuidStr = strings.TrimSpace(text)
	})

	flowIdx := 0
	if flow == "none" {
		flowIdx = 1
	}
	form.AddDropDown("流控 (Flow)", []string{"xtls-rprx-vision", "none"}, flowIdx, func(option string, index int) {
		flow = option
	})

	form.AddInputField("流量配额 (GB, 0为不限)", limitStr, 12, nil, func(text string) {
		limitStr = strings.TrimSpace(text)
	})
	form.AddInputField("重设有效期 (天, 留空或0不重设)", daysStr, 12, nil, func(text string) {
		daysStr = strings.TrimSpace(text)
	})
	form.AddCheckbox("启用此用户", enabled, func(checked bool) {
		enabled = checked
	})

	form.AddButton("保存修改", func() {
		if email == "" {
			ShowAlertModal(pages, "提示", "用户名不能为空")
			return
		}
		newLimitGB, _ := strconv.ParseFloat(limitStr, 64)
		newDays, _ := strconv.Atoi(daysStr)

		err := backend.EditUser(userIndex, email, uuidStr, flow, newLimitGB, newDays, enabled)
		if err != nil {
			ShowAlertModal(pages, "错误", err.Error())
			return
		}
		pages.RemovePage("modal")
		if onDone != nil {
			onDone()
		}
	})

	form.AddButton("取消", func() {
		pages.RemovePage("modal")
	})

	pages.AddPage("modal", centerModal(form, 66, 20), true, true)
}

// ShowRealityConfigModal allows viewing and configuring all Reality parameters.
func ShowRealityConfigModal(pages *tview.Pages, backend core.Backend, onDone func()) {
	cfg := backend.GetConfig()

	form := tview.NewForm()
	form.SetBorder(true).
		SetTitle(" 🛡️ Reality 核心参数配置 ").
		SetTitleAlign(tview.AlignCenter).
		SetBorderColor(tcell.ColorDarkCyan)

	destStr := cfg.Server.Dest
	sniStr := strings.Join(cfg.Server.ServerNames, ",")
	privStr := cfg.Server.PrivateKey
	pubStr := cfg.Server.PublicKey
	shortIdsStr := strings.Join(cfg.Server.ShortIds, ",")
	spiderXStr := cfg.Server.SpiderX
	if spiderXStr == "" {
		spiderXStr = "/"
	}

	form.AddInputField("目标网站 (Dest)", destStr, 34, nil, func(text string) {
		destStr = strings.TrimSpace(text)
	})
	form.AddInputField("伪装域名 (SNI)", sniStr, 34, nil, func(text string) {
		sniStr = strings.TrimSpace(text)
	})
	form.AddInputField("短 ID (ShortIds 逗号分隔)", shortIdsStr, 34, nil, func(text string) {
		shortIdsStr = strings.TrimSpace(text)
	})
	form.AddInputField("爬虫伪装路径 (SpiderX)", spiderXStr, 15, nil, func(text string) {
		spiderXStr = strings.TrimSpace(text)
	})
	form.AddInputField("私钥 (PrivateKey)", privStr, 48, nil, func(text string) {
		privStr = strings.TrimSpace(text)
		// try auto-deriving public key
		if derivedPub, err := keys.DerivePublicKey(privStr); err == nil {
			pubStr = derivedPub
			if pubItem := form.GetFormItemByLabel("公钥 (PublicKey)"); pubItem != nil {
				if input, ok := pubItem.(*tview.InputField); ok {
					input.SetText(pubStr)
				}
			}
		}
	})
	form.AddInputField("公钥 (PublicKey)", pubStr, 48, nil, func(text string) {
		pubStr = strings.TrimSpace(text)
	})

	form.AddButton("随机重新生成密钥对", func() {
		newPriv, newPub, err := keys.GenerateX25519()
		if err == nil {
			privStr = newPriv
			pubStr = newPub
			shortIdsStr = keys.GenerateShortId()
			if privItem := form.GetFormItemByLabel("私钥 (PrivateKey)"); privItem != nil {
				privItem.(*tview.InputField).SetText(privStr)
			}
			if pubItem := form.GetFormItemByLabel("公钥 (PublicKey)"); pubItem != nil {
				pubItem.(*tview.InputField).SetText(pubStr)
			}
			if sidItem := form.GetFormItemByLabel("短 ID (ShortIds 逗号分隔)"); sidItem != nil {
				sidItem.(*tview.InputField).SetText(shortIdsStr)
			}
		}
	})

	form.AddButton("保存并重启生效", func() {
		if destStr == "" {
			ShowAlertModal(pages, "提示", "目标网站 (Dest) 不能为空")
			return
		}
		if pubStr == "" || privStr == "" {
			ShowAlertModal(pages, "提示", "密钥对不能为空")
			return
		}

		snis := strings.Split(sniStr, ",")
		var cleanSNIs []string
		for _, s := range snis {
			s = strings.TrimSpace(s)
			if s != "" {
				cleanSNIs = append(cleanSNIs, s)
			}
		}
		if len(cleanSNIs) == 0 {
			cleanSNIs = []string{"www.kernel.org"}
		}

		sids := strings.Split(shortIdsStr, ",")
		var cleanSIDs []string
		for _, s := range sids {
			s = strings.TrimSpace(s)
			if s != "" {
				cleanSIDs = append(cleanSIDs, s)
			}
		}
		if len(cleanSIDs) == 0 {
			cleanSIDs = []string{keys.GenerateShortId()}
		}

		_ = backend.UpdateReality(destStr, cleanSNIs, privStr, pubStr, cleanSIDs, spiderXStr)
		pages.RemovePage("modal")
		if onDone != nil {
			onDone()
		}
	})

	form.AddButton("取消", func() {
		pages.RemovePage("modal")
	})

	pages.AddPage("modal", centerModal(form, 76, 21), true, true)
}

// ShowVlessConfigModal allows configuring VLESS port, IP, and fingerprint.
func ShowVlessConfigModal(pages *tview.Pages, backend core.Backend, onDone func()) {
	cfg := backend.GetConfig()

	form := tview.NewForm()
	form.SetBorder(true).
		SetTitle(" ⚙️ VLESS 服务与网络配置 ").
		SetTitleAlign(tview.AlignCenter).
		SetBorderColor(tcell.ColorGoldenrod)

	portStr := strconv.Itoa(cfg.Server.Port)
	listenStr := cfg.Server.Listen
	hostStr := cfg.Server.PublicHost
	fpStr := cfg.Server.Fingerprint
	if fpStr == "" {
		fpStr = "chrome"
	}

	form.AddInputField("监听端口 (Port)", portStr, 10, nil, func(text string) {
		portStr = strings.TrimSpace(text)
	})
	form.AddInputField("监听地址 (Listen IP)", listenStr, 18, nil, func(text string) {
		listenStr = strings.TrimSpace(text)
	})
	form.AddInputField("节点公网 IP/域名 (用于分享链接)", hostStr, 32, nil, func(text string) {
		hostStr = strings.TrimSpace(text)
	})

	fps := []string{"chrome", "safari", "firefox", "edge", "ios", "random"}
	fpIdx := 0
	for i, f := range fps {
		if f == fpStr {
			fpIdx = i
			break
		}
	}
	form.AddDropDown("客户端 uTLS 伪装指纹 (Fingerprint)", fps, fpIdx, func(option string, index int) {
		fpStr = option
	})

	form.AddButton("自动重新探测公网 IP", func() {
		detected := config.FetchPublicIP()
		hostStr = detected
		if hostItem := form.GetFormItemByLabel("节点公网 IP/域名 (用于分享链接)"); hostItem != nil {
			hostItem.(*tview.InputField).SetText(detected)
		}
	})

	form.AddButton("保存并生效", func() {
		port, err := strconv.Atoi(portStr)
		if err != nil || port <= 0 || port > 65535 {
			ShowAlertModal(pages, "验证失败", "端口范围必须为 1 - 65535")
			return
		}
		if listenStr == "" {
			listenStr = "0.0.0.0"
		}
		if hostStr == "" {
			hostStr = "127.0.0.1"
		}

		_ = backend.UpdateVLESS(port, listenStr, hostStr, fpStr)
		pages.RemovePage("modal")
		if onDone != nil {
			onDone()
		}
	})

	form.AddButton("取消", func() {
		pages.RemovePage("modal")
	})

	pages.AddPage("modal", centerModal(form, 68, 19), true, true)
}

type qrModal struct {
	*tview.Box
	frame       *tview.Box
	qrView      *tview.TextView
	infoView    *tview.TextView
	stackedView *tview.TextView

	baseTitle    string
	qrAscii      string
	infoText     string
	link         string
	qrCols       int
	qrLines      int
	sideBySide   bool
	qrOverflows  bool
	lastStackedW int
	onClose      func()
}

func newQRModal(title, qrAscii, infoText, link string, onClose func()) *qrModal {
	trimmedQR := strings.TrimRight(qrAscii, "\n")
	qrLines := 0
	qrCols := 0
	if trimmedQR != "" {
		lines := strings.Split(trimmedQR, "\n")
		qrLines = len(lines)
		for _, line := range lines {
			if w := len([]rune(line)); w > qrCols {
				qrCols = w
			}
		}
	}

	frame := tview.NewBox().
		SetBorder(true).
		SetTitle(title).
		SetTitleAlign(tview.AlignCenter).
		SetBorderColor(tcell.ColorDarkCyan)

	qrView := tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true).
		SetWrap(false)
	qrView.SetText(fmt.Sprintf("[white:black]%s[-:-]", trimmedQR))

	infoView := tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true).
		SetWrap(true)
	infoView.SetText(fmt.Sprintf("%s\n\n[green]标准分享导入链接:[-]\n[white]%s[-]\n\n[gray]按 [Esc] / [Enter] / [q] 返回[-]", infoText, link))

	stackedView := tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true).
		SetWrap(false)

	return &qrModal{
		Box:         tview.NewBox(),
		frame:       frame,
		qrView:      qrView,
		infoView:    infoView,
		stackedView: stackedView,
		baseTitle:   title,
		qrAscii:     trimmedQR,
		infoText:    infoText,
		link:        link,
		qrCols:      qrCols,
		qrLines:     qrLines,
		onClose:     onClose,
	}
}

func wrapASCII(s string, width int) string {
	if width <= 0 || len(s) <= width {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i += width {
		end := i + width
		if end > len(s) {
			end = len(s)
		}
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(s[i:end])
	}
	return b.String()
}

func (m *qrModal) updateStackedText(innerW int) {
	if innerW == m.lastStackedW {
		return
	}
	m.lastStackedW = innerW

	lines := strings.Split(m.qrAscii, "\n")
	pad := ""
	if m.qrCols > 0 && innerW > m.qrCols {
		pad = strings.Repeat(" ", (innerW-m.qrCols)/2)
	}
	for i, line := range lines {
		lines[i] = pad + "[white:black]" + line + "[-:-]"
	}
	qrBlock := strings.Join(lines, "\n")

	linkWidth := innerW - 2
	if linkWidth < 32 {
		linkWidth = 32
	}
	wrappedLink := wrapASCII(m.link, linkWidth)

	text := fmt.Sprintf("%s\n\n%s\n\n[green]标准分享导入链接:[-]\n[white]%s[-]\n\n[gray]按 [Esc] / [Enter] / [q] 返回 (↑/↓ 滚动查看详情)[-]",
		qrBlock, m.infoText, wrappedLink)
	m.stackedView.SetText(text)
}

func (m *qrModal) Draw(screen tcell.Screen) {
	sx, sy, availW, availH := m.GetRect()
	if availW <= 0 || availH <= 0 {
		return
	}

	// Switch to side-by-side layout when terminal is wide enough for QR + details.
	minSideBySideW := m.qrCols + 42
	m.sideBySide = m.qrCols > 0 && availW >= minSideBySideW

	var modalW, modalH int
	if m.sideBySide {
		desiredW := m.qrCols + 54
		if desiredW < 104 {
			desiredW = 104
		}
		modalW = desiredW
		if modalW > availW {
			modalW = availW
		}

		desiredH := m.qrLines + 4
		if desiredH < 24 {
			desiredH = 24
		}
		modalH = desiredH
		if modalH > availH {
			modalH = availH
		}
	} else {
		desiredW := m.qrCols + 6
		if desiredW < 76 {
			desiredW = 76
		}
		modalW = desiredW
		if modalW > availW {
			modalW = availW
		}

		desiredH := m.qrLines + 17
		if desiredH < 24 {
			desiredH = 24
		}
		modalH = desiredH
		if modalH > availH {
			modalH = availH
		}
	}

	modalX := sx + (availW-modalW)/2
	modalY := sy + (availH-modalH)/2

	m.frame.SetRect(modalX, modalY, modalW, modalH)
	ix, iy, iw, ih := m.frame.GetInnerRect()

	m.qrOverflows = m.qrLines > 0 && ih < m.qrLines
	if m.qrOverflows {
		m.frame.SetTitle(fmt.Sprintf("%s[red](窗口偏矮 %d/%d行，请拉高终端或调小字号)[-] ", m.baseTitle, ih, m.qrLines))
	} else {
		m.frame.SetTitle(m.baseTitle)
	}

	m.frame.Draw(screen)

	if iw <= 0 || ih <= 0 {
		return
	}

	if m.sideBySide {
		qrH := m.qrLines
		qrY := iy
		if ih > m.qrLines {
			qrY = iy + (ih-m.qrLines)/2
		} else {
			qrH = ih
		}
		m.qrView.SetRect(ix+1, qrY, m.qrCols, qrH)
		m.qrView.Draw(screen)

		rightX := ix + m.qrCols + 3
		rightW := iw - (m.qrCols + 3)
		if rightW > 0 {
			m.infoView.SetRect(rightX, iy, rightW, ih)
			m.infoView.Draw(screen)
		}
	} else {
		m.updateStackedText(iw)
		m.stackedView.SetRect(ix, iy, iw, ih)
		m.stackedView.Draw(screen)
	}
}

func (m *qrModal) InputHandler() func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
	return m.WrapInputHandler(func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
		if event.Key() == tcell.KeyEscape || event.Key() == tcell.KeyEnter || event.Rune() == 'q' || event.Rune() == 'Q' {
			if m.onClose != nil {
				m.onClose()
			}
			return
		}

		var target tview.Primitive
		if m.sideBySide {
			if m.qrOverflows {
				target = m.qrView
			} else {
				target = m.infoView
			}
		} else {
			target = m.stackedView
		}

		if target != nil {
			if h := target.InputHandler(); h != nil {
				h(event, setFocus)
			}
		}
	})
}

func (m *qrModal) MouseHandler() func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (consumed bool, capture tview.Primitive) {
	return m.WrapMouseHandler(func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (consumed bool, capture tview.Primitive) {
		if !m.InRect(event.Position()) {
			return false, nil
		}
		keepFocus := func(tview.Primitive) {
			setFocus(m)
		}
		if m.sideBySide {
			if m.qrView.InRect(event.Position()) {
				if h := m.qrView.MouseHandler(); h != nil {
					if c, capPrim := h(action, event, keepFocus); c {
						return true, capPrim
					}
				}
			}
			if m.infoView.InRect(event.Position()) {
				if h := m.infoView.MouseHandler(); h != nil {
					if c, capPrim := h(action, event, keepFocus); c {
						return true, capPrim
					}
				}
			}
		} else if m.stackedView.InRect(event.Position()) {
			if h := m.stackedView.MouseHandler(); h != nil {
				if c, capPrim := h(action, event, keepFocus); c {
					return true, capPrim
				}
			}
		}
		return true, nil
	})
}

// ShowQRCodeModal displays the VLESS link, node details, and ASCII QR code.
func ShowQRCodeModal(pages *tview.Pages, backend core.Backend, user *config.User) {
	link := backend.GenerateVlessLink(user)
	qrAscii, err := backend.GenerateQRCodeAscii(link)
	if err != nil {
		qrAscii = fmt.Sprintf("二维码生成失败: %v", err)
	}

	cfg := backend.GetConfig()
	sni := "www.kernel.org"
	if len(cfg.Server.ServerNames) > 0 {
		sni = cfg.Server.ServerNames[0]
	}
	sid := ""
	if len(cfg.Server.ShortIds) > 0 {
		sid = cfg.Server.ShortIds[0]
	}

	infoText := fmt.Sprintf(`[yellow]手机客户端扫码导入[-]
[gray](V2rayN / Shadowrocket / Sing-box / Streisand / Clash)[-]

[green]节点详细参数:[-]
• [gray]协议:[-] VLESS (TCP + Reality)
• [gray]流控:[-] %s
• [gray]用户 UUID:[-] [yellow]%s[-]
• [gray]地址端口:[-] %s:%d
• [gray]Reality 目标:[-] %s
• [gray]伪装域名 (SNI):[-] %s
• [gray]ShortID:[-] %s
• [gray]公钥 (PBK):[-] %s`,
		user.Flow,
		user.ID,
		cfg.Server.PublicHost,
		cfg.Server.Port,
		cfg.Server.Dest,
		sni,
		sid,
		cfg.Server.PublicKey)

	title := fmt.Sprintf(" 📱 VLESS Reality 节点信息: [%s] ", user.Email)
	modal := newQRModal(title, qrAscii, infoText, link, func() {
		pages.RemovePage("modal")
	})

	pages.AddPage("modal", modal, true, true)
}

// ShowAlertModal displays an informative dialog with an OK button.
func ShowAlertModal(pages *tview.Pages, title, message string) {
	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"确认"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			pages.RemovePage("alert")
		})
	modal.SetTitle(" " + title + " ")
	pages.AddPage("alert", modal, true, true)
}

// ShowConfirmModal shows a Yes/No dialog.
func ShowConfirmModal(pages *tview.Pages, title, message string, onConfirm func()) {
	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"确认", "取消"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			pages.RemovePage("modal")
			if buttonIndex == 0 && onConfirm != nil {
				onConfirm()
			}
		})
	modal.SetTitle(" " + title + " ")
	pages.AddPage("modal", modal, true, true)
}
