package lib

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Files-com/files-cli/lib/version"
	files_sdk "github.com/Files-com/files-sdk-go/v3"
	"github.com/dnaeon/go-vcr/cassette"
	recorder "github.com/dnaeon/go-vcr/recorder"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func pipeInput(input string, f func()) {
	inputBytes := []byte(input)

	r, w, err := os.Pipe()
	if err != nil {
		panic(err)
	}

	_, err = w.Write(inputBytes)
	if err != nil {
		panic(err)
	}
	err = w.Close()
	if err != nil {
		panic(err)
	}
	stdin := os.Stdin
	defer func() { os.Stdin = stdin }()
	os.Stdin = r
	f()
}

func createTempConfig(sdkConfig *files_sdk.Config) (string, *Profiles) {
	dir, err := os.MkdirTemp(os.TempDir(), "file-cli-config-test")
	if err != nil {
		log.Fatal(err)
	}
	config := &Profiles{ConfigDir: dir}
	config.Load(sdkConfig, "")
	return filepath.Join(dir, "files-cli"), config
}

func createRecorder(fixture string) (sdkConfig files_sdk.Config, r *recorder.Recorder) {
	var err error
	if os.Getenv("GITLAB") != "" {
		fmt.Println("using ModeReplaying")
		r, err = recorder.NewAsMode(filepath.Join("fixtures", fixture), recorder.ModeReplaying, nil)
	} else {
		r, err = recorder.New(filepath.Join("fixtures", fixture))
	}
	if err != nil {
		panic(err)
	}
	sdkConfig = files_sdk.Config{}.Init().SetCustomClient(&http.Client{
		Transport: r,
	})

	r.AddFilter(func(i *cassette.Interaction) error {
		delete(i.Request.Headers, "X-Filesapi-Auth")
		return nil
	})
	return
}

// StubInput types the keys of the prompts CreateSession shows: prompts holds each prompt's keys, and each Read gives
// one of them. Each prompt runs its own Bubble Tea program on this reader, and each program's read loop reads into a
// buffer of its own. A program that ends cannot interrupt a Read here, so it does not wait for its read loop, which may read again
// after the next prompt has begun, or stop without reading again. The read buffer tells the prompts apart: a new buffer
// begins the next prompt, a buffer reads only its own prompt's keys and then io.EOF, and an earlier prompt's buffer reads
// io.EOF. Keeping each buffer also keeps it from being reused for a later prompt.
type StubInput struct {
	prompts [][]string

	mu      sync.Mutex
	buffers []*byte
	next    int
}

func (s *StubInput) Read(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prompt := slices.Index(s.buffers, &b[0])
	if prompt < 0 {
		s.buffers = append(s.buffers, &b[0])
		prompt = len(s.buffers) - 1
		s.next = 0
	}
	if prompt != len(s.buffers)-1 || prompt >= len(s.prompts) || s.next >= len(s.prompts[prompt]) {
		return 0, io.EOF
	}
	s.next++
	return copy(b, s.prompts[prompt][s.next-1]), nil
}

