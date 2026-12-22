package license

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const KeyPrefix = "PINTODO-PRO-"

// DefaultPublicKeyHex is replaced at release build time via:
//   -ldflags "-X pintodo/internal/license.DefaultPublicKeyHex=<64-hex-chars>"
// When left empty in dev/open builds, only an explicitly injected public key verifies offline keys.
var DefaultPublicKeyHex = ""

// LemonSqueezyStoreID optionally restricts online LemonSqueezy license activation to a specific store.
var LemonSqueezyStoreID = ""

// PurchaseURLZh and PurchaseURLEn are injected at build time via -ldflags to open
// your checkout pages (e.g. Afdian / LemonSqueezy) directly from the in-app Pro card.
var (
	PurchaseURLZh = "https://github.com/pythonzm/todo#free-vs-pintodo-pro-%E4%B9%B0%E6%96%AD%E6%8E%88%E6%9D%83%E4%B8%8E%E5%8F%91%E5%8D%A1"
	PurchaseURLEn = "https://github.com/pythonzm/todo#free-vs-pintodo-pro-%E4%B9%B0%E6%96%AD%E6%8E%88%E6%9D%83%E4%B8%8E%E5%8F%91%E5%8D%A1"
)

type PurchaseLinks struct {
	Zh string `json:"zh"`
	En string `json:"en"`
}

func DefaultPurchaseLinks() PurchaseLinks {
	return PurchaseLinks{
		Zh: strings.TrimSpace(PurchaseURLZh),
		En: strings.TrimSpace(PurchaseURLEn),
	}
}

type Tier string

const (
	TierFree Tier = "free"
	TierPro  Tier = "pro"
)

type Claims struct {
	ID        string `json:"id"`
	Email     string `json:"email,omitempty"`
	Tier      Tier   `json:"tier"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp,omitempty"` // 0 = lifetime buy-once license
	Channel   string `json:"ch,omitempty"`  // "afdian" | "lemonsqueezy" | "store" | "direct"
}

type Status struct {
	Tier      Tier   `json:"tier"`
	Active    bool   `json:"active"`
	MaskedKey string `json:"maskedKey,omitempty"`
	Email     string `json:"email,omitempty"`
	Channel   string `json:"channel,omitempty"`
	ExpiresAt int64  `json:"expiresAt,omitempty"`
	Error     string `json:"error,omitempty"`
}

func FreeStatus() Status {
	return Status{Tier: TierFree, Active: false}
}

// GenerateKeypair creates a fresh Ed25519 keypair for cmd/pintodo-keygen.
func GenerateKeypair() (pubHex, privHex string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return hex.EncodeToString(pub), hex.EncodeToString(priv), nil
}

// Sign encodes claims into an offline-verifiable PINTODO-PRO-<payload>.<sig> license key.
func Sign(privHex string, claims Claims) (string, error) {
	privBytes, err := hex.DecodeString(strings.TrimSpace(privHex))
	if err != nil {
		return "", fmt.Errorf("invalid private key hex: %w", err)
	}
	if len(privBytes) != ed25519.PrivateKeySize {
		return "", fmt.Errorf("invalid private key length: got %d want %d", len(privBytes), ed25519.PrivateKeySize)
	}
	if claims.Tier == "" {
		claims.Tier = TierPro
	}
	if claims.IssuedAt == 0 {
		claims.IssuedAt = time.Now().Unix()
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	sig := ed25519.Sign(ed25519.PrivateKey(privBytes), payload)
	enc := base64.RawURLEncoding
	return KeyPrefix + enc.EncodeToString(payload) + "." + enc.EncodeToString(sig), nil
}

type Verifier struct {
	pubKey     ed25519.PublicKey
	nowFn      func() time.Time
	httpClient *http.Client
	lsEndpoint string
}

func NewVerifier(pubHex string, nowFn func() time.Time) *Verifier {
	if nowFn == nil {
		nowFn = time.Now
	}
	v := &Verifier{
		nowFn:      nowFn,
		httpClient: &http.Client{Timeout: 12 * time.Second},
		lsEndpoint: "https://api.lemonsqueezy.com/v1/licenses/validate",
	}
	trimmed := strings.TrimSpace(pubHex)
	if trimmed != "" {
		if b, err := hex.DecodeString(trimmed); err == nil && len(b) == ed25519.PublicKeySize {
			v.pubKey = ed25519.PublicKey(b)
		}
	}
	return v
}

func NewDefaultVerifier() *Verifier {
	return NewVerifier(DefaultPublicKeyHex, time.Now)
}

func (v *Verifier) VerifyOffline(rawKey string) (Status, error) {
	key := strings.TrimSpace(rawKey)
	if key == "" {
		return FreeStatus(), nil
	}
	if !strings.HasPrefix(key, KeyPrefix) {
		return FreeStatus(), errors.New("invalid license key format")
	}
	if len(v.pubKey) != ed25519.PublicKeySize {
		return FreeStatus(), errors.New("license verification key not configured in this build")
	}

	body := strings.TrimPrefix(key, KeyPrefix)
	parts := strings.Split(body, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return FreeStatus(), errors.New("malformed license key")
	}

	enc := base64.RawURLEncoding.Strict()
	payload, err := enc.DecodeString(parts[0])
	if err != nil {
		return FreeStatus(), errors.New("invalid license payload encoding")
	}
	sig, err := enc.DecodeString(parts[1])
	if err != nil || len(sig) != ed25519.SignatureSize {
		return FreeStatus(), errors.New("invalid license signature encoding")
	}
	if !ed25519.Verify(v.pubKey, payload, sig) {
		return FreeStatus(), errors.New("license signature verification failed")
	}

	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return FreeStatus(), errors.New("invalid license claims")
	}
	if claims.Tier != TierPro {
		return FreeStatus(), errors.New("license tier is not Pro")
	}
	if claims.ExpiresAt > 0 && v.nowFn().Unix() > claims.ExpiresAt {
		return Status{
			Tier:      TierFree,
			Active:    false,
			MaskedKey: MaskKey(key),
			Email:     claims.Email,
			Channel:   claims.Channel,
			ExpiresAt: claims.ExpiresAt,
			Error:     "license expired",
		}, errors.New("license expired")
	}

	return Status{
		Tier:      TierPro,
		Active:    true,
		MaskedKey: MaskKey(key),
		Email:     claims.Email,
		Channel:   claims.Channel,
		ExpiresAt: claims.ExpiresAt,
	}, nil
}

