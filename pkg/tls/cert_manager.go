// Package tls provides certificate management using HashiCorp Vault PKI
package tls

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"strings"
	"sync"
	"time"

	vault "github.com/hashicorp/vault/api"
	"go.uber.org/zap"
)

// CertificateResponse holds certificate data from Vault
type CertificateResponse struct {
	Certificate  string
	PrivateKey   string
	CAChain      []string
	SerialNumber string
}

// CertManager manages service certificates using Vault PKI
type CertManager struct {
	vaultClient *vault.Client
	certCache   map[string]*cachedCert
	mu          sync.RWMutex
	logger      *zap.Logger
	config      *CertManagerConfig
}

// cachedCert holds a certificate with its expiry time
type cachedCert struct {
	certificate *tls.Certificate
	notAfter    time.Time
	domain      string
}

// CertManagerConfig holds configuration for the certificate manager
type CertManagerConfig struct {
	VaultPKIPath     string
	DefaultTTL       string
	RenewalWindow    time.Duration // Renew before expiry
	IPSANs           []string
	AllowedDomains   []string
}

// DefaultCertManagerConfig returns default configuration
func DefaultCertManagerConfig() *CertManagerConfig {
	return &CertManagerConfig{
		VaultPKIPath:   "pki/issue/smartsure-services",
		DefaultTTL:     "720h",
		RenewalWindow:  24 * time.Hour, // Renew 1 day before expiry
		IPSANs:         []string{"127.0.0.1", "::1"},
		AllowedDomains: []string{"smartsure.internal", "svc.cluster.local"},
	}
}

// NewCertManager creates a new certificate manager
func NewCertManager(vaultClient *vault.Client, logger *zap.Logger, config *CertManagerConfig) *CertManager {
	if config == nil {
		config = DefaultCertManagerConfig()
	}
	return &CertManager{
		vaultClient: vaultClient,
		certCache:   make(map[string]*cachedCert),
		logger:      logger,
		config:      config,
	}
}

// GetCertificate gets or generates a certificate for the given domain
func (cm *CertManager) GetCertificate(domain string) (*tls.Certificate, error) {
	// Check cache first
	cm.mu.RLock()
	if cached, ok := cm.certCache[domain]; ok {
		// Check if certificate needs renewal
		if !cm.needsRenewal(cached) {
			cm.mu.RUnlock()
			cm.logger.Debug("using cached certificate",
				zap.String("domain", domain),
				zap.Time("expires", cached.notAfter),
			)
			return cached.certificate, nil
		}
		cm.logger.Info("certificate needs renewal",
			zap.String("domain", domain),
			zap.Time("expires", cached.notAfter),
		)
	}
	cm.mu.RUnlock()

	// Generate new certificate from Vault
	cert, err := cm.generateCertificate(domain)
	if err != nil {
		return nil, fmt.Errorf("failed to generate certificate: %w", err)
	}

	return cert, nil
}