func TestProfiles_Load(t *testing.T) {
	dir, err := os.MkdirTemp(os.TempDir(), "file-cli-config-test")
	if err != nil {
		log.Fatal(err)
	}

	t.Log("creates default profile")
	{
		config := &files_sdk.Config{}
		config.APIKey = "123456789"
		profile := &Profiles{ConfigDir: dir}
		profile.Load(config, "")
		profile.Save()
	}

	t.Log("creates custom profile")
	{
		config := &files_sdk.Config{}
		config.APIKey = "xxxxxxxxxx"
		profile := &Profiles{ConfigDir: dir}
		profile.Load(config, "custom")
		profile.Save()
	}

	t.Log("creates custom profile with environment")
	{
		config := &files_sdk.Config{}
		config.APIKey = "zzzzzzzzzzz"
		config.Environment = files_sdk.Staging
		profile := &Profiles{ConfigDir: dir}
		profile.Load(config, "staging")
		profile.Save()
	}

	config := &files_sdk.Config{}
	profile := &Profiles{ConfigDir: dir}
	profile.Load(config, "")
	profileNames := lo.Keys[string, *Profile](profile.Profiles)
	sort.Strings(profileNames)
	require.Equal(t, []string{"custom", "default", "staging"}, profileNames)

	assert.Equal(t, "123456789", profile.Profiles["default"].APIKey)
	assert.Equal(t, "xxxxxxxxxx", profile.Profiles["custom"].APIKey)
	assert.Equal(t, "zzzzzzzzzzz", profile.Profiles["staging"].APIKey)

	t.Log("loads default profile")
	{
		config := &files_sdk.Config{}
		profile := &Profiles{ConfigDir: dir}
		profile.Load(config, "")
		assert.Equal(t, "123456789", config.APIKey)
		assert.Equal(t, files_sdk.Production, config.Environment)
	}

	t.Log("loads custom profile")
	{
		config := &files_sdk.Config{}
		profile := &Profiles{ConfigDir: dir}
		profile.Load(config, "custom")
		assert.Equal(t, "xxxxxxxxxx", config.APIKey)
		assert.Equal(t, files_sdk.Production, config.Environment)
	}

	t.Log("loads custom profile with environment")
	{
		config := &files_sdk.Config{}
		profile := &Profiles{ConfigDir: dir}
		profile.Load(config, "staging")
		assert.Equal(t, "zzzzzzzzzzz", config.APIKey)
		assert.Equal(t, files_sdk.Staging, config.Environment)
	}

	t.Log("updates custom profile with environment")
	{
		config := &files_sdk.Config{APIKey: "yyyyyyyy"}
		profile := &Profiles{ConfigDir: dir}
		profile.Load(config, "staging")
		assert.Equal(t, "yyyyyyyy", config.APIKey)
		assert.Equal(t, files_sdk.Staging, config.Environment)
	}

	t.Log("updates custom profile with endpoint")
	{
		config := &files_sdk.Config{APIKey: "yyyyyyyy", EndpointOverride: "http://localhost:8080"}
		profile := &Profiles{ConfigDir: dir}
		profile.Load(config, "with-custom-endpoint")
		profile.Save()
		assert.Equal(t, "yyyyyyyy", config.APIKey)
		assert.Equal(t, "http://localhost:8080", config.Endpoint())

		// Reloading works
		config = &files_sdk.Config{}
		profile = &Profiles{ConfigDir: dir}
		profile.Load(config, "with-custom-endpoint")
		assert.Equal(t, "yyyyyyyy", config.APIKey)
		assert.Equal(t, "http://localhost:8080", config.Endpoint())
	}

	t.Log("upgrades v1 to v2")
	{
		v1Profile := Profile{APIKey: "xxxxxx"}
		j, _ := json.MarshalIndent(v1Profile, "", " ")
		os.WriteFile(filepath.Join(dir, "files-cli"), j, 0644)

		config := &files_sdk.Config{}
		profile := &Profiles{ConfigDir: dir}
		err := profile.Load(config, "")
		require.NoError(t, err)

		assert.Equal(t, "xxxxxx", config.APIKey)
	}
}

func TestProfiles_SetSingleUseAPIKeyDoesNotPersist(t *testing.T) {
	dir := t.TempDir()

	config := &files_sdk.Config{}
	profile := &Profiles{ConfigDir: dir}
	require.NoError(t, profile.Load(config, ""))
	profile.Current().APIKey = "STORED_KEY"
	require.NoError(t, profile.Save())

	config = &files_sdk.Config{}
	profile = &Profiles{ConfigDir: dir}
	require.NoError(t, profile.Load(config, ""))
	profile.SetSingleUseAPIKey("CANARY_VALUE_12345")

	assert.Equal(t, "CANARY_VALUE_12345", config.APIKey)
	assert.Equal(t, "STORED_KEY", profile.Current().APIKey)

	require.NoError(t, profile.Save())

	config = &files_sdk.Config{}
	profile = &Profiles{ConfigDir: dir}
	require.NoError(t, profile.Load(config, ""))
	assert.Equal(t, "STORED_KEY", config.APIKey)
	assert.Equal(t, "STORED_KEY", profile.Current().APIKey)
}

