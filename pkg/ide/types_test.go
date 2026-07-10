package ide

import (
	"testing"

	"github.com/devsy-org/devsy/pkg/config"
)

func TestReusesAuthSock_OpenCodeWeb(t *testing.T) {
	if !ReusesAuthSock(string(config.IDEOpenCodeWeb)) {
		t.Fatal("expected opencode-web to reuse SSH_AUTH_SOCK")
	}
}
