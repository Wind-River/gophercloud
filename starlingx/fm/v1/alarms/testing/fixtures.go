/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package testing

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/gophercloud/gophercloud/starlingx/fm/v1/alarms"
	th "github.com/gophercloud/gophercloud/testhelper"
	"github.com/gophercloud/gophercloud/testhelper/client"
)

const AlarmListBody = `{
  "alarms": [
    {
      "uuid": "6d3cf0a2-0a1f-4d63-8e6c-0b0b1a1e0001",
      "alarm_id": "100.101",
      "alarm_state": "set",
      "entity_type_id": "host",
      "entity_instance_id": "host=controller-0",
      "timestamp": "2026-11-01T10:00:00.000000",
      "severity": "major",
      "reason_text": "Platform CPU threshold exceeded",
      "alarm_type": "operational-violation",
      "probable_cause": "threshold-crossed",
      "proposed_repair_action": "Monitor and if condition persists, contact next level of support.",
      "service_affecting": false,
      "suppression": true,
      "suppression_status": "unsuppressed",
      "mgmt_affecting": "False",
      "degrade_affecting": "False"
    },
    {
      "uuid": "6d3cf0a2-0a1f-4d63-8e6c-0b0b1a1e0002",
      "alarm_id": "250.001",
      "alarm_state": "set",
      "entity_type_id": "host",
      "entity_instance_id": "host=controller-1",
      "timestamp": "2026-11-01T10:05:00.000000",
      "severity": "critical",
      "reason_text": "controller-1 Configuration is out-of-date.",
      "alarm_type": "operational-violation",
      "probable_cause": "configuration-out-of-date",
      "proposed_repair_action": "Administratively lock and unlock.",
      "service_affecting": true,
      "suppression": false,
      "suppression_status": "unsuppressed",
      "mgmt_affecting": "True",
      "degrade_affecting": "False"
    }
  ]
}`

const AlarmEmptyListBody = `{"alarms": []}`

const AlarmSingleBody = `{
  "uuid": "6d3cf0a2-0a1f-4d63-8e6c-0b0b1a1e0001",
  "alarm_id": "100.101",
  "alarm_state": "set",
  "entity_type_id": "host",
  "entity_instance_id": "host=controller-0",
  "timestamp": "2026-11-01T10:00:00.000000",
  "severity": "major",
  "reason_text": "Platform CPU threshold exceeded",
  "alarm_type": "operational-violation",
  "probable_cause": "threshold-crossed",
  "proposed_repair_action": "Monitor and if condition persists, contact next level of support.",
  "service_affecting": false,
  "suppression": true,
  "suppression_status": "unsuppressed",
  "mgmt_affecting": "False",
  "degrade_affecting": "False"
}`

const AlarmSummaryBody = `{"critical": 1, "major": 2, "minor": 3, "warnings": 4, "status": "critical"}`

var AlarmMajor = alarms.Alarm{
	UUID:                 "6d3cf0a2-0a1f-4d63-8e6c-0b0b1a1e0001",
	AlarmID:              "100.101",
	AlarmState:           "set",
	EntityTypeID:         "host",
	EntityInstanceID:     "host=controller-0",
	Timestamp:            "2026-11-01T10:00:00.000000",
	Severity:             "major",
	ReasonText:           "Platform CPU threshold exceeded",
	AlarmType:            "operational-violation",
	ProbableCause:        "threshold-crossed",
	ProposedRepairAction: "Monitor and if condition persists, contact next level of support.",
	ServiceAffecting:     false,
	Suppression:          true,
	SuppressionStatus:    "unsuppressed",
	MgmtAffecting:        "False",
	DegradeAffecting:     "False",
}

// HandleAlarmList installs a handler for GET /v1/alarms and returns a pointer
// to the query the handler last saw.
func HandleAlarmList(t *testing.T, body string) *url.Values {
	seen := &url.Values{}
	th.Mux.HandleFunc("/v1/alarms", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		*seen = r.URL.Query()

		w.Header().Add("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})
	return seen
}

func HandleAlarmGet(t *testing.T) {
	th.Mux.HandleFunc("/v1/alarms/6d3cf0a2-0a1f-4d63-8e6c-0b0b1a1e0001", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.Header().Add("Content-Type", "application/json")
		fmt.Fprint(w, AlarmSingleBody)
	})
}

// HandleAlarmListPaged serves two pages from /v1/alarms. The first page links
// to the second through a "next" URL carrying the marker; the second has none.
func HandleAlarmListPaged(t *testing.T) {
	th.Mux.HandleFunc("/v1/alarms", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.Header().Add("Content-Type", "application/json")
		if r.URL.Query().Get("marker") == "" {
			fmt.Fprintf(w, `{"alarms": [%s], "next": "%s/v1/alarms?sort_key=id&sort_dir=asc&limit=1&marker=%s"}`,
				AlarmSingleBody, th.Server.URL, AlarmMajor.UUID)
			return
		}
		fmt.Fprint(w, `{"alarms": [{"uuid": "6d3cf0a2-0a1f-4d63-8e6c-0b0b1a1e0002", "alarm_id": "250.001"}]}`)
	})
}

// HandleAlarmSummaryQuery serves /v1/alarms/summary and records the query.
func HandleAlarmSummaryQuery(t *testing.T) *url.Values {
	seen := &url.Values{}
	th.Mux.HandleFunc("/v1/alarms/summary", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		*seen = r.URL.Query()

		w.Header().Add("Content-Type", "application/json")
		fmt.Fprint(w, AlarmSummaryBody)
	})
	return seen
}

func HandleAlarmSummary(t *testing.T) {
	th.Mux.HandleFunc("/v1/alarms/summary", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.Header().Add("Content-Type", "application/json")
		fmt.Fprint(w, AlarmSummaryBody)
	})
}
