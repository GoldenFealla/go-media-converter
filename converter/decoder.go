package converter

import (
	"fmt"

	"github.com/asticode/go-astiav"
	"github.com/asticode/go-astikit"
)

type Decoder struct {
	c *astikit.Closer

	// Video
	vcc *astiav.CodecContext
	// Audio
	acc *astiav.CodecContext
}

func NewDecoder() (d *Decoder) {
	d = &Decoder{}
	d.c = astikit.NewCloser()
	return d
}

func (d *Decoder) Open(dmx *Demuxer) (err error) {
	// Open video decoder
	if dmx.HasVideo() {
		vc := astiav.FindDecoder(dmx.vsd.CodecID())
		if vc == nil {
			return fmt.Errorf("decoder: no video decoder found for codec %s", dmx.vsd.CodecID())
		}

		d.vcc = astiav.AllocCodecContext(vc)
		if d.vcc == nil {
			return fmt.Errorf("decoder: failed to alloc video codec context")
		}
		d.c.Add(d.vcc.Free)

		if err = dmx.vsd.ToCodecContext(d.vcc); err != nil {
			return fmt.Errorf("decoder: copying video codec parameters: %w", err)
		}

		if err = d.vcc.Open(vc, nil); err != nil {
			return fmt.Errorf("decoder: opening video codec context: %w", err)
		}
	}

	// Open audio decoder
	if dmx.HasAudio() {
		ac := astiav.FindDecoder(dmx.asd.CodecID())
		if ac == nil {
			return fmt.Errorf("decoder: no audio decoder found for codec %s", dmx.asd.CodecID())
		}

		d.acc = astiav.AllocCodecContext(ac)
		if d.acc == nil {
			return fmt.Errorf("decoder: failed to alloc audio codec context")
		}
		d.c.Add(d.acc.Free)

		if err = dmx.asd.ToCodecContext(d.acc); err != nil {
			return fmt.Errorf("decoder: copying audio codec parameters: %w", err)
		}

		if err = d.acc.Open(ac, nil); err != nil {
			return fmt.Errorf("decoder: opening audio codec context: %w", err)
		}
	}

	return nil
}

// DecodeVideo sends a packet to the video decoder and receives decoded frames
// via the provided callback. Returns io.EOF when the decoder is flushed.
func (d *Decoder) DecodeVideo(pkt *astiav.Packet, fn func(f *astiav.Frame) error) error {
	return d.decode(d.vcc, pkt, fn)
}

// DecodeAudio sends a packet to the audio decoder and receives decoded frames
// via the provided callback. Returns io.EOF when the decoder is flushed.
func (d *Decoder) DecodeAudio(pkt *astiav.Packet, fn func(f *astiav.Frame) error) error {
	return d.decode(d.acc, pkt, fn)
}

func (d *Decoder) decode(cc *astiav.CodecContext, pkt *astiav.Packet, fn func(f *astiav.Frame) error) (err error) {
	if cc == nil {
		return fmt.Errorf("decoder: codec context is nil")
	}

	if err = cc.SendPacket(pkt); err != nil {
		return fmt.Errorf("decoder: sending packet: %w", err)
	}

	f := astiav.AllocFrame()
	defer f.Free()

	for {
		if err = cc.ReceiveFrame(f); err != nil {
			// Caller should handle astiav.ErrEof / astiav.ErrEagain
			return err
		}

		if err = fn(f); err != nil {
			return err
		}

		f.Unref()
	}
}

func (d *Decoder) VideoCodecContext() *astiav.CodecContext {
	return d.vcc
}

func (d *Decoder) AudioCodecContext() *astiav.CodecContext {
	return d.acc
}

func (d *Decoder) Close() error {
	return d.c.Close()
}
