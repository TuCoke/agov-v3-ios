// Package matchwork bounds simultaneous native match work in one script.
package matchwork

import "gomaton.dev/sdk/internal/workbudget"

// Enter must precede score/scratch allocation, not just native thread creation.
func Enter() func() { return workbudget.Enter() }
