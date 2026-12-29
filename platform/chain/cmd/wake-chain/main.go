package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/odakibrandon-eng/wizard---wake/platform/chain/internal/ledger"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "wake-chain:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: wake-chain <keygen|init|transfer|status|verify> [flags]")
	}
	switch args[0] {
	case "keygen":
		flags := flag.NewFlagSet("keygen", flag.ContinueOnError)
		out := flags.String("out", "", "private key output file (created with mode 0600)")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if *out == "" {
			return errors.New("--out is required")
		}
		key, err := ledger.GeneratePrivateKey()
		if err != nil {
			return err
		}
		if err := ledger.WritePrivateKey(*out, key); err != nil {
			return err
		}
		fmt.Println("address:", ledger.AddressFromPrivateKey(key))
		return nil
	case "init":
		flags := flag.NewFlagSet("init", flag.ContinueOnError)
		dir := flags.String("dir", "", "chain data directory")
		chainID := flags.String("chain-id", "", "unique local chain ID")
		validatorPath := flags.String("validator-key", "", "validator Ed25519 private key")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if *dir == "" || *chainID == "" || *validatorPath == "" {
			return errors.New("--dir, --chain-id and --validator-key are required")
		}
		key, err := ledger.ReadPrivateKey(*validatorPath)
		if err != nil {
			return err
		}
		if err := ledger.Initialize(*dir, *chainID, key); err != nil {
			return err
		}
		fmt.Println("initialized local chain", *chainID)
		return nil
	case "transfer":
		flags := flag.NewFlagSet("transfer", flag.ContinueOnError)
		dir := flags.String("dir", "", "chain data directory")
		senderPath := flags.String("sender-key", "", "sender Ed25519 private key")
		validatorPath := flags.String("validator-key", "", "local validator Ed25519 private key")
		to := flags.String("to", "", "recipient base64 Ed25519 public-key address")
		amount := flags.Uint64("amount", 0, "amount in native atomic units")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if *dir == "" || *senderPath == "" || *validatorPath == "" || *to == "" || *amount == 0 {
			return errors.New("--dir, --sender-key, --validator-key, --to and a positive --amount are required")
		}
		senderKey, err := ledger.ReadPrivateKey(*senderPath)
		if err != nil {
			return err
		}
		validatorKey, err := ledger.ReadPrivateKey(*validatorPath)
		if err != nil {
			return err
		}
		block, err := ledger.Transfer(*dir, senderKey, validatorKey, *to, *amount)
		if err != nil {
			return err
		}
		fmt.Printf("committed block %d: %s\n", block.Height, block.Signature)
		return nil
	case "status":
		flags := flag.NewFlagSet("status", flag.ContinueOnError)
		dir := flags.String("dir", "", "chain data directory")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if *dir == "" {
			return errors.New("--dir is required")
		}
		status, err := ledger.GetStatus(*dir)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(status)
	case "verify":
		flags := flag.NewFlagSet("verify", flag.ContinueOnError)
		dir := flags.String("dir", "", "chain data directory")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if *dir == "" {
			return errors.New("--dir is required")
		}
		if err := ledger.Verify(*dir); err != nil {
			return err
		}
		fmt.Println("chain signatures, links, nonces, and balances verified")
		return nil
	default:
		return fmt.Errorf("unknown command %q; expected keygen, init, transfer, status, or verify", args[0])
	}
}
