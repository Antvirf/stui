package model

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/antvirf/stui/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testPlan(keys ...string) *parsePlan {
	columns := make([]config.ColumnConfig, len(keys))
	for i, key := range keys {
		columns[i] = config.ColumnConfig{RawName: key, DisplayName: key}
	}
	return newParsePlan(&columns)
}

func rowValue(t *testing.T, plan *parsePlan, row []string, key string) string {
	t.Helper()
	idx, ok := plan.keyIndexes[key]
	require.True(t, ok, "key %q not in plan", key)
	return row[idx]
}

func TestParseScontrolOutput_Nodes(t *testing.T) {
	data := readTestData(t, "nodes.txt")
	plan := testPlan("NodeName", "State", "CPUTot", "Partitions")
	entries := parseScontrolOutput(data, plan)

	require.NotEmpty(t, entries, "should parse node entries")

	node := entries[0]
	assert.Len(t, entries, 8888, "unexpected node count")
	assert.Len(t, node, 4, "unexpected field count")

	assert.Equal(t, "linux0001", rowValue(t, plan, node, "NodeName"))
	assert.Equal(t, "ALLOCATED", rowValue(t, plan, node, "State"))
	assert.Equal(t, "64", rowValue(t, plan, node, "CPUTot"))

	node = entries[501]
	assert.Contains(t, rowValue(t, plan, node, "Partitions"), "mathematics")
}

func TestParseScontrolOutput_ReasonWithSpaces(t *testing.T) {
	plan := testPlan("NodeName", "Reason")
	entries := parseScontrolOutput("NodeName=n1 Reason=Not responding   to ping\n", plan)
	require.Len(t, entries, 1)
	assert.Equal(t, "n1", rowValue(t, plan, entries[0], "NodeName"))
	assert.Equal(t, "Not responding to ping", rowValue(t, plan, entries[0], "Reason"))
}

func TestParseScontrolOutput_ReasonFollowedByReservation(t *testing.T) {
	plan := testPlan("NodeName", "Reason", "ReservationName")
	input := "NodeName=n1 Reason=Not responding   to ping [user@2025-01-01T00:00:00] ReservationName=resv1\n"
	entries := parseScontrolOutput(input, plan)
	require.Len(t, entries, 1)
	assert.Equal(t, "n1", rowValue(t, plan, entries[0], "NodeName"))
	assert.Equal(t, "Not responding to ping [user@2025-01-01T00:00:00]", rowValue(t, plan, entries[0], "Reason"))
	assert.Equal(t, "resv1", rowValue(t, plan, entries[0], "ReservationName"))
}

func TestParseScontrolOutput_Jobs(t *testing.T) {
	data := readTestData(t, "jobs.txt")
	plan := testPlan("JobId", "JobName", "JobState", "Partition")
	entries := parseScontrolOutput(data, plan)

	require.NotEmpty(t, entries, "should parse job entries")

	job := entries[0]
	assert.Len(t, entries, 630)
	assert.Len(t, job, 4, "unexpected field count")

	assert.Equal(t, "6833", rowValue(t, plan, job, "JobId"), "JobId should match")
	assert.Equal(t, "RUNNING", rowValue(t, plan, job, "JobState"), "JobState should match")
	assert.Equal(t, "general", rowValue(t, plan, job, "Partition"), "Partition should match")
}

func TestParseScontrolOutput_Partitions(t *testing.T) {
	data := readTestData(t, "partitions.txt")
	plan := testPlan("PartitionName")
	entries := parseScontrolOutput(data, plan)
	require.NotEmpty(t, entries, "should parse partition entries")

	assert.Len(t, entries, 7)
	assert.Equal(t, "general", rowValue(t, plan, entries[0], "PartitionName"), "first partition should match")
	assert.Equal(t, "chemistry", rowValue(t, plan, entries[1], "PartitionName"), "second partition should match")
}

func TestParseScontrolOutput_EmptyInput(t *testing.T) {
	entries := parseScontrolOutput("", testPlan("Key"))
	assert.Empty(t, entries, "empty input should return empty entries")
}

func TestParseScontrolOutput_InvalidLines(t *testing.T) {
	input := "Header line\nInvalid line\nKey=Value\n"
	plan := testPlan("Key")
	entries := parseScontrolOutput(input, plan)

	require.Len(t, entries, 1, "should only parse valid key=value lines")
	assert.Equal(t, "Value", rowValue(t, plan, entries[0], "Key"))
}

