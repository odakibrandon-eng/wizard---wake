package ledger

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const InitialSupply uint64 = 1_000_000_000

const chainFileName = "chain.json"

type Transaction struct {
	ChainID   string `json:"chain_id"`
	From      string `json:"from"`
	To        string `json:"to"`
	Nonce     uint64 `json:"nonce"`
	Amount    uint64 `json:"amount"`
	PublicKey string `json:"public_key"`
	Signature string `json:"signature"`
}

type Block struct {
	ChainID      string            `json:"chain_id"`
	Height       uint64            `json:"height"`
	Timestamp    int64             `json:"timestamp"`
	PreviousHash string            `json:"previous_hash"`
	Validator    string            `json:"validator"`
	Allocations  map[string]uint64 `json:"allocations,omitempty"`
	Transactions []Transaction     `json:"transactions"`
	Signature    string            `json:"signature"`
}

type chainFile struct {
	ChainID   string  `json:"chain_id"`
	Validator string  `json:"validator"`
	Blocks    []Block `json:"blocks"`
}

type Status struct {
	ChainID   string            `json:"chain_id"`
	Height    uint64            `json:"height"`
	LastHash  string            `json:"last_hash"`
	Accounts  map[string]uint64 `json:"balances"`
	NextNonce map[string]uint64 `json:"next_nonces"`
}

type unsignedBlock struct {
	ChainID      string            `json:"chain_id"`
	Height       uint64            `json:"height"`
	Timestamp    int64             `json:"timestamp"`
	PreviousHash string            `json:"previous_hash"`
	Validator    string            `json:"validator"`
	Allocations  map[string]uint64 `json:"allocations,omitempty"`
	Transactions []Transaction     `json:"transactions"`
}

type unsignedTransaction struct {
	ChainID   string `json:"chain_id"`
	From      string `json:"from"`
	To        string `json:"to"`
	Nonce     uint64 `json:"nonce"`
	Amount    uint64 `json:"amount"`
	PublicKey string `json:"public_key"`
}

type state struct {
	balances map[string]uint64
	nonces   map[string]uint64
}

func GeneratePrivateKey() (ed25519.PrivateKey, error) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	return privateKey, err
}

func AddressFromPublicKey(publicKey ed25519.PublicKey) string {
	return base64.StdEncoding.EncodeToString(publicKey)
}

func AddressFromPrivateKey(privateKey ed25519.PrivateKey) string {
	return AddressFromPublicKey(privateKey.Public().(ed25519.PublicKey))
}

func ReadPrivateKey(path string) (ed25519.PrivateKey, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat private key: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("private key must be a regular file")
	}
	if info.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("private key file permissions must not allow group or other access")
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read private key: %w", err)
	}
	keyBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(encoded)))
	if err != nil {
		return nil, fmt.Errorf("decode private key: %w", err)
	}
	if len(keyBytes) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("private key must be %d bytes", ed25519.PrivateKeySize)
	}
	return ed25519.PrivateKey(keyBytes), nil
}

func WritePrivateKey(path string, privateKey ed25519.PrivateKey) error {
	if len(privateKey) != ed25519.PrivateKeySize {
		return fmt.Errorf("private key must be %d bytes", ed25519.PrivateKeySize)
	}
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("refusing to overwrite existing key file %q", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check key path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create key directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create private key: %w", err)
	}
	_, writeErr := io.WriteString(file, base64.StdEncoding.EncodeToString(privateKey)+"\n")
	closeErr := file.Close()
	if writeErr != nil {
		_ = os.Remove(path)
		return fmt.Errorf("write private key: %w", writeErr)
	}
	if closeErr != nil {
		_ = os.Remove(path)
		return fmt.Errorf("close private key: %w", closeErr)
	}
	return nil
}

func Initialize(dir, chainID string, validatorKey ed25519.PrivateKey) error {
	if strings.TrimSpace(chainID) == "" {
		return errors.New("chain ID must not be empty")
	}
	if len(validatorKey) != ed25519.PrivateKeySize {
		return errors.New("invalid validator private key")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create chain directory: %w", err)
	}
	path := filepath.Join(dir, chainFileName)
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("chain already exists at %q", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check chain path: %w", err)
	}
	validator := AddressFromPrivateKey(validatorKey)
	genesis := Block{
		ChainID:      chainID,
		Height:       0,
		Timestamp:    time.Now().Unix(),
		Validator:    validator,
		Allocations:  map[string]uint64{validator: InitialSupply},
		Transactions: []Transaction{},
	}
	signBlock(&genesis, validatorKey)
	data := chainFile{ChainID: chainID, Validator: validator, Blocks: []Block{genesis}}
	if err := writeChain(dir, data); err != nil {
		return err
	}
	return nil
}

