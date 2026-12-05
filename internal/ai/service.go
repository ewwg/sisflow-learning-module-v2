package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var ErrNotConfigured = errors.New("AI provider is not configured")

// Message is the provider-neutral conversation message shape.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Provider interface {
	Chat(context.Context, Config, []Message) (string, error)
}

type Service struct {
	config   Config
	provider Provider
}

func NewService(config Config, provider Provider) *Service {
	if provider == nil {
		provider = NewOpenAICompatibleProvider(nil)
	}
	return &Service{config: config, provider: provider}
}

func (s *Service) Enabled() bool { return s != nil && s.config.IsEnabled() }

func (s *Service) PublicStatus() map[string]any {
	if s == nil {
		return map[string]any{"enabled": false, "provider": "", "model": ""}
	}
	return map[string]any{
		"enabled":  s.config.IsEnabled(),
		"provider": s.config.Provider,
		"model":    firstModel(s.config),
	}
}

func (s *Service) Chat(ctx context.Context, messages []Message) (string, error) {
	answer, _, err := s.ChatWithModel(ctx, messages)
	return answer, err
}

func (s *Service) ChatWithModel(ctx context.Context, messages []Message) (string, string, error) {
	started := time.Now()
	if !s.Enabled() {
		log.Printf("[AI][error] event=ai.request.rejected reason=not_configured")
		return "", "", ErrNotConfigured
	}
	if s.provider == nil {
		log.Printf("[AI][error] event=ai.request.rejected reason=provider_adapter_unavailable")
		return "", "", errors.New("AI provider adapter is unavailable")
	}
	models := s.config.ModelList()
	log.Printf("[AI][info] event=ai.request.started provider=%q models=%q message_count=%d timeout=%s proxy=%q", s.config.Provider, models, len(messages), s.config.EffectiveTimeout(), safeProxyURL(s.config.Proxy))
	// Deliberately verbose: this is a single-user deployment and the log is the diagnostic record.
	log.Printf("[AI][debug] event=ai.conversation.input system_instruction=%q messages=%+v", s.config.SystemInstruction, messages)
	var lastErr error
	for index, model := range models {
		attemptStarted := time.Now()
		attempt := s.config
		attempt.Model = model
		log.Printf("[AI][info] event=ai.model.attempt provider=%q model=%q attempt=%d/%d", attempt.Provider, model, index+1, len(models))
		answer, err := s.provider.Chat(ctx, attempt, messages)
		elapsed := time.Since(attemptStarted)
		if err == nil {
			log.Printf("[AI][debug] event=ai.model.response provider=%q model=%q duration=%s answer=%q", attempt.Provider, model, elapsed, answer)
			log.Printf("[AI][info] event=ai.request.completed provider=%q model=%q duration=%s total_duration=%s", attempt.Provider, model, elapsed, time.Since(started))
			return answer, model, nil
		}
		log.Printf("[AI][error] event=ai.model.failed provider=%q model=%q duration=%s error=%q", attempt.Provider, model, elapsed, err.Error())
		if index+1 < len(models) {
			log.Printf("[AI][warn] event=ai.model.fallback from=%q to=%q", model, models[index+1])
		}
		lastErr = fmt.Errorf("model %q failed: %w", model, err)
	}
	log.Printf("[AI][error] event=ai.request.failed provider=%q duration=%s error=%q", s.config.Provider, time.Since(started), lastErr)
	return "", "", lastErr
}

func safeProxyURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u == nil {
		return "<invalid-proxy-url>"
	}
	if u.User != nil {
		u.User = url.UserPassword("***", "***")
	}
	return u.String()
}

type OpenAICompatibleProvider struct {
	client *http.Client
}

func NewOpenAICompatibleProvider(client *http.Client) *OpenAICompatibleProvider {
	if client == nil {
		client = &http.Client{}
	}
	return &OpenAICompatibleProvider{client: client}
}

type chatCompletionsRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature *float64  `json:"temperature,omitempty"`
}

type chatCompletionsResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (p *OpenAICompatibleProvider) Chat(ctx context.Context, cfg Config, messages []Message) (string, error) {
	providerMessages := make([]Message, 0, len(messages)+1)
	if instruction := strings.TrimSpace(cfg.SystemInstruction); instruction != "" {
		providerMessages = append(providerMessages, Message{Role: "system", Content: instruction})
	}
	providerMessages = append(providerMessages, messages...)

	temperature := cfg.Temperature
	payload, err := json.Marshal(chatCompletionsRequest{
		Model: cfg.Model, Messages: providerMessages, MaxTokens: cfg.MaxOutputTokens, Temperature: &temperature,
	})
	if err != nil {
		return "", fmt.Errorf("encode provider request: %w", err)
	}
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("create provider request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	requestStarted := time.Now()
	log.Printf("[AI][debug] event=ai.http.request method=%s url=%q model=%q timeout=%s proxy=%q body=%s", req.Method, req.URL.String(), cfg.Model, cfg.EffectiveTimeout(), safeProxyURL(cfg.Proxy), string(payload))

	client := p.client
	copyClient := *client
	copyClient.Timeout = cfg.EffectiveTimeout()
	if strings.TrimSpace(cfg.Proxy) != "" {
		proxyURL, parseErr := url.Parse(cfg.Proxy)
		if parseErr != nil || proxyURL.Scheme == "" || proxyURL.Host == "" {
			return "", fmt.Errorf("invalid LLM proxy URL %q", cfg.Proxy)
		}
		transport, ok := copyClient.Transport.(*http.Transport)
		if !ok || transport == nil {
			transport = http.DefaultTransport.(*http.Transport)
		}
		transport = transport.Clone()
		switch strings.ToLower(proxyURL.Scheme) {
		case "http", "https":
			transport.Proxy = http.ProxyURL(proxyURL)
		case "socks5", "socks5h":
			if proxyURL.Path != "" && proxyURL.Path != "/" || proxyURL.RawQuery != "" || proxyURL.Fragment != "" {
				return "", fmt.Errorf("invalid SOCKS5 proxy URL %q: path, query and fragment are not supported", cfg.Proxy)
			}
			dialContext, dialErr := newSOCKS5DialContext(proxyURL)
			if dialErr != nil {
				return "", fmt.Errorf("configure SOCKS5 proxy: %w", dialErr)
			}
			transport.Proxy = nil
			transport.DialContext = dialContext
		default:
			return "", fmt.Errorf("unsupported LLM proxy scheme %q; supported schemes are http, https, socks5 and socks5h", proxyURL.Scheme)
		}
		copyClient.Transport = transport
	}
	client = &copyClient
	log.Printf("[AI][info] event=ai.connection.started provider=%q model=%q endpoint=%q proxy=%q", cfg.Provider, cfg.Model, req.URL.Host, safeProxyURL(cfg.Proxy))
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[AI][error] event=ai.connection.failed provider=%q model=%q endpoint=%q duration=%s error=%q", cfg.Provider, cfg.Model, req.URL.Host, time.Since(requestStarted), err.Error())
		log.Printf("[AI][error] event=ai.http.transport_failed url=%q duration=%s error=%q", req.URL.String(), time.Since(requestStarted), err.Error())
		return "", fmt.Errorf("provider request failed: %w", err)
	}
	log.Printf("[AI][info] event=ai.connection.success provider=%q model=%q endpoint=%q http_status=%d duration=%s", cfg.Provider, cfg.Model, req.URL.Host, resp.StatusCode, time.Since(requestStarted))
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		log.Printf("[AI][error] event=ai.http.response_read_failed status=%d error=%q", resp.StatusCode, err.Error())
		return "", fmt.Errorf("read provider response: %w", err)
	}
	log.Printf("[AI][debug] event=ai.http.response status=%d duration=%s headers=%v body=%s", resp.StatusCode, time.Since(requestStarted), resp.Header, string(body))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var providerErr chatCompletionsResponse
		if json.Unmarshal(body, &providerErr) == nil && providerErr.Error != nil && strings.TrimSpace(providerErr.Error.Message) != "" {
			return "", fmt.Errorf("provider returned HTTP %d: %s", resp.StatusCode, providerErr.Error.Message)
		}
		return "", fmt.Errorf("provider returned HTTP %d", resp.StatusCode)
	}
	var result chatCompletionsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("[AI][error] event=ai.http.decode_failed error=%q body=%s", err.Error(), string(body))
		return "", fmt.Errorf("decode provider response: %w", err)
	}
	if len(result.Choices) == 0 {
		return "", errors.New("provider returned no choices")
	}
	answer := strings.TrimSpace(result.Choices[0].Message.Content)
	if answer == "" {
		return "", errors.New("provider returned an empty answer")
	}
	return answer, nil
}

