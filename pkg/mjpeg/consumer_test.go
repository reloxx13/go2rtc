package mjpeg

import (
	"bytes"
	"image"
	"image/jpeg"
	"testing"

	"github.com/AlexxIT/go2rtc/pkg/core"
	"github.com/pion/rtp"
)

func TestConsumerHuffmanTables(t *testing.T) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewYCbCr(image.Rect(0, 0, 32, 24), image.YCbCrSubsampleRatio420), nil); err != nil {
		t.Fatal(err)
	}
	encoded := buf.Bytes()

	// The encoder writes its DHT segment right before SOS.
	dht := bytes.Index(encoded, []byte{0xFF, markerDHT})
	sos := bytes.Index(encoded, []byte{0xFF, markerSOS})
	if dht < 0 || sos < dht {
		t.Fatal("unexpected JPEG layout")
	}
	withoutDHT := append(bytes.Clone(encoded[:dht]), encoded[sos:]...)
	if _, err := jpeg.Decode(bytes.NewReader(withoutDHT)); err == nil {
		t.Fatal("frame without tables must not decode")
	}

	// An APP1 header other than Exif, which FixJPEG would re-encode.
	unknownHeader := append([]byte{0xFF, markerSOI, 0xFF, 0xE1, 0, 8, 'O', 'T', 'H', 'E', 'R', 0}, encoded[2:]...)

	// Trailing DHT marker bytes after SOS must not suppress header injection.
	withoutDHTWithTrailingMarker := append(bytes.Clone(withoutDHT), 0xFF, markerDHT)

	// APP1 payload containing fake SOS and DHT marker bytes must be skipped intact.
	app1Payload := []byte{'O', 'T', 'H', 'E', 'R', 0, 0xFF, markerSOS, 0xFF, markerDHT}
	app1SegLen := len(app1Payload) + 2
	app1 := []byte{0xFF, 0xE1, byte(app1SegLen >> 8), byte(app1SegLen)}
	app1 = append(app1, app1Payload...)
	withoutDHTWithFakeMarkers := append(append([]byte{0xFF, markerSOI}, app1...), withoutDHT[2:]...)

	tests := []struct {
		name        string
		frame, want []byte
	}{
		{"adds missing tables", withoutDHT, InjectDHT(withoutDHT)},
		{"ignores dht marker after sos", withoutDHTWithTrailingMarker, InjectDHT(withoutDHTWithTrailingMarker)},
		{"skips fake markers in app1", withoutDHTWithFakeMarkers, InjectDHT(withoutDHTWithFakeMarkers)},
		{"keeps existing tables", encoded, encoded},
		{"keeps unknown header", unknownHeader, unknownHeader},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			codec := &core.Codec{Name: core.CodecJPEG, PayloadType: core.PayloadTypeRAW}
			c := NewConsumer()
			defer c.Stop()
			if err := c.AddTrack(c.Medias[0], codec, core.NewReceiver(nil, codec)); err != nil {
				t.Fatal(err)
			}
			c.Senders[0].Handler(&rtp.Packet{Payload: tt.frame})

			got := c.wr.Writer.(*bytes.Buffer).Bytes()
			if !bytes.Equal(got, tt.want) {
				t.Fatal("unexpected frame")
			}
			if _, err := jpeg.Decode(bytes.NewReader(got)); err != nil {
				t.Fatal(err)
			}
		})
	}
}
