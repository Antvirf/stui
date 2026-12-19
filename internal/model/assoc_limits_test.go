package model

import (
	"strings"
	"testing"

	"github.com/antvirf/stui/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testAssocMgrOutput = `Current Association Manager state

User Records

UserName=antti(1000) DefAccount=root DefWckey= AdminLevel=Administrator

Association Records

ClusterName=test-cluster Account=root UserName= Priority=0 ID=1
    SharesRaw/Norm/Level/Factor=1/0.00/1/0.00
    UsageRaw/Norm/Efctv=1235040.35/1.00/1.00
    ParentAccount= Lineage=/ DefAssoc=No
    GrpJobs=N(18) GrpJobsAccrue=N(979)
    GrpSubmitJobs=N(997) GrpWall=N(20584.00)
    GrpTRES=cpu=N(18),mem=N(28672),energy=N(0),node=N(9),billing=N(18),fs/disk=N(0),vmem=N(0),pages=N(0)
    GrpTRESMins=cpu=N(20584),mem=N(32786698),energy=N(0),node=N(20584),billing=N(20584),fs/disk=N(0),vmem=N(0),pages=N(0)
    GrpTRESRunMins=cpu=N(7130132),mem=N(11357509239),energy=N(0),node=N(7130132),billing=N(7130132),fs/disk=N(0),vmem=N(0),pages=N(0)
    MaxJobs= MaxJobsAccrue= MaxSubmitJobs= MaxWallPJ=
    MaxTRESPJ=
    MaxTRESPN=
    MaxTRESMinsPJ=
    MinPrioThresh=
    Comment=(null)
ClusterName=test-cluster Account=science UserName= Partition= Priority=0 ID=3
    SharesRaw/Norm/Level/Factor=1/0.33/3/0.00
    UsageRaw/Norm/Efctv=0.00/0.00/0.00
    ParentAccount=root(1) Lineage=/science/ DefAssoc=Yes
    GrpJobs=N(0) GrpJobsAccrue=N(0)
    GrpSubmitJobs=N(997) GrpWall=N(0.00)
    GrpTRES=cpu=N(0),mem=N(0),node=N(0)
    Comment=(null)

QOS Records

QOS=normal(1)
    UsageRaw=0.000000
    GrpJobs=N(0) GrpJobsAccrue=N(0) GrpSubmitJobs=N(0) GrpWall=N(0.00)
    GrpTRES=cpu=N(0),mem=N(0)
    MaxWallPJ=
    MinPrioThresh=
    MinTRESPJ=
    PreemptMode=OFF
    Priority=0
    Account Limits
        No Accounts
    User Limits
        No Users
QOS=high(8)
    UsageRaw=548900.605927
    GrpJobs=N(8) GrpJobsAccrue=N(252) GrpSubmitJobs=N(260) GrpWall=N(9148.34)
    GrpTRES=cpu=N(8),mem=N(8192),node=N(8),billing=N(8)
    PreemptMode=OFF
    Priority=100
    Account Limits
      chemistry
        MaxJobsPA=N(8) MaxJobsAccruePA=N(252) MaxSubmitJobsPA=N(260)
        MaxTRESPA=cpu=N(8),mem=N(8192),node=N(8),billing=N(8)
        MaxTRESRunMinsPA=cpu=N(3168947),mem=N(3245002632),node=N(3168947),billing=N(3168947)
    User Limits
      johndoe(1337)
        MaxJobsPU=N(8) MaxJobsAccruePU=N(252) MaxSubmitJobsPU=N(260)
        MaxTRESPU=cpu=N(8),mem=N(8192),node=N(8),billing=N(8)
        MaxTRESRunMinsPU=cpu=N(3168947),mem=N(3245002632),node=N(3168947),billing=N(3168947)
`

func TestParseAssocMgrOutput(t *testing.T) {
	parsed := parseAssocMgrOutput(testAssocMgrOutput)
	require.Len(t, parsed.Associations, 2)
	require.Len(t, parsed.QOS, 2)

	first := parsed.Associations[0].Fields
	assert.Equal(t, "1", first["ID"])
	assert.Equal(t, "root", first["Account"])
	assert.Equal(t, "1", first["SharesRaw"])
	assert.Equal(t, "0.00", first["SharesNorm"])
	assert.Equal(t, "1235040.35", first["UsageRaw"])
	assert.Equal(t, "18", first["GrpJobs"])
	assert.Equal(t, "997", first["GrpSubmitJobs"])
	assert.Equal(t, "/", first["Lineage"])
	assert.Equal(t, "(null)", first["Comment"])

	high := parsed.QOS[1]
	assert.Equal(t, "high", high.Name)
	assert.Equal(t, "8", high.ID)
	assert.Equal(t, "100", high.Fields["Priority"])
	require.Len(t, high.AccountLimits, 1)
	assert.Equal(t, "chemistry", high.AccountLimits[0].Name)
	assert.Equal(t, "8", high.AccountLimits[0].Fields["MaxJobsPA"])
	assert.Equal(t, "cpu=N(8),mem=N(8192),node=N(8),billing=N(8)", high.AccountLimits[0].Fields["MaxTRESPA"])
	require.Len(t, high.UserLimits, 1)
	assert.Equal(t, "johndoe(1337)", high.UserLimits[0].Name)
	assert.Equal(t, "260", high.UserLimits[0].Fields["MaxSubmitJobsPU"])
}

func TestAssociationAndQOSFieldMaps(t *testing.T) {
	parsed := parseAssocMgrOutput(testAssocMgrOutput)

	assocMap := associationFieldMap(&parsed.Associations[0])
	assert.Equal(t, "1/0.00/1/0.00", assocMap["Shares"])
	assert.Equal(t, "1235040.35/1.00/1.00", assocMap["Usage"])
	assert.Equal(t, "cpu=18,mem=28672,node=9,billing=18", assocMap["GrpTRES"])
	assert.Equal(t, "cpu=20584,mem=32786698,node=20584,billing=20584", assocMap["GrpTRESMins"])

	qosMap := qosFieldMap(&parsed.QOS[0])
	assert.Equal(t, "normal", qosMap["QOS"])
	assert.Equal(t, "1", qosMap["ID"])
	assert.Equal(t, "N/A", qosMap["GrpTRES"])
	assert.Equal(t, "N/A", qosMap["AccountLimits"])

	highMap := qosFieldMap(&parsed.QOS[1])
	assert.Equal(t, "chemistry", highMap["AccountLimits"])
	assert.Equal(t, "johndoe(1337)", highMap["UserLimits"])
	assert.Equal(t, "cpu=8,mem=8192,node=8,billing=8", highMap["GrpTRES"])
}

func TestBuildAssocLimitsTables(t *testing.T) {
	parsed := parseAssocMgrOutput(testAssocMgrOutput)
	assocTable := buildAssocLimitsTable(ASSOC_LIMITS_ASSOCIATIONS_ENTITY, parsed, config.AssocViewColumns)
	qosTable := buildAssocLimitsTable(ASSOC_LIMITS_QOS_ENTITY, parsed, config.QosViewColumns)

	require.Equal(t, 2, assocTable.Length())
	require.Equal(t, 2, qosTable.Length())
	assert.Equal(t, "1", assocTable.Rows[0][0].Display())
	assert.Equal(t, "high", qosTable.Rows[1][0].Display())
	assert.Contains(t, strings.Join(qosTable.RowsAsSingleStrings, " "), "chemistry")
}

func TestCompactTRES(t *testing.T) {
	assert.Equal(t, "cpu=18,node=9", CompactTRES("cpu=N(18),mem=N(0),node=N(9),pages=N(0)"))
	assert.Equal(t, "", CompactTRES("cpu=N(0),mem=N(0)"))
	assert.Equal(t, "", CompactTRES(""))
}