func TestProfiles_DirectTransfersPersistsAndResets(t *testing.T) {
	dir := t.TempDir()

	config := &files_sdk.Config{}
	profile := &Profiles{ConfigDir: dir}
	require.NoError(t, profile.Load(config, ""))
	require.False(t, profile.Current().DisableDirectTransfers)
	profile.Current().DisableDirectTransfers = true
	require.NoError(t, profile.Save())

	config = &files_sdk.Config{}
	profile = &Profiles{ConfigDir: dir}
	require.NoError(t, profile.Load(config, ""))
	assert.True(t, profile.Current().DisableDirectTransfers)

	require.NoError(t, profile.ResetWith(ResetConfig{DirectTransfers: true}))
	assert.False(t, profile.Current().DisableDirectTransfers)

	config = &files_sdk.Config{}
	profile = &Profiles{ConfigDir: dir}
	require.NoError(t, profile.Load(config, ""))
	assert.False(t, profile.Current().DisableDirectTransfers)
}

func TestProfiles_Display(t *testing.T) {
	profiles := &Profiles{
		Profiles: map[string]*Profile{
			"default": {
				APIKey:    "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
				SessionId: "session-token",
				Username:  "test-user",
			},
			"short": {
				APIKey: "abcd",
			},
		},
	}

	display := profiles.Display()

	require.Equal(t, "0123****************", display.Profiles["default"].APIKey)
	require.Equal(t, "<redacted>", display.Profiles["default"].SessionId)
	require.Equal(t, "test-user", display.Profiles["default"].Username)
	require.Equal(t, "<redacted>", display.Profiles["short"].APIKey)

	require.Equal(t, "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", profiles.Profiles["default"].APIKey)
	require.Equal(t, "session-token", profiles.Profiles["default"].SessionId)
}

func TestProfiles_StoredSessionWithoutExpiryIsValid(t *testing.T) {
	config := &files_sdk.Config{}
	profiles := (&Profiles{Config: config}).Init()
	profiles.Profile = "default"
	profiles.Profiles["default"] = &Profile{SessionId: "SESSION_ID"}
	profiles.SetOnConfig()

	require.True(t, profiles.ValidSession())
	require.False(t, profiles.SessionExpired())
}

func TestProfiles_StoredExpiredSessionIsInvalid(t *testing.T) {
	config := &files_sdk.Config{}
	profiles := (&Profiles{Config: config}).Init()
	profiles.Profile = "default"
	profiles.Profiles["default"] = &Profile{
		SessionId:     "SESSION_ID",
		SessionExpiry: time.Now().Add(-time.Minute),
	}
	profiles.SetOnConfig()

	require.False(t, profiles.ValidSession())
	require.True(t, profiles.SessionExpired())
}

func TestProfiles_SingleUseSessionIdIgnoresStoredExpiry(t *testing.T) {
	config := &files_sdk.Config{}
	profiles := (&Profiles{Config: config}).Init()
	profiles.Profile = "default"
	profiles.Profiles["default"] = &Profile{
		SessionId:     "STORED_SESSION_ID",
		SessionExpiry: time.Now().Add(-time.Minute),
	}
	profiles.SetOnConfig()
	profiles.SetSingleUseSessionId("CANARY_SESSION_ID")

	require.True(t, profiles.ValidSession())
	require.False(t, profiles.SessionExpired())
	require.Equal(t, "CANARY_SESSION_ID", config.SessionId)
	require.Equal(t, "STORED_SESSION_ID", profiles.Current().SessionId)
}

func TestProfiles_StoredWorkspaceIdSetsConfig(t *testing.T) {
	config := &files_sdk.Config{}
	profiles := (&Profiles{Config: config}).Init()
	profiles.Profile = "default"
	profiles.Profiles["default"] = &Profile{WorkspaceId: "42"}
	profiles.SetOnConfig()

	require.Equal(t, int64(42), config.WorkspaceId)
}

func TestProfiles_SingleUseWorkspaceIdOverridesStored(t *testing.T) {
	config := &files_sdk.Config{}
	profiles := (&Profiles{Config: config}).Init()
	profiles.Profile = "default"
	profiles.Profiles["default"] = &Profile{WorkspaceId: "42"}
	profiles.SetOnConfig()
	profiles.SetSingleUseWorkspaceId("84")

	require.Equal(t, int64(84), config.WorkspaceId)
	require.Equal(t, "42", profiles.Current().WorkspaceId)
}

