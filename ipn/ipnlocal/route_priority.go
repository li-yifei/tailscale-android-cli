// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package ipnlocal

import (
	"os"
	"runtime"
	"strconv"
	"strings"
)

const (
	androidRouteRulePriorityFile = "/data/adb/shellscaled/route-rule-priority"
	defaultAndroidRouteRulePref  = 13001
	minAndroidRouteRulePref      = 10000
	maxAndroidRouteRulePref      = 31999
)

// androidRouteRulePriority returns the priority that the Shellscaled router
// will apply to its table-52 fallback rule. The router package reads the same
// file when it constructs the actual netlink rules. Keeping this value in the
// router.Config makes a WebUI change observable to userspaceEngine.Reconfig.
func androidRouteRulePriority() int {
	if runtime.GOOS != "android" {
		return 0
	}
	data, err := os.ReadFile(androidRouteRulePriorityFile)
	if err != nil {
		return defaultAndroidRouteRulePref
	}
	pref, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pref < minAndroidRouteRulePref || pref > maxAndroidRouteRulePref {
		return defaultAndroidRouteRulePref
	}
	return pref
}
