/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package deployhost

import (
	"io"
	"net/url"
	"strings"

	"github.com/gophercloud/gophercloud"
)

// DeployHost is a single entry from the USM per-host deploy list
// (GET v1/deploy_host).
type DeployHost struct {
	Hostname         string  `json:"hostname"`
	SoftwareRelease  string  `json:"software_release"`
	TargetRelease    *string `json:"target_release"`
	RebootRequired   *bool   `json:"reboot_required"`
	PreUpgradeDeploy bool    `json:"pre_upgrade_deploy"`
	HostState        *string `json:"host_state"`
}

// List returns the per-host deploy state (GET v1/deploy_host). The response is
// a flat JSON array (empty when no deploy is in progress).
func List(c *gophercloud.ServiceClient) ([]DeployHost, error) {
	var result []DeployHost
	_, err := c.Get(listURL(c), &result, &gophercloud.RequestOpts{
		OkCodes: []int{200},
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// readBody performs a request and returns the raw response body. The
// endpoints return a JSON/text body that the caller parses, so JSONResponse is
// left nil and the body is read directly.
func readBody(c *gophercloud.ServiceClient, method, reqURL string, opts *gophercloud.RequestOpts) (string, error) {
	r, err := c.Request(method, reqURL, opts)
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	data, err := io.ReadAll(r.Body)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func post(c *gophercloud.ServiceClient, reqURL string) (string, error) {
	return readBody(c, "POST", reqURL, &gophercloud.RequestOpts{
		RawBody: strings.NewReader(""),
		OkCodes: []int{200},
	})
}

// Deploy starts the deploy on a host (POST v1/deploy_host/{hostname}). When
// force is true the "force" path segment is appended. It returns the raw
// response body.
func Deploy(c *gophercloud.ServiceClient, hostname string, force bool) (string, error) {
	return post(c, deployURL(c, hostname, force))
}

// Rollback rolls back the deploy on a host
// (POST v1/deploy_host/{hostname}/rollback). When force is true the "force"
// path segment is appended. It returns the raw response body.
func Rollback(c *gophercloud.ServiceClient, hostname string, force bool) (string, error) {
	return post(c, rollbackURL(c, hostname, force))
}

// Next asks whether hostname is the next host to be deployed
// (GET v1/deploy_host/next?hostname={hostname}). It returns the raw response
// body.
func Next(c *gophercloud.ServiceClient, hostname string) (string, error) {
	q := url.Values{}
	q.Set("hostname", hostname)
	return readBody(c, "GET", nextURL(c)+"?"+q.Encode(), &gophercloud.RequestOpts{
		OkCodes: []int{200},
	})
}