func TestProfiles_SingleUseWorkspaceIdDoesNotPersist(t *testing.T) {
	dir := t.TempDir()

	config := &files_sdk.Config{}
	profile := &Profiles{ConfigDir: dir}
	require.NoError(t, profile.Load(config, ""))
	profile.SetSingleUseWorkspaceId("84")

	require.Equal(t, int64(84), config.WorkspaceId)
	require.Empty(t, profile.Current().WorkspaceId)

	require.NoError(t, profile.Save())

	config = &files_sdk.Config{}
	profile = &Profiles{ConfigDir: dir}
	require.NoError(t, profile.Load(config, ""))
	require.Zero(t, config.WorkspaceId)
	require.Empty(t, profile.Current().WorkspaceId)
}

func TestCreateSession_CustomDomain(t *testing.T) {
	assert := assert.New(t)

	sdkConfig, r := createRecorder("TestCreateSession_CustomDomain")
	defer r.Stop()
	_, config := createTempConfig(&sdkConfig)
	var err error
	stdOut := bytes.NewBufferString("")
	stdIn := &StubInput{prompts: [][]string{{"testdomain.com", "\r"}, {"testuser", "\r"}}}
	config.Overrides = Overrides{Out: stdOut, In: stdIn}.Init()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	err = CreateSession(ctx, files_sdk.SessionCreateParams{Password: "badpassword"}, config)
	assert.NoError(ctx.Err())
	assert.Error(err)
	assert.Equal("testdomain.com", config.Current().Endpoint)
	assert.Equal("testuser", config.Current().Username)

	t.Log("logs in to the site typed over the saved one and saves it")
	{
		var requestHost string
		client := &http.Client{
			Transport: profilesRoundTripFunc(func(req *http.Request) (*http.Response, error) {
				requestHost = req.URL.Host
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(bytes.NewBufferString(`{"id":"SESSION_ID"}`)),
					Request:    req,
				}, nil
			}),
		}
		dir := t.TempDir()
		loadProfile := func() *Profiles {
			sdkConfig := files_sdk.Config{}.Init().SetCustomClient(client)
			profile := &Profiles{ConfigDir: dir}
			require.NoError(t, profile.Load(&sdkConfig, ""))
			return profile
		}
		loginTo := func(savedSite string, site string) {
			profile := loadProfile()
			clearSavedSite := strings.Repeat("\x7f", len(savedSite))
			profile.Overrides = Overrides{
				Out: bytes.NewBufferString(""),
				In:  &StubInput{prompts: [][]string{{clearSavedSite, site, "\r"}, {"\r"}}},
			}.Init()
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
			defer cancel()
			require.NoError(t, CreateSession(ctx, files_sdk.SessionCreateParams{Password: "goodpassword"}, profile))
		}

		profile := loadProfile()
		profile.Current().Subdomain = "oldsite"
		profile.Current().Username = "testuser"
		require.NoError(t, profile.Save())

		loginTo("oldsite", "testdomain.com")
		assert.Equal("testdomain.com", requestHost)
		assert.Equal("", loadProfile().Current().Subdomain)
		assert.Equal("testdomain.com", loadProfile().Current().Endpoint)

		loginTo("testdomain.com", "othersite")
		assert.Equal("othersite.files.com", requestHost)
		assert.Equal("othersite", loadProfile().Current().Subdomain)
		assert.Equal("", loadProfile().Current().Endpoint)
	}
}

func TestCreateSession_InvalidPassword(t *testing.T) {
	assert := assert.New(t)

	sdkConfig, r := createRecorder("TestCreateSession_InvalidPassword")
	defer r.Stop()
	_, config := createTempConfig(&sdkConfig)
	var err error
	stdOut := bytes.NewBufferString("")
	stdIn := &StubInput{prompts: [][]string{{"testdomain", "\r"}, {"testuser", "\r"}}}
	config.Overrides = Overrides{Out: stdOut, In: stdIn}.Init()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	err = CreateSession(ctx, files_sdk.SessionCreateParams{Password: "badpassword"}, config)
	assert.NoError(ctx.Err())
	assert.Equal("testdomain", config.Current().Subdomain)
	assert.Equal("testuser", config.Current().Username)
	assert.Equal("", config.Current().SessionId)
	assert.Equal(time.Time{}, config.Current().SessionExpiry)
	var resErr files_sdk.ResponseError
	require.True(t, errors.As(err, &resErr))
	assert.Equal("Invalid username or password", resErr.ErrorMessage)
}

