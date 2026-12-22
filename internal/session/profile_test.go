package session

import "testing"

func TestProfileCloneSeparatesIdentityAndJumpChain(t *testing.T) {
	profile := SSHConfig{Host: "example.com", User: "alice", Port: "22", IdentityFiles: []string{"a"},
		ProxyJumps: []SSHConfig{{Host: "jump", IdentityFiles: []string{"b"}}},
	}
	copy := profile.Clone()
	copy.IdentityFiles[0] = "other"
	copy.ProxyJumps[0].Host = "other"
	copy.ProxyJumps[0].IdentityFiles[0] = "other"
	if profile.IdentityFiles[0] != "a" || profile.ProxyJumps[0].Host != "jump" || profile.ProxyJumps[0].IdentityFiles[0] != "b" {
		t.Fatal("profile shares mutable data with its clone")
	}
	if profile.Endpoint() != (Endpoint{Host: "example.com", User: "alice", Port: "22"}) {
		t.Fatalf("endpoint: %+v", profile.Endpoint())
	}
}
