package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcutil/bech32"
	"golang.org/x/crypto/ripemd160"
)

func main() {
	privateKey, err := btcec.NewPrivateKey()
	if err != nil {
		panic(err)
	}

	privHex := hex.EncodeToString(privateKey.Serialize())

	publicKey := privateKey.PubKey()
	pubBytes := publicKey.SerializeCompressed()

	sha := sha256.Sum256(pubBytes)

	ripemd160Hash := ripemd160.New()
	ripemd160Hash.Write(sha[:])
	rawAddr := ripemd160Hash.Sum(nil)

	converted, err := bech32.ConvertBits(rawAddr, 8, 5, true)
	if err != nil {
		panic(err)
	}

	cosmosAddress, err := bech32.Encode("arcana", converted)
	if err != nil {
		panic(err)
	}

	fmt.Println("=== Nexus secp256k1 Keypair ===")
	fmt.Println("Private Key:", privHex)
	fmt.Println("Public Key :", hex.EncodeToString(pubBytes))
	fmt.Println("Address    :", cosmosAddress)
}
