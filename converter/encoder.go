package converter

import (
	"fmt"

	"github.com/asticode/go-astiav"
	"github.com/asticode/go-astikit"
)

// EncoderVideoOptions holds configuration for the video encoder.
type VideoOptions struct {
	CodecID   astiav.CodecID
	Width     int
	Height    int
	Framerate astiav.Rational
	TimeBase  astiav.Rational
	PixelFmt  astiav.PixelFormat
	BitRate   int64
}

// EncoderAudioOptions holds configuration for the audio encoder.
type AudioOptions struct {
	CodecID       astiav.CodecID
	SampleRate    int
	ChannelLayout astiav.ChannelLayout
	SampleFmt     astiav.SampleFormat
	BitRate       int64
}

type Encoder struct {
	c *astikit.Closer

	VideoOpts VideoOptions
	AudioOpts AudioOptions

	// Video
	vcc *astiav.CodecContext
	// Audio
	acc *astiav.CodecContext
}

func NewEncoder() (e *Encoder) {
	e = &Encoder{}
	e.c = astikit.NewCloser()
	return e
}

// // NewEncoderFromDemuxer pre-fills VideoOpts and AudioOpts from the demuxer
// // so the UI only needs to override the fields it cares about.
// func NewEncoderFromDemuxer(dmx *Demuxer) (e *Encoder) {
// 	e = NewEncoder()

// 	if dmx.HasVideo() {
// 		w, h := dmx.VideoResolution()
// 		fps := dmx.VideoFramerate()
// 		e.VideoOpts = VideoOptions{
// 			CodecID:   dmx.vsd.CodecID(),
// 			Width:     w,
// 			Height:    h,
// 			Framerate: astiav.NewRational(int(fps), 1),
// 			TimeBase:  astiav.NewRational(1, int(fps)),
// 			PixelFmt:  dmx.vsd.PixelFormat(),
// 		}
// 	}

// 	if dmx.HasAudio() {
// 		e.AudioOpts = AudioOptions{
// 			CodecID:       dmx.asd.CodecID(),
// 			SampleRate:    dmx.AudioSampleRate(),
// 			ChannelLayout: dmx.asd.ChannelLayout(),
// 			SampleFmt:     dmx.asd.SampleFormat(),
// 		}
// 	}

// 	return e
// }

// OpenVideo initialises and opens the video encoder with the given options.
func (e *Encoder) OpenVideo(opts VideoOptions) (err error) {
	vc := astiav.FindEncoder(opts.CodecID)
	if vc == nil {
		return fmt.Errorf("encoder: no video encoder found for codec %s", opts.CodecID)
	}

	e.vcc = astiav.AllocCodecContext(vc)
	if e.vcc == nil {
		return fmt.Errorf("encoder: failed to alloc video codec context")
	}
	e.c.Add(e.vcc.Free)

	e.vcc.SetWidth(opts.Width)
	e.vcc.SetHeight(opts.Height)
	e.vcc.SetFramerate(opts.Framerate)
	e.vcc.SetTimeBase(opts.TimeBase)
	e.vcc.SetPixelFormat(opts.PixelFmt)
	if opts.BitRate > 0 {
		e.vcc.SetBitRate(opts.BitRate)
	}

	if err = e.vcc.Open(vc, nil); err != nil {
		return fmt.Errorf("encoder: opening video codec context: %w", err)
	}

	return nil
}

// OpenAudio initialises and opens the audio encoder with the given options.
func (e *Encoder) OpenAudio(opts AudioOptions) (err error) {
	ac := astiav.FindEncoder(opts.CodecID)
	if ac == nil {
		return fmt.Errorf("encoder: no audio encoder found for codec %s", opts.CodecID)
	}

	e.acc = astiav.AllocCodecContext(ac)
	if e.acc == nil {
		return fmt.Errorf("encoder: failed to alloc audio codec context")
	}
	e.c.Add(e.acc.Free)

	e.acc.SetSampleRate(opts.SampleRate)
	e.acc.SetChannelLayout(opts.ChannelLayout)
	e.acc.SetSampleFormat(opts.SampleFmt)
	if opts.BitRate > 0 {
		e.acc.SetBitRate(opts.BitRate)
	}

	if err = e.acc.Open(ac, nil); err != nil {
		return fmt.Errorf("encoder: opening audio codec context: %w", err)
	}

	return nil
}

// EncodeVideo sends a decoded video frame through the encoder and delivers
// output packets via the provided callback. Pass nil to flush.
func (e *Encoder) EncodeVideo(f *astiav.Frame, fn func(pkt *astiav.Packet) error) error {
	return e.encode(e.vcc, f, fn)
}

// EncodeAudio sends a decoded audio frame through the encoder and delivers
// output packets via the provided callback. Pass nil to flush.
func (e *Encoder) EncodeAudio(f *astiav.Frame, fn func(pkt *astiav.Packet) error) error {
	return e.encode(e.acc, f, fn)
}

func (e *Encoder) encode(cc *astiav.CodecContext, f *astiav.Frame, fn func(pkt *astiav.Packet) error) (err error) {
	if cc == nil {
		return fmt.Errorf("encoder: codec context is nil")
	}

	if err = cc.SendFrame(f); err != nil {
		return fmt.Errorf("encoder: sending frame: %w", err)
	}

	pkt := astiav.AllocPacket()
	defer pkt.Free()

	for {
		if err = cc.ReceivePacket(pkt); err != nil {
			// Caller should handle astiav.ErrEof / astiav.ErrEagain
			return err
		}

		if err = fn(pkt); err != nil {
			return err
		}

		pkt.Unref()
	}
}

func (e *Encoder) VideoCodecContext() *astiav.CodecContext {
	return e.vcc
}

func (e *Encoder) AudioCodecContext() *astiav.CodecContext {
	return e.acc
}

func (e *Encoder) Close() error {
	return e.c.Close()
}
