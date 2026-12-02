// Auto-generated pretty printer.
//
// Generated from protobuf specifications.
// Do not modify this file! If you need to modify the pretty printer, edit the generator code
// in `python-tools/src/meta` or edit the protobuf specification in `proto/v1`.
//
// Command: python -m meta.cli ../proto/relationalai/lqp/v1/fragments.proto ../proto/relationalai/lqp/v1/logic.proto ../proto/relationalai/lqp/v1/transactions.proto --grammar src/meta/grammar.y --printer go

package lqp

import (
	"bytes"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"sort"
	"strconv"
	"strings"

	pb "github.com/RelationalAI/logical-query-protocol/sdks/go/src/lqp/v1"
)

const maxWidth = 92

// PrettyPrinter holds state for pretty printing protobuf messages.
type PrettyPrinter struct {
	w                       *bytes.Buffer
	indentStack             []int
	column                  int
	atLineStart             bool
	separator               string
	maxWidth                int
	computing               map[uintptr]bool
	memo                    map[uintptr]string
	memoRefs                []interface{}
	debugInfo               map[[2]uint64]string
	printSymbolicRelationIds bool
}

func (p *PrettyPrinter) indentLevel() int {
	if len(p.indentStack) > 0 {
		return p.indentStack[len(p.indentStack)-1]
	}
	return 0
}

func (p *PrettyPrinter) write(s string) {
	if p.separator == "\n" && p.atLineStart && strings.TrimSpace(s) != "" {
		spaces := p.indentLevel()
		p.w.WriteString(strings.Repeat(" ", spaces))
		p.column = spaces
		p.atLineStart = false
	}
	p.w.WriteString(s)
	if idx := strings.LastIndex(s, "\n"); idx >= 0 {
		p.column = len(s) - idx - 1
	} else {
		p.column += len(s)
	}
}

func (p *PrettyPrinter) newline() {
	p.w.WriteString(p.separator)
	if p.separator == "\n" {
		p.atLineStart = true
		p.column = 0
	}
}

func (p *PrettyPrinter) indent() {
	if p.separator == "\n" {
		p.indentStack = append(p.indentStack, p.column)
	}
}

func (p *PrettyPrinter) indentSexp() {
	if p.separator == "\n" {
		p.indentStack = append(p.indentStack, p.indentLevel()+2)
	}
}

func (p *PrettyPrinter) dedent() {
	if p.separator == "\n" && len(p.indentStack) > 1 {
		p.indentStack = p.indentStack[:len(p.indentStack)-1]
	}
}

func (p *PrettyPrinter) tryFlat(msg interface{}, prettyFn func()) *string {
	v := reflect.ValueOf(msg)
	// Only memoize pointer types. Slices share underlying array
	// pointers (especially nil/empty slices), causing collisions.
	canMemo := v.Kind() == reflect.Ptr
	if canMemo {
		key := v.Pointer()
		if _, ok := p.memo[key]; !ok && !p.computing[key] {
			p.computing[key] = true
			flat := p.renderFlat(prettyFn)
			p.memo[key] = flat
			p.memoRefs = append(p.memoRefs, msg)
			delete(p.computing, key)
		}
		if flat, ok := p.memo[key]; ok {
			return p.fitsWidth(flat)
		}
		return nil
	}
	// Non-pointer types (e.g., RelationId passed to different wrapper nonterminals)
	// cannot be safely memoized because the same value may need different renderings
	// depending on the calling context. Always render fresh.
	// If already in flat mode, return nil to prevent infinite recursion.
	if p.separator != "\n" {
		return nil
	}
	flat := p.renderFlat(prettyFn)
	return p.fitsWidth(flat)
}

func (p *PrettyPrinter) renderFlat(prettyFn func()) string {
	savedW := p.w
	savedSep := p.separator
	savedIndent := p.indentStack
	savedCol := p.column
	savedAtLineStart := p.atLineStart
	var buf bytes.Buffer
	p.w = &buf
	p.separator = " "
	p.indentStack = []int{0}
	p.column = 0
	p.atLineStart = false
	prettyFn()
	result := buf.String()
	p.w = savedW
	p.separator = savedSep
	p.indentStack = savedIndent
	p.column = savedCol
	p.atLineStart = savedAtLineStart
	return result
}

func (p *PrettyPrinter) fitsWidth(flat string) *string {
	if p.separator != "\n" {
		return &flat
	}
	effectiveCol := p.column
	if p.atLineStart {
		effectiveCol = p.indentLevel()
	}
	if len(flat)+effectiveCol <= p.maxWidth {
		return &flat
	}
	return nil
}

func (p *PrettyPrinter) getOutput() string {
	return p.w.String()
}

// formatDecimal formats a DecimalValue as "<digits>d<precision>".
func (p *PrettyPrinter) formatDecimal(msg *pb.DecimalValue) string {
	low := msg.GetValue().GetLow()
	high := msg.GetValue().GetHigh()

	// Compute 128-bit signed integer from high/low
	intVal := new(big.Int).SetUint64(high)
	intVal.Lsh(intVal, 64)
	intVal.Add(intVal, new(big.Int).SetUint64(low))
	if high&(1<<63) != 0 {
		// Negative: subtract 2^128
		twoTo128 := new(big.Int).Lsh(big.NewInt(1), 128)
		intVal.Sub(intVal, twoTo128)
	}

	sign := ""
	if intVal.Sign() < 0 {
		sign = "-"
		intVal.Neg(intVal)
	}

	digits := intVal.String()
	scale := int(msg.GetScale())
	precision := msg.GetPrecision()

	var decimalStr string
	if scale <= 0 {
		decimalStr = digits + "." + strings.Repeat("0", -scale)
	} else if scale >= len(digits) {
		decimalStr = "0." + strings.Repeat("0", scale-len(digits)) + digits
	} else {
		decimalStr = digits[:len(digits)-scale] + "." + digits[len(digits)-scale:]
	}

	return fmt.Sprintf("%s%sd%d", sign, decimalStr, precision)
}

// formatInt128 formats an Int128Value as "<value>i128".
func (p *PrettyPrinter) formatInt128(msg *pb.Int128Value) string {
	return int128ToString(msg.GetLow(), msg.GetHigh()) + "i128"
}

// formatUint128 formats a UInt128Value as "0x<hex>".
func (p *PrettyPrinter) formatUint128(msg *pb.UInt128Value) string {
	return "0x" + uint128ToHexString(msg.GetLow(), msg.GetHigh())
}