// ValidateOnlineLemonSqueezy provides an optional online validation fallback for LemonSqueezy keys
// (non PINTODO-PRO- keys) when a customer pastes a LemonSqueezy license key directly.
func (v *Verifier) ValidateOnlineLemonSqueezy(ctx context.Context, rawKey string) (Status, error) {
	key := strings.TrimSpace(rawKey)
	if key == "" {
		return FreeStatus(), errors.New("empty license key")
	}
	form := url.Values{}
	form.Set("license_key", key)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.lsEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return FreeStatus(), err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return FreeStatus(), fmt.Errorf("license server unreachable: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return FreeStatus(), err
	}
	var parsed struct {
		Valid      bool   `json:"valid"`
		Error      string `json:"error"`
		LicenseKey struct {
			Status    string `json:"status"`
			ExpiresAt string `json:"expires_at"`
		} `json:"license_key"`
		Meta struct {
			StoreID       int    `json:"store_id"`
			CustomerEmail string `json:"customer_email"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return FreeStatus(), fmt.Errorf("invalid license server response (HTTP %d)", resp.StatusCode)
	}
	if !parsed.Valid || (parsed.LicenseKey.Status != "" && parsed.LicenseKey.Status != "active") {
		msg := parsed.Error
		if msg == "" {
			msg = "license key is not valid"
		}
		return FreeStatus(), errors.New(msg)
	}
	if LemonSqueezyStoreID != "" && fmt.Sprintf("%d", parsed.Meta.StoreID) != LemonSqueezyStoreID {
		return FreeStatus(), errors.New("license key does not belong to PinTodo store")
	}

	var exp int64
	if parsed.LicenseKey.ExpiresAt != "" {
		if t, err := time.Parse(time.RFC3339, parsed.LicenseKey.ExpiresAt); err == nil {
			exp = t.Unix()
		}
	}
	return Status{
		Tier:      TierPro,
		Active:    true,
		MaskedKey: MaskKey(key),
		Email:     parsed.Meta.CustomerEmail,
		Channel:   "lemonsqueezy",
		ExpiresAt: exp,
	}, nil
}

// Verify attempts offline Ed25519 verification for PINTODO-PRO- keys, and falls back
// to online LemonSqueezy validation when ctx != nil for third-party keys.
func (v *Verifier) Verify(ctx context.Context, rawKey string) (Status, error) {
	trimmed := strings.TrimSpace(rawKey)
	if trimmed == "" {
		return FreeStatus(), nil
	}
	if strings.HasPrefix(trimmed, KeyPrefix) {
		return v.VerifyOffline(trimmed)
	}
	if ctx != nil {
		return v.ValidateOnlineLemonSqueezy(ctx, trimmed)
	}
	return FreeStatus(), errors.New("invalid license key format")
}

func MaskKey(key string) string {
	trimmed := strings.TrimSpace(key)
	if len(trimmed) <= 16 {
		return trimmed
	}
	return trimmed[:12] + "..." + trimmed[len(trimmed)-6:]
}