// generateCertificate generates a new certificate from Vault PKI
func (cm *CertManager) generateCertificate(domain string) (*tls.Certificate, error) {
	cm.logger.Info("generating new certificate", zap.String("domain", domain))

	data := map[string]interface{}{
		"common_name": domain,
		"ttl":         cm.config.DefaultTTL,
		"ip_sans":     strings.Join(cm.config.IPSANs, ","),
	}

	secret, err := cm.vaultClient.Logical().Write(cm.config.VaultPKIPath, data)
	if err != nil {
		return nil, fmt.Errorf("failed to issue certificate from Vault: %w", err)
	}

	if secret == nil || secret.Data == nil {
		return nil, fmt.Errorf("no certificate data in Vault response")
	}

	certResp := &CertificateResponse{
		Certificate:  getString(secret.Data, "certificate"),
		PrivateKey:   getString(secret.Data, "private_key"),
		SerialNumber: getString(secret.Data, "serial_number"),
	}

	// Extract CA chain
	if caChain, ok := secret.Data["ca_chain"].([]interface{}); ok {
		certResp.CAChain = make([]string, len(caChain))
		for i, cert := range caChain {
			if s, ok := cert.(string); ok {
				certResp.CAChain[i] = s
			}
		}
	}

	// Parse certificate to extract expiry
	notAfter, err := cm.parseCertExpiry(certResp.Certificate)
	if err != nil {
		cm.logger.Warn("failed to parse certificate expiry", zap.Error(err))
		notAfter = time.Now().Add(720 * time.Hour) // Default to 30 days
	}

	// Build TLS certificate
	certPEM := certResp.Certificate + "\n" + cm.concatCerts(certResp.CAChain)
	tlsCert, err := tls.X509KeyPair([]byte(certPEM), []byte(certResp.PrivateKey))
	if err != nil {
		return nil, fmt.Errorf("failed to parse TLS certificate: %w", err)
	}

	// Cache the certificate
	cm.mu.Lock()
	cm.certCache[domain] = &cachedCert{
		certificate: &tlsCert,
		notAfter:    notAfter,
		domain:      domain,
	}
	cm.mu.Unlock()

	cm.logger.Info("certificate generated successfully",
		zap.String("domain", domain),
		zap.String("serial", certResp.SerialNumber),
		zap.Time("expires", notAfter),
	)

	// Start renewal watcher
	go cm.StartRenewalWatcher(domain, notAfter)

	return &tlsCert, nil
}

// parseCertExpiry extracts the NotAfter time from a certificate
func (cm *CertManager) parseCertExpiry(certPEM string) (time.Time, error) {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return time.Time{}, fmt.Errorf("failed to decode certificate PEM")
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to parse certificate: %w", err)
	}

	return cert.NotAfter, nil
}

// needsRenewal checks if a certificate needs renewal
func (cm *CertManager) needsRenewal(cached *cachedCert) bool {
	return time.Until(cached.notAfter) < cm.config.RenewalWindow
}

// StartRenewalWatcher watches a certificate and renews it before expiry
func (cm *CertManager) StartRenewalWatcher(domain string, notAfter time.Time) {
	// Calculate when to renew (renewal window before expiry)
	renewAt := notAfter.Add(-cm.config.RenewalWindow)
	delay := time.Until(renewAt)

	if delay <= 0 {
		// Already within renewal window
		delay = time.Minute
	}

	cm.logger.Info("starting certificate renewal watcher",
		zap.String("domain", domain),
		zap.Time("renew_at", renewAt),
		zap.Duration("delay", delay),
	)

	time.Sleep(delay)

	// Trigger renewal
	cm.mu.Lock()
	delete(cm.certCache, domain) // Remove from cache to force regeneration
	cm.mu.Unlock()

	_, err := cm.GetCertificate(domain)
	if err != nil {
		cm.logger.Error("certificate renewal failed",
			zap.String("domain", domain),
			zap.Error(err),
		)
	}
}

// concatCerts concatenates CA certificates
func (cm *CertManager) concatCerts(caChain []string) string {
	if len(caChain) == 0 {
		return ""
	}
	return strings.Join(caChain, "\n")
}

// InvalidateCache removes a certificate from the cache
func (cm *CertManager) InvalidateCache(domain string) {
	cm.mu.Lock()
	delete(cm.certCache, domain)
	cm.mu.Unlock()
}

// GetCachedDomains returns list of domains with cached certificates
func (cm *CertManager) GetCachedDomains() []string {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	domains := make([]string, 0, len(cm.certCache))
	for domain := range cm.certCache {
		domains = append(domains, domain)
	}
	return domains
}

// GetCertificateInfo returns information about a cached certificate
func (cm *CertManager) GetCertificateInfo(domain string) (notAfter time.Time, exists bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cached, ok := cm.certCache[domain]; ok {
		return cached.notAfter, true
	}
	return time.Time{}, false
}

// Helper functions
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}
