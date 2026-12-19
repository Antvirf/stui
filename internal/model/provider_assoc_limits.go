package model

import (
	"strconv"
	"strings"
	"time"

	"github.com/antvirf/stui/internal/config"
)

type AssocMgrLimitEntry struct {
	Name   string
	Fields map[string]string
}

type AssocMgrAssociation struct {
	Fields map[string]string
}

type AssocMgrQOS struct {
	Name          string
	ID            string
	Fields        map[string]string
	AccountLimits []AssocMgrLimitEntry
	UserLimits    []AssocMgrLimitEntry
}

type AssocMgrData struct {
	Associations []AssocMgrAssociation
	QOS          []AssocMgrQOS
}

type AssocLimitsProvider struct {
	BaseProvider[*TableData]
	parsed *AssocMgrData
	tables map[string]*TableData
}

func NewAssocLimitsProvider(loadData bool) *AssocLimitsProvider {
	p := &AssocLimitsProvider{
		BaseProvider: BaseProvider[*TableData]{
			data: EmptyTableDataWithColumns(assocLimitsColumns(config.AssocLimitsCurrentEntity)),
		},
		tables: map[string]*TableData{},
	}
	if loadData {
		p.Fetch()
	}
	return p
}

func assocLimitsColumns(entity string) *[]config.ColumnConfig {
	if entity == ASSOC_LIMITS_QOS_ENTITY {
		return config.QosViewColumns
	}
	return config.AssocViewColumns
}

func (p *AssocLimitsProvider) Fetch() error {
	rawData, err := getAssocLimitsWithTimeout(config.RequestTimeout)
	if err != nil {
		p.mu.Lock()
		p.parsed = nil
		p.tables = map[string]*TableData{}
		p.data = EmptyTableDataWithColumns(assocLimitsColumns(config.AssocLimitsCurrentEntity))
		p.length = 0
		p.lastError = err
		p.mu.Unlock()
		return err
	}

	parsed := parseAssocMgrOutput(rawData)
	assocTable := buildAssocLimitsTable(ASSOC_LIMITS_ASSOCIATIONS_ENTITY, parsed, config.AssocViewColumns)
	qosTable := buildAssocLimitsTable(ASSOC_LIMITS_QOS_ENTITY, parsed, config.QosViewColumns)

	p.mu.Lock()
	p.parsed = parsed
	p.tables = map[string]*TableData{
		ASSOC_LIMITS_ASSOCIATIONS_ENTITY: assocTable,
		ASSOC_LIMITS_QOS_ENTITY:          qosTable,
	}
	p.data = p.tables[config.AssocLimitsCurrentEntity]
	if p.data == nil {
		p.data = EmptyTableDataWithColumns(assocLimitsColumns(config.AssocLimitsCurrentEntity))
	}
	p.length = p.data.Length()
	p.fetchCount += 1
	p.lastUpdated = time.Now()
	p.lastError = nil
	p.mu.Unlock()
	return nil
}

func (p *AssocLimitsProvider) FetchIfStale(since time.Duration) (err error) {
	if time.Since(p.LastUpdated()) > since {
		err = p.Fetch()
	}
	return err
}

func (p *AssocLimitsProvider) FilteredData() *TableData {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.data
}

func (p *AssocLimitsProvider) SetEntity(entity string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if table, ok := p.tables[entity]; ok {
		p.data = table
		p.length = table.Length()
		return
	}
	p.data = EmptyTableDataWithColumns(assocLimitsColumns(entity))
	p.length = 0
}

func (p *AssocLimitsProvider) GetAssociation(id string) (*AssocMgrAssociation, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.parsed == nil {
		return nil, false
	}
	for i := range p.parsed.Associations {
		rec := p.parsed.Associations[i]
		if rec.Fields["ID"] == id {
			copyRec := rec
			return &copyRec, true
		}
	}
	return nil, false
}

func (p *AssocLimitsProvider) GetQOS(name string) (*AssocMgrQOS, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.parsed == nil {
		return nil, false
	}
	for i := range p.parsed.QOS {
		rec := p.parsed.QOS[i]
		if rec.Name == name {
			return &rec, true
		}
	}
	return nil, false
}