// TestParseSacctOutput_WithSacctDelimiter_AIGenerated verifies parseSacctOutput correctly handles
// the triple-pipe delimiter used by sacct commands.
// AI-generated test for delimiter parsing functionality.
func TestParseSacctOutput_WithSacctDelimiter_AIGenerated(t *testing.T) {
	input := "JobID|||User|||State|||Partition\n123|||john|||RUNNING|||general\n456|||jane|||COMPLETED|||compute"
	plan := testPlan("JobID", "User", "State", "Partition")
	entries := parseSacctOutput(input, SACCT_DELIMITER, plan)

	require.Len(t, entries, 2, "should parse 2 entries")

	assert.Equal(t, "123", rowValue(t, plan, entries[0], "JobID"))
	assert.Equal(t, "john", rowValue(t, plan, entries[0], "User"))
	assert.Equal(t, "RUNNING", rowValue(t, plan, entries[0], "State"))
	assert.Equal(t, "general", rowValue(t, plan, entries[0], "Partition"))

	assert.Equal(t, "456", rowValue(t, plan, entries[1], "JobID"))
	assert.Equal(t, "jane", rowValue(t, plan, entries[1], "User"))
	assert.Equal(t, "COMPLETED", rowValue(t, plan, entries[1], "State"))
	assert.Equal(t, "compute", rowValue(t, plan, entries[1], "Partition"))
}

// TestParseSacctOutput_WithSacctmgrDelimiter_AIGenerated verifies parseSacctOutput correctly handles
// the single-pipe delimiter used by sacctmgr commands.
// AI-generated test for delimiter parsing functionality.
func TestParseSacctOutput_WithSacctmgrDelimiter_AIGenerated(t *testing.T) {
	input := "Account|Descr|Org\nroot|default root account|root\nstudent|student|local student\ntest|testumgebung|local staff"
	plan := testPlan("Account", "Descr", "Org")
	entries := parseSacctOutput(input, SACCTMGR_DELIMITER, plan)

	require.Len(t, entries, 3, "should parse 3 entries")

	assert.Equal(t, "root", rowValue(t, plan, entries[0], "Account"))
	assert.Equal(t, "default root account", rowValue(t, plan, entries[0], "Descr"))
	assert.Equal(t, "root", rowValue(t, plan, entries[0], "Org"))

	assert.Equal(t, "student", rowValue(t, plan, entries[1], "Account"))
	assert.Equal(t, "student", rowValue(t, plan, entries[1], "Descr"))
	assert.Equal(t, "local student", rowValue(t, plan, entries[1], "Org"))

	assert.Equal(t, "test", rowValue(t, plan, entries[2], "Account"))
	assert.Equal(t, "testumgebung", rowValue(t, plan, entries[2], "Descr"))
	assert.Equal(t, "local staff", rowValue(t, plan, entries[2], "Org"))
}

// TestParseSacctOutput_EmptyInput_AIGenerated verifies parseSacctOutput handles empty input correctly.
// AI-generated test for edge case handling.
func TestParseSacctOutput_EmptyInput_AIGenerated(t *testing.T) {
	entries := parseSacctOutput("", SACCT_DELIMITER, testPlan("Col"))
	assert.Empty(t, entries, "empty input should return empty entries")
}

// TestParseSacctOutput_OnlyHeader_AIGenerated verifies parseSacctOutput handles header-only input correctly.
// AI-generated test for edge case handling.
func TestParseSacctOutput_OnlyHeader_AIGenerated(t *testing.T) {
	entries := parseSacctOutput("Header1|||Header2|||Header3", SACCT_DELIMITER, testPlan("Header1", "Header2", "Header3"))
	assert.Empty(t, entries, "only header should return empty entries")
}

// TestParseSacctOutput_MismatchedFieldCount_AIGenerated verifies parseSacctOutput correctly skips
// rows with mismatched field counts.
// AI-generated test for error handling.
func TestParseSacctOutput_MismatchedFieldCount_AIGenerated(t *testing.T) {
	input := "Col1|Col2|Col3\nvalue1|value2|value3\nvalue4|value5"
	plan := testPlan("Col1", "Col2", "Col3")
	entries := parseSacctOutput(input, SACCTMGR_DELIMITER, plan)

	require.Len(t, entries, 1, "should skip rows with mismatched field count")
	assert.Equal(t, "value1", rowValue(t, plan, entries[0], "Col1"))
	assert.Equal(t, "value2", rowValue(t, plan, entries[0], "Col2"))
	assert.Equal(t, "value3", rowValue(t, plan, entries[0], "Col3"))
}

