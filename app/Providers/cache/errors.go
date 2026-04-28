package cache

import "errors"

// ErrCacheMiss is returned when Get cannot find the requested key.
var ErrCacheMiss = errors.New("cache: miss")
