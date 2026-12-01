package verifier

// Exported for the external test package only; not part of the API.
const (
	ASPolicyDir  = asPolicyDir
	ASPolicyFile = asPolicyFile
)

// EarPolicy is the TDX EAR policy this fork seeds into every Operator
// Verifier run directory.
const EarPolicy = operatorEarPolicy

// WriteRunDir is writeRunDir, so a test can check what a run directory holds
// without starting KBS.
var WriteRunDir = writeRunDir
