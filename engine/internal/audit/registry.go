package audit

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// PropertyStatus classifies each audited property.
type PropertyStatus string

const (
	StatusActive                 PropertyStatus = "ACTIVE"
	StatusStaticTrait            PropertyStatus = "STATIC_TRAIT"
	StatusDerived                PropertyStatus = "DERIVED"
	StatusDiagnosticOnly         PropertyStatus = "DIAGNOSTIC_ONLY"
	StatusPartiallyConnected     PropertyStatus = "PARTIALLY_CONNECTED"
	StatusInitializedOnly        PropertyStatus = "INITIALIZED_ONLY"
	StatusWriteOnly              PropertyStatus = "WRITE_ONLY"
	StatusReadOnlyUninitialized  PropertyStatus = "READ_ONLY_UNINITIALIZED"
	StatusDuplicated             PropertyStatus = "DUPLICATED"
	StatusUnreachable            PropertyStatus = "UNREACHABLE"
	StatusPlaceholder            PropertyStatus = "PLACEHOLDER"
	StatusUnverified             PropertyStatus = "UNVERIFIED"
)

// PropertyEntry represents one audited field in the Psychological Property Registry.
type PropertyEntry struct {
	PropertyID             string         `json:"property_id"`
	FieldName              string         `json:"field_name"`
	StructName             string         `json:"struct_name"`
	Meaning                string         `json:"meaning"`
	OwningModule           string         `json:"owning_module"`
	SourceFile             string         `json:"source_file"`
	DataType               string         `json:"data_type"`
	ValueRange             string         `json:"value_range"`
	InitialValueSource     string         `json:"initial_value_source"`
	InitializationFunction string         `json:"initialization_function"`
	UpdateFunction         string         `json:"update_function"`
	UpdateFrequency        string         `json:"update_frequency"`
	ReadBy                 []string       `json:"read_by"`
	WrittenBy              []string       `json:"written_by"`
	DecisionConsumers      []string       `json:"decision_consumers"`
	EventConsumers         []string       `json:"event_consumers"`
	PersistenceStatus      string         `json:"persistence_status"`
	ConfigurationSource    string         `json:"configuration_source"`
	DebugVisibility        string         `json:"debug_visibility"`
	TestCoverage           string         `json:"test_coverage"`
	FunctionalStatus       PropertyStatus `json:"functional_status"`
	ReferenceCount         int            `json:"reference_count"`
}

// RegistrySummary holds aggregate counts from the audit.
type RegistrySummary struct {
	TotalModules                int                     `json:"total_modules"`
	TotalProperties             int                     `json:"total_properties"`
	InitializedProperties       int                     `json:"initialized_properties"`
	DynamicallyUpdated          int                     `json:"dynamically_updated"`
	DecisionConsumed            int                     `json:"decision_consumed"`
	AppraisalConsumed           int                     `json:"appraisal_consumed"`
	LearningConsumed            int                     `json:"learning_consumed"`
	PersistedProperties         int                     `json:"persisted_properties"`
	DiagnosticOnlyProperties    int                     `json:"diagnostic_only_properties"`
	UnusedProperties            int                     `json:"unused_properties"`
	SuspectedDuplicateNames     int                     `json:"suspected_duplicate_names"`
	StatusCounts                map[PropertyStatus]int  `json:"status_counts"`
	DuplicateFieldGroups        map[string][]string     `json:"duplicate_field_groups"`
}

var skipModules = map[string]bool{
	"audit": true, "transport": true, "storage": true, "llm": true,
	"population": true, "experiment": true, "pathfinding": true, "clock": true,
}

var infraFieldNames = map[string]bool{
	"mu": true, "seq": true, "rng": true, "cfg": true, "ID": true, "id": true,
	"AgentID": true, "SourceID": true, "TargetID": true, "PairKey": true, "CreatedAt": true,
	"UpdatedAt": true, "LastUpdatedAt": true, "WorldTime": true,
}

