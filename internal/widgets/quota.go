package widgets

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// QuotaWidget renders agy quota buckets (remaining %, reset countdown, and burn-rate pace alerts)
// or Claude Code rate_limits.
type QuotaWidget struct{}

func (QuotaWidget) ID() string           { return "quota" }
func (QuotaWidget) Label() string        { return "Quota & Pace" }
func (QuotaWidget) Description() string  { return "Remaining quota %, burn-rate alert & reset timer" }
func (QuotaWidget) DefaultPriority() int { return 85 }

func (QuotaWidget) Render(rc RenderContext) *Segment {
	if rc.Input == nil {
		return nil
	}

	// 1. Prefer native agy quota buckets (pick the lowest remaining bucket so critical limits surface first).
	if len(rc.Input.Quota) > 0 {
		keys := make([]string, 0, len(rc.Input.Quota))
		for k := range rc.Input.Quota {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		var bestKey string
		bestRem := 2.0
		found := false
		for _, k := range keys {
			b := rc.Input.Quota[k]
			rem, ok := bucketRemaining(b.RemainingFraction, b.UsedFraction)
			if !ok {
				continue
			}
			if !found || rem < bestRem {
				bestRem = rem
				bestKey = k
				found = true
			}
		}
		if found {
			b := rc.Input.Quota[bestKey]
			remPct := math.Round(bestRem * 100)
			label := shortBucketLabel(bestKey, b.Label)
			return buildQuotaSegment(rc, remPct, b.ResetInSeconds, label, inferWindowSeconds(bestKey, label))
		}
	}

	// 2. Fallback to Claude Code rate_limits.
	if rc.Input.RateLimits != nil {
		if rc.Input.RateLimits.FiveHour != nil && rc.Input.RateLimits.FiveHour.UsedPercentage != nil {
			remPct := math.Round(100 - *rc.Input.RateLimits.FiveHour.UsedPercentage)
			if remPct < 0 {
				remPct = 0
			}
			return buildQuotaSegment(rc, remPct, rc.Input.RateLimits.FiveHour.ResetInSeconds, "5h", 5*3600)
		}
		if rc.Input.RateLimits.SevenDay != nil && rc.Input.RateLimits.SevenDay.UsedPercentage != nil {
			remPct := math.Round(100 - *rc.Input.RateLimits.SevenDay.UsedPercentage)
			if remPct < 0 {
				remPct = 0
			}
			return buildQuotaSegment(rc, remPct, rc.Input.RateLimits.SevenDay.ResetInSeconds, "7d", 7*24*3600)
		}
	}

	return nil
}

func buildQuotaSegment(rc RenderContext, remPct float64, resetSec *int64, bucketLabel string, windowSec int64) *Segment {
	role := RoleGood
	if remPct <= 15 {
		role = RoleCrit
	} else if remPct <= 35 {
		role = RoleWarn
	}

	resetStr := ""
	paceHint := ""
	if resetSec != nil && *resetSec > 0 {
		resetStr = formatDuration(*resetSec)
		if eta, hot := computePaceETA(remPct/100.0, *resetSec, windowSec); hot {
			paceHint = fmt.Sprintf("~%s left", formatDuration(eta))
			if role == RoleGood {
				role = RoleWarn
			}
		}
	}

	full := fmt.Sprintf("%s %.0f%%", rc.Icons.Quota, remPct)
	if bucketLabel != "" {
		full = fmt.Sprintf("%s %s %.0f%%", rc.Icons.Quota, bucketLabel, remPct)
	}
	if paceHint != "" {
		full += " (" + paceHint + ")"
	}
	if resetStr != "" {
		full += " ↻" + resetStr
	}

	compact := fmt.Sprintf("%s %.0f%%", rc.Icons.Quota, remPct)
	if resetStr != "" {
		compact += "·" + resetStr
	}

	return &Segment{
		ID:       "quota",
		Full:     full,
		Compact:  compact,
		Icon:     fmt.Sprintf("%.0f%%", remPct),
		Priority: 85,
		Role:     role,
		Bold:     role == RoleCrit,
	}
}

// computePaceETA checks whether consumption is significantly ahead of the elapsed fraction of
// the quota window. If projected exhaustion happens before reset, it returns (etaSeconds, true).
func computePaceETA(remFrac float64, resetSec int64, windowSec int64) (int64, bool) {
	if windowSec <= 0 || resetSec <= 0 || resetSec >= windowSec || remFrac <= 0 {
		return 0, false
	}
	elapsedSec := float64(windowSec - resetSec)
	elapsedFrac := elapsedSec / float64(windowSec)
	usedFrac := 1.0 - remFrac
	// Wait until at least 5% of window has elapsed and user is >20% ahead of linear pace.
	if elapsedFrac < 0.05 || usedFrac <= elapsedFrac+0.20 {
		return 0, false
	}
	burnRatePerSec := usedFrac / elapsedSec
	if burnRatePerSec <= 0 {
		return 0, false
	}
	etaSec := int64(remFrac / burnRatePerSec)
	if etaSec <= 0 || etaSec >= resetSec {
		return 0, false
	}
	return etaSec, true
}

func inferWindowSeconds(key, label string) int64 {
	s := strings.ToLower(key + " " + label)
	switch {
	case strings.Contains(s, "5h"):
		return 5 * 3600
	case strings.Contains(s, "7d") || strings.Contains(s, "week"):
		return 7 * 24 * 3600
	case strings.Contains(s, "24h") || strings.Contains(s, "1d") || strings.Contains(s, "day"):
		return 24 * 3600
	default:
		return 0
	}
}

func bucketRemaining(rem, used *float64) (float64, bool) {
	if rem != nil {
		return clamp01(*rem), true
	}
	if used != nil {
		return clamp01(1.0 - *used), true
	}
	return 0, false
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func shortBucketLabel(key, label string) string {
	if label != "" {
		return label
	}
	k := strings.ToLower(key)
	switch {
	case strings.Contains(k, "5h"):
		return "5h"
	case strings.Contains(k, "7d") || strings.Contains(k, "week"):
		return "7d"
	case strings.Contains(k, "day") || strings.Contains(k, "24h"):
		return "1d"
	default:
		return ""
	}
}

func formatDuration(sec int64) string {
	if sec < 60 {
		return fmt.Sprintf("%ds", sec)
	}
	mins := sec / 60
	if mins < 60 {
		return fmt.Sprintf("%dm", mins)
	}
	hours := mins / 60
	remMins := mins % 60
	if hours >= 24 {
		days := hours / 24
		remH := hours % 24
		if remH == 0 {
			return fmt.Sprintf("%dd", days)
		}
		return fmt.Sprintf("%dd%dh", days, remH)
	}
	if remMins == 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dh%dm", hours, remMins)
}