// newSOCKS5DialContext creates a SOCKS5 CONNECT dialer. Domain names are sent
// to the proxy as domain-name addresses (ATYP=3), so DNS resolution happens
// remotely instead of on the SisFlow host. Both socks5:// and socks5h:// are
// accepted for configuration clarity.
func newSOCKS5DialContext(proxyURL *url.URL) (func(context.Context, string, string) (net.Conn, error), error) {
	if proxyURL == nil || proxyURL.Hostname() == "" {
		return nil, errors.New("SOCKS5 proxy host is required")
	}
	proxyAddress := proxyURL.Host
	if _, _, err := net.SplitHostPort(proxyAddress); err != nil {
		return nil, fmt.Errorf("SOCKS5 proxy must include host and port: %w", err)
	}
	var username, password string
	if proxyURL.User != nil {
		username = proxyURL.User.Username()
		password, _ = proxyURL.User.Password()
		if len(username) == 0 || len(username) > 255 || len(password) > 255 {
			return nil, errors.New("SOCKS5 username and password must each contain 1 to 255 bytes")
		}
	}

	return func(ctx context.Context, network, target string) (net.Conn, error) {
		socksStarted := time.Now()
		log.Printf("[AI][info] event=ai.socks5.connect.started proxy=%q target=%q network=%q remote_dns=true", safeProxyURL(proxyURL.String()), target, network)
		if network != "tcp" && network != "tcp4" && network != "tcp6" {
			return nil, fmt.Errorf("SOCKS5 does not support network %q", network)
		}
		proxyConn, err := (&net.Dialer{}).DialContext(ctx, "tcp", proxyAddress)
		if err != nil {
			log.Printf("[AI][error] event=ai.socks5.proxy_tcp_failed proxy=%q duration=%s error=%q", safeProxyURL(proxyURL.String()), time.Since(socksStarted), err.Error())
			return nil, fmt.Errorf("connect to SOCKS5 proxy: %w", err)
		}
		log.Printf("[AI][debug] event=ai.socks5.proxy_tcp_connected proxy=%q", safeProxyURL(proxyURL.String()))
		stopCancel := context.AfterFunc(ctx, func() { _ = proxyConn.Close() })
		defer stopCancel()
		if deadline, ok := ctx.Deadline(); ok {
			if err := proxyConn.SetDeadline(deadline); err != nil {
				_ = proxyConn.Close()
				return nil, err
			}
		}
		stage := "greeting"
		fail := func(err error) (net.Conn, error) {
			log.Printf("[AI][error] event=ai.socks5.handshake_failed stage=%q proxy=%q target=%q duration=%s error=%q", stage, safeProxyURL(proxyURL.String()), target, time.Since(socksStarted), err.Error())
			_ = proxyConn.Close()
			return nil, err
		}

		methods := []byte{0}
		if proxyURL.User != nil {
			methods = append(methods, 2)
		}
		greeting := []byte{5, byte(len(methods))}
		greeting = append(greeting, methods...)
		if _, err := proxyConn.Write(greeting); err != nil {
			return fail(fmt.Errorf("SOCKS5 greeting: %w", err))
		}
		stage = "method_selection"
		var selection [2]byte
		if _, err := io.ReadFull(proxyConn, selection[:]); err != nil {
			return fail(fmt.Errorf("SOCKS5 method selection: %w", err))
		}
		log.Printf("[AI][debug] event=ai.socks5.auth_method_selected method=%d", selection[1])
		if selection[0] != 5 || selection[1] == 0xff {
			return fail(errors.New("SOCKS5 proxy rejected available authentication methods"))
		}
		stage = "authentication"
		switch selection[1] {
		case 0:
		case 2:
			if proxyURL.User == nil {
				return fail(errors.New("SOCKS5 proxy requires authentication but no credentials were configured"))
			}
			auth := []byte{1, byte(len(username))}
			auth = append(auth, username...)
			auth = append(auth, byte(len(password)))
			auth = append(auth, password...)
			if _, err := proxyConn.Write(auth); err != nil {
				return fail(fmt.Errorf("SOCKS5 authentication: %w", err))
			}
			var authReply [2]byte
			if _, err := io.ReadFull(proxyConn, authReply[:]); err != nil {
				return fail(fmt.Errorf("SOCKS5 authentication response: %w", err))
			}
			if authReply[0] != 1 || authReply[1] != 0 {
				log.Printf("[AI][error] event=ai.socks5.authentication_failed reply=%v", authReply)
				return fail(errors.New("SOCKS5 authentication failed"))
			}
			log.Printf("[AI][debug] event=ai.socks5.authentication_succeeded")
		default:
			return fail(fmt.Errorf("SOCKS5 proxy selected unsupported authentication method %d", selection[1]))
		}

		stage = "target_address"
		host, portText, err := net.SplitHostPort(target)
		if err != nil {
			return fail(fmt.Errorf("invalid target address %q: %w", target, err))
		}
		port, err := strconv.ParseUint(portText, 10, 16)
		if err != nil {
			return fail(fmt.Errorf("invalid target port %q", portText))
		}
		request := []byte{5, 1, 0}
		if ip := net.ParseIP(host); ip != nil {
			if ip4 := ip.To4(); ip4 != nil {
				request = append(request, 1)
				request = append(request, ip4...)
			} else {
				request = append(request, 4)
				request = append(request, ip.To16()...)
			}
		} else {
			if len(host) == 0 || len(host) > 255 {
				return fail(fmt.Errorf("invalid target hostname length: %d", len(host)))
			}
			request = append(request, 3, byte(len(host)))
			request = append(request, host...)
		}
		request = append(request, byte(port>>8), byte(port))
		stage = "connect_request"
		if _, err := proxyConn.Write(request); err != nil {
			return fail(fmt.Errorf("SOCKS5 CONNECT request: %w", err))
		}
		stage = "connect_response"
		var reply [4]byte
		if _, err := io.ReadFull(proxyConn, reply[:]); err != nil {
			return fail(fmt.Errorf("SOCKS5 CONNECT response: %w", err))
		}
		if reply[0] != 5 || reply[1] != 0 {
			log.Printf("[AI][error] event=ai.socks5.connect_rejected reply_code=%d target=%q", reply[1], target)
			return fail(fmt.Errorf("SOCKS5 CONNECT failed with reply code %d", reply[1]))
		}
		log.Printf("[AI][info] event=ai.socks5.connect.succeeded proxy=%q target=%q duration=%s", safeProxyURL(proxyURL.String()), target, time.Since(socksStarted))
		stage = "bound_address"
		var bindLength int
		switch reply[3] {
		case 1:
			bindLength = 4
		case 4:
			bindLength = 16
		case 3:
			var length [1]byte
			if _, err := io.ReadFull(proxyConn, length[:]); err != nil {
				return fail(fmt.Errorf("SOCKS5 bound address: %w", err))
			}
			bindLength = int(length[0])
		default:
			return fail(fmt.Errorf("SOCKS5 returned unknown address type %d", reply[3]))
		}
		if _, err := io.CopyN(io.Discard, proxyConn, int64(bindLength+2)); err != nil {
			return fail(fmt.Errorf("SOCKS5 bound address: %w", err))
		}
		stage = "clear_deadline"
		if err := proxyConn.SetDeadline(time.Time{}); err != nil {
			return fail(err)
		}
		return proxyConn, nil
	}, nil
}

func firstModel(cfg Config) string {
	models := cfg.ModelList()
	if len(models) == 0 {
		return ""
	}
	return models[0]
}

// DefaultConfig supplies conservative defaults; credentials are always injected
// separately from the environment.
func DefaultConfig() Config {
	return Config{
		Provider:          "openrouter",
		BaseURL:           "https://openrouter.ai/api/v1",
		Temperature:       0.7,
		MaxOutputTokens:   500,
		TimeoutSeconds:    45,
		SystemInstruction: "Ты — AI-куратор SisFlow. Общайся уважительно, ясно и доброжелательно. Отвечай на вопрос пользователя, не выдумывай сведения о платформе и не утверждай, что выполнял действия, которых не выполнял. Если контекста недостаточно, прямо скажи об этом и уточни необходимое.",
	}
}
