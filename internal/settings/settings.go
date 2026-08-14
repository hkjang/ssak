package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	appcrypto "github.com/hkjang/ssak/internal/crypto"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	keyGeneral = "general"
	keyOIDC    = "oidc"
	keyAI      = "ai"
	keyReview  = "review"
)

type General struct {
	ServiceName     string `json:"serviceName"`
	BaseURL         string `json:"baseUrl"`
	DefaultLocale   string `json:"defaultLocale"`
	RetentionDays   int    `json:"retentionDays"`
	MaxInlineBytes  int    `json:"maxInlineBytes"`
	AllowLocalLogin bool   `json:"allowLocalLogin"`
}

type OIDC struct {
	Enabled       bool   `json:"enabled"`
	IssuerURL     string `json:"issuerUrl"`
	ClientID      string `json:"clientId"`
	ClientSecret  string `json:"clientSecret,omitempty"`
	SecretSet     bool   `json:"secretSet"`
	Scopes        string `json:"scopes"`
	UsernameClaim string `json:"usernameClaim"`
	AdminGroup    string `json:"adminGroup"`
}

type AI struct {
	Enabled           bool   `json:"enabled"`
	Provider          string `json:"provider"`
	BaseURL           string `json:"baseUrl"`
	Model             string `json:"model"`
	APIKey            string `json:"apiKey,omitempty"`
	APIKeySet         bool   `json:"apiKeySet"`
	MaxTokens         int    `json:"maxTokens"`
	RequestTimeoutSec int    `json:"requestTimeoutSec"`
	SystemPrompt      string `json:"systemPrompt"`
}

type Review struct {
	Enabled               bool `json:"enabled"`
	RequirePublishReview  bool `json:"requirePublishReview"`
	RequireKeyShareReview bool `json:"requireKeyShareReview"`
	AllowSelfApproval     bool `json:"allowSelfApproval"`
}

type Bundle struct {
	General General `json:"general"`
	OIDC    OIDC    `json:"oidc"`
	AI      AI      `json:"ai"`
	Review  Review  `json:"review"`
}

type Store struct {
	db    *pgxpool.Pool
	vault *appcrypto.Vault
}

func New(db *pgxpool.Pool, vault *appcrypto.Vault) *Store { return &Store{db: db, vault: vault} }

func defaults() Bundle {
	return Bundle{
		General: General{ServiceName: "ssak", DefaultLocale: "ko", RetentionDays: 30, MaxInlineBytes: 262144, AllowLocalLogin: true},
		OIDC:    OIDC{Scopes: "openid profile email", UsernameClaim: "preferred_username"},
		AI:      AI{Provider: "openai-compatible", MaxTokens: 4096, RequestTimeoutSec: 300},
		Review:  Review{},
	}
}

