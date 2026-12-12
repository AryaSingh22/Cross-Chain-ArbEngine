package config

import "testing"

func TestFeedConfigValidate(t *testing.T) {
	t.Setenv("USE_MOCK_FEEDS", "true")
	if err := Load().Feeds.Validate(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("USE_MOCK_FEEDS", "false")
	if err := Load().Feeds.Validate(); err == nil {
		t.Fatal("accepted unsupported live feeds")
	}
	disabled := FeedConfig{UseMock: true, Chains: []ChainConfig{{Enabled: false}}}
	if err := disabled.Validate(); err == nil {
		t.Fatal("accepted zero enabled chains")
	}
}
