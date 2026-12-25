package settings

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gopkg.in/ini.v1"
)

func TestLoadMCPServerConfiguration_FullAccessToolsEnabledByDefault(t *testing.T) {
	configFile, err := ini.Load([]byte("[mcp]\nenable_mcp = true\n"))
	assert.Nil(t, err)

	config := &Config{}
	err = loadMCPServerConfiguration(config, configFile, "mcp")
	assert.Nil(t, err)
	assert.True(t, config.EnableMCPServer)
	assert.True(t, config.EnableMCPFullAccessTools)
	assert.True(t, config.GrantMCPFullAccessToolsToAllTokens)
}

func TestLoadMCPServerConfiguration_FullAccessToolsCanBeDisabled(t *testing.T) {
	configFile, err := ini.Load([]byte("[mcp]\nenable_mcp = true\nenable_full_access_tools = false\ngrant_full_access_tools_to_all_tokens = false\n"))
	assert.Nil(t, err)

	config := &Config{}
	err = loadMCPServerConfiguration(config, configFile, "mcp")
	assert.Nil(t, err)
	assert.False(t, config.EnableMCPFullAccessTools)
	assert.False(t, config.GrantMCPFullAccessToolsToAllTokens)
}
