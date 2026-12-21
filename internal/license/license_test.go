package license

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestOfflineEd25519SignVerifyAndTamperRejection(t *testing.T) {
	pubHex, privHex, err := GenerateKeypair()
	if err != nil {
		t.Fatalf("GenerateKeypair failed: %v", err)
	}

	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	v := NewVerifier(pubHex, func() time.Time { return now })

	// 1. Lifetime Pro license
	key, err := Sign(privHex, Claims{
		ID:       "ord-001",
		Email:    "pro@example.com",
		Tier:     TierPro,
		IssuedAt: now.Unix(),
		Channel:  "afdian",
	})
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}
	if !strings.HasPrefix(key, KeyPrefix) {
		t.Fatalf("expected prefix %s, got %s", KeyPrefix, key)
	}

	st, err := v.VerifyOffline(key)
	if err != nil || !st.Active || st.Tier != TierPro || st.Email != "pro@example.com" || st.Channel != "afdian" {
		t.Fatalf("VerifyOffline failed: st=%+v err=%v", st, err)
	}

	// 2. Tampering with trailing base64 padding bits OR signature body bytes must both be rejected
	tamperedTail := key[:len(key)-1] + "A"
	if tamperedTail == key {
		tamperedTail = key[:len(key)-1] + "B"
	}
	if st2, err := v.VerifyOffline(tamperedTail); err == nil || st2.Active {
		t.Fatalf("expected tampered tail rejected, got st=%+v err=%v", st2, err)
	}
	dotIdx := strings.LastIndex(key, ".")
	mid := dotIdx + 5
	repl := byte('A')
	if key[mid] == 'A' {
		repl = 'B'
	}
	tamperedMid := key[:mid] + string(repl) + key[mid+1:]
	if st2m, err := v.VerifyOffline(tamperedMid); err == nil || st2m.Active {
		t.Fatalf("expected tampered signature body rejected, got st=%+v err=%v", st2m, err)
	}

	// 3. Expired key must fail
	expKey, err := Sign(privHex, Claims{
		ID:        "ord-002",
		Tier:      TierPro,
		IssuedAt:  now.Add(-48 * time.Hour).Unix(),
		ExpiresAt: now.Add(-1 * time.Hour).Unix(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if st3, err := v.VerifyOffline(expKey); err == nil || st3.Active {
		t.Fatalf("expected expired key rejected, got st=%+v err=%v", st3, err)
	}

	// 4. Wrong public key must fail
	otherPub, _, _ := GenerateKeypair()
	vOther := NewVerifier(otherPub, func() time.Time { return now })
	if st4, err := vOther.VerifyOffline(key); err == nil || st4.Active {
		t.Fatalf("expected wrong public key to fail, got st=%+v err=%v", st4, err)
	}
}

func TestLemonSqueezyOnlineFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		k := r.FormValue("license_key")
		w.Header().Set("Content-Type", "application/json")
		if k == "LS-VALID-KEY-1234" {
			_, _ = w.Write([]byte(`{"valid":true,"license_key":{"status":"active"},"meta":{"store_id":123,"customer_email":"buyer@example.com"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"valid":false,"error":"key not found"}`))
	}))
	defer srv.Close()

	v := NewVerifier("", time.Now)
	v.lsEndpoint = srv.URL
	v.httpClient = srv.Client()

	st, err := v.Verify(context.Background(), "LS-VALID-KEY-1234")
	if err != nil || !st.Active || st.Tier != TierPro || st.Channel != "lemonsqueezy" {
		t.Fatalf("expected valid LS key, got st=%+v err=%v", st, err)
	}

	if stBad, err := v.Verify(context.Background(), "LS-INVALID"); err == nil || stBad.Active {
		t.Fatalf("expected invalid LS key rejected, got st=%+v err=%v", stBad, err)
	}
}