// RunASTAudit scans engine/internal/ using Go AST and builds the Psychological Property Registry.
func RunASTAudit(rootDir string) ([]PropertyEntry, RegistrySummary, error) {
	internalDir := filepath.Join(rootDir, "engine", "internal")
	testsDir := filepath.Join(rootDir, "engine", "tests")
	fset := token.NewFileSet()

	type fieldRef struct {
		pkg  string
		file string
		fn   string
		isWrite bool
	}

	// 1. Collect all AST files in internal/ and tests/
	pkgFiles := make(map[string][]*ast.File)
	pkgFilePaths := make(map[string][]string)

	entries, err := os.ReadDir(internalDir)
	if err != nil {
		return nil, RegistrySummary{}, err
	}
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		mod := ent.Name()
		modPath := filepath.Join(internalDir, mod)
		files, err := filepath.Glob(filepath.Join(modPath, "*.go"))
		if err != nil {
			continue
		}
		for _, fpath := range files {
			if strings.HasSuffix(fpath, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, fpath, nil, parser.ParseComments)
			if err != nil {
				continue
			}
			pkgFiles[mod] = append(pkgFiles[mod], f)
			rel, _ := filepath.Rel(rootDir, fpath)
			pkgFilePaths[mod] = append(pkgFilePaths[mod], rel)
		}
	}

	// Collect test identifiers for test coverage check
	testIdents := make(map[string]bool)
	testFiles, _ := filepath.Glob(filepath.Join(testsDir, "*.go"))
	for _, tf := range testFiles {
		f, err := parser.ParseFile(fset, tf, nil, 0)
		if err != nil {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				testIdents[id.Name] = true
			}
			return true
		})
	}

	// 2. Index selector references (x.FieldName) across all internal packages
	refsByField := make(map[string][]fieldRef)
	for mod, files := range pkgFiles {
		for idx, f := range files {
			fpath := pkgFilePaths[mod][idx]
			for _, decl := range f.Decls {
				fnDecl, ok := decl.(*ast.FuncDecl)
				if !ok || fnDecl.Body == nil {
					continue
				}
				fnName := mod + "." + fnDecl.Name.Name
				// Collect LHS of assignments to distinguish writes vs reads
				writes := make(map[token.Pos]bool)
				ast.Inspect(fnDecl.Body, func(n ast.Node) bool {
					switch stmt := n.(type) {
					case *ast.AssignStmt:
						for _, lhs := range stmt.Lhs {
							if sel, ok := lhs.(*ast.SelectorExpr); ok {
								writes[sel.Sel.Pos()] = true
							}
						}
					case *ast.IncDecStmt:
						if sel, ok := stmt.X.(*ast.SelectorExpr); ok {
							writes[sel.Sel.Pos()] = true
						}
					}
					return true
				})
				ast.Inspect(fnDecl.Body, func(n ast.Node) bool {
					if sel, ok := n.(*ast.SelectorExpr); ok {
						refsByField[sel.Sel.Name] = append(refsByField[sel.Sel.Name], fieldRef{
							pkg:     mod,
							file:    fpath,
							fn:      fnName,
							isWrite: writes[sel.Sel.Pos()],
						})
					}
					return true
				})
			}
		}
	}

	// 3. Extract struct fields from target domain modules
	var registry []PropertyEntry
	fieldOccurrences := make(map[string][]string)
	moduleSet := make(map[string]bool)

	for mod, files := range pkgFiles {
		if skipModules[mod] {
			continue
		}
		moduleSet[mod] = true
		for idx, f := range files {
			fpath := pkgFilePaths[mod][idx]
			for _, decl := range f.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, spec := range gen.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					st, ok := ts.Type.(*ast.StructType)
					if !ok {
						continue
					}
					// Skip Manager/Config/Input/Summary/Stats/Payload structs from property registry
					sName := ts.Name.Name
					if strings.HasSuffix(sName, "Manager") || strings.HasSuffix(sName, "Config") ||
						strings.HasSuffix(sName, "Input") || strings.HasSuffix(sName, "Payload") ||
						strings.HasSuffix(sName, "Stats") || strings.HasSuffix(sName, "Summary") {
						continue
					}
					for _, fld := range st.Fields.List {
						typeStr := exprToString(fld.Type)
						if strings.Contains(typeStr, "Mutex") || strings.Contains(typeStr, "Manager") ||
							strings.Contains(typeStr, "Config") || strings.Contains(typeStr, "Rand") {
							continue
						}
						hasJSON := fld.Tag != nil && strings.Contains(fld.Tag.Value, "json:")
						for _, name := range fld.Names {
							fname := name.Name
							if !ast.IsExported(fname) || infraFieldNames[fname] {
								continue
							}
							propID := fmt.Sprintf("%s.%s.%s", mod, sName, fname)
							fieldOccurrences[fname] = append(fieldOccurrences[fname], propID)

							readSet := make(map[string]bool)
							writeSet := make(map[string]bool)
							decSet := make(map[string]bool)
							evSet := make(map[string]bool)
							initFn := ""
							updFn := ""

							refs := refsByField[fname]
							for _, r := range refs {
								if r.isWrite {
									writeSet[r.fn] = true
									if strings.Contains(r.fn, "Init") || strings.Contains(r.fn, "New") || strings.Contains(r.fn, "Default") {
										if initFn == "" {
											initFn = r.fn
										}
									} else if updFn == "" {
										updFn = r.fn
									}
								} else {
									readSet[r.fn] = true
								}
								if r.pkg == "behavior" || r.pkg == "social" || strings.Contains(r.fn, "Decide") || strings.Contains(r.fn, "Utility") || strings.Contains(r.fn, "EvaluateCandidates") {
									decSet[r.fn] = true
								}
								if r.pkg == "event" || strings.Contains(r.fn, "Process") || strings.Contains(r.fn, "Record") || strings.Contains(r.fn, "Trigger") {
									evSet[r.fn] = true
								}
							}

							status := classifyProperty(mod, sName, fname, typeStr, len(readSet), len(writeSet), len(decSet), initFn, updFn)
							persist := "memory_only"
							if hasJSON {
								persist = "sqlite_snapshot_json"
							}
							testCov := "unit_or_indirect"
							if testIdents[fname] {
								testCov = "direct_test_ref"
							}

							registry = append(registry, PropertyEntry{
								PropertyID:             propID,
								FieldName:              fname,
								StructName:             sName,
								Meaning:                fmt.Sprintf("%s.%s (%s)", sName, fname, mod),
								OwningModule:           mod,
								SourceFile:             fpath,
								DataType:               typeStr,
								ValueRange:             inferRange(typeStr, fname),
								InitialValueSource:     inferInitSource(mod, initFn),
								InitializationFunction: initFn,
								UpdateFunction:         updFn,
								UpdateFrequency:        inferUpdateFreq(mod, updFn),
								ReadBy:                 mapKeysSorted(readSet),
								WrittenBy:              mapKeysSorted(writeSet),
								DecisionConsumers:      mapKeysSorted(decSet),
								EventConsumers:         mapKeysSorted(evSet),
								PersistenceStatus:      persist,
								ConfigurationSource:    inferConfigSource(mod),
								DebugVisibility:        inferDebugVisibility(hasJSON),
								TestCoverage:           testCov,
								FunctionalStatus:       status,
								ReferenceCount:         len(refs),
							})
						}
					}
				}
			}
		}
	}

	sort.Slice(registry, func(i, j int) bool {
		return registry[i].PropertyID < registry[j].PropertyID
	})

	// Build summary
	sum := RegistrySummary{
		TotalModules:         len(moduleSet),
		TotalProperties:      len(registry),
		StatusCounts:         make(map[PropertyStatus]int),
		DuplicateFieldGroups: make(map[string][]string),
	}
	for _, p := range registry {
		sum.StatusCounts[p.FunctionalStatus]++
		if p.InitializationFunction != "" || p.FunctionalStatus == StatusStaticTrait {
			sum.InitializedProperties++
		}
		if len(p.WrittenBy) > 0 && p.UpdateFunction != "" {
			sum.DynamicallyUpdated++
		}
		if len(p.DecisionConsumers) > 0 {
			sum.DecisionConsumed++
		}
		if p.OwningModule == "psychology" || p.OwningModule == "conflict" || p.OwningModule == "metacognition" {
			sum.AppraisalConsumed++
		}
		if p.OwningModule == "experience" || p.OwningModule == "memory" {
			sum.LearningConsumed++
		}
		if p.PersistenceStatus == "sqlite_snapshot_json" {
			sum.PersistedProperties++
		}
		if p.FunctionalStatus == StatusDiagnosticOnly {
			sum.DiagnosticOnlyProperties++
		}
		if p.ReferenceCount == 0 {
			sum.UnusedProperties++
		}
	}
	for fname, ids := range fieldOccurrences {
		if len(ids) > 1 {
			sum.DuplicateFieldGroups[fname] = ids
			sum.SuspectedDuplicateNames++
		}
	}
	return registry, sum, nil
}

