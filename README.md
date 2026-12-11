## goa plugin

### Use [slogdriver](https://github.com/kitagry/slogdriver)

```go
package design

import (
	slogdriver "github.com/kitagry/goaplugin/slogdriver/dsl"
	. "goa.design/goa/v3/dsl"
)

...

var _ = Service("calc", func() {
    slogdriver.HealthCheckPaths("/healthz")
})
```

The generated code requires `github.com/kitagry/slogdriver` v0.2.4 or later
(it reports `httpRequest.latency` in the seconds format that Cloud Logging reads).
Note that v0.2.4 requires Go 1.25 or later.
