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
	for _, want := range []string{"package policy", `input["tdx"].tcb_status == "UpToDate"`, "hardware := 3 if"} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the seeded AS policy does not contain %q", want)
		}
	}
}