func classifyProperty(mod, sName, fname, typeStr string, reads, writes, decs int, initFn, updFn string) PropertyStatus {
	if mod == "personality" || strings.Contains(sName, "Profile") || strings.Contains(sName, "Traits") {
		if writes <= 1 && reads > 0 {
			return StatusStaticTrait
		}
	}
	if strings.Contains(sName, "Snapshot") || strings.Contains(sName, "Resilience") || strings.Contains(sName, "Report") {
		return StatusDiagnosticOnly
	}
	if reads == 0 && writes == 0 {
		return StatusUnverified
	}
	if reads > 0 && writes == 0 {
		if mod == "config" {
			return StatusStaticTrait
		}
		return StatusReadOnlyUninitialized
	}
	if writes > 0 && reads == 0 {
		return StatusWriteOnly
	}
	if decs > 0 || (reads > 0 && updFn != "") {
		return StatusActive
	}
	if initFn != "" && updFn == "" && reads > 0 {
		return StatusStaticTrait
	}
	return StatusPartiallyConnected
}

func exprToString(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return exprToString(t.X) + "." + t.Sel.Name
	case *ast.StarExpr:
		return "*" + exprToString(t.X)
	case *ast.ArrayType:
		return "[]" + exprToString(t.Elt)
	case *ast.MapType:
		return "map[" + exprToString(t.Key) + "]" + exprToString(t.Value)
	default:
		return "any"
	}
}

