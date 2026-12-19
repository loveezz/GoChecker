package main

import (
	"fmt"
	"os"

	"marchecker-license-server/internal/crypto"
)

func main() {
	priv, pub, keyID, err := crypto.GenerateKeypair()
	if err != nil {
		fmt.Fprintf(os.Stderr, "keygen failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Key ID: %s\n\n", keyID)
	fmt.Printf("SERVER ONLY (set ED25519_PRIVATE_KEY — NEVER embed in client!):\n%s\n\n", priv)
	fmt.Printf("CLIENT PUBLIC KEY (inject into Marchecker desktop build via -ldflags):\n%s\n", pub)
}
