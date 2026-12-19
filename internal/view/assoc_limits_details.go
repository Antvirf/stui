package view

import (
	"fmt"
	"sort"
	"strings"

	"github.com/antvirf/stui/internal/config"
	"github.com/antvirf/stui/internal/model"
)

func (a *App) ShowAssocLimitsDetails(key string) {
	if config.AssocLimitsCurrentEntity == model.ASSOC_LIMITS_QOS_ENTITY {
		rec, ok := a.AssocLimitsProvider.GetQOS(key)
		if !ok {
			a.ShowModalPopupString("QOS details [scontrol show assoc_mgr]", fmt.Sprintf("Record not found: %s", key))
			return
		}
		a.ShowModalPopupString(
			fmt.Sprintf("QOS details [scontrol show assoc_mgr]: %s", key),
			formatQOSDetails(rec),
		)
		return
	}

	rec, ok := a.AssocLimitsProvider.GetAssociation(key)
	if !ok {
		a.ShowModalPopupString("Association details [scontrol show assoc_mgr]", fmt.Sprintf("Record not found: %s", key))
		return
	}
	a.ShowModalPopupString(
		fmt.Sprintf("Association details [scontrol show assoc_mgr]: %s", key),
		formatAssociationDetails(rec),
	)
}

func assocDetailValue(fields map[string]string, key string) string {
	value := strings.TrimSpace(fields[key])
	if value == "" || value == "(null)" {
		return "N/A"
	}
	return value
}

func assocDetailTRES(fields map[string]string, key string) string {
	if compact := model.CompactTRES(fields[key]); compact != "" {
		return compact
	}
	return "N/A"
}

func addDetailLine(sb *strings.Builder, label, value, description string) {
	line := fmt.Sprintf("  %-46s %s", label+":", value)
	if description != "" {
		line += fmt.Sprintf("  (%s)", description)
	}
	fmt.Fprintln(sb, line)
}

