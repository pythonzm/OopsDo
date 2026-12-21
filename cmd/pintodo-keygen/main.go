package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"

	"pintodo/internal/license"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "genkey":
		pub, priv, err := license.GenerateKeypair()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("PUBLIC_KEY_HEX=" + pub)
		fmt.Println("PRIVATE_KEY_HEX=" + priv)
		fmt.Println("\nBuild PinTodo with embedded public key:")
		fmt.Printf("  go build -tags desktop,production -ldflags \"-w -s -H windowsgui -X pintodo/internal/license.DefaultPublicKeyHex=%s\" .\n", pub)

	case "issue":
		fs := flag.NewFlagSet("issue", flag.ExitOnError)
		priv := fs.String("priv", os.Getenv("PINTODO_LICENSE_PRIVKEY"), "Ed25519 private key hex (or env PINTODO_LICENSE_PRIVKEY)")
		email := fs.String("email", "", "Customer email or handle (optional)")
		channel := fs.String("channel", "direct", "Sales channel: afdian | lemonsqueezy | store | direct")
		days := fs.Int("days", 0, "Validity in days (0 = lifetime)")
		count := fs.Int("count", 1, "Number of keys to generate")
		_ = fs.Parse(os.Args[2:])

		if *priv == "" {
			fmt.Fprintln(os.Stderr, "error: -priv or PINTODO_LICENSE_PRIVKEY is required")
			os.Exit(1)
		}
		if *count < 1 {
			*count = 1
		}
		now := time.Now()
		var exp int64
		if *days > 0 {
			exp = now.AddDate(0, 0, *days).Unix()
		}
		for i := 0; i < *count; i++ {
			key, err := license.Sign(*priv, license.Claims{
				ID:        uuid.NewString(),
				Email:     *email,
				Tier:      license.TierPro,
				IssuedAt:  now.Unix(),
				ExpiresAt: exp,
				Channel:   *channel,
			})
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
			fmt.Println(key)
		}

	case "verify":
		fs := flag.NewFlagSet("verify", flag.ExitOnError)
		pub := fs.String("pub", os.Getenv("PINTODO_LICENSE_PUBKEY"), "Ed25519 public key hex (or env PINTODO_LICENSE_PUBKEY)")
		key := fs.String("key", "", "License key to verify")
		_ = fs.Parse(os.Args[2:])

		v := license.NewVerifier(*pub, time.Now)
		st, err := v.VerifyOffline(*key)
		if err != nil {
			fmt.Fprintf(os.Stderr, "INVALID: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("VALID: tier=%s channel=%s email=%s expiresAt=%d\n", st.Tier, st.Channel, st.Email, st.ExpiresAt)

	default:
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `Usage:
  pintodo-keygen genkey
  pintodo-keygen issue -priv <HEX> [-email user@example.com] [-channel afdian] [-days 0] [-count 1]
  pintodo-keygen verify -pub <HEX> -key <PINTODO-PRO-...>`)
}
