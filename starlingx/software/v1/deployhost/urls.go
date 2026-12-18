/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package deployhost

import "github.com/gophercloud/gophercloud"

func listURL(c *gophercloud.ServiceClient) string {
	return c.ServiceURL("v1", "deploy_host")
}

func deployURL(c *gophercloud.ServiceClient, hostname string, force bool) string {
	if force {
		return c.ServiceURL("v1", "deploy_host", hostname, "force")
	}
	return c.ServiceURL("v1", "deploy_host", hostname)
}

func rollbackURL(c *gophercloud.ServiceClient, hostname string, force bool) string {
	if force {
		return c.ServiceURL("v1", "deploy_host", hostname, "rollback", "force")
	}
	return c.ServiceURL("v1", "deploy_host", hostname, "rollback")
}

func nextURL(c *gophercloud.ServiceClient) string {
	return c.ServiceURL("v1", "deploy_host", "next")
}