func formatAssociationDetails(rec *model.AssocMgrAssociation) string {
	f := rec.Fields
	var sb strings.Builder

	sb.WriteString("Association record from `scontrol show assoc_mgr`\n\n")

	sb.WriteString("IDENTITY\n")
	addDetailLine(&sb, "Association ID (ID)", assocDetailValue(f, "ID"), "")
	addDetailLine(&sb, "Cluster (ClusterName)", assocDetailValue(f, "ClusterName"), "")
	addDetailLine(&sb, "Account (Account)", assocDetailValue(f, "Account"), "")
	addDetailLine(&sb, "User (UserName)", assocDetailValue(f, "UserName"), "")
	addDetailLine(&sb, "Partition (Partition)", assocDetailValue(f, "Partition"), "empty means all partitions")
	addDetailLine(&sb, "Priority (Priority)", assocDetailValue(f, "Priority"), "association priority")
	addDetailLine(&sb, "Default association (DefAssoc)", assocDetailValue(f, "DefAssoc"), "default association for this user")
	addDetailLine(&sb, "Parent account (ParentAccount)", assocDetailValue(f, "ParentAccount"), "")
	addDetailLine(&sb, "Lineage (Lineage)", assocDetailValue(f, "Lineage"), "path in the account hierarchy")

	sb.WriteString("\nFAIR-SHARE / USAGE WEIGHTING\n")
	addDetailLine(&sb, "Shares raw (SharesRaw)", assocDetailValue(f, "SharesRaw"), "configured raw shares")
	addDetailLine(&sb, "Shares normalized (SharesNorm)", assocDetailValue(f, "SharesNorm"), "normalized share")
	addDetailLine(&sb, "Shares level (SharesLevel)", assocDetailValue(f, "SharesLevel"), "depth in the account hierarchy")
	addDetailLine(&sb, "Shares factor (SharesFactor)", assocDetailValue(f, "SharesFactor"), "effective share factor")
	addDetailLine(&sb, "Usage raw (UsageRaw)", assocDetailValue(f, "UsageRaw"), "raw usage used for fair-share calculation")
	addDetailLine(&sb, "Usage normalized (UsageNorm)", assocDetailValue(f, "UsageNorm"), "normalized usage")
	addDetailLine(&sb, "Usage effective (UsageEfctv)", assocDetailValue(f, "UsageEfctv"), "effective usage after weighting")

	sb.WriteString("\nLIVE USAGE COUNTERS (GROUP / ASSOCIATION LEVEL)\n")
	addDetailLine(&sb, "Group jobs (GrpJobs)", assocDetailValue(f, "GrpJobs"), "currently running jobs charged to this association")
	addDetailLine(&sb, "Group jobs accruing (GrpJobsAccrue)", assocDetailValue(f, "GrpJobsAccrue"), "pending/accruing jobs")
	addDetailLine(&sb, "Group jobs submitted (GrpSubmitJobs)", assocDetailValue(f, "GrpSubmitJobs"), "all currently submitted jobs")
	addDetailLine(&sb, "Group wall time (GrpWall)", assocDetailValue(f, "GrpWall"), "wall-clock minutes consumed")
	addDetailLine(&sb, "Group TRES usage (GrpTRES)", assocDetailTRES(f, "GrpTRES"), "current trackable resource usage")
	addDetailLine(&sb, "Group TRES minutes (GrpTRESMins)", assocDetailTRES(f, "GrpTRESMins"), "cumulative TRES-minutes consumed")
	addDetailLine(&sb, "Group TRES run-minutes (GrpTRESRunMins)", assocDetailTRES(f, "GrpTRESRunMins"), "TRES-minutes consumed by running jobs")

	sb.WriteString("\nLIMITS\n")
	addDetailLine(&sb, "Max running jobs (MaxJobs)", assocDetailValue(f, "MaxJobs"), "")
	addDetailLine(&sb, "Max accruing jobs (MaxJobsAccrue)", assocDetailValue(f, "MaxJobsAccrue"), "")
	addDetailLine(&sb, "Max submitted jobs (MaxSubmitJobs)", assocDetailValue(f, "MaxSubmitJobs"), "")
	addDetailLine(&sb, "Max wall time per job (MaxWallPJ)", assocDetailValue(f, "MaxWallPJ"), "")
	addDetailLine(&sb, "Max TRES per job (MaxTRESPJ)", assocDetailTRES(f, "MaxTRESPJ"), "")
	addDetailLine(&sb, "Max TRES per node (MaxTRESPN)", assocDetailTRES(f, "MaxTRESPN"), "")
	addDetailLine(&sb, "Max TRES-minutes per job (MaxTRESMinsPJ)", assocDetailTRES(f, "MaxTRESMinsPJ"), "")
	addDetailLine(&sb, "Minimum priority threshold (MinPrioThresh)", assocDetailValue(f, "MinPrioThresh"), "")
	addDetailLine(&sb, "Comment (Comment)", assocDetailValue(f, "Comment"), "")

	sb.WriteString("\nTERM REFERENCE\n")
	sb.WriteString("  TRES = Trackable RESources (cpu, mem, node, billing, energy, fs/disk, vmem, pages).\n")
	sb.WriteString("  SharesRaw/Norm/Level/Factor = raw shares, normalized share, hierarchy level, share factor.\n")
	sb.WriteString("  UsageRaw/Norm/Efctv = raw usage, normalized usage, effective usage.\n")
	sb.WriteString("  Grp* fields are group-level live usage counters from the scheduler's association manager.\n")
	sb.WriteString("  Zero-valued TRES entries are hidden in this view for readability.\n")

	return sb.String()
}

