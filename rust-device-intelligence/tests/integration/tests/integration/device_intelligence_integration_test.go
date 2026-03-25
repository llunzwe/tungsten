package integration

import (
	"testing"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func TestDeviceIntelligenceIntegration(t *testing.T) {
	t.Run("DeviceIntelligence_FeatureFlag_Enabled", func(t *testing.T) {
		// Verify that device intelligence features are enabled in config
		assert.True(t, viper.GetBool("features.device_intelligence.enabled"))
		assert.True(t, viper.GetBool("external.device_intelligence.enabled"))
		assert.Equal(t, "http://localhost:8080", viper.GetString("external.device_intelligence.base_url"))
		
		t.Log("Device Intelligence features are enabled in configuration")
	})
}
