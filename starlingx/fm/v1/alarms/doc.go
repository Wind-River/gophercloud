/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

// Package alarms contains functionality for the StarlingX Fault Management
// (fm-rest-api) alarm REST API.
//
//	List    — GET v1/alarms
//	Get     — GET v1/alarms/{uuid}
//	Summary — GET v1/alarms/summary
//
// The fm service is served under the "faultmanagement" service type; use
// starlingx.NewFaultManagementV1 to build the client.
package alarms
