package converter

import (
	"fmt"

	"github.com/asticode/go-astiav"
	"github.com/asticode/go-astikit"
)

type Muxer struct {
	c *astikit.Closer

	ofc *astiav.FormatContext

	vs *astiav.Stream
	as *astiav.Stream
}

func NewMuxer() (m *Muxer) {
	m = &Muxer{}
	m.c = astikit.NewCloser()
	return m
}

// Open creates the output format context and opens the file for writing.
func (m *Muxer) Open(filename string) (err error) {
	if m.ofc, err = astiav.AllocOutputFormatContext(nil, "", filename); err != nil {
		return fmt.Errorf("muxer: allocating output format context: %w", err)
	}
	if m.ofc == nil {
		return fmt.Errorf("muxer: output format context is nil")
	}
	m.c.Add(m.ofc.Free)

	// Open the output file if the format requires it
	if !m.ofc.OutputFormat().Flags().Has(astiav.IOFormatFlagNofile) {
		var ioCtx *astiav.IOContext
		if ioCtx, err = astiav.OpenIOContext(filename, astiav.NewIOContextFlags(astiav.IOContextFlagWrite), nil, nil); err != nil {
			return fmt.Errorf("muxer: opening io context: %w", err)
		}
		m.c.Add(func() { ioCtx.Close() })
		m.ofc.SetPb(ioCtx)
	}

	return nil
}

// AddVideoStream adds a video stream to the output, copying codec parameters
// from the given encoder codec context.
func (m *Muxer) AddVideoStream(enc *Encoder) (err error) {
	if enc.vcc == nil {
		return fmt.Errorf("muxer: encoder has no video codec context")
	}

	m.vs = m.ofc.NewStream(nil)
	if m.vs == nil {
		return fmt.Errorf("muxer: failed to create video stream")
	}

	if err = enc.vcc.ToCodecParameters(m.vs.CodecParameters()); err != nil {
		return fmt.Errorf("muxer: copying video codec parameters: %w", err)
	}

	m.vs.SetTimeBase(enc.vcc.TimeBase())
	return nil
}

// AddAudioStream adds an audio stream to the output, copying codec parameters
// from the given encoder codec context.
func (m *Muxer) AddAudioStream(enc *Encoder) (err error) {
	if enc.acc == nil {
		return fmt.Errorf("muxer: encoder has no audio codec context")
	}

	m.as = m.ofc.NewStream(nil)
	if m.as == nil {
		return fmt.Errorf("muxer: failed to create audio stream")
	}

	if err = enc.acc.ToCodecParameters(m.as.CodecParameters()); err != nil {
		return fmt.Errorf("muxer: copying audio codec parameters: %w", err)
	}

	m.as.SetTimeBase(enc.acc.TimeBase())
	return nil
}

// WriteHeader writes the container header. Must be called after all streams
// have been added and before any packets are written.
func (m *Muxer) WriteHeader() (err error) {
	if err = m.ofc.WriteHeader(nil); err != nil {
		return fmt.Errorf("muxer: writing header: %w", err)
	}
	return nil
}

// WriteVideoPacket rescales the packet timestamps to the output video stream
// timebase and writes it to the container.
func (m *Muxer) WriteVideoPacket(pkt *astiav.Packet, srcTimeBase astiav.Rational) error {
	return m.writePacket(pkt, m.vs, srcTimeBase)
}

// WriteAudioPacket rescales the packet timestamps to the output audio stream
// timebase and writes it to the container.
func (m *Muxer) WriteAudioPacket(pkt *astiav.Packet, srcTimeBase astiav.Rational) error {
	return m.writePacket(pkt, m.as, srcTimeBase)
}

func (m *Muxer) writePacket(pkt *astiav.Packet, s *astiav.Stream, srcTimeBase astiav.Rational) (err error) {
	if s == nil {
		return fmt.Errorf("muxer: stream is nil")
	}

	// Guard against AV_NOPTS_VALUE
	if pkt.Pts() != astiav.NoPtsValue {
		pkt.RescaleTs(srcTimeBase, s.TimeBase())
	}

	pkt.SetStreamIndex(s.Index())

	if err = m.ofc.WriteInterleavedFrame(pkt); err != nil {
		return fmt.Errorf("muxer: writing packet: %w", err)
	}

	return nil
}

// WriteTrailer flushes the muxer and writes the container trailer.
func (m *Muxer) WriteTrailer() (err error) {
	if err = m.ofc.WriteTrailer(); err != nil {
		return fmt.Errorf("muxer: writing trailer: %w", err)
	}
	return nil
}

func (m *Muxer) VideoStream() *astiav.Stream {
	return m.vs
}

func (m *Muxer) AudioStream() *astiav.Stream {
	return m.as
}

func (m *Muxer) Close() error {
	return m.c.Close()
}
