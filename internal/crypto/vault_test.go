package crypto

import "testing"

func TestVaultRoundTripAndContextBinding(t *testing.T) {
	vault, err := NewVault("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := vault.Encrypt([]byte("top-secret"), "credential:one")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := vault.Decrypt(ciphertext, "credential:one")
	if err != nil || string(plain) != "top-secret" {
		t.Fatalf("round trip failed: %q %v", plain, err)
	}
	if _, err := vault.Decrypt(ciphertext, "credential:two"); err == nil {
		t.Fatal("ciphertext must be bound to its context")
	}
}
