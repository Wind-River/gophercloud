/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package testing

import (
	"strings"
	"testing"

	"github.com/gophercloud/gophercloud/starlingx/inventory/v1/health"
	th "github.com/gophercloud/gophercloud/testhelper"
	"github.com/gophercloud/gophercloud/testhelper/client"
)

func TestGetHealthy(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandleHealthSuccessfully(t, HealthyBody)

	body, err := health.Get(client.ServiceClient())
	th.AssertNoErr(t, err)
	th.AssertEquals(t, HealthyBody, body)
}

func TestGetUnhealthy(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandleHealthSuccessfully(t, UnhealthyBody)

	body, err := health.Get(client.ServiceClient())
	th.AssertNoErr(t, err)
	if !strings.Contains(body, "[Fail]") {
		t.Errorf("expected [Fail] in body, got: %q", body)
	}
}
