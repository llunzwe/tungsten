// Package vault provides HashiCorp Vault integration for secrets management
package vault

import (
	"context"
	"fmt"
	"sync"
	"time"

	vault "github.com/hashicorp/vault/api"
)

// VaultConfig holds configuration for Vault client
type VaultConfig struct {
	Address        string
	RoleID         string
	SecretID       string
	Token          string // For development/testing
	Namespace      string
	CACertPath     string
	ClientCertPath string
	ClientKeyPath  string
}

// VaultClient wraps the official Vault client with enterprise features
type VaultClient struct {
	client       *vault.Client
	config       *VaultConfig
	tokenExpiry  time.Time
	renewalMutex sync.RWMutex
	stopRenewal  chan struct{}
}

// NewVaultClient creates a new Vault client with AppRole authentication
func NewVaultClient(config *VaultConfig) (*VaultClient, error) {
	vaultConfig := vault.DefaultConfig()
	vaultConfig.Address = config.Address

	// Configure TLS if certificates provided
	if config.CACertPath != "" {
		tlsConfig := &vault.TLSConfig{
			CACert:     config.CACertPath,
			ClientCert: config.ClientCertPath,
			ClientKey:  config.ClientKeyPath,
		}
		if err := vaultConfig.ConfigureTLS(tlsConfig); err != nil {
			return nil, fmt.Errorf("failed to configure TLS: %w", err)
		}
	}

	client, err := vault.NewClient(vaultConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create Vault client: %w", err)
	}

	// Set namespace if provided (Vault Enterprise)
	if config.Namespace != "" {
		client.SetNamespace(config.Namespace)
	}

	vc := &VaultClient{
		client:      client,
		config:      config,
		stopRenewal: make(chan struct{}),
	}

	// Authenticate
	if err := vc.authenticate(); err != nil {
		return nil, fmt.Errorf("failed to authenticate: %w", err)
	}

	return vc, nil
}

// authenticate performs AppRole authentication or uses provided token
func (v *VaultClient) authenticate() error {
	// Use token directly if provided (for dev/testing)
	if v.config.Token != "" {
		v.client.SetToken(v.config.Token)
		return nil
	}

	// AppRole authentication
	data := map[string]interface{}{
		"role_id":   v.config.RoleID,
		"secret_id": v.config.SecretID,
	}

	resp, err := v.client.Logical().Write("auth/approle/login", data)
	if err != nil {
		return fmt.Errorf("AppRole login failed: %w", err)
	}

	if resp.Auth == nil {
		return fmt.Errorf("no auth info in response")
	}

	v.client.SetToken(resp.Auth.ClientToken)
	v.tokenExpiry = time.Now().Add(time.Duration(resp.Auth.LeaseDuration) * time.Second)

	// Start token renewal if renewable
	if resp.Auth.Renewable {
		go v.startTokenRenewal(time.Duration(resp.Auth.LeaseDuration) * time.Second)
	}

	return nil
}

// startTokenRenewal periodically renews the token before expiry
func (v *VaultClient) startTokenRenewal(leaseDuration time.Duration) {
	renewInterval := leaseDuration / 2
	ticker := time.NewTicker(renewInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := v.renewToken(); err != nil {
				// Log error but continue - next tick will retry
				fmt.Printf("Token renewal failed: %v\n", err)
			}
		case <-v.stopRenewal:
			return
		}
	}
}

// renewToken renews the current token
func (v *VaultClient) renewToken() error {
	v.renewalMutex.Lock()
	defer v.renewalMutex.Unlock()

	resp, err := v.client.Auth().Token().RenewSelf(0)
	if err != nil {
		return fmt.Errorf("token renewal failed: %w", err)
	}

	if resp.Auth != nil {
		v.tokenExpiry = time.Now().Add(time.Duration(resp.Auth.LeaseDuration) * time.Second)
	}

	return nil
}

