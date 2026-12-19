package model

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/antvirf/stui/internal/logger"
)

// parseScontrolOutput parses scontrol's one-line key=value output into rows
// aligned to plan.rawKeys, extracting only fields referenced by the plan.
func parseScontrolOutput(output string, plan *parsePlan) (entries [][]string) {
	entries = make([][]string, 0, strings.Count(output, "\n")+1)
	for lineStart := 0; lineStart < len(output); {
		lineEnd := strings.IndexByte(output[lineStart:], '\n')
		if lineEnd == -1 {
			lineEnd = len(output)
		} else {
			lineEnd += lineStart
		}
		line := strings.TrimSpace(output[lineStart:lineEnd])
		lineStart = lineEnd + 1
		if line == "" {
			continue
		}

		row := make([]string, len(plan.rawKeys))
		hasAnyPair := false
		for i := 0; i < len(line); {
			for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
				i++
			}
			if i >= len(line) {
				break
			}
			tokStart := i
			for i < len(line) && line[i] != ' ' && line[i] != '\t' {
				i++
			}
			eq := strings.IndexByte(line[tokStart:i], '=')
			if eq <= 0 {
				continue
			}
			hasAnyPair = true

			key := line[tokStart : tokStart+eq]
			valStart := tokStart + eq + 1
			valEnd := i
			isReasonRest := false
			if key == "Reason" {
				// Reason is free text and may contain arbitrary whitespace.
				// It is not necessarily the last field: optional fields such as
				// Comment, Extra and ReservationName can follow it on the same line.
				// Scan forward for the next key=value field to find where the
				// reason ends.
				isReasonRest = true
				valEnd = len(line)
				for j := i; j < len(line); {
					for j < len(line) && (line[j] == ' ' || line[j] == '\t') {
						j++
					}
					if j >= len(line) {
						break
					}
					nextStart := j
					for j < len(line) && line[j] != ' ' && line[j] != '\t' {
						j++
					}
					nextEq := strings.IndexByte(line[nextStart:j], '=')
					if nextEq > 0 && isScontrolFieldKey(line[nextStart:nextStart+nextEq]) {
						valEnd = nextStart
						i = nextStart
						break
					}
				}
				if valEnd == len(line) {
					i = len(line)
				}
			}
			if slot, ok := plan.keyIndexes[key]; ok {
				value := line[valStart:valEnd]
				if isReasonRest {
					value = strings.Join(strings.Fields(value), " ")
				}
				row[slot] = value
			}
		}
		// Only add entries that contain at least 1 key=value pair
		if hasAnyPair {
			entries = append(entries, row)
		}
	}
	return entries
}

// isScontrolFieldKey reports whether s looks like a field key emitted by
// scontrol (e.g. "ReservationName", "TLSCertTokenSet", "MCS_label").
func isScontrolFieldKey(s string) bool {
	if s == "" || s[0] < 'A' || s[0] > 'Z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !((c >= 'A' && c <= 'Z') ||
			(c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			c == '_') {
			return false
		}
	}
	return true
}

// parseScontrolJobsOutput parses the scontrol show job output into rows
// aligned to plan.rawKeys, extracting only fields referenced by the plan.
func parseScontrolJobsOutput(output string, plan *parsePlan) (jobs [][]string) {
	jobs = make([][]string, 0, strings.Count(output, "\n\n")+1)
	for blockStart := 0; blockStart < len(output); {
		relEnd := strings.Index(output[blockStart:], "\n\n")
		var block string
		if relEnd == -1 {
			block = output[blockStart:]
			blockStart = len(output)
		} else {
			block = output[blockStart : blockStart+relEnd]
			blockStart += relEnd + 2
		}
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}

		row := make([]string, len(plan.rawKeys))
		hasAnyPair := false
		for lineStart := 0; lineStart < len(block); {
			lineEnd := strings.IndexByte(block[lineStart:], '\n')
			if lineEnd == -1 {
				lineEnd = len(block)
			} else {
				lineEnd += lineStart
			}
			line := strings.TrimSpace(block[lineStart:lineEnd])
			lineStart = lineEnd + 1
			if line == "" {
				continue
			}

			// Which type of line is this - check for special cases
			isSingleFieldLine := false
			for _, prefix := range SCONTROL_JOB_SINGLE_LINE_COLUMNS {
				if strings.HasPrefix(line, prefix) {
					isSingleFieldLine = true
					break
				}
			}

			// Special case handling: First line of a job with ID, Array info, and Job name
			// This needs special handling as JobName may have spaces, for example:
			// JobId=11111 ArrayJobId=888888 ArrayTaskId=1 JobName=Name with spaces in it
			if strings.Contains(line, "JobId=") && strings.Contains(line, "JobName=") {
				jobNameIndex := strings.Index(line, " JobName=")
				if jobNameIndex >= 0 {
					hasAnyPair = true
					if slot, ok := plan.keyIndexes["JobName"]; ok {
						row[slot] = line[jobNameIndex+9:]
					}
					line = line[:jobNameIndex]
				}
			}

			// Special case handling: Fields on a single line
			if isSingleFieldLine {
				if idx := strings.IndexByte(line, '='); idx > 0 {
					hasAnyPair = true
					key := line[:idx]
					if slot, ok := plan.keyIndexes[key]; ok {
						row[slot] = strings.TrimSpace(line[idx+1:])
					}
					continue
				}
			}

			// Otherwise, deal with as normal: parse key=value pairs
			for i := 0; i < len(line); {
				for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
					i++
				}
				if i >= len(line) {
					break
				}
				tokStart := i
				for i < len(line) && line[i] != ' ' && line[i] != '\t' {
					i++
				}
				eq := strings.IndexByte(line[tokStart:i], '=')
				if eq <= 0 {
					continue
				}
				hasAnyPair = true
				key := line[tokStart : tokStart+eq]
				if slot, ok := plan.keyIndexes[key]; ok {
					row[slot] = line[tokStart+eq+1 : i]
				}
			}
		}
		// Only add entries that contain at least 1 key=value pair
		if hasAnyPair {
			jobs = append(jobs, row)
		}
	}

	return jobs
}