func inferRange(t, name string) string {
	if t == "bool" {
		return "true|false"
	}
	if t == "float64" {
		if strings.Contains(name, "Affection") || strings.Contains(name, "Sentiment") {
			return "[-100,100] or [-1,1]"
		}
		return "[0,1]"
	}
	if t == "int" || t == "int64" {
		return ">=0"
	}
	return "enum/struct"
}

func inferInitSource(mod, initFn string) string {
	if initFn != "" {
		return initFn
	}
	return mod + ".zero_or_config"
}

func inferUpdateFreq(mod, updFn string) string {
	if updFn == "" {
		return "static_or_event"
	}
	if strings.Contains(updFn, "Daily") {
		return "daily"
	}
	if strings.Contains(updFn, "Step") || strings.Contains(updFn, "Update") {
		return "tick_or_periodic"
	}
	return "event_driven"
}

func inferConfigSource(mod string) string {
	switch mod {
	case "personality", "agent":
		return "configs/characters.yaml"
	case "needs", "behavior", "emotion":
		return "configs/behaviors.yaml"
	case "psychology":
		return "configs/psychology.yaml"
	case "drives":
		return "configs/drives.yaml"
	case "attraction":
		return "configs/attraction.yaml"
	case "metacognition":
		return "configs/metacognition.yaml"
	case "experience":
		return "configs/experience.yaml"
	case "relcognition":
		return "configs/relationship_cognition.yaml"
	case "courtship":
		return "configs/courtship.yaml"
	case "intimacy":
		return "configs/intimacy_psychology.yaml"
	case "consent":
		return "configs/consent.yaml"
	case "relforms":
		return "configs/intimate_forms.yaml"
	case "relstructures":
		return "configs/relationship_structures.yaml"
	case "postintimacy":
		return "configs/post_intimacy.yaml"
	case "socialinfo":
		return "configs/social_info.yaml"
	case "longterm":
		return "configs/long_term_relationship.yaml"
	case "conflict":
		return "configs/conflict.yaml"
	default:
		return "configs/world.yaml"
	}
}

func inferDebugVisibility(hasJSON bool) string {
	if hasJSON {
		return "http_json_and_godot"
	}
	return "internal_only"
}

