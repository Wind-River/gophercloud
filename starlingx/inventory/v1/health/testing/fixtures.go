/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package testing

import (
	"fmt"
	"net/http"
	"testing"

	th "github.com/gophercloud/gophercloud/testhelper"
	"github.com/gophercloud/gophercloud/testhelper/client"
)

const HealthyBody = "System Health:\n" +
	"All hosts are provisioned: [OK]\n" +
	"All hosts are unlocked/enabled: [OK]\n" +
	"No alarms: [OK]\n"

const UnhealthyBody = "System Health:\n" +
	"All hosts are provisioned: [OK]\n" +
	"No alarms: [Fail]\n" +
	"[1] alarms found, [0] of which are management affecting\n"

func HandleHealthSuccessfully(t *testing.T, body string) {
	th.Mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.Header().Add("Content-Type", "text/plain")
		fmt.Fprint(w, body)
	})
}
