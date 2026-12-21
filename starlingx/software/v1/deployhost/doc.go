/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

// Package deployhost contains functionality for the StarlingX Software (USM)
// per-host deploy REST API.
//
//	List     — GET  v1/deploy_host
//	Deploy   — POST v1/deploy_host/{hostname}[/force]
//	Rollback — POST v1/deploy_host/{hostname}/rollback[/force]
//	Next     — GET  v1/deploy_host/next?hostname={hostname}
//
// Deploy and Rollback return the raw response body (JSON "info"/"error"),
// which the caller parses.
package deployhost
