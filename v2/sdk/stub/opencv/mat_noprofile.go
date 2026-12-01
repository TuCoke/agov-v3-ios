//go:build !matprofile
// +build !matprofile

package opencv

/*
#include <stdlib.h>
#include "core.h"
*/

// addMatToProfile does nothing if matprofile tag is not set.

// newMat returns a new Mat from a C Mat

// Close the Mat object.
func (m *Mat) Close() error { var r0 error; return r0 }