// parseSacctOutput parses delimited sacct/sacctmgr output into rows aligned to
// plan.rawKeys, extracting only fields referenced by the plan.
func parseSacctOutput(output string, delimiter string, plan *parsePlan) (entries [][]string) {
	headerEnd := strings.IndexByte(output, '\n')
	if headerEnd == -1 {
		return nil // No rows, only a header or empty output
	}

	// Parse the header once and map each output column to a plan slot.
	header := strings.Split(output[:headerEnd], delimiter)
	fieldSlots := make([]int, len(header))
	for i, key := range header {
		fieldSlots[i] = -1
		if slot, ok := plan.keyIndexes[key]; ok {
			fieldSlots[i] = slot
		}
	}

	entries = make([][]string, 0, strings.Count(output, "\n"))
	for lineStart := headerEnd + 1; lineStart < len(output); {
		lineEnd := strings.IndexByte(output[lineStart:], '\n')
		if lineEnd == -1 {
			lineEnd = len(output)
		} else {
			lineEnd += lineStart
		}
		line := strings.TrimSpace(output[lineStart:lineEnd])
		lineStart = lineEnd + 1
		if line == "" {
			continue
		}

		row := make([]string, len(plan.rawKeys))
		fieldIdx := 0
		fieldStart := 0
		for {
			relNext := strings.Index(line[fieldStart:], delimiter)
			var field string
			next := -1
			if relNext == -1 {
				field = line[fieldStart:]
			} else {
				next = fieldStart + relNext
				field = line[fieldStart:next]
			}
			if fieldIdx < len(fieldSlots) {
				if slot := fieldSlots[fieldIdx]; slot >= 0 {
					row[slot] = field
				}
			}
			fieldIdx++
			if next == -1 {
				break
			}
			fieldStart = next + len(delimiter)
		}

		if fieldIdx != len(header) {
			continue // Skip rows that don't match the header length
		}
		entries = append(entries, row)
	}

	return entries
}

// parseSacctMgrRunawayJobsOutput parses the sacctmgr runaway jobs format into
// rows aligned to plan.rawKeys.
func parseSacctMgrRunawayJobsOutput(output string, plan *parsePlan) (entries [][]string) {
	if os.Getenv("STUI_TESTING") != "" {
		logger.Debugf("STUI_TESTING env var set, using hardcoded runaway jobs data...")
		rawOut, _ := os.ReadFile("./internal/model/testdata/runaway_jobs.txt")
		output = string(rawOut)
	}

	var headers []string
	var fieldSlots []int
	for lineStart := 0; lineStart < len(output); {
		lineEnd := strings.IndexByte(output[lineStart:], '\n')
		if lineEnd == -1 {
			lineEnd = len(output)
		} else {
			lineEnd += lineStart
		}
		line := strings.TrimSpace(output[lineStart:lineEnd])
		lineStart = lineEnd + 1

		// Ignore the note starting line and all empty lines
		if strings.HasPrefix(line, "NOTE:") || line == "" {
			continue
		}

		// If headers length is zero, we haven't set it yet, so let's do so now
		if len(headers) == 0 {
			headers = strings.Split(line, "|")
			fieldSlots = make([]int, len(headers))
			for i, key := range headers {
				fieldSlots[i] = -1
				if slot, ok := plan.keyIndexes[key]; ok {
					fieldSlots[i] = slot
				}
			}
			continue // Don't process further on this particular run, no data to add
		}

		// Once we reach the start of the dialog lines, stop parsing.
		if strings.HasPrefix(line, "Would you like to fix") {
			break
		}

		row := make([]string, len(plan.rawKeys))
		fieldIdx := 0
		fieldStart := 0
		for {
			relNext := strings.IndexByte(line[fieldStart:], '|')
			var field string
			next := -1
			if relNext == -1 {
				field = line[fieldStart:]
			} else {
				next = fieldStart + relNext
				field = line[fieldStart:next]
			}
			if fieldIdx < len(fieldSlots) {
				if slot := fieldSlots[fieldIdx]; slot >= 0 {
					row[slot] = field
				}
			}
			fieldIdx++
			if next == -1 {
				break
			}
			fieldStart = next + 1
		}

		if fieldIdx != len(headers) {
			continue // Skip rows that don't match the header length
		}
		entries = append(entries, row)
	}
	return entries
}