func formatQOSDetails(rec *model.AssocMgrQOS) string {
	f := rec.Fields
	var sb strings.Builder

	fmt.Fprintf(&sb, "QOS record from `scontrol show assoc_mgr`: %s\n\n", rec.Name)

	sb.WriteString("QOS SETTINGS\n")
	addDetailLine(&sb, "QOS name (QOS)", assocDetailValue(f, "QOS"), "")
	addDetailLine(&sb, "QOS ID (ID)", assocDetailValue(f, "ID"), "")
	addDetailLine(&sb, "Priority (Priority)", assocDetailValue(f, "Priority"), "")
	addDetailLine(&sb, "Preempt mode (PreemptMode)", assocDetailValue(f, "PreemptMode"), "preemption behavior for this QOS")

	sb.WriteString("\nLIVE USAGE COUNTERS\n")
	addDetailLine(&sb, "Usage raw (UsageRaw)", assocDetailValue(f, "UsageRaw"), "raw QOS usage")
	addDetailLine(&sb, "Group jobs (GrpJobs)", assocDetailValue(f, "GrpJobs"), "currently running jobs in this QOS")
	addDetailLine(&sb, "Group jobs accruing (GrpJobsAccrue)", assocDetailValue(f, "GrpJobsAccrue"), "pending/accruing jobs")
	addDetailLine(&sb, "Group jobs submitted (GrpSubmitJobs)", assocDetailValue(f, "GrpSubmitJobs"), "all currently submitted jobs")
	addDetailLine(&sb, "Group wall time (GrpWall)", assocDetailValue(f, "GrpWall"), "wall-clock minutes consumed")
	addDetailLine(&sb, "Group TRES usage (GrpTRES)", assocDetailTRES(f, "GrpTRES"), "current trackable resource usage")
	addDetailLine(&sb, "Group TRES minutes (GrpTRESMins)", assocDetailTRES(f, "GrpTRESMins"), "cumulative TRES-minutes consumed")
	addDetailLine(&sb, "Group TRES run-minutes (GrpTRESRunMins)", assocDetailTRES(f, "GrpTRESRunMins"), "TRES-minutes consumed by running jobs")

	sb.WriteString("\nQOS LIMITS\n")
	addDetailLine(&sb, "Max wall time per job (MaxWallPJ)", assocDetailValue(f, "MaxWallPJ"), "")
	addDetailLine(&sb, "Max TRES per job (MaxTRESPJ)", assocDetailTRES(f, "MaxTRESPJ"), "")
	addDetailLine(&sb, "Max TRES per node (MaxTRESPN)", assocDetailTRES(f, "MaxTRESPN"), "")
	addDetailLine(&sb, "Max TRES-minutes per job (MaxTRESMinsPJ)", assocDetailTRES(f, "MaxTRESMinsPJ"), "")
	addDetailLine(&sb, "Minimum priority threshold (MinPrioThresh)", assocDetailValue(f, "MinPrioThresh"), "")
	addDetailLine(&sb, "Minimum TRES per job (MinTRESPJ)", assocDetailTRES(f, "MinTRESPJ"), "")

	formatQOSLimits(&sb, "ACCOUNT LIMITS", rec.AccountLimits, "PA", "account")
	formatQOSLimits(&sb, "USER LIMITS", rec.UserLimits, "PU", "user")

	sb.WriteString("\nTERM REFERENCE\n")
	sb.WriteString("  TRES = Trackable RESources (cpu, mem, node, billing, energy, fs/disk, vmem, pages).\n")
	sb.WriteString("  Grp* fields are group-level live usage counters from the scheduler's association manager.\n")
	sb.WriteString("  PA = per account; PU = per user.\n")
	sb.WriteString("  PJ = per job; PN = per node; MinsPJ = TRES-minutes per job.\n")
	sb.WriteString("  Zero-valued TRES entries are hidden in this view for readability.\n")

	return sb.String()
}

func formatQOSLimits(sb *strings.Builder, heading string, entries []model.AssocMgrLimitEntry, suffix, subject string) {
	fmt.Fprintf(sb, "\n%s\n", heading)
	if len(entries) == 0 {
		fmt.Fprintln(sb, "  No limits configured.")
		return
	}

	knownOrder := []string{
		"MaxJobs" + suffix,
		"MaxJobsAccrue" + suffix,
		"MaxSubmitJobs" + suffix,
		"MaxTRES" + suffix,
		"MaxTRESMins" + suffix,
		"MaxTRESRunMins" + suffix,
	}
	labels := map[string]string{
		"MaxJobs" + suffix:        "Max running jobs per " + subject,
		"MaxJobsAccrue" + suffix:  "Max accruing jobs per " + subject,
		"MaxSubmitJobs" + suffix:  "Max submitted jobs per " + subject,
		"MaxTRES" + suffix:        "Max TRES per " + subject,
		"MaxTRESMins" + suffix:    "Max TRES-minutes per " + subject,
		"MaxTRESRunMins" + suffix: "Max TRES run-minutes per " + subject,
	}

	for _, entry := range entries {
		fmt.Fprintf(sb, "  %s: %s\n", subjectLabel(subject), entry.Name)
		seen := map[string]bool{}
		for _, key := range knownOrder {
			if _, ok := entry.Fields[key]; ok {
				seen[key] = true
				printLimitField(sb, labels[key]+" ("+key+")", entry.Fields, key)
			}
		}
		extras := make([]string, 0)
		for key := range entry.Fields {
			if !seen[key] {
				extras = append(extras, key)
			}
		}
		sort.Strings(extras)
		for _, key := range extras {
			printLimitField(sb, key, entry.Fields, key)
		}
	}
}

func subjectLabel(subject string) string {
	if subject == "account" {
		return "Account"
	}
	return "User"
}

func printLimitField(sb *strings.Builder, label string, fields map[string]string, key string) {
	if strings.Contains(key, "TRES") {
		addDetailLine(sb, label, assocDetailTRES(fields, key), "")
		return
	}
	addDetailLine(sb, label, assocDetailValue(fields, key), "")
}
