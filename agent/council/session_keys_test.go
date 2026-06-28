package council

import "testing"

func TestIMSessionKey(t *testing.T) {
	tests := []struct {
		platform, local, want string
	}{
		{"feishu:oc_1:ou_1", "s1", "feishu:oc_1:ou_1::cc:s1"},
		{"feishu:oc_1:ou_1", "", "feishu:oc_1:ou_1"},
		{"", "s1", ""},
		{"  feishu:x  ", "  s2  ", "feishu:x::cc:s2"},
	}
	for _, tc := range tests {
		got := IMSessionKey(tc.platform, tc.local)
		if got != tc.want {
			t.Errorf("IMSessionKey(%q, %q) = %q, want %q", tc.platform, tc.local, got, tc.want)
		}
	}
}

func TestComposeIMSessionKey(t *testing.T) {
	agent, err := New(map[string]any{"base_url": "http://127.0.0.1:8002"})
	if err != nil {
		t.Fatal(err)
	}
	a := agent.(*Agent)
	got := a.ComposeIMSessionKey("feishu:chat", "s3")
	want := "feishu:chat::cc:s3"
	if got != want {
		t.Fatalf("ComposeIMSessionKey = %q, want %q", got, want)
	}
}
