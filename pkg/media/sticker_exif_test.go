package media

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

// buildTestWebp membuat WebP minimal yang valid secara struktural:
// RIFF + WEBP + VP8X + VP8L (cukup untuk menguji manipulasi chunk).
func buildTestWebp() []byte {
	vp8x := []byte{0x10, 0, 0, 0, 0, 0, 0, 0, 0, 0} // 1 byte flags + 3x4 byte canvas size (10 byte payload)
	vp8l := []byte{0x1F, 0x00, 0x00, 0x00, 0x00}     // payload dummy

	var body bytes.Buffer
	body.WriteString("WEBP")
	writeChunk := func(tag string, data []byte) {
		body.WriteString(tag)
		var sz [4]byte
		binary.LittleEndian.PutUint32(sz[:], uint32(len(data)))
		body.Write(sz[:])
		body.Write(data)
		if len(data)%2 == 1 {
			body.WriteByte(0)
		}
	}
	writeChunk("VP8X", vp8x)
	writeChunk("VP8L", vp8l)

	var out bytes.Buffer
	out.WriteString("RIFF")
	var riffSize [4]byte
	binary.LittleEndian.PutUint32(riffSize[:], uint32(body.Len()))
	out.Write(riffSize[:])
	out.Write(body.Bytes())
	return out.Bytes()
}

func TestInsertExifChunk(t *testing.T) {
	webp := buildTestWebp()
	exif := []byte{0x49, 0x49, 0x2A, 0x00, 0x08, 0x00, 0x00, 0x00} // header TIFF minimal

	out, err := insertExifChunk(webp, exif)
	if err != nil {
		t.Fatalf("insertExifChunk error: %v", err)
	}
	if !strings.Contains(string(out), "EXIF") {
		t.Fatal("chunk EXIF tidak ditemukan pada hasil")
	}
	// Struktur RIFF harus tetap valid: ukuran RIFF = len(out) - 8.
	if got := binary.LittleEndian.Uint32(out[4:8]); int(got) != len(out)-8 {
		t.Fatalf("ukuran RIFF salah: %d != %d", got, len(out)-8)
	}
	// EXIF harus berada setelah VP8X dan sebelum data gambar (VP8L).
	exifPos := strings.Index(string(out), "EXIF")
	vp8xPos := strings.Index(string(out), "VP8X")
	vp8lPos := strings.Index(string(out), "VP8L")
	if !(vp8xPos < exifPos && exifPos < vp8lPos) {
		t.Fatalf("posisi EXIF salah: vp8x=%d exif=%d vp8l=%d", vp8xPos, exifPos, vp8lPos)
	}
}

func TestInsertExifChunkNoDuplicate(t *testing.T) {
	webp := buildTestWebp()
	exif := []byte{0x49, 0x49, 0x2A, 0x00}
	once, err := insertExifChunk(webp, exif)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	twice, err := insertExifChunk(once, exif)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if got := strings.Count(string(twice), "EXIF"); got != 1 {
		t.Fatalf("EXIF dobel: %d", got)
	}
}

func TestAddStickerMetadataEndToEnd(t *testing.T) {
	webp := buildTestWebp()
	out, err := AddStickerMetadata(webp, "Pack Uji", "Publisher Uji")
	if err != nil {
		t.Fatalf("AddStickerMetadata error: %v", err)
	}
	if !strings.Contains(string(out), "Pack Uji") || !strings.Contains(string(out), "Publisher Uji") {
		t.Fatal("metadata pack/publisher tidak ditemukan di hasil")
	}
	if !strings.Contains(string(out), "sticker-pack-name") {
		t.Fatal("json metadata tidak lengkap")
	}
}