func parseAssocMgrOutput(output string) *AssocMgrData {
	result := &AssocMgrData{
		Associations: []AssocMgrAssociation{},
		QOS:          []AssocMgrQOS{},
	}

	const (
		sectionNone = iota
		sectionUser
		sectionAssociation
		sectionQOS
	)

	section := sectionNone
	limitMode := ""
	var currentLimit *AssocMgrLimitEntry

	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimRight(rawLine, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		switch trimmed {
		case "Current Association Manager state":
			section = sectionNone
			continue
		case "User Records":
			section = sectionUser
			limitMode = ""
			continue
		case "Association Records":
			section = sectionAssociation
			limitMode = ""
			continue
		case "QOS Records":
			section = sectionQOS
			limitMode = ""
			currentLimit = nil
			continue
		}

		indent := leadingIndent(line)
		switch section {
		case sectionAssociation:
			if strings.HasPrefix(trimmed, "ClusterName=") {
				result.Associations = append(result.Associations, AssocMgrAssociation{
					Fields: map[string]string{},
				})
			}
			if len(result.Associations) > 0 {
				parseAssocKeyValues(line, result.Associations[len(result.Associations)-1].Fields)
			}

		case sectionQOS:
			if strings.HasPrefix(trimmed, "QOS=") {
				name, id := parseQOSHeader(trimmed)
				fields := map[string]string{"QOS": name, "ID": id}
				result.QOS = append(result.QOS, AssocMgrQOS{
					Name:   name,
					ID:     id,
					Fields: fields,
				})
				limitMode = ""
				currentLimit = nil
				continue
			}
			if len(result.QOS) == 0 {
				continue
			}
			currentQOS := &result.QOS[len(result.QOS)-1]

			if trimmed == "Account Limits" {
				limitMode = "account"
				currentLimit = nil
				continue
			}
			if trimmed == "User Limits" {
				limitMode = "user"
				currentLimit = nil
				continue
			}

			if limitMode != "" {
				if indent <= 4 {
					limitMode = ""
					currentLimit = nil
				} else if trimmed == "No Accounts" || trimmed == "No Users" {
					currentLimit = nil
					continue
				} else if !strings.Contains(trimmed, "=") {
					entry := AssocMgrLimitEntry{Name: trimmed, Fields: map[string]string{}}
					if limitMode == "account" {
						currentQOS.AccountLimits = append(currentQOS.AccountLimits, entry)
						currentLimit = &currentQOS.AccountLimits[len(currentQOS.AccountLimits)-1]
					} else {
						currentQOS.UserLimits = append(currentQOS.UserLimits, entry)
						currentLimit = &currentQOS.UserLimits[len(currentQOS.UserLimits)-1]
					}
					continue
				} else if currentLimit != nil {
					parseAssocKeyValues(line, currentLimit.Fields)
					continue
				}
			}

			parseAssocKeyValues(line, currentQOS.Fields)
		}
	}

	return result
}

func leadingIndent(line string) int {
	n := 0
	for _, r := range line {
		switch r {
		case ' ':
			n++
		case '\t':
			n += 4
		default:
			return n
		}
	}
	return n
}

func parseQOSHeader(trimmedLine string) (name, id string) {
	value := strings.TrimSpace(strings.TrimPrefix(trimmedLine, "QOS="))
	if open := strings.LastIndex(value, "("); open > 0 && strings.HasSuffix(value, ")") {
		return strings.TrimSpace(value[:open]), strings.TrimSpace(value[open+1 : len(value)-1])
	}
	return value, ""
}

func parseAssocKeyValues(line string, fields map[string]string) {
	for i := 0; i < len(line); {
		for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
		if i >= len(line) {
			break
		}
		start := i
		for i < len(line) && line[i] != ' ' && line[i] != '\t' {
			i++
		}
		token := line[start:i]
		eq := strings.IndexByte(token, '=')
		if eq <= 0 {
			continue
		}
		key := token[:eq]
		value := token[eq+1:]
		if key == "Comment" {
			rest := strings.TrimSpace(line[start+eq+1:])
			fields[key] = normalizeAssocValue(rest)
			break
		}
		applyAssocField(fields, key, value)
	}
}

func applyAssocField(fields map[string]string, key, value string) {
	switch key {
	case "SharesRaw/Norm/Level/Factor":
		keys := []string{"SharesRaw", "SharesNorm", "SharesLevel", "SharesFactor"}
		parts := strings.Split(value, "/")
		for i, k := range keys {
			if i < len(parts) {
				fields[k] = normalizeAssocValue(parts[i])
			}
		}
	case "UsageRaw/Norm/Efctv":
		keys := []string{"UsageRaw", "UsageNorm", "UsageEfctv"}
		parts := strings.Split(value, "/")
		for i, k := range keys {
			if i < len(parts) {
				fields[k] = normalizeAssocValue(parts[i])
			}
		}
	default:
		fields[key] = normalizeAssocValue(value)
	}
}

