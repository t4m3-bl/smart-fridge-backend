package domain

type Provider string

const (
	ProviderYandex Provider = "yandex"
)

func (e Provider) IsValid() bool {
	return e == ProviderYandex
}

func ToProvider(s string) (Provider, error) {
	p := Provider(s)
	if !p.IsValid() {
		return "", NewValidationErr("provider", "unknown provider")
	}

	return p, nil
}
