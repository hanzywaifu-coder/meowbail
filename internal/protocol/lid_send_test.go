package protocol

import (
	"testing"

	"go.mau.fi/whatsmeow/types"
)

// Chat @lid yang punya mapping harus diubah ke PN; yang tidak punya mapping
// tetap @lid; grup/saluran tidak disentuh.
func TestResolveChatJID(t *testing.T) {
	c := &Client{LIDResolver: NewLIDResolver()}
	c.LIDResolver.RegisterMapping("123456789012345@lid", "628123456789@s.whatsapp.net")

	lid := types.NewJID("123456789012345", types.HiddenUserServer)
	got := c.resolveChatJID(lid)
	if got.Server != types.DefaultUserServer || got.User != "628123456789" {
		t.Fatalf("LID tidak ter-resolve ke PN: %s", got.String())
	}

	unknown := types.NewJID("999999999999999", types.HiddenUserServer)
	if got := c.resolveChatJID(unknown); got.Server != types.HiddenUserServer {
		t.Fatalf("LID tanpa mapping berubah: %s", got.String())
	}

	group := types.NewJID("120363123456789012", types.GroupServer)
	if got := c.resolveChatJID(group); got.Server != types.GroupServer {
		t.Fatalf("grup ikut berubah: %s", got.String())
	}
}
