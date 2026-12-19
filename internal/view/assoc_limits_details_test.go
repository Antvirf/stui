package view

import (
	"strings"
	"testing"

	"github.com/antvirf/stui/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestFormatAssociationDetailsIncludesFullTerms(t *testing.T) {
	rec := &model.AssocMgrAssociation{
		Fields: map[string]string{
			"ID":            "7",
			"ClusterName":   "test-cluster",
			"Account":       "chemistry",
			"UserName":      "johndoe(1337)",
			"Priority":      "0",
			"SharesRaw":     "1",
			"SharesNorm":    "0.50",
			"SharesLevel":   "2",
			"SharesFactor":  "0.08",
			"UsageRaw":      "1235040.35",
			"UsageNorm":     "1.00",
			"UsageEfctv":    "1.00",
			"GrpJobs":       "18",
			"GrpJobsAccrue": "979",
			"GrpTRES":       "cpu=N(18),mem=N(28672),node=N(9),billing=N(18),pages=N(0)",
			"DefAssoc":      "Yes",
			"Lineage":       "/science/chemistry/0-johndoe/",
			"Comment":       "(null)",
		},
	}

	details := formatAssociationDetails(rec)
	assert.Contains(t, details, "Association ID (ID)")
	assert.Contains(t, details, "Shares normalized (SharesNorm)")
	assert.Contains(t, details, "Usage effective (UsageEfctv)")
	assert.Contains(t, details, "Group jobs (GrpJobs)")
	assert.Contains(t, details, "currently running jobs charged to this association")
	assert.Contains(t, details, "cpu=18,mem=28672,node=9,billing=18")
	assert.Contains(t, details, "TRES = Trackable RESources")
	assert.Contains(t, details, "N/A")
}

func TestFormatQOSDetailsIncludesNestedLimits(t *testing.T) {
	rec := &model.AssocMgrQOS{
		Name: "high",
		ID:   "8",
		Fields: map[string]string{
			"QOS":         "high",
			"ID":          "8",
			"Priority":    "100",
			"UsageRaw":    "548900.605927",
			"PreemptMode": "OFF",
			"GrpTRES":     "cpu=N(8),mem=N(8192),node=N(8),billing=N(8)",
		},
		AccountLimits: []model.AssocMgrLimitEntry{
			{
				Name: "chemistry",
				Fields: map[string]string{
					"MaxJobsPA": "8",
					"MaxTRESPA": "cpu=N(8),mem=N(8192),node=N(8),billing=N(8)",
				},
			},
		},
		UserLimits: []model.AssocMgrLimitEntry{
			{
				Name: "johndoe(1337)",
				Fields: map[string]string{
					"MaxJobsPU": "8",
					"MaxTRESPU": "cpu=N(8),mem=N(8192),node=N(8),billing=N(8)",
				},
			},
		},
	}

	details := formatQOSDetails(rec)
	assert.Contains(t, details, "ACCOUNT LIMITS")
	assert.Contains(t, details, "Account: chemistry")
	assert.Contains(t, details, "Max running jobs per account (MaxJobsPA)")
	assert.Contains(t, details, "USER LIMITS")
	assert.Contains(t, details, "User: johndoe(1337)")
	assert.Contains(t, details, "Max TRES per user (MaxTRESPU)")
	assert.Contains(t, details, "cpu=8,mem=8192,node=8,billing=8")
	assert.True(t, strings.Contains(details, "PA = per account; PU = per user."))
}