// GetSecret retrieves a secret from Vault
func (v *VaultClient) GetSecret(ctx context.Context, path string) (map[string]interface{}, error) {
	v.renewalMutex.RLock()
	defer v.renewalMutex.RUnlock()

	secret, err := v.client.Logical().ReadWithContext(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to read secret at %s: %w", path, err)
	}

	if secret == nil {
		return nil, fmt.Errorf("secret not found at path: %s", path)
	}

	return secret.Data, nil
}

// GetSecretVersion retrieves a specific version of a secret (KV v2)
func (v *VaultClient) GetSecretVersion(ctx context.Context, path string, version int) (map[string]interface{}, error) {
	v.renewalMutex.RLock()
	defer v.renewalMutex.RUnlock()

	fullPath := fmt.Sprintf("%s?version=%d", path, version)
	secret, err := v.client.Logical().ReadWithContext(ctx, fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read secret version: %w", err)
	}

	if secret == nil {
		return nil, fmt.Errorf("secret version not found")
	}

	// Extract data from KV v2 response structure
	if data, ok := secret.Data["data"].(map[string]interface{}); ok {
		return data, nil
	}

	return secret.Data, nil
}

// WriteSecret writes a secret to Vault
func (v *VaultClient) WriteSecret(ctx context.Context, path string, data map[string]interface{}) error {
	v.renewalMutex.RLock()
	defer v.renewalMutex.RUnlock()

	_, err := v.client.Logical().WriteWithContext(ctx, path, data)
	if err != nil {
		return fmt.Errorf("failed to write secret: %w", err)
	}

	return nil
}

// DeleteSecret deletes a secret from Vault
func (v *VaultClient) DeleteSecret(ctx context.Context, path string) error {
	v.renewalMutex.RLock()
	defer v.renewalMutex.RUnlock()

	_, err := v.client.Logical().DeleteWithContext(ctx, path)
	if err != nil {
		return fmt.Errorf("failed to delete secret: %w", err)
	}

	return nil
}

// GenerateDatabaseCredentials generates dynamic database credentials
func (v *VaultClient) GenerateDatabaseCredentials(ctx context.Context, role string) (username, password string, err error) {
	path := fmt.Sprintf("database/creds/%s", role)

	secret, err := v.GetSecret(ctx, path)
	if err != nil {
		return "", "", err
	}

	username, ok := secret["username"].(string)
	if !ok {
		return "", "", fmt.Errorf("username not found in response")
	}

	password, ok = secret["password"].(string)
	if !ok {
		return "", "", fmt.Errorf("password not found in response")
	}

	return username, password, nil
}

// CertificateResponse holds certificate data
type CertificateResponse struct {
	Certificate  string
	PrivateKey   string
	CAChain      []string
	SerialNumber string
}

// GetCertificate retrieves a certificate from PKI engine
func (v *VaultClient) GetCertificate(ctx context.Context, domain string, ttl string) (*CertificateResponse, error) {
	data := map[string]interface{}{
		"common_name": domain,
		"ttl":         ttl,
	}

	secret, err := v.client.Logical().WriteWithContext(ctx, "pki/issue/smartsure-services", data)
	if err != nil {
		return nil, fmt.Errorf("failed to issue certificate: %w", err)
	}

	if secret == nil || secret.Data == nil {
		return nil, fmt.Errorf("no certificate data in response")
	}

	return &CertificateResponse{
		Certificate:  getString(secret.Data, "certificate"),
		PrivateKey:   getString(secret.Data, "private_key"),
		CAChain:      getStringSlice(secret.Data, "ca_chain"),
		SerialNumber: getString(secret.Data, "serial_number"),
	}, nil
}

// Close stops the token renewal goroutine
func (v *VaultClient) Close() {
	close(v.stopRenewal)
}

// Health checks if Vault is healthy
func (v *VaultClient) Health() (*vault.HealthResponse, error) {
	return v.client.Sys().Health()
}

// Helper functions
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getStringSlice(m map[string]interface{}, key string) []string {
	if v, ok := m[key].([]interface{}); ok {
		result := make([]string, len(v))
		for i, item := range v {
			if s, ok := item.(string); ok {
				result[i] = s
			}
		}
		return result
	}
	return nil
}