func Transfer(dir string, senderKey, validatorKey ed25519.PrivateKey, recipient string, amount uint64) (Block, error) {
	if len(senderKey) != ed25519.PrivateKeySize || len(validatorKey) != ed25519.PrivateKeySize {
		return Block{}, errors.New("invalid sender or validator private key")
	}
	if amount == 0 {
		return Block{}, errors.New("transfer amount must be greater than zero")
	}
	if _, err := decodeAddress(recipient); err != nil {
		return Block{}, fmt.Errorf("invalid recipient address: %w", err)
	}
	data, currentState, err := loadAndVerify(dir)
	if err != nil {
		return Block{}, err
	}
	validator := AddressFromPrivateKey(validatorKey)
	if validator != data.Validator {
		return Block{}, errors.New("validator key does not match this chain")
	}
	sender := AddressFromPrivateKey(senderKey)
	if sender == recipient {
		return Block{}, errors.New("sender and recipient must differ")
	}
	pubKey := senderKey.Public().(ed25519.PublicKey)
	tx := Transaction{
		ChainID:   data.ChainID,
		From:      sender,
		To:        recipient,
		Nonce:     currentState.nonces[sender] + 1,
		Amount:    amount,
		PublicKey: base64.StdEncoding.EncodeToString(pubKey),
	}
	signature := ed25519.Sign(senderKey, transactionBytes(tx))
	tx.Signature = base64.StdEncoding.EncodeToString(signature)
	if err := applyTransaction(currentState, tx, data.ChainID); err != nil {
		return Block{}, err
	}

	last := data.Blocks[len(data.Blocks)-1]
	block := Block{
		ChainID:      data.ChainID,
		Height:       last.Height + 1,
		Timestamp:    time.Now().Unix(),
		PreviousHash: blockHash(last),
		Validator:    data.Validator,
		Transactions: []Transaction{tx},
	}
	signBlock(&block, validatorKey)
	data.Blocks = append(data.Blocks, block)
	if err := writeChain(dir, data); err != nil {
		return Block{}, err
	}
	return block, nil
}

func GetStatus(dir string) (Status, error) {
	data, currentState, err := loadAndVerify(dir)
	if err != nil {
		return Status{}, err
	}
	last := data.Blocks[len(data.Blocks)-1]
	return Status{
		ChainID:   data.ChainID,
		Height:    last.Height,
		LastHash:  blockHash(last),
		Accounts:  currentState.balances,
		NextNonce: nextNonces(currentState),
	}, nil
}

func Verify(dir string) error {
	_, _, err := loadAndVerify(dir)
	return err
}

