package verifier

import _ "embed"

// operatorEarPolicy is the TDX EAR policy writeRunDir seeds into every
// Operator Verifier run directory. It replaces KBS's compiled-in default,
// which cannot be affirming on a host whose Intel TCB is reported
// "OutOfDate". See operator-ear-policy.rego for what it checks and why.
//
//go:embed operator-ear-policy.rego
var operatorEarPolicy string
