package runtimeartifact

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"strings"
	"testing"
)

func TestCanonicalRepresentationPreservesNativeSigningRules(t *testing.T) {
	b, err := CanonicalJSON(map[string]any{"z": json.Number("9007199254740993"), "a": map[string]any{"text": "<>&π"}})
	if err != nil || string(b) != `{"a":{"text":"<>&π"},"z":9007199254740993}` {
		t.Fatalf("native signing preimage changed: %s %v", b, err)
	}
}
func TestSignatureUsesOwnerKeyAndOriginalNumericPrecision(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	public := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
	m := map[string]any{"exact": json.Number("9007199254740993"), "scope": "<pack>", "archive": map[string]any{"sha256": strings.Repeat("a", 64), "size": 1234}}
	signed, err := CanonicalJSON(m)
	if err != nil {
		t.Fatal(err)
	}
	m["signature"] = map[string]any{"keyId": "fixture-owner", "algorithm": "ed25519", "valueBase64": base64.StdEncoding.EncodeToString(ed25519.Sign(key, signed))}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Verify(data, "fixture-owner", public)
	if err != nil || got["exact"] != json.Number("9007199254740993") {
		t.Fatalf("valid owner signature refused: %v", err)
	}
	for _, p := range []struct{ id, key string }{{"other", public}, {"fixture-owner", "malformed PEM"}} {
		if _, err := Verify(data, p.id, p.key); err == nil {
			t.Fatal("untrusted owner accepted")
		}
	}
	altered := []byte(strings.Replace(string(data), "9007199254740993", "9007199254740992", 1))
	if _, err := Verify(altered, "fixture-owner", public); err == nil {
		t.Fatal("changed number accepted")
	}
	for _, replacement := range [][2]string{{strings.Repeat("a", 64), strings.Repeat("b", 64)}, {`"size":1234`, `"size":1235`}} {
		altered := []byte(strings.Replace(string(data), replacement[0], replacement[1], 1))
		if bytes.Equal(altered, data) {
			t.Fatal("archive mutation did not change fixture")
		}
		if _, err := Verify(altered, "fixture-owner", public); err == nil {
			t.Fatal("changed archive hash/size accepted")
		}
	}
}

func TestSignatureRequiresExactKeyIDAndKey(t *testing.T) {
	signed := []byte(`{"artifactId":"fixture","schemaVersion":1}`)
	keys := make(map[string]string)
	signatures := make(map[string]string)
	for _, id := range []string{"previous", "current"} {
		pub, key, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		der, err := x509.MarshalPKIXPublicKey(pub)
		if err != nil {
			t.Fatal(err)
		}
		keys[id] = string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
		signatures[id] = base64.StdEncoding.EncodeToString(ed25519.Sign(key, signed))
	}
	for _, tc := range []struct {
		id, signer string
		accepted   bool
	}{
		{"previous", "previous", true},
		{"current", "current", true},
		{"previous", "current", false},
		{"current", "previous", false},
		{"unknown", "current", false},
		{"Current", "current", false},
	} {
		t.Run(tc.id+"/"+tc.signer, func(t *testing.T) {
			data, err := json.Marshal(map[string]any{
				"artifactId": "fixture", "schemaVersion": 1,
				"signature": map[string]string{
					"keyId": tc.id, "algorithm": "ed25519", "valueBase64": signatures[tc.signer],
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := VerifyWithKeys(data, keys); (err == nil) != tc.accepted {
				t.Fatalf("signature acceptance differs from trust policy: %v", err)
			}
		})
	}
}
