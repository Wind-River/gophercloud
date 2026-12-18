/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package health

import (
	"io"

	"github.com/gophercloud/gophercloud"
)

// Get returns the plain-text general system health report (GET /v1/health).
func Get(c *gophercloud.ServiceClient) (string, error) {
	resp, err := c.Get(getURL(c), nil, &gophercloud.RequestOpts{
		OkCodes: []int{200},
	})
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
