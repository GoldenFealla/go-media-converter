package widgets

import (
	"github.com/AllenDang/cimgui-go/imgui"
	"github.com/GoldenFealla/media-converter/styles"
)

// MP4
var (
	Mp4VideoCodecs   = []string{"h264", "h265", "av1"}
	Mp4AudioCodecs   = []string{"aac", "mp3", "opus"}
	Mp4AudioBitrates = []int32{64, 96, 128, 192, 256, 320}
	Mp4Presets       = []string{"ultrafast", "superfast", "fast", "medium", "slow", "veryslow"}
	Mp4Resolutions   = []string{"Original", "3840x2160", "1920x1080", "1280x720", "854x480"}
)

type MP4Options struct {
	VideoCodec   string
	AudioCodec   string
	CRF          int32
	AudioBitrate int32
	Preset       string
	Resolution   string
	Faststart    bool
}

type MKVOptions struct {
	VideoCodec     string
	AudioCodec     string
	CRF            int32
	AudioBitrate   int32
	Preset         string
	Resolution     string
	EmbedSubtitles bool
	EmbedChapters  bool
}

type WebMOptions struct {
	VideoCodec   string
	AudioCodec   string
	CRF          int32
	AudioBitrate int32
	Deadline     string
	CPUUsed      int32
	Resolution   string
}

type AppState struct {
	MP4  MP4Options
	MKV  MKVOptions
	WebM WebMOptions
	// ... other state
}

func NewAppState() *AppState {
	return &AppState{
		MP4: MP4Options{
			VideoCodec: "h264", AudioCodec: "aac",
			CRF: 23, AudioBitrate: 128,
			Preset: "medium", Resolution: "Original",
		},
		MKV: MKVOptions{
			VideoCodec: "h265", AudioCodec: "flac",
			CRF: 20, AudioBitrate: 192,
			Preset: "slow", Resolution: "Original",
		},
		WebM: WebMOptions{
			VideoCodec: "vp9", AudioCodec: "opus",
			CRF: 33, AudioBitrate: 128,
			Deadline: "good", CPUUsed: 2, Resolution: "Original",
		},
	}
}

var state = NewAppState()

func DisplayMP4Options() {
	imgui.TextWrapped("MP4 is a widely supported video format that offers good compression and quality. Ideal for general use and streaming.")

	// ======== VIDEO OPTIONS ========
	styles.SpaceVertical(10)
	styles.StyledSeparatorTextWithFont("Video", styles.LargeFont)
	styles.StyledTextWithFont("Video Codec", styles.BoldFont)
	styles.StyledCombo("##mp4_vcodec", Mp4VideoCodecs, &state.MP4.VideoCodec)

	styles.SpaceVertical(5)
	styles.StyledTextWithFont("CRF (Quality)", styles.BoldFont)
	imgui.SetNextItemWidth(-1)
	imgui.SliderInt("##mp4_crf", &state.MP4.CRF, 0, 51)
	styles.StyledTextWithFont("Lower = better quality, larger file. Recommended: 18-28", styles.ItalicFont)

	// ======== AUDIO OPTIONS ========
	styles.SpaceVertical(10)
	styles.StyledSeparatorTextWithFont("Audio", styles.LargeFont)
	styles.StyledCombo("##mp4_acodec", Mp4AudioCodecs, &state.MP4.AudioCodec)

	styles.SpaceVertical(5)
	styles.StyledTextWithFont("Audio Bitrate (kbps)", styles.BoldFont)
	styles.StyledCombo("##mp4_abitrate", Mp4AudioBitrates, &state.MP4.AudioBitrate)

	// ======== ADVANCED OPTIONS ========
	styles.SpaceVertical(10)
	styles.StyledSeparatorTextWithFont("Advanced", styles.LargeFont)
	if imgui.TreeNodeExStr("Advanced Options##mp4") {
		// Preset
		imgui.Text("Encoding Preset")
		styles.StyledCombo("##mp4_preset", Mp4Presets, &state.MP4.Preset)
		styles.StyledTextWithFont("Faster preset = larger file, shorter encode time.", styles.ItalicFont)

		// Faststart
		// imgui.Checkbox("Enable Faststart (web streaming)", &state.MP4.Faststart)
		// imgui.TextWrapped("Moves metadata to the beginning of the file for faster streaming.")

		// Resolution
		imgui.Text("Resolution")
		styles.StyledCombo("##mp4_res", Mp4Resolutions, &state.MP4.Resolution)

		imgui.TreePop()
	}
}

func DisplayMKVOptions() {
	imgui.TextWrapped("MKV is a flexible container format that can hold various types of video, audio, and subtitle streams. It is often used for high-quality video storage.")
	imgui.TextWrapped("Recommended for users who want to preserve maximum quality and support multiple audio/subtitle tracks.")
}

func DisplayWebMOptions() {
	imgui.TextWrapped("WebM is an open-source video format designed for web use. It offers good compression and is supported by modern browsers.")
	imgui.TextWrapped("Recommended for web developers and users who want a format optimized for online streaming.")
}

func DisplayAVIOptions() {
	imgui.TextWrapped("AVI is an older video format that offers less efficient compression compared to modern formats. It is widely supported but can result in larger file sizes.")
	imgui.TextWrapped("Recommended for users who need compatibility with older software or devices, but not ideal for general use due to larger file sizes.")
}

func RightPanel(avail imgui.Vec2) {
	imgui.BeginChildStrV("RightPanel", imgui.NewVec2(0, avail.Y), imgui.ChildFlagsBorders, 0)

	styles.StyledTextWithFont("Conversion Options", styles.ExtraLargeFont)
	imgui.Separator()
	styles.SpaceVertical(20)

	switch selectedFormat {
	case 1:
		DisplayMP4Options()
	case 2:
		DisplayMKVOptions()
	case 3:
		DisplayWebMOptions()
	case 4:
		DisplayAVIOptions()
	default:
		imgui.Text("Select an output format to see conversion options.")
	}

	imgui.NewLine()
	imgui.EndChild()
}
