/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package alarms

import (
	"net/url"
	"strconv"

	"github.com/gophercloud/gophercloud"
	"github.com/gophercloud/gophercloud/pagination"
)

// Filter restricts a List to alarms whose Field equals Value (for example
// Field "alarm_id", Value "100.101" or Field "entity_instance_id"). fm-rest-api
// only honors the equality operator.
type Filter struct {
	Field string
	Value string
}

// ListOptsBuilder allows extensions to add additional parameters to the
// List request.
type ListOptsBuilder interface {
	ToAlarmListQuery() (string, error)
}

// ListOpts filters and sorts the alarm collection. Marker and Limit are used
// for pagination. IncludeSuppress also returns suppressed alarms. Expand
// requests the full alarm representation.
type ListOpts struct {
	Marker          string
	Limit           int
	SortKey         string
	SortDir         string
	IncludeSuppress bool
	Expand          bool
	Filters         []Filter
}

// ToAlarmListQuery formats a ListOpts into a query string. Filters use the
// WSME q.field/q.op/q.value triplet.
func (opts ListOpts) ToAlarmListQuery() (string, error) {
	q := url.Values{}
	if opts.Marker != "" {
		q.Set("marker", opts.Marker)
	}
	if opts.Limit > 0 {
		q.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.SortKey != "" {
		q.Set("sort_key", opts.SortKey)
	}
	if opts.SortDir != "" {
		q.Set("sort_dir", opts.SortDir)
	}
	if opts.IncludeSuppress {
		q.Set("include_suppress", "true")
	}
	if opts.Expand {
		q.Set("expand", "true")
	}
	for _, f := range opts.Filters {
		q.Add("q.field", f.Field)
		q.Add("q.op", "eq")
		q.Add("q.value", f.Value)
	}
	if encoded := q.Encode(); encoded != "" {
		return "?" + encoded, nil
	}
	return "", nil
}

// List returns a Pager which allows you to iterate over a collection of
// alarms.
func List(c *gophercloud.ServiceClient, opts ListOptsBuilder) pagination.Pager {
	reqURL := rootURL(c)
	if opts != nil {
		query, err := opts.ToAlarmListQuery()
		if err != nil {
			return pagination.Pager{Err: err}
		}
		reqURL += query
	}
	return pagination.NewPager(c, reqURL, func(r pagination.PageResult) pagination.Page {
		return AlarmPage{pagination.LinkedPageBase{PageResult: r}}
	})
}

// Get retrieves a specific alarm based on its UUID.
func Get(c *gophercloud.ServiceClient, id string) (r GetResult) {
	_, r.Err = c.Get(getURL(c, id), &r.Body, nil)
	return r
}

// Summary retrieves the count of active alarms by severity
// (GET v1/alarms/summary). When includeSuppress is true, suppressed alarms are
// counted as well, matching ListOpts.IncludeSuppress.
func Summary(c *gophercloud.ServiceClient, includeSuppress bool) (r SummaryResult) {
	reqURL := summaryURL(c)
	if includeSuppress {
		reqURL += "?include_suppress=true"
	}
	_, r.Err = c.Get(reqURL, &r.Body, nil)
	return r
}

// ListAlarms is a convenience function to list and extract the entire list of
// active alarms.
func ListAlarms(c *gophercloud.ServiceClient, opts ListOptsBuilder) ([]Alarm, error) {
	pages, err := List(c, opts).AllPages()
	if err != nil {
		return nil, err
	}
	empty, err := pages.IsEmpty()
	if empty || err != nil {
		return nil, err
	}
	return ExtractAlarms(pages)
}
