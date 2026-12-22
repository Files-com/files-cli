package cmd

import (
	"context"
	"testing"

	cliLib "github.com/Files-com/files-cli/lib"
	files_sdk "github.com/Files-com/files-sdk-go/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadTempProfile(t *testing.T, dir string) *cliLib.Profiles {
	t.Helper()
	profile := &cliLib.Profiles{ConfigDir: dir}
	require.NoError(t, profile.Load(&files_sdk.Config{}, ""))
	return profile
}

func runConfigCmd(t *testing.T, profile *cliLib.Profiles, args ...string) {
	t.Helper()
	cmd := Config()
	cmd.SetArgs(args)
	ctx := context.WithValue(context.Background(), "profile", profile)
	require.NoError(t, cmd.ExecuteContext(ctx))
}

func TestConfigSetDirectTransfers(t *testing.T) {
	dir := t.TempDir()
	profile := loadTempProfile(t, dir)
	profile.Current().DisableDirectTransfers = true
	require.NoError(t, profile.Save())

	runConfigCmd(t, profile, "set", "--direct-transfers")
	assert.False(t, profile.Current().DisableDirectTransfers)

	reloaded := loadTempProfile(t, dir)
	assert.False(t, reloaded.Current().DisableDirectTransfers)
}

func TestConfigSetDirectTransfersExplicitFalse(t *testing.T) {
	dir := t.TempDir()
	profile := loadTempProfile(t, dir)

	runConfigCmd(t, profile, "set", "--direct-transfers=false")
	assert.True(t, profile.Current().DisableDirectTransfers)

	reloaded := loadTempProfile(t, dir)
	assert.True(t, reloaded.Current().DisableDirectTransfers)
}

func TestConfigSetWithoutDirectTransfersLeavesValue(t *testing.T) {
	dir := t.TempDir()
	profile := loadTempProfile(t, dir)
	profile.Current().DisableDirectTransfers = true
	require.NoError(t, profile.Save())

	runConfigCmd(t, profile, "set", "--subdomain", "testdomain")
	assert.True(t, profile.Current().DisableDirectTransfers)
	assert.Equal(t, "testdomain", profile.Current().Subdomain)

	reloaded := loadTempProfile(t, dir)
	assert.True(t, reloaded.Current().DisableDirectTransfers)
}

func TestConfigResetDirectTransfers(t *testing.T) {
	dir := t.TempDir()
	profile := loadTempProfile(t, dir)
	profile.Current().DisableDirectTransfers = true
	profile.Current().ConcurrentConnectionLimit = 5
	require.NoError(t, profile.Save())

	runConfigCmd(t, profile, "reset", "--direct-transfers")
	assert.False(t, profile.Current().DisableDirectTransfers)
	assert.Equal(t, 5, profile.Current().ConcurrentConnectionLimit, "reset only touches the requested option")

	reloaded := loadTempProfile(t, dir)
	assert.False(t, reloaded.Current().DisableDirectTransfers)
	assert.Equal(t, 5, reloaded.Current().ConcurrentConnectionLimit)
}

func TestConfigDownloadModificationTimeSettingPersistsAndResets(t *testing.T) {
	dir := t.TempDir()
	profile := loadTempProfile(t, dir)
	assert.True(t, profile.Config.ChecksDownloadModificationTime())
	runConfigCmd(t, profile, "set", "--check-download-modification-time=false")
	profile = loadTempProfile(t, dir)
	assert.False(t, profile.Config.ChecksDownloadModificationTime())
	runConfigCmd(t, profile, "set", "--subdomain", "testdomain")
	profile = loadTempProfile(t, dir)
	assert.False(t, profile.Config.ChecksDownloadModificationTime(), "an unrelated setting must preserve explicit false")
	runConfigCmd(t, profile, "set", "--check-download-modification-time=true")
	profile = loadTempProfile(t, dir)
	assert.True(t, profile.Config.ChecksDownloadModificationTime())
	runConfigCmd(t, profile, "reset", "--check-download-modification-time")
	profile = loadTempProfile(t, dir)
	assert.Nil(t, profile.Current().CheckDownloadModificationTime)
	assert.True(t, profile.Config.ChecksDownloadModificationTime())
	assert.Equal(t, "testdomain", profile.Current().Subdomain)
}

func TestConfigSetSiteReplacesSavedSite(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		wantSubdomain string
		wantEndpoint  string
		wantURL       string
	}{
		{"subdomain", []string{"--subdomain", "newsite"}, "newsite", "", "https://newsite.files.com"},
		{"endpoint", []string{"--endpoint", "https://new.example.com"}, "", "https://new.example.com", "https://new.example.com"},
		{"both", []string{"--subdomain", "newsite", "--endpoint", "https://new.example.com"}, "", "https://new.example.com", "https://new.example.com"},
		{"neither", []string{"--username", "newuser"}, "oldsite", "https://old.example.com", "https://old.example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			profile := loadTempProfile(t, dir)
			profile.Current().Subdomain = "oldsite"
			profile.Current().Endpoint = "https://old.example.com"
			require.NoError(t, profile.Save())

			runConfigCmd(t, loadTempProfile(t, dir), append([]string{"set"}, tt.args...)...)

			reloaded := loadTempProfile(t, dir)
			assert.Equal(t, tt.wantSubdomain, reloaded.Current().Subdomain)
			assert.Equal(t, tt.wantEndpoint, reloaded.Current().Endpoint)
			assert.Equal(t, tt.wantURL, reloaded.Config.Endpoint())
		})
	}
}