func TestCreateSession_ValidPassword(t *testing.T) {
	assert := assert.New(t)

	sdkConfig, r := createRecorder("TestCreateSession_ValidPassword")
	defer r.Stop()
	_, config := createTempConfig(&sdkConfig)
	var err error
	stdOut := bytes.NewBufferString("")
	stdIn := &StubInput{prompts: [][]string{{"testdomain", "\r"}, {"testuser", "\r"}}}
	config.Overrides = Overrides{Out: stdOut, In: stdIn}
	parentCtx, cancel := context.WithTimeout(context.Background(), time.Second*30)
	defer cancel()
	for {
		ctx, cancel := context.WithTimeout(parentCtx, time.Second*5)
		err = CreateSession(ctx, files_sdk.SessionCreateParams{Password: "goodpassword"}, config)
		if ctx.Err() == nil {
			cancel()
			break
		}
		if parentCtx.Err() != nil {
			cancel()
			break
		}
	}

	assert.NoError(parentCtx.Err())
	assert.NoError(err)
	assert.Equal("testdomain", config.Current().Subdomain)
	assert.Equal("testuser", config.Current().Username)
	assert.NotEqual("", config.Current().SessionId)
	assert.NotEqual(time.Time{}, config.Current().SessionExpiry)
}

func TestCreateSession_SingleUseAPIKeyDoesNotPersist(t *testing.T) {
	var createSessionRequest *http.Request
	sdkConfig := files_sdk.Config{}.Init().SetCustomClient(&http.Client{
		Transport: profilesRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			createSessionRequest = req
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(bytes.NewBufferString(`{"id":"SESSION_ID"}`)),
				Request:    req,
			}, nil
		}),
	})

	dir := t.TempDir()
	profile := &Profiles{ConfigDir: dir}
	require.NoError(t, profile.Load(&sdkConfig, ""))
	profile.Current().APIKey = "STORED_KEY"
	profile.Current().Subdomain = "testdomain"
	profile.Current().Username = "testuser"
	require.NoError(t, profile.Save())

	sdkConfig = files_sdk.Config{}.Init().SetCustomClient(sdkConfig.Client.StandardClient())
	profile = &Profiles{ConfigDir: dir}
	require.NoError(t, profile.Load(&sdkConfig, ""))
	profile.SetSingleUseAPIKey("CANARY_VALUE_12345")
	profile.Overrides = Overrides{
		Out: bytes.NewBufferString(""),
		In:  &StubInput{prompts: [][]string{{"\r"}, {"\r"}}},
	}.Init()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	require.NoError(t, CreateSession(ctx, files_sdk.SessionCreateParams{Password: "goodpassword"}, profile))

	require.NotNil(t, createSessionRequest)
	require.Empty(t, createSessionRequest.Header.Get("X-FilesAPI-Key"))
	require.Empty(t, createSessionRequest.Header.Get("X-FilesAPI-Auth"))

	sdkConfig = files_sdk.Config{}
	profile = &Profiles{ConfigDir: dir}
	require.NoError(t, profile.Load(&sdkConfig, ""))
	require.Equal(t, "STORED_KEY", profile.Current().APIKey)
	require.Equal(t, "SESSION_ID", profile.Current().SessionId)
}

type profilesRoundTripFunc func(*http.Request) (*http.Response, error)

