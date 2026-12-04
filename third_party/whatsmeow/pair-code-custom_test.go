package whatsmeow

import "testing"

// Kode custom valid harus dikembalikan apa adanya; tidak valid -> acak (8 char juga).
func TestGenerateCustomCompanionEphemeralKey(t *testing.T) {
	_, _, code := generateCustomCompanionEphemeralKey("DONGTUBE")
	if code != "DONGTUBE" {
		t.Fatalf("kode custom berubah: %q", code)
	}
	_, _, rnd := generateCustomCompanionEphemeralKey("")
	if len(rnd) != 8 {
		t.Fatalf("kode acak tidak 8 karakter: %q", rnd)
	}
	_, _, fallback := generateCustomCompanionEphemeralKey("DONGTUB") // 7 char -> fallback acak
	if len(fallback) != 8 {
		t.Fatalf("fallback tidak 8 karakter: %q", fallback)
	}
}
