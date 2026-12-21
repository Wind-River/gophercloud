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

// ListBody is a sample GET /v1/deploy_host response.
const ListBody = `[
  {"hostname":"controller-0","software_release":"starlingx-26.10.0","target_release":"starlingx-26.10.2","reboot_required":true,"pre_upgrade_deploy":false,"host_state":"deploy-host-done"},
  {"hostname":"controller-1","software_release":"starlingx-26.10.0","target_release":null,"reboot_required":null,"pre_upgrade_deploy":false,"host_state":null}
]`

// OkBody is a sample successful per-host response.
const OkBody = `{"info":"Host installation request sent to controller-0.","warning":"","error":""}`

// HandleList installs a handler for GET /v1/deploy_host.
func HandleList(t *testing.T, response string) {
	th.Mux.HandleFunc("/v1/deploy_host", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.Header().Add("Content-Type", "application/json")
		fmt.Fprint(w, response)
	})
}

// HandlePost installs a handler for POST at path.
func HandlePost(t *testing.T, path, response string) {
	th.Mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "POST")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.Header().Add("Content-Type", "application/json")
		fmt.Fprint(w, response)
	})
}

// HandleNext installs a handler for GET /v1/deploy_host/next that checks the
// hostname query parameter.
func HandleNext(t *testing.T, hostname, response string) {
	th.Mux.HandleFunc("/v1/deploy_host/next", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.AssertEquals(t, hostname, r.URL.Query().Get("hostname"))

		w.Header().Add("Content-Type", "application/json")
		fmt.Fprint(w, response)
	})
}