// ExpandNodeList expands a Slurm compressed node list notation into individual node names.
// Examples:
//   - "linux1" → "linux1"
//   - "linux[1,5,7]" → "linux1,linux5,linux7"
//   - "linux[1-5]" → "linux1,linux2,linux3,linux4,linux5"
//   - "linux[1,5,7,11-15]" → "linux1,linux5,linux7,linux11,linux12,linux13,linux14,linux15"
//   - "node[01-03]" → "node01,node02,node03" (preserves zero-padding)
//   - "node[1-3],gpu[1-2]" → "node1,node2,node3,gpu1,gpu2" (multiple groups)
func ExpandNodeList(nodeList string) string {
	nodeList = strings.TrimSpace(nodeList)
	if nodeList == "" || nodeList == "N/A" || nodeList == "(null)" {
		return nodeList
	}

	// Handle multiple comma-separated node groups (e.g., "node[1-3],gpu[1-2]")
	// We need to be careful: commas inside brackets are part of the range spec
	var results []string
	for _, group := range splitNodeGroups(nodeList) {
		results = append(results, expandSingleNodeGroup(group)...)
	}

	return strings.Join(results, ",")
}

// splitNodeGroups splits a node list into individual groups, respecting brackets.
// e.g., "node[1,3],gpu[1-2]" → ["node[1,3]", "gpu[1-2]"]
func splitNodeGroups(nodeList string) []string {
	var groups []string
	depth := 0
	start := 0

	for i, ch := range nodeList {
		switch ch {
		case '[':
			depth++
		case ']':
			depth--
		case ',':
			if depth == 0 {
				groups = append(groups, nodeList[start:i])
				start = i + 1
			}
		}
	}
	// Add the last group
	groups = append(groups, nodeList[start:])
	return groups
}

// expandSingleNodeGroup expands a single node group like "linux[1,5,7,11-15]"
func expandSingleNodeGroup(group string) []string {
	group = strings.TrimSpace(group)
	if group == "" {
		return nil
	}

	// Find bracket positions
	bracketStart := strings.Index(group, "[")
	bracketEnd := strings.LastIndex(group, "]")

	// No brackets - it's a simple node name
	if bracketStart == -1 || bracketEnd == -1 || bracketEnd <= bracketStart {
		return []string{group}
	}

	prefix := group[:bracketStart]
	suffix := ""
	if bracketEnd < len(group)-1 {
		suffix = group[bracketEnd+1:]
	}
	rangeSpec := group[bracketStart+1 : bracketEnd]

	// Parse the range specification (comma-separated items, each may be a range)
	var nodes []string
	for _, part := range strings.Split(rangeSpec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		if strings.Contains(part, "-") {
			// Range like "11-15" or "01-05"
			rangeParts := strings.SplitN(part, "-", 2)
			if len(rangeParts) != 2 {
				nodes = append(nodes, prefix+part+suffix)
				continue
			}

			startStr := rangeParts[0]
			endStr := rangeParts[1]

			startNum, err1 := strconv.Atoi(startStr)
			endNum, err2 := strconv.Atoi(endStr)
			if err1 != nil || err2 != nil {
				nodes = append(nodes, prefix+part+suffix)
				continue
			}

			// Determine padding width from the original string
			padWidth := len(startStr)

			for n := startNum; n <= endNum; n++ {
				nodes = append(nodes, prefix+fmt.Sprintf("%0*d", padWidth, n)+suffix)
			}
		} else {
			// Single number like "5" or "05"
			nodes = append(nodes, prefix+part+suffix)
		}
	}

	return nodes
}
