/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package testing

import (
	"testing"

	"github.com/gophercloud/gophercloud/pagination"
	"github.com/gophercloud/gophercloud/starlingx/fm/v1/alarms"
	th "github.com/gophercloud/gophercloud/testhelper"
	"github.com/gophercloud/gophercloud/testhelper/client"
)

func TestListAlarms(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandleAlarmList(t, AlarmListBody)

	pages := 0
	err := alarms.List(client.ServiceClient(), alarms.ListOpts{}).EachPage(func(page pagination.Page) (bool, error) {
		pages++
		actual, err := alarms.ExtractAlarms(page)
		if err != nil {
			return false, err
		}
		if len(actual) != 2 {
			t.Fatalf("Expected 2 alarms, got %d", len(actual))
		}
		th.CheckDeepEquals(t, AlarmMajor, actual[0])
		th.AssertEquals(t, "250.001", actual[1].AlarmID)
		th.AssertEquals(t, true, actual[1].ServiceAffecting)
		th.AssertEquals(t, "True", actual[1].MgmtAffecting)
		return true, nil
	})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 1, pages)
}

func TestListAlarmsEmpty(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandleAlarmList(t, AlarmEmptyListBody)

	actual, err := alarms.ListAlarms(client.ServiceClient(), nil)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 0, len(actual))
}

func TestListAlarmsQuery(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	seen := HandleAlarmList(t, AlarmListBody)

	_, err := alarms.ListAlarms(client.ServiceClient(), alarms.ListOpts{
		Limit:           10,
		SortKey:         "severity",
		SortDir:         "desc",
		IncludeSuppress: true,
		Expand:          true,
		Filters:         []alarms.Filter{{Field: "alarm_id", Value: "100.101"}},
	})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, "10", seen.Get("limit"))
	th.AssertEquals(t, "severity", seen.Get("sort_key"))
	th.AssertEquals(t, "desc", seen.Get("sort_dir"))
	th.AssertEquals(t, "true", seen.Get("include_suppress"))
	th.AssertEquals(t, "true", seen.Get("expand"))
	th.AssertEquals(t, "alarm_id", seen.Get("q.field"))
	th.AssertEquals(t, "eq", seen.Get("q.op"))
	th.AssertEquals(t, "100.101", seen.Get("q.value"))
}

func TestGetAlarm(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandleAlarmGet(t)

	actual, err := alarms.Get(client.ServiceClient(), "6d3cf0a2-0a1f-4d63-8e6c-0b0b1a1e0001").Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, AlarmMajor, *actual)
}

func TestAlarmSummary(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandleAlarmSummary(t)

	actual, err := alarms.Summary(client.ServiceClient(), false).Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, alarms.AlarmSummary{Critical: 1, Major: 2, Minor: 3, Warnings: 4, Status: "critical"}, *actual)
}

func TestAlarmSummaryIncludeSuppress(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	seen := HandleAlarmSummaryQuery(t)

	_, err := alarms.Summary(client.ServiceClient(), true).Extract()
	th.AssertNoErr(t, err)
	th.AssertEquals(t, "true", seen.Get("include_suppress"))

	_, err = alarms.Summary(client.ServiceClient(), false).Extract()
	th.AssertNoErr(t, err)
	th.AssertEquals(t, "", seen.Get("include_suppress"))
}

func TestListAlarmsFollowsNextLink(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	HandleAlarmListPaged(t)

	actual, err := alarms.ListAlarms(client.ServiceClient(), alarms.ListOpts{Limit: 1})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 2, len(actual))
	th.AssertEquals(t, "100.101", actual[0].AlarmID)
	th.AssertEquals(t, "250.001", actual[1].AlarmID)
}