func TestParseScontrolJobsOutput_Multiline(t *testing.T) {
	input := "JobId=111 ArrayJobId=222 ArrayTaskId=1 JobName=Name with spaces\n   RunTime=00:00:30 TimeLimit=UNLIMITED\n   Comment=this is a multi word comment\n   WorkDir=/tmp/foo\n\nJobId=112 JobName=other\n   Comment=simple\n"
	plan := testPlan("JobId", "JobName", "RunTime", "Comment", "WorkDir")
	jobs := parseScontrolJobsOutput(input, plan)

	require.Len(t, jobs, 2)
	assert.Equal(t, "111", rowValue(t, plan, jobs[0], "JobId"))
	assert.Equal(t, "Name with spaces", rowValue(t, plan, jobs[0], "JobName"))
	assert.Equal(t, "00:00:30", rowValue(t, plan, jobs[0], "RunTime"))
	assert.Equal(t, "this is a multi word comment", rowValue(t, plan, jobs[0], "Comment"))
	assert.Equal(t, "/tmp/foo", rowValue(t, plan, jobs[0], "WorkDir"))
	assert.Equal(t, "112", rowValue(t, plan, jobs[1], "JobId"))
	assert.Equal(t, "other", rowValue(t, plan, jobs[1], "JobName"))
	assert.Equal(t, "simple", rowValue(t, plan, jobs[1], "Comment"))
}

func TestBuildTableDataFromRawRows_ComputedAndDividedColumns(t *testing.T) {
	columns := []config.ColumnConfig{
		{RawName: "CPUTot", DisplayName: "CPUTot"},
		{RawName: "CPUAlloc//CPUTot", DisplayName: "CPUAlloc/CPUTot", DividedByColumn: true},
		{RawName: "CPUAlloc//CPUTot", DisplayName: "CPUAlloc / CPUTot", DividedByColumn: true, ComputedColumn: true, ComputationType: "ratio"},
	}
	plan := newParsePlan(&columns)
	rawRows := parseScontrolOutput("CPUTot=20 CPUAlloc=10\n", plan)
	td := buildTableDataFromRawRows(rawRows, plan, &columns, false)

	require.Len(t, td.Rows, 1)
	assert.Equal(t, "20", td.Rows[0][0].Display())
	assert.Equal(t, "10 / 20", td.Rows[0][1].Display())
	assert.Equal(t, "10 / 20 (50%)", td.Rows[0][2].Display())
}

// readTestData helper reads test data from testdata directory
func readTestData(t *testing.T, filename string) string {
	data, err := os.ReadFile(filepath.Join("testdata", filename))
	require.NoError(t, err, "failed to read test data file")
	return string(data)
}

func TestExpandNodeList(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple node name",
			input:    "linux1",
			expected: "linux1",
		},
		{
			name:     "single bracket list",
			input:    "linux[1,5,7]",
			expected: "linux1,linux5,linux7",
		},
		{
			name:     "range expansion",
			input:    "linux[1-5]",
			expected: "linux1,linux2,linux3,linux4,linux5",
		},
		{
			name:     "mixed single and range",
			input:    "linux[1,5,7,11-15]",
			expected: "linux1,linux5,linux7,linux11,linux12,linux13,linux14,linux15",
		},
		{
			name:     "zero-padded range",
			input:    "node[01-03]",
			expected: "node01,node02,node03",
		},
		{
			name:     "multiple node groups",
			input:    "node[1-3],gpu[1-2]",
			expected: "node1,node2,node3,gpu1,gpu2",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "N/A value",
			input:    "N/A",
			expected: "N/A",
		},
		{
			name:     "null value",
			input:    "(null)",
			expected: "(null)",
		},
		{
			name:     "single node no brackets",
			input:    "compute-node-001",
			expected: "compute-node-001",
		},
		{
			name:     "multiple simple nodes comma separated",
			input:    "node1,node2,node3",
			expected: "node1,node2,node3",
		},
		{
			name:     "zero-padded mixed",
			input:    "gpu[001,005,010-012]",
			expected: "gpu001,gpu005,gpu010,gpu011,gpu012",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExpandNodeList(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConvertRowsToRowsAsSingleStrings_WithNodeListExpansion(t *testing.T) {
	headers := []config.ColumnConfig{
		{RawName: "JobId", DisplayName: "JobId"},
		{RawName: "NodeList", DisplayName: "NodeList"},
	}

	rows := [][]CellValue{
		{NewStringValue("12345"), NewStringValue("linux[1,5,7,11-15]")},
		{NewStringValue("12346"), NewStringValue("gpu001")},
	}

	result := convertRowsToRowsAsSingleStrings(rows, &headers)

	assert.Equal(t, 2, len(result))
	// First row should have expanded nodes appended for searchability
	assert.Contains(t, result[0], "linux[1,5,7,11-15]")
	assert.Contains(t, result[0], "linux1,linux5,linux7,linux11,linux12,linux13,linux14,linux15")
	// Second row has no brackets, so no expansion appended
	assert.Equal(t, "12346gpu001", result[1])
}
