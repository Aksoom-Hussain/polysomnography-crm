// Package ollama talks to a language model on this computer. Patient data must not leave it, so the client accepts
// only a loopback address and refuses the cloud models that Ollama can also serve under ordinary names.
package ollama

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

type Client struct {
	Model string

	url string
}

func New(url, model string) *Client {
	return &Client{url: strings.TrimRight(url, "/"), Model: model}
}

// ParseURL accepts an http address of this computer only.
func ParseURL(value string) (string, error) {
	u, err := url.Parse(value)
	if err != nil {
		return "", err
	}
	ip := net.ParseIP(u.Hostname())
	if u.Scheme != "http" || (u.Hostname() != "localhost" && (ip == nil || !ip.IsLoopback())) {
		return "", errors.New("must be an http address on this computer, such as http://127.0.0.1:11434")
	}

	return value, nil
}

type model struct {
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	RemoteHost  string `json:"remote_host"`
	RemoteModel string `json:"remote_model"`
}

// ensureLocal finds the model among those stored on this computer. A cloud model is listed with a remote host and
// without weights.
func (c *Client) ensureLocal(ctx context.Context) error {
	res, err := httpclient.Timeout(10*time.Second).EnsureSuccessful().Get(ctx, c.url+"/api/tags")
	if err != nil {
		return explain(err)
	}
	var list struct {
		Models []model `json:"models"`
	}
	if err := json.Unmarshal(res.Body, &list); err != nil {
		return fmt.Errorf("ollama: %w", err)
	}
	for _, m := range list.Models {
		if m.Name != c.Model && m.Name != c.Model+":latest" {
			continue
		}
		if m.RemoteHost != "" || m.RemoteModel != "" || m.Size < 1<<20 {
			return fmt.Errorf("The model %s runs in the cloud. Choose one that is stored on this computer.", c.Model)
		}
		return nil
	}

	return fmt.Errorf("The model %s is not installed in Ollama. Install it, or set OLLAMA_MODEL in app/.env to one you have.", c.Model)
}

// Ask sends one question and decodes the answer, which Ollama constrains to the JSON schema.
func (c *Client) Ask(ctx context.Context, system, question string, schema any, seed int, answer any) error {
	if err := c.ensureLocal(ctx); err != nil {
		return err
	}
	res, err := httpclient.Timeout(5*time.Minute).EnsureSuccessful().JSON(map[string]any{
		"model":  c.Model,
		"stream": false,
		"think":  false,
		"format": schema,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": question},
		},
		"options": map[string]any{"temperature": 0.2, "seed": seed, "num_ctx": 4096, "num_predict": 500},
	}).Post(ctx, c.url+"/api/chat")
	if err != nil {
		return explain(err)
	}
	var reply struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(res.Body, &reply); err != nil {
		return fmt.Errorf("ollama: %w", err)
	}
	if err := json.Unmarshal([]byte(reply.Message.Content), answer); err != nil {
		return errors.New("The model gave an unusable answer. Try again.")
	}

	return nil
}

func explain(err error) error {
	if failed, ok := errors.AsType[*httpclient.ConnectionError](err); ok {
		if failed.Timeout() {
			return errors.New("The model took too long to answer. Try again.")
		}
		return errors.New("Ollama is not running on this computer. Run start.cmd again, or start Ollama, then try again.")
	}

	return fmt.Errorf("ollama: %w", err)
}
