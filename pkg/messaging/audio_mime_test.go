package messaging

import "testing"

func TestAudioMIME(t *testing.T) {
	mk := func(prefix string, n int) []byte { return append([]byte(prefix), make([]byte, n)...) }

	cases := []struct {
		name string
		data []byte
		want string
	}{
		{"mp3 dengan tag ID3", mk("ID3", 16), "audio/mpeg"},
		{"mp3 frame sync", []byte{0xFF, 0xFB, 0x90, 0x00}, "audio/mpeg"},
		{"m4a (ftyp)", append([]byte{0, 0, 0, 0x20}, mk("ftypM4A ", 8)...), "audio/mp4"},
		{"ogg opus", mk("OggS", 24), "audio/ogg; codecs=opus"},
		{"wav", append(append([]byte("RIFF"), 0, 0, 0, 0), mk("WAVEfmt ", 8)...), "audio/wav"},
		{"flac", mk("fLaC", 8), "audio/flac"},
		{"tidak dikenal", []byte("xxxx"), "audio/mp4"},
		{"kosong", nil, "audio/mp4"},
	}

	for _, c := range cases {
		if got := AudioMIME(c.data); got != c.want {
			t.Errorf("%s: AudioMIME = %q, want %q", c.name, got, c.want)
		}
	}
}
