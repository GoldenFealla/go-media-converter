package converter

import (
	"time"

	"github.com/asticode/go-astiav"
	"github.com/asticode/go-astikit"
)

type Demuxer struct {
	c *astikit.Closer

	ifc *astiav.FormatContext

	vs  *astiav.Stream
	vsd *astiav.CodecParameters

	as  *astiav.Stream
	asd *astiav.CodecParameters

	path string
}

func NewDemuxer() (d *Demuxer) {
	d = &Demuxer{}

	d.c = astikit.NewCloser()
	d.ifc = astiav.AllocFormatContext()
	d.c.Add(d.ifc.Free)

	return d
}

func (d *Demuxer) Open(filename string) (err error) {
	if err = d.ifc.OpenInput(filename, nil, nil); err != nil {
		return err
	}
	d.c.Add(d.ifc.CloseInput)

	if err = d.ifc.FindStreamInfo(nil); err != nil {
		return err
	}

	// find video stream
	for _, s := range d.ifc.Streams() {
		if s.CodecParameters().MediaType() == astiav.MediaTypeVideo {
			d.vs = s
			d.vsd = s.CodecParameters()
			break
		}
	}

	// find audio stream
	for _, s := range d.ifc.Streams() {
		if s.CodecParameters().MediaType() == astiav.MediaTypeAudio {
			d.as = s
			d.asd = s.CodecParameters()
			break
		}
	}

	d.path = filename
	return nil
}

func (d *Demuxer) Path() string {
	if d.path == "" {
		return "No file selected."
	}
	return d.path
}

// VideoDurationSeconds returns the total video duration as a float64.
func (d *Demuxer) VideoDurationSeconds() float64 {
	if d.vs == nil {
		return 0
	}
	return float64(d.vs.Duration()) * d.vs.TimeBase().Float64()
}

// VideoProgress returns a 0.0–1.0 progress value given the current packet PTS.
func (d *Demuxer) VideoProgress(pkt *astiav.Packet) float64 {
	total := d.VideoDurationSeconds()
	if total == 0 {
		return 0
	}
	current := float64(pkt.Pts()) * d.vs.TimeBase().Float64()
	return current / total
}

// --- Video ---
func (d *Demuxer) HasVideo() bool {
	return d.vs != nil
}

func (d *Demuxer) VideoFormat() string {
	if d.vs == nil {
		return "No video stream found."
	}
	return d.ifc.InputFormat().Name()
}

func (d *Demuxer) VideoCodec() string {
	if d.vs == nil {
		return "No video stream found."
	}
	return d.vsd.CodecID().String()
}

func (d *Demuxer) VideoResolution() (width, height int) {
	if d.vs == nil {
		return 0, 0
	}
	return d.vsd.Width(), d.vsd.Height()
}

func (d *Demuxer) VideoFramerate() float64 {
	if d.vs == nil {
		return 0
	}
	return d.vs.AvgFrameRate().Float64()
}

func (d *Demuxer) VideoDuration() string {
	if d.vs == nil {
		return "No video stream found."
	}

	// format "hh:mm:ss"
	totalSeconds := float64(d.vs.Duration()) * d.vs.TimeBase().Float64()

	h := int(totalSeconds) / 3600
	m := (int(totalSeconds) % 3600) / 60
	s := int(totalSeconds) % 60

	return time.Date(0, 1, 1, h, m, s, 0, time.UTC).Format("15:04:05")
}

// --- Audio ---
func (d *Demuxer) HasAudio() bool {
	return d.as != nil
}

func (d *Demuxer) AudioCodec() string {
	if d.as == nil {
		return "No audio stream found."
	}
	return d.asd.CodecID().String()
}

func (d *Demuxer) AudioSampleRate() int {
	if d.as == nil {
		return 0
	}
	return d.asd.SampleRate()
}

func (d *Demuxer) AudioChannels() int {
	if d.as == nil {
		return 0
	}
	return d.asd.ChannelLayout().Channels()
}

func (d *Demuxer) Close() error {
	return d.c.Close()
}
