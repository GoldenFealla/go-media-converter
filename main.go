package main

import (
	"log"
	"runtime"
	"strings"

	"github.com/AllenDang/cimgui-go/backend"
	"github.com/AllenDang/cimgui-go/backend/sdlbackend"
	"github.com/AllenDang/cimgui-go/imgui"
	"github.com/GoldenFealla/media-converter/styles"
	"github.com/GoldenFealla/media-converter/widgets"
	"github.com/asticode/go-astiav"
)

const (
	DefaultTitle  = "Media Converter"
	DefaultWidth  = 1280
	DefaultHeight = 720
)

var (
	currentBackend backend.Backend[sdlbackend.SDLWindowFlags]
	err            error
)

func init() {
	// ImGui (and OpenGL on macOS) requires the main thread.
	// LockOSThread pins this goroutine to the OS thread forever.
	runtime.LockOSThread()

	astiav.SetLogLevel(astiav.LogLevelInfo)
	astiav.SetLogCallback(func(c astiav.Classer, l astiav.LogLevel, fmt, msg string) {
		var cs string
		if c != nil {
			if cl := c.Class(); cl != nil {
				cs = " - class: " + cl.String()
			}
		}
		log.Printf("ffmpeg log: %s%s - level: %d\n", strings.TrimSpace(msg), cs, l)
	})
}

func loop() {
	io := imgui.CurrentIO()

	imgui.SetNextWindowPos(imgui.NewVec2(0, 0))
	imgui.SetNextWindowSize(io.DisplaySize())

	imgui.BeginV(
		"Media Converter",
		nil,
		imgui.WindowFlagsNoMove|
			imgui.WindowFlagsNoResize|
			imgui.WindowFlagsNoCollapse|
			imgui.WindowFlagsNoTitleBar,
	)

	// === SPLIT LEFT / RIGHT ===
	avail := imgui.ContentRegionAvail()
	leftWidth := avail.X * 0.4

	widgets.LeftPanel(avail, leftWidth)
	widgets.RightPanel(avail)

	imgui.End()
}

func main() {
	currentBackend, err = backend.CreateBackend(sdlbackend.NewSDLBackend())
	if err != nil {
		panic(err)
	}

	currentBackend.CreateWindow(
		DefaultTitle,
		DefaultWidth,
		DefaultHeight,
	)

	io := imgui.CurrentIO()
	io.SetConfigFlags(io.ConfigFlags() &^ imgui.ConfigFlagsViewportsEnable)

	styles.SetGlobalStyles()
	currentBackend.Refresh()

	// currentBackend.SetDropCallback(func(p []string) {
	// 	fmt.Printf("drop triggered: %v", p)
	// })

	// currentBackend.SetCloseCallback(func() {
	// 	fmt.Println("window is closing")
	// })

	currentBackend.Run(loop)
}
