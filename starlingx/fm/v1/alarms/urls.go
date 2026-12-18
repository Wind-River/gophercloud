/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package alarms

import "github.com/gophercloud/gophercloud"

func rootURL(c *gophercloud.ServiceClient) string {
	return c.ServiceURL("v1", "alarms")
}

func getURL(c *gophercloud.ServiceClient, id string) string {
	return c.ServiceURL("v1", "alarms", id)
}

func summaryURL(c *gophercloud.ServiceClient) string {
	return c.ServiceURL("v1", "alarms", "summary")
}
