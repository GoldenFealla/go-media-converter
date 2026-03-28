package styles

import (
	"fmt"

	"github.com/AllenDang/cimgui-go/imgui"
)

const (
	DefaultFontRegular string = "./assets/Roboto-Regular.ttf"
	DefaultFontBold    string = "./assets/Roboto-Bold.ttf"
	DefaultFontItalic  string = "./assets/Roboto-Italic.ttf"
)

var (
	DefaultFontRegularSize    float32 = 18.0
	DefaultFontBoldSize       float32 = 18.0
	DefaultFontItalicSize     float32 = 18.0
	DefaultFontLargeSize      float32 = 24.0
	DefaultFontExtraLargeSize float32 = 32.0
)

var ()

var (
	RegularFont    *imgui.Font
	BoldFont       *imgui.Font
	ItalicFont     *imgui.Font
	LargeFont      *imgui.Font
	ExtraLargeFont *imgui.Font
)

var (
	// Colors
	TextColor         = imgui.NewVec4(0.95, 0.92, 1.00, 1.00)
	TextDisabledColor = imgui.NewVec4(0.60, 0.60, 0.70, 1.00)

	PrimaryColor      = imgui.NewVec4(0.55, 0.30, 0.85, 1.00)
	PrimaryLightColor = imgui.NewVec4(0.65, 0.40, 0.95, 1.00)
	PrimaryDarkColor  = imgui.NewVec4(0.45, 0.20, 0.75, 1.00)

	BackgroundColor      = imgui.NewVec4(0.12, 0.10, 0.18, 1.00)
	BackgroundLightColor = imgui.NewVec4(0.18, 0.15, 0.25, 1.00)
	BackgroundDarkColor  = imgui.NewVec4(0.08, 0.06, 0.14, 1.00)

	TransparentColor = imgui.NewVec4(0, 0, 0, 0)
)

func SetGlobalStyles() {
	io := imgui.CurrentIO()

	RegularFont = io.Fonts().AddFontFromFileTTF(DefaultFontRegular, DefaultFontRegularSize)
	BoldFont = io.Fonts().AddFontFromFileTTF(DefaultFontBold, DefaultFontBoldSize)
	ItalicFont = io.Fonts().AddFontFromFileTTF(DefaultFontItalic, DefaultFontItalicSize)
	LargeFont = io.Fonts().AddFontFromFileTTF(DefaultFontBold, DefaultFontLargeSize)
	ExtraLargeFont = io.Fonts().AddFontFromFileTTF(DefaultFontBold, DefaultFontExtraLargeSize)

	style := imgui.CurrentStyle()
	style.SetWindowPadding(imgui.NewVec2(10, 10))

	// ===== Rounded corners =====
	style.SetWindowRounding(8)
	style.SetFrameRounding(6)
	style.SetScrollbarRounding(6)
	style.SetGrabRounding(6)

	// ===== Spacing =====
	style.SetWindowPadding(imgui.NewVec2(12, 12))
	style.SetFramePadding(imgui.NewVec2(14, 8))
	style.SetItemSpacing(imgui.NewVec2(10, 8))

	// ===== Borders =====
	style.SetFrameBorderSize(1.25)
	style.SetSeparatorTextBorderSize(1.5)

	imgui.StyleColorsDark()
	colors := style.Colors()

	// ===== Window =====
	colors[imgui.ColWindowBg] = BackgroundDarkColor

	// ===== Frame (Input, Combo, etc.) =====
	colors[imgui.ColFrameBg] = TransparentColor
	colors[imgui.ColFrameBgHovered] = TransparentColor
	colors[imgui.ColFrameBgActive] = TransparentColor

	colors[imgui.ColPopupBg] = BackgroundDarkColor
	colors[imgui.ColHeader] = PrimaryColor
	colors[imgui.ColHeaderHovered] = PrimaryLightColor
	colors[imgui.ColHeaderActive] = PrimaryDarkColor

	// ===== Buttons =====
	colors[imgui.ColButton] = TransparentColor
	colors[imgui.ColButtonHovered] = PrimaryLightColor
	colors[imgui.ColButtonActive] = PrimaryDarkColor

	// ===== Title Bar =====
	colors[imgui.ColTitleBg] = BackgroundDarkColor
	colors[imgui.ColTitleBgActive] = BackgroundDarkColor
	colors[imgui.ColTitleBgCollapsed] = BackgroundDarkColor

	// ===== Border =====
	colors[imgui.ColBorder] = BackgroundColor

	// ===== Text =====
	colors[imgui.ColText] = TextColor
	colors[imgui.ColTextDisabled] = TextDisabledColor

	// ===== Scrollbar =====
	colors[imgui.ColScrollbarBg] = BackgroundDarkColor
	colors[imgui.ColScrollbarGrab] = PrimaryColor
	colors[imgui.ColScrollbarGrabHovered] = PrimaryLightColor
	colors[imgui.ColScrollbarGrabActive] = PrimaryDarkColor

	// ===== Slider =====
	colors[imgui.ColSliderGrab] = PrimaryColor
	colors[imgui.ColSliderGrabActive] = PrimaryDarkColor

	style.SetColors(&colors)
}

