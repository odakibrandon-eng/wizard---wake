package ledger

import (
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalChainTransferAndVerification(t *testing.T) {
	dir := t.TempDir()
	validatorKey := testKey(t)
	recipientKey := testKey(t)
	if err := Initialize(dir, "wake-local-1", validatorKey); err != nil {
		t.Fatal(err)
	}
	block, err := Transfer(dir, validatorKey, validatorKey, AddressFromPrivateKey(recipientKey), 125)
	if err != nil {
		t.Fatal(err)
	}
	if block.Height != 1 {
		t.Fatalf("height = %d, want 1", block.Height)
	}
	status, err := GetStatus(dir)
	if err != nil {
		t.Fatal(err)
	}
	if status.Accounts[AddressFromPrivateKey(validatorKey)] != InitialSupply-125 {
		t.Fatalf("unexpected validator balance: %d", status.Accounts[AddressFromPrivateKey(validatorKey)])
	}
	if status.Accounts[AddressFromPrivateKey(recipientKey)] != 125 {
		t.Fatalf("unexpected recipient balance: %d", status.Accounts[AddressFromPrivateKey(recipientKey)])
	}
	if status.NextNonce[AddressFromPrivateKey(validatorKey)] != 2 {
		t.Fatalf("next nonce = %d, want 2", status.NextNonce[AddressFromPrivateKey(validatorKey)])
	}
	if status.NextNonce[AddressFromPrivateKey(recipientKey)] != 1 {
		t.Fatalf("new account next nonce = %d, want 1", status.NextNonce[AddressFromPrivateKey(recipientKey)])
	}
	if err := Verify(dir); err != nil {
		t.Fatalf("verify persisted chain: %v", err)
	}
}

func TestPrivateKeyFilePermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wallet.key")
	privateKey := testKey(t)
	if err := WritePrivateKey(path, privateKey); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("key file mode = %o, want 600", info.Mode().Perm())
	}
	readKey, err := ReadPrivateKey(path)
	if err != nil {
		t.Fatal(err)
	}
	if AddressFromPrivateKey(readKey) != AddressFromPrivateKey(privateKey) {
		t.Fatal("read key does not match written key")
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadPrivateKey(path); err == nil {
		t.Fatal("expected insecure key permissions to be rejected")
	}
}

func TestRejectsUnauthorizedValidatorAndUnfundedTransfer(t *testing.T) {
	dir := t.TempDir()
	validatorKey := testKey(t)
	senderKey := testKey(t)
	recipientKey := testKey(t)
	if err := Initialize(dir, "wake-local-1", validatorKey); err != nil {
		t.Fatal(err)
	}
	if _, err := Transfer(dir, validatorKey, testKey(t), AddressFromPrivateKey(recipientKey), 1); err == nil {
		t.Fatal("expected mismatched validator key to be rejected")
	}
	if _, err := Transfer(dir, senderKey, validatorKey, AddressFromPrivateKey(recipientKey), 1); err == nil {
		t.Fatal("expected unfunded transfer to be rejected")
	}
}

func TestDetectsTamperedBlock(t *testing.T) {
	dir := t.TempDir()
	validatorKey := testKey(t)
	recipientKey := testKey(t)
	if err := Initialize(dir, "wake-local-1", validatorKey); err != nil {
		t.Fatal(err)
	}
	if _, err := Transfer(dir, validatorKey, validatorKey, AddressFromPrivateKey(recipientKey), 10); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, chainFileName)
	var data chainFile
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(contents, &data); err != nil {
		t.Fatal(err)
	}
	data.Blocks[1].Transactions[0].Amount++
	contents, err = json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir); err == nil {
		t.Fatal("expected tampered transaction to invalidate the chain")
	}
}

func testKey(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	privateKey, err := GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	return privateKey
}