func (f profilesRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestCreateSession_SessionUnauthorizedError_TOTP(t *testing.T) {
	assert := assert.New(t)

	var params files_sdk.SessionCreateParams
	var err error

	stdOut := bytes.NewBufferString("")
	pipeInput("123456\n", func() {
		params, err = SessionUnauthorizedError(
			files_sdk.SessionCreateParams{Password: "password"},
			files_sdk.ResponseError{
				Type: "not-authenticated/two-factor-authentication-error",
				Data: files_sdk.Data{
					TwoFactorAuthenticationMethod: []string{"totp"},
				},
			},
			&Profiles{Overrides: Overrides{Out: stdOut, Timeout: time.Second * 5}},
		)
	})

	assert.Nil(err, "has no error")
	assert.Equal("\ntotp: ", stdOut.String(), "displays prompt")

	assert.Equal("password", params.Password, "retains password")
	assert.Equal("123456", params.Otp, "populates one-time password")
}

func TestConfig_CheckVersion(t *testing.T) {
	type args struct {
		version            string
		fetchLatestVersion func() (version.Version, bool)
		Profile
		installedViaBrew bool
	}
	tests := []struct {
		name       string
		args       args
		wantStdout string
		Profile
	}{
		{
			name: "Custom install with old version",
			args: args{
				version: "1.1.0",
				fetchLatestVersion: func() (version.Version, bool) {
					return version.Version{Major: 1, Minor: 2, Patch: 9}, true
				},
				installedViaBrew: false,
			},
			wantStdout: "files-cli version 1.1.0 is out of date. Latest version is 1.2.9\nDownload latest version from\nhttps://github.com/Files-com/files-cli/releases\n\n",
			Profile:    Profile{LastValidVersionCheck: time.Time{}},
		},
		{
			name: "brew install with old version",
			args: args{
				version: "1.1.0",
				fetchLatestVersion: func() (version.Version, bool) {
					return version.Version{Major: 1, Minor: 2, Patch: 9}, true
				},
				installedViaBrew: true,
			},
			wantStdout: "files-cli version 1.1.0 is out of date. Latest version is 1.2.9\nUpgrade via Homebrew\n\tbrew upgrade files-cli\n\n",
			Profile:    Profile{LastValidVersionCheck: time.Time{}},
		},
		{
			name: "already checked yesterday",
			args: args{
				version: "1.1.0",
				fetchLatestVersion: func() (version.Version, bool) {
					return version.Version{Major: 1, Minor: 2, Patch: 9}, true
				},
				installedViaBrew: true,
				Profile:          Profile{LastValidVersionCheck: time.Now().Add(-24 * time.Hour)},
			},
			wantStdout: "",
			Profile:    Profile{LastValidVersionCheck: time.Now().Add(-24 * time.Hour)},
		},
		{
			name: "already checked 3 days ago",
			args: args{
				version: "1.1.0",
				fetchLatestVersion: func() (version.Version, bool) {
					return version.Version{Major: 1, Minor: 2, Patch: 9}, true
				},
				installedViaBrew: true,
				Profile:          Profile{LastValidVersionCheck: time.Now().Add(-(24 * time.Hour) * 3)},
			},
			wantStdout: "files-cli version 1.1.0 is out of date. Latest version is 1.2.9\nUpgrade via Homebrew\n\tbrew upgrade files-cli\n\n",
			Profile:    Profile{LastValidVersionCheck: time.Now().Add(-(24 * time.Hour) * 3)},
		},
		{
			name: "out of date but not checking because within 48 hours of last good check",
			args: args{
				version: "1.1.0",
				fetchLatestVersion: func() (version.Version, bool) {
					return version.Version{Major: 1, Minor: 2, Patch: 9}, true
				},
				installedViaBrew: true,
				Profile:          Profile{LastValidVersionCheck: time.Now().Add(-24 * time.Hour)},
			},
			wantStdout: "",
			Profile:    Profile{LastValidVersionCheck: time.Now().Add(-24 * time.Hour)},
		},
		{
			name: "was out of date but client was upgraded",
			args: args{
				version: "1.2.9",
				fetchLatestVersion: func() (version.Version, bool) {
					return version.Version{Major: 1, Minor: 2, Patch: 9}, true
				},
				installedViaBrew: true,
				Profile:          Profile{LastValidVersionCheck: time.Now().Add(-(24 * time.Hour) * 3)},
			},
			wantStdout: "",
			Profile:    Profile{LastValidVersionCheck: time.Now()},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdOut := bytes.NewBufferString("")
			tempDir, err := os.MkdirTemp(os.TempDir(), tt.name)
			require.NoError(t, err)
			profile := (&Profiles{ConfigDir: tempDir}).Init()
			profile.Profile = tt.name
			profile.Profiles[tt.name] = &tt.args.Profile
			profile.CheckVersion(tt.args.version, tt.args.fetchLatestVersion, tt.args.installedViaBrew, stdOut)
			assert.Equal(t, tt.wantStdout, stdOut.String())
			assert.Equal(t, tt.LastValidVersionCheck.Truncate(60*time.Second), tt.args.LastValidVersionCheck.Truncate(60*time.Second))
		})
	}
}