func CenterText(text string) {
	avail := imgui.ContentRegionAvail().X
	textWidth := imgui.CalcTextSize(text).X

	offset := (avail - textWidth) * 0.5
	imgui.SetCursorPosX(imgui.CursorPosX() + offset)
	imgui.Text(text)
}

func FormatSelectionButton(label string, size float32) bool {
	drawList := imgui.WindowDrawList()

	pos := imgui.CursorScreenPos()
	buttonSize := imgui.NewVec2(size, size)

	// Create invisible button (handles input)
	clicked := imgui.InvisibleButton(label, buttonSize)

	hovered := imgui.IsItemHovered()
	// active := imgui.IsItemActive()

	// Optional: subtle border
	borderColor := imgui.ColorConvertFloat4ToU32(
		imgui.NewVec4(0.6, 0.4, 0.9, 1),
	)

	if hovered {
		borderColor = imgui.ColorConvertFloat4ToU32(
			imgui.NewVec4(0.8, 0.6, 1.0, 1),
		)
	}

	// Draw border rectangle
	drawList.AddRectV(
		pos,
		imgui.NewVec2(pos.X+size, pos.Y+size),
		borderColor,
		0, // rounding
		0,
		2, // thickness
	)

	// Draw centered text
	textSize := imgui.CalcTextSize(label)
	textPos := imgui.NewVec2(
		pos.X+(size-textSize.X)*0.5,
		pos.Y+(size-textSize.Y)*0.5,
	)

	textColor := imgui.ColorConvertFloat4ToU32(
		imgui.NewVec4(0.95, 0.92, 1.0, 1),
	)

	drawList.AddTextVec2(textPos, textColor, label)

	return clicked
}

// ===== UI Helper =====
func SpaceVertical(size float32) {
	imgui.Dummy(imgui.NewVec2(0, size))
}

func StyledTextWithFont(text string, font *imgui.Font) {
	imgui.PushFont(font)
	imgui.Text(text)
	imgui.PopFont()
}

func StyledSeparatorTextWithFont(text string, font *imgui.Font) {
	imgui.PushFont(font)
	imgui.SeparatorText(text)
	imgui.PopFont()
}

func StyledButton(label string, borderColor imgui.Vec4, onClick func()) {
	imgui.PushFont(BoldFont)
	imgui.PushStyleColorVec4(imgui.ColBorder, borderColor)

	if imgui.Button(label) {
		onClick()
	}

	imgui.PopStyleColor()
	imgui.PopFont()

	if imgui.IsItemHovered() {
		imgui.SetMouseCursor(imgui.MouseCursorHand)
	}
}

func StyledButtonDisabled(label string, borderColor imgui.Vec4, onClick func(), isDisabled bool) {
	imgui.PushFont(BoldFont)
	imgui.PushStyleColorVec4(imgui.ColBorder, borderColor)
	imgui.BeginDisabledV(isDisabled)

	if imgui.Button(label) {
		onClick()
	}

	imgui.PopStyleColor()
	imgui.PopFont()
	if imgui.IsItemHovered() {
		imgui.SetMouseCursor(imgui.MouseCursorHand)
	}
	imgui.EndDisabled()
}

type ComboOption interface {
	~string | ~int32 | ~float64
}

func StyledCombo[T ComboOption](label string, options []T, selected *T) {
	imgui.SetNextItemWidth(-1)
	if imgui.BeginCombo(label, fmt.Sprintf("%v", *selected)) {
		for _, option := range options {
			isSelected := option == *selected
			if imgui.SelectableBoolPtr(fmt.Sprintf("%v", option), &isSelected) {
				*selected = option
			}
			if isSelected {
				imgui.SetItemDefaultFocus()
			}
		}
		imgui.EndCombo()
	}
}

func FormatCombo(label string, formats []string, selected *int32, isDisabled bool) {
	imgui.SetNextItemWidth(-1)
	imgui.BeginDisabledV(isDisabled)

	if !isDisabled {
		imgui.PushStyleColorVec4(imgui.ColBorder, PrimaryDarkColor)
	}

	if imgui.BeginCombo(label, formats[*selected]) {
		for i, format := range formats {
			isSelected := int32(i) == *selected
			if imgui.SelectableBoolPtr(format, &isSelected) {
				*selected = int32(i)
			}
			if isSelected {
				imgui.SetItemDefaultFocus()
			}
		}
		imgui.EndCombo()
	}

	if !isDisabled {
		imgui.PopStyleColor()
	}

	if imgui.IsItemHovered() {
		imgui.SetMouseCursor(imgui.MouseCursorHand)
	}

	imgui.EndDisabled()
}
