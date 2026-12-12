package browser

import cliamp "github.com/cliamp/provider-tidal/sdk"

func Open(url string) error { return cliamp.Call("browser.open", map[string]string{"url": url}, nil) }
