package converter

import (
	"fmt"
	"log"

	"github.com/asticode/go-astiav"
)

var (
	GlobalDemuxer = NewDemuxer()
	GlobalDecoder = NewDecoder()
	GlobalEncoder = NewEncoder()
	GlobalMuxer   = NewMuxer()
)

var progress float32

func Convert(output string) {
	if err := GlobalDecoder.Open(GlobalDemuxer); err != nil {
		log.Fatal(err)
	}
	defer GlobalDecoder.Close()

	if GlobalDemuxer.HasVideo() {
		w, h := GlobalDemuxer.VideoResolution()
		err := GlobalEncoder.OpenVideo(VideoOptions{
			CodecID:   astiav.CodecIDH265,
			Width:     w,
			Height:    h,
			Framerate: astiav.NewRational(int(GlobalDemuxer.VideoFramerate()), 1),
			TimeBase:  astiav.NewRational(1, int(GlobalDemuxer.VideoFramerate())),
			PixelFmt:  astiav.PixelFormatYuv420P,
			BitRate:   2_000_000,
		})
		if err != nil {
			log.Fatal(err)
		}
	}

	if GlobalDemuxer.HasAudio() {
		err := GlobalEncoder.OpenAudio(AudioOptions{
			CodecID:       astiav.CodecIDAac,
			SampleRate:    GlobalDemuxer.AudioSampleRate(),
			ChannelLayout: astiav.ChannelLayoutStereo,
			SampleFmt:     astiav.SampleFormatFltp,
			BitRate:       128_000,
		})
		if err != nil {
			log.Fatal(err)
		}
	}
	defer GlobalEncoder.Close()

	if err := GlobalMuxer.Open("output.mp4"); err != nil {
		log.Fatal(err)
	}
	defer GlobalMuxer.Close()

	if GlobalDemuxer.HasVideo() {
		if err := GlobalMuxer.AddVideoStream(GlobalEncoder); err != nil {
			log.Fatal(err)
		}
	}
	if GlobalDemuxer.HasAudio() {
		if err := GlobalMuxer.AddAudioStream(GlobalEncoder); err != nil {
			log.Fatal(err)
		}
	}

	if err := GlobalMuxer.WriteHeader(); err != nil {
		log.Fatal(err)
	}
	defer GlobalMuxer.WriteTrailer()

	pkt := astiav.AllocPacket()
	defer pkt.Free()

	for {
		if err := GlobalDemuxer.ifc.ReadFrame(pkt); err != nil {
			break // io.EOF or real error
		}

		switch pkt.StreamIndex() {
		case GlobalDemuxer.vs.Index(): // video packet
			progress = float32(GlobalDemuxer.VideoProgress(pkt))
			fmt.Printf("%.2f\r", progress)

			GlobalDecoder.DecodeVideo(pkt, func(f *astiav.Frame) error {
				return GlobalEncoder.EncodeVideo(f, func(p *astiav.Packet) error {
					return GlobalMuxer.WriteVideoPacket(p, GlobalMuxer.vs.TimeBase())
				})
			})

		case GlobalDemuxer.as.Index(): // audio packet
			GlobalDecoder.DecodeAudio(pkt, func(f *astiav.Frame) error {
				return GlobalEncoder.EncodeAudio(f, func(p *astiav.Packet) error {
					return GlobalMuxer.WriteAudioPacket(p, GlobalMuxer.as.TimeBase())
				})
			})
		}

		pkt.Unref()
	}

	// 6. FLUSH decoders and encoders
	GlobalDecoder.DecodeVideo(nil, func(f *astiav.Frame) error {
		return GlobalEncoder.EncodeVideo(f, func(p *astiav.Packet) error {
			return GlobalMuxer.WriteVideoPacket(p, GlobalMuxer.vs.TimeBase())
		})
	})
	GlobalDecoder.DecodeAudio(nil, func(f *astiav.Frame) error {
		return GlobalEncoder.EncodeAudio(f, func(p *astiav.Packet) error {
			return GlobalMuxer.WriteAudioPacket(p, GlobalMuxer.as.TimeBase())
		})
	})

	// Flush encoders (pass nil frame)
	GlobalEncoder.EncodeVideo(nil, func(p *astiav.Packet) error {
		return GlobalMuxer.WriteVideoPacket(p, GlobalMuxer.vs.TimeBase())
	})
	GlobalEncoder.EncodeAudio(nil, func(p *astiav.Packet) error {
		return GlobalMuxer.WriteAudioPacket(p, GlobalMuxer.as.TimeBase())
	})
}
