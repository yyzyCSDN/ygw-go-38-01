// Package clock provides an injectable time source so TTL decisions are
// deterministic in tests.
package clock

import "time"

// Now returns the current time. Tests may replace it.
var Now = time.Now
