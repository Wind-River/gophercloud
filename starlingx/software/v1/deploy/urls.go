/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package deploy

import "github.com/gophercloud/gophercloud"

func precheckURL(c *gophercloud.ServiceClient) string {
	return c.ServiceURL("v1", "deploy", "precheck")
}

func listURL(c *gophercloud.ServiceClient) string {
	return c.ServiceURL("v1", "deploy")
}

func startURL(c *gophercloud.ServiceClient) string {
	return c.ServiceURL("v1", "deploy", "start")
}

func activateURL(c *gophercloud.ServiceClient) string {
	return c.ServiceURL("v1", "deploy", "activate")
}

func activateRollbackURL(c *gophercloud.ServiceClient) string {
	return c.ServiceURL("v1", "deploy", "activate_rollback")
}

func completeURL(c *gophercloud.ServiceClient) string {
	return c.ServiceURL("v1", "deploy", "complete")
}

func abortURL(c *gophercloud.ServiceClient) string {
	return c.ServiceURL("v1", "deploy", "abort")
}

func deleteURL(c *gophercloud.ServiceClient) string {
	return c.ServiceURL("v1", "deploy")
}