// formatStringValue escapes and quotes a string for LQP output.
func (p *PrettyPrinter) formatStringValue(s string) string {
	escaped := strings.ReplaceAll(s, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
	escaped = strings.ReplaceAll(escaped, "\n", "\\n")
	escaped = strings.ReplaceAll(escaped, "\r", "\\r")
	escaped = strings.ReplaceAll(escaped, "\t", "\\t")
	return "\"" + escaped + "\""
}

// fragmentIdToString decodes a FragmentId's bytes to a string.
func (p *PrettyPrinter) fragmentIdToString(msg *pb.FragmentId) string {
	if msg.GetId() == nil {
		return ""
	}
	return string(msg.GetId())
}

// startPrettyFragment extracts debug info from a Fragment for relation ID lookup.
func (p *PrettyPrinter) startPrettyFragment(msg *pb.Fragment) {
	debugInfo := msg.GetDebugInfo()
	if debugInfo == nil {
		return
	}
	ids := debugInfo.GetIds()
	names := debugInfo.GetOrigNames()
	for i, rid := range ids {
		if i < len(names) {
			key := [2]uint64{rid.GetIdLow(), rid.GetIdHigh()}
			p.debugInfo[key] = names[i]
		}
	}
}

// relationIdToString looks up a RelationId in the debug info map.
func (p *PrettyPrinter) relationIdToString(msg *pb.RelationId) *string {
	if !p.printSymbolicRelationIds {
		return nil
	}
	key := [2]uint64{msg.GetIdLow(), msg.GetIdHigh()}
	if name, ok := p.debugInfo[key]; ok {
		return &name
	}
	return nil
}

// relationIdToUint128 converts a RelationId to a UInt128Value.
func (p *PrettyPrinter) relationIdToUint128(msg *pb.RelationId) *pb.UInt128Value {
	return &pb.UInt128Value{Low: msg.GetIdLow(), High: msg.GetIdHigh()}
}

// listSort sorts a slice of []interface{} pairs by their first element (string key).
func listSort(pairs [][]interface{}) [][]interface{} {
	sort.Slice(pairs, func(i, j int) bool {
		ki, _ := pairs[i][0].(string)
		kj, _ := pairs[j][0].(string)
		return ki < kj
	})
	return pairs
}

// valueMapToPairs converts map[string]*pb.Value to sorted key/value rows for pretty printing.
func valueMapToPairs(m map[string]*pb.Value) [][]interface{} {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([][]interface{}, 0, len(keys))
	for _, k := range keys {
		out = append(out, []interface{}{k, m[k]})
	}
	return out
}

// dictToPairs converts map[string]string to sorted key/value rows for pretty printing.
func dictToPairs(m map[string]string) [][]interface{} {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([][]interface{}, 0, len(keys))
	for _, k := range keys {
		out = append(out, []interface{}{k, m[k]})
	}
	return out
}

// --- Free functions ---

func uint128ToString(low, high uint64) string {
	if high == 0 {
		return fmt.Sprintf("%d", low)
	}
	result := new(big.Int).SetUint64(high)
	result.Lsh(result, 64)
	result.Add(result, new(big.Int).SetUint64(low))
	return result.String()
}

func int128ToString(low, high uint64) string {
	isNegative := (high & 0x8000000000000000) != 0
	if !isNegative {
		return uint128ToString(low, high)
	}
	result := new(big.Int).SetUint64(^high)
	result.Lsh(result, 64)
	result.Add(result, new(big.Int).SetUint64(^low))
	result.Add(result, big.NewInt(1))
	return "-" + result.String()
}

func uint128ToHexString(low, high uint64) string {
	if high == 0 {
		return fmt.Sprintf("%x", low)
	}
	return fmt.Sprintf("%x%016x", high, low)
}

func formatFloat64(v float64) string {
	s := fmt.Sprintf("%g", v)
	// Match Python's str(float) output: lowercase, no leading +.
	s = strings.ToLower(s)
	s = strings.TrimPrefix(s, "+")
	if !strings.ContainsAny(s, ".einn") {
		s += ".0"
	}
	return s
}

func formatFloat32(v float32) string {
	if math.IsInf(float64(v), 0) {
		return "inf32"
	}
	if math.IsNaN(float64(v)) {
		return "nan32"
	}
	return fmt.Sprintf("%sf32", strconv.FormatFloat(float64(v), 'g', -1, 32))
}

func formatBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// --- Helper functions ---

func (p *PrettyPrinter) deconstruct_relation_keys(msg *pb.TargetRelations) []interface{} {
	return []interface{}{msg.GetKeys(), msg.GetSyntheticKey()}
}

func (p *PrettyPrinter) deconstruct_load_errors_optional(msg *pb.TargetRelations) *pb.RelationId {
	var _t1891 interface{}
	if hasProtoField(msg, "load_errors") {
		return msg.GetLoadErrors()
	}
	_ = _t1891
	return nil
}

func (p *PrettyPrinter) deconstruct_csv_data_columns_optional(msg *pb.CSVData) []*pb.GNFColumn {
	var _t1892 interface{}
	if hasProtoField(msg, "relations") {
		return nil
	}
	_ = _t1892
	return msg.GetColumns()
}

func (p *PrettyPrinter) deconstruct_csv_data_relations_optional(msg *pb.CSVData) *pb.TargetRelations {
	var _t1893 interface{}
	if hasProtoField(msg, "relations") {
		return msg.GetRelations()
	}
	_ = _t1893
	return nil
}

func (p *PrettyPrinter) deconstruct_export_csv_output_location(msg *pb.ExportCSVConfig) []interface{} {
	return []interface{}{msg.GetPath(), msg.GetTransactionOutputName()}
}

func (p *PrettyPrinter) _make_value_int32(v int32) *pb.Value {
	_t1894 := &pb.Value{}
	_t1894.Value = &pb.Value_Int32Value{Int32Value: v}
	return _t1894
}

func (p *PrettyPrinter) _make_value_int64(v int64) *pb.Value {
	_t1895 := &pb.Value{}
	_t1895.Value = &pb.Value_IntValue{IntValue: v}
	return _t1895
}

func (p *PrettyPrinter) _make_value_float64(v float64) *pb.Value {
	_t1896 := &pb.Value{}
	_t1896.Value = &pb.Value_FloatValue{FloatValue: v}
	return _t1896
}

func (p *PrettyPrinter) _make_value_string(v string) *pb.Value {
	_t1897 := &pb.Value{}
	_t1897.Value = &pb.Value_StringValue{StringValue: v}
	return _t1897
}

func (p *PrettyPrinter) _make_value_boolean(v bool) *pb.Value {
	_t1898 := &pb.Value{}
	_t1898.Value = &pb.Value_BooleanValue{BooleanValue: v}
	return _t1898
}

func (p *PrettyPrinter) _make_value_uint128(v *pb.UInt128Value) *pb.Value {
	_t1899 := &pb.Value{}
	_t1899.Value = &pb.Value_Uint128Value{Uint128Value: v}
	return _t1899
}

func (p *PrettyPrinter) deconstruct_configure(msg *pb.Configure) [][]interface{} {
	result := [][]interface{}{}
	if msg.GetIvmConfig().GetLevel() == pb.MaintenanceLevel_MAINTENANCE_LEVEL_AUTO {
		_t1900 := p._make_value_string("auto")
		result = append(result, []interface{}{"ivm.maintenance_level", _t1900})
	} else {
		if msg.GetIvmConfig().GetLevel() == pb.MaintenanceLevel_MAINTENANCE_LEVEL_ALL {
			_t1901 := p._make_value_string("all")
			result = append(result, []interface{}{"ivm.maintenance_level", _t1901})
		} else {
			if msg.GetIvmConfig().GetLevel() == pb.MaintenanceLevel_MAINTENANCE_LEVEL_OFF {
				_t1902 := p._make_value_string("off")
				result = append(result, []interface{}{"ivm.maintenance_level", _t1902})
			}
		}
	}
	_t1903 := p._make_value_int64(msg.GetSemanticsVersion())
	result = append(result, []interface{}{"semantics_version", _t1903})
	for _, pair := range valueMapToPairs(msg.GetConfigurationValues()) {
		result = append(result, pair)
	}
	return listSort(result)
}

func (p *PrettyPrinter) deconstruct_csv_config(msg *pb.CSVConfig) [][]interface{} {
	result := [][]interface{}{}
	_t1904 := p._make_value_int32(msg.GetHeaderRow())
	result = append(result, []interface{}{"csv_header_row", _t1904})
	_t1905 := p._make_value_int64(msg.GetSkip())
	result = append(result, []interface{}{"csv_skip", _t1905})
	if msg.GetNewLine() != "" {
		_t1906 := p._make_value_string(msg.GetNewLine())
		result = append(result, []interface{}{"csv_new_line", _t1906})
	}
	_t1907 := p._make_value_string(msg.GetDelimiter())
	result = append(result, []interface{}{"csv_delimiter", _t1907})
	_t1908 := p._make_value_string(msg.GetQuotechar())
	result = append(result, []interface{}{"csv_quotechar", _t1908})
	_t1909 := p._make_value_string(msg.GetEscapechar())
	result = append(result, []interface{}{"csv_escapechar", _t1909})
	if msg.GetComment() != "" {
		_t1910 := p._make_value_string(msg.GetComment())
		result = append(result, []interface{}{"csv_comment", _t1910})
	}
	for _, missing_string := range msg.GetMissingStrings() {
		_t1911 := p._make_value_string(missing_string)
		result = append(result, []interface{}{"csv_missing_strings", _t1911})
	}
	_t1912 := p._make_value_string(msg.GetDecimalSeparator())
	result = append(result, []interface{}{"csv_decimal_separator", _t1912})
	_t1913 := p._make_value_string(msg.GetEncoding())
	result = append(result, []interface{}{"csv_encoding", _t1913})
	_t1914 := p._make_value_string(msg.GetCompression())
	result = append(result, []interface{}{"csv_compression", _t1914})
	if msg.GetPartitionSizeMb() != 0 {
		_t1915 := p._make_value_int64(msg.GetPartitionSizeMb())
		result = append(result, []interface{}{"csv_partition_size_mb", _t1915})
	}
	return listSort(result)
}

func (p *PrettyPrinter) deconstruct_csv_storage_integration_optional(msg *pb.CSVConfig) [][]interface{} {
	var _t1916 interface{}
	if !(hasProtoField(msg, "storage_integration")) {
		return nil
	}
	_ = _t1916
	si := msg.GetStorageIntegration()
	result := [][]interface{}{}
	if si.GetProvider() != "" {
		_t1917 := p._make_value_string(si.GetProvider())
		result = append(result, []interface{}{"provider", _t1917})
	}
	if si.GetAzureSasToken() != "" {
		_t1918 := p._make_value_string("***")
		result = append(result, []interface{}{"azure_sas_token", _t1918})
	}
	if si.GetS3Region() != "" {
		_t1919 := p._make_value_string(si.GetS3Region())
		result = append(result, []interface{}{"s3_region", _t1919})
	}
	if si.GetS3AccessKeyId() != "" {
		_t1920 := p._make_value_string("***")
		result = append(result, []interface{}{"s3_access_key_id", _t1920})
	}
	if si.GetS3SecretAccessKey() != "" {
		_t1921 := p._make_value_string("***")
		result = append(result, []interface{}{"s3_secret_access_key", _t1921})
	}
	return listSort(result)
}

func (p *PrettyPrinter) deconstruct_betree_info_config(msg *pb.BeTreeInfo) [][]interface{} {
	result := [][]interface{}{}
	_t1922 := p._make_value_float64(msg.GetStorageConfig().GetEpsilon())
	result = append(result, []interface{}{"betree_config_epsilon", _t1922})
	_t1923 := p._make_value_int64(msg.GetStorageConfig().GetMaxPivots())
	result = append(result, []interface{}{"betree_config_max_pivots", _t1923})
	_t1924 := p._make_value_int64(msg.GetStorageConfig().GetMaxDeltas())
	result = append(result, []interface{}{"betree_config_max_deltas", _t1924})
	_t1925 := p._make_value_int64(msg.GetStorageConfig().GetMaxLeaf())
	result = append(result, []interface{}{"betree_config_max_leaf", _t1925})
	if hasProtoField(msg.GetRelationLocator(), "root_pageid") {
		if msg.GetRelationLocator().GetRootPageid() != nil {
			_t1926 := p._make_value_uint128(msg.GetRelationLocator().GetRootPageid())
			result = append(result, []interface{}{"betree_locator_root_pageid", _t1926})
		}
	}
	if hasProtoField(msg.GetRelationLocator(), "inline_data") {
		if msg.GetRelationLocator().GetInlineData() != nil {
			_t1927 := p._make_value_string(string(msg.GetRelationLocator().GetInlineData()))
			result = append(result, []interface{}{"betree_locator_inline_data", _t1927})
		}
	}
	_t1928 := p._make_value_int64(msg.GetRelationLocator().GetElementCount())
	result = append(result, []interface{}{"betree_locator_element_count", _t1928})
	_t1929 := p._make_value_int64(msg.GetRelationLocator().GetTreeHeight())
	result = append(result, []interface{}{"betree_locator_tree_height", _t1929})
	return listSort(result)
}

func (p *PrettyPrinter) deconstruct_export_csv_config(msg *pb.ExportCSVConfig) [][]interface{} {
	result := [][]interface{}{}
	if msg.PartitionSize != nil {
		_t1930 := p._make_value_int64(*msg.PartitionSize)
		result = append(result, []interface{}{"partition_size", _t1930})
	}
	if msg.Compression != nil {
		_t1931 := p._make_value_string(*msg.Compression)
		result = append(result, []interface{}{"compression", _t1931})
	}
	if msg.SyntaxHeaderRow != nil {
		_t1932 := p._make_value_boolean(*msg.SyntaxHeaderRow)
		result = append(result, []interface{}{"syntax_header_row", _t1932})
	}
	if msg.SyntaxMissingString != nil {
		_t1933 := p._make_value_string(*msg.SyntaxMissingString)
		result = append(result, []interface{}{"syntax_missing_string", _t1933})
	}
	if msg.SyntaxDelim != nil {
		_t1934 := p._make_value_string(*msg.SyntaxDelim)
		result = append(result, []interface{}{"syntax_delim", _t1934})
	}
	if msg.SyntaxQuotechar != nil {
		_t1935 := p._make_value_string(*msg.SyntaxQuotechar)
		result = append(result, []interface{}{"syntax_quotechar", _t1935})
	}
	if msg.SyntaxEscapechar != nil {
		_t1936 := p._make_value_string(*msg.SyntaxEscapechar)
		result = append(result, []interface{}{"syntax_escapechar", _t1936})
	}
	return listSort(result)
}

func (p *PrettyPrinter) mask_secret_value(pair []interface{}) string {
	return "***"
}

func (p *PrettyPrinter) deconstruct_iceberg_catalog_config_scope_optional(msg *pb.IcebergCatalogConfig) *string {
	var _t1937 interface{}
	if *msg.Scope != "" {
		return ptr(*msg.Scope)
	}
	_ = _t1937
	return nil
}

func (p *PrettyPrinter) deconstruct_iceberg_data_columns_optional(msg *pb.IcebergData) []*pb.GNFColumn {
	var _t1938 interface{}
	if hasProtoField(msg, "relations") {
		return nil
	}
	_ = _t1938
	return msg.GetColumns()
}

func (p *PrettyPrinter) deconstruct_iceberg_data_relations_optional(msg *pb.IcebergData) *pb.TargetRelations {
	var _t1939 interface{}
	if hasProtoField(msg, "relations") {
		return msg.GetRelations()
	}
	_ = _t1939
	return nil
}

func (p *PrettyPrinter) deconstruct_iceberg_data_from_snapshot_optional(msg *pb.IcebergData) *string {
	var _t1940 interface{}
	if *msg.FromSnapshot != "" {
		return ptr(*msg.FromSnapshot)
	}
	_ = _t1940
	return nil
}

func (p *PrettyPrinter) deconstruct_iceberg_data_to_snapshot_optional(msg *pb.IcebergData) *string {
	var _t1941 interface{}
	if *msg.ToSnapshot != "" {
		return ptr(*msg.ToSnapshot)
	}
	_ = _t1941
	return nil
}

func (p *PrettyPrinter) deconstruct_export_iceberg_config_optional(msg *pb.ExportIcebergConfig) [][]interface{} {
	result := [][]interface{}{}
	if *msg.Prefix != "" {
		_t1942 := p._make_value_string(*msg.Prefix)
		result = append(result, []interface{}{"prefix", _t1942})
	}
	if *msg.TargetFileSizeBytes != 0 {
		_t1943 := p._make_value_int64(*msg.TargetFileSizeBytes)
		result = append(result, []interface{}{"target_file_size_bytes", _t1943})
	}
	if msg.GetCompression() != "" {
		_t1944 := p._make_value_string(msg.GetCompression())
		result = append(result, []interface{}{"compression", _t1944})
	}
	var _t1945 interface{}
	if int64(len(result)) == 0 {
		return nil
	}
	_ = _t1945
	return listSort(result)
}

func (p *PrettyPrinter) deconstruct_relation_id_string(msg *pb.RelationId) string {
	name := p.relationIdToString(msg)
	return *name
}

func (p *PrettyPrinter) deconstruct_relation_id_uint128(msg *pb.RelationId) *pb.UInt128Value {
	name := p.relationIdToString(msg)
	var _t1946 interface{}
	if name == nil {
		return p.relationIdToUint128(msg)
	}
	_ = _t1946
	return nil
}

func (p *PrettyPrinter) deconstruct_bindings(abs *pb.Abstraction) []interface{} {
	n := int64(len(abs.GetVars()))
	return []interface{}{abs.GetVars()[0:n], []*pb.Binding{}}
}

func (p *PrettyPrinter) deconstruct_bindings_with_arity(abs *pb.Abstraction, value_arity int64) []interface{} {
	n := int64(len(abs.GetVars()))
	key_end := (n - value_arity)
	return []interface{}{abs.GetVars()[0:key_end], abs.GetVars()[key_end:n]}
}

// --- Pretty-print methods ---

func (p *PrettyPrinter) pretty_transaction(msg *pb.Transaction) interface{} {
	flat875 := p.tryFlat(msg, func() { p.pretty_transaction(msg) })
	if flat875 != nil {
		p.write(*flat875)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1732 *pb.Configure
		if hasProtoField(_dollar_dollar, "configure") {
			_t1732 = _dollar_dollar.GetConfigure()
		}
		var _t1733 *pb.Sync
		if hasProtoField(_dollar_dollar, "sync") {
			_t1733 = _dollar_dollar.GetSync()
		}
		fields866 := []interface{}{_t1732, _t1733, _dollar_dollar.GetEpochs()}
		unwrapped_fields867 := fields866
		p.write("(")
		p.write("transaction")
		p.indentSexp()
		field868 := unwrapped_fields867[0].(*pb.Configure)
		if field868 != nil {
			p.newline()
			opt_val869 := field868
			p.pretty_configure(opt_val869)
		}
		field870 := unwrapped_fields867[1].(*pb.Sync)
		if field870 != nil {
			p.newline()
			opt_val871 := field870
			p.pretty_sync(opt_val871)
		}
		field872 := unwrapped_fields867[2].([]*pb.Epoch)
		if !(len(field872) == 0) {
			p.newline()
			for i874, elem873 := range field872 {
				if (i874 > 0) {
					p.newline()
				}
				p.pretty_epoch(elem873)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_configure(msg *pb.Configure) interface{} {
	flat878 := p.tryFlat(msg, func() { p.pretty_configure(msg) })
	if flat878 != nil {
		p.write(*flat878)
		return nil
	} else {
		_dollar_dollar := msg
		_t1734 := p.deconstruct_configure(_dollar_dollar)
		fields876 := _t1734
		unwrapped_fields877 := fields876
		p.write("(")
		p.write("configure")
		p.indentSexp()
		p.newline()
		p.pretty_config_dict(unwrapped_fields877)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_config_dict(msg [][]interface{}) interface{} {
	flat882 := p.tryFlat(msg, func() { p.pretty_config_dict(msg) })
	if flat882 != nil {
		p.write(*flat882)
		return nil
	} else {
		fields879 := msg
		p.write("{")
		p.indent()
		if !(len(fields879) == 0) {
			p.newline()
			for i881, elem880 := range fields879 {
				if (i881 > 0) {
					p.newline()
				}
				p.pretty_config_key_value(elem880)
			}
		}
		p.dedent()
		p.write("}")
	}
	return nil
}

func (p *PrettyPrinter) pretty_config_key_value(msg []interface{}) interface{} {
	flat887 := p.tryFlat(msg, func() { p.pretty_config_key_value(msg) })
	if flat887 != nil {
		p.write(*flat887)
		return nil
	} else {
		_dollar_dollar := msg
		fields883 := []interface{}{_dollar_dollar[0].(string), _dollar_dollar[1].(*pb.Value)}
		unwrapped_fields884 := fields883
		p.write(":")
		field885 := unwrapped_fields884[0].(string)
		p.write(field885)
		p.write(" ")
		field886 := unwrapped_fields884[1].(*pb.Value)
		p.pretty_raw_value(field886)
	}
	return nil
}

func (p *PrettyPrinter) pretty_raw_value(msg *pb.Value) interface{} {
	flat913 := p.tryFlat(msg, func() { p.pretty_raw_value(msg) })
	if flat913 != nil {
		p.write(*flat913)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1735 *pb.DateValue
		if hasProtoField(_dollar_dollar, "date_value") {
			_t1735 = _dollar_dollar.GetDateValue()
		}
		deconstruct_result911 := _t1735
		if deconstruct_result911 != nil {
			unwrapped912 := deconstruct_result911
			p.pretty_raw_date(unwrapped912)
		} else {
			_dollar_dollar := msg
			var _t1736 *pb.DateTimeValue
			if hasProtoField(_dollar_dollar, "datetime_value") {
				_t1736 = _dollar_dollar.GetDatetimeValue()
			}
			deconstruct_result909 := _t1736
			if deconstruct_result909 != nil {
				unwrapped910 := deconstruct_result909
				p.pretty_raw_datetime(unwrapped910)
			} else {
				_dollar_dollar := msg
				var _t1737 *string
				if hasProtoField(_dollar_dollar, "string_value") {
					_t1737 = ptr(_dollar_dollar.GetStringValue())
				}
				deconstruct_result907 := _t1737
				if deconstruct_result907 != nil {
					unwrapped908 := *deconstruct_result907
					p.write(p.formatStringValue(unwrapped908))
				} else {
					_dollar_dollar := msg
					var _t1738 *int32
					if hasProtoField(_dollar_dollar, "int32_value") {
						_t1738 = ptr(_dollar_dollar.GetInt32Value())
					}
					deconstruct_result905 := _t1738
					if deconstruct_result905 != nil {
						unwrapped906 := *deconstruct_result905
						p.write(fmt.Sprintf("%di32", unwrapped906))
					} else {
						_dollar_dollar := msg
						var _t1739 *int64
						if hasProtoField(_dollar_dollar, "int_value") {
							_t1739 = ptr(_dollar_dollar.GetIntValue())
						}
						deconstruct_result903 := _t1739
						if deconstruct_result903 != nil {
							unwrapped904 := *deconstruct_result903
							p.write(fmt.Sprintf("%d", unwrapped904))
						} else {
							_dollar_dollar := msg
							var _t1740 *float32
							if hasProtoField(_dollar_dollar, "float32_value") {
								_t1740 = ptr(_dollar_dollar.GetFloat32Value())
							}
							deconstruct_result901 := _t1740
							if deconstruct_result901 != nil {
								unwrapped902 := *deconstruct_result901
								p.write(formatFloat32(unwrapped902))
							} else {
								_dollar_dollar := msg
								var _t1741 *float64
								if hasProtoField(_dollar_dollar, "float_value") {
									_t1741 = ptr(_dollar_dollar.GetFloatValue())
								}
								deconstruct_result899 := _t1741
								if deconstruct_result899 != nil {
									unwrapped900 := *deconstruct_result899
									p.write(formatFloat64(unwrapped900))
								} else {
									_dollar_dollar := msg
									var _t1742 *uint32
									if hasProtoField(_dollar_dollar, "uint32_value") {
										_t1742 = ptr(_dollar_dollar.GetUint32Value())
									}
									deconstruct_result897 := _t1742
									if deconstruct_result897 != nil {
										unwrapped898 := *deconstruct_result897
										p.write(fmt.Sprintf("%du32", unwrapped898))
									} else {
										_dollar_dollar := msg
										var _t1743 *pb.UInt128Value
										if hasProtoField(_dollar_dollar, "uint128_value") {
											_t1743 = _dollar_dollar.GetUint128Value()
										}
										deconstruct_result895 := _t1743
										if deconstruct_result895 != nil {
											unwrapped896 := deconstruct_result895
											p.write(p.formatUint128(unwrapped896))
										} else {
											_dollar_dollar := msg
											var _t1744 *pb.Int128Value
											if hasProtoField(_dollar_dollar, "int128_value") {
												_t1744 = _dollar_dollar.GetInt128Value()
											}
											deconstruct_result893 := _t1744
											if deconstruct_result893 != nil {
												unwrapped894 := deconstruct_result893
												p.write(p.formatInt128(unwrapped894))
											} else {
												_dollar_dollar := msg
												var _t1745 *pb.DecimalValue
												if hasProtoField(_dollar_dollar, "decimal_value") {
													_t1745 = _dollar_dollar.GetDecimalValue()
												}
												deconstruct_result891 := _t1745
												if deconstruct_result891 != nil {
													unwrapped892 := deconstruct_result891
													p.write(p.formatDecimal(unwrapped892))
												} else {
													_dollar_dollar := msg
													var _t1746 *bool
													if hasProtoField(_dollar_dollar, "boolean_value") {
														_t1746 = ptr(_dollar_dollar.GetBooleanValue())
													}
													deconstruct_result889 := _t1746
													if deconstruct_result889 != nil {
														unwrapped890 := *deconstruct_result889
														p.pretty_boolean_value(unwrapped890)
													} else {
														fields888 := msg
														_ = fields888
														p.write("missing")
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_raw_date(msg *pb.DateValue) interface{} {
	flat919 := p.tryFlat(msg, func() { p.pretty_raw_date(msg) })
	if flat919 != nil {
		p.write(*flat919)
		return nil
	} else {
		_dollar_dollar := msg
		fields914 := []interface{}{int64(_dollar_dollar.GetYear()), int64(_dollar_dollar.GetMonth()), int64(_dollar_dollar.GetDay())}
		unwrapped_fields915 := fields914
		p.write("(")
		p.write("date")
		p.indentSexp()
		p.newline()
		field916 := unwrapped_fields915[0].(int64)
		p.write(fmt.Sprintf("%d", field916))
		p.newline()
		field917 := unwrapped_fields915[1].(int64)
		p.write(fmt.Sprintf("%d", field917))
		p.newline()
		field918 := unwrapped_fields915[2].(int64)
		p.write(fmt.Sprintf("%d", field918))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_raw_datetime(msg *pb.DateTimeValue) interface{} {
	flat930 := p.tryFlat(msg, func() { p.pretty_raw_datetime(msg) })
	if flat930 != nil {
		p.write(*flat930)
		return nil
	} else {
		_dollar_dollar := msg
		fields920 := []interface{}{int64(_dollar_dollar.GetYear()), int64(_dollar_dollar.GetMonth()), int64(_dollar_dollar.GetDay()), int64(_dollar_dollar.GetHour()), int64(_dollar_dollar.GetMinute()), int64(_dollar_dollar.GetSecond()), ptr(int64(_dollar_dollar.GetMicrosecond()))}
		unwrapped_fields921 := fields920
		p.write("(")
		p.write("datetime")
		p.indentSexp()
		p.newline()
		field922 := unwrapped_fields921[0].(int64)
		p.write(fmt.Sprintf("%d", field922))
		p.newline()
		field923 := unwrapped_fields921[1].(int64)
		p.write(fmt.Sprintf("%d", field923))
		p.newline()
		field924 := unwrapped_fields921[2].(int64)
		p.write(fmt.Sprintf("%d", field924))
		p.newline()
		field925 := unwrapped_fields921[3].(int64)
		p.write(fmt.Sprintf("%d", field925))
		p.newline()
		field926 := unwrapped_fields921[4].(int64)
		p.write(fmt.Sprintf("%d", field926))
		p.newline()
		field927 := unwrapped_fields921[5].(int64)
		p.write(fmt.Sprintf("%d", field927))
		field928 := unwrapped_fields921[6].(*int64)
		if field928 != nil {
			p.newline()
			opt_val929 := *field928
			p.write(fmt.Sprintf("%d", opt_val929))
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_boolean_value(msg bool) interface{} {
	_dollar_dollar := msg
	var _t1747 []interface{}
	if _dollar_dollar {
		_t1747 = []interface{}{}
	}
	deconstruct_result933 := _t1747
	if deconstruct_result933 != nil {
		unwrapped934 := deconstruct_result933
		_ = unwrapped934
		p.write("true")
	} else {
		_dollar_dollar := msg
		var _t1748 []interface{}
		if !(_dollar_dollar) {
			_t1748 = []interface{}{}
		}
		deconstruct_result931 := _t1748
		if deconstruct_result931 != nil {
			unwrapped932 := deconstruct_result931
			_ = unwrapped932
			p.write("false")
		} else {
			panic(ParseError{msg: "No matching rule for boolean_value"})
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_sync(msg *pb.Sync) interface{} {
	flat939 := p.tryFlat(msg, func() { p.pretty_sync(msg) })
	if flat939 != nil {
		p.write(*flat939)
		return nil
	} else {
		_dollar_dollar := msg
		fields935 := _dollar_dollar.GetFragments()
		unwrapped_fields936 := fields935
		p.write("(")
		p.write("sync")
		p.indentSexp()
		if !(len(unwrapped_fields936) == 0) {
			p.newline()
			for i938, elem937 := range unwrapped_fields936 {
				if (i938 > 0) {
					p.newline()
				}
				p.pretty_fragment_id(elem937)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_fragment_id(msg *pb.FragmentId) interface{} {
	flat942 := p.tryFlat(msg, func() { p.pretty_fragment_id(msg) })
	if flat942 != nil {
		p.write(*flat942)
		return nil
	} else {
		_dollar_dollar := msg
		fields940 := p.fragmentIdToString(_dollar_dollar)
		unwrapped_fields941 := fields940
		p.write(":")
		p.write(unwrapped_fields941)
	}
	return nil
}

func (p *PrettyPrinter) pretty_epoch(msg *pb.Epoch) interface{} {
	flat949 := p.tryFlat(msg, func() { p.pretty_epoch(msg) })
	if flat949 != nil {
		p.write(*flat949)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1749 []*pb.Write
		if !(len(_dollar_dollar.GetWrites()) == 0) {
			_t1749 = _dollar_dollar.GetWrites()
		}
		var _t1750 []*pb.Read
		if !(len(_dollar_dollar.GetReads()) == 0) {
			_t1750 = _dollar_dollar.GetReads()
		}
		fields943 := []interface{}{_t1749, _t1750}
		unwrapped_fields944 := fields943
		p.write("(")
		p.write("epoch")
		p.indentSexp()
		field945 := unwrapped_fields944[0].([]*pb.Write)
		if field945 != nil {
			p.newline()
			opt_val946 := field945
			p.pretty_epoch_writes(opt_val946)
		}
		field947 := unwrapped_fields944[1].([]*pb.Read)
		if field947 != nil {
			p.newline()
			opt_val948 := field947
			p.pretty_epoch_reads(opt_val948)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_epoch_writes(msg []*pb.Write) interface{} {
	flat953 := p.tryFlat(msg, func() { p.pretty_epoch_writes(msg) })
	if flat953 != nil {
		p.write(*flat953)
		return nil
	} else {
		fields950 := msg
		p.write("(")
		p.write("writes")
		p.indentSexp()
		if !(len(fields950) == 0) {
			p.newline()
			for i952, elem951 := range fields950 {
				if (i952 > 0) {
					p.newline()
				}
				p.pretty_write(elem951)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_write(msg *pb.Write) interface{} {
	flat962 := p.tryFlat(msg, func() { p.pretty_write(msg) })
	if flat962 != nil {
		p.write(*flat962)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1751 *pb.Define
		if hasProtoField(_dollar_dollar, "define") {
			_t1751 = _dollar_dollar.GetDefine()
		}
		deconstruct_result960 := _t1751
		if deconstruct_result960 != nil {
			unwrapped961 := deconstruct_result960
			p.pretty_define(unwrapped961)
		} else {
			_dollar_dollar := msg
			var _t1752 *pb.Undefine
			if hasProtoField(_dollar_dollar, "undefine") {
				_t1752 = _dollar_dollar.GetUndefine()
			}
			deconstruct_result958 := _t1752
			if deconstruct_result958 != nil {
				unwrapped959 := deconstruct_result958
				p.pretty_undefine(unwrapped959)
			} else {
				_dollar_dollar := msg
				var _t1753 *pb.Context
				if hasProtoField(_dollar_dollar, "context") {
					_t1753 = _dollar_dollar.GetContext()
				}
				deconstruct_result956 := _t1753
				if deconstruct_result956 != nil {
					unwrapped957 := deconstruct_result956
					p.pretty_context(unwrapped957)
				} else {
					_dollar_dollar := msg
					var _t1754 *pb.Snapshot
					if hasProtoField(_dollar_dollar, "snapshot") {
						_t1754 = _dollar_dollar.GetSnapshot()
					}
					deconstruct_result954 := _t1754
					if deconstruct_result954 != nil {
						unwrapped955 := deconstruct_result954
						p.pretty_snapshot(unwrapped955)
					} else {
						panic(ParseError{msg: "No matching rule for write"})
					}
				}
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_define(msg *pb.Define) interface{} {
	flat965 := p.tryFlat(msg, func() { p.pretty_define(msg) })
	if flat965 != nil {
		p.write(*flat965)
		return nil
	} else {
		_dollar_dollar := msg
		fields963 := _dollar_dollar.GetFragment()
		unwrapped_fields964 := fields963
		p.write("(")
		p.write("define")
		p.indentSexp()
		p.newline()
		p.pretty_fragment(unwrapped_fields964)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_fragment(msg *pb.Fragment) interface{} {
	flat972 := p.tryFlat(msg, func() { p.pretty_fragment(msg) })
	if flat972 != nil {
		p.write(*flat972)
		return nil
	} else {
		_dollar_dollar := msg
		p.startPrettyFragment(_dollar_dollar)
		fields966 := []interface{}{_dollar_dollar.GetId(), _dollar_dollar.GetDeclarations()}
		unwrapped_fields967 := fields966
		p.write("(")
		p.write("fragment")
		p.indentSexp()
		p.newline()
		field968 := unwrapped_fields967[0].(*pb.FragmentId)
		p.pretty_new_fragment_id(field968)
		field969 := unwrapped_fields967[1].([]*pb.Declaration)
		if !(len(field969) == 0) {
			p.newline()
			for i971, elem970 := range field969 {
				if (i971 > 0) {
					p.newline()
				}
				p.pretty_declaration(elem970)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_new_fragment_id(msg *pb.FragmentId) interface{} {
	flat974 := p.tryFlat(msg, func() { p.pretty_new_fragment_id(msg) })
	if flat974 != nil {
		p.write(*flat974)
		return nil
	} else {
		fields973 := msg
		p.pretty_fragment_id(fields973)
	}
	return nil
}

func (p *PrettyPrinter) pretty_declaration(msg *pb.Declaration) interface{} {
	flat983 := p.tryFlat(msg, func() { p.pretty_declaration(msg) })
	if flat983 != nil {
		p.write(*flat983)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1755 *pb.Def
		if hasProtoField(_dollar_dollar, "def") {
			_t1755 = _dollar_dollar.GetDef()
		}
		deconstruct_result981 := _t1755
		if deconstruct_result981 != nil {
			unwrapped982 := deconstruct_result981
			p.pretty_def(unwrapped982)
		} else {
			_dollar_dollar := msg
			var _t1756 *pb.Algorithm
			if hasProtoField(_dollar_dollar, "algorithm") {
				_t1756 = _dollar_dollar.GetAlgorithm()
			}
			deconstruct_result979 := _t1756
			if deconstruct_result979 != nil {
				unwrapped980 := deconstruct_result979
				p.pretty_algorithm(unwrapped980)
			} else {
				_dollar_dollar := msg
				var _t1757 *pb.Constraint
				if hasProtoField(_dollar_dollar, "constraint") {
					_t1757 = _dollar_dollar.GetConstraint()
				}
				deconstruct_result977 := _t1757
				if deconstruct_result977 != nil {
					unwrapped978 := deconstruct_result977
					p.pretty_constraint(unwrapped978)
				} else {
					_dollar_dollar := msg
					var _t1758 *pb.Data
					if hasProtoField(_dollar_dollar, "data") {
						_t1758 = _dollar_dollar.GetData()
					}
					deconstruct_result975 := _t1758
					if deconstruct_result975 != nil {
						unwrapped976 := deconstruct_result975
						p.pretty_data(unwrapped976)
					} else {
						panic(ParseError{msg: "No matching rule for declaration"})
					}
				}
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_def(msg *pb.Def) interface{} {
	flat990 := p.tryFlat(msg, func() { p.pretty_def(msg) })
	if flat990 != nil {
		p.write(*flat990)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1759 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1759 = _dollar_dollar.GetAttrs()
		}
		fields984 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetBody(), _t1759}
		unwrapped_fields985 := fields984
		p.write("(")
		p.write("def")
		p.indentSexp()
		p.newline()
		field986 := unwrapped_fields985[0].(*pb.RelationId)
		p.pretty_relation_id(field986)
		p.newline()
		field987 := unwrapped_fields985[1].(*pb.Abstraction)
		p.pretty_abstraction(field987)
		field988 := unwrapped_fields985[2].([]*pb.Attribute)
		if field988 != nil {
			p.newline()
			opt_val989 := field988
			p.pretty_attrs(opt_val989)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_relation_id(msg *pb.RelationId) interface{} {
	flat995 := p.tryFlat(msg, func() { p.pretty_relation_id(msg) })
	if flat995 != nil {
		p.write(*flat995)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1760 *string
		if p.relationIdToString(_dollar_dollar) != nil {
			_t1761 := p.deconstruct_relation_id_string(_dollar_dollar)
			_t1760 = ptr(_t1761)
		}
		deconstruct_result993 := _t1760
		if deconstruct_result993 != nil {
			unwrapped994 := *deconstruct_result993
			p.write(":")
			p.write(unwrapped994)
		} else {
			_dollar_dollar := msg
			_t1762 := p.deconstruct_relation_id_uint128(_dollar_dollar)
			deconstruct_result991 := _t1762
			if deconstruct_result991 != nil {
				unwrapped992 := deconstruct_result991
				p.write(p.formatUint128(unwrapped992))
			} else {
				panic(ParseError{msg: "No matching rule for relation_id"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_abstraction(msg *pb.Abstraction) interface{} {
	flat1000 := p.tryFlat(msg, func() { p.pretty_abstraction(msg) })
	if flat1000 != nil {
		p.write(*flat1000)
		return nil
	} else {
		_dollar_dollar := msg
		_t1763 := p.deconstruct_bindings(_dollar_dollar)
		fields996 := []interface{}{_t1763, _dollar_dollar.GetValue()}
		unwrapped_fields997 := fields996
		p.write("(")
		p.indent()
		field998 := unwrapped_fields997[0].([]interface{})
		p.pretty_bindings(field998)
		p.newline()
		field999 := unwrapped_fields997[1].(*pb.Formula)
		p.pretty_formula(field999)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_bindings(msg []interface{}) interface{} {
	flat1008 := p.tryFlat(msg, func() { p.pretty_bindings(msg) })
	if flat1008 != nil {
		p.write(*flat1008)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1764 []*pb.Binding
		if !(len(_dollar_dollar[1].([]*pb.Binding)) == 0) {
			_t1764 = _dollar_dollar[1].([]*pb.Binding)
		}
		fields1001 := []interface{}{_dollar_dollar[0].([]*pb.Binding), _t1764}
		unwrapped_fields1002 := fields1001
		p.write("[")
		p.indent()
		field1003 := unwrapped_fields1002[0].([]*pb.Binding)
		for i1005, elem1004 := range field1003 {
			if (i1005 > 0) {
				p.newline()
			}
			p.pretty_binding(elem1004)
		}
		field1006 := unwrapped_fields1002[1].([]*pb.Binding)
		if field1006 != nil {
			p.newline()
			opt_val1007 := field1006
			p.pretty_value_bindings(opt_val1007)
		}
		p.dedent()
		p.write("]")
	}
	return nil
}

func (p *PrettyPrinter) pretty_binding(msg *pb.Binding) interface{} {
	flat1013 := p.tryFlat(msg, func() { p.pretty_binding(msg) })
	if flat1013 != nil {
		p.write(*flat1013)
		return nil
	} else {
		_dollar_dollar := msg
		fields1009 := []interface{}{_dollar_dollar.GetVar().GetName(), _dollar_dollar.GetType()}
		unwrapped_fields1010 := fields1009
		field1011 := unwrapped_fields1010[0].(string)
		p.write(field1011)
		p.write("::")
		field1012 := unwrapped_fields1010[1].(*pb.Type)
		p.pretty_type(field1012)
	}
	return nil
}

func (p *PrettyPrinter) pretty_type(msg *pb.Type) interface{} {
	flat1044 := p.tryFlat(msg, func() { p.pretty_type(msg) })
	if flat1044 != nil {
		p.write(*flat1044)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1765 *pb.UnspecifiedType
		if hasProtoField(_dollar_dollar, "unspecified_type") {
			_t1765 = _dollar_dollar.GetUnspecifiedType()
		}
		deconstruct_result1042 := _t1765
		if deconstruct_result1042 != nil {
			unwrapped1043 := deconstruct_result1042
			p.pretty_unspecified_type(unwrapped1043)
		} else {
			_dollar_dollar := msg
			var _t1766 *pb.StringType
			if hasProtoField(_dollar_dollar, "string_type") {
				_t1766 = _dollar_dollar.GetStringType()
			}
			deconstruct_result1040 := _t1766
			if deconstruct_result1040 != nil {
				unwrapped1041 := deconstruct_result1040
				p.pretty_string_type(unwrapped1041)
			} else {
				_dollar_dollar := msg
				var _t1767 *pb.IntType
				if hasProtoField(_dollar_dollar, "int_type") {
					_t1767 = _dollar_dollar.GetIntType()
				}
				deconstruct_result1038 := _t1767
				if deconstruct_result1038 != nil {
					unwrapped1039 := deconstruct_result1038
					p.pretty_int_type(unwrapped1039)
				} else {
					_dollar_dollar := msg
					var _t1768 *pb.FloatType
					if hasProtoField(_dollar_dollar, "float_type") {
						_t1768 = _dollar_dollar.GetFloatType()
					}
					deconstruct_result1036 := _t1768
					if deconstruct_result1036 != nil {
						unwrapped1037 := deconstruct_result1036
						p.pretty_float_type(unwrapped1037)
					} else {
						_dollar_dollar := msg
						var _t1769 *pb.UInt128Type
						if hasProtoField(_dollar_dollar, "uint128_type") {
							_t1769 = _dollar_dollar.GetUint128Type()
						}
						deconstruct_result1034 := _t1769
						if deconstruct_result1034 != nil {
							unwrapped1035 := deconstruct_result1034
							p.pretty_uint128_type(unwrapped1035)
						} else {
							_dollar_dollar := msg
							var _t1770 *pb.Int128Type
							if hasProtoField(_dollar_dollar, "int128_type") {
								_t1770 = _dollar_dollar.GetInt128Type()
							}
							deconstruct_result1032 := _t1770
							if deconstruct_result1032 != nil {
								unwrapped1033 := deconstruct_result1032
								p.pretty_int128_type(unwrapped1033)
							} else {
								_dollar_dollar := msg
								var _t1771 *pb.DateType
								if hasProtoField(_dollar_dollar, "date_type") {
									_t1771 = _dollar_dollar.GetDateType()
								}
								deconstruct_result1030 := _t1771
								if deconstruct_result1030 != nil {
									unwrapped1031 := deconstruct_result1030
									p.pretty_date_type(unwrapped1031)
								} else {
									_dollar_dollar := msg
									var _t1772 *pb.DateTimeType
									if hasProtoField(_dollar_dollar, "datetime_type") {
										_t1772 = _dollar_dollar.GetDatetimeType()
									}
									deconstruct_result1028 := _t1772
									if deconstruct_result1028 != nil {
										unwrapped1029 := deconstruct_result1028
										p.pretty_datetime_type(unwrapped1029)
									} else {
										_dollar_dollar := msg
										var _t1773 *pb.MissingType
										if hasProtoField(_dollar_dollar, "missing_type") {
											_t1773 = _dollar_dollar.GetMissingType()
										}
										deconstruct_result1026 := _t1773
										if deconstruct_result1026 != nil {
											unwrapped1027 := deconstruct_result1026
											p.pretty_missing_type(unwrapped1027)
										} else {
											_dollar_dollar := msg
											var _t1774 *pb.DecimalType
											if hasProtoField(_dollar_dollar, "decimal_type") {
												_t1774 = _dollar_dollar.GetDecimalType()
											}
											deconstruct_result1024 := _t1774
											if deconstruct_result1024 != nil {
												unwrapped1025 := deconstruct_result1024
												p.pretty_decimal_type(unwrapped1025)
											} else {
												_dollar_dollar := msg
												var _t1775 *pb.BooleanType
												if hasProtoField(_dollar_dollar, "boolean_type") {
													_t1775 = _dollar_dollar.GetBooleanType()
												}
												deconstruct_result1022 := _t1775
												if deconstruct_result1022 != nil {
													unwrapped1023 := deconstruct_result1022
													p.pretty_boolean_type(unwrapped1023)
												} else {
													_dollar_dollar := msg
													var _t1776 *pb.Int32Type
													if hasProtoField(_dollar_dollar, "int32_type") {
														_t1776 = _dollar_dollar.GetInt32Type()
													}
													deconstruct_result1020 := _t1776
													if deconstruct_result1020 != nil {
														unwrapped1021 := deconstruct_result1020
														p.pretty_int32_type(unwrapped1021)
													} else {
														_dollar_dollar := msg
														var _t1777 *pb.Float32Type
														if hasProtoField(_dollar_dollar, "float32_type") {
															_t1777 = _dollar_dollar.GetFloat32Type()
														}
														deconstruct_result1018 := _t1777
														if deconstruct_result1018 != nil {
															unwrapped1019 := deconstruct_result1018
															p.pretty_float32_type(unwrapped1019)
														} else {
															_dollar_dollar := msg
															var _t1778 *pb.UInt32Type
															if hasProtoField(_dollar_dollar, "uint32_type") {
																_t1778 = _dollar_dollar.GetUint32Type()
															}
															deconstruct_result1016 := _t1778
															if deconstruct_result1016 != nil {
																unwrapped1017 := deconstruct_result1016
																p.pretty_uint32_type(unwrapped1017)
															} else {
																_dollar_dollar := msg
																var _t1779 *pb.FixedType
																if hasProtoField(_dollar_dollar, "fixed_type") {
																	_t1779 = _dollar_dollar.GetFixedType()
																}
																deconstruct_result1014 := _t1779
																if deconstruct_result1014 != nil {
																	unwrapped1015 := deconstruct_result1014
																	p.pretty_fixed_type(unwrapped1015)
																} else {
																	panic(ParseError{msg: "No matching rule for type"})
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_unspecified_type(msg *pb.UnspecifiedType) interface{} {
	fields1045 := msg
	_ = fields1045
	p.write("UNKNOWN")
	return nil
}

func (p *PrettyPrinter) pretty_string_type(msg *pb.StringType) interface{} {
	fields1046 := msg
	_ = fields1046
	p.write("STRING")
	return nil
}

func (p *PrettyPrinter) pretty_int_type(msg *pb.IntType) interface{} {
	fields1047 := msg
	_ = fields1047
	p.write("INT")
	return nil
}

func (p *PrettyPrinter) pretty_float_type(msg *pb.FloatType) interface{} {
	fields1048 := msg
	_ = fields1048
	p.write("FLOAT")
	return nil
}

func (p *PrettyPrinter) pretty_uint128_type(msg *pb.UInt128Type) interface{} {
	fields1049 := msg
	_ = fields1049
	p.write("UINT128")
	return nil
}

func (p *PrettyPrinter) pretty_int128_type(msg *pb.Int128Type) interface{} {
	fields1050 := msg
	_ = fields1050
	p.write("INT128")
	return nil
}

func (p *PrettyPrinter) pretty_date_type(msg *pb.DateType) interface{} {
	fields1051 := msg
	_ = fields1051
	p.write("DATE")
	return nil
}

func (p *PrettyPrinter) pretty_datetime_type(msg *pb.DateTimeType) interface{} {
	fields1052 := msg
	_ = fields1052
	p.write("DATETIME")
	return nil
}

func (p *PrettyPrinter) pretty_missing_type(msg *pb.MissingType) interface{} {
	fields1053 := msg
	_ = fields1053
	p.write("MISSING")
	return nil
}

func (p *PrettyPrinter) pretty_decimal_type(msg *pb.DecimalType) interface{} {
	flat1058 := p.tryFlat(msg, func() { p.pretty_decimal_type(msg) })
	if flat1058 != nil {
		p.write(*flat1058)
		return nil
	} else {
		_dollar_dollar := msg
		fields1054 := []interface{}{int64(_dollar_dollar.GetPrecision()), int64(_dollar_dollar.GetScale())}
		unwrapped_fields1055 := fields1054
		p.write("(")
		p.write("DECIMAL")
		p.indentSexp()
		p.newline()
		field1056 := unwrapped_fields1055[0].(int64)
		p.write(fmt.Sprintf("%d", field1056))
		p.newline()
		field1057 := unwrapped_fields1055[1].(int64)
		p.write(fmt.Sprintf("%d", field1057))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_boolean_type(msg *pb.BooleanType) interface{} {
	fields1059 := msg
	_ = fields1059
	p.write("BOOLEAN")
	return nil
}

func (p *PrettyPrinter) pretty_int32_type(msg *pb.Int32Type) interface{} {
	fields1060 := msg
	_ = fields1060
	p.write("INT32")
	return nil
}

func (p *PrettyPrinter) pretty_float32_type(msg *pb.Float32Type) interface{} {
	fields1061 := msg
	_ = fields1061
	p.write("FLOAT32")
	return nil
}

func (p *PrettyPrinter) pretty_uint32_type(msg *pb.UInt32Type) interface{} {
	fields1062 := msg
	_ = fields1062
	p.write("UINT32")
	return nil
}

func (p *PrettyPrinter) pretty_fixed_type(msg *pb.FixedType) interface{} {
	flat1065 := p.tryFlat(msg, func() { p.pretty_fixed_type(msg) })
	if flat1065 != nil {
		p.write(*flat1065)
		return nil
	} else {
		_dollar_dollar := msg
		fields1063 := int64(_dollar_dollar.GetLength())
		unwrapped_fields1064 := fields1063
		p.write("(")
		p.write("FIXED")
		p.indentSexp()
		p.newline()
		p.write(fmt.Sprintf("%d", unwrapped_fields1064))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_value_bindings(msg []*pb.Binding) interface{} {
	flat1069 := p.tryFlat(msg, func() { p.pretty_value_bindings(msg) })
	if flat1069 != nil {
		p.write(*flat1069)
		return nil
	} else {
		fields1066 := msg
		p.write("|")
		if !(len(fields1066) == 0) {
			p.write(" ")
			for i1068, elem1067 := range fields1066 {
				if (i1068 > 0) {
					p.newline()
				}
				p.pretty_binding(elem1067)
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_formula(msg *pb.Formula) interface{} {
	flat1096 := p.tryFlat(msg, func() { p.pretty_formula(msg) })
	if flat1096 != nil {
		p.write(*flat1096)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1780 *pb.Conjunction
		if (hasProtoField(_dollar_dollar, "conjunction") && len(_dollar_dollar.GetConjunction().GetArgs()) == 0) {
			_t1780 = _dollar_dollar.GetConjunction()
		}
		deconstruct_result1094 := _t1780
		if deconstruct_result1094 != nil {
			unwrapped1095 := deconstruct_result1094
			p.pretty_true(unwrapped1095)
		} else {
			_dollar_dollar := msg
			var _t1781 *pb.Disjunction
			if (hasProtoField(_dollar_dollar, "disjunction") && len(_dollar_dollar.GetDisjunction().GetArgs()) == 0) {
				_t1781 = _dollar_dollar.GetDisjunction()
			}
			deconstruct_result1092 := _t1781
			if deconstruct_result1092 != nil {
				unwrapped1093 := deconstruct_result1092
				p.pretty_false(unwrapped1093)
			} else {
				_dollar_dollar := msg
				var _t1782 *pb.Exists
				if hasProtoField(_dollar_dollar, "exists") {
					_t1782 = _dollar_dollar.GetExists()
				}
				deconstruct_result1090 := _t1782
				if deconstruct_result1090 != nil {
					unwrapped1091 := deconstruct_result1090
					p.pretty_exists(unwrapped1091)
				} else {
					_dollar_dollar := msg
					var _t1783 *pb.Reduce
					if hasProtoField(_dollar_dollar, "reduce") {
						_t1783 = _dollar_dollar.GetReduce()
					}
					deconstruct_result1088 := _t1783
					if deconstruct_result1088 != nil {
						unwrapped1089 := deconstruct_result1088
						p.pretty_reduce(unwrapped1089)
					} else {
						_dollar_dollar := msg
						var _t1784 *pb.Conjunction
						if (hasProtoField(_dollar_dollar, "conjunction") && !(len(_dollar_dollar.GetConjunction().GetArgs()) == 0)) {
							_t1784 = _dollar_dollar.GetConjunction()
						}
						deconstruct_result1086 := _t1784
						if deconstruct_result1086 != nil {
							unwrapped1087 := deconstruct_result1086
							p.pretty_conjunction(unwrapped1087)
						} else {
							_dollar_dollar := msg
							var _t1785 *pb.Disjunction
							if (hasProtoField(_dollar_dollar, "disjunction") && !(len(_dollar_dollar.GetDisjunction().GetArgs()) == 0)) {
								_t1785 = _dollar_dollar.GetDisjunction()
							}
							deconstruct_result1084 := _t1785
							if deconstruct_result1084 != nil {
								unwrapped1085 := deconstruct_result1084
								p.pretty_disjunction(unwrapped1085)
							} else {
								_dollar_dollar := msg
								var _t1786 *pb.Not
								if hasProtoField(_dollar_dollar, "not") {
									_t1786 = _dollar_dollar.GetNot()
								}
								deconstruct_result1082 := _t1786
								if deconstruct_result1082 != nil {
									unwrapped1083 := deconstruct_result1082
									p.pretty_not(unwrapped1083)
								} else {
									_dollar_dollar := msg
									var _t1787 *pb.FFI
									if hasProtoField(_dollar_dollar, "ffi") {
										_t1787 = _dollar_dollar.GetFfi()
									}
									deconstruct_result1080 := _t1787
									if deconstruct_result1080 != nil {
										unwrapped1081 := deconstruct_result1080
										p.pretty_ffi(unwrapped1081)
									} else {
										_dollar_dollar := msg
										var _t1788 *pb.Atom
										if hasProtoField(_dollar_dollar, "atom") {
											_t1788 = _dollar_dollar.GetAtom()
										}
										deconstruct_result1078 := _t1788
										if deconstruct_result1078 != nil {
											unwrapped1079 := deconstruct_result1078
											p.pretty_atom(unwrapped1079)
										} else {
											_dollar_dollar := msg
											var _t1789 *pb.Pragma
											if hasProtoField(_dollar_dollar, "pragma") {
												_t1789 = _dollar_dollar.GetPragma()
											}
											deconstruct_result1076 := _t1789
											if deconstruct_result1076 != nil {
												unwrapped1077 := deconstruct_result1076
												p.pretty_pragma(unwrapped1077)
											} else {
												_dollar_dollar := msg
												var _t1790 *pb.Primitive
												if hasProtoField(_dollar_dollar, "primitive") {
													_t1790 = _dollar_dollar.GetPrimitive()
												}
												deconstruct_result1074 := _t1790
												if deconstruct_result1074 != nil {
													unwrapped1075 := deconstruct_result1074
													p.pretty_primitive(unwrapped1075)
												} else {
													_dollar_dollar := msg
													var _t1791 *pb.RelAtom
													if hasProtoField(_dollar_dollar, "rel_atom") {
														_t1791 = _dollar_dollar.GetRelAtom()
													}
													deconstruct_result1072 := _t1791
													if deconstruct_result1072 != nil {
														unwrapped1073 := deconstruct_result1072
														p.pretty_rel_atom(unwrapped1073)
													} else {
														_dollar_dollar := msg
														var _t1792 *pb.Cast
														if hasProtoField(_dollar_dollar, "cast") {
															_t1792 = _dollar_dollar.GetCast()
														}
														deconstruct_result1070 := _t1792
														if deconstruct_result1070 != nil {
															unwrapped1071 := deconstruct_result1070
															p.pretty_cast(unwrapped1071)
														} else {
															panic(ParseError{msg: "No matching rule for formula"})
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_true(msg *pb.Conjunction) interface{} {
	fields1097 := msg
	_ = fields1097
	p.write("(")
	p.write("true")
	p.write(")")
	return nil
}

func (p *PrettyPrinter) pretty_false(msg *pb.Disjunction) interface{} {
	fields1098 := msg
	_ = fields1098
	p.write("(")
	p.write("false")
	p.write(")")
	return nil
}

func (p *PrettyPrinter) pretty_exists(msg *pb.Exists) interface{} {
	flat1103 := p.tryFlat(msg, func() { p.pretty_exists(msg) })
	if flat1103 != nil {
		p.write(*flat1103)
		return nil
	} else {
		_dollar_dollar := msg
		_t1793 := p.deconstruct_bindings(_dollar_dollar.GetBody())
		fields1099 := []interface{}{_t1793, _dollar_dollar.GetBody().GetValue()}
		unwrapped_fields1100 := fields1099
		p.write("(")
		p.write("exists")
		p.indentSexp()
		p.newline()
		field1101 := unwrapped_fields1100[0].([]interface{})
		p.pretty_bindings(field1101)
		p.newline()
		field1102 := unwrapped_fields1100[1].(*pb.Formula)
		p.pretty_formula(field1102)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_reduce(msg *pb.Reduce) interface{} {
	flat1109 := p.tryFlat(msg, func() { p.pretty_reduce(msg) })
	if flat1109 != nil {
		p.write(*flat1109)
		return nil
	} else {
		_dollar_dollar := msg
		fields1104 := []interface{}{_dollar_dollar.GetOp(), _dollar_dollar.GetBody(), _dollar_dollar.GetTerms()}
		unwrapped_fields1105 := fields1104
		p.write("(")
		p.write("reduce")
		p.indentSexp()
		p.newline()
		field1106 := unwrapped_fields1105[0].(*pb.Abstraction)
		p.pretty_abstraction(field1106)
		p.newline()
		field1107 := unwrapped_fields1105[1].(*pb.Abstraction)
		p.pretty_abstraction(field1107)
		p.newline()
		field1108 := unwrapped_fields1105[2].([]*pb.Term)
		p.pretty_terms(field1108)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_terms(msg []*pb.Term) interface{} {
	flat1113 := p.tryFlat(msg, func() { p.pretty_terms(msg) })
	if flat1113 != nil {
		p.write(*flat1113)
		return nil
	} else {
		fields1110 := msg
		p.write("(")
		p.write("terms")
		p.indentSexp()
		if !(len(fields1110) == 0) {
			p.newline()
			for i1112, elem1111 := range fields1110 {
				if (i1112 > 0) {
					p.newline()
				}
				p.pretty_term(elem1111)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_term(msg *pb.Term) interface{} {
	flat1118 := p.tryFlat(msg, func() { p.pretty_term(msg) })
	if flat1118 != nil {
		p.write(*flat1118)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1794 *pb.Var
		if hasProtoField(_dollar_dollar, "var") {
			_t1794 = _dollar_dollar.GetVar()
		}
		deconstruct_result1116 := _t1794
		if deconstruct_result1116 != nil {
			unwrapped1117 := deconstruct_result1116
			p.pretty_var(unwrapped1117)
		} else {
			_dollar_dollar := msg
			var _t1795 *pb.Value
			if hasProtoField(_dollar_dollar, "constant") {
				_t1795 = _dollar_dollar.GetConstant()
			}
			deconstruct_result1114 := _t1795
			if deconstruct_result1114 != nil {
				unwrapped1115 := deconstruct_result1114
				p.pretty_value(unwrapped1115)
			} else {
				panic(ParseError{msg: "No matching rule for term"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_var(msg *pb.Var) interface{} {
	flat1121 := p.tryFlat(msg, func() { p.pretty_var(msg) })
	if flat1121 != nil {
		p.write(*flat1121)
		return nil
	} else {
		_dollar_dollar := msg
		fields1119 := _dollar_dollar.GetName()
		unwrapped_fields1120 := fields1119
		p.write(unwrapped_fields1120)
	}
	return nil
}

func (p *PrettyPrinter) pretty_value(msg *pb.Value) interface{} {
	flat1147 := p.tryFlat(msg, func() { p.pretty_value(msg) })
	if flat1147 != nil {
		p.write(*flat1147)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1796 *pb.DateValue
		if hasProtoField(_dollar_dollar, "date_value") {
			_t1796 = _dollar_dollar.GetDateValue()
		}
		deconstruct_result1145 := _t1796
		if deconstruct_result1145 != nil {
			unwrapped1146 := deconstruct_result1145
			p.pretty_date(unwrapped1146)
		} else {
			_dollar_dollar := msg
			var _t1797 *pb.DateTimeValue
			if hasProtoField(_dollar_dollar, "datetime_value") {
				_t1797 = _dollar_dollar.GetDatetimeValue()
			}
			deconstruct_result1143 := _t1797
			if deconstruct_result1143 != nil {
				unwrapped1144 := deconstruct_result1143
				p.pretty_datetime(unwrapped1144)
			} else {
				_dollar_dollar := msg
				var _t1798 *string
				if hasProtoField(_dollar_dollar, "string_value") {
					_t1798 = ptr(_dollar_dollar.GetStringValue())
				}
				deconstruct_result1141 := _t1798
				if deconstruct_result1141 != nil {
					unwrapped1142 := *deconstruct_result1141
					p.write(p.formatStringValue(unwrapped1142))
				} else {
					_dollar_dollar := msg
					var _t1799 *int32
					if hasProtoField(_dollar_dollar, "int32_value") {
						_t1799 = ptr(_dollar_dollar.GetInt32Value())
					}
					deconstruct_result1139 := _t1799
					if deconstruct_result1139 != nil {
						unwrapped1140 := *deconstruct_result1139
						p.write(fmt.Sprintf("%di32", unwrapped1140))
					} else {
						_dollar_dollar := msg
						var _t1800 *int64
						if hasProtoField(_dollar_dollar, "int_value") {
							_t1800 = ptr(_dollar_dollar.GetIntValue())
						}
						deconstruct_result1137 := _t1800
						if deconstruct_result1137 != nil {
							unwrapped1138 := *deconstruct_result1137
							p.write(fmt.Sprintf("%d", unwrapped1138))
						} else {
							_dollar_dollar := msg
							var _t1801 *float32
							if hasProtoField(_dollar_dollar, "float32_value") {
								_t1801 = ptr(_dollar_dollar.GetFloat32Value())
							}
							deconstruct_result1135 := _t1801
							if deconstruct_result1135 != nil {
								unwrapped1136 := *deconstruct_result1135
								p.write(formatFloat32(unwrapped1136))
							} else {
								_dollar_dollar := msg
								var _t1802 *float64
								if hasProtoField(_dollar_dollar, "float_value") {
									_t1802 = ptr(_dollar_dollar.GetFloatValue())
								}
								deconstruct_result1133 := _t1802
								if deconstruct_result1133 != nil {
									unwrapped1134 := *deconstruct_result1133
									p.write(formatFloat64(unwrapped1134))
								} else {
									_dollar_dollar := msg
									var _t1803 *uint32
									if hasProtoField(_dollar_dollar, "uint32_value") {
										_t1803 = ptr(_dollar_dollar.GetUint32Value())
									}
									deconstruct_result1131 := _t1803
									if deconstruct_result1131 != nil {
										unwrapped1132 := *deconstruct_result1131
										p.write(fmt.Sprintf("%du32", unwrapped1132))
									} else {
										_dollar_dollar := msg
										var _t1804 *pb.UInt128Value
										if hasProtoField(_dollar_dollar, "uint128_value") {
											_t1804 = _dollar_dollar.GetUint128Value()
										}
										deconstruct_result1129 := _t1804
										if deconstruct_result1129 != nil {
											unwrapped1130 := deconstruct_result1129
											p.write(p.formatUint128(unwrapped1130))
										} else {
											_dollar_dollar := msg
											var _t1805 *pb.Int128Value
											if hasProtoField(_dollar_dollar, "int128_value") {
												_t1805 = _dollar_dollar.GetInt128Value()
											}
											deconstruct_result1127 := _t1805
											if deconstruct_result1127 != nil {
												unwrapped1128 := deconstruct_result1127
												p.write(p.formatInt128(unwrapped1128))
											} else {
												_dollar_dollar := msg
												var _t1806 *pb.DecimalValue
												if hasProtoField(_dollar_dollar, "decimal_value") {
													_t1806 = _dollar_dollar.GetDecimalValue()
												}
												deconstruct_result1125 := _t1806
												if deconstruct_result1125 != nil {
													unwrapped1126 := deconstruct_result1125
													p.write(p.formatDecimal(unwrapped1126))
												} else {
													_dollar_dollar := msg
													var _t1807 *bool
													if hasProtoField(_dollar_dollar, "boolean_value") {
														_t1807 = ptr(_dollar_dollar.GetBooleanValue())
													}
													deconstruct_result1123 := _t1807
													if deconstruct_result1123 != nil {
														unwrapped1124 := *deconstruct_result1123
														p.pretty_boolean_value(unwrapped1124)
													} else {
														fields1122 := msg
														_ = fields1122
														p.write("missing")
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_date(msg *pb.DateValue) interface{} {
	flat1153 := p.tryFlat(msg, func() { p.pretty_date(msg) })
	if flat1153 != nil {
		p.write(*flat1153)
		return nil
	} else {
		_dollar_dollar := msg
		fields1148 := []interface{}{int64(_dollar_dollar.GetYear()), int64(_dollar_dollar.GetMonth()), int64(_dollar_dollar.GetDay())}
		unwrapped_fields1149 := fields1148
		p.write("(")
		p.write("date")
		p.indentSexp()
		p.newline()
		field1150 := unwrapped_fields1149[0].(int64)
		p.write(fmt.Sprintf("%d", field1150))
		p.newline()
		field1151 := unwrapped_fields1149[1].(int64)
		p.write(fmt.Sprintf("%d", field1151))
		p.newline()
		field1152 := unwrapped_fields1149[2].(int64)
		p.write(fmt.Sprintf("%d", field1152))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_datetime(msg *pb.DateTimeValue) interface{} {
	flat1164 := p.tryFlat(msg, func() { p.pretty_datetime(msg) })
	if flat1164 != nil {
		p.write(*flat1164)
		return nil
	} else {
		_dollar_dollar := msg
		fields1154 := []interface{}{int64(_dollar_dollar.GetYear()), int64(_dollar_dollar.GetMonth()), int64(_dollar_dollar.GetDay()), int64(_dollar_dollar.GetHour()), int64(_dollar_dollar.GetMinute()), int64(_dollar_dollar.GetSecond()), ptr(int64(_dollar_dollar.GetMicrosecond()))}
		unwrapped_fields1155 := fields1154
		p.write("(")
		p.write("datetime")
		p.indentSexp()
		p.newline()
		field1156 := unwrapped_fields1155[0].(int64)
		p.write(fmt.Sprintf("%d", field1156))
		p.newline()
		field1157 := unwrapped_fields1155[1].(int64)
		p.write(fmt.Sprintf("%d", field1157))
		p.newline()
		field1158 := unwrapped_fields1155[2].(int64)
		p.write(fmt.Sprintf("%d", field1158))
		p.newline()
		field1159 := unwrapped_fields1155[3].(int64)
		p.write(fmt.Sprintf("%d", field1159))
		p.newline()
		field1160 := unwrapped_fields1155[4].(int64)
		p.write(fmt.Sprintf("%d", field1160))
		p.newline()
		field1161 := unwrapped_fields1155[5].(int64)
		p.write(fmt.Sprintf("%d", field1161))
		field1162 := unwrapped_fields1155[6].(*int64)
		if field1162 != nil {
			p.newline()
			opt_val1163 := *field1162
			p.write(fmt.Sprintf("%d", opt_val1163))
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_conjunction(msg *pb.Conjunction) interface{} {
	flat1169 := p.tryFlat(msg, func() { p.pretty_conjunction(msg) })
	if flat1169 != nil {
		p.write(*flat1169)
		return nil
	} else {
		_dollar_dollar := msg
		fields1165 := _dollar_dollar.GetArgs()
		unwrapped_fields1166 := fields1165
		p.write("(")
		p.write("and")
		p.indentSexp()
		if !(len(unwrapped_fields1166) == 0) {
			p.newline()
			for i1168, elem1167 := range unwrapped_fields1166 {
				if (i1168 > 0) {
					p.newline()
				}
				p.pretty_formula(elem1167)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_disjunction(msg *pb.Disjunction) interface{} {
	flat1174 := p.tryFlat(msg, func() { p.pretty_disjunction(msg) })
	if flat1174 != nil {
		p.write(*flat1174)
		return nil
	} else {
		_dollar_dollar := msg
		fields1170 := _dollar_dollar.GetArgs()
		unwrapped_fields1171 := fields1170
		p.write("(")
		p.write("or")
		p.indentSexp()
		if !(len(unwrapped_fields1171) == 0) {
			p.newline()
			for i1173, elem1172 := range unwrapped_fields1171 {
				if (i1173 > 0) {
					p.newline()
				}
				p.pretty_formula(elem1172)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_not(msg *pb.Not) interface{} {
	flat1177 := p.tryFlat(msg, func() { p.pretty_not(msg) })
	if flat1177 != nil {
		p.write(*flat1177)
		return nil
	} else {
		_dollar_dollar := msg
		fields1175 := _dollar_dollar.GetArg()
		unwrapped_fields1176 := fields1175
		p.write("(")
		p.write("not")
		p.indentSexp()
		p.newline()
		p.pretty_formula(unwrapped_fields1176)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_ffi(msg *pb.FFI) interface{} {
	flat1183 := p.tryFlat(msg, func() { p.pretty_ffi(msg) })
	if flat1183 != nil {
		p.write(*flat1183)
		return nil
	} else {
		_dollar_dollar := msg
		fields1178 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetArgs(), _dollar_dollar.GetTerms()}
		unwrapped_fields1179 := fields1178
		p.write("(")
		p.write("ffi")
		p.indentSexp()
		p.newline()
		field1180 := unwrapped_fields1179[0].(string)
		p.pretty_name(field1180)
		p.newline()
		field1181 := unwrapped_fields1179[1].([]*pb.Abstraction)
		p.pretty_ffi_args(field1181)
		p.newline()
		field1182 := unwrapped_fields1179[2].([]*pb.Term)
		p.pretty_terms(field1182)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_name(msg string) interface{} {
	flat1185 := p.tryFlat(msg, func() { p.pretty_name(msg) })
	if flat1185 != nil {
		p.write(*flat1185)
		return nil
	} else {
		fields1184 := msg
		p.write(":")
		p.write(fields1184)
	}
	return nil
}

func (p *PrettyPrinter) pretty_ffi_args(msg []*pb.Abstraction) interface{} {
	flat1189 := p.tryFlat(msg, func() { p.pretty_ffi_args(msg) })
	if flat1189 != nil {
		p.write(*flat1189)
		return nil
	} else {
		fields1186 := msg
		p.write("(")
		p.write("args")
		p.indentSexp()
		if !(len(fields1186) == 0) {
			p.newline()
			for i1188, elem1187 := range fields1186 {
				if (i1188 > 0) {
					p.newline()
				}
				p.pretty_abstraction(elem1187)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_atom(msg *pb.Atom) interface{} {
	flat1196 := p.tryFlat(msg, func() { p.pretty_atom(msg) })
	if flat1196 != nil {
		p.write(*flat1196)
		return nil
	} else {
		_dollar_dollar := msg
		fields1190 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetTerms()}
		unwrapped_fields1191 := fields1190
		p.write("(")
		p.write("atom")
		p.indentSexp()
		p.newline()
		field1192 := unwrapped_fields1191[0].(*pb.RelationId)
		p.pretty_relation_id(field1192)
		field1193 := unwrapped_fields1191[1].([]*pb.Term)
		if !(len(field1193) == 0) {
			p.newline()
			for i1195, elem1194 := range field1193 {
				if (i1195 > 0) {
					p.newline()
				}
				p.pretty_term(elem1194)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_pragma(msg *pb.Pragma) interface{} {
	flat1203 := p.tryFlat(msg, func() { p.pretty_pragma(msg) })
	if flat1203 != nil {
		p.write(*flat1203)
		return nil
	} else {
		_dollar_dollar := msg
		fields1197 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetTerms()}
		unwrapped_fields1198 := fields1197
		p.write("(")
		p.write("pragma")
		p.indentSexp()
		p.newline()
		field1199 := unwrapped_fields1198[0].(string)
		p.pretty_name(field1199)
		field1200 := unwrapped_fields1198[1].([]*pb.Term)
		if !(len(field1200) == 0) {
			p.newline()
			for i1202, elem1201 := range field1200 {
				if (i1202 > 0) {
					p.newline()
				}
				p.pretty_term(elem1201)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_primitive(msg *pb.Primitive) interface{} {
	flat1219 := p.tryFlat(msg, func() { p.pretty_primitive(msg) })
	if flat1219 != nil {
		p.write(*flat1219)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1808 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_eq" {
			_t1808 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
		}
		guard_result1218 := _t1808
		if guard_result1218 != nil {
			p.pretty_eq(msg)
		} else {
			_dollar_dollar := msg
			var _t1809 []interface{}
			if _dollar_dollar.GetName() == "rel_primitive_lt_monotype" {
				_t1809 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
			}
			guard_result1217 := _t1809
			if guard_result1217 != nil {
				p.pretty_lt(msg)
			} else {
				_dollar_dollar := msg
				var _t1810 []interface{}
				if _dollar_dollar.GetName() == "rel_primitive_lt_eq_monotype" {
					_t1810 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
				}
				guard_result1216 := _t1810
				if guard_result1216 != nil {
					p.pretty_lt_eq(msg)
				} else {
					_dollar_dollar := msg
					var _t1811 []interface{}
					if _dollar_dollar.GetName() == "rel_primitive_gt_monotype" {
						_t1811 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
					}
					guard_result1215 := _t1811
					if guard_result1215 != nil {
						p.pretty_gt(msg)
					} else {
						_dollar_dollar := msg
						var _t1812 []interface{}
						if _dollar_dollar.GetName() == "rel_primitive_gt_eq_monotype" {
							_t1812 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
						}
						guard_result1214 := _t1812
						if guard_result1214 != nil {
							p.pretty_gt_eq(msg)
						} else {
							_dollar_dollar := msg
							var _t1813 []interface{}
							if _dollar_dollar.GetName() == "rel_primitive_add_monotype" {
								_t1813 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
							}
							guard_result1213 := _t1813
							if guard_result1213 != nil {
								p.pretty_add(msg)
							} else {
								_dollar_dollar := msg
								var _t1814 []interface{}
								if _dollar_dollar.GetName() == "rel_primitive_subtract_monotype" {
									_t1814 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
								}
								guard_result1212 := _t1814
								if guard_result1212 != nil {
									p.pretty_minus(msg)
								} else {
									_dollar_dollar := msg
									var _t1815 []interface{}
									if _dollar_dollar.GetName() == "rel_primitive_multiply_monotype" {
										_t1815 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
									}
									guard_result1211 := _t1815
									if guard_result1211 != nil {
										p.pretty_multiply(msg)
									} else {
										_dollar_dollar := msg
										var _t1816 []interface{}
										if _dollar_dollar.GetName() == "rel_primitive_divide_monotype" {
											_t1816 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
										}
										guard_result1210 := _t1816
										if guard_result1210 != nil {
											p.pretty_divide(msg)
										} else {
											_dollar_dollar := msg
											fields1204 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetTerms()}
											unwrapped_fields1205 := fields1204
											p.write("(")
											p.write("primitive")
											p.indentSexp()
											p.newline()
											field1206 := unwrapped_fields1205[0].(string)
											p.pretty_name(field1206)
											field1207 := unwrapped_fields1205[1].([]*pb.RelTerm)
											if !(len(field1207) == 0) {
												p.newline()
												for i1209, elem1208 := range field1207 {
													if (i1209 > 0) {
														p.newline()
													}
													p.pretty_rel_term(elem1208)
												}
											}
											p.dedent()
											p.write(")")
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_eq(msg *pb.Primitive) interface{} {
	flat1224 := p.tryFlat(msg, func() { p.pretty_eq(msg) })
	if flat1224 != nil {
		p.write(*flat1224)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1817 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_eq" {
			_t1817 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
		}
		fields1220 := _t1817
		unwrapped_fields1221 := fields1220
		p.write("(")
		p.write("=")
		p.indentSexp()
		p.newline()
		field1222 := unwrapped_fields1221[0].(*pb.Term)
		p.pretty_term(field1222)
		p.newline()
		field1223 := unwrapped_fields1221[1].(*pb.Term)
		p.pretty_term(field1223)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_lt(msg *pb.Primitive) interface{} {
	flat1229 := p.tryFlat(msg, func() { p.pretty_lt(msg) })
	if flat1229 != nil {
		p.write(*flat1229)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1818 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_lt_monotype" {
			_t1818 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
		}
		fields1225 := _t1818
		unwrapped_fields1226 := fields1225
		p.write("(")
		p.write("<")
		p.indentSexp()
		p.newline()
		field1227 := unwrapped_fields1226[0].(*pb.Term)
		p.pretty_term(field1227)
		p.newline()
		field1228 := unwrapped_fields1226[1].(*pb.Term)
		p.pretty_term(field1228)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_lt_eq(msg *pb.Primitive) interface{} {
	flat1234 := p.tryFlat(msg, func() { p.pretty_lt_eq(msg) })
	if flat1234 != nil {
		p.write(*flat1234)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1819 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_lt_eq_monotype" {
			_t1819 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
		}
		fields1230 := _t1819
		unwrapped_fields1231 := fields1230
		p.write("(")
		p.write("<=")
		p.indentSexp()
		p.newline()
		field1232 := unwrapped_fields1231[0].(*pb.Term)
		p.pretty_term(field1232)
		p.newline()
		field1233 := unwrapped_fields1231[1].(*pb.Term)
		p.pretty_term(field1233)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_gt(msg *pb.Primitive) interface{} {
	flat1239 := p.tryFlat(msg, func() { p.pretty_gt(msg) })
	if flat1239 != nil {
		p.write(*flat1239)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1820 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_gt_monotype" {
			_t1820 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
		}
		fields1235 := _t1820
		unwrapped_fields1236 := fields1235
		p.write("(")
		p.write(">")
		p.indentSexp()
		p.newline()
		field1237 := unwrapped_fields1236[0].(*pb.Term)
		p.pretty_term(field1237)
		p.newline()
		field1238 := unwrapped_fields1236[1].(*pb.Term)
		p.pretty_term(field1238)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_gt_eq(msg *pb.Primitive) interface{} {
	flat1244 := p.tryFlat(msg, func() { p.pretty_gt_eq(msg) })
	if flat1244 != nil {
		p.write(*flat1244)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1821 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_gt_eq_monotype" {
			_t1821 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
		}
		fields1240 := _t1821
		unwrapped_fields1241 := fields1240
		p.write("(")
		p.write(">=")
		p.indentSexp()
		p.newline()
		field1242 := unwrapped_fields1241[0].(*pb.Term)
		p.pretty_term(field1242)
		p.newline()
		field1243 := unwrapped_fields1241[1].(*pb.Term)
		p.pretty_term(field1243)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_add(msg *pb.Primitive) interface{} {
	flat1250 := p.tryFlat(msg, func() { p.pretty_add(msg) })
	if flat1250 != nil {
		p.write(*flat1250)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1822 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_add_monotype" {
			_t1822 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
		}
		fields1245 := _t1822
		unwrapped_fields1246 := fields1245
		p.write("(")
		p.write("+")
		p.indentSexp()
		p.newline()
		field1247 := unwrapped_fields1246[0].(*pb.Term)
		p.pretty_term(field1247)
		p.newline()
		field1248 := unwrapped_fields1246[1].(*pb.Term)
		p.pretty_term(field1248)
		p.newline()
		field1249 := unwrapped_fields1246[2].(*pb.Term)
		p.pretty_term(field1249)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_minus(msg *pb.Primitive) interface{} {
	flat1256 := p.tryFlat(msg, func() { p.pretty_minus(msg) })
	if flat1256 != nil {
		p.write(*flat1256)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1823 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_subtract_monotype" {
			_t1823 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
		}
		fields1251 := _t1823
		unwrapped_fields1252 := fields1251
		p.write("(")
		p.write("-")
		p.indentSexp()
		p.newline()
		field1253 := unwrapped_fields1252[0].(*pb.Term)
		p.pretty_term(field1253)
		p.newline()
		field1254 := unwrapped_fields1252[1].(*pb.Term)
		p.pretty_term(field1254)
		p.newline()
		field1255 := unwrapped_fields1252[2].(*pb.Term)
		p.pretty_term(field1255)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_multiply(msg *pb.Primitive) interface{} {
	flat1262 := p.tryFlat(msg, func() { p.pretty_multiply(msg) })
	if flat1262 != nil {
		p.write(*flat1262)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1824 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_multiply_monotype" {
			_t1824 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
		}
		fields1257 := _t1824
		unwrapped_fields1258 := fields1257
		p.write("(")
		p.write("*")
		p.indentSexp()
		p.newline()
		field1259 := unwrapped_fields1258[0].(*pb.Term)
		p.pretty_term(field1259)
		p.newline()
		field1260 := unwrapped_fields1258[1].(*pb.Term)
		p.pretty_term(field1260)
		p.newline()
		field1261 := unwrapped_fields1258[2].(*pb.Term)
		p.pretty_term(field1261)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_divide(msg *pb.Primitive) interface{} {
	flat1268 := p.tryFlat(msg, func() { p.pretty_divide(msg) })
	if flat1268 != nil {
		p.write(*flat1268)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1825 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_divide_monotype" {
			_t1825 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
		}
		fields1263 := _t1825
		unwrapped_fields1264 := fields1263
		p.write("(")
		p.write("/")
		p.indentSexp()
		p.newline()
		field1265 := unwrapped_fields1264[0].(*pb.Term)
		p.pretty_term(field1265)
		p.newline()
		field1266 := unwrapped_fields1264[1].(*pb.Term)
		p.pretty_term(field1266)
		p.newline()
		field1267 := unwrapped_fields1264[2].(*pb.Term)
		p.pretty_term(field1267)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_rel_term(msg *pb.RelTerm) interface{} {
	flat1273 := p.tryFlat(msg, func() { p.pretty_rel_term(msg) })
	if flat1273 != nil {
		p.write(*flat1273)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1826 *pb.Value
		if hasProtoField(_dollar_dollar, "specialized_value") {
			_t1826 = _dollar_dollar.GetSpecializedValue()
		}
		deconstruct_result1271 := _t1826
		if deconstruct_result1271 != nil {
			unwrapped1272 := deconstruct_result1271
			p.pretty_specialized_value(unwrapped1272)
		} else {
			_dollar_dollar := msg
			var _t1827 *pb.Term
			if hasProtoField(_dollar_dollar, "term") {
				_t1827 = _dollar_dollar.GetTerm()
			}
			deconstruct_result1269 := _t1827
			if deconstruct_result1269 != nil {
				unwrapped1270 := deconstruct_result1269
				p.pretty_term(unwrapped1270)
			} else {
				panic(ParseError{msg: "No matching rule for rel_term"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_specialized_value(msg *pb.Value) interface{} {
	flat1275 := p.tryFlat(msg, func() { p.pretty_specialized_value(msg) })
	if flat1275 != nil {
		p.write(*flat1275)
		return nil
	} else {
		fields1274 := msg
		p.write("#")
		p.pretty_raw_value(fields1274)
	}
	return nil
}

func (p *PrettyPrinter) pretty_rel_atom(msg *pb.RelAtom) interface{} {
	flat1282 := p.tryFlat(msg, func() { p.pretty_rel_atom(msg) })
	if flat1282 != nil {
		p.write(*flat1282)
		return nil
	} else {
		_dollar_dollar := msg
		fields1276 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetTerms()}
		unwrapped_fields1277 := fields1276
		p.write("(")
		p.write("relatom")
		p.indentSexp()
		p.newline()
		field1278 := unwrapped_fields1277[0].(string)
		p.pretty_name(field1278)
		field1279 := unwrapped_fields1277[1].([]*pb.RelTerm)
		if !(len(field1279) == 0) {
			p.newline()
			for i1281, elem1280 := range field1279 {
				if (i1281 > 0) {
					p.newline()
				}
				p.pretty_rel_term(elem1280)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_cast(msg *pb.Cast) interface{} {
	flat1287 := p.tryFlat(msg, func() { p.pretty_cast(msg) })
	if flat1287 != nil {
		p.write(*flat1287)
		return nil
	} else {
		_dollar_dollar := msg
		fields1283 := []interface{}{_dollar_dollar.GetInput(), _dollar_dollar.GetResult()}
		unwrapped_fields1284 := fields1283
		p.write("(")
		p.write("cast")
		p.indentSexp()
		p.newline()
		field1285 := unwrapped_fields1284[0].(*pb.Term)
		p.pretty_term(field1285)
		p.newline()
		field1286 := unwrapped_fields1284[1].(*pb.Term)
		p.pretty_term(field1286)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_attrs(msg []*pb.Attribute) interface{} {
	flat1291 := p.tryFlat(msg, func() { p.pretty_attrs(msg) })
	if flat1291 != nil {
		p.write(*flat1291)
		return nil
	} else {
		fields1288 := msg
		p.write("(")
		p.write("attrs")
		p.indentSexp()
		if !(len(fields1288) == 0) {
			p.newline()
			for i1290, elem1289 := range fields1288 {
				if (i1290 > 0) {
					p.newline()
				}
				p.pretty_attribute(elem1289)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_attribute(msg *pb.Attribute) interface{} {
	flat1298 := p.tryFlat(msg, func() { p.pretty_attribute(msg) })
	if flat1298 != nil {
		p.write(*flat1298)
		return nil
	} else {
		_dollar_dollar := msg
		fields1292 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetArgs()}
		unwrapped_fields1293 := fields1292
		p.write("(")
		p.write("attribute")
		p.indentSexp()
		p.newline()
		field1294 := unwrapped_fields1293[0].(string)
		p.pretty_name(field1294)
		field1295 := unwrapped_fields1293[1].([]*pb.Value)
		if !(len(field1295) == 0) {
			p.newline()
			for i1297, elem1296 := range field1295 {
				if (i1297 > 0) {
					p.newline()
				}
				p.pretty_raw_value(elem1296)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_algorithm(msg *pb.Algorithm) interface{} {
	flat1307 := p.tryFlat(msg, func() { p.pretty_algorithm(msg) })
	if flat1307 != nil {
		p.write(*flat1307)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1828 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1828 = _dollar_dollar.GetAttrs()
		}
		fields1299 := []interface{}{_dollar_dollar.GetGlobal(), _dollar_dollar.GetBody(), _t1828}
		unwrapped_fields1300 := fields1299
		p.write("(")
		p.write("algorithm")
		p.indentSexp()
		field1301 := unwrapped_fields1300[0].([]*pb.RelationId)
		if !(len(field1301) == 0) {
			p.newline()
			for i1303, elem1302 := range field1301 {
				if (i1303 > 0) {
					p.newline()
				}
				p.pretty_relation_id(elem1302)
			}
		}
		p.newline()
		field1304 := unwrapped_fields1300[1].(*pb.Script)
		p.pretty_script(field1304)
		field1305 := unwrapped_fields1300[2].([]*pb.Attribute)
		if field1305 != nil {
			p.newline()
			opt_val1306 := field1305
			p.pretty_attrs(opt_val1306)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_script(msg *pb.Script) interface{} {
	flat1312 := p.tryFlat(msg, func() { p.pretty_script(msg) })
	if flat1312 != nil {
		p.write(*flat1312)
		return nil
	} else {
		_dollar_dollar := msg
		fields1308 := _dollar_dollar.GetConstructs()
		unwrapped_fields1309 := fields1308
		p.write("(")
		p.write("script")
		p.indentSexp()
		if !(len(unwrapped_fields1309) == 0) {
			p.newline()
			for i1311, elem1310 := range unwrapped_fields1309 {
				if (i1311 > 0) {
					p.newline()
				}
				p.pretty_construct(elem1310)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_construct(msg *pb.Construct) interface{} {
	flat1317 := p.tryFlat(msg, func() { p.pretty_construct(msg) })
	if flat1317 != nil {
		p.write(*flat1317)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1829 *pb.Loop
		if hasProtoField(_dollar_dollar, "loop") {
			_t1829 = _dollar_dollar.GetLoop()
		}
		deconstruct_result1315 := _t1829
		if deconstruct_result1315 != nil {
			unwrapped1316 := deconstruct_result1315
			p.pretty_loop(unwrapped1316)
		} else {
			_dollar_dollar := msg
			var _t1830 *pb.Instruction
			if hasProtoField(_dollar_dollar, "instruction") {
				_t1830 = _dollar_dollar.GetInstruction()
			}
			deconstruct_result1313 := _t1830
			if deconstruct_result1313 != nil {
				unwrapped1314 := deconstruct_result1313
				p.pretty_instruction(unwrapped1314)
			} else {
				panic(ParseError{msg: "No matching rule for construct"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_loop(msg *pb.Loop) interface{} {
	flat1324 := p.tryFlat(msg, func() { p.pretty_loop(msg) })
	if flat1324 != nil {
		p.write(*flat1324)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1831 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1831 = _dollar_dollar.GetAttrs()
		}
		fields1318 := []interface{}{_dollar_dollar.GetInit(), _dollar_dollar.GetBody(), _t1831}
		unwrapped_fields1319 := fields1318
		p.write("(")
		p.write("loop")
		p.indentSexp()
		p.newline()
		field1320 := unwrapped_fields1319[0].([]*pb.Instruction)
		p.pretty_init(field1320)
		p.newline()
		field1321 := unwrapped_fields1319[1].(*pb.Script)
		p.pretty_script(field1321)
		field1322 := unwrapped_fields1319[2].([]*pb.Attribute)
		if field1322 != nil {
			p.newline()
			opt_val1323 := field1322
			p.pretty_attrs(opt_val1323)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_init(msg []*pb.Instruction) interface{} {
	flat1328 := p.tryFlat(msg, func() { p.pretty_init(msg) })
	if flat1328 != nil {
		p.write(*flat1328)
		return nil
	} else {
		fields1325 := msg
		p.write("(")
		p.write("init")
		p.indentSexp()
		if !(len(fields1325) == 0) {
			p.newline()
			for i1327, elem1326 := range fields1325 {
				if (i1327 > 0) {
					p.newline()
				}
				p.pretty_instruction(elem1326)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_instruction(msg *pb.Instruction) interface{} {
	flat1339 := p.tryFlat(msg, func() { p.pretty_instruction(msg) })
	if flat1339 != nil {
		p.write(*flat1339)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1832 *pb.Assign
		if hasProtoField(_dollar_dollar, "assign") {
			_t1832 = _dollar_dollar.GetAssign()
		}
		deconstruct_result1337 := _t1832
		if deconstruct_result1337 != nil {
			unwrapped1338 := deconstruct_result1337
			p.pretty_assign(unwrapped1338)
		} else {
			_dollar_dollar := msg
			var _t1833 *pb.Upsert
			if hasProtoField(_dollar_dollar, "upsert") {
				_t1833 = _dollar_dollar.GetUpsert()
			}
			deconstruct_result1335 := _t1833
			if deconstruct_result1335 != nil {
				unwrapped1336 := deconstruct_result1335
				p.pretty_upsert(unwrapped1336)
			} else {
				_dollar_dollar := msg
				var _t1834 *pb.Break
				if hasProtoField(_dollar_dollar, "break") {
					_t1834 = _dollar_dollar.GetBreak()
				}
				deconstruct_result1333 := _t1834
				if deconstruct_result1333 != nil {
					unwrapped1334 := deconstruct_result1333
					p.pretty_break(unwrapped1334)
				} else {
					_dollar_dollar := msg
					var _t1835 *pb.MonoidDef
					if hasProtoField(_dollar_dollar, "monoid_def") {
						_t1835 = _dollar_dollar.GetMonoidDef()
					}
					deconstruct_result1331 := _t1835
					if deconstruct_result1331 != nil {
						unwrapped1332 := deconstruct_result1331
						p.pretty_monoid_def(unwrapped1332)
					} else {
						_dollar_dollar := msg
						var _t1836 *pb.MonusDef
						if hasProtoField(_dollar_dollar, "monus_def") {
							_t1836 = _dollar_dollar.GetMonusDef()
						}
						deconstruct_result1329 := _t1836
						if deconstruct_result1329 != nil {
							unwrapped1330 := deconstruct_result1329
							p.pretty_monus_def(unwrapped1330)
						} else {
							panic(ParseError{msg: "No matching rule for instruction"})
						}
					}
				}
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_assign(msg *pb.Assign) interface{} {
	flat1346 := p.tryFlat(msg, func() { p.pretty_assign(msg) })
	if flat1346 != nil {
		p.write(*flat1346)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1837 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1837 = _dollar_dollar.GetAttrs()
		}
		fields1340 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetBody(), _t1837}
		unwrapped_fields1341 := fields1340
		p.write("(")
		p.write("assign")
		p.indentSexp()
		p.newline()
		field1342 := unwrapped_fields1341[0].(*pb.RelationId)
		p.pretty_relation_id(field1342)
		p.newline()
		field1343 := unwrapped_fields1341[1].(*pb.Abstraction)
		p.pretty_abstraction(field1343)
		field1344 := unwrapped_fields1341[2].([]*pb.Attribute)
		if field1344 != nil {
			p.newline()
			opt_val1345 := field1344
			p.pretty_attrs(opt_val1345)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_upsert(msg *pb.Upsert) interface{} {
	flat1353 := p.tryFlat(msg, func() { p.pretty_upsert(msg) })
	if flat1353 != nil {
		p.write(*flat1353)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1838 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1838 = _dollar_dollar.GetAttrs()
		}
		fields1347 := []interface{}{_dollar_dollar.GetName(), []interface{}{_dollar_dollar.GetBody(), _dollar_dollar.GetValueArity()}, _t1838}
		unwrapped_fields1348 := fields1347
		p.write("(")
		p.write("upsert")
		p.indentSexp()
		p.newline()
		field1349 := unwrapped_fields1348[0].(*pb.RelationId)
		p.pretty_relation_id(field1349)
		p.newline()
		field1350 := unwrapped_fields1348[1].([]interface{})
		p.pretty_abstraction_with_arity(field1350)
		field1351 := unwrapped_fields1348[2].([]*pb.Attribute)
		if field1351 != nil {
			p.newline()
			opt_val1352 := field1351
			p.pretty_attrs(opt_val1352)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_abstraction_with_arity(msg []interface{}) interface{} {
	flat1358 := p.tryFlat(msg, func() { p.pretty_abstraction_with_arity(msg) })
	if flat1358 != nil {
		p.write(*flat1358)
		return nil
	} else {
		_dollar_dollar := msg
		_t1839 := p.deconstruct_bindings_with_arity(_dollar_dollar[0].(*pb.Abstraction), _dollar_dollar[1].(int64))
		fields1354 := []interface{}{_t1839, _dollar_dollar[0].(*pb.Abstraction).GetValue()}
		unwrapped_fields1355 := fields1354
		p.write("(")
		p.indent()
		field1356 := unwrapped_fields1355[0].([]interface{})
		p.pretty_bindings(field1356)
		p.newline()
		field1357 := unwrapped_fields1355[1].(*pb.Formula)
		p.pretty_formula(field1357)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_break(msg *pb.Break) interface{} {
	flat1365 := p.tryFlat(msg, func() { p.pretty_break(msg) })
	if flat1365 != nil {
		p.write(*flat1365)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1840 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1840 = _dollar_dollar.GetAttrs()
		}
		fields1359 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetBody(), _t1840}
		unwrapped_fields1360 := fields1359
		p.write("(")
		p.write("break")
		p.indentSexp()
		p.newline()
		field1361 := unwrapped_fields1360[0].(*pb.RelationId)
		p.pretty_relation_id(field1361)
		p.newline()
		field1362 := unwrapped_fields1360[1].(*pb.Abstraction)
		p.pretty_abstraction(field1362)
		field1363 := unwrapped_fields1360[2].([]*pb.Attribute)
		if field1363 != nil {
			p.newline()
			opt_val1364 := field1363
			p.pretty_attrs(opt_val1364)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_monoid_def(msg *pb.MonoidDef) interface{} {
	flat1373 := p.tryFlat(msg, func() { p.pretty_monoid_def(msg) })
	if flat1373 != nil {
		p.write(*flat1373)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1841 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1841 = _dollar_dollar.GetAttrs()
		}
		fields1366 := []interface{}{_dollar_dollar.GetMonoid(), _dollar_dollar.GetName(), []interface{}{_dollar_dollar.GetBody(), _dollar_dollar.GetValueArity()}, _t1841}
		unwrapped_fields1367 := fields1366
		p.write("(")
		p.write("monoid")
		p.indentSexp()
		p.newline()
		field1368 := unwrapped_fields1367[0].(*pb.Monoid)
		p.pretty_monoid(field1368)
		p.newline()
		field1369 := unwrapped_fields1367[1].(*pb.RelationId)
		p.pretty_relation_id(field1369)
		p.newline()
		field1370 := unwrapped_fields1367[2].([]interface{})
		p.pretty_abstraction_with_arity(field1370)
		field1371 := unwrapped_fields1367[3].([]*pb.Attribute)
		if field1371 != nil {
			p.newline()
			opt_val1372 := field1371
			p.pretty_attrs(opt_val1372)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_monoid(msg *pb.Monoid) interface{} {
	flat1382 := p.tryFlat(msg, func() { p.pretty_monoid(msg) })
	if flat1382 != nil {
		p.write(*flat1382)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1842 *pb.OrMonoid
		if hasProtoField(_dollar_dollar, "or_monoid") {
			_t1842 = _dollar_dollar.GetOrMonoid()
		}
		deconstruct_result1380 := _t1842
		if deconstruct_result1380 != nil {
			unwrapped1381 := deconstruct_result1380
			p.pretty_or_monoid(unwrapped1381)
		} else {
			_dollar_dollar := msg
			var _t1843 *pb.MinMonoid
			if hasProtoField(_dollar_dollar, "min_monoid") {
				_t1843 = _dollar_dollar.GetMinMonoid()
			}
			deconstruct_result1378 := _t1843
			if deconstruct_result1378 != nil {
				unwrapped1379 := deconstruct_result1378
				p.pretty_min_monoid(unwrapped1379)
			} else {
				_dollar_dollar := msg
				var _t1844 *pb.MaxMonoid
				if hasProtoField(_dollar_dollar, "max_monoid") {
					_t1844 = _dollar_dollar.GetMaxMonoid()
				}
				deconstruct_result1376 := _t1844
				if deconstruct_result1376 != nil {
					unwrapped1377 := deconstruct_result1376
					p.pretty_max_monoid(unwrapped1377)
				} else {
					_dollar_dollar := msg
					var _t1845 *pb.SumMonoid
					if hasProtoField(_dollar_dollar, "sum_monoid") {
						_t1845 = _dollar_dollar.GetSumMonoid()
					}
					deconstruct_result1374 := _t1845
					if deconstruct_result1374 != nil {
						unwrapped1375 := deconstruct_result1374
						p.pretty_sum_monoid(unwrapped1375)
					} else {
						panic(ParseError{msg: "No matching rule for monoid"})
					}
				}
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_or_monoid(msg *pb.OrMonoid) interface{} {
	fields1383 := msg
	_ = fields1383
	p.write("(")
	p.write("or")
	p.write(")")
	return nil
}

func (p *PrettyPrinter) pretty_min_monoid(msg *pb.MinMonoid) interface{} {
	flat1386 := p.tryFlat(msg, func() { p.pretty_min_monoid(msg) })
	if flat1386 != nil {
		p.write(*flat1386)
		return nil
	} else {
		_dollar_dollar := msg
		fields1384 := _dollar_dollar.GetType()
		unwrapped_fields1385 := fields1384
		p.write("(")
		p.write("min")
		p.indentSexp()
		p.newline()
		p.pretty_type(unwrapped_fields1385)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_max_monoid(msg *pb.MaxMonoid) interface{} {
	flat1389 := p.tryFlat(msg, func() { p.pretty_max_monoid(msg) })
	if flat1389 != nil {
		p.write(*flat1389)
		return nil
	} else {
		_dollar_dollar := msg
		fields1387 := _dollar_dollar.GetType()
		unwrapped_fields1388 := fields1387
		p.write("(")
		p.write("max")
		p.indentSexp()
		p.newline()
		p.pretty_type(unwrapped_fields1388)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_sum_monoid(msg *pb.SumMonoid) interface{} {
	flat1392 := p.tryFlat(msg, func() { p.pretty_sum_monoid(msg) })
	if flat1392 != nil {
		p.write(*flat1392)
		return nil
	} else {
		_dollar_dollar := msg
		fields1390 := _dollar_dollar.GetType()
		unwrapped_fields1391 := fields1390
		p.write("(")
		p.write("sum")
		p.indentSexp()
		p.newline()
		p.pretty_type(unwrapped_fields1391)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_monus_def(msg *pb.MonusDef) interface{} {
	flat1400 := p.tryFlat(msg, func() { p.pretty_monus_def(msg) })
	if flat1400 != nil {
		p.write(*flat1400)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1846 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1846 = _dollar_dollar.GetAttrs()
		}
		fields1393 := []interface{}{_dollar_dollar.GetMonoid(), _dollar_dollar.GetName(), []interface{}{_dollar_dollar.GetBody(), _dollar_dollar.GetValueArity()}, _t1846}
		unwrapped_fields1394 := fields1393
		p.write("(")
		p.write("monus")
		p.indentSexp()
		p.newline()
		field1395 := unwrapped_fields1394[0].(*pb.Monoid)
		p.pretty_monoid(field1395)
		p.newline()
		field1396 := unwrapped_fields1394[1].(*pb.RelationId)
		p.pretty_relation_id(field1396)
		p.newline()
		field1397 := unwrapped_fields1394[2].([]interface{})
		p.pretty_abstraction_with_arity(field1397)
		field1398 := unwrapped_fields1394[3].([]*pb.Attribute)
		if field1398 != nil {
			p.newline()
			opt_val1399 := field1398
			p.pretty_attrs(opt_val1399)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_constraint(msg *pb.Constraint) interface{} {
	flat1407 := p.tryFlat(msg, func() { p.pretty_constraint(msg) })
	if flat1407 != nil {
		p.write(*flat1407)
		return nil
	} else {
		_dollar_dollar := msg
		fields1401 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetFunctionalDependency().GetGuard(), _dollar_dollar.GetFunctionalDependency().GetKeys(), _dollar_dollar.GetFunctionalDependency().GetValues()}
		unwrapped_fields1402 := fields1401
		p.write("(")
		p.write("functional_dependency")
		p.indentSexp()
		p.newline()
		field1403 := unwrapped_fields1402[0].(*pb.RelationId)
		p.pretty_relation_id(field1403)
		p.newline()
		field1404 := unwrapped_fields1402[1].(*pb.Abstraction)
		p.pretty_abstraction(field1404)
		p.newline()
		field1405 := unwrapped_fields1402[2].([]*pb.Var)
		p.pretty_functional_dependency_keys(field1405)
		p.newline()
		field1406 := unwrapped_fields1402[3].([]*pb.Var)
		p.pretty_functional_dependency_values(field1406)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_functional_dependency_keys(msg []*pb.Var) interface{} {
	flat1411 := p.tryFlat(msg, func() { p.pretty_functional_dependency_keys(msg) })
	if flat1411 != nil {
		p.write(*flat1411)
		return nil
	} else {
		fields1408 := msg
		p.write("(")
		p.write("keys")
		p.indentSexp()
		if !(len(fields1408) == 0) {
			p.newline()
			for i1410, elem1409 := range fields1408 {
				if (i1410 > 0) {
					p.newline()
				}
				p.pretty_var(elem1409)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_functional_dependency_values(msg []*pb.Var) interface{} {
	flat1415 := p.tryFlat(msg, func() { p.pretty_functional_dependency_values(msg) })
	if flat1415 != nil {
		p.write(*flat1415)
		return nil
	} else {
		fields1412 := msg
		p.write("(")
		p.write("values")
		p.indentSexp()
		if !(len(fields1412) == 0) {
			p.newline()
			for i1414, elem1413 := range fields1412 {
				if (i1414 > 0) {
					p.newline()
				}
				p.pretty_var(elem1413)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_data(msg *pb.Data) interface{} {
	flat1424 := p.tryFlat(msg, func() { p.pretty_data(msg) })
	if flat1424 != nil {
		p.write(*flat1424)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1847 *pb.EDB
		if hasProtoField(_dollar_dollar, "edb") {
			_t1847 = _dollar_dollar.GetEdb()
		}
		deconstruct_result1422 := _t1847
		if deconstruct_result1422 != nil {
			unwrapped1423 := deconstruct_result1422
			p.pretty_edb(unwrapped1423)
		} else {
			_dollar_dollar := msg
			var _t1848 *pb.BeTreeRelation
			if hasProtoField(_dollar_dollar, "betree_relation") {
				_t1848 = _dollar_dollar.GetBetreeRelation()
			}
			deconstruct_result1420 := _t1848
			if deconstruct_result1420 != nil {
				unwrapped1421 := deconstruct_result1420
				p.pretty_betree_relation(unwrapped1421)
			} else {
				_dollar_dollar := msg
				var _t1849 *pb.CSVData
				if hasProtoField(_dollar_dollar, "csv_data") {
					_t1849 = _dollar_dollar.GetCsvData()
				}
				deconstruct_result1418 := _t1849
				if deconstruct_result1418 != nil {
					unwrapped1419 := deconstruct_result1418
					p.pretty_csv_data(unwrapped1419)
				} else {
					_dollar_dollar := msg
					var _t1850 *pb.IcebergData
					if hasProtoField(_dollar_dollar, "iceberg_data") {
						_t1850 = _dollar_dollar.GetIcebergData()
					}
					deconstruct_result1416 := _t1850
					if deconstruct_result1416 != nil {
						unwrapped1417 := deconstruct_result1416
						p.pretty_iceberg_data(unwrapped1417)
					} else {
						panic(ParseError{msg: "No matching rule for data"})
					}
				}
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_edb(msg *pb.EDB) interface{} {
	flat1430 := p.tryFlat(msg, func() { p.pretty_edb(msg) })
	if flat1430 != nil {
		p.write(*flat1430)
		return nil
	} else {
		_dollar_dollar := msg
		fields1425 := []interface{}{_dollar_dollar.GetTargetId(), _dollar_dollar.GetPath(), _dollar_dollar.GetTypes()}
		unwrapped_fields1426 := fields1425
		p.write("(")
		p.write("edb")
		p.indentSexp()
		p.newline()
		field1427 := unwrapped_fields1426[0].(*pb.RelationId)
		p.pretty_relation_id(field1427)
		p.newline()
		field1428 := unwrapped_fields1426[1].([]string)
		p.pretty_edb_path(field1428)
		p.newline()
		field1429 := unwrapped_fields1426[2].([]*pb.Type)
		p.pretty_edb_types(field1429)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_edb_path(msg []string) interface{} {
	flat1434 := p.tryFlat(msg, func() { p.pretty_edb_path(msg) })
	if flat1434 != nil {
		p.write(*flat1434)
		return nil
	} else {
		fields1431 := msg
		p.write("[")
		p.indent()
		for i1433, elem1432 := range fields1431 {
			if (i1433 > 0) {
				p.newline()
			}
			p.write(p.formatStringValue(elem1432))
		}
		p.dedent()
		p.write("]")
	}
	return nil
}

func (p *PrettyPrinter) pretty_edb_types(msg []*pb.Type) interface{} {
	flat1438 := p.tryFlat(msg, func() { p.pretty_edb_types(msg) })
	if flat1438 != nil {
		p.write(*flat1438)
		return nil
	} else {
		fields1435 := msg
		p.write("[")
		p.indent()
		for i1437, elem1436 := range fields1435 {
			if (i1437 > 0) {
				p.newline()
			}
			p.pretty_type(elem1436)
		}
		p.dedent()
		p.write("]")
	}
	return nil
}

func (p *PrettyPrinter) pretty_betree_relation(msg *pb.BeTreeRelation) interface{} {
	flat1443 := p.tryFlat(msg, func() { p.pretty_betree_relation(msg) })
	if flat1443 != nil {
		p.write(*flat1443)
		return nil
	} else {
		_dollar_dollar := msg
		fields1439 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetRelationInfo()}
		unwrapped_fields1440 := fields1439
		p.write("(")
		p.write("betree_relation")
		p.indentSexp()
		p.newline()
		field1441 := unwrapped_fields1440[0].(*pb.RelationId)
		p.pretty_relation_id(field1441)
		p.newline()
		field1442 := unwrapped_fields1440[1].(*pb.BeTreeInfo)
		p.pretty_betree_info(field1442)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_betree_info(msg *pb.BeTreeInfo) interface{} {
	flat1449 := p.tryFlat(msg, func() { p.pretty_betree_info(msg) })
	if flat1449 != nil {
		p.write(*flat1449)
		return nil
	} else {
		_dollar_dollar := msg
		_t1851 := p.deconstruct_betree_info_config(_dollar_dollar)
		fields1444 := []interface{}{_dollar_dollar.GetKeyTypes(), _dollar_dollar.GetValueTypes(), _t1851}
		unwrapped_fields1445 := fields1444
		p.write("(")
		p.write("betree_info")
		p.indentSexp()
		p.newline()
		field1446 := unwrapped_fields1445[0].([]*pb.Type)
		p.pretty_betree_info_key_types(field1446)
		p.newline()
		field1447 := unwrapped_fields1445[1].([]*pb.Type)
		p.pretty_betree_info_value_types(field1447)
		p.newline()
		field1448 := unwrapped_fields1445[2].([][]interface{})
		p.pretty_config_dict(field1448)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_betree_info_key_types(msg []*pb.Type) interface{} {
	flat1453 := p.tryFlat(msg, func() { p.pretty_betree_info_key_types(msg) })
	if flat1453 != nil {
		p.write(*flat1453)
		return nil
	} else {
		fields1450 := msg
		p.write("(")
		p.write("key_types")
		p.indentSexp()
		if !(len(fields1450) == 0) {
			p.newline()
			for i1452, elem1451 := range fields1450 {
				if (i1452 > 0) {
					p.newline()
				}
				p.pretty_type(elem1451)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_betree_info_value_types(msg []*pb.Type) interface{} {
	flat1457 := p.tryFlat(msg, func() { p.pretty_betree_info_value_types(msg) })
	if flat1457 != nil {
		p.write(*flat1457)
		return nil
	} else {
		fields1454 := msg
		p.write("(")
		p.write("value_types")
		p.indentSexp()
		if !(len(fields1454) == 0) {
			p.newline()
			for i1456, elem1455 := range fields1454 {
				if (i1456 > 0) {
					p.newline()
				}
				p.pretty_type(elem1455)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csv_data(msg *pb.CSVData) interface{} {
	flat1467 := p.tryFlat(msg, func() { p.pretty_csv_data(msg) })
	if flat1467 != nil {
		p.write(*flat1467)
		return nil
	} else {
		_dollar_dollar := msg
		_t1852 := p.deconstruct_csv_data_columns_optional(_dollar_dollar)
		_t1853 := p.deconstruct_csv_data_relations_optional(_dollar_dollar)
		fields1458 := []interface{}{_dollar_dollar.GetLocator(), _dollar_dollar.GetConfig(), _t1852, _t1853, _dollar_dollar.GetAsof()}
		unwrapped_fields1459 := fields1458
		p.write("(")
		p.write("csv_data")
		p.indentSexp()
		p.newline()
		field1460 := unwrapped_fields1459[0].(*pb.CSVLocator)
		p.pretty_csvlocator(field1460)
		p.newline()
		field1461 := unwrapped_fields1459[1].(*pb.CSVConfig)
		p.pretty_csv_config(field1461)
		field1462 := unwrapped_fields1459[2].([]*pb.GNFColumn)
		if field1462 != nil {
			p.newline()
			opt_val1463 := field1462
			p.pretty_gnf_columns(opt_val1463)
		}
		field1464 := unwrapped_fields1459[3].(*pb.TargetRelations)
		if field1464 != nil {
			p.newline()
			opt_val1465 := field1464
			p.pretty_target_relations(opt_val1465)
		}
		p.newline()
		field1466 := unwrapped_fields1459[4].(string)
		p.pretty_csv_asof(field1466)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csvlocator(msg *pb.CSVLocator) interface{} {
	flat1476 := p.tryFlat(msg, func() { p.pretty_csvlocator(msg) })
	if flat1476 != nil {
		p.write(*flat1476)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1854 []string
		if !(len(_dollar_dollar.GetPaths()) == 0) {
			_t1854 = _dollar_dollar.GetPaths()
		}
		var _t1855 *string
		if string(_dollar_dollar.GetInlineData()) != "" {
			_t1855 = ptr(string(_dollar_dollar.GetInlineData()))
		}
		var _t1856 *bool
		if _dollar_dollar.GetSkipMissingFiles() {
			_t1856 = ptr(true)
		}
		fields1468 := []interface{}{_t1854, _t1855, _t1856}
		unwrapped_fields1469 := fields1468
		p.write("(")
		p.write("csv_locator")
		p.indentSexp()
		field1470 := unwrapped_fields1469[0].([]string)
		if field1470 != nil {
			p.newline()
			opt_val1471 := field1470
			p.pretty_csv_locator_paths(opt_val1471)
		}
		field1472 := unwrapped_fields1469[1].(*string)
		if field1472 != nil {
			p.newline()
			opt_val1473 := *field1472
			p.pretty_csv_locator_inline_data(opt_val1473)
		}
		field1474 := unwrapped_fields1469[2].(*bool)
		if field1474 != nil {
			p.newline()
			opt_val1475 := *field1474
			p.pretty_csv_locator_skip_missing_files(opt_val1475)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csv_locator_paths(msg []string) interface{} {
	flat1480 := p.tryFlat(msg, func() { p.pretty_csv_locator_paths(msg) })
	if flat1480 != nil {
		p.write(*flat1480)
		return nil
	} else {
		fields1477 := msg
		p.write("(")
		p.write("paths")
		p.indentSexp()
		if !(len(fields1477) == 0) {
			p.newline()
			for i1479, elem1478 := range fields1477 {
				if (i1479 > 0) {
					p.newline()
				}
				p.write(p.formatStringValue(elem1478))
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csv_locator_inline_data(msg string) interface{} {
	flat1482 := p.tryFlat(msg, func() { p.pretty_csv_locator_inline_data(msg) })
	if flat1482 != nil {
		p.write(*flat1482)
		return nil
	} else {
		fields1481 := msg
		p.write("(")
		p.write("inline_data")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1481))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csv_locator_skip_missing_files(msg bool) interface{} {
	flat1484 := p.tryFlat(msg, func() { p.pretty_csv_locator_skip_missing_files(msg) })
	if flat1484 != nil {
		p.write(*flat1484)
		return nil
	} else {
		fields1483 := msg
		p.write("(")
		p.write("skip_missing_files")
		p.indentSexp()
		p.newline()
		p.pretty_boolean_value(fields1483)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csv_config(msg *pb.CSVConfig) interface{} {
	flat1490 := p.tryFlat(msg, func() { p.pretty_csv_config(msg) })
	if flat1490 != nil {
		p.write(*flat1490)
		return nil
	} else {
		_dollar_dollar := msg
		_t1857 := p.deconstruct_csv_config(_dollar_dollar)
		_t1858 := p.deconstruct_csv_storage_integration_optional(_dollar_dollar)
		fields1485 := []interface{}{_t1857, _t1858}
		unwrapped_fields1486 := fields1485
		p.write("(")
		p.write("csv_config")
		p.indentSexp()
		p.newline()
		field1487 := unwrapped_fields1486[0].([][]interface{})
		p.pretty_config_dict(field1487)
		field1488 := unwrapped_fields1486[1].([][]interface{})
		if field1488 != nil {
			p.newline()
			opt_val1489 := field1488
			p.pretty__storage_integration(opt_val1489)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty__storage_integration(msg [][]interface{}) interface{} {
	flat1492 := p.tryFlat(msg, func() { p.pretty__storage_integration(msg) })
	if flat1492 != nil {
		p.write(*flat1492)
		return nil
	} else {
		fields1491 := msg
		p.write("(")
		p.write("storage_integration")
		p.indentSexp()
		p.newline()
		p.pretty_config_dict(fields1491)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_gnf_columns(msg []*pb.GNFColumn) interface{} {
	flat1496 := p.tryFlat(msg, func() { p.pretty_gnf_columns(msg) })
	if flat1496 != nil {
		p.write(*flat1496)
		return nil
	} else {
		fields1493 := msg
		p.write("(")
		p.write("columns")
		p.indentSexp()
		if !(len(fields1493) == 0) {
			p.newline()
			for i1495, elem1494 := range fields1493 {
				if (i1495 > 0) {
					p.newline()
				}
				p.pretty_gnf_column(elem1494)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_gnf_column(msg *pb.GNFColumn) interface{} {
	flat1505 := p.tryFlat(msg, func() { p.pretty_gnf_column(msg) })
	if flat1505 != nil {
		p.write(*flat1505)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1859 *pb.RelationId
		if hasProtoField(_dollar_dollar, "target_id") {
			_t1859 = _dollar_dollar.GetTargetId()
		}
		fields1497 := []interface{}{_dollar_dollar.GetColumnPath(), _t1859, _dollar_dollar.GetTypes()}
		unwrapped_fields1498 := fields1497
		p.write("(")
		p.write("column")
		p.indentSexp()
		p.newline()
		field1499 := unwrapped_fields1498[0].([]string)
		p.pretty_gnf_column_path(field1499)
		field1500 := unwrapped_fields1498[1].(*pb.RelationId)
		if field1500 != nil {
			p.newline()
			opt_val1501 := field1500
			p.pretty_relation_id(opt_val1501)
		}
		p.newline()
		p.write("[")
		field1502 := unwrapped_fields1498[2].([]*pb.Type)
		for i1504, elem1503 := range field1502 {
			if (i1504 > 0) {
				p.newline()
			}
			p.pretty_type(elem1503)
		}
		p.write("]")
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_gnf_column_path(msg []string) interface{} {
	flat1512 := p.tryFlat(msg, func() { p.pretty_gnf_column_path(msg) })
	if flat1512 != nil {
		p.write(*flat1512)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1860 *string
		if int64(len(_dollar_dollar)) == 1 {
			_t1860 = ptr(_dollar_dollar[0])
		}
		deconstruct_result1510 := _t1860
		if deconstruct_result1510 != nil {
			unwrapped1511 := *deconstruct_result1510
			p.write(p.formatStringValue(unwrapped1511))
		} else {
			_dollar_dollar := msg
			var _t1861 []string
			if int64(len(_dollar_dollar)) != 1 {
				_t1861 = _dollar_dollar
			}
			deconstruct_result1506 := _t1861
			if deconstruct_result1506 != nil {
				unwrapped1507 := deconstruct_result1506
				p.write("[")
				p.indent()
				for i1509, elem1508 := range unwrapped1507 {
					if (i1509 > 0) {
						p.newline()
					}
					p.write(p.formatStringValue(elem1508))
				}
				p.dedent()
				p.write("]")
			} else {
				panic(ParseError{msg: "No matching rule for gnf_column_path"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_target_relations(msg *pb.TargetRelations) interface{} {
	flat1519 := p.tryFlat(msg, func() { p.pretty_target_relations(msg) })
	if flat1519 != nil {
		p.write(*flat1519)
		return nil
	} else {
		_dollar_dollar := msg
		_t1862 := p.deconstruct_relation_keys(_dollar_dollar)
		_t1863 := p.deconstruct_load_errors_optional(_dollar_dollar)
		fields1513 := []interface{}{_t1862, _dollar_dollar, _t1863}
		unwrapped_fields1514 := fields1513
		p.write("(")
		p.write("relations")
		p.indentSexp()
		p.newline()
		field1515 := unwrapped_fields1514[0].([]interface{})
		p.pretty_relation_keys(field1515)
		p.newline()
		field1516 := unwrapped_fields1514[1].(*pb.TargetRelations)
		p.pretty_relation_body(field1516)
		field1517 := unwrapped_fields1514[2].(*pb.RelationId)
		if field1517 != nil {
			p.newline()
			opt_val1518 := field1517
			p.pretty_load_errors(opt_val1518)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_relation_keys(msg []interface{}) interface{} {
	flat1526 := p.tryFlat(msg, func() { p.pretty_relation_keys(msg) })
	if flat1526 != nil {
		p.write(*flat1526)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1864 []*pb.NamedColumn
		if !(_dollar_dollar[1].(bool)) {
			_t1864 = _dollar_dollar[0].([]*pb.NamedColumn)
		}
		deconstruct_result1522 := _t1864
		if deconstruct_result1522 != nil {
			unwrapped1523 := deconstruct_result1522
			p.write("(")
			p.write("keys")
			p.indentSexp()
			if !(len(unwrapped1523) == 0) {
				p.newline()
				for i1525, elem1524 := range unwrapped1523 {
					if (i1525 > 0) {
						p.newline()
					}
					p.pretty_named_column(elem1524)
				}
			}
			p.dedent()
			p.write(")")
		} else {
			_dollar_dollar := msg
			var _t1865 []interface{}
			if _dollar_dollar[1].(bool) {
				_t1865 = []interface{}{}
			}
			deconstruct_result1520 := _t1865
			if deconstruct_result1520 != nil {
				unwrapped1521 := deconstruct_result1520
				_ = unwrapped1521
				p.write("(")
				p.write("keys")
				p.newline()
				p.write("synthetic")
				p.write(")")
			} else {
				panic(ParseError{msg: "No matching rule for relation_keys"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_named_column(msg *pb.NamedColumn) interface{} {
	flat1531 := p.tryFlat(msg, func() { p.pretty_named_column(msg) })
	if flat1531 != nil {
		p.write(*flat1531)
		return nil
	} else {
		_dollar_dollar := msg
		fields1527 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetType()}
		unwrapped_fields1528 := fields1527
		p.write("(")
		p.write("column")
		p.indentSexp()
		p.newline()
		field1529 := unwrapped_fields1528[0].(string)
		p.write(p.formatStringValue(field1529))
		p.newline()
		field1530 := unwrapped_fields1528[1].(*pb.Type)
		p.pretty_type(field1530)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_relation_body(msg *pb.TargetRelations) interface{} {
	flat1538 := p.tryFlat(msg, func() { p.pretty_relation_body(msg) })
	if flat1538 != nil {
		p.write(*flat1538)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1866 []*pb.TargetRelation
		if hasProtoField(_dollar_dollar, "plain") {
			_t1866 = _dollar_dollar.GetPlain().GetTargets()
		}
		deconstruct_result1536 := _t1866
		if deconstruct_result1536 != nil {
			unwrapped1537 := deconstruct_result1536
			p.pretty_non_cdc_relations(unwrapped1537)
		} else {
			_dollar_dollar := msg
			var _t1867 []interface{}
			if hasProtoField(_dollar_dollar, "cdc") {
				_t1867 = []interface{}{_dollar_dollar.GetCdc().GetInserts(), _dollar_dollar.GetCdc().GetDeletes()}
			}
			deconstruct_result1532 := _t1867
			if deconstruct_result1532 != nil {
				unwrapped1533 := deconstruct_result1532
				field1534 := unwrapped1533[0].([]*pb.TargetRelation)
				p.pretty_cdc_inserts(field1534)
				p.write(" ")
				field1535 := unwrapped1533[1].([]*pb.TargetRelation)
				p.pretty_cdc_deletes(field1535)
			} else {
				panic(ParseError{msg: "No matching rule for relation_body"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_non_cdc_relations(msg []*pb.TargetRelation) interface{} {
	flat1542 := p.tryFlat(msg, func() { p.pretty_non_cdc_relations(msg) })
	if flat1542 != nil {
		p.write(*flat1542)
		return nil
	} else {
		fields1539 := msg
		for i1541, elem1540 := range fields1539 {
			if (i1541 > 0) {
				p.newline()
			}
			p.pretty_target_relation(elem1540)
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_target_relation(msg *pb.TargetRelation) interface{} {
	flat1549 := p.tryFlat(msg, func() { p.pretty_target_relation(msg) })
	if flat1549 != nil {
		p.write(*flat1549)
		return nil
	} else {
		_dollar_dollar := msg
		fields1543 := []interface{}{_dollar_dollar.GetTargetId(), _dollar_dollar.GetValues()}
		unwrapped_fields1544 := fields1543
		p.write("(")
		p.write("relation")
		p.indentSexp()
		p.newline()
		field1545 := unwrapped_fields1544[0].(*pb.RelationId)
		p.pretty_relation_id(field1545)
		field1546 := unwrapped_fields1544[1].([]*pb.NamedColumn)
		if !(len(field1546) == 0) {
			p.newline()
			for i1548, elem1547 := range field1546 {
				if (i1548 > 0) {
					p.newline()
				}
				p.pretty_named_column(elem1547)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_cdc_inserts(msg []*pb.TargetRelation) interface{} {
	flat1553 := p.tryFlat(msg, func() { p.pretty_cdc_inserts(msg) })
	if flat1553 != nil {
		p.write(*flat1553)
		return nil
	} else {
		fields1550 := msg
		p.write("(")
		p.write("inserts")
		p.indentSexp()
		if !(len(fields1550) == 0) {
			p.newline()
			for i1552, elem1551 := range fields1550 {
				if (i1552 > 0) {
					p.newline()
				}
				p.pretty_target_relation(elem1551)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_cdc_deletes(msg []*pb.TargetRelation) interface{} {
	flat1557 := p.tryFlat(msg, func() { p.pretty_cdc_deletes(msg) })
	if flat1557 != nil {
		p.write(*flat1557)
		return nil
	} else {
		fields1554 := msg
		p.write("(")
		p.write("deletes")
		p.indentSexp()
		if !(len(fields1554) == 0) {
			p.newline()
			for i1556, elem1555 := range fields1554 {
				if (i1556 > 0) {
					p.newline()
				}
				p.pretty_target_relation(elem1555)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_load_errors(msg *pb.RelationId) interface{} {
	flat1559 := p.tryFlat(msg, func() { p.pretty_load_errors(msg) })
	if flat1559 != nil {
		p.write(*flat1559)
		return nil
	} else {
		fields1558 := msg
		p.write("(")
		p.write("load_errors")
		p.indentSexp()
		p.newline()
		p.pretty_relation_id(fields1558)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csv_asof(msg string) interface{} {
	flat1561 := p.tryFlat(msg, func() { p.pretty_csv_asof(msg) })
	if flat1561 != nil {
		p.write(*flat1561)
		return nil
	} else {
		fields1560 := msg
		p.write("(")
		p.write("asof")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1560))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_data(msg *pb.IcebergData) interface{} {
	flat1575 := p.tryFlat(msg, func() { p.pretty_iceberg_data(msg) })
	if flat1575 != nil {
		p.write(*flat1575)
		return nil
	} else {
		_dollar_dollar := msg
		_t1868 := p.deconstruct_iceberg_data_columns_optional(_dollar_dollar)
		_t1869 := p.deconstruct_iceberg_data_relations_optional(_dollar_dollar)
		_t1870 := p.deconstruct_iceberg_data_from_snapshot_optional(_dollar_dollar)
		_t1871 := p.deconstruct_iceberg_data_to_snapshot_optional(_dollar_dollar)
		fields1562 := []interface{}{_dollar_dollar.GetLocator(), _dollar_dollar.GetConfig(), _t1868, _t1869, _t1870, _t1871, _dollar_dollar.GetReturnsDelta()}
		unwrapped_fields1563 := fields1562
		p.write("(")
		p.write("iceberg_data")
		p.indentSexp()
		p.newline()
		field1564 := unwrapped_fields1563[0].(*pb.IcebergLocator)
		p.pretty_iceberg_locator(field1564)
		p.newline()
		field1565 := unwrapped_fields1563[1].(*pb.IcebergCatalogConfig)
		p.pretty_iceberg_catalog_config(field1565)
		field1566 := unwrapped_fields1563[2].([]*pb.GNFColumn)
		if field1566 != nil {
			p.newline()
			opt_val1567 := field1566
			p.pretty_gnf_columns(opt_val1567)
		}
		field1568 := unwrapped_fields1563[3].(*pb.TargetRelations)
		if field1568 != nil {
			p.newline()
			opt_val1569 := field1568
			p.pretty_target_relations(opt_val1569)
		}
		field1570 := unwrapped_fields1563[4].(*string)
		if field1570 != nil {
			p.newline()
			opt_val1571 := *field1570
			p.pretty_iceberg_from_snapshot(opt_val1571)
		}
		field1572 := unwrapped_fields1563[5].(*string)
		if field1572 != nil {
			p.newline()
			opt_val1573 := *field1572
			p.pretty_iceberg_to_snapshot(opt_val1573)
		}
		p.newline()
		field1574 := unwrapped_fields1563[6].(bool)
		p.pretty_boolean_value(field1574)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_locator(msg *pb.IcebergLocator) interface{} {
	flat1581 := p.tryFlat(msg, func() { p.pretty_iceberg_locator(msg) })
	if flat1581 != nil {
		p.write(*flat1581)
		return nil
	} else {
		_dollar_dollar := msg
		fields1576 := []interface{}{_dollar_dollar.GetTableName(), _dollar_dollar.GetNamespace(), _dollar_dollar.GetWarehouse()}
		unwrapped_fields1577 := fields1576
		p.write("(")
		p.write("iceberg_locator")
		p.indentSexp()
		p.newline()
		field1578 := unwrapped_fields1577[0].(string)
		p.pretty_iceberg_locator_table_name(field1578)
		p.newline()
		field1579 := unwrapped_fields1577[1].([]string)
		p.pretty_iceberg_locator_namespace(field1579)
		p.newline()
		field1580 := unwrapped_fields1577[2].(string)
		p.pretty_iceberg_locator_warehouse(field1580)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_locator_table_name(msg string) interface{} {
	flat1583 := p.tryFlat(msg, func() { p.pretty_iceberg_locator_table_name(msg) })
	if flat1583 != nil {
		p.write(*flat1583)
		return nil
	} else {
		fields1582 := msg
		p.write("(")
		p.write("table_name")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1582))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_locator_namespace(msg []string) interface{} {
	flat1587 := p.tryFlat(msg, func() { p.pretty_iceberg_locator_namespace(msg) })
	if flat1587 != nil {
		p.write(*flat1587)
		return nil
	} else {
		fields1584 := msg
		p.write("(")
		p.write("namespace")
		p.indentSexp()
		if !(len(fields1584) == 0) {
			p.newline()
			for i1586, elem1585 := range fields1584 {
				if (i1586 > 0) {
					p.newline()
				}
				p.write(p.formatStringValue(elem1585))
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_locator_warehouse(msg string) interface{} {
	flat1589 := p.tryFlat(msg, func() { p.pretty_iceberg_locator_warehouse(msg) })
	if flat1589 != nil {
		p.write(*flat1589)
		return nil
	} else {
		fields1588 := msg
		p.write("(")
		p.write("warehouse")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1588))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_catalog_config(msg *pb.IcebergCatalogConfig) interface{} {
	flat1597 := p.tryFlat(msg, func() { p.pretty_iceberg_catalog_config(msg) })
	if flat1597 != nil {
		p.write(*flat1597)
		return nil
	} else {
		_dollar_dollar := msg
		_t1872 := p.deconstruct_iceberg_catalog_config_scope_optional(_dollar_dollar)
		fields1590 := []interface{}{_dollar_dollar.GetCatalogUri(), _t1872, dictToPairs(_dollar_dollar.GetProperties()), dictToPairs(_dollar_dollar.GetAuthProperties())}
		unwrapped_fields1591 := fields1590
		p.write("(")
		p.write("iceberg_catalog_config")
		p.indentSexp()
		p.newline()
		field1592 := unwrapped_fields1591[0].(string)
		p.pretty_iceberg_catalog_uri(field1592)
		field1593 := unwrapped_fields1591[1].(*string)
		if field1593 != nil {
			p.newline()
			opt_val1594 := *field1593
			p.pretty_iceberg_catalog_config_scope(opt_val1594)
		}
		p.newline()
		field1595 := unwrapped_fields1591[2].([][]interface{})
		p.pretty_iceberg_properties(field1595)
		p.newline()
		field1596 := unwrapped_fields1591[3].([][]interface{})
		p.pretty_iceberg_auth_properties(field1596)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_catalog_uri(msg string) interface{} {
	flat1599 := p.tryFlat(msg, func() { p.pretty_iceberg_catalog_uri(msg) })
	if flat1599 != nil {
		p.write(*flat1599)
		return nil
	} else {
		fields1598 := msg
		p.write("(")
		p.write("catalog_uri")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1598))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_catalog_config_scope(msg string) interface{} {
	flat1601 := p.tryFlat(msg, func() { p.pretty_iceberg_catalog_config_scope(msg) })
	if flat1601 != nil {
		p.write(*flat1601)
		return nil
	} else {
		fields1600 := msg
		p.write("(")
		p.write("scope")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1600))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_properties(msg [][]interface{}) interface{} {
	flat1605 := p.tryFlat(msg, func() { p.pretty_iceberg_properties(msg) })
	if flat1605 != nil {
		p.write(*flat1605)
		return nil
	} else {
		fields1602 := msg
		p.write("(")
		p.write("properties")
		p.indentSexp()
		if !(len(fields1602) == 0) {
			p.newline()
			for i1604, elem1603 := range fields1602 {
				if (i1604 > 0) {
					p.newline()
				}
				p.pretty_iceberg_property_entry(elem1603)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_property_entry(msg []interface{}) interface{} {
	flat1610 := p.tryFlat(msg, func() { p.pretty_iceberg_property_entry(msg) })
	if flat1610 != nil {
		p.write(*flat1610)
		return nil
	} else {
		_dollar_dollar := msg
		fields1606 := []interface{}{_dollar_dollar[0].(string), _dollar_dollar[1].(string)}
		unwrapped_fields1607 := fields1606
		p.write("(")
		p.write("prop")
		p.indentSexp()
		p.newline()
		field1608 := unwrapped_fields1607[0].(string)
		p.write(p.formatStringValue(field1608))
		p.newline()
		field1609 := unwrapped_fields1607[1].(string)
		p.write(p.formatStringValue(field1609))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_auth_properties(msg [][]interface{}) interface{} {
	flat1614 := p.tryFlat(msg, func() { p.pretty_iceberg_auth_properties(msg) })
	if flat1614 != nil {
		p.write(*flat1614)
		return nil
	} else {
		fields1611 := msg
		p.write("(")
		p.write("auth_properties")
		p.indentSexp()
		if !(len(fields1611) == 0) {
			p.newline()
			for i1613, elem1612 := range fields1611 {
				if (i1613 > 0) {
					p.newline()
				}
				p.pretty_iceberg_masked_property_entry(elem1612)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_masked_property_entry(msg []interface{}) interface{} {
	flat1619 := p.tryFlat(msg, func() { p.pretty_iceberg_masked_property_entry(msg) })
	if flat1619 != nil {
		p.write(*flat1619)
		return nil
	} else {
		_dollar_dollar := msg
		_t1873 := p.mask_secret_value(_dollar_dollar)
		fields1615 := []interface{}{_dollar_dollar[0].(string), _t1873}
		unwrapped_fields1616 := fields1615
		p.write("(")
		p.write("prop")
		p.indentSexp()
		p.newline()
		field1617 := unwrapped_fields1616[0].(string)
		p.write(p.formatStringValue(field1617))
		p.newline()
		field1618 := unwrapped_fields1616[1].(string)
		p.write(p.formatStringValue(field1618))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_from_snapshot(msg string) interface{} {
	flat1621 := p.tryFlat(msg, func() { p.pretty_iceberg_from_snapshot(msg) })
	if flat1621 != nil {
		p.write(*flat1621)
		return nil
	} else {
		fields1620 := msg
		p.write("(")
		p.write("from_snapshot")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1620))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_to_snapshot(msg string) interface{} {
	flat1623 := p.tryFlat(msg, func() { p.pretty_iceberg_to_snapshot(msg) })
	if flat1623 != nil {
		p.write(*flat1623)
		return nil
	} else {
		fields1622 := msg
		p.write("(")
		p.write("to_snapshot")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1622))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_undefine(msg *pb.Undefine) interface{} {
	flat1626 := p.tryFlat(msg, func() { p.pretty_undefine(msg) })
	if flat1626 != nil {
		p.write(*flat1626)
		return nil
	} else {
		_dollar_dollar := msg
		fields1624 := _dollar_dollar.GetFragmentId()
		unwrapped_fields1625 := fields1624
		p.write("(")
		p.write("undefine")
		p.indentSexp()
		p.newline()
		p.pretty_fragment_id(unwrapped_fields1625)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_context(msg *pb.Context) interface{} {
	flat1631 := p.tryFlat(msg, func() { p.pretty_context(msg) })
	if flat1631 != nil {
		p.write(*flat1631)
		return nil
	} else {
		_dollar_dollar := msg
		fields1627 := _dollar_dollar.GetRelations()
		unwrapped_fields1628 := fields1627
		p.write("(")
		p.write("context")
		p.indentSexp()
		if !(len(unwrapped_fields1628) == 0) {
			p.newline()
			for i1630, elem1629 := range unwrapped_fields1628 {
				if (i1630 > 0) {
					p.newline()
				}
				p.pretty_relation_id(elem1629)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_snapshot(msg *pb.Snapshot) interface{} {
	flat1638 := p.tryFlat(msg, func() { p.pretty_snapshot(msg) })
	if flat1638 != nil {
		p.write(*flat1638)
		return nil
	} else {
		_dollar_dollar := msg
		fields1632 := []interface{}{_dollar_dollar.GetPrefix(), _dollar_dollar.GetMappings()}
		unwrapped_fields1633 := fields1632
		p.write("(")
		p.write("snapshot")
		p.indentSexp()
		p.newline()
		field1634 := unwrapped_fields1633[0].([]string)
		p.pretty_edb_path(field1634)
		field1635 := unwrapped_fields1633[1].([]*pb.SnapshotMapping)
		if !(len(field1635) == 0) {
			p.newline()
			for i1637, elem1636 := range field1635 {
				if (i1637 > 0) {
					p.newline()
				}
				p.pretty_snapshot_mapping(elem1636)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_snapshot_mapping(msg *pb.SnapshotMapping) interface{} {
	flat1643 := p.tryFlat(msg, func() { p.pretty_snapshot_mapping(msg) })
	if flat1643 != nil {
		p.write(*flat1643)
		return nil
	} else {
		_dollar_dollar := msg
		fields1639 := []interface{}{_dollar_dollar.GetDestinationPath(), _dollar_dollar.GetSourceRelation()}
		unwrapped_fields1640 := fields1639
		field1641 := unwrapped_fields1640[0].([]string)
		p.pretty_edb_path(field1641)
		p.write(" ")
		field1642 := unwrapped_fields1640[1].(*pb.RelationId)
		p.pretty_relation_id(field1642)
	}
	return nil
}

func (p *PrettyPrinter) pretty_epoch_reads(msg []*pb.Read) interface{} {
	flat1647 := p.tryFlat(msg, func() { p.pretty_epoch_reads(msg) })
	if flat1647 != nil {
		p.write(*flat1647)
		return nil
	} else {
		fields1644 := msg
		p.write("(")
		p.write("reads")
		p.indentSexp()
		if !(len(fields1644) == 0) {
			p.newline()
			for i1646, elem1645 := range fields1644 {
				if (i1646 > 0) {
					p.newline()
				}
				p.pretty_read(elem1645)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_read(msg *pb.Read) interface{} {
	flat1658 := p.tryFlat(msg, func() { p.pretty_read(msg) })
	if flat1658 != nil {
		p.write(*flat1658)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1874 *pb.Demand
		if hasProtoField(_dollar_dollar, "demand") {
			_t1874 = _dollar_dollar.GetDemand()
		}
		deconstruct_result1656 := _t1874
		if deconstruct_result1656 != nil {
			unwrapped1657 := deconstruct_result1656
			p.pretty_demand(unwrapped1657)
		} else {
			_dollar_dollar := msg
			var _t1875 *pb.Output
			if hasProtoField(_dollar_dollar, "output") {
				_t1875 = _dollar_dollar.GetOutput()
			}
			deconstruct_result1654 := _t1875
			if deconstruct_result1654 != nil {
				unwrapped1655 := deconstruct_result1654
				p.pretty_output(unwrapped1655)
			} else {
				_dollar_dollar := msg
				var _t1876 *pb.WhatIf
				if hasProtoField(_dollar_dollar, "what_if") {
					_t1876 = _dollar_dollar.GetWhatIf()
				}
				deconstruct_result1652 := _t1876
				if deconstruct_result1652 != nil {
					unwrapped1653 := deconstruct_result1652
					p.pretty_what_if(unwrapped1653)
				} else {
					_dollar_dollar := msg
					var _t1877 *pb.Abort
					if hasProtoField(_dollar_dollar, "abort") {
						_t1877 = _dollar_dollar.GetAbort()
					}
					deconstruct_result1650 := _t1877
					if deconstruct_result1650 != nil {
						unwrapped1651 := deconstruct_result1650
						p.pretty_abort(unwrapped1651)
					} else {
						_dollar_dollar := msg
						var _t1878 *pb.Export
						if hasProtoField(_dollar_dollar, "export") {
							_t1878 = _dollar_dollar.GetExport()
						}
						deconstruct_result1648 := _t1878
						if deconstruct_result1648 != nil {
							unwrapped1649 := deconstruct_result1648
							p.pretty_export(unwrapped1649)
						} else {
							panic(ParseError{msg: "No matching rule for read"})
						}
					}
				}
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_demand(msg *pb.Demand) interface{} {
	flat1661 := p.tryFlat(msg, func() { p.pretty_demand(msg) })
	if flat1661 != nil {
		p.write(*flat1661)
		return nil
	} else {
		_dollar_dollar := msg
		fields1659 := _dollar_dollar.GetRelationId()
		unwrapped_fields1660 := fields1659
		p.write("(")
		p.write("demand")
		p.indentSexp()
		p.newline()
		p.pretty_relation_id(unwrapped_fields1660)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_output(msg *pb.Output) interface{} {
	flat1666 := p.tryFlat(msg, func() { p.pretty_output(msg) })
	if flat1666 != nil {
		p.write(*flat1666)
		return nil
	} else {
		_dollar_dollar := msg
		fields1662 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetRelationId()}
		unwrapped_fields1663 := fields1662
		p.write("(")
		p.write("output")
		p.indentSexp()
		p.newline()
		field1664 := unwrapped_fields1663[0].(string)
		p.pretty_name(field1664)
		p.newline()
		field1665 := unwrapped_fields1663[1].(*pb.RelationId)
		p.pretty_relation_id(field1665)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_what_if(msg *pb.WhatIf) interface{} {
	flat1671 := p.tryFlat(msg, func() { p.pretty_what_if(msg) })
	if flat1671 != nil {
		p.write(*flat1671)
		return nil
	} else {
		_dollar_dollar := msg
		fields1667 := []interface{}{_dollar_dollar.GetBranch(), _dollar_dollar.GetEpoch()}
		unwrapped_fields1668 := fields1667
		p.write("(")
		p.write("what_if")
		p.indentSexp()
		p.newline()
		field1669 := unwrapped_fields1668[0].(string)
		p.pretty_name(field1669)
		p.newline()
		field1670 := unwrapped_fields1668[1].(*pb.Epoch)
		p.pretty_epoch(field1670)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_abort(msg *pb.Abort) interface{} {
	flat1677 := p.tryFlat(msg, func() { p.pretty_abort(msg) })
	if flat1677 != nil {
		p.write(*flat1677)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1879 *string
		if _dollar_dollar.GetName() != "abort" {
			_t1879 = ptr(_dollar_dollar.GetName())
		}
		fields1672 := []interface{}{_t1879, _dollar_dollar.GetRelationId()}
		unwrapped_fields1673 := fields1672
		p.write("(")
		p.write("abort")
		p.indentSexp()
		field1674 := unwrapped_fields1673[0].(*string)
		if field1674 != nil {
			p.newline()
			opt_val1675 := *field1674
			p.pretty_name(opt_val1675)
		}
		p.newline()
		field1676 := unwrapped_fields1673[1].(*pb.RelationId)
		p.pretty_relation_id(field1676)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_export(msg *pb.Export) interface{} {
	flat1682 := p.tryFlat(msg, func() { p.pretty_export(msg) })
	if flat1682 != nil {
		p.write(*flat1682)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1880 *pb.ExportCSVConfig
		if hasProtoField(_dollar_dollar, "csv_config") {
			_t1880 = _dollar_dollar.GetCsvConfig()
		}
		deconstruct_result1680 := _t1880
		if deconstruct_result1680 != nil {
			unwrapped1681 := deconstruct_result1680
			p.write("(")
			p.write("export")
			p.indentSexp()
			p.newline()
			p.pretty_export_csv_config(unwrapped1681)
			p.dedent()
			p.write(")")
		} else {
			_dollar_dollar := msg
			var _t1881 *pb.ExportIcebergConfig
			if hasProtoField(_dollar_dollar, "iceberg_config") {
				_t1881 = _dollar_dollar.GetIcebergConfig()
			}
			deconstruct_result1678 := _t1881
			if deconstruct_result1678 != nil {
				unwrapped1679 := deconstruct_result1678
				p.write("(")
				p.write("export_iceberg")
				p.indentSexp()
				p.newline()
				p.pretty_export_iceberg_config(unwrapped1679)
				p.dedent()
				p.write(")")
			} else {
				panic(ParseError{msg: "No matching rule for export"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_csv_config(msg *pb.ExportCSVConfig) interface{} {
	flat1693 := p.tryFlat(msg, func() { p.pretty_export_csv_config(msg) })
	if flat1693 != nil {
		p.write(*flat1693)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1882 []interface{}
		if int64(len(_dollar_dollar.GetDataColumns())) == 0 {
			_t1883 := p.deconstruct_export_csv_output_location(_dollar_dollar)
			_t1882 = []interface{}{_t1883, _dollar_dollar.GetCsvSource(), _dollar_dollar.GetCsvConfig()}
		}
		deconstruct_result1688 := _t1882
		if deconstruct_result1688 != nil {
			unwrapped1689 := deconstruct_result1688
			p.write("(")
			p.write("export_csv_config_v2")
			p.indentSexp()
			p.newline()
			field1690 := unwrapped1689[0].([]interface{})
			p.pretty_export_csv_output_location(field1690)
			p.newline()
			field1691 := unwrapped1689[1].(*pb.ExportCSVSource)
			p.pretty_export_csv_source(field1691)
			p.newline()
			field1692 := unwrapped1689[2].(*pb.CSVConfig)
			p.pretty_csv_config(field1692)
			p.dedent()
			p.write(")")
		} else {
			_dollar_dollar := msg
			var _t1884 []interface{}
			if int64(len(_dollar_dollar.GetDataColumns())) != 0 {
				_t1885 := p.deconstruct_export_csv_config(_dollar_dollar)
				_t1884 = []interface{}{_dollar_dollar.GetPath(), _dollar_dollar.GetDataColumns(), _t1885}
			}
			deconstruct_result1683 := _t1884
			if deconstruct_result1683 != nil {
				unwrapped1684 := deconstruct_result1683
				p.write("(")
				p.write("export_csv_config")
				p.indentSexp()
				p.newline()
				field1685 := unwrapped1684[0].(string)
				p.pretty_export_csv_path(field1685)
				p.newline()
				field1686 := unwrapped1684[1].([]*pb.ExportCSVColumn)
				p.pretty_export_csv_columns_list(field1686)
				p.newline()
				field1687 := unwrapped1684[2].([][]interface{})
				p.pretty_config_dict(field1687)
				p.dedent()
				p.write(")")
			} else {
				panic(ParseError{msg: "No matching rule for export_csv_config"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_csv_output_location(msg []interface{}) interface{} {
	flat1698 := p.tryFlat(msg, func() { p.pretty_export_csv_output_location(msg) })
	if flat1698 != nil {
		p.write(*flat1698)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1886 *string
		if _dollar_dollar[0].(string) != "" {
			_t1886 = ptr(_dollar_dollar[0].(string))
		}
		deconstruct_result1696 := _t1886
		if deconstruct_result1696 != nil {
			unwrapped1697 := *deconstruct_result1696
			p.write("(")
			p.write("path")
			p.indentSexp()
			p.newline()
			p.write(p.formatStringValue(unwrapped1697))
			p.dedent()
			p.write(")")
		} else {
			_dollar_dollar := msg
			var _t1887 *string
			if _dollar_dollar[1].(string) != "" {
				_t1887 = ptr(_dollar_dollar[1].(string))
			}
			deconstruct_result1694 := _t1887
			if deconstruct_result1694 != nil {
				unwrapped1695 := *deconstruct_result1694
				p.write("(")
				p.write("transaction_output_name")
				p.indentSexp()
				p.newline()
				p.pretty_name(unwrapped1695)
				p.dedent()
				p.write(")")
			} else {
				panic(ParseError{msg: "No matching rule for export_csv_output_location"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_csv_source(msg *pb.ExportCSVSource) interface{} {
	flat1705 := p.tryFlat(msg, func() { p.pretty_export_csv_source(msg) })
	if flat1705 != nil {
		p.write(*flat1705)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1888 []*pb.ExportCSVColumn
		if hasProtoField(_dollar_dollar, "gnf_columns") {
			_t1888 = _dollar_dollar.GetGnfColumns().GetColumns()
		}
		deconstruct_result1701 := _t1888
		if deconstruct_result1701 != nil {
			unwrapped1702 := deconstruct_result1701
			p.write("(")
			p.write("gnf_columns")
			p.indentSexp()
			if !(len(unwrapped1702) == 0) {
				p.newline()
				for i1704, elem1703 := range unwrapped1702 {
					if (i1704 > 0) {
						p.newline()
					}
					p.pretty_export_csv_column(elem1703)
				}
			}
			p.dedent()
			p.write(")")
		} else {
			_dollar_dollar := msg
			var _t1889 *pb.RelationId
			if hasProtoField(_dollar_dollar, "table_def") {
				_t1889 = _dollar_dollar.GetTableDef()
			}
			deconstruct_result1699 := _t1889
			if deconstruct_result1699 != nil {
				unwrapped1700 := deconstruct_result1699
				p.write("(")
				p.write("table_def")
				p.indentSexp()
				p.newline()
				p.pretty_relation_id(unwrapped1700)
				p.dedent()
				p.write(")")
			} else {
				panic(ParseError{msg: "No matching rule for export_csv_source"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_csv_column(msg *pb.ExportCSVColumn) interface{} {
	flat1710 := p.tryFlat(msg, func() { p.pretty_export_csv_column(msg) })
	if flat1710 != nil {
		p.write(*flat1710)
		return nil
	} else {
		_dollar_dollar := msg
		fields1706 := []interface{}{_dollar_dollar.GetColumnName(), _dollar_dollar.GetColumnData()}
		unwrapped_fields1707 := fields1706
		p.write("(")
		p.write("column")
		p.indentSexp()
		p.newline()
		field1708 := unwrapped_fields1707[0].(string)
		p.write(p.formatStringValue(field1708))
		p.newline()
		field1709 := unwrapped_fields1707[1].(*pb.RelationId)
		p.pretty_relation_id(field1709)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_csv_path(msg string) interface{} {
	flat1712 := p.tryFlat(msg, func() { p.pretty_export_csv_path(msg) })
	if flat1712 != nil {
		p.write(*flat1712)
		return nil
	} else {
		fields1711 := msg
		p.write("(")
		p.write("path")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1711))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_csv_columns_list(msg []*pb.ExportCSVColumn) interface{} {
	flat1716 := p.tryFlat(msg, func() { p.pretty_export_csv_columns_list(msg) })
	if flat1716 != nil {
		p.write(*flat1716)
		return nil
	} else {
		fields1713 := msg
		p.write("(")
		p.write("columns")
		p.indentSexp()
		if !(len(fields1713) == 0) {
			p.newline()
			for i1715, elem1714 := range fields1713 {
				if (i1715 > 0) {
					p.newline()
				}
				p.pretty_export_csv_column(elem1714)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_iceberg_config(msg *pb.ExportIcebergConfig) interface{} {
	flat1725 := p.tryFlat(msg, func() { p.pretty_export_iceberg_config(msg) })
	if flat1725 != nil {
		p.write(*flat1725)
		return nil
	} else {
		_dollar_dollar := msg
		_t1890 := p.deconstruct_export_iceberg_config_optional(_dollar_dollar)
		fields1717 := []interface{}{_dollar_dollar.GetLocator(), _dollar_dollar.GetConfig(), _dollar_dollar.GetTableDef(), dictToPairs(_dollar_dollar.GetTableProperties()), _t1890}
		unwrapped_fields1718 := fields1717
		p.write("(")
		p.write("export_iceberg_config")
		p.indentSexp()
		p.newline()
		field1719 := unwrapped_fields1718[0].(*pb.IcebergLocator)
		p.pretty_iceberg_locator(field1719)
		p.newline()
		field1720 := unwrapped_fields1718[1].(*pb.IcebergCatalogConfig)
		p.pretty_iceberg_catalog_config(field1720)
		p.newline()
		field1721 := unwrapped_fields1718[2].(*pb.RelationId)
		p.pretty_export_iceberg_table_def(field1721)
		p.newline()
		field1722 := unwrapped_fields1718[3].([][]interface{})
		p.pretty_iceberg_table_properties(field1722)
		field1723 := unwrapped_fields1718[4].([][]interface{})
		if field1723 != nil {
			p.newline()
			opt_val1724 := field1723
			p.pretty_config_dict(opt_val1724)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_iceberg_table_def(msg *pb.RelationId) interface{} {
	flat1727 := p.tryFlat(msg, func() { p.pretty_export_iceberg_table_def(msg) })
	if flat1727 != nil {
		p.write(*flat1727)
		return nil
	} else {
		fields1726 := msg
		p.write("(")
		p.write("table_def")
		p.indentSexp()
		p.newline()
		p.pretty_relation_id(fields1726)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_table_properties(msg [][]interface{}) interface{} {
	flat1731 := p.tryFlat(msg, func() { p.pretty_iceberg_table_properties(msg) })
	if flat1731 != nil {
		p.write(*flat1731)
		return nil
	} else {
		fields1728 := msg
		p.write("(")
		p.write("table_properties")
		p.indentSexp()
		if !(len(fields1728) == 0) {
			p.newline()
			for i1730, elem1729 := range fields1728 {
				if (i1730 > 0) {
					p.newline()
				}
				p.pretty_iceberg_property_entry(elem1729)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}


// --- Auto-generated printers for uncovered proto types ---

func (p *PrettyPrinter) pretty_debug_info(msg *pb.DebugInfo) interface{} {
	p.write("(debug_info")
	p.indentSexp()
	for _idx, _rid := range msg.GetIds() {
		p.newline()
		p.write("(")
		_t1947 := &pb.UInt128Value{Low: _rid.GetIdLow(), High: _rid.GetIdHigh()}
		p.pprintDispatch(_t1947)
		p.write(" ")
		p.write(p.formatStringValue(msg.GetOrigNames()[_idx]))
		p.write(")")
	}
	p.write(")")
	p.dedent()
	return nil
}

func (p *PrettyPrinter) pretty_be_tree_config(msg *pb.BeTreeConfig) interface{} {
	p.write("(be_tree_config")
	p.indentSexp()
	p.newline()
	p.write(":epsilon ")
	p.write(formatFloat64(msg.GetEpsilon()))
	p.newline()
	p.write(":max_pivots ")
	p.write(fmt.Sprintf("%d", msg.GetMaxPivots()))
	p.newline()
	p.write(":max_deltas ")
	p.write(fmt.Sprintf("%d", msg.GetMaxDeltas()))
	p.newline()
	p.write(":max_leaf ")
	p.write(fmt.Sprintf("%d", msg.GetMaxLeaf()))
	p.write(")")
	p.dedent()
	return nil
}

func (p *PrettyPrinter) pretty_be_tree_locator(msg *pb.BeTreeLocator) interface{} {
	p.write("(be_tree_locator")
	p.indentSexp()
	p.newline()
	p.write(":element_count ")
	p.write(fmt.Sprintf("%d", msg.GetElementCount()))
	p.newline()
	p.write(":tree_height ")
	p.write(fmt.Sprintf("%d", msg.GetTreeHeight()))
	p.newline()
	p.write(":location ")
	if hasProtoField(msg, "root_pageid") {
		p.write("(:root_pageid ")
		p.pprintDispatch(msg.GetRootPageid())
		p.write(")")
	} else {
		if hasProtoField(msg, "inline_data") {
			p.write("(:inline_data ")
			p.write(fmt.Sprintf("0x%x", msg.GetInlineData()))
			p.write(")")
		} else {
			p.write("nothing")
		}
	}
	p.write(")")
	p.dedent()
	return nil
}

func (p *PrettyPrinter) pretty_cdc_targets(msg *pb.CDCTargets) interface{} {
	p.write("(cdc_targets")
	p.indentSexp()
	p.newline()
	p.write(":inserts ")
	p.write("(")
	for _idx, _elem := range msg.GetInserts() {
		if (_idx > 0) {
			p.write(" ")
		}
		p.pprintDispatch(_elem)
	}
	p.write(")")
	p.newline()
	p.write(":deletes ")
	p.write("(")
	for _idx, _elem := range msg.GetDeletes() {
		if (_idx > 0) {
			p.write(" ")
		}
		p.pprintDispatch(_elem)
	}
	p.write(")")
	p.write(")")
	p.dedent()
	return nil
}

func (p *PrettyPrinter) pretty_decimal_value(msg *pb.DecimalValue) interface{} {
	p.write(p.formatDecimal(msg))
	return nil
}

func (p *PrettyPrinter) pretty_functional_dependency(msg *pb.FunctionalDependency) interface{} {
	p.write("(functional_dependency")
	p.indentSexp()
	p.newline()
	p.write(":guard ")
	p.pprintDispatch(msg.GetGuard())
	p.newline()
	p.write(":keys ")
	p.write("(")
	for _idx, _elem := range msg.GetKeys() {
		if (_idx > 0) {
			p.write(" ")
		}
		p.pprintDispatch(_elem)
	}
	p.write(")")
	p.newline()
	p.write(":values ")
	p.write("(")
	for _idx, _elem := range msg.GetValues() {
		if (_idx > 0) {
			p.write(" ")
		}
		p.pprintDispatch(_elem)
	}
	p.write(")")
	p.write(")")
	p.dedent()
	return nil
}

func (p *PrettyPrinter) pretty_int128_value(msg *pb.Int128Value) interface{} {
	p.write(p.formatInt128(msg))
	return nil
}

func (p *PrettyPrinter) pretty_missing_value(msg *pb.MissingValue) interface{} {
	p.write("missing")
	return nil
}

func (p *PrettyPrinter) pretty_plain_targets(msg *pb.PlainTargets) interface{} {
	p.write("(plain_targets")
	p.indentSexp()
	p.newline()
	p.write(":targets ")
	p.write("(")
	for _idx, _elem := range msg.GetTargets() {
		if (_idx > 0) {
			p.write(" ")
		}
		p.pprintDispatch(_elem)
	}
	p.write(")")
	p.write(")")
	p.dedent()
	return nil
}

func (p *PrettyPrinter) pretty_storage_integration(msg *pb.StorageIntegration) interface{} {
	p.write("(storage_integration")
	p.indentSexp()
	p.newline()
	p.write(":provider ")
	p.write(p.formatStringValue(msg.GetProvider()))
	p.newline()
	p.write(":azure_sas_token ")
	p.write(p.formatStringValue(msg.GetAzureSasToken()))
	p.newline()
	p.write(":s3_region ")
	p.write(p.formatStringValue(msg.GetS3Region()))
	p.newline()
	p.write(":s3_access_key_id ")
	p.write(p.formatStringValue(msg.GetS3AccessKeyId()))
	p.newline()
	p.write(":s3_secret_access_key ")
	p.write(p.formatStringValue(msg.GetS3SecretAccessKey()))
	p.write(")")
	p.dedent()
	return nil
}

func (p *PrettyPrinter) pretty_u_int128_value(msg *pb.UInt128Value) interface{} {
	p.write(p.formatUint128(msg))
	return nil
}

func (p *PrettyPrinter) pretty_export_csv_columns(msg *pb.ExportCSVColumns) interface{} {
	p.write("(export_csv_columns")
	p.indentSexp()
	p.newline()
	p.write(":columns ")
	p.write("(")
	for _idx, _elem := range msg.GetColumns() {
		if (_idx > 0) {
			p.write(" ")
		}
		p.pprintDispatch(_elem)
	}
	p.write(")")
	p.write(")")
	p.dedent()
	return nil
}

func (p *PrettyPrinter) pretty_ivm_config(msg *pb.IVMConfig) interface{} {
	p.write("(ivm_config")
	p.indentSexp()
	p.newline()
	p.write(":level ")
	p.pprintDispatch(msg.GetLevel())
	p.write(")")
	p.dedent()
	return nil
}

func (p *PrettyPrinter) pretty_maintenance_level(x pb.MaintenanceLevel) interface{} {
	if x == pb.MaintenanceLevel_MAINTENANCE_LEVEL_UNSPECIFIED {
		p.write("unspecified")
	} else {
		if x == pb.MaintenanceLevel_MAINTENANCE_LEVEL_OFF {
			p.write("off")
		} else {
			if x == pb.MaintenanceLevel_MAINTENANCE_LEVEL_AUTO {
				p.write("auto")
			} else {
				if x == pb.MaintenanceLevel_MAINTENANCE_LEVEL_ALL {
					p.write("all")
				}
			}
		}
	}
	return nil
}

// --- Dispatch function ---
func (p *PrettyPrinter) pprintDispatch(msg interface{}) {
	switch m := msg.(type) {
	case *pb.Transaction:
		p.pretty_transaction(m)
	case *pb.Configure:
		p.pretty_configure(m)
	case [][]interface{}:
		p.pretty_config_dict(m)
	case []interface{}:
		p.pretty_config_key_value(m)
	case *pb.Value:
		p.pretty_value(m)
	case *pb.DateValue:
		p.pretty_raw_date(m)
	case *pb.DateTimeValue:
		p.pretty_raw_datetime(m)
	case bool:
		p.pretty_boolean_value(m)
	case *pb.Sync:
		p.pretty_sync(m)
	case *pb.FragmentId:
		p.pretty_fragment_id(m)
	case *pb.Epoch:
		p.pretty_epoch(m)
	case []*pb.Write:
		p.pretty_epoch_writes(m)
	case *pb.Write:
		p.pretty_write(m)
	case *pb.Define:
		p.pretty_define(m)
	case *pb.Fragment:
		p.pretty_fragment(m)
	case *pb.Declaration:
		p.pretty_declaration(m)
	case *pb.Def:
		p.pretty_def(m)
	case *pb.RelationId:
		p.pretty_relation_id(m)
	case *pb.Abstraction:
		p.pretty_abstraction(m)
	case *pb.Binding:
		p.pretty_binding(m)
	case *pb.Type:
		p.pretty_type(m)
	case *pb.UnspecifiedType:
		p.pretty_unspecified_type(m)
	case *pb.StringType:
		p.pretty_string_type(m)
	case *pb.IntType:
		p.pretty_int_type(m)
	case *pb.FloatType:
		p.pretty_float_type(m)
	case *pb.UInt128Type:
		p.pretty_uint128_type(m)
	case *pb.Int128Type:
		p.pretty_int128_type(m)
	case *pb.DateType:
		p.pretty_date_type(m)
	case *pb.DateTimeType:
		p.pretty_datetime_type(m)
	case *pb.MissingType:
		p.pretty_missing_type(m)
	case *pb.DecimalType:
		p.pretty_decimal_type(m)
	case *pb.BooleanType:
		p.pretty_boolean_type(m)
	case *pb.Int32Type:
		p.pretty_int32_type(m)
	case *pb.Float32Type:
		p.pretty_float32_type(m)
	case *pb.UInt32Type:
		p.pretty_uint32_type(m)
	case *pb.FixedType:
		p.pretty_fixed_type(m)
	case []*pb.Binding:
		p.pretty_value_bindings(m)
	case *pb.Formula:
		p.pretty_formula(m)
	case *pb.Conjunction:
		p.pretty_conjunction(m)
	case *pb.Disjunction:
		p.pretty_disjunction(m)
	case *pb.Exists:
		p.pretty_exists(m)
	case *pb.Reduce:
		p.pretty_reduce(m)
	case []*pb.Term:
		p.pretty_terms(m)
	case *pb.Term:
		p.pretty_term(m)
	case *pb.Var:
		p.pretty_var(m)
	case *pb.Not:
		p.pretty_not(m)
	case *pb.FFI:
		p.pretty_ffi(m)
	case string:
		p.pretty_name(m)
	case []*pb.Abstraction:
		p.pretty_ffi_args(m)
	case *pb.Atom:
		p.pretty_atom(m)
	case *pb.Pragma:
		p.pretty_pragma(m)
	case *pb.Primitive:
		p.pretty_primitive(m)
	case *pb.RelTerm:
		p.pretty_rel_term(m)
	case *pb.RelAtom:
		p.pretty_rel_atom(m)
	case *pb.Cast:
		p.pretty_cast(m)
	case []*pb.Attribute:
		p.pretty_attrs(m)
	case *pb.Attribute:
		p.pretty_attribute(m)
	case *pb.Algorithm:
		p.pretty_algorithm(m)
	case *pb.Script:
		p.pretty_script(m)
	case *pb.Construct:
		p.pretty_construct(m)
	case *pb.Loop:
		p.pretty_loop(m)
	case []*pb.Instruction:
		p.pretty_init(m)
	case *pb.Instruction:
		p.pretty_instruction(m)
	case *pb.Assign:
		p.pretty_assign(m)
	case *pb.Upsert:
		p.pretty_upsert(m)
	case *pb.Break:
		p.pretty_break(m)
	case *pb.MonoidDef:
		p.pretty_monoid_def(m)
	case *pb.Monoid:
		p.pretty_monoid(m)
	case *pb.OrMonoid:
		p.pretty_or_monoid(m)
	case *pb.MinMonoid:
		p.pretty_min_monoid(m)
	case *pb.MaxMonoid:
		p.pretty_max_monoid(m)
	case *pb.SumMonoid:
		p.pretty_sum_monoid(m)
	case *pb.MonusDef:
		p.pretty_monus_def(m)
	case *pb.Constraint:
		p.pretty_constraint(m)
	case []*pb.Var:
		p.pretty_functional_dependency_keys(m)
	case *pb.Data:
		p.pretty_data(m)
	case *pb.EDB:
		p.pretty_edb(m)
	case []string:
		p.pretty_edb_path(m)
	case []*pb.Type:
		p.pretty_edb_types(m)
	case *pb.BeTreeRelation:
		p.pretty_betree_relation(m)
	case *pb.BeTreeInfo:
		p.pretty_betree_info(m)
	case *pb.CSVData:
		p.pretty_csv_data(m)
	case *pb.CSVLocator:
		p.pretty_csvlocator(m)
	case *pb.CSVConfig:
		p.pretty_csv_config(m)
	case []*pb.GNFColumn:
		p.pretty_gnf_columns(m)
	case *pb.GNFColumn:
		p.pretty_gnf_column(m)
	case *pb.TargetRelations:
		p.pretty_target_relations(m)
	case *pb.NamedColumn:
		p.pretty_named_column(m)
	case []*pb.TargetRelation:
		p.pretty_non_cdc_relations(m)
	case *pb.TargetRelation:
		p.pretty_target_relation(m)
	case *pb.IcebergData:
		p.pretty_iceberg_data(m)
	case *pb.IcebergLocator:
		p.pretty_iceberg_locator(m)
	case *pb.IcebergCatalogConfig:
		p.pretty_iceberg_catalog_config(m)
	case *pb.Undefine:
		p.pretty_undefine(m)
	case *pb.Context:
		p.pretty_context(m)
	case *pb.Snapshot:
		p.pretty_snapshot(m)
	case *pb.SnapshotMapping:
		p.pretty_snapshot_mapping(m)
	case []*pb.Read:
		p.pretty_epoch_reads(m)
	case *pb.Read:
		p.pretty_read(m)
	case *pb.Demand:
		p.pretty_demand(m)
	case *pb.Output:
		p.pretty_output(m)
	case *pb.WhatIf:
		p.pretty_what_if(m)
	case *pb.Abort:
		p.pretty_abort(m)
	case *pb.Export:
		p.pretty_export(m)
	case *pb.ExportCSVConfig:
		p.pretty_export_csv_config(m)
	case *pb.ExportCSVSource:
		p.pretty_export_csv_source(m)
	case *pb.ExportCSVColumn:
		p.pretty_export_csv_column(m)
	case []*pb.ExportCSVColumn:
		p.pretty_export_csv_columns_list(m)
	case *pb.ExportIcebergConfig:
		p.pretty_export_iceberg_config(m)
	case *pb.DebugInfo:
		p.pretty_debug_info(m)
	case *pb.BeTreeConfig:
		p.pretty_be_tree_config(m)
	case *pb.BeTreeLocator:
		p.pretty_be_tree_locator(m)
	case *pb.CDCTargets:
		p.pretty_cdc_targets(m)
	case *pb.DecimalValue:
		p.pretty_decimal_value(m)
	case *pb.FunctionalDependency:
		p.pretty_functional_dependency(m)
	case *pb.Int128Value:
		p.pretty_int128_value(m)
	case *pb.MissingValue:
		p.pretty_missing_value(m)
	case *pb.PlainTargets:
		p.pretty_plain_targets(m)
	case *pb.StorageIntegration:
		p.pretty_storage_integration(m)
	case *pb.UInt128Value:
		p.pretty_u_int128_value(m)
	case *pb.ExportCSVColumns:
		p.pretty_export_csv_columns(m)
	case *pb.IVMConfig:
		p.pretty_ivm_config(m)
	case pb.MaintenanceLevel:
		p.pretty_maintenance_level(m)
	default:
		panic(fmt.Sprintf("no pretty printer for %T", msg))
	}
}

// writeDebugInfo writes accumulated debug info as comments at the end of the output.
func (p *PrettyPrinter) writeDebugInfo() {
	if len(p.debugInfo) == 0 {
		return
	}
	// Collect and sort entries by name for deterministic output.
	type debugEntry struct {
		key  [2]uint64
		name string
	}
	entries := make([]debugEntry, 0, len(p.debugInfo))
	for key, name := range p.debugInfo {
		entries = append(entries, debugEntry{key, name})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].name < entries[j].name
	})
	p.w.WriteString("\n;; Debug information\n")
	p.w.WriteString(";; -----------------------\n")
	p.w.WriteString(";; Original names\n")
	for _, e := range entries {
		value := new(big.Int).SetUint64(e.key[1])
		value.Lsh(value, 64)
		value.Or(value, new(big.Int).SetUint64(e.key[0]))
		p.w.WriteString(fmt.Sprintf(";; \t ID `0x%x` -> `%s`\n", value, e.name))
	}
}


// ProgramToStr pretty-prints a Transaction protobuf message to a string.
func ProgramToStr(msg *pb.Transaction) string {
	var buf bytes.Buffer
	p := &PrettyPrinter{
		w:                       &buf,
		indentStack:             []int{0},
		column:                  0,
		atLineStart:             true,
		separator:               "\n",
		maxWidth:                maxWidth,
		computing:               make(map[uintptr]bool),
		memo:                    make(map[uintptr]string),
		debugInfo:               make(map[[2]uint64]string),
		printSymbolicRelationIds: true,
	}
	p.pretty_transaction(msg)
	p.newline()
	return p.getOutput()
}

// ProgramToStrDebug pretty-prints with raw relation IDs and debug info appended as comments.
func ProgramToStrDebug(msg *pb.Transaction) string {
	var buf bytes.Buffer
	p := &PrettyPrinter{
		w:                       &buf,
		indentStack:             []int{0},
		column:                  0,
		atLineStart:             true,
		separator:               "\n",
		maxWidth:                maxWidth,
		computing:               make(map[uintptr]bool),
		memo:                    make(map[uintptr]string),
		debugInfo:               make(map[[2]uint64]string),
		printSymbolicRelationIds: false,
	}
	p.pretty_transaction(msg)
	p.newline()
	p.writeDebugInfo()
	return p.getOutput()
}
