/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package alarms

import (
	"github.com/gophercloud/gophercloud"
	"github.com/gophercloud/gophercloud/pagination"
)

// Alarm defines the data associated to a single active alarm. The
// MgmtAffecting and DegradeAffecting fields carry the strings "True" or
// "False", as returned by the server.
type Alarm struct {
	UUID                 string `json:"uuid"`
	AlarmID              string `json:"alarm_id"`
	AlarmState           string `json:"alarm_state"`
	EntityTypeID         string `json:"entity_type_id"`
	EntityInstanceID     string `json:"entity_instance_id"`
	Timestamp            string `json:"timestamp"`
	Severity             string `json:"severity"`
	ReasonText           string `json:"reason_text"`
	AlarmType            string `json:"alarm_type"`
	ProbableCause        string `json:"probable_cause"`
	ProposedRepairAction string `json:"proposed_repair_action"`
	ServiceAffecting     bool   `json:"service_affecting"`
	Suppression          bool   `json:"suppression"`
	SuppressionStatus    string `json:"suppression_status"`
	MgmtAffecting        string `json:"mgmt_affecting"`
	DegradeAffecting     string `json:"degrade_affecting"`
}

// AlarmSummary defines the count of active alarms by severity and the resulting
// system status.
type AlarmSummary struct {
	Critical int    `json:"critical"`
	Major    int    `json:"major"`
	Minor    int    `json:"minor"`
	Warnings int    `json:"warnings"`
	Status   string `json:"status"`
}

type commonResult struct {
	gophercloud.Result
}

// Extract interprets the result as an Alarm.
func (r commonResult) Extract() (*Alarm, error) {
	var s Alarm
	err := r.ExtractInto(&s)
	return &s, err
}

// GetResult represents the result of a get operation.
type GetResult struct {
	commonResult
}

// SummaryResult represents the result of a summary operation.
type SummaryResult struct {
	gophercloud.Result
}

// Extract interprets the result as an AlarmSummary.
func (r SummaryResult) Extract() (*AlarmSummary, error) {
	var s AlarmSummary
	err := r.ExtractInto(&s)
	return &s, err
}

// AlarmPage is the page returned by a pager when traversing over a collection
// of alarms.
type AlarmPage struct {
	pagination.LinkedPageBase
}

// NextPageURL returns the "next" link of the collection, or an empty string
// when this is the last page. The server only returns it when the page is
// full (limit reached). Note that the server builds the link from the sort
// parameters only, so q filters and expand are not carried to later pages.
func (r AlarmPage) NextPageURL() (string, error) {
	var s struct {
		Next string `json:"next"`
	}
	err := r.ExtractInto(&s)
	if err != nil {
		return "", err
	}
	return s.Next, nil
}

// IsEmpty checks whether an AlarmPage struct is empty.
func (r AlarmPage) IsEmpty() (bool, error) {
	is, err := ExtractAlarms(r)
	return len(is) == 0, err
}

// ExtractAlarms accepts a Page struct, specifically an AlarmPage struct, and
// extracts the elements into a slice of Alarm structs.
func ExtractAlarms(r pagination.Page) ([]Alarm, error) {
	var s struct {
		Alarms []Alarm `json:"alarms"`
	}
	err := (r.(AlarmPage)).ExtractInto(&s)
	return s.Alarms, err
}
