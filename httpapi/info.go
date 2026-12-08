package httpapi

type Info struct {
	Version string   `json:"version"`
	Auth    AuthInfo `json:"auth"`
}

func (Info) JSendKey() string {
	return "info"
}

type AuthInfo struct {
	Providers []string `json:"providers"`
}
