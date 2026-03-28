package widgets

import (
	"errors"
	"fmt"

	"github.com/AllenDang/cimgui-go/imgui"
	"github.com/GoldenFealla/media-converter/converter"
	"github.com/GoldenFealla/media-converter/styles"
	"github.com/sqweek/dialog"
)

const (
	CellSize          float32 = 110
	DefaultNoPathText         = "No file selected."
)

var (
	VideoDialogFilters          = []string{"mp4", "mkv", "webm", "avi"}
	VideoOutputFormatsSelection = []string{"select format", "mp4", "mkv", "webm", "avi"}
)

// ======= Helper Functions =======
func openFileDialog(formats []string) (string, error) {
	return dialog.File().
		Title("Select Media File").
		Filter("Media Files", formats...).
		Load()
}

func displayVideoInfo() {
	if converter.GlobalDemuxer.HasVideo() {
		//Table
		imgui.BeginTableV(
			"VideoInfoTable", 2,
			imgui.TableFlagsRowBg|
				imgui.TableFlagsBorders|
				imgui.TableFlagsNoHostExtendX,
			imgui.NewVec2(0, 0),
			1,
		)

		imgui.TableNextRow()
		imgui.TableNextColumn()
		imgui.Text("Format:")
		imgui.TableNextColumn()
		imgui.TextDisabled(converter.GlobalDemuxer.VideoFormat())

		imgui.TableNextRow()
		imgui.TableNextColumn()
		imgui.Text("Codec:")
		imgui.TableNextColumn()
		imgui.TextDisabled(converter.GlobalDemuxer.VideoCodec())

		imgui.TableNextRow()
		imgui.TableNextColumn()
		imgui.Text("Resolution:")
		imgui.TableNextColumn()
		width, height := converter.GlobalDemuxer.VideoResolution()
		imgui.TextDisabled(fmt.Sprintf("%dx%d", width, height))

		imgui.TableNextRow()
		imgui.TableNextColumn()
		imgui.Text("Framerate:")
		imgui.TableNextColumn()
		imgui.TextDisabled(fmt.Sprintf("%.2f fps", converter.GlobalDemuxer.VideoFramerate()))

		imgui.TableNextRow()
		imgui.TableNextColumn()
		imgui.Text("Duration:")
		imgui.TableNextColumn()
		duration := converter.GlobalDemuxer.VideoDuration()
		imgui.TextDisabled(fmt.Sprintf("%s", duration))

		imgui.EndTable()
	} else {
		imgui.TextDisabled("No video stream detected.")
	}
}

func displayAudioInfo() {
	if converter.GlobalDemuxer.HasAudio() {
		//Table
		imgui.BeginTableV(
			"AudioInfoTable", 2,
			imgui.TableFlagsRowBg|
				imgui.TableFlagsBorders|
				imgui.TableFlagsNoHostExtendX,
			imgui.NewVec2(0, 0),
			0,
		)
		imgui.TableNextRow()
		imgui.TableNextColumn()
		imgui.Text("Codec:")
		imgui.TableNextColumn()
		imgui.TextDisabled(converter.GlobalDemuxer.AudioCodec())

		imgui.TableNextRow()
		imgui.TableNextColumn()
		imgui.Text("Sample Rate:")
		imgui.TableNextColumn()
		imgui.TextDisabled(fmt.Sprintf("%d Hz", converter.GlobalDemuxer.AudioSampleRate()))

		imgui.TableNextRow()
		imgui.TableNextColumn()
		imgui.Text("Channels:")
		imgui.TableNextColumn()
		imgui.TextDisabled(fmt.Sprintf("%d", converter.GlobalDemuxer.AudioChannels()))

		imgui.EndTable()
	} else {
		imgui.TextDisabled("No audio stream detected.")
	}
}

// ======= Main Widget Function =======
var err error

var path string = DefaultNoPathText

var selectedFormat int32 = 0

func LeftPanel(avail_screen imgui.Vec2, leftWidth float32) {
	imgui.BeginChildStrV("LeftPanel", imgui.NewVec2(leftWidth, avail_screen.Y), imgui.ChildFlagsBorders, 0)

	styles.StyledTextWithFont("Input Media", styles.ExtraLargeFont)
	imgui.Separator()

	// File Selection
	styles.StyledButton("Select Video File", styles.PrimaryDarkColor, func() {
		path, err = openFileDialog(VideoDialogFilters)

		if errors.Is(err, dialog.ErrCancelled) {
			path = DefaultNoPathText
			// log.Println("User canceled file selection")
			return
		}

		converter.GlobalDemuxer.Close()
		converter.GlobalDemuxer.Open(path)
	})
	imgui.TextWrapped(converter.GlobalDemuxer.Path())

	// Information Display
	styles.SpaceVertical(10)
	styles.StyledTextWithFont("Video Information", styles.LargeFont)
	displayVideoInfo()

	styles.SpaceVertical(10)
	styles.StyledTextWithFont("Audio Information", styles.LargeFont)
	displayAudioInfo()

	// Select Output Format
	styles.SpaceVertical(20)
	styles.StyledTextWithFont("Output Format", styles.LargeFont)
	styles.FormatCombo("##OutputFormat", VideoOutputFormatsSelection, &selectedFormat, path == DefaultNoPathText)
	styles.StyledButtonDisabled("Convert", styles.PrimaryColor, func() {
		go converter.Convert("test.mp4")
	}, path == DefaultNoPathText)

	imgui.EndChild()
	imgui.SameLine()
}
