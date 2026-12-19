package model

var (
	// https://slurm.schedmd.com/sinfo.html
	SCONTROL_NODE_STATES = []string{
		"(all)", // Default choice, special case
		"ALLOC",
		"ALLOCATED",
		"BLOCKED",
		"CLOUD",
		"COMP",
		"COMPLETING",
		"DOWN",
		"DRAIN",
		"DRAINED",
		"DRAINING",
		"FAIL",
		"FUTURE",
		"FUTR",
		"IDLE",
		"MAINT",
		"MIX",
		"MIXED",
		"NO_RESPOND",
		"NOT_RESPONDING",
		"NPC",
		"PERFCTRS",
		"PLANNED",
		"POWER_DOWN",
		"POWERING_DOWN",
		"POWERED_DOWN",
		"POWERING_UP",
		"REBOOT_ISSUED",
		"REBOOT_REQUESTED",
		"RESV",
		"RESERVED",
		"UNK",
		"UNKNOWN",
	}

	// https://slurm.schedmd.com/job_state_codes.html#states
	SCONTROL_JOB_STATES = []string{
		"(all)", // Default choice, special case
		"BOOT_FAIL",
		"CANCELLED",
		"COMPLETED",
		"DEADLINE",
		"FAILED",
		"NODE_FAIL",
		"OUT_OF_MEMORY",
		"PENDING",
		"PREEMPTED",
		"RUNNING",
		"SUSPENDED",
		"TIMEOUT",
	}

	SCONTROL_JOB_SINGLE_LINE_COLUMNS = []string{"Comment", "StdErr", "StdIn", "StdOut", "WorkDir", "Command", "JOB_GRES"}

	SACCT_RUNAWAYJOBS_ENTITY = "RunAwayJobs" // Standardise across codebase to avoid typos

	ASSOC_LIMITS_ASSOCIATIONS_ENTITY = "Associations"
	ASSOC_LIMITS_QOS_ENTITY          = "QOS"

	ASSOC_LIMITS_ENTITIES = []string{
		ASSOC_LIMITS_ASSOCIATIONS_ENTITY,
		ASSOC_LIMITS_QOS_ENTITY,
	}

	SACCT_DELIMITER    = "|||"
	SACCTMGR_DELIMITER = "|" // sacctmgr does not support custom delimiters, uses single pipe

	SACCTMGR_TABLE_ENTITIES = []string{
		"Account",
		"Association",
		"Association tree",
		"Cluster",
		"Event",
		"Federation",
		"Problem", // Requires admin perms
		"QOS",
		"Resource",
		"Reservation",
		SACCT_RUNAWAYJOBS_ENTITY, // Requires operator perms, and is a special case - the command becomes interactive if it returns anything
		"Transaction",
		"TRES",
		"User",
		"WCKey", // Requires admin perms
	}
	SACCTMGR_TEXT_ENTITIES = []string{
		"Configuration",
		// "Stats", // Requires admin
	}

	// https://slurm.schedmd.com/sacctmgr.html
	SACCTMGR_ENTITY_COLUMN_CONFIGS = map[string]string{
		"Account":                "Account,Org,Descr,Coord Accounts",
		"Association":            "Cluster,Account,User,Partition,Share,QOS,Def QOS,Priority,GrpJobs,GrpTRES,GrpSubmit,GrpWall,GrpTRESMins,MaxJobs,MaxTRES,MaxTRESPerNode,MaxSubmit,MaxWall,MaxTRESMins,GrpTRESRunMins",
		"Association tree":       "Cluster,Account,User,Partition,Share,QOS,Def QOS,Priority,GrpJobs,GrpTRES,GrpSubmit,GrpWall,GrpTRESMins,MaxJobs,MaxTRES,MaxTRESPerNode,MaxSubmit,MaxWall,MaxTRESMins,GrpTRESRunMins",
		"Cluster":                "Cluster,ControlHost,ControlPort,RPC,Share,QOS,Def QOS,GrpJobs,GrpTRES,GrpSubmit,MaxJobs,MaxTRES,MaxSubmit,MaxWall,Federation,ID,Features,FedState",
		"Event":                  "Cluster,NodeName,TimeStart,TimeEnd,State,Reason,User",
		"Federation":             "ID,Federation,Cluster,Features,FedState",
		"Problem":                "Cluster,Account,User,Problem",
		"QOS":                    "Name,Priority,GraceTime,Preempt,PreemptExemptTime,PreemptMode,Flags,UsageThres,UsageFactor,GrpTRES,GrpTRESMins,GrpTRESRunMins,GrpJobs,GrpSubmit,GrpWall,MaxTRES,MaxTRESPerNode,MaxTRESMins,MaxWall,MaxTRESPU,MaxJobsPU,MaxSubmitPU,MaxTRESPA,MaxTRESRunMinsPA,MaxTRESRunMinsPU,MaxJobsPA,MaxSubmitPA,MinTRES",
		"Resource":               "Name,Server,Type,Count,LastConsumed,Allocated,ServerType,Flags",
		"Reservation":            "Name,Cluster,TRES,TimeStart,TimeEnd,UnusedWall",
		SACCT_RUNAWAYJOBS_ENTITY: "ID,Name,State,Partition,Cluster,TimeEnd,TimeStart",
		"Transaction":            "Time,Action,Actor,Where,User,Account,Cluster,Info",
		"TRES":                   "ID,Type,Name",
		"User":                   "User,Def Acct,Def WCKey,Admin,Coord Accounts",
	}

	SACCTMGR_ENTITY_EXTRA_COMMAND_OPTIONS = map[string]string{
		"Account":     "WithCoord",
		"Cluster":     "WithFed",
		"Transaction": "WithAssoc",
		"User":        "WithCoord",
	}

	SACCTMGR_ENTITY_TABLES_WITH_NO_CLEAR_ID = []string{
		"Association", "Association tree", "Event", "Problem", "Transaction",
	}
)
