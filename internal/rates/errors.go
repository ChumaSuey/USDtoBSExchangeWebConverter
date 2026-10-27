package rates

import "errors"

// errNoRates is returned by a provider that responded successfully but had no
// usable entries.
var errNoRates = errors.New("rates: provider returned no usable rates")