func mapKeysSorted(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// WriteReports writes property_registry.csv, property_registry.json, and property_audit.md.
func WriteReports(outDir string, entries []PropertyEntry, sum RegistrySummary) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	// JSON
	raw, err := json.MarshalIndent(map[string]any{
		"summary":    sum,
		"properties": entries,
	}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, "property_registry.json"), raw, 0o644); err != nil {
		return err
	}

	// CSV
	csvFile, err := os.Create(filepath.Join(outDir, "property_registry.csv"))
	if err != nil {
		return err
	}
	defer csvFile.Close()
	cw := csv.NewWriter(csvFile)
	_ = cw.Write([]string{
		"PropertyID", "FieldName", "StructName", "OwningModule", "SourceFile",
		"DataType", "ValueRange", "InitialValueSource", "InitializationFunction",
		"UpdateFunction", "UpdateFrequency", "PersistenceStatus", "ConfigurationSource",
		"DebugVisibility", "TestCoverage", "FunctionalStatus", "ReferenceCount",
		"ReadByCount", "WrittenByCount", "DecisionConsumersCount",
	})
	for _, e := range entries {
		_ = cw.Write([]string{
			e.PropertyID, e.FieldName, e.StructName, e.OwningModule, e.SourceFile,
			e.DataType, e.ValueRange, e.InitialValueSource, e.InitializationFunction,
			e.UpdateFunction, e.UpdateFrequency, e.PersistenceStatus, e.ConfigurationSource,
			e.DebugVisibility, e.TestCoverage, string(e.FunctionalStatus),
			fmt.Sprintf("%d", e.ReferenceCount),
			fmt.Sprintf("%d", len(e.ReadBy)),
			fmt.Sprintf("%d", len(e.WrittenBy)),
			fmt.Sprintf("%d", len(e.DecisionConsumers)),
		})
	}
	cw.Flush()

	// Markdown
	var sb strings.Builder
	sb.WriteString("# Psychological Property Registry & AST Audit\n\n")
	sb.WriteString(fmt.Sprintf("- **Total Domain Modules Scanned**: %d\n", sum.TotalModules))
	sb.WriteString(fmt.Sprintf("- **Total Audited Properties**: %d\n", sum.TotalProperties))
	sb.WriteString(fmt.Sprintf("- **Initialized Properties**: %d\n", sum.InitializedProperties))
	sb.WriteString(fmt.Sprintf("- **Dynamically Updated Properties**: %d\n", sum.DynamicallyUpdated))
	sb.WriteString(fmt.Sprintf("- **Decision Consumers (Direct AST)**: %d\n", sum.DecisionConsumed))
	sb.WriteString(fmt.Sprintf("- **Persisted (SQLite Snapshot JSON)**: %d\n", sum.PersistedProperties))
	sb.WriteString(fmt.Sprintf("- **Diagnostic-Only Properties**: %d\n", sum.DiagnosticOnlyProperties))
	sb.WriteString(fmt.Sprintf("- **Zero-Reference (Unused in AST)**: %d\n", sum.UnusedProperties))
	sb.WriteString(fmt.Sprintf("- **Shared Field Names Across Structs**: %d\n\n", sum.SuspectedDuplicateNames))
	sb.WriteString("## Status Distribution\n\n| Status | Count |\n|---|---:|\n")
	var statuses []string
	for k := range sum.StatusCounts {
		statuses = append(statuses, string(k))
	}
	sort.Strings(statuses)
	for _, k := range statuses {
		sb.WriteString(fmt.Sprintf("| `%s` | %d |\n", k, sum.StatusCounts[PropertyStatus(k)]))
	}
	sb.WriteString("\n## Cross-Struct Shared Field Names (Ownership Review)\n\n")
	var dupNames []string
	for k := range sum.DuplicateFieldGroups {
		dupNames = append(dupNames, k)
	}
	sort.Strings(dupNames)
	for _, k := range dupNames {
		if len(sum.DuplicateFieldGroups[k]) >= 3 {
			sb.WriteString(fmt.Sprintf("- `%s`: %s\n", k, strings.Join(sum.DuplicateFieldGroups[k], ", ")))
		}
	}
	return os.WriteFile(filepath.Join(outDir, "property_audit.md"), []byte(sb.String()), 0o644)
}