func (s *Store) Get(ctx context.Context) (Bundle, error) {
	bundle := defaults()
	rows, err := s.db.Query(ctx, `SELECT key,value,encrypted_value FROM service_settings WHERE key=ANY($1)`, []string{keyGeneral, keyOIDC, keyAI, keyReview})
	if err != nil {
		return Bundle{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var value []byte
		var encrypted *string
		if err := rows.Scan(&key, &value, &encrypted); err != nil {
			return Bundle{}, err
		}
		switch key {
		case keyGeneral:
			if err := json.Unmarshal(value, &bundle.General); err != nil {
				return Bundle{}, err
			}
		case keyOIDC:
			if err := json.Unmarshal(value, &bundle.OIDC); err != nil {
				return Bundle{}, err
			}
			bundle.OIDC.SecretSet = encrypted != nil && *encrypted != ""
		case keyAI:
			if err := json.Unmarshal(value, &bundle.AI); err != nil {
				return Bundle{}, err
			}
			bundle.AI.APIKeySet = encrypted != nil && *encrypted != ""
		case keyReview:
			if err := json.Unmarshal(value, &bundle.Review); err != nil {
				return Bundle{}, err
			}
		}
	}
	return bundle, rows.Err()
}

func validate(bundle Bundle) error {
	if strings.TrimSpace(bundle.General.ServiceName) == "" {
		return errors.New("service name is required")
	}
	if bundle.General.RetentionDays < 1 || bundle.General.RetentionDays > 3650 {
		return errors.New("retention days must be between 1 and 3650")
	}
	if bundle.General.MaxInlineBytes < 16384 || bundle.General.MaxInlineBytes > 10485760 {
		return errors.New("max inline bytes must be between 16KB and 10MB")
	}
	if bundle.General.BaseURL != "" {
		u, err := url.ParseRequestURI(bundle.General.BaseURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errors.New("base URL must be an absolute HTTP(S) URL")
		}
	}
	if bundle.OIDC.Enabled {
		if bundle.OIDC.IssuerURL == "" || bundle.OIDC.ClientID == "" {
			return errors.New("OIDC issuer URL and client ID are required")
		}
		if _, err := url.ParseRequestURI(bundle.OIDC.IssuerURL); err != nil {
			return errors.New("invalid OIDC issuer URL")
		}
	}
	if bundle.AI.MaxTokens < 1 || bundle.AI.MaxTokens > 262144 {
		return errors.New("AI max tokens must be between 1 and 262144")
	}
	if bundle.AI.RequestTimeoutSec < 5 || bundle.AI.RequestTimeoutSec > 3600 {
		return errors.New("AI request timeout must be between 5 and 3600 seconds")
	}
	if bundle.AI.Enabled && (bundle.AI.BaseURL == "" || bundle.AI.Model == "") {
		return errors.New("AI base URL and model are required")
	}
	return nil
}

func (s *Store) Save(ctx context.Context, actorID string, bundle Bundle) error {
	if err := validate(bundle); err != nil {
		return err
	}
	current, err := s.Get(ctx)
	if err != nil {
		return err
	}
	oidcSecret := bundle.OIDC.ClientSecret
	aiKey := bundle.AI.APIKey
	bundle.OIDC.ClientSecret, bundle.AI.APIKey = "", ""
	bundle.OIDC.SecretSet = oidcSecret != "" || current.OIDC.SecretSet
	bundle.AI.APIKeySet = aiKey != "" || current.AI.APIKeySet
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for key, value := range map[string]any{keyGeneral: bundle.General, keyReview: bundle.Review} {
		data, _ := json.Marshal(value)
		if _, err := tx.Exec(ctx, `INSERT INTO service_settings(key,value,updated_by) VALUES($1,$2,$3) ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value,updated_by=EXCLUDED.updated_by,updated_at=now()`, key, data, actorID); err != nil {
			return err
		}
	}
	if err := s.saveSecretSetting(ctx, tx, keyOIDC, bundle.OIDC, oidcSecret, actorID); err != nil {
		return err
	}
	if err := s.saveSecretSetting(ctx, tx, keyAI, bundle.AI, aiKey, actorID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) saveSecretSetting(ctx context.Context, tx pgx.Tx, key string, value any, secret, actorID string) error {
	data, _ := json.Marshal(value)
	var encrypted any
	if secret != "" {
		cipher, err := s.vault.Encrypt([]byte(secret), "settings:"+key)
		if err != nil {
			return err
		}
		encrypted = cipher
	} else {
		encrypted = nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO service_settings(key,value,encrypted_value,updated_by) VALUES($1,$2,$3,$4) ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value, encrypted_value=COALESCE(EXCLUDED.encrypted_value,service_settings.encrypted_value),updated_by=EXCLUDED.updated_by,updated_at=now()`, key, data, encrypted, actorID)
	return err
}

func (s *Store) Secret(ctx context.Context, key string) (string, error) {
	var encrypted *string
	if err := s.db.QueryRow(ctx, `SELECT encrypted_value FROM service_settings WHERE key=$1`, key).Scan(&encrypted); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	if encrypted == nil {
		return "", nil
	}
	plain, err := s.vault.Decrypt(*encrypted, "settings:"+key)
	if err != nil {
		return "", fmt.Errorf("decrypt %s secret: %w", key, err)
	}
	return string(plain), nil
}

func (s *Store) OIDCSecret(ctx context.Context) (string, error) { return s.Secret(ctx, keyOIDC) }
func (s *Store) AISecret(ctx context.Context) (string, error)   { return s.Secret(ctx, keyAI) }
