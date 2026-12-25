package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
)

const natsBasePath = "/nats"

// GetNatsOperator returns the NATS operator (JWT, publicKey) from the Controller.
func (clt *Client) GetNatsOperator() (NatsOperatorResponse, error) {
	var out NatsOperatorResponse
	body, err := clt.doRequest("GET", natsBasePath+"/operator", nil)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// RotateNatsOperator rotates the NATS operator and returns the new operator info.
func (clt *Client) RotateNatsOperator() (NatsOperatorResponse, error) {
	var out NatsOperatorResponse
	body, err := clt.doRequest("POST", natsBasePath+"/operator/rotate", nil)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// GetNatsBootstrap returns NATS bootstrap data (operator JWT/publicKey/seed and system user creds).
// Only available when the Controller runs on the Kubernetes control plane; returns 403 otherwise.
// Intended for use by the K8s operator to bootstrap NATS.
func (clt *Client) GetNatsBootstrap() (NatsBootstrapResponse, error) {
	var out NatsBootstrapResponse
	body, err := clt.doRequest("GET", natsBasePath+"/bootstrap", nil)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// GetNatsHub returns the default NATS hub configuration.
func (clt *Client) GetNatsHub() (NatsHubResponse, error) {
	var out NatsHubResponse
	body, err := clt.doRequest("GET", natsBasePath+"/hub", nil)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// UpsertNatsHub creates or updates the default NATS hub.
func (clt *Client) UpsertNatsHub(req *NatsHubRequest) (NatsHubResponse, error) {
	var out NatsHubResponse
	body, err := clt.doRequest("PUT", natsBasePath+"/hub", req)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// RemoveNatsHubPeers removes NATS servers that are gone for good from the JetStream cluster: hub pods left over
// from a scale-down on Kubernetes, and agents whose NATS server is gone but still counted as a member. It works
// on every control plane. On success none of the named servers is a JetStream peer any more, so the storage of
// removed hub pods can be deleted. A name that the cluster does not know, such as a misspelled one, is not an
// error; it is listed in NotMembers.
//
// Every status below is returned as an *HTTPError; read it from Code:
//   - 400: the list is empty or has duplicates, or a name is empty or longer than 255 characters.
//   - 403: the caller's role lacks the update verb on natsHub.
//   - 409: nothing was removed. A server is still within the hub's replica count or still online, or an agent
//     runs a NATS server under that name. Also returned when the hub StatefulSet does not exist, when an agent
//     is named while the last NATS server runs without a cluster, and when the hub is neither on Kubernetes nor
//     an agent.
//   - 503: the hub is unreachable, has no JetStream leader, or is changing another member. Some peers may
//     already be gone; retry later with the same list. Without a majority of the JetStream peers online there
//     is no leader, and a retry does not help. To avoid that, scale down one server at a time and remove its
//     peer before the next.
//
// The Controller can take longer than the default client timeout of 10 seconds. Set Options.Timeout higher, or
// repeat the call after a timeout; repeating is safe.
//
// A Controller without this endpoint returns 404, which is a *NotFoundError.
func (clt *Client) RemoveNatsHubPeers(req *NatsHubPeersRemoveRequest) (NatsHubPeersRemoveResponse, error) {
	var out NatsHubPeersRemoveResponse
	body, err := clt.doRequest("POST", natsBasePath+"/hub/peers/remove", req)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// ListNatsAccounts returns all NATS accounts.
func (clt *Client) ListNatsAccounts() (NatsListAccountsResponse, error) {
	var out NatsListAccountsResponse
	body, err := clt.doRequest("GET", natsBasePath+"/accounts", nil)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// ListNatsUsers returns all NATS users across accounts.
func (clt *Client) ListNatsUsers() (NatsListUsersResponse, error) {
	var out NatsListUsersResponse
	body, err := clt.doRequest("GET", natsBasePath+"/users", nil)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// ListNatsAccountRules returns all NATS account rules.
func (clt *Client) ListNatsAccountRules() (NatsListAccountRulesResponse, error) {
	var out NatsListAccountRulesResponse
	body, err := clt.doRequest("GET", natsBasePath+"/account-rules", nil)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// CreateNatsAccountRule creates an account rule with a JSON body.
func (clt *Client) CreateNatsAccountRule(payload NatsAccountRulePayload) (NatsRuleInfo, error) {
	var out NatsRuleInfo
	body, err := clt.doRequest("POST", natsBasePath+"/account-rules", payload)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// CreateNatsAccountRuleFromYAML creates an account rule from a YAML file.
func (clt *Client) CreateNatsAccountRuleFromYAML(file io.Reader) (NatsRuleInfo, error) {
	var out NatsRuleInfo
	reqBody := &bytes.Buffer{}
	w := multipart.NewWriter(reqBody)
	part, err := w.CreateFormFile("natsAccountRule", "natsAccountRule.yaml")
	if err != nil {
		return out, err
	}
	if _, err = io.Copy(part, file); err != nil {
		return out, err
	}
	if err = w.Close(); err != nil {
		return out, err
	}
	headers := map[string]string{"Content-Type": w.FormDataContentType()}
	body, err := clt.doRequestWithHeaders("POST", natsBasePath+"/account-rules/yaml", reqBody, headers)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// UpdateNatsAccountRule updates an account rule by name with a JSON body.
func (clt *Client) UpdateNatsAccountRule(ruleName string, payload NatsAccountRulePayload) (NatsRuleInfo, error) {
	var out NatsRuleInfo
	body, err := clt.doRequest("PATCH", natsBasePath+"/account-rules/"+ruleName, payload)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// UpdateNatsAccountRuleFromYAML updates an account rule by name from a YAML file.
func (clt *Client) UpdateNatsAccountRuleFromYAML(ruleName string, file io.Reader) (NatsRuleInfo, error) {
	var out NatsRuleInfo
	reqBody := &bytes.Buffer{}
	w := multipart.NewWriter(reqBody)
	part, err := w.CreateFormFile("natsAccountRule", "natsAccountRule.yaml")
	if err != nil {
		return out, err
	}
	if _, err = io.Copy(part, file); err != nil {
		return out, err
	}
	if err = w.Close(); err != nil {
		return out, err
	}
	headers := map[string]string{"Content-Type": w.FormDataContentType()}
	body, err := clt.doRequestWithHeaders("PATCH", natsBasePath+"/account-rules/yaml/"+ruleName, reqBody, headers)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// DeleteNatsAccountRule deletes an account rule by name.
func (clt *Client) DeleteNatsAccountRule(ruleName string) error {
	_, err := clt.doRequest("DELETE", natsBasePath+"/account-rules/"+ruleName, nil)
	return err
}

// ListNatsUserRules returns all NATS user rules.
func (clt *Client) ListNatsUserRules() (NatsListUserRulesResponse, error) {
	var out NatsListUserRulesResponse
	body, err := clt.doRequest("GET", natsBasePath+"/user-rules", nil)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// CreateNatsUserRule creates a user rule with a JSON body.
func (clt *Client) CreateNatsUserRule(payload NatsUserRulePayload) (NatsRuleInfo, error) {
	var out NatsRuleInfo
	body, err := clt.doRequest("POST", natsBasePath+"/user-rules", payload)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// CreateNatsUserRuleFromYAML creates a user rule from a YAML file.
func (clt *Client) CreateNatsUserRuleFromYAML(file io.Reader) (NatsRuleInfo, error) {
	var out NatsRuleInfo
	reqBody := &bytes.Buffer{}
	w := multipart.NewWriter(reqBody)
	part, err := w.CreateFormFile("natsUserRule", "natsUserRule.yaml")
	if err != nil {
		return out, err
	}
	if _, err = io.Copy(part, file); err != nil {
		return out, err
	}
	if err = w.Close(); err != nil {
		return out, err
	}
	headers := map[string]string{"Content-Type": w.FormDataContentType()}
	body, err := clt.doRequestWithHeaders("POST", natsBasePath+"/user-rules/yaml", reqBody, headers)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// UpdateNatsUserRule updates a user rule by name with a JSON body.
func (clt *Client) UpdateNatsUserRule(ruleName string, payload NatsUserRulePayload) (NatsRuleInfo, error) {
	var out NatsRuleInfo
	body, err := clt.doRequest("PATCH", natsBasePath+"/user-rules/"+ruleName, payload)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// UpdateNatsUserRuleFromYAML updates a user rule by name from a YAML file.
func (clt *Client) UpdateNatsUserRuleFromYAML(ruleName string, file io.Reader) (NatsRuleInfo, error) {
	var out NatsRuleInfo
	reqBody := &bytes.Buffer{}
	w := multipart.NewWriter(reqBody)
	part, err := w.CreateFormFile("natsUserRule", "natsUserRule.yaml")
	if err != nil {
		return out, err
	}
	if _, err = io.Copy(part, file); err != nil {
		return out, err
	}
	if err = w.Close(); err != nil {
		return out, err
	}
	headers := map[string]string{"Content-Type": w.FormDataContentType()}
	body, err := clt.doRequestWithHeaders("PATCH", natsBasePath+"/user-rules/yaml/"+ruleName, reqBody, headers)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// DeleteNatsUserRule deletes a user rule by name.
func (clt *Client) DeleteNatsUserRule(ruleName string) error {
	_, err := clt.doRequest("DELETE", natsBasePath+"/user-rules/"+ruleName, nil)
	return err
}

// GetNatsAccount returns the NATS account for the given application name.
func (clt *Client) GetNatsAccount(appName string) (NatsAccountInfo, error) {
	var out NatsAccountInfo
	body, err := clt.doRequest("GET", natsBasePath+"/accounts/"+appName, nil)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// EnsureNatsAccount ensures a NATS account exists for the application (enable NATS for app).
func (clt *Client) EnsureNatsAccount(appName string, req *NatsEnsureAccountRequest) (NatsAccountInfo, error) {
	var out NatsAccountInfo
	body, err := clt.doRequest("POST", natsBasePath+"/accounts/"+appName, req)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// ListNatsAccountUsers returns NATS users for the given application's account.
func (clt *Client) ListNatsAccountUsers(appName string) (NatsListAccountUsersResponse, error) {
	var out NatsListAccountUsersResponse
	body, err := clt.doRequest("GET", natsBasePath+"/accounts/"+appName+"/users", nil)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// CreateNatsUser creates a NATS user for the given application's account.
func (clt *Client) CreateNatsUser(appName string, req *NatsCreateUserRequest) (NatsUserInfo, error) {
	var out NatsUserInfo
	body, err := clt.doRequest("POST", natsBasePath+"/accounts/"+appName+"/users", req)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// GetNatsUserCreds returns the credentials (creds file as base64) for a NATS user.
func (clt *Client) GetNatsUserCreds(appName, userName string) (NatsUserCredsResponse, error) {
	var out NatsUserCredsResponse
	path := fmt.Sprintf("%s/accounts/%s/users/%s/creds", natsBasePath, appName, userName)
	body, err := clt.doRequest("GET", path, nil)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// DeleteNatsUser deletes a NATS user for the given application.
func (clt *Client) DeleteNatsUser(appName, userName string) error {
	path := fmt.Sprintf("%s/accounts/%s/users/%s", natsBasePath, appName, userName)
	_, err := clt.doRequest("DELETE", path, nil)
	return err
}

// CreateNatsMqttBearer creates an MQTT bearer user for the given application.
func (clt *Client) CreateNatsMqttBearer(appName string, req *NatsCreateMqttBearerRequest) (NatsUserInfo, error) {
	var out NatsUserInfo
	body, err := clt.doRequest("POST", natsBasePath+"/accounts/"+appName+"/mqtt-bearer", req)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(body, &out)
	return out, err
}

// DeleteNatsMqttBearer deletes an MQTT bearer user for the given application.
func (clt *Client) DeleteNatsMqttBearer(appName, userName string) error {
	path := fmt.Sprintf("%s/accounts/%s/mqtt-bearer/%s", natsBasePath, appName, userName)
	_, err := clt.doRequest("DELETE", path, nil)
	return err
}
