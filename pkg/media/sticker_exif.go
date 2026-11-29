package media

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// FixWebPRIFFHeader memperbaiki ukuran RIFF header file WebP jika dihasilkan dari ffmpeg pipe (yang menulis RIFF size 0)
func FixWebPRIFFHeader(data []byte) []byte {
	if len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		size := uint32(len(data) - 8)
		data[4] = byte(size)
		data[5] = byte(size >> 8)
		data[6] = byte(size >> 16)
		data[7] = byte(size >> 24)
	}
	return data
}

// AddStickerMetadata menyuntikkan metadata EXIF resmi (PackName, Publisher, Emojis) ke dalam binary file WebP menggunakan webpmux
func AddStickerMetadata(webpBytes []byte, packName, publisher string) ([]byte, error) {
	if len(webpBytes) == 0 {
		return nil, fmt.Errorf("webp bytes kosong")
	}

	webpBytes = FixWebPRIFFHeader(webpBytes)

	meta := StickerMetadata{
		PackName:  packName,
		Publisher: publisher,
	}
	exifChunk, err := BuildExifChunk(meta)
	if err != nil {
		return webpBytes, err
	}

	// Suntikkan chunk EXIF langsung dengan Go murni (tanpa bergantung pada
	// binary webpmux yang sering tidak terpasang di server).
	out, err := insertExifChunk(webpBytes, exifChunk)
	if err != nil {
		return webpBytes, nil
	}
	return out, nil
}

// insertExifChunk menyisipkan chunk "EXIF" ke dalam kontainer WebP (RIFF).
// Aturan kontainer WebP: metadata (EXIF) diletakkan setelah chunk VP8X
// (bila ada) dan sebelum data gambar. EXIF lama dibuang agar tidak dobel.
func insertExifChunk(webp []byte, exif []byte) ([]byte, error) {
	if len(webp) < 12 || string(webp[0:4]) != "RIFF" || string(webp[8:12]) != "WEBP" {
		return nil, fmt.Errorf("bukan berkas webp valid")
	}
	type chunk struct {
		tag  string
		data []byte
	}
	var chunks []chunk
	pos := 12
	for pos+8 <= len(webp) {
		tag := string(webp[pos : pos+4])
		size := int(binary.LittleEndian.Uint32(webp[pos+4 : pos+8]))
		end := pos + 8 + size
		if end > len(webp) {
			end = len(webp)
		}
		if tag != "EXIF" { // buang EXIF lama supaya tidak dobel
			chunks = append(chunks, chunk{tag: tag, data: webp[pos+8 : end]})
		}
		pos = end
		if size%2 == 1 {
			pos++ // padding byte genap
		}
	}
	insertAt := -1
	for i, c := range chunks {
		if c.tag == "VP8X" {
			insertAt = i + 1
			break
		}
	}
	if insertAt == -1 {
		// Chunk EXIF hanya valid pada extended format (harus ada VP8X).
		// Tanpa VP8X, jangan menyuntik apa pun - kembalikan berkas asli.
		return webp, nil
	}
	// Set flag EXIF (bit 3, 0x08) di header VP8X supaya parser tahu
	// metadata EXIF ada; tanpa flag ini berkas dianggap tidak konsisten.
	if chunks[insertAt-1].tag == "VP8X" && len(chunks[insertAt-1].data) >= 1 {
		chunks[insertAt-1].data[0] |= 0x08
	}
	merged := make([]chunk, 0, len(chunks)+1)
	merged = append(merged, chunks[:insertAt]...)
	merged = append(merged, chunk{tag: "EXIF", data: exif})
	merged = append(merged, chunks[insertAt:]...)

	var body bytes.Buffer
	body.WriteString("WEBP")
	for _, c := range merged {
		body.WriteString(c.tag)
		var sz [4]byte
		binary.LittleEndian.PutUint32(sz[:], uint32(len(c.data)))
		body.Write(sz[:])
		body.Write(c.data)
		if len(c.data)%2 == 1 {
			body.WriteByte(0)
		}
	}
	riff := make([]byte, 0, body.Len()+8)
	riff = append(riff, 'R', 'I', 'F', 'F')
	var riffSize [4]byte
	binary.LittleEndian.PutUint32(riffSize[:], uint32(body.Len()))
	riff = append(riff, riffSize[:]...)
	riff = append(riff, body.Bytes()...)
	return riff, nil
}
