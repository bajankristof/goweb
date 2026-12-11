package cookieutil

import (
	"net/http"
	"sync/atomic"
)

const (
	prefixHost   = "__Host-"
	prefixSecure = "__Secure-"
)

var defaultPolicy atomic.Pointer[Policy]

type Policy struct {
	Secure bool
}

func DefaultPolicy() Policy {
	if p := defaultPolicy.Load(); p != nil {
		return *p
	}
	return Policy{Secure: true}
}

func SetDefaultPolicy(p Policy) {
	defaultPolicy.Store(&p)
}

func Name(name, path string) string {
	return DefaultPolicy().Name(name, path)
}

func Read(r *http.Request, name, path string) string {
	return DefaultPolicy().Read(r, name, path)
}

func Set(w http.ResponseWriter, c *http.Cookie) {
	DefaultPolicy().Set(w, c)
}

func Clear(w http.ResponseWriter, name, path string) {
	DefaultPolicy().Clear(w, name, path)
}

func (p Policy) Name(name, path string) string {
	switch {
	case !p.Secure:
		return name
	case path == "/":
		return prefixHost + name
	default:
		return prefixSecure + name
	}
}

func (p Policy) Read(r *http.Request, name, path string) string {
	c, err := r.Cookie(p.Name(name, path))
	if err != nil {
		return ""
	}
	return c.Value
}

func (p Policy) Set(w http.ResponseWriter, c *http.Cookie) {
	cc := *c
	cc.Name = p.Name(c.Name, c.Path)
	cc.Secure = p.Secure
	http.SetCookie(w, &cc)
}

func (p Policy) Clear(w http.ResponseWriter, name, path string) {
	p.Set(w, &http.Cookie{Name: name, Path: path, MaxAge: -1})
}
