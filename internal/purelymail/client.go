package purelymail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const (
	DefaultBaseURL = "https://purelymail.com"

	TokenHeader = "Purelymail-Api-Token"

	requestTimeout = 30 * time.Second
)

type operation string

const (
	checkAccountCredit operation = "checkAccountCredit"
	createRoutingRule  operation = "createRoutingRule"
	deleteRoutingRule  operation = "deleteRoutingRule"
	listDomains        operation = "listDomains"
	listRoutingRules   operation = "listRoutingRules"
)

var ErrRuleNotFound = errors.New("routing rule not found")

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

type CreateRoutingRuleRequest struct {
	DomainName      string   `json:"domainName"`
	MatchUser       string   `json:"matchUser"`
	TargetAddresses []string `json:"targetAddresses"`
}

type Domain struct {
	Name                  string `json:"name"`
	AllowAccountReset     bool   `json:"allowAccountReset"`
	SymbolicSubaddressing bool   `json:"symbolicSubaddressing"`
	IsShared              bool   `json:"isShared"`
}

type RoutingRule struct {
	ID              int64    `json:"id"`
	DomainName      string   `json:"domainName"`
	Prefix          bool     `json:"prefix"`
	MatchUser       string   `json:"matchUser"`
	TargetAddresses []string `json:"targetAddresses"`
	Catchall        bool     `json:"catchall"`
}

type response struct {
	Type    string          `json:"type"`
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Result  json.RawMessage `json:"result"`
}

func New(baseURL, token string) *Client {
	return &Client{
		baseURL:    baseURL,
		token:      token,
		httpClient: &http.Client{Timeout: requestTimeout},
	}
}

func (c *Client) CheckAccountCredit(ctx context.Context) (string, error) {
	var result struct {
		Credit string `json:"credit"`
	}

	err := c.do(ctx, checkAccountCredit, struct{}{}, &result)

	return result.Credit, err
}

func (c *Client) CreateRoutingRule(ctx context.Context, request CreateRoutingRuleRequest) error {
	payload := struct {
		CreateRoutingRuleRequest
		Prefix   bool `json:"prefix"`
		Catchall bool `json:"catchall"`
	}{CreateRoutingRuleRequest: request}

	return c.do(ctx, createRoutingRule, payload, nil)
}

func (c *Client) DeleteRoutingRule(ctx context.Context, routingRuleID int64) error {
	payload := struct {
		RoutingRuleID int64 `json:"routingRuleId"`
	}{routingRuleID}

	return c.do(ctx, deleteRoutingRule, payload, nil)
}

func (c *Client) FindRoutingRuleID(ctx context.Context, domainName, matchUser string) (int64, error) {
	rules, err := c.ListRoutingRules(ctx)
	if err != nil {
		return 0, err
	}

	for _, rule := range rules {
		isExact := !rule.Prefix && !rule.Catchall
		isSameDomain := rule.DomainName == domainName
		isSameUser := rule.MatchUser == matchUser

		if isExact && isSameDomain && isSameUser {
			return rule.ID, nil
		}
	}

	return 0, fmt.Errorf("%s@%s: %w", matchUser, domainName, ErrRuleNotFound)
}

func (c *Client) ListDomains(ctx context.Context) ([]Domain, error) {
	payload := struct {
		IncludeShared bool `json:"includeShared"`
	}{false}

	var result struct {
		Domains []Domain `json:"domains"`
	}

	err := c.do(ctx, listDomains, payload, &result)

	return result.Domains, err
}

func (c *Client) ListRoutingRules(ctx context.Context) ([]RoutingRule, error) {
	var result struct {
		Rules []RoutingRule `json:"rules"`
	}

	err := c.do(ctx, listRoutingRules, struct{}{}, &result)

	return result.Rules, err
}

func (c *Client) do(ctx context.Context, op operation, payload, v any) error {
	req, err := c.newRequest(ctx, op, payload)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: unexpected status %d", op, resp.StatusCode)
	}

	var body response
	err = json.NewDecoder(resp.Body).Decode(&body)
	if err != nil {
		return fmt.Errorf("%s: decode response: %w", op, err)
	}

	if body.Type == "error" || body.Code != "" {
		return fmt.Errorf("%s: %s: %s", op, body.Code, body.Message)
	}

	if v == nil {
		return nil
	}

	err = json.Unmarshal(body.Result, v)
	if err != nil {
		return fmt.Errorf("%s: decode result: %w", op, err)
	}

	return nil
}

func (c *Client) newRequest(ctx context.Context, op operation, payload any) (*http.Request, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode request: %w", err)
	}

	url := c.baseURL + "/api/v0/" + string(op)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set(TokenHeader, c.token)
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}
