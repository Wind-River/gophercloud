/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package testing

import (
	"testing"

	"github.com/gophercloud/gophercloud/starlingx/software/v1/deployhost"
	th "github.com/gophercloud/gophercloud/testhelper"
	"github.com/gophercloud/gophercloud/testhelper/client"
)

func TestList(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandleList(t, ListBody)

	hosts, err := deployhost.List(client.ServiceClient())
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 2, len(hosts))
	th.AssertEquals(t, "controller-0", hosts[0].Hostname)
	th.AssertEquals(t, "deploy-host-done", *hosts[0].HostState)
	th.AssertEquals(t, "starlingx-26.10.2", *hosts[0].TargetRelease)
	th.AssertEquals(t, true, *hosts[0].RebootRequired)
	if hosts[1].HostState != nil || hosts[1].TargetRelease != nil {
		t.Errorf("expected nil state/target for controller-1, got %v/%v", hosts[1].HostState, hosts[1].TargetRelease)
	}
}

func TestListEmpty(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandleList(t, `[]`)

	hosts, err := deployhost.List(client.ServiceClient())
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 0, len(hosts))
}

func TestDeploy(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandlePost(t, "/v1/deploy_host/controller-0", OkBody)

	body, err := deployhost.Deploy(client.ServiceClient(), "controller-0", false)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, OkBody, body)
}

func TestDeployForce(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandlePost(t, "/v1/deploy_host/controller-0/force", OkBody)

	body, err := deployhost.Deploy(client.ServiceClient(), "controller-0", true)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, OkBody, body)
}

func TestRollback(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandlePost(t, "/v1/deploy_host/controller-0/rollback", OkBody)

	body, err := deployhost.Rollback(client.ServiceClient(), "controller-0", false)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, OkBody, body)
}

func TestRollbackForce(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandlePost(t, "/v1/deploy_host/controller-0/rollback/force", OkBody)

	body, err := deployhost.Rollback(client.ServiceClient(), "controller-0", true)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, OkBody, body)
}

func TestNext(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandleNext(t, "controller-1", `true`)

	body, err := deployhost.Next(client.ServiceClient(), "controller-1")
	th.AssertNoErr(t, err)
	th.AssertEquals(t, `true`, body)
}
