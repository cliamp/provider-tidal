package authurl

import cliamp "github.com/cliamp/provider-tidal/sdk"

type Observer struct{ f func(string) }

func (o *Observer) Set(f func(string)) { o.f = f }
func (o *Observer) Notify(name, url string) {
	if o.f != nil {
		o.f(url)
	}
	_ = cliamp.Call("ui.message", map[string]any{"text": url, "seconds": 60}, nil)
}
