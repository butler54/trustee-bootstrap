package verifier_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/confidential-devhub/trustee-bootstrap/pkg/verifier"
)

// A run directory must carry the TDX EAR policy this fork ships. KBS installs
// its compiled-in default with overwrite=false, so a seeded file is the only
// way to make an Operator Verifier affirming on a host whose TCB is reported
// OutOfDate.
func TestWriteRunDirSeedsEarPolicy(t *testing.T) {
	dir := t.TempDir()
	opts := verifier.Options{
		ResourcePolicy: "package policy\n",
		SharePayload:   []byte(`{"version":1}`),
	}
	if err := verifier.WriteRunDir(dir, verifier.Config{}, opts); err != nil {
		t.Fatalf("writeRunDir: %v", err)
	}

	path := filepath.Join(dir, verifier.ASPolicyDir, verifier.ASPolicyFile)
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the seeded AS policy: %v", err)
	}
	if string(got) != verifier.EarPolicy {
		t.Fatal("the seeded AS policy differs from the policy this build embeds")
	}
	for _, want := range []string{"package policy", `input["tdx"].tcb_status == "UpToDate"`, "hardware := 3 if", "trust_claims :="} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the seeded AS policy does not contain %q", want)
		}
	}
}

// The sealed-config check must accept DenyAll: no admin endpoint at all is at
// least as strict as one that demands a token, and it is the only mode the
// Red Hat build-of-trustee line can start with.
func TestCheckSecureAcceptsDenyAll(t *testing.T) {
	var c verifier.Config
	c.Admin.AuthorizationMode = verifier.AdminDenyAll
	if err := verifier.CheckSecure(c); err != nil {
		t.Fatalf("DenyAll was refused: %v", err)
	}
	c.Admin.AuthorizationMode = "InsecureAllowAll"
	if err := verifier.CheckSecure(c); err == nil {
		t.Fatal("InsecureAllowAll was accepted")
	}
}
