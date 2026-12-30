package clients

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// VPC uses the same tracked ProviderConfig and credentials as the Terraform
// resources. Only the fixed, site-specific gateway can receive signed requests.
type VPC struct {
	gateway, region, accessKey, secretKey string
}

var vpcGateways = map[string]string{
	defaultSite: "https://ncloud.apigw.ntruss.com",
	siteGov:     "https://ncloud.apigw.gov-ntruss.com",
	siteFin:     "https://ncloud.apigw.fin-ntruss.com",
}

var vpcHTTP = &http.Client{
	Timeout:       30 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// NewVPC resolves credentials on each connection to honor secret rotation.
func NewVPC(ctx context.Context, kube client.Client, mg resource.ModernManaged) (*VPC, error) {
	setup, err := TerraformSetupBuilder("", "", "")(ctx, kube, mg)
	if err != nil {
		return nil, err
	}
	cfg := setup.Configuration
	return &VPC{
		gateway:   vpcGateways[cfg["site"].(string)],
		region:    cfg["region"].(string),
		accessKey: cfg[credentialKeyAccessKey].(string),
		secretKey: cfg[credentialKeySecretKey].(string),
	}, nil
}

func (c *VPC) request(ctx context.Context, operation string, params url.Values, now time.Time) (*http.Request, error) {
	q := make(url.Values, len(params)+2)
	for k, v := range params {
		q[k] = v
	}
	q.Set("regionCode", c.region)
	q.Set("responseFormatType", "json")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.gateway+"/vpc/v2/"+url.PathEscape(operation)+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	timestamp := strconv.FormatInt(now.UnixMilli(), 10)
	mac := hmac.New(sha256.New, []byte(c.secretKey))
	_, _ = fmt.Fprintf(mac, "%s %s\n%s\n%s", req.Method, req.URL.RequestURI(), timestamp, c.accessKey)
	req.Header.Set("x-ncp-apigw-timestamp", timestamp)
	req.Header.Set("x-ncp-iam-access-key", c.accessKey)
	req.Header.Set("x-ncp-apigw-signature-v2", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	return req, nil
}

// Call validates the Ncloud envelope even for operations with no useful payload.
// Never expose request URLs (which can contain account IDs) or raw error bodies.
func (c *VPC) Call(ctx context.Context, operation string, params url.Values, out any) error {
	req, err := c.request(ctx, operation, params, time.Now())
	if err != nil {
		return err
	}
	resp, err := vpcHTTP.Do(req)
	if err != nil {
		var transport *url.Error
		if errors.As(err, &transport) {
			err = transport.Err
		}
		return fmt.Errorf("%s: %w", operation, err)
	}
	defer func() { _ = resp.Body.Close() }()
	const limit = 16 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return fmt.Errorf("%s: %w", operation, err)
	}
	if len(body) > limit {
		return fmt.Errorf("%s: response too large", operation)
	}
	return decodeVPC(operation, resp.StatusCode, body, out)
}

func decodeVPC(operation string, status int, body []byte, out any) error {
	var envelope map[string]struct {
		ReturnCode json.Number `json:"returnCode"`
		ErrorCode  json.Number `json:"errorCode"`
	}
	err := json.Unmarshal(body, &envelope)
	result, ok := envelope[operation+"Response"]
	if status < 200 || status >= 300 || !ok || err != nil || result.ReturnCode != "0" {
		code := result.ReturnCode
		if code == "" {
			code = envelope["responseError"].ReturnCode
		}
		if code == "" {
			code = envelope["error"].ErrorCode
		}
		return fmt.Errorf("%s: invalid or unsuccessful response (HTTP %d, code %q)", operation, status, code)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(body, out)
}
