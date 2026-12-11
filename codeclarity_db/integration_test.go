package codeclarity

import (
	"encoding/json"
	"testing"
)

func TestEncryptedSecretReadsTheKeysTheAPIWrites(t *testing.T) {
	var got EncryptedSecret
	if err := json.Unmarshal([]byte(`{"keyId":"k","nonce":"n","ciphertext":"c"}`), &got); err != nil {
		t.Fatal(err)
	}
	if want := (EncryptedSecret{KeyID: "k", Nonce: "n", Ciphertext: "c"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
