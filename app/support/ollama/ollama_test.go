package ollama

import "testing"

func TestOnlyThisComputerIsAccepted(t *testing.T) {
	for url, ok := range map[string]bool{
		"http://127.0.0.1:11434":           true,
		"http://localhost:11434":           true,
		"http://[::1]:11434":               true,
		"https://ollama.com":               false,
		"http://192.168.1.20:11434":        false,
		"http://127.0.0.1.example.com":     false,
		"http://127.0.0.1@example.com":     false,
		"http://localhost.example.com:114": false,
		"":                                 false,
	} {
		if _, err := ParseURL(url); (err == nil) != ok {
			t.Errorf("ParseURL(%q) error = %v, want accepted %v", url, err, ok)
		}
	}
}
