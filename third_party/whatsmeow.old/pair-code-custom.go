// Copyright (c) 2023 Tulir Asokan
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package whatsmeow

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"fmt"
	"strconv"
	"strings"

	"go.mau.fi/util/random"
	"golang.org/x/crypto/pbkdf2"

	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/util/keys"
)

// PairPhoneWithCode is like [Client.PairPhone], but the 8-character linking
// code is chosen by the caller instead of being randomly generated. The code
// is used to encrypt the companion ephemeral public key exactly once (same
// PBKDF2 + AES-CTR construction as the random-code path) and is stored as-is,
// so the primary device must enter that exact code (dashes ignored) to
// complete linking. The code is required and must be exactly 8 alphanumeric
// characters after normalization.
//
// This is a custom method vendored for dongtube-meowbail (pair-code.go in
// upstream only supports randomly generated codes).
func (cli *Client) PairPhoneWithCode(ctx context.Context, phone, customCode string, showPushNotification bool, clientType PairClientType, clientDisplayName string) (string, error) {
	if cli == nil {
		return "", ErrClientIsNil
	}
	// Normalisasi: huruf besar, tanpa tanda hubung/spasi, wajib8 karakter.
	code := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(customCode), "-", ""))
	if n := len([]rune(code)); n != 8 {
		return "", fmt.Errorf("custom pairing code must be exactly 8 characters, got %d", n)
	}

	ephemeralKeyPair := keys.NewKeyPair()
	salt := random.Bytes(32)
	iv := random.Bytes(16)
	linkCodeKey := pbkdf2.Key([]byte(code), salt, 2<<16, 32, sha256.New)
	linkCipherBlock, _ := aes.NewCipher(linkCodeKey)
	encryptedPubkey := ephemeralKeyPair.Pub[:]
	cipher.NewCTR(linkCipherBlock, iv).XORKeyStream(encryptedPubkey, encryptedPubkey)
	ephemeralKey := make([]byte, 80)
	copy(ephemeralKey[0:32], salt)
	copy(ephemeralKey[32:48], iv)
	copy(ephemeralKey[48:80], encryptedPubkey)

	phone = notNumbers.ReplaceAllString(phone, "")
	if len(phone) <= 6 {
		return "", ErrPhoneNumberTooShort
	} else if strings.HasPrefix(phone, "0") {
		return "", ErrPhoneNumberIsNotInternational
	}
	jid := types.NewJID(phone, types.DefaultUserServer)
	resp, err := cli.sendIQ(ctx, infoQuery{
		Namespace: "md",
		Type:      iqSet,
		To:        types.ServerJID,
		Content: []waBinary.Node{{
			Tag: "link_code_companion_reg",
			Attrs: waBinary.Attrs{
				"jid":   jid,
				"stage": "companion_hello",

				"should_show_push_notification": strconv.FormatBool(showPushNotification),
			},
			Content: []waBinary.Node{
				{Tag: "link_code_pairing_wrapped_companion_ephemeral_pub", Content: ephemeralKey},
				{Tag: "companion_server_auth_key_pub", Content: cli.Store.NoiseKey.Pub[:]},
				{Tag: "companion_platform_id", Content: string(clientType)},
				{Tag: "companion_platform_display", Content: clientDisplayName},
				{Tag: "link_code_pairing_nonce", Content: []byte{0}},
			},
		}},
	})
	if err != nil {
		return "", err
	}
	pairingRefNode, ok := resp.GetOptionalChildByTag("link_code_companion_reg", "link_code_pairing_ref")
	if !ok {
		return "", &ElementMissingError{Tag: "link_code_pairing_ref", In: "code link registration response"}
	}
	pairingRef, ok := pairingRefNode.Content.([]byte)
	if !ok {
		return "", fmt.Errorf("unexpected type %T in content of link_code_pairing_ref tag", pairingRefNode.Content)
	}
	// Kode disimpan apa adanya (tanpa strip) karena handleCodePairNotification
	// memakai nilai ini untuk membuka kunci pub primar dengan PBKDF2.
	cli.phoneLinkingCache.Store(&phoneLinkingCache{
		jid:         jid,
		keyPair:     ephemeralKeyPair,
		linkingCode: code,
		pairingRef:  string(pairingRef),
	})
	return code[0:4] + "-" + code[4:], nil
}