func loadAndVerify(dir string) (chainFile, state, error) {
	path := filepath.Join(dir, chainFileName)
	file, err := os.Open(path)
	if err != nil {
		return chainFile{}, state{}, fmt.Errorf("open chain: %w", err)
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	var data chainFile
	if err := decoder.Decode(&data); err != nil {
		return chainFile{}, state{}, fmt.Errorf("decode chain: %w", err)
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return chainFile{}, state{}, errors.New("chain file contains trailing data")
	}
	currentState, err := validateChain(data)
	if err != nil {
		return chainFile{}, state{}, fmt.Errorf("verify chain: %w", err)
	}
	return data, currentState, nil
}

func validateChain(data chainFile) (state, error) {
	if strings.TrimSpace(data.ChainID) == "" || len(data.Blocks) == 0 {
		return state{}, errors.New("chain ID and genesis block are required")
	}
	validatorKey, err := decodeAddress(data.Validator)
	if err != nil {
		return state{}, fmt.Errorf("invalid validator address: %w", err)
	}
	first := data.Blocks[0]
	if first.ChainID != data.ChainID || first.Height != 0 || first.PreviousHash != "" || first.Validator != data.Validator {
		return state{}, errors.New("invalid genesis header")
	}
	if len(first.Transactions) != 0 || len(first.Allocations) != 1 || first.Allocations[data.Validator] != InitialSupply {
		return state{}, errors.New("invalid genesis allocations")
	}
	if !validBlockSignature(first, validatorKey) {
		return state{}, errors.New("invalid genesis signature")
	}
	currentState := state{
		balances: map[string]uint64{data.Validator: InitialSupply},
		nonces:   make(map[string]uint64),
	}
	previous := first
	for index := 1; index < len(data.Blocks); index++ {
		block := data.Blocks[index]
		if block.ChainID != data.ChainID || block.Height != uint64(index) {
			return state{}, fmt.Errorf("invalid block sequence at height %d", index)
		}
		if block.PreviousHash != blockHash(previous) || block.Validator != data.Validator {
			return state{}, fmt.Errorf("invalid block linkage or validator at height %d", index)
		}
		if len(block.Allocations) != 0 || len(block.Transactions) == 0 {
			return state{}, fmt.Errorf("invalid block contents at height %d", index)
		}
		if !validBlockSignature(block, validatorKey) {
			return state{}, fmt.Errorf("invalid block signature at height %d", index)
		}
		for _, tx := range block.Transactions {
			if err := applyTransaction(currentState, tx, data.ChainID); err != nil {
				return state{}, fmt.Errorf("invalid transaction in block %d: %w", index, err)
			}
		}
		previous = block
	}
	return currentState, nil
}

func applyTransaction(currentState state, tx Transaction, chainID string) error {
	if tx.ChainID != chainID {
		return errors.New("transaction chain ID mismatch")
	}
	publicKey, err := base64.StdEncoding.DecodeString(tx.PublicKey)
	if err != nil || len(publicKey) != ed25519.PublicKeySize {
		return errors.New("invalid transaction public key")
	}
	if AddressFromPublicKey(ed25519.PublicKey(publicKey)) != tx.From {
		return errors.New("transaction sender does not match public key")
	}
	if _, err := decodeAddress(tx.To); err != nil {
		return errors.New("invalid transaction recipient")
	}
	if tx.From == tx.To || tx.Amount == 0 {
		return errors.New("self-transfer and zero-value transfer are not allowed")
	}
	if tx.Nonce == 0 || currentState.nonces[tx.From] == math.MaxUint64 || tx.Nonce != currentState.nonces[tx.From]+1 {
		return errors.New("invalid transaction nonce")
	}
	signature, err := base64.StdEncoding.DecodeString(tx.Signature)
	if err != nil || len(signature) != ed25519.SignatureSize ||
		!ed25519.Verify(ed25519.PublicKey(publicKey), transactionBytes(tx), signature) {
		return errors.New("invalid transaction signature")
	}
	senderBalance := currentState.balances[tx.From]
	if senderBalance < tx.Amount {
		return errors.New("insufficient balance")
	}
	recipientBalance := currentState.balances[tx.To]
	if math.MaxUint64-recipientBalance < tx.Amount {
		return errors.New("recipient balance overflow")
	}
	currentState.balances[tx.From] = senderBalance - tx.Amount
	currentState.balances[tx.To] = recipientBalance + tx.Amount
	currentState.nonces[tx.From] = tx.Nonce
	return nil
}

func signBlock(block *Block, privateKey ed25519.PrivateKey) {
	signature := ed25519.Sign(privateKey, []byte(blockHash(*block)))
	block.Signature = base64.StdEncoding.EncodeToString(signature)
}

func validBlockSignature(block Block, publicKey ed25519.PublicKey) bool {
	signature, err := base64.StdEncoding.DecodeString(block.Signature)
	return err == nil && len(signature) == ed25519.SignatureSize &&
		ed25519.Verify(publicKey, []byte(blockHash(block)), signature)
}

func blockHash(block Block) string {
	payload, _ := json.Marshal(unsignedBlock{
		ChainID:      block.ChainID,
		Height:       block.Height,
		Timestamp:    block.Timestamp,
		PreviousHash: block.PreviousHash,
		Validator:    block.Validator,
		Allocations:  block.Allocations,
		Transactions: block.Transactions,
	})
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func transactionBytes(tx Transaction) []byte {
	payload, _ := json.Marshal(unsignedTransaction{
		ChainID:   tx.ChainID,
		From:      tx.From,
		To:        tx.To,
		Nonce:     tx.Nonce,
		Amount:    tx.Amount,
		PublicKey: tx.PublicKey,
	})
	return payload
}

func decodeAddress(address string) (ed25519.PublicKey, error) {
	decoded, err := base64.StdEncoding.DecodeString(address)
	if err != nil || len(decoded) != ed25519.PublicKeySize ||
		AddressFromPublicKey(ed25519.PublicKey(decoded)) != address {
		return nil, errors.New("address must be a canonical base64 Ed25519 public key")
	}
	return ed25519.PublicKey(decoded), nil
}

func writeChain(dir string, data chainFile) error {
	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("encode chain: %w", err)
	}
	temp, err := os.CreateTemp(dir, ".chain-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary chain file: %w", err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := temp.Chmod(0o600); err != nil {
		_ = temp.Close()
		return fmt.Errorf("protect temporary chain file: %w", err)
	}
	if _, err := temp.Write(encoded); err != nil {
		_ = temp.Close()
		return fmt.Errorf("write chain: %w", err)
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return fmt.Errorf("sync chain: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close chain: %w", err)
	}
	if err := os.Rename(tempPath, filepath.Join(dir, chainFileName)); err != nil {
		return fmt.Errorf("persist chain: %w", err)
	}
	return nil
}

func nextNonces(currentState state) map[string]uint64 {
	result := make(map[string]uint64, len(currentState.balances))
	for address := range currentState.balances {
		nonce := currentState.nonces[address]
		if nonce < math.MaxUint64 {
			result[address] = nonce + 1
		}
	}
	return result
}