func normalizeAssocValue(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 3 && value[0] == 'N' && value[1] == '(' && value[len(value)-1] == ')' {
		return strings.TrimSpace(value[2 : len(value)-1])
	}
	return value
}

// CompactTRES removes zero-valued entries and unwraps scontrol's N(...) wrappers.
func CompactTRES(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "(null)" || value == "N/A" {
		return ""
	}
	parts := strings.Split(value, ",")
	kept := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			kept = append(kept, part)
			continue
		}
		val := normalizeAssocValue(kv[1])
		if val == "" {
			continue
		}
		if numeric, err := strconv.ParseFloat(val, 64); err == nil && numeric == 0 {
			continue
		}
		kept = append(kept, strings.TrimSpace(kv[0])+"="+val)
	}
	return strings.Join(kept, ",")
}

func compactTRESOrNA(value string) string {
	if compact := CompactTRES(value); compact != "" {
		return compact
	}
	return "N/A"
}

func joinAssocParts(fields map[string]string, keys ...string) string {
	parts := make([]string, len(keys))
	any := false
	for i, key := range keys {
		parts[i] = fields[key]
		if parts[i] != "" {
			any = true
		}
	}
	if !any {
		return "N/A"
	}
	return strings.Join(parts, "/")
}

func associationFieldMap(rec *AssocMgrAssociation) map[string]string {
	m := make(map[string]string, len(rec.Fields)+8)
	for k, v := range rec.Fields {
		m[k] = v
	}
	m["Shares"] = joinAssocParts(m, "SharesRaw", "SharesNorm", "SharesLevel", "SharesFactor")
	m["Usage"] = joinAssocParts(m, "UsageRaw", "UsageNorm", "UsageEfctv")
	for _, key := range []string{"GrpTRES", "GrpTRESMins", "GrpTRESRunMins", "MaxTRESPJ", "MaxTRESPN", "MaxTRESMinsPJ"} {
		m[key] = compactTRESOrNA(m[key])
	}
	return m
}

func limitNames(entries []AssocMgrLimitEntry) string {
	if len(entries) == 0 {
		return "N/A"
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.Name != "" {
			names = append(names, entry.Name)
		}
	}
	if len(names) == 0 {
		return "N/A"
	}
	return strings.Join(names, ", ")
}

func qosFieldMap(rec *AssocMgrQOS) map[string]string {
	m := make(map[string]string, len(rec.Fields)+6)
	for k, v := range rec.Fields {
		m[k] = v
	}
	m["QOS"] = rec.Name
	m["ID"] = rec.ID
	m["AccountLimits"] = limitNames(rec.AccountLimits)
	m["UserLimits"] = limitNames(rec.UserLimits)
	for _, key := range []string{"GrpTRES", "GrpTRESMins", "GrpTRESRunMins", "MaxTRESPJ", "MaxTRESPN", "MaxTRESMinsPJ", "MinTRESPJ"} {
		m[key] = compactTRESOrNA(m[key])
	}
	return m
}

func buildAssocLimitsTable(entity string, parsed *AssocMgrData, columns *[]config.ColumnConfig) *TableData {
	plan := newParsePlan(columns)
	fieldMaps := make([]map[string]string, 0)
	switch entity {
	case ASSOC_LIMITS_ASSOCIATIONS_ENTITY:
		fieldMaps = make([]map[string]string, 0, len(parsed.Associations))
		for i := range parsed.Associations {
			fieldMaps = append(fieldMaps, associationFieldMap(&parsed.Associations[i]))
		}
	case ASSOC_LIMITS_QOS_ENTITY:
		fieldMaps = make([]map[string]string, 0, len(parsed.QOS))
		for i := range parsed.QOS {
			fieldMaps = append(fieldMaps, qosFieldMap(&parsed.QOS[i]))
		}
	}

	rawRows := make([][]string, len(fieldMaps))
	for i, fields := range fieldMaps {
		row := make([]string, len(plan.rawKeys))
		for j, key := range plan.rawKeys {
			row[j] = fields[key]
		}
		rawRows[i] = row
	}
	return buildTableDataFromRawRows(rawRows, plan, columns, true)
}
