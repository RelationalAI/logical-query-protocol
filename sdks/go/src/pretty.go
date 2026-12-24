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
	var _t1900 interface{}
	if hasProtoField(msg, "load_errors") {
		return msg.GetLoadErrors()
	}
	_ = _t1900
	return nil
}

func (p *PrettyPrinter) deconstruct_csv_data_columns_optional(msg *pb.CSVData) []*pb.GNFColumn {
	var _t1901 interface{}
	if hasProtoField(msg, "relations") {
		return nil
	}
	_ = _t1901
	return msg.GetColumns()
}

func (p *PrettyPrinter) deconstruct_csv_data_relations_optional(msg *pb.CSVData) *pb.TargetRelations {
	var _t1902 interface{}
	if hasProtoField(msg, "relations") {
		return msg.GetRelations()
	}
	_ = _t1902
	return nil
}

func (p *PrettyPrinter) deconstruct_export_csv_output_location(msg *pb.ExportCSVConfig) []interface{} {
	return []interface{}{msg.GetPath(), msg.GetTransactionOutputName()}
}

func (p *PrettyPrinter) _make_value_int32(v int32) *pb.Value {
	_t1903 := &pb.Value{}
	_t1903.Value = &pb.Value_Int32Value{Int32Value: v}
	return _t1903
}

func (p *PrettyPrinter) _make_value_int64(v int64) *pb.Value {
	_t1904 := &pb.Value{}
	_t1904.Value = &pb.Value_IntValue{IntValue: v}
	return _t1904
}

func (p *PrettyPrinter) _make_value_float64(v float64) *pb.Value {
	_t1905 := &pb.Value{}
	_t1905.Value = &pb.Value_FloatValue{FloatValue: v}
	return _t1905
}

func (p *PrettyPrinter) _make_value_string(v string) *pb.Value {
	_t1906 := &pb.Value{}
	_t1906.Value = &pb.Value_StringValue{StringValue: v}
	return _t1906
}

func (p *PrettyPrinter) _make_value_boolean(v bool) *pb.Value {
	_t1907 := &pb.Value{}
	_t1907.Value = &pb.Value_BooleanValue{BooleanValue: v}
	return _t1907
}

func (p *PrettyPrinter) _make_value_uint128(v *pb.UInt128Value) *pb.Value {
	_t1908 := &pb.Value{}
	_t1908.Value = &pb.Value_Uint128Value{Uint128Value: v}
	return _t1908
}

func (p *PrettyPrinter) deconstruct_configure(msg *pb.Configure) [][]interface{} {
	result := [][]interface{}{}
	if msg.GetIvmConfig().GetLevel() == pb.MaintenanceLevel_MAINTENANCE_LEVEL_AUTO {
		_t1909 := p._make_value_string("auto")
		result = append(result, []interface{}{"ivm.maintenance_level", _t1909})
	} else {
		if msg.GetIvmConfig().GetLevel() == pb.MaintenanceLevel_MAINTENANCE_LEVEL_ALL {
			_t1910 := p._make_value_string("all")
			result = append(result, []interface{}{"ivm.maintenance_level", _t1910})
		} else {
			if msg.GetIvmConfig().GetLevel() == pb.MaintenanceLevel_MAINTENANCE_LEVEL_OFF {
				_t1911 := p._make_value_string("off")
				result = append(result, []interface{}{"ivm.maintenance_level", _t1911})
			}
		}
	}
	_t1912 := p._make_value_int64(msg.GetSemanticsVersion())
	result = append(result, []interface{}{"semantics_version", _t1912})
	for _, pair := range valueMapToPairs(msg.GetConfigurationValues()) {
		result = append(result, pair)
	}
	return listSort(result)
}

func (p *PrettyPrinter) deconstruct_csv_config(msg *pb.CSVConfig) [][]interface{} {
	result := [][]interface{}{}
	_t1913 := p._make_value_int32(msg.GetHeaderRow())
	result = append(result, []interface{}{"csv_header_row", _t1913})
	_t1914 := p._make_value_int64(msg.GetSkip())
	result = append(result, []interface{}{"csv_skip", _t1914})
	if msg.GetNewLine() != "" {
		_t1915 := p._make_value_string(msg.GetNewLine())
		result = append(result, []interface{}{"csv_new_line", _t1915})
	}
	_t1916 := p._make_value_string(msg.GetDelimiter())
	result = append(result, []interface{}{"csv_delimiter", _t1916})
	_t1917 := p._make_value_string(msg.GetQuotechar())
	result = append(result, []interface{}{"csv_quotechar", _t1917})
	_t1918 := p._make_value_string(msg.GetEscapechar())
	result = append(result, []interface{}{"csv_escapechar", _t1918})
	if msg.GetComment() != "" {
		_t1919 := p._make_value_string(msg.GetComment())
		result = append(result, []interface{}{"csv_comment", _t1919})
	}
	for _, missing_string := range msg.GetMissingStrings() {
		_t1920 := p._make_value_string(missing_string)
		result = append(result, []interface{}{"csv_missing_strings", _t1920})
	}
	_t1921 := p._make_value_string(msg.GetDecimalSeparator())
	result = append(result, []interface{}{"csv_decimal_separator", _t1921})
	_t1922 := p._make_value_string(msg.GetEncoding())
	result = append(result, []interface{}{"csv_encoding", _t1922})
	_t1923 := p._make_value_string(msg.GetCompression())
	result = append(result, []interface{}{"csv_compression", _t1923})
	if msg.GetPartitionSizeMb() != 0 {
		_t1924 := p._make_value_int64(msg.GetPartitionSizeMb())
		result = append(result, []interface{}{"csv_partition_size_mb", _t1924})
	}
	return listSort(result)
}

func (p *PrettyPrinter) deconstruct_csv_storage_integration_optional(msg *pb.CSVConfig) [][]interface{} {
	var _t1925 interface{}
	if !(hasProtoField(msg, "storage_integration")) {
		return nil
	}
	_ = _t1925
	si := msg.GetStorageIntegration()
	result := [][]interface{}{}
	if si.GetProvider() != "" {
		_t1926 := p._make_value_string(si.GetProvider())
		result = append(result, []interface{}{"provider", _t1926})
	}
	if si.GetAzureSasToken() != "" {
		_t1927 := p._make_value_string("***")
		result = append(result, []interface{}{"azure_sas_token", _t1927})
	}
	if si.GetS3Region() != "" {
		_t1928 := p._make_value_string(si.GetS3Region())
		result = append(result, []interface{}{"s3_region", _t1928})
	}
	if si.GetS3AccessKeyId() != "" {
		_t1929 := p._make_value_string("***")
		result = append(result, []interface{}{"s3_access_key_id", _t1929})
	}
	if si.GetS3SecretAccessKey() != "" {
		_t1930 := p._make_value_string("***")
		result = append(result, []interface{}{"s3_secret_access_key", _t1930})
	}
	return listSort(result)
}

func (p *PrettyPrinter) deconstruct_betree_info_config(msg *pb.BeTreeInfo) [][]interface{} {
	result := [][]interface{}{}
	_t1931 := p._make_value_float64(msg.GetStorageConfig().GetEpsilon())
	result = append(result, []interface{}{"betree_config_epsilon", _t1931})
	_t1932 := p._make_value_int64(msg.GetStorageConfig().GetMaxPivots())
	result = append(result, []interface{}{"betree_config_max_pivots", _t1932})
	_t1933 := p._make_value_int64(msg.GetStorageConfig().GetMaxDeltas())
	result = append(result, []interface{}{"betree_config_max_deltas", _t1933})
	_t1934 := p._make_value_int64(msg.GetStorageConfig().GetMaxLeaf())
	result = append(result, []interface{}{"betree_config_max_leaf", _t1934})
	if hasProtoField(msg.GetRelationLocator(), "root_pageid") {
		if msg.GetRelationLocator().GetRootPageid() != nil {
			_t1935 := p._make_value_uint128(msg.GetRelationLocator().GetRootPageid())
			result = append(result, []interface{}{"betree_locator_root_pageid", _t1935})
		}
	}
	if hasProtoField(msg.GetRelationLocator(), "inline_data") {
		if msg.GetRelationLocator().GetInlineData() != nil {
			_t1936 := p._make_value_string(string(msg.GetRelationLocator().GetInlineData()))
			result = append(result, []interface{}{"betree_locator_inline_data", _t1936})
		}
	}
	_t1937 := p._make_value_int64(msg.GetRelationLocator().GetElementCount())
	result = append(result, []interface{}{"betree_locator_element_count", _t1937})
	_t1938 := p._make_value_int64(msg.GetRelationLocator().GetTreeHeight())
	result = append(result, []interface{}{"betree_locator_tree_height", _t1938})
	return listSort(result)
}

func (p *PrettyPrinter) deconstruct_export_csv_config(msg *pb.ExportCSVConfig) [][]interface{} {
	result := [][]interface{}{}
	if msg.PartitionSize != nil {
		_t1939 := p._make_value_int64(*msg.PartitionSize)
		result = append(result, []interface{}{"partition_size", _t1939})
	}
	if msg.Compression != nil {
		_t1940 := p._make_value_string(*msg.Compression)
		result = append(result, []interface{}{"compression", _t1940})
	}
	if msg.SyntaxHeaderRow != nil {
		_t1941 := p._make_value_boolean(*msg.SyntaxHeaderRow)
		result = append(result, []interface{}{"syntax_header_row", _t1941})
	}
	if msg.SyntaxMissingString != nil {
		_t1942 := p._make_value_string(*msg.SyntaxMissingString)
		result = append(result, []interface{}{"syntax_missing_string", _t1942})
	}
	if msg.SyntaxDelim != nil {
		_t1943 := p._make_value_string(*msg.SyntaxDelim)
		result = append(result, []interface{}{"syntax_delim", _t1943})
	}
	if msg.SyntaxQuotechar != nil {
		_t1944 := p._make_value_string(*msg.SyntaxQuotechar)
		result = append(result, []interface{}{"syntax_quotechar", _t1944})
	}
	if msg.SyntaxEscapechar != nil {
		_t1945 := p._make_value_string(*msg.SyntaxEscapechar)
		result = append(result, []interface{}{"syntax_escapechar", _t1945})
	}
	return listSort(result)
}

func (p *PrettyPrinter) mask_secret_value(pair []interface{}) string {
	return "***"
}

func (p *PrettyPrinter) deconstruct_iceberg_catalog_config_scope_optional(msg *pb.IcebergCatalogConfig) *string {
	var _t1946 interface{}
	if *msg.Scope != "" {
		return ptr(*msg.Scope)
	}
	_ = _t1946
	return nil
}

func (p *PrettyPrinter) deconstruct_iceberg_data_columns_optional(msg *pb.IcebergData) []*pb.GNFColumn {
	var _t1947 interface{}
	if hasProtoField(msg, "relations") {
		return nil
	}
	_ = _t1947
	return msg.GetColumns()
}

func (p *PrettyPrinter) deconstruct_iceberg_data_relations_optional(msg *pb.IcebergData) *pb.TargetRelations {
	var _t1948 interface{}
	if hasProtoField(msg, "relations") {
		return msg.GetRelations()
	}
	_ = _t1948
	return nil
}

func (p *PrettyPrinter) deconstruct_iceberg_data_from_snapshot_optional(msg *pb.IcebergData) *string {
	var _t1949 interface{}
	if *msg.FromSnapshot != "" {
		return ptr(*msg.FromSnapshot)
	}
	_ = _t1949
	return nil
}

func (p *PrettyPrinter) deconstruct_iceberg_data_to_snapshot_optional(msg *pb.IcebergData) *string {
	var _t1950 interface{}
	if *msg.ToSnapshot != "" {
		return ptr(*msg.ToSnapshot)
	}
	_ = _t1950
	return nil
}

func (p *PrettyPrinter) deconstruct_export_iceberg_config_optional(msg *pb.ExportIcebergConfig) [][]interface{} {
	result := [][]interface{}{}
	if *msg.Prefix != "" {
		_t1951 := p._make_value_string(*msg.Prefix)
		result = append(result, []interface{}{"prefix", _t1951})
	}
	if *msg.TargetFileSizeBytes != 0 {
		_t1952 := p._make_value_int64(*msg.TargetFileSizeBytes)
		result = append(result, []interface{}{"target_file_size_bytes", _t1952})
	}
	if msg.GetCompression() != "" {
		_t1953 := p._make_value_string(msg.GetCompression())
		result = append(result, []interface{}{"compression", _t1953})
	}
	var _t1954 interface{}
	if int64(len(result)) == 0 {
		return nil
	}
	_ = _t1954
	return listSort(result)
}

func (p *PrettyPrinter) deconstruct_relation_id_string(msg *pb.RelationId) string {
	name := p.relationIdToString(msg)
	return *name
}

func (p *PrettyPrinter) deconstruct_relation_id_uint128(msg *pb.RelationId) *pb.UInt128Value {
	name := p.relationIdToString(msg)
	var _t1955 interface{}
	if name == nil {
		return p.relationIdToUint128(msg)
	}
	_ = _t1955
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
	flat879 := p.tryFlat(msg, func() { p.pretty_transaction(msg) })
	if flat879 != nil {
		p.write(*flat879)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1740 *pb.Configure
		if hasProtoField(_dollar_dollar, "configure") {
			_t1740 = _dollar_dollar.GetConfigure()
		}
		var _t1741 *pb.Sync
		if hasProtoField(_dollar_dollar, "sync") {
			_t1741 = _dollar_dollar.GetSync()
		}
		fields870 := []interface{}{_t1740, _t1741, _dollar_dollar.GetEpochs()}
		unwrapped_fields871 := fields870
		p.write("(")
		p.write("transaction")
		p.indentSexp()
		field872 := unwrapped_fields871[0].(*pb.Configure)
		if field872 != nil {
			p.newline()
			opt_val873 := field872
			p.pretty_configure(opt_val873)
		}
		field874 := unwrapped_fields871[1].(*pb.Sync)
		if field874 != nil {
			p.newline()
			opt_val875 := field874
			p.pretty_sync(opt_val875)
		}
		field876 := unwrapped_fields871[2].([]*pb.Epoch)
		if !(len(field876) == 0) {
			p.newline()
			for i878, elem877 := range field876 {
				if (i878 > 0) {
					p.newline()
				}
				p.pretty_epoch(elem877)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_configure(msg *pb.Configure) interface{} {
	flat882 := p.tryFlat(msg, func() { p.pretty_configure(msg) })
	if flat882 != nil {
		p.write(*flat882)
		return nil
	} else {
		_dollar_dollar := msg
		_t1742 := p.deconstruct_configure(_dollar_dollar)
		fields880 := _t1742
		unwrapped_fields881 := fields880
		p.write("(")
		p.write("configure")
		p.indentSexp()
		p.newline()
		p.pretty_config_dict(unwrapped_fields881)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_config_dict(msg [][]interface{}) interface{} {
	flat886 := p.tryFlat(msg, func() { p.pretty_config_dict(msg) })
	if flat886 != nil {
		p.write(*flat886)
		return nil
	} else {
		fields883 := msg
		p.write("{")
		p.indent()
		if !(len(fields883) == 0) {
			p.newline()
			for i885, elem884 := range fields883 {
				if (i885 > 0) {
					p.newline()
				}
				p.pretty_config_key_value(elem884)
			}
		}
		p.dedent()
		p.write("}")
	}
	return nil
}

func (p *PrettyPrinter) pretty_config_key_value(msg []interface{}) interface{} {
	flat891 := p.tryFlat(msg, func() { p.pretty_config_key_value(msg) })
	if flat891 != nil {
		p.write(*flat891)
		return nil
	} else {
		_dollar_dollar := msg
		fields887 := []interface{}{_dollar_dollar[0].(string), _dollar_dollar[1].(*pb.Value)}
		unwrapped_fields888 := fields887
		p.write(":")
		field889 := unwrapped_fields888[0].(string)
		p.write(field889)
		p.write(" ")
		field890 := unwrapped_fields888[1].(*pb.Value)
		p.pretty_raw_value(field890)
	}
	return nil
}

func (p *PrettyPrinter) pretty_raw_value(msg *pb.Value) interface{} {
	flat917 := p.tryFlat(msg, func() { p.pretty_raw_value(msg) })
	if flat917 != nil {
		p.write(*flat917)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1743 *pb.DateValue
		if hasProtoField(_dollar_dollar, "date_value") {
			_t1743 = _dollar_dollar.GetDateValue()
		}
		deconstruct_result915 := _t1743
		if deconstruct_result915 != nil {
			unwrapped916 := deconstruct_result915
			p.pretty_raw_date(unwrapped916)
		} else {
			_dollar_dollar := msg
			var _t1744 *pb.DateTimeValue
			if hasProtoField(_dollar_dollar, "datetime_value") {
				_t1744 = _dollar_dollar.GetDatetimeValue()
			}
			deconstruct_result913 := _t1744
			if deconstruct_result913 != nil {
				unwrapped914 := deconstruct_result913
				p.pretty_raw_datetime(unwrapped914)
			} else {
				_dollar_dollar := msg
				var _t1745 *string
				if hasProtoField(_dollar_dollar, "string_value") {
					_t1745 = ptr(_dollar_dollar.GetStringValue())
				}
				deconstruct_result911 := _t1745
				if deconstruct_result911 != nil {
					unwrapped912 := *deconstruct_result911
					p.write(p.formatStringValue(unwrapped912))
				} else {
					_dollar_dollar := msg
					var _t1746 *int32
					if hasProtoField(_dollar_dollar, "int32_value") {
						_t1746 = ptr(_dollar_dollar.GetInt32Value())
					}
					deconstruct_result909 := _t1746
					if deconstruct_result909 != nil {
						unwrapped910 := *deconstruct_result909
						p.write(fmt.Sprintf("%di32", unwrapped910))
					} else {
						_dollar_dollar := msg
						var _t1747 *int64
						if hasProtoField(_dollar_dollar, "int_value") {
							_t1747 = ptr(_dollar_dollar.GetIntValue())
						}
						deconstruct_result907 := _t1747
						if deconstruct_result907 != nil {
							unwrapped908 := *deconstruct_result907
							p.write(fmt.Sprintf("%d", unwrapped908))
						} else {
							_dollar_dollar := msg
							var _t1748 *float32
							if hasProtoField(_dollar_dollar, "float32_value") {
								_t1748 = ptr(_dollar_dollar.GetFloat32Value())
							}
							deconstruct_result905 := _t1748
							if deconstruct_result905 != nil {
								unwrapped906 := *deconstruct_result905
								p.write(formatFloat32(unwrapped906))
							} else {
								_dollar_dollar := msg
								var _t1749 *float64
								if hasProtoField(_dollar_dollar, "float_value") {
									_t1749 = ptr(_dollar_dollar.GetFloatValue())
								}
								deconstruct_result903 := _t1749
								if deconstruct_result903 != nil {
									unwrapped904 := *deconstruct_result903
									p.write(formatFloat64(unwrapped904))
								} else {
									_dollar_dollar := msg
									var _t1750 *uint32
									if hasProtoField(_dollar_dollar, "uint32_value") {
										_t1750 = ptr(_dollar_dollar.GetUint32Value())
									}
									deconstruct_result901 := _t1750
									if deconstruct_result901 != nil {
										unwrapped902 := *deconstruct_result901
										p.write(fmt.Sprintf("%du32", unwrapped902))
									} else {
										_dollar_dollar := msg
										var _t1751 *pb.UInt128Value
										if hasProtoField(_dollar_dollar, "uint128_value") {
											_t1751 = _dollar_dollar.GetUint128Value()
										}
										deconstruct_result899 := _t1751
										if deconstruct_result899 != nil {
											unwrapped900 := deconstruct_result899
											p.write(p.formatUint128(unwrapped900))
										} else {
											_dollar_dollar := msg
											var _t1752 *pb.Int128Value
											if hasProtoField(_dollar_dollar, "int128_value") {
												_t1752 = _dollar_dollar.GetInt128Value()
											}
											deconstruct_result897 := _t1752
											if deconstruct_result897 != nil {
												unwrapped898 := deconstruct_result897
												p.write(p.formatInt128(unwrapped898))
											} else {
												_dollar_dollar := msg
												var _t1753 *pb.DecimalValue
												if hasProtoField(_dollar_dollar, "decimal_value") {
													_t1753 = _dollar_dollar.GetDecimalValue()
												}
												deconstruct_result895 := _t1753
												if deconstruct_result895 != nil {
													unwrapped896 := deconstruct_result895
													p.write(p.formatDecimal(unwrapped896))
												} else {
													_dollar_dollar := msg
													var _t1754 *bool
													if hasProtoField(_dollar_dollar, "boolean_value") {
														_t1754 = ptr(_dollar_dollar.GetBooleanValue())
													}
													deconstruct_result893 := _t1754
													if deconstruct_result893 != nil {
														unwrapped894 := *deconstruct_result893
														p.pretty_boolean_value(unwrapped894)
													} else {
														fields892 := msg
														_ = fields892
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
	flat923 := p.tryFlat(msg, func() { p.pretty_raw_date(msg) })
	if flat923 != nil {
		p.write(*flat923)
		return nil
	} else {
		_dollar_dollar := msg
		fields918 := []interface{}{int64(_dollar_dollar.GetYear()), int64(_dollar_dollar.GetMonth()), int64(_dollar_dollar.GetDay())}
		unwrapped_fields919 := fields918
		p.write("(")
		p.write("date")
		p.indentSexp()
		p.newline()
		field920 := unwrapped_fields919[0].(int64)
		p.write(fmt.Sprintf("%d", field920))
		p.newline()
		field921 := unwrapped_fields919[1].(int64)
		p.write(fmt.Sprintf("%d", field921))
		p.newline()
		field922 := unwrapped_fields919[2].(int64)
		p.write(fmt.Sprintf("%d", field922))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_raw_datetime(msg *pb.DateTimeValue) interface{} {
	flat934 := p.tryFlat(msg, func() { p.pretty_raw_datetime(msg) })
	if flat934 != nil {
		p.write(*flat934)
		return nil
	} else {
		_dollar_dollar := msg
		fields924 := []interface{}{int64(_dollar_dollar.GetYear()), int64(_dollar_dollar.GetMonth()), int64(_dollar_dollar.GetDay()), int64(_dollar_dollar.GetHour()), int64(_dollar_dollar.GetMinute()), int64(_dollar_dollar.GetSecond()), ptr(int64(_dollar_dollar.GetMicrosecond()))}
		unwrapped_fields925 := fields924
		p.write("(")
		p.write("datetime")
		p.indentSexp()
		p.newline()
		field926 := unwrapped_fields925[0].(int64)
		p.write(fmt.Sprintf("%d", field926))
		p.newline()
		field927 := unwrapped_fields925[1].(int64)
		p.write(fmt.Sprintf("%d", field927))
		p.newline()
		field928 := unwrapped_fields925[2].(int64)
		p.write(fmt.Sprintf("%d", field928))
		p.newline()
		field929 := unwrapped_fields925[3].(int64)
		p.write(fmt.Sprintf("%d", field929))
		p.newline()
		field930 := unwrapped_fields925[4].(int64)
		p.write(fmt.Sprintf("%d", field930))
		p.newline()
		field931 := unwrapped_fields925[5].(int64)
		p.write(fmt.Sprintf("%d", field931))
		field932 := unwrapped_fields925[6].(*int64)
		if field932 != nil {
			p.newline()
			opt_val933 := *field932
			p.write(fmt.Sprintf("%d", opt_val933))
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_boolean_value(msg bool) interface{} {
	_dollar_dollar := msg
	var _t1755 []interface{}
	if _dollar_dollar {
		_t1755 = []interface{}{}
	}
	deconstruct_result937 := _t1755
	if deconstruct_result937 != nil {
		unwrapped938 := deconstruct_result937
		_ = unwrapped938
		p.write("true")
	} else {
		_dollar_dollar := msg
		var _t1756 []interface{}
		if !(_dollar_dollar) {
			_t1756 = []interface{}{}
		}
		deconstruct_result935 := _t1756
		if deconstruct_result935 != nil {
			unwrapped936 := deconstruct_result935
			_ = unwrapped936
			p.write("false")
		} else {
			panic(ParseError{msg: "No matching rule for boolean_value"})
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_sync(msg *pb.Sync) interface{} {
	flat943 := p.tryFlat(msg, func() { p.pretty_sync(msg) })
	if flat943 != nil {
		p.write(*flat943)
		return nil
	} else {
		_dollar_dollar := msg
		fields939 := _dollar_dollar.GetFragments()
		unwrapped_fields940 := fields939
		p.write("(")
		p.write("sync")
		p.indentSexp()
		if !(len(unwrapped_fields940) == 0) {
			p.newline()
			for i942, elem941 := range unwrapped_fields940 {
				if (i942 > 0) {
					p.newline()
				}
				p.pretty_fragment_id(elem941)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_fragment_id(msg *pb.FragmentId) interface{} {
	flat946 := p.tryFlat(msg, func() { p.pretty_fragment_id(msg) })
	if flat946 != nil {
		p.write(*flat946)
		return nil
	} else {
		_dollar_dollar := msg
		fields944 := p.fragmentIdToString(_dollar_dollar)
		unwrapped_fields945 := fields944
		p.write(":")
		p.write(unwrapped_fields945)
	}
	return nil
}

func (p *PrettyPrinter) pretty_epoch(msg *pb.Epoch) interface{} {
	flat953 := p.tryFlat(msg, func() { p.pretty_epoch(msg) })
	if flat953 != nil {
		p.write(*flat953)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1757 []*pb.Write
		if !(len(_dollar_dollar.GetWrites()) == 0) {
			_t1757 = _dollar_dollar.GetWrites()
		}
		var _t1758 []*pb.Read
		if !(len(_dollar_dollar.GetReads()) == 0) {
			_t1758 = _dollar_dollar.GetReads()
		}
		fields947 := []interface{}{_t1757, _t1758}
		unwrapped_fields948 := fields947
		p.write("(")
		p.write("epoch")
		p.indentSexp()
		field949 := unwrapped_fields948[0].([]*pb.Write)
		if field949 != nil {
			p.newline()
			opt_val950 := field949
			p.pretty_epoch_writes(opt_val950)
		}
		field951 := unwrapped_fields948[1].([]*pb.Read)
		if field951 != nil {
			p.newline()
			opt_val952 := field951
			p.pretty_epoch_reads(opt_val952)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_epoch_writes(msg []*pb.Write) interface{} {
	flat957 := p.tryFlat(msg, func() { p.pretty_epoch_writes(msg) })
	if flat957 != nil {
		p.write(*flat957)
		return nil
	} else {
		fields954 := msg
		p.write("(")
		p.write("writes")
		p.indentSexp()
		if !(len(fields954) == 0) {
			p.newline()
			for i956, elem955 := range fields954 {
				if (i956 > 0) {
					p.newline()
				}
				p.pretty_write(elem955)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_write(msg *pb.Write) interface{} {
	flat966 := p.tryFlat(msg, func() { p.pretty_write(msg) })
	if flat966 != nil {
		p.write(*flat966)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1759 *pb.Define
		if hasProtoField(_dollar_dollar, "define") {
			_t1759 = _dollar_dollar.GetDefine()
		}
		deconstruct_result964 := _t1759
		if deconstruct_result964 != nil {
			unwrapped965 := deconstruct_result964
			p.pretty_define(unwrapped965)
		} else {
			_dollar_dollar := msg
			var _t1760 *pb.Undefine
			if hasProtoField(_dollar_dollar, "undefine") {
				_t1760 = _dollar_dollar.GetUndefine()
			}
			deconstruct_result962 := _t1760
			if deconstruct_result962 != nil {
				unwrapped963 := deconstruct_result962
				p.pretty_undefine(unwrapped963)
			} else {
				_dollar_dollar := msg
				var _t1761 *pb.Context
				if hasProtoField(_dollar_dollar, "context") {
					_t1761 = _dollar_dollar.GetContext()
				}
				deconstruct_result960 := _t1761
				if deconstruct_result960 != nil {
					unwrapped961 := deconstruct_result960
					p.pretty_context(unwrapped961)
				} else {
					_dollar_dollar := msg
					var _t1762 *pb.Snapshot
					if hasProtoField(_dollar_dollar, "snapshot") {
						_t1762 = _dollar_dollar.GetSnapshot()
					}
					deconstruct_result958 := _t1762
					if deconstruct_result958 != nil {
						unwrapped959 := deconstruct_result958
						p.pretty_snapshot(unwrapped959)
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
	flat969 := p.tryFlat(msg, func() { p.pretty_define(msg) })
	if flat969 != nil {
		p.write(*flat969)
		return nil
	} else {
		_dollar_dollar := msg
		fields967 := _dollar_dollar.GetFragment()
		unwrapped_fields968 := fields967
		p.write("(")
		p.write("define")
		p.indentSexp()
		p.newline()
		p.pretty_fragment(unwrapped_fields968)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_fragment(msg *pb.Fragment) interface{} {
	flat976 := p.tryFlat(msg, func() { p.pretty_fragment(msg) })
	if flat976 != nil {
		p.write(*flat976)
		return nil
	} else {
		_dollar_dollar := msg
		p.startPrettyFragment(_dollar_dollar)
		fields970 := []interface{}{_dollar_dollar.GetId(), _dollar_dollar.GetDeclarations()}
		unwrapped_fields971 := fields970
		p.write("(")
		p.write("fragment")
		p.indentSexp()
		p.newline()
		field972 := unwrapped_fields971[0].(*pb.FragmentId)
		p.pretty_new_fragment_id(field972)
		field973 := unwrapped_fields971[1].([]*pb.Declaration)
		if !(len(field973) == 0) {
			p.newline()
			for i975, elem974 := range field973 {
				if (i975 > 0) {
					p.newline()
				}
				p.pretty_declaration(elem974)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_new_fragment_id(msg *pb.FragmentId) interface{} {
	flat978 := p.tryFlat(msg, func() { p.pretty_new_fragment_id(msg) })
	if flat978 != nil {
		p.write(*flat978)
		return nil
	} else {
		fields977 := msg
		p.pretty_fragment_id(fields977)
	}
	return nil
}

func (p *PrettyPrinter) pretty_declaration(msg *pb.Declaration) interface{} {
	flat987 := p.tryFlat(msg, func() { p.pretty_declaration(msg) })
	if flat987 != nil {
		p.write(*flat987)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1763 *pb.Def
		if hasProtoField(_dollar_dollar, "def") {
			_t1763 = _dollar_dollar.GetDef()
		}
		deconstruct_result985 := _t1763
		if deconstruct_result985 != nil {
			unwrapped986 := deconstruct_result985
			p.pretty_def(unwrapped986)
		} else {
			_dollar_dollar := msg
			var _t1764 *pb.Algorithm
			if hasProtoField(_dollar_dollar, "algorithm") {
				_t1764 = _dollar_dollar.GetAlgorithm()
			}
			deconstruct_result983 := _t1764
			if deconstruct_result983 != nil {
				unwrapped984 := deconstruct_result983
				p.pretty_algorithm(unwrapped984)
			} else {
				_dollar_dollar := msg
				var _t1765 *pb.Constraint
				if hasProtoField(_dollar_dollar, "constraint") {
					_t1765 = _dollar_dollar.GetConstraint()
				}
				deconstruct_result981 := _t1765
				if deconstruct_result981 != nil {
					unwrapped982 := deconstruct_result981
					p.pretty_constraint(unwrapped982)
				} else {
					_dollar_dollar := msg
					var _t1766 *pb.Data
					if hasProtoField(_dollar_dollar, "data") {
						_t1766 = _dollar_dollar.GetData()
					}
					deconstruct_result979 := _t1766
					if deconstruct_result979 != nil {
						unwrapped980 := deconstruct_result979
						p.pretty_data(unwrapped980)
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
	flat994 := p.tryFlat(msg, func() { p.pretty_def(msg) })
	if flat994 != nil {
		p.write(*flat994)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1767 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1767 = _dollar_dollar.GetAttrs()
		}
		fields988 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetBody(), _t1767}
		unwrapped_fields989 := fields988
		p.write("(")
		p.write("def")
		p.indentSexp()
		p.newline()
		field990 := unwrapped_fields989[0].(*pb.RelationId)
		p.pretty_relation_id(field990)
		p.newline()
		field991 := unwrapped_fields989[1].(*pb.Abstraction)
		p.pretty_abstraction(field991)
		field992 := unwrapped_fields989[2].([]*pb.Attribute)
		if field992 != nil {
			p.newline()
			opt_val993 := field992
			p.pretty_attrs(opt_val993)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_relation_id(msg *pb.RelationId) interface{} {
	flat999 := p.tryFlat(msg, func() { p.pretty_relation_id(msg) })
	if flat999 != nil {
		p.write(*flat999)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1768 *string
		if p.relationIdToString(_dollar_dollar) != nil {
			_t1769 := p.deconstruct_relation_id_string(_dollar_dollar)
			_t1768 = ptr(_t1769)
		}
		deconstruct_result997 := _t1768
		if deconstruct_result997 != nil {
			unwrapped998 := *deconstruct_result997
			p.write(":")
			p.write(unwrapped998)
		} else {
			_dollar_dollar := msg
			_t1770 := p.deconstruct_relation_id_uint128(_dollar_dollar)
			deconstruct_result995 := _t1770
			if deconstruct_result995 != nil {
				unwrapped996 := deconstruct_result995
				p.write(p.formatUint128(unwrapped996))
			} else {
				panic(ParseError{msg: "No matching rule for relation_id"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_abstraction(msg *pb.Abstraction) interface{} {
	flat1004 := p.tryFlat(msg, func() { p.pretty_abstraction(msg) })
	if flat1004 != nil {
		p.write(*flat1004)
		return nil
	} else {
		_dollar_dollar := msg
		_t1771 := p.deconstruct_bindings(_dollar_dollar)
		fields1000 := []interface{}{_t1771, _dollar_dollar.GetValue()}
		unwrapped_fields1001 := fields1000
		p.write("(")
		p.indent()
		field1002 := unwrapped_fields1001[0].([]interface{})
		p.pretty_bindings(field1002)
		p.newline()
		field1003 := unwrapped_fields1001[1].(*pb.Formula)
		p.pretty_formula(field1003)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_bindings(msg []interface{}) interface{} {
	flat1012 := p.tryFlat(msg, func() { p.pretty_bindings(msg) })
	if flat1012 != nil {
		p.write(*flat1012)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1772 []*pb.Binding
		if !(len(_dollar_dollar[1].([]*pb.Binding)) == 0) {
			_t1772 = _dollar_dollar[1].([]*pb.Binding)
		}
		fields1005 := []interface{}{_dollar_dollar[0].([]*pb.Binding), _t1772}
		unwrapped_fields1006 := fields1005
		p.write("[")
		p.indent()
		field1007 := unwrapped_fields1006[0].([]*pb.Binding)
		for i1009, elem1008 := range field1007 {
			if (i1009 > 0) {
				p.newline()
			}
			p.pretty_binding(elem1008)
		}
		field1010 := unwrapped_fields1006[1].([]*pb.Binding)
		if field1010 != nil {
			p.newline()
			opt_val1011 := field1010
			p.pretty_value_bindings(opt_val1011)
		}
		p.dedent()
		p.write("]")
	}
	return nil
}

func (p *PrettyPrinter) pretty_binding(msg *pb.Binding) interface{} {
	flat1017 := p.tryFlat(msg, func() { p.pretty_binding(msg) })
	if flat1017 != nil {
		p.write(*flat1017)
		return nil
	} else {
		_dollar_dollar := msg
		fields1013 := []interface{}{_dollar_dollar.GetVar().GetName(), _dollar_dollar.GetType()}
		unwrapped_fields1014 := fields1013
		field1015 := unwrapped_fields1014[0].(string)
		p.write(field1015)
		p.write("::")
		field1016 := unwrapped_fields1014[1].(*pb.Type)
		p.pretty_type(field1016)
	}
	return nil
}

func (p *PrettyPrinter) pretty_type(msg *pb.Type) interface{} {
	flat1048 := p.tryFlat(msg, func() { p.pretty_type(msg) })
	if flat1048 != nil {
		p.write(*flat1048)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1773 *pb.UnspecifiedType
		if hasProtoField(_dollar_dollar, "unspecified_type") {
			_t1773 = _dollar_dollar.GetUnspecifiedType()
		}
		deconstruct_result1046 := _t1773
		if deconstruct_result1046 != nil {
			unwrapped1047 := deconstruct_result1046
			p.pretty_unspecified_type(unwrapped1047)
		} else {
			_dollar_dollar := msg
			var _t1774 *pb.StringType
			if hasProtoField(_dollar_dollar, "string_type") {
				_t1774 = _dollar_dollar.GetStringType()
			}
			deconstruct_result1044 := _t1774
			if deconstruct_result1044 != nil {
				unwrapped1045 := deconstruct_result1044
				p.pretty_string_type(unwrapped1045)
			} else {
				_dollar_dollar := msg
				var _t1775 *pb.IntType
				if hasProtoField(_dollar_dollar, "int_type") {
					_t1775 = _dollar_dollar.GetIntType()
				}
				deconstruct_result1042 := _t1775
				if deconstruct_result1042 != nil {
					unwrapped1043 := deconstruct_result1042
					p.pretty_int_type(unwrapped1043)
				} else {
					_dollar_dollar := msg
					var _t1776 *pb.FloatType
					if hasProtoField(_dollar_dollar, "float_type") {
						_t1776 = _dollar_dollar.GetFloatType()
					}
					deconstruct_result1040 := _t1776
					if deconstruct_result1040 != nil {
						unwrapped1041 := deconstruct_result1040
						p.pretty_float_type(unwrapped1041)
					} else {
						_dollar_dollar := msg
						var _t1777 *pb.UInt128Type
						if hasProtoField(_dollar_dollar, "uint128_type") {
							_t1777 = _dollar_dollar.GetUint128Type()
						}
						deconstruct_result1038 := _t1777
						if deconstruct_result1038 != nil {
							unwrapped1039 := deconstruct_result1038
							p.pretty_uint128_type(unwrapped1039)
						} else {
							_dollar_dollar := msg
							var _t1778 *pb.Int128Type
							if hasProtoField(_dollar_dollar, "int128_type") {
								_t1778 = _dollar_dollar.GetInt128Type()
							}
							deconstruct_result1036 := _t1778
							if deconstruct_result1036 != nil {
								unwrapped1037 := deconstruct_result1036
								p.pretty_int128_type(unwrapped1037)
							} else {
								_dollar_dollar := msg
								var _t1779 *pb.DateType
								if hasProtoField(_dollar_dollar, "date_type") {
									_t1779 = _dollar_dollar.GetDateType()
								}
								deconstruct_result1034 := _t1779
								if deconstruct_result1034 != nil {
									unwrapped1035 := deconstruct_result1034
									p.pretty_date_type(unwrapped1035)
								} else {
									_dollar_dollar := msg
									var _t1780 *pb.DateTimeType
									if hasProtoField(_dollar_dollar, "datetime_type") {
										_t1780 = _dollar_dollar.GetDatetimeType()
									}
									deconstruct_result1032 := _t1780
									if deconstruct_result1032 != nil {
										unwrapped1033 := deconstruct_result1032
										p.pretty_datetime_type(unwrapped1033)
									} else {
										_dollar_dollar := msg
										var _t1781 *pb.MissingType
										if hasProtoField(_dollar_dollar, "missing_type") {
											_t1781 = _dollar_dollar.GetMissingType()
										}
										deconstruct_result1030 := _t1781
										if deconstruct_result1030 != nil {
											unwrapped1031 := deconstruct_result1030
											p.pretty_missing_type(unwrapped1031)
										} else {
											_dollar_dollar := msg
											var _t1782 *pb.DecimalType
											if hasProtoField(_dollar_dollar, "decimal_type") {
												_t1782 = _dollar_dollar.GetDecimalType()
											}
											deconstruct_result1028 := _t1782
											if deconstruct_result1028 != nil {
												unwrapped1029 := deconstruct_result1028
												p.pretty_decimal_type(unwrapped1029)
											} else {
												_dollar_dollar := msg
												var _t1783 *pb.BooleanType
												if hasProtoField(_dollar_dollar, "boolean_type") {
													_t1783 = _dollar_dollar.GetBooleanType()
												}
												deconstruct_result1026 := _t1783
												if deconstruct_result1026 != nil {
													unwrapped1027 := deconstruct_result1026
													p.pretty_boolean_type(unwrapped1027)
												} else {
													_dollar_dollar := msg
													var _t1784 *pb.Int32Type
													if hasProtoField(_dollar_dollar, "int32_type") {
														_t1784 = _dollar_dollar.GetInt32Type()
													}
													deconstruct_result1024 := _t1784
													if deconstruct_result1024 != nil {
														unwrapped1025 := deconstruct_result1024
														p.pretty_int32_type(unwrapped1025)
													} else {
														_dollar_dollar := msg
														var _t1785 *pb.Float32Type
														if hasProtoField(_dollar_dollar, "float32_type") {
															_t1785 = _dollar_dollar.GetFloat32Type()
														}
														deconstruct_result1022 := _t1785
														if deconstruct_result1022 != nil {
															unwrapped1023 := deconstruct_result1022
															p.pretty_float32_type(unwrapped1023)
														} else {
															_dollar_dollar := msg
															var _t1786 *pb.UInt32Type
															if hasProtoField(_dollar_dollar, "uint32_type") {
																_t1786 = _dollar_dollar.GetUint32Type()
															}
															deconstruct_result1020 := _t1786
															if deconstruct_result1020 != nil {
																unwrapped1021 := deconstruct_result1020
																p.pretty_uint32_type(unwrapped1021)
															} else {
																_dollar_dollar := msg
																var _t1787 *pb.FixedType
																if hasProtoField(_dollar_dollar, "fixed_type") {
																	_t1787 = _dollar_dollar.GetFixedType()
																}
																deconstruct_result1018 := _t1787
																if deconstruct_result1018 != nil {
																	unwrapped1019 := deconstruct_result1018
																	p.pretty_fixed_type(unwrapped1019)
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
	fields1049 := msg
	_ = fields1049
	p.write("UNKNOWN")
	return nil
}

func (p *PrettyPrinter) pretty_string_type(msg *pb.StringType) interface{} {
	fields1050 := msg
	_ = fields1050
	p.write("STRING")
	return nil
}

func (p *PrettyPrinter) pretty_int_type(msg *pb.IntType) interface{} {
	fields1051 := msg
	_ = fields1051
	p.write("INT")
	return nil
}

func (p *PrettyPrinter) pretty_float_type(msg *pb.FloatType) interface{} {
	fields1052 := msg
	_ = fields1052
	p.write("FLOAT")
	return nil
}

func (p *PrettyPrinter) pretty_uint128_type(msg *pb.UInt128Type) interface{} {
	fields1053 := msg
	_ = fields1053
	p.write("UINT128")
	return nil
}

func (p *PrettyPrinter) pretty_int128_type(msg *pb.Int128Type) interface{} {
	fields1054 := msg
	_ = fields1054
	p.write("INT128")
	return nil
}

func (p *PrettyPrinter) pretty_date_type(msg *pb.DateType) interface{} {
	fields1055 := msg
	_ = fields1055
	p.write("DATE")
	return nil
}

func (p *PrettyPrinter) pretty_datetime_type(msg *pb.DateTimeType) interface{} {
	fields1056 := msg
	_ = fields1056
	p.write("DATETIME")
	return nil
}

func (p *PrettyPrinter) pretty_missing_type(msg *pb.MissingType) interface{} {
	fields1057 := msg
	_ = fields1057
	p.write("MISSING")
	return nil
}

func (p *PrettyPrinter) pretty_decimal_type(msg *pb.DecimalType) interface{} {
	flat1062 := p.tryFlat(msg, func() { p.pretty_decimal_type(msg) })
	if flat1062 != nil {
		p.write(*flat1062)
		return nil
	} else {
		_dollar_dollar := msg
		fields1058 := []interface{}{int64(_dollar_dollar.GetPrecision()), int64(_dollar_dollar.GetScale())}
		unwrapped_fields1059 := fields1058
		p.write("(")
		p.write("DECIMAL")
		p.indentSexp()
		p.newline()
		field1060 := unwrapped_fields1059[0].(int64)
		p.write(fmt.Sprintf("%d", field1060))
		p.newline()
		field1061 := unwrapped_fields1059[1].(int64)
		p.write(fmt.Sprintf("%d", field1061))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_boolean_type(msg *pb.BooleanType) interface{} {
	fields1063 := msg
	_ = fields1063
	p.write("BOOLEAN")
	return nil
}

func (p *PrettyPrinter) pretty_int32_type(msg *pb.Int32Type) interface{} {
	fields1064 := msg
	_ = fields1064
	p.write("INT32")
	return nil
}

func (p *PrettyPrinter) pretty_float32_type(msg *pb.Float32Type) interface{} {
	fields1065 := msg
	_ = fields1065
	p.write("FLOAT32")
	return nil
}

func (p *PrettyPrinter) pretty_uint32_type(msg *pb.UInt32Type) interface{} {
	fields1066 := msg
	_ = fields1066
	p.write("UINT32")
	return nil
}

func (p *PrettyPrinter) pretty_fixed_type(msg *pb.FixedType) interface{} {
	flat1069 := p.tryFlat(msg, func() { p.pretty_fixed_type(msg) })
	if flat1069 != nil {
		p.write(*flat1069)
		return nil
	} else {
		_dollar_dollar := msg
		fields1067 := int64(_dollar_dollar.GetLength())
		unwrapped_fields1068 := fields1067
		p.write("(")
		p.write("FIXED")
		p.indentSexp()
		p.newline()
		p.write(fmt.Sprintf("%d", unwrapped_fields1068))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_value_bindings(msg []*pb.Binding) interface{} {
	flat1073 := p.tryFlat(msg, func() { p.pretty_value_bindings(msg) })
	if flat1073 != nil {
		p.write(*flat1073)
		return nil
	} else {
		fields1070 := msg
		p.write("|")
		if !(len(fields1070) == 0) {
			p.write(" ")
			for i1072, elem1071 := range fields1070 {
				if (i1072 > 0) {
					p.newline()
				}
				p.pretty_binding(elem1071)
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_formula(msg *pb.Formula) interface{} {
	flat1100 := p.tryFlat(msg, func() { p.pretty_formula(msg) })
	if flat1100 != nil {
		p.write(*flat1100)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1788 *pb.Conjunction
		if (hasProtoField(_dollar_dollar, "conjunction") && len(_dollar_dollar.GetConjunction().GetArgs()) == 0) {
			_t1788 = _dollar_dollar.GetConjunction()
		}
		deconstruct_result1098 := _t1788
		if deconstruct_result1098 != nil {
			unwrapped1099 := deconstruct_result1098
			p.pretty_true(unwrapped1099)
		} else {
			_dollar_dollar := msg
			var _t1789 *pb.Disjunction
			if (hasProtoField(_dollar_dollar, "disjunction") && len(_dollar_dollar.GetDisjunction().GetArgs()) == 0) {
				_t1789 = _dollar_dollar.GetDisjunction()
			}
			deconstruct_result1096 := _t1789
			if deconstruct_result1096 != nil {
				unwrapped1097 := deconstruct_result1096
				p.pretty_false(unwrapped1097)
			} else {
				_dollar_dollar := msg
				var _t1790 *pb.Exists
				if hasProtoField(_dollar_dollar, "exists") {
					_t1790 = _dollar_dollar.GetExists()
				}
				deconstruct_result1094 := _t1790
				if deconstruct_result1094 != nil {
					unwrapped1095 := deconstruct_result1094
					p.pretty_exists(unwrapped1095)
				} else {
					_dollar_dollar := msg
					var _t1791 *pb.Reduce
					if hasProtoField(_dollar_dollar, "reduce") {
						_t1791 = _dollar_dollar.GetReduce()
					}
					deconstruct_result1092 := _t1791
					if deconstruct_result1092 != nil {
						unwrapped1093 := deconstruct_result1092
						p.pretty_reduce(unwrapped1093)
					} else {
						_dollar_dollar := msg
						var _t1792 *pb.Conjunction
						if (hasProtoField(_dollar_dollar, "conjunction") && !(len(_dollar_dollar.GetConjunction().GetArgs()) == 0)) {
							_t1792 = _dollar_dollar.GetConjunction()
						}
						deconstruct_result1090 := _t1792
						if deconstruct_result1090 != nil {
							unwrapped1091 := deconstruct_result1090
							p.pretty_conjunction(unwrapped1091)
						} else {
							_dollar_dollar := msg
							var _t1793 *pb.Disjunction
							if (hasProtoField(_dollar_dollar, "disjunction") && !(len(_dollar_dollar.GetDisjunction().GetArgs()) == 0)) {
								_t1793 = _dollar_dollar.GetDisjunction()
							}
							deconstruct_result1088 := _t1793
							if deconstruct_result1088 != nil {
								unwrapped1089 := deconstruct_result1088
								p.pretty_disjunction(unwrapped1089)
							} else {
								_dollar_dollar := msg
								var _t1794 *pb.Not
								if hasProtoField(_dollar_dollar, "not") {
									_t1794 = _dollar_dollar.GetNot()
								}
								deconstruct_result1086 := _t1794
								if deconstruct_result1086 != nil {
									unwrapped1087 := deconstruct_result1086
									p.pretty_not(unwrapped1087)
								} else {
									_dollar_dollar := msg
									var _t1795 *pb.FFI
									if hasProtoField(_dollar_dollar, "ffi") {
										_t1795 = _dollar_dollar.GetFfi()
									}
									deconstruct_result1084 := _t1795
									if deconstruct_result1084 != nil {
										unwrapped1085 := deconstruct_result1084
										p.pretty_ffi(unwrapped1085)
									} else {
										_dollar_dollar := msg
										var _t1796 *pb.Atom
										if hasProtoField(_dollar_dollar, "atom") {
											_t1796 = _dollar_dollar.GetAtom()
										}
										deconstruct_result1082 := _t1796
										if deconstruct_result1082 != nil {
											unwrapped1083 := deconstruct_result1082
											p.pretty_atom(unwrapped1083)
										} else {
											_dollar_dollar := msg
											var _t1797 *pb.Pragma
											if hasProtoField(_dollar_dollar, "pragma") {
												_t1797 = _dollar_dollar.GetPragma()
											}
											deconstruct_result1080 := _t1797
											if deconstruct_result1080 != nil {
												unwrapped1081 := deconstruct_result1080
												p.pretty_pragma(unwrapped1081)
											} else {
												_dollar_dollar := msg
												var _t1798 *pb.Primitive
												if hasProtoField(_dollar_dollar, "primitive") {
													_t1798 = _dollar_dollar.GetPrimitive()
												}
												deconstruct_result1078 := _t1798
												if deconstruct_result1078 != nil {
													unwrapped1079 := deconstruct_result1078
													p.pretty_primitive(unwrapped1079)
												} else {
													_dollar_dollar := msg
													var _t1799 *pb.RelAtom
													if hasProtoField(_dollar_dollar, "rel_atom") {
														_t1799 = _dollar_dollar.GetRelAtom()
													}
													deconstruct_result1076 := _t1799
													if deconstruct_result1076 != nil {
														unwrapped1077 := deconstruct_result1076
														p.pretty_rel_atom(unwrapped1077)
													} else {
														_dollar_dollar := msg
														var _t1800 *pb.Cast
														if hasProtoField(_dollar_dollar, "cast") {
															_t1800 = _dollar_dollar.GetCast()
														}
														deconstruct_result1074 := _t1800
														if deconstruct_result1074 != nil {
															unwrapped1075 := deconstruct_result1074
															p.pretty_cast(unwrapped1075)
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
	fields1101 := msg
	_ = fields1101
	p.write("(")
	p.write("true")
	p.write(")")
	return nil
}

func (p *PrettyPrinter) pretty_false(msg *pb.Disjunction) interface{} {
	fields1102 := msg
	_ = fields1102
	p.write("(")
	p.write("false")
	p.write(")")
	return nil
}

func (p *PrettyPrinter) pretty_exists(msg *pb.Exists) interface{} {
	flat1107 := p.tryFlat(msg, func() { p.pretty_exists(msg) })
	if flat1107 != nil {
		p.write(*flat1107)
		return nil
	} else {
		_dollar_dollar := msg
		_t1801 := p.deconstruct_bindings(_dollar_dollar.GetBody())
		fields1103 := []interface{}{_t1801, _dollar_dollar.GetBody().GetValue()}
		unwrapped_fields1104 := fields1103
		p.write("(")
		p.write("exists")
		p.indentSexp()
		p.newline()
		field1105 := unwrapped_fields1104[0].([]interface{})
		p.pretty_bindings(field1105)
		p.newline()
		field1106 := unwrapped_fields1104[1].(*pb.Formula)
		p.pretty_formula(field1106)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_reduce(msg *pb.Reduce) interface{} {
	flat1113 := p.tryFlat(msg, func() { p.pretty_reduce(msg) })
	if flat1113 != nil {
		p.write(*flat1113)
		return nil
	} else {
		_dollar_dollar := msg
		fields1108 := []interface{}{_dollar_dollar.GetOp(), _dollar_dollar.GetBody(), _dollar_dollar.GetTerms()}
		unwrapped_fields1109 := fields1108
		p.write("(")
		p.write("reduce")
		p.indentSexp()
		p.newline()
		field1110 := unwrapped_fields1109[0].(*pb.Abstraction)
		p.pretty_abstraction(field1110)
		p.newline()
		field1111 := unwrapped_fields1109[1].(*pb.Abstraction)
		p.pretty_abstraction(field1111)
		p.newline()
		field1112 := unwrapped_fields1109[2].([]*pb.Term)
		p.pretty_terms(field1112)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_terms(msg []*pb.Term) interface{} {
	flat1117 := p.tryFlat(msg, func() { p.pretty_terms(msg) })
	if flat1117 != nil {
		p.write(*flat1117)
		return nil
	} else {
		fields1114 := msg
		p.write("(")
		p.write("terms")
		p.indentSexp()
		if !(len(fields1114) == 0) {
			p.newline()
			for i1116, elem1115 := range fields1114 {
				if (i1116 > 0) {
					p.newline()
				}
				p.pretty_term(elem1115)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_term(msg *pb.Term) interface{} {
	flat1122 := p.tryFlat(msg, func() { p.pretty_term(msg) })
	if flat1122 != nil {
		p.write(*flat1122)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1802 *pb.Var
		if hasProtoField(_dollar_dollar, "var") {
			_t1802 = _dollar_dollar.GetVar()
		}
		deconstruct_result1120 := _t1802
		if deconstruct_result1120 != nil {
			unwrapped1121 := deconstruct_result1120
			p.pretty_var(unwrapped1121)
		} else {
			_dollar_dollar := msg
			var _t1803 *pb.Value
			if hasProtoField(_dollar_dollar, "constant") {
				_t1803 = _dollar_dollar.GetConstant()
			}
			deconstruct_result1118 := _t1803
			if deconstruct_result1118 != nil {
				unwrapped1119 := deconstruct_result1118
				p.pretty_value(unwrapped1119)
			} else {
				panic(ParseError{msg: "No matching rule for term"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_var(msg *pb.Var) interface{} {
	flat1125 := p.tryFlat(msg, func() { p.pretty_var(msg) })
	if flat1125 != nil {
		p.write(*flat1125)
		return nil
	} else {
		_dollar_dollar := msg
		fields1123 := _dollar_dollar.GetName()
		unwrapped_fields1124 := fields1123
		p.write(unwrapped_fields1124)
	}
	return nil
}

func (p *PrettyPrinter) pretty_value(msg *pb.Value) interface{} {
	flat1151 := p.tryFlat(msg, func() { p.pretty_value(msg) })
	if flat1151 != nil {
		p.write(*flat1151)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1804 *pb.DateValue
		if hasProtoField(_dollar_dollar, "date_value") {
			_t1804 = _dollar_dollar.GetDateValue()
		}
		deconstruct_result1149 := _t1804
		if deconstruct_result1149 != nil {
			unwrapped1150 := deconstruct_result1149
			p.pretty_date(unwrapped1150)
		} else {
			_dollar_dollar := msg
			var _t1805 *pb.DateTimeValue
			if hasProtoField(_dollar_dollar, "datetime_value") {
				_t1805 = _dollar_dollar.GetDatetimeValue()
			}
			deconstruct_result1147 := _t1805
			if deconstruct_result1147 != nil {
				unwrapped1148 := deconstruct_result1147
				p.pretty_datetime(unwrapped1148)
			} else {
				_dollar_dollar := msg
				var _t1806 *string
				if hasProtoField(_dollar_dollar, "string_value") {
					_t1806 = ptr(_dollar_dollar.GetStringValue())
				}
				deconstruct_result1145 := _t1806
				if deconstruct_result1145 != nil {
					unwrapped1146 := *deconstruct_result1145
					p.write(p.formatStringValue(unwrapped1146))
				} else {
					_dollar_dollar := msg
					var _t1807 *int32
					if hasProtoField(_dollar_dollar, "int32_value") {
						_t1807 = ptr(_dollar_dollar.GetInt32Value())
					}
					deconstruct_result1143 := _t1807
					if deconstruct_result1143 != nil {
						unwrapped1144 := *deconstruct_result1143
						p.write(fmt.Sprintf("%di32", unwrapped1144))
					} else {
						_dollar_dollar := msg
						var _t1808 *int64
						if hasProtoField(_dollar_dollar, "int_value") {
							_t1808 = ptr(_dollar_dollar.GetIntValue())
						}
						deconstruct_result1141 := _t1808
						if deconstruct_result1141 != nil {
							unwrapped1142 := *deconstruct_result1141
							p.write(fmt.Sprintf("%d", unwrapped1142))
						} else {
							_dollar_dollar := msg
							var _t1809 *float32
							if hasProtoField(_dollar_dollar, "float32_value") {
								_t1809 = ptr(_dollar_dollar.GetFloat32Value())
							}
							deconstruct_result1139 := _t1809
							if deconstruct_result1139 != nil {
								unwrapped1140 := *deconstruct_result1139
								p.write(formatFloat32(unwrapped1140))
							} else {
								_dollar_dollar := msg
								var _t1810 *float64
								if hasProtoField(_dollar_dollar, "float_value") {
									_t1810 = ptr(_dollar_dollar.GetFloatValue())
								}
								deconstruct_result1137 := _t1810
								if deconstruct_result1137 != nil {
									unwrapped1138 := *deconstruct_result1137
									p.write(formatFloat64(unwrapped1138))
								} else {
									_dollar_dollar := msg
									var _t1811 *uint32
									if hasProtoField(_dollar_dollar, "uint32_value") {
										_t1811 = ptr(_dollar_dollar.GetUint32Value())
									}
									deconstruct_result1135 := _t1811
									if deconstruct_result1135 != nil {
										unwrapped1136 := *deconstruct_result1135
										p.write(fmt.Sprintf("%du32", unwrapped1136))
									} else {
										_dollar_dollar := msg
										var _t1812 *pb.UInt128Value
										if hasProtoField(_dollar_dollar, "uint128_value") {
											_t1812 = _dollar_dollar.GetUint128Value()
										}
										deconstruct_result1133 := _t1812
										if deconstruct_result1133 != nil {
											unwrapped1134 := deconstruct_result1133
											p.write(p.formatUint128(unwrapped1134))
										} else {
											_dollar_dollar := msg
											var _t1813 *pb.Int128Value
											if hasProtoField(_dollar_dollar, "int128_value") {
												_t1813 = _dollar_dollar.GetInt128Value()
											}
											deconstruct_result1131 := _t1813
											if deconstruct_result1131 != nil {
												unwrapped1132 := deconstruct_result1131
												p.write(p.formatInt128(unwrapped1132))
											} else {
												_dollar_dollar := msg
												var _t1814 *pb.DecimalValue
												if hasProtoField(_dollar_dollar, "decimal_value") {
													_t1814 = _dollar_dollar.GetDecimalValue()
												}
												deconstruct_result1129 := _t1814
												if deconstruct_result1129 != nil {
													unwrapped1130 := deconstruct_result1129
													p.write(p.formatDecimal(unwrapped1130))
												} else {
													_dollar_dollar := msg
													var _t1815 *bool
													if hasProtoField(_dollar_dollar, "boolean_value") {
														_t1815 = ptr(_dollar_dollar.GetBooleanValue())
													}
													deconstruct_result1127 := _t1815
													if deconstruct_result1127 != nil {
														unwrapped1128 := *deconstruct_result1127
														p.pretty_boolean_value(unwrapped1128)
													} else {
														fields1126 := msg
														_ = fields1126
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
	flat1157 := p.tryFlat(msg, func() { p.pretty_date(msg) })
	if flat1157 != nil {
		p.write(*flat1157)
		return nil
	} else {
		_dollar_dollar := msg
		fields1152 := []interface{}{int64(_dollar_dollar.GetYear()), int64(_dollar_dollar.GetMonth()), int64(_dollar_dollar.GetDay())}
		unwrapped_fields1153 := fields1152
		p.write("(")
		p.write("date")
		p.indentSexp()
		p.newline()
		field1154 := unwrapped_fields1153[0].(int64)
		p.write(fmt.Sprintf("%d", field1154))
		p.newline()
		field1155 := unwrapped_fields1153[1].(int64)
		p.write(fmt.Sprintf("%d", field1155))
		p.newline()
		field1156 := unwrapped_fields1153[2].(int64)
		p.write(fmt.Sprintf("%d", field1156))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_datetime(msg *pb.DateTimeValue) interface{} {
	flat1168 := p.tryFlat(msg, func() { p.pretty_datetime(msg) })
	if flat1168 != nil {
		p.write(*flat1168)
		return nil
	} else {
		_dollar_dollar := msg
		fields1158 := []interface{}{int64(_dollar_dollar.GetYear()), int64(_dollar_dollar.GetMonth()), int64(_dollar_dollar.GetDay()), int64(_dollar_dollar.GetHour()), int64(_dollar_dollar.GetMinute()), int64(_dollar_dollar.GetSecond()), ptr(int64(_dollar_dollar.GetMicrosecond()))}
		unwrapped_fields1159 := fields1158
		p.write("(")
		p.write("datetime")
		p.indentSexp()
		p.newline()
		field1160 := unwrapped_fields1159[0].(int64)
		p.write(fmt.Sprintf("%d", field1160))
		p.newline()
		field1161 := unwrapped_fields1159[1].(int64)
		p.write(fmt.Sprintf("%d", field1161))
		p.newline()
		field1162 := unwrapped_fields1159[2].(int64)
		p.write(fmt.Sprintf("%d", field1162))
		p.newline()
		field1163 := unwrapped_fields1159[3].(int64)
		p.write(fmt.Sprintf("%d", field1163))
		p.newline()
		field1164 := unwrapped_fields1159[4].(int64)
		p.write(fmt.Sprintf("%d", field1164))
		p.newline()
		field1165 := unwrapped_fields1159[5].(int64)
		p.write(fmt.Sprintf("%d", field1165))
		field1166 := unwrapped_fields1159[6].(*int64)
		if field1166 != nil {
			p.newline()
			opt_val1167 := *field1166
			p.write(fmt.Sprintf("%d", opt_val1167))
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_conjunction(msg *pb.Conjunction) interface{} {
	flat1173 := p.tryFlat(msg, func() { p.pretty_conjunction(msg) })
	if flat1173 != nil {
		p.write(*flat1173)
		return nil
	} else {
		_dollar_dollar := msg
		fields1169 := _dollar_dollar.GetArgs()
		unwrapped_fields1170 := fields1169
		p.write("(")
		p.write("and")
		p.indentSexp()
		if !(len(unwrapped_fields1170) == 0) {
			p.newline()
			for i1172, elem1171 := range unwrapped_fields1170 {
				if (i1172 > 0) {
					p.newline()
				}
				p.pretty_formula(elem1171)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_disjunction(msg *pb.Disjunction) interface{} {
	flat1178 := p.tryFlat(msg, func() { p.pretty_disjunction(msg) })
	if flat1178 != nil {
		p.write(*flat1178)
		return nil
	} else {
		_dollar_dollar := msg
		fields1174 := _dollar_dollar.GetArgs()
		unwrapped_fields1175 := fields1174
		p.write("(")
		p.write("or")
		p.indentSexp()
		if !(len(unwrapped_fields1175) == 0) {
			p.newline()
			for i1177, elem1176 := range unwrapped_fields1175 {
				if (i1177 > 0) {
					p.newline()
				}
				p.pretty_formula(elem1176)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_not(msg *pb.Not) interface{} {
	flat1181 := p.tryFlat(msg, func() { p.pretty_not(msg) })
	if flat1181 != nil {
		p.write(*flat1181)
		return nil
	} else {
		_dollar_dollar := msg
		fields1179 := _dollar_dollar.GetArg()
		unwrapped_fields1180 := fields1179
		p.write("(")
		p.write("not")
		p.indentSexp()
		p.newline()
		p.pretty_formula(unwrapped_fields1180)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_ffi(msg *pb.FFI) interface{} {
	flat1187 := p.tryFlat(msg, func() { p.pretty_ffi(msg) })
	if flat1187 != nil {
		p.write(*flat1187)
		return nil
	} else {
		_dollar_dollar := msg
		fields1182 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetArgs(), _dollar_dollar.GetTerms()}
		unwrapped_fields1183 := fields1182
		p.write("(")
		p.write("ffi")
		p.indentSexp()
		p.newline()
		field1184 := unwrapped_fields1183[0].(string)
		p.pretty_name(field1184)
		p.newline()
		field1185 := unwrapped_fields1183[1].([]*pb.Abstraction)
		p.pretty_ffi_args(field1185)
		p.newline()
		field1186 := unwrapped_fields1183[2].([]*pb.Term)
		p.pretty_terms(field1186)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_name(msg string) interface{} {
	flat1189 := p.tryFlat(msg, func() { p.pretty_name(msg) })
	if flat1189 != nil {
		p.write(*flat1189)
		return nil
	} else {
		fields1188 := msg
		p.write(":")
		p.write(fields1188)
	}
	return nil
}

func (p *PrettyPrinter) pretty_ffi_args(msg []*pb.Abstraction) interface{} {
	flat1193 := p.tryFlat(msg, func() { p.pretty_ffi_args(msg) })
	if flat1193 != nil {
		p.write(*flat1193)
		return nil
	} else {
		fields1190 := msg
		p.write("(")
		p.write("args")
		p.indentSexp()
		if !(len(fields1190) == 0) {
			p.newline()
			for i1192, elem1191 := range fields1190 {
				if (i1192 > 0) {
					p.newline()
				}
				p.pretty_abstraction(elem1191)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_atom(msg *pb.Atom) interface{} {
	flat1200 := p.tryFlat(msg, func() { p.pretty_atom(msg) })
	if flat1200 != nil {
		p.write(*flat1200)
		return nil
	} else {
		_dollar_dollar := msg
		fields1194 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetTerms()}
		unwrapped_fields1195 := fields1194
		p.write("(")
		p.write("atom")
		p.indentSexp()
		p.newline()
		field1196 := unwrapped_fields1195[0].(*pb.RelationId)
		p.pretty_relation_id(field1196)
		field1197 := unwrapped_fields1195[1].([]*pb.Term)
		if !(len(field1197) == 0) {
			p.newline()
			for i1199, elem1198 := range field1197 {
				if (i1199 > 0) {
					p.newline()
				}
				p.pretty_term(elem1198)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_pragma(msg *pb.Pragma) interface{} {
	flat1207 := p.tryFlat(msg, func() { p.pretty_pragma(msg) })
	if flat1207 != nil {
		p.write(*flat1207)
		return nil
	} else {
		_dollar_dollar := msg
		fields1201 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetTerms()}
		unwrapped_fields1202 := fields1201
		p.write("(")
		p.write("pragma")
		p.indentSexp()
		p.newline()
		field1203 := unwrapped_fields1202[0].(string)
		p.pretty_name(field1203)
		field1204 := unwrapped_fields1202[1].([]*pb.Term)
		if !(len(field1204) == 0) {
			p.newline()
			for i1206, elem1205 := range field1204 {
				if (i1206 > 0) {
					p.newline()
				}
				p.pretty_term(elem1205)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_primitive(msg *pb.Primitive) interface{} {
	flat1223 := p.tryFlat(msg, func() { p.pretty_primitive(msg) })
	if flat1223 != nil {
		p.write(*flat1223)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1816 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_eq" {
			_t1816 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
		}
		guard_result1222 := _t1816
		if guard_result1222 != nil {
			p.pretty_eq(msg)
		} else {
			_dollar_dollar := msg
			var _t1817 []interface{}
			if _dollar_dollar.GetName() == "rel_primitive_lt_monotype" {
				_t1817 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
			}
			guard_result1221 := _t1817
			if guard_result1221 != nil {
				p.pretty_lt(msg)
			} else {
				_dollar_dollar := msg
				var _t1818 []interface{}
				if _dollar_dollar.GetName() == "rel_primitive_lt_eq_monotype" {
					_t1818 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
				}
				guard_result1220 := _t1818
				if guard_result1220 != nil {
					p.pretty_lt_eq(msg)
				} else {
					_dollar_dollar := msg
					var _t1819 []interface{}
					if _dollar_dollar.GetName() == "rel_primitive_gt_monotype" {
						_t1819 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
					}
					guard_result1219 := _t1819
					if guard_result1219 != nil {
						p.pretty_gt(msg)
					} else {
						_dollar_dollar := msg
						var _t1820 []interface{}
						if _dollar_dollar.GetName() == "rel_primitive_gt_eq_monotype" {
							_t1820 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
						}
						guard_result1218 := _t1820
						if guard_result1218 != nil {
							p.pretty_gt_eq(msg)
						} else {
							_dollar_dollar := msg
							var _t1821 []interface{}
							if _dollar_dollar.GetName() == "rel_primitive_add_monotype" {
								_t1821 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
							}
							guard_result1217 := _t1821
							if guard_result1217 != nil {
								p.pretty_add(msg)
							} else {
								_dollar_dollar := msg
								var _t1822 []interface{}
								if _dollar_dollar.GetName() == "rel_primitive_subtract_monotype" {
									_t1822 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
								}
								guard_result1216 := _t1822
								if guard_result1216 != nil {
									p.pretty_minus(msg)
								} else {
									_dollar_dollar := msg
									var _t1823 []interface{}
									if _dollar_dollar.GetName() == "rel_primitive_multiply_monotype" {
										_t1823 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
									}
									guard_result1215 := _t1823
									if guard_result1215 != nil {
										p.pretty_multiply(msg)
									} else {
										_dollar_dollar := msg
										var _t1824 []interface{}
										if _dollar_dollar.GetName() == "rel_primitive_divide_monotype" {
											_t1824 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
										}
										guard_result1214 := _t1824
										if guard_result1214 != nil {
											p.pretty_divide(msg)
										} else {
											_dollar_dollar := msg
											fields1208 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetTerms()}
											unwrapped_fields1209 := fields1208
											p.write("(")
											p.write("primitive")
											p.indentSexp()
											p.newline()
											field1210 := unwrapped_fields1209[0].(string)
											p.pretty_name(field1210)
											field1211 := unwrapped_fields1209[1].([]*pb.RelTerm)
											if !(len(field1211) == 0) {
												p.newline()
												for i1213, elem1212 := range field1211 {
													if (i1213 > 0) {
														p.newline()
													}
													p.pretty_rel_term(elem1212)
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
	flat1228 := p.tryFlat(msg, func() { p.pretty_eq(msg) })
	if flat1228 != nil {
		p.write(*flat1228)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1825 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_eq" {
			_t1825 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
		}
		fields1224 := _t1825
		unwrapped_fields1225 := fields1224
		p.write("(")
		p.write("=")
		p.indentSexp()
		p.newline()
		field1226 := unwrapped_fields1225[0].(*pb.Term)
		p.pretty_term(field1226)
		p.newline()
		field1227 := unwrapped_fields1225[1].(*pb.Term)
		p.pretty_term(field1227)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_lt(msg *pb.Primitive) interface{} {
	flat1233 := p.tryFlat(msg, func() { p.pretty_lt(msg) })
	if flat1233 != nil {
		p.write(*flat1233)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1826 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_lt_monotype" {
			_t1826 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
		}
		fields1229 := _t1826
		unwrapped_fields1230 := fields1229
		p.write("(")
		p.write("<")
		p.indentSexp()
		p.newline()
		field1231 := unwrapped_fields1230[0].(*pb.Term)
		p.pretty_term(field1231)
		p.newline()
		field1232 := unwrapped_fields1230[1].(*pb.Term)
		p.pretty_term(field1232)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_lt_eq(msg *pb.Primitive) interface{} {
	flat1238 := p.tryFlat(msg, func() { p.pretty_lt_eq(msg) })
	if flat1238 != nil {
		p.write(*flat1238)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1827 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_lt_eq_monotype" {
			_t1827 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
		}
		fields1234 := _t1827
		unwrapped_fields1235 := fields1234
		p.write("(")
		p.write("<=")
		p.indentSexp()
		p.newline()
		field1236 := unwrapped_fields1235[0].(*pb.Term)
		p.pretty_term(field1236)
		p.newline()
		field1237 := unwrapped_fields1235[1].(*pb.Term)
		p.pretty_term(field1237)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_gt(msg *pb.Primitive) interface{} {
	flat1243 := p.tryFlat(msg, func() { p.pretty_gt(msg) })
	if flat1243 != nil {
		p.write(*flat1243)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1828 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_gt_monotype" {
			_t1828 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
		}
		fields1239 := _t1828
		unwrapped_fields1240 := fields1239
		p.write("(")
		p.write(">")
		p.indentSexp()
		p.newline()
		field1241 := unwrapped_fields1240[0].(*pb.Term)
		p.pretty_term(field1241)
		p.newline()
		field1242 := unwrapped_fields1240[1].(*pb.Term)
		p.pretty_term(field1242)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_gt_eq(msg *pb.Primitive) interface{} {
	flat1248 := p.tryFlat(msg, func() { p.pretty_gt_eq(msg) })
	if flat1248 != nil {
		p.write(*flat1248)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1829 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_gt_eq_monotype" {
			_t1829 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm()}
		}
		fields1244 := _t1829
		unwrapped_fields1245 := fields1244
		p.write("(")
		p.write(">=")
		p.indentSexp()
		p.newline()
		field1246 := unwrapped_fields1245[0].(*pb.Term)
		p.pretty_term(field1246)
		p.newline()
		field1247 := unwrapped_fields1245[1].(*pb.Term)
		p.pretty_term(field1247)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_add(msg *pb.Primitive) interface{} {
	flat1254 := p.tryFlat(msg, func() { p.pretty_add(msg) })
	if flat1254 != nil {
		p.write(*flat1254)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1830 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_add_monotype" {
			_t1830 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
		}
		fields1249 := _t1830
		unwrapped_fields1250 := fields1249
		p.write("(")
		p.write("+")
		p.indentSexp()
		p.newline()
		field1251 := unwrapped_fields1250[0].(*pb.Term)
		p.pretty_term(field1251)
		p.newline()
		field1252 := unwrapped_fields1250[1].(*pb.Term)
		p.pretty_term(field1252)
		p.newline()
		field1253 := unwrapped_fields1250[2].(*pb.Term)
		p.pretty_term(field1253)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_minus(msg *pb.Primitive) interface{} {
	flat1260 := p.tryFlat(msg, func() { p.pretty_minus(msg) })
	if flat1260 != nil {
		p.write(*flat1260)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1831 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_subtract_monotype" {
			_t1831 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
		}
		fields1255 := _t1831
		unwrapped_fields1256 := fields1255
		p.write("(")
		p.write("-")
		p.indentSexp()
		p.newline()
		field1257 := unwrapped_fields1256[0].(*pb.Term)
		p.pretty_term(field1257)
		p.newline()
		field1258 := unwrapped_fields1256[1].(*pb.Term)
		p.pretty_term(field1258)
		p.newline()
		field1259 := unwrapped_fields1256[2].(*pb.Term)
		p.pretty_term(field1259)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_multiply(msg *pb.Primitive) interface{} {
	flat1266 := p.tryFlat(msg, func() { p.pretty_multiply(msg) })
	if flat1266 != nil {
		p.write(*flat1266)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1832 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_multiply_monotype" {
			_t1832 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
		}
		fields1261 := _t1832
		unwrapped_fields1262 := fields1261
		p.write("(")
		p.write("*")
		p.indentSexp()
		p.newline()
		field1263 := unwrapped_fields1262[0].(*pb.Term)
		p.pretty_term(field1263)
		p.newline()
		field1264 := unwrapped_fields1262[1].(*pb.Term)
		p.pretty_term(field1264)
		p.newline()
		field1265 := unwrapped_fields1262[2].(*pb.Term)
		p.pretty_term(field1265)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_divide(msg *pb.Primitive) interface{} {
	flat1272 := p.tryFlat(msg, func() { p.pretty_divide(msg) })
	if flat1272 != nil {
		p.write(*flat1272)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1833 []interface{}
		if _dollar_dollar.GetName() == "rel_primitive_divide_monotype" {
			_t1833 = []interface{}{_dollar_dollar.GetTerms()[0].GetTerm(), _dollar_dollar.GetTerms()[1].GetTerm(), _dollar_dollar.GetTerms()[2].GetTerm()}
		}
		fields1267 := _t1833
		unwrapped_fields1268 := fields1267
		p.write("(")
		p.write("/")
		p.indentSexp()
		p.newline()
		field1269 := unwrapped_fields1268[0].(*pb.Term)
		p.pretty_term(field1269)
		p.newline()
		field1270 := unwrapped_fields1268[1].(*pb.Term)
		p.pretty_term(field1270)
		p.newline()
		field1271 := unwrapped_fields1268[2].(*pb.Term)
		p.pretty_term(field1271)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_rel_term(msg *pb.RelTerm) interface{} {
	flat1277 := p.tryFlat(msg, func() { p.pretty_rel_term(msg) })
	if flat1277 != nil {
		p.write(*flat1277)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1834 *pb.Value
		if hasProtoField(_dollar_dollar, "specialized_value") {
			_t1834 = _dollar_dollar.GetSpecializedValue()
		}
		deconstruct_result1275 := _t1834
		if deconstruct_result1275 != nil {
			unwrapped1276 := deconstruct_result1275
			p.pretty_specialized_value(unwrapped1276)
		} else {
			_dollar_dollar := msg
			var _t1835 *pb.Term
			if hasProtoField(_dollar_dollar, "term") {
				_t1835 = _dollar_dollar.GetTerm()
			}
			deconstruct_result1273 := _t1835
			if deconstruct_result1273 != nil {
				unwrapped1274 := deconstruct_result1273
				p.pretty_term(unwrapped1274)
			} else {
				panic(ParseError{msg: "No matching rule for rel_term"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_specialized_value(msg *pb.Value) interface{} {
	flat1279 := p.tryFlat(msg, func() { p.pretty_specialized_value(msg) })
	if flat1279 != nil {
		p.write(*flat1279)
		return nil
	} else {
		fields1278 := msg
		p.write("#")
		p.pretty_raw_value(fields1278)
	}
	return nil
}

func (p *PrettyPrinter) pretty_rel_atom(msg *pb.RelAtom) interface{} {
	flat1286 := p.tryFlat(msg, func() { p.pretty_rel_atom(msg) })
	if flat1286 != nil {
		p.write(*flat1286)
		return nil
	} else {
		_dollar_dollar := msg
		fields1280 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetTerms()}
		unwrapped_fields1281 := fields1280
		p.write("(")
		p.write("relatom")
		p.indentSexp()
		p.newline()
		field1282 := unwrapped_fields1281[0].(string)
		p.pretty_name(field1282)
		field1283 := unwrapped_fields1281[1].([]*pb.RelTerm)
		if !(len(field1283) == 0) {
			p.newline()
			for i1285, elem1284 := range field1283 {
				if (i1285 > 0) {
					p.newline()
				}
				p.pretty_rel_term(elem1284)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_cast(msg *pb.Cast) interface{} {
	flat1291 := p.tryFlat(msg, func() { p.pretty_cast(msg) })
	if flat1291 != nil {
		p.write(*flat1291)
		return nil
	} else {
		_dollar_dollar := msg
		fields1287 := []interface{}{_dollar_dollar.GetInput(), _dollar_dollar.GetResult()}
		unwrapped_fields1288 := fields1287
		p.write("(")
		p.write("cast")
		p.indentSexp()
		p.newline()
		field1289 := unwrapped_fields1288[0].(*pb.Term)
		p.pretty_term(field1289)
		p.newline()
		field1290 := unwrapped_fields1288[1].(*pb.Term)
		p.pretty_term(field1290)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_attrs(msg []*pb.Attribute) interface{} {
	flat1295 := p.tryFlat(msg, func() { p.pretty_attrs(msg) })
	if flat1295 != nil {
		p.write(*flat1295)
		return nil
	} else {
		fields1292 := msg
		p.write("(")
		p.write("attrs")
		p.indentSexp()
		if !(len(fields1292) == 0) {
			p.newline()
			for i1294, elem1293 := range fields1292 {
				if (i1294 > 0) {
					p.newline()
				}
				p.pretty_attribute(elem1293)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_attribute(msg *pb.Attribute) interface{} {
	flat1302 := p.tryFlat(msg, func() { p.pretty_attribute(msg) })
	if flat1302 != nil {
		p.write(*flat1302)
		return nil
	} else {
		_dollar_dollar := msg
		fields1296 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetArgs()}
		unwrapped_fields1297 := fields1296
		p.write("(")
		p.write("attribute")
		p.indentSexp()
		p.newline()
		field1298 := unwrapped_fields1297[0].(string)
		p.pretty_name(field1298)
		field1299 := unwrapped_fields1297[1].([]*pb.Value)
		if !(len(field1299) == 0) {
			p.newline()
			for i1301, elem1300 := range field1299 {
				if (i1301 > 0) {
					p.newline()
				}
				p.pretty_raw_value(elem1300)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_algorithm(msg *pb.Algorithm) interface{} {
	flat1311 := p.tryFlat(msg, func() { p.pretty_algorithm(msg) })
	if flat1311 != nil {
		p.write(*flat1311)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1836 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1836 = _dollar_dollar.GetAttrs()
		}
		fields1303 := []interface{}{_dollar_dollar.GetGlobal(), _dollar_dollar.GetBody(), _t1836}
		unwrapped_fields1304 := fields1303
		p.write("(")
		p.write("algorithm")
		p.indentSexp()
		field1305 := unwrapped_fields1304[0].([]*pb.RelationId)
		if !(len(field1305) == 0) {
			p.newline()
			for i1307, elem1306 := range field1305 {
				if (i1307 > 0) {
					p.newline()
				}
				p.pretty_relation_id(elem1306)
			}
		}
		p.newline()
		field1308 := unwrapped_fields1304[1].(*pb.Script)
		p.pretty_script(field1308)
		field1309 := unwrapped_fields1304[2].([]*pb.Attribute)
		if field1309 != nil {
			p.newline()
			opt_val1310 := field1309
			p.pretty_attrs(opt_val1310)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_script(msg *pb.Script) interface{} {
	flat1316 := p.tryFlat(msg, func() { p.pretty_script(msg) })
	if flat1316 != nil {
		p.write(*flat1316)
		return nil
	} else {
		_dollar_dollar := msg
		fields1312 := _dollar_dollar.GetConstructs()
		unwrapped_fields1313 := fields1312
		p.write("(")
		p.write("script")
		p.indentSexp()
		if !(len(unwrapped_fields1313) == 0) {
			p.newline()
			for i1315, elem1314 := range unwrapped_fields1313 {
				if (i1315 > 0) {
					p.newline()
				}
				p.pretty_construct(elem1314)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_construct(msg *pb.Construct) interface{} {
	flat1321 := p.tryFlat(msg, func() { p.pretty_construct(msg) })
	if flat1321 != nil {
		p.write(*flat1321)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1837 *pb.Loop
		if hasProtoField(_dollar_dollar, "loop") {
			_t1837 = _dollar_dollar.GetLoop()
		}
		deconstruct_result1319 := _t1837
		if deconstruct_result1319 != nil {
			unwrapped1320 := deconstruct_result1319
			p.pretty_loop(unwrapped1320)
		} else {
			_dollar_dollar := msg
			var _t1838 *pb.Instruction
			if hasProtoField(_dollar_dollar, "instruction") {
				_t1838 = _dollar_dollar.GetInstruction()
			}
			deconstruct_result1317 := _t1838
			if deconstruct_result1317 != nil {
				unwrapped1318 := deconstruct_result1317
				p.pretty_instruction(unwrapped1318)
			} else {
				panic(ParseError{msg: "No matching rule for construct"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_loop(msg *pb.Loop) interface{} {
	flat1328 := p.tryFlat(msg, func() { p.pretty_loop(msg) })
	if flat1328 != nil {
		p.write(*flat1328)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1839 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1839 = _dollar_dollar.GetAttrs()
		}
		fields1322 := []interface{}{_dollar_dollar.GetInit(), _dollar_dollar.GetBody(), _t1839}
		unwrapped_fields1323 := fields1322
		p.write("(")
		p.write("loop")
		p.indentSexp()
		p.newline()
		field1324 := unwrapped_fields1323[0].([]*pb.Instruction)
		p.pretty_init(field1324)
		p.newline()
		field1325 := unwrapped_fields1323[1].(*pb.Script)
		p.pretty_script(field1325)
		field1326 := unwrapped_fields1323[2].([]*pb.Attribute)
		if field1326 != nil {
			p.newline()
			opt_val1327 := field1326
			p.pretty_attrs(opt_val1327)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_init(msg []*pb.Instruction) interface{} {
	flat1332 := p.tryFlat(msg, func() { p.pretty_init(msg) })
	if flat1332 != nil {
		p.write(*flat1332)
		return nil
	} else {
		fields1329 := msg
		p.write("(")
		p.write("init")
		p.indentSexp()
		if !(len(fields1329) == 0) {
			p.newline()
			for i1331, elem1330 := range fields1329 {
				if (i1331 > 0) {
					p.newline()
				}
				p.pretty_instruction(elem1330)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_instruction(msg *pb.Instruction) interface{} {
	flat1343 := p.tryFlat(msg, func() { p.pretty_instruction(msg) })
	if flat1343 != nil {
		p.write(*flat1343)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1840 *pb.Assign
		if hasProtoField(_dollar_dollar, "assign") {
			_t1840 = _dollar_dollar.GetAssign()
		}
		deconstruct_result1341 := _t1840
		if deconstruct_result1341 != nil {
			unwrapped1342 := deconstruct_result1341
			p.pretty_assign(unwrapped1342)
		} else {
			_dollar_dollar := msg
			var _t1841 *pb.Upsert
			if hasProtoField(_dollar_dollar, "upsert") {
				_t1841 = _dollar_dollar.GetUpsert()
			}
			deconstruct_result1339 := _t1841
			if deconstruct_result1339 != nil {
				unwrapped1340 := deconstruct_result1339
				p.pretty_upsert(unwrapped1340)
			} else {
				_dollar_dollar := msg
				var _t1842 *pb.Break
				if hasProtoField(_dollar_dollar, "break") {
					_t1842 = _dollar_dollar.GetBreak()
				}
				deconstruct_result1337 := _t1842
				if deconstruct_result1337 != nil {
					unwrapped1338 := deconstruct_result1337
					p.pretty_break(unwrapped1338)
				} else {
					_dollar_dollar := msg
					var _t1843 *pb.MonoidDef
					if hasProtoField(_dollar_dollar, "monoid_def") {
						_t1843 = _dollar_dollar.GetMonoidDef()
					}
					deconstruct_result1335 := _t1843
					if deconstruct_result1335 != nil {
						unwrapped1336 := deconstruct_result1335
						p.pretty_monoid_def(unwrapped1336)
					} else {
						_dollar_dollar := msg
						var _t1844 *pb.MonusDef
						if hasProtoField(_dollar_dollar, "monus_def") {
							_t1844 = _dollar_dollar.GetMonusDef()
						}
						deconstruct_result1333 := _t1844
						if deconstruct_result1333 != nil {
							unwrapped1334 := deconstruct_result1333
							p.pretty_monus_def(unwrapped1334)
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
	flat1350 := p.tryFlat(msg, func() { p.pretty_assign(msg) })
	if flat1350 != nil {
		p.write(*flat1350)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1845 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1845 = _dollar_dollar.GetAttrs()
		}
		fields1344 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetBody(), _t1845}
		unwrapped_fields1345 := fields1344
		p.write("(")
		p.write("assign")
		p.indentSexp()
		p.newline()
		field1346 := unwrapped_fields1345[0].(*pb.RelationId)
		p.pretty_relation_id(field1346)
		p.newline()
		field1347 := unwrapped_fields1345[1].(*pb.Abstraction)
		p.pretty_abstraction(field1347)
		field1348 := unwrapped_fields1345[2].([]*pb.Attribute)
		if field1348 != nil {
			p.newline()
			opt_val1349 := field1348
			p.pretty_attrs(opt_val1349)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_upsert(msg *pb.Upsert) interface{} {
	flat1357 := p.tryFlat(msg, func() { p.pretty_upsert(msg) })
	if flat1357 != nil {
		p.write(*flat1357)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1846 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1846 = _dollar_dollar.GetAttrs()
		}
		fields1351 := []interface{}{_dollar_dollar.GetName(), []interface{}{_dollar_dollar.GetBody(), _dollar_dollar.GetValueArity()}, _t1846}
		unwrapped_fields1352 := fields1351
		p.write("(")
		p.write("upsert")
		p.indentSexp()
		p.newline()
		field1353 := unwrapped_fields1352[0].(*pb.RelationId)
		p.pretty_relation_id(field1353)
		p.newline()
		field1354 := unwrapped_fields1352[1].([]interface{})
		p.pretty_abstraction_with_arity(field1354)
		field1355 := unwrapped_fields1352[2].([]*pb.Attribute)
		if field1355 != nil {
			p.newline()
			opt_val1356 := field1355
			p.pretty_attrs(opt_val1356)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_abstraction_with_arity(msg []interface{}) interface{} {
	flat1362 := p.tryFlat(msg, func() { p.pretty_abstraction_with_arity(msg) })
	if flat1362 != nil {
		p.write(*flat1362)
		return nil
	} else {
		_dollar_dollar := msg
		_t1847 := p.deconstruct_bindings_with_arity(_dollar_dollar[0].(*pb.Abstraction), _dollar_dollar[1].(int64))
		fields1358 := []interface{}{_t1847, _dollar_dollar[0].(*pb.Abstraction).GetValue()}
		unwrapped_fields1359 := fields1358
		p.write("(")
		p.indent()
		field1360 := unwrapped_fields1359[0].([]interface{})
		p.pretty_bindings(field1360)
		p.newline()
		field1361 := unwrapped_fields1359[1].(*pb.Formula)
		p.pretty_formula(field1361)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_break(msg *pb.Break) interface{} {
	flat1369 := p.tryFlat(msg, func() { p.pretty_break(msg) })
	if flat1369 != nil {
		p.write(*flat1369)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1848 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1848 = _dollar_dollar.GetAttrs()
		}
		fields1363 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetBody(), _t1848}
		unwrapped_fields1364 := fields1363
		p.write("(")
		p.write("break")
		p.indentSexp()
		p.newline()
		field1365 := unwrapped_fields1364[0].(*pb.RelationId)
		p.pretty_relation_id(field1365)
		p.newline()
		field1366 := unwrapped_fields1364[1].(*pb.Abstraction)
		p.pretty_abstraction(field1366)
		field1367 := unwrapped_fields1364[2].([]*pb.Attribute)
		if field1367 != nil {
			p.newline()
			opt_val1368 := field1367
			p.pretty_attrs(opt_val1368)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_monoid_def(msg *pb.MonoidDef) interface{} {
	flat1377 := p.tryFlat(msg, func() { p.pretty_monoid_def(msg) })
	if flat1377 != nil {
		p.write(*flat1377)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1849 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1849 = _dollar_dollar.GetAttrs()
		}
		fields1370 := []interface{}{_dollar_dollar.GetMonoid(), _dollar_dollar.GetName(), []interface{}{_dollar_dollar.GetBody(), _dollar_dollar.GetValueArity()}, _t1849}
		unwrapped_fields1371 := fields1370
		p.write("(")
		p.write("monoid")
		p.indentSexp()
		p.newline()
		field1372 := unwrapped_fields1371[0].(*pb.Monoid)
		p.pretty_monoid(field1372)
		p.newline()
		field1373 := unwrapped_fields1371[1].(*pb.RelationId)
		p.pretty_relation_id(field1373)
		p.newline()
		field1374 := unwrapped_fields1371[2].([]interface{})
		p.pretty_abstraction_with_arity(field1374)
		field1375 := unwrapped_fields1371[3].([]*pb.Attribute)
		if field1375 != nil {
			p.newline()
			opt_val1376 := field1375
			p.pretty_attrs(opt_val1376)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_monoid(msg *pb.Monoid) interface{} {
	flat1386 := p.tryFlat(msg, func() { p.pretty_monoid(msg) })
	if flat1386 != nil {
		p.write(*flat1386)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1850 *pb.OrMonoid
		if hasProtoField(_dollar_dollar, "or_monoid") {
			_t1850 = _dollar_dollar.GetOrMonoid()
		}
		deconstruct_result1384 := _t1850
		if deconstruct_result1384 != nil {
			unwrapped1385 := deconstruct_result1384
			p.pretty_or_monoid(unwrapped1385)
		} else {
			_dollar_dollar := msg
			var _t1851 *pb.MinMonoid
			if hasProtoField(_dollar_dollar, "min_monoid") {
				_t1851 = _dollar_dollar.GetMinMonoid()
			}
			deconstruct_result1382 := _t1851
			if deconstruct_result1382 != nil {
				unwrapped1383 := deconstruct_result1382
				p.pretty_min_monoid(unwrapped1383)
			} else {
				_dollar_dollar := msg
				var _t1852 *pb.MaxMonoid
				if hasProtoField(_dollar_dollar, "max_monoid") {
					_t1852 = _dollar_dollar.GetMaxMonoid()
				}
				deconstruct_result1380 := _t1852
				if deconstruct_result1380 != nil {
					unwrapped1381 := deconstruct_result1380
					p.pretty_max_monoid(unwrapped1381)
				} else {
					_dollar_dollar := msg
					var _t1853 *pb.SumMonoid
					if hasProtoField(_dollar_dollar, "sum_monoid") {
						_t1853 = _dollar_dollar.GetSumMonoid()
					}
					deconstruct_result1378 := _t1853
					if deconstruct_result1378 != nil {
						unwrapped1379 := deconstruct_result1378
						p.pretty_sum_monoid(unwrapped1379)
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
	fields1387 := msg
	_ = fields1387
	p.write("(")
	p.write("or")
	p.write(")")
	return nil
}

func (p *PrettyPrinter) pretty_min_monoid(msg *pb.MinMonoid) interface{} {
	flat1390 := p.tryFlat(msg, func() { p.pretty_min_monoid(msg) })
	if flat1390 != nil {
		p.write(*flat1390)
		return nil
	} else {
		_dollar_dollar := msg
		fields1388 := _dollar_dollar.GetType()
		unwrapped_fields1389 := fields1388
		p.write("(")
		p.write("min")
		p.indentSexp()
		p.newline()
		p.pretty_type(unwrapped_fields1389)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_max_monoid(msg *pb.MaxMonoid) interface{} {
	flat1393 := p.tryFlat(msg, func() { p.pretty_max_monoid(msg) })
	if flat1393 != nil {
		p.write(*flat1393)
		return nil
	} else {
		_dollar_dollar := msg
		fields1391 := _dollar_dollar.GetType()
		unwrapped_fields1392 := fields1391
		p.write("(")
		p.write("max")
		p.indentSexp()
		p.newline()
		p.pretty_type(unwrapped_fields1392)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_sum_monoid(msg *pb.SumMonoid) interface{} {
	flat1396 := p.tryFlat(msg, func() { p.pretty_sum_monoid(msg) })
	if flat1396 != nil {
		p.write(*flat1396)
		return nil
	} else {
		_dollar_dollar := msg
		fields1394 := _dollar_dollar.GetType()
		unwrapped_fields1395 := fields1394
		p.write("(")
		p.write("sum")
		p.indentSexp()
		p.newline()
		p.pretty_type(unwrapped_fields1395)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_monus_def(msg *pb.MonusDef) interface{} {
	flat1404 := p.tryFlat(msg, func() { p.pretty_monus_def(msg) })
	if flat1404 != nil {
		p.write(*flat1404)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1854 []*pb.Attribute
		if !(len(_dollar_dollar.GetAttrs()) == 0) {
			_t1854 = _dollar_dollar.GetAttrs()
		}
		fields1397 := []interface{}{_dollar_dollar.GetMonoid(), _dollar_dollar.GetName(), []interface{}{_dollar_dollar.GetBody(), _dollar_dollar.GetValueArity()}, _t1854}
		unwrapped_fields1398 := fields1397
		p.write("(")
		p.write("monus")
		p.indentSexp()
		p.newline()
		field1399 := unwrapped_fields1398[0].(*pb.Monoid)
		p.pretty_monoid(field1399)
		p.newline()
		field1400 := unwrapped_fields1398[1].(*pb.RelationId)
		p.pretty_relation_id(field1400)
		p.newline()
		field1401 := unwrapped_fields1398[2].([]interface{})
		p.pretty_abstraction_with_arity(field1401)
		field1402 := unwrapped_fields1398[3].([]*pb.Attribute)
		if field1402 != nil {
			p.newline()
			opt_val1403 := field1402
			p.pretty_attrs(opt_val1403)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_constraint(msg *pb.Constraint) interface{} {
	flat1411 := p.tryFlat(msg, func() { p.pretty_constraint(msg) })
	if flat1411 != nil {
		p.write(*flat1411)
		return nil
	} else {
		_dollar_dollar := msg
		fields1405 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetFunctionalDependency().GetGuard(), _dollar_dollar.GetFunctionalDependency().GetKeys(), _dollar_dollar.GetFunctionalDependency().GetValues()}
		unwrapped_fields1406 := fields1405
		p.write("(")
		p.write("functional_dependency")
		p.indentSexp()
		p.newline()
		field1407 := unwrapped_fields1406[0].(*pb.RelationId)
		p.pretty_relation_id(field1407)
		p.newline()
		field1408 := unwrapped_fields1406[1].(*pb.Abstraction)
		p.pretty_abstraction(field1408)
		p.newline()
		field1409 := unwrapped_fields1406[2].([]*pb.Var)
		p.pretty_functional_dependency_keys(field1409)
		p.newline()
		field1410 := unwrapped_fields1406[3].([]*pb.Var)
		p.pretty_functional_dependency_values(field1410)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_functional_dependency_keys(msg []*pb.Var) interface{} {
	flat1415 := p.tryFlat(msg, func() { p.pretty_functional_dependency_keys(msg) })
	if flat1415 != nil {
		p.write(*flat1415)
		return nil
	} else {
		fields1412 := msg
		p.write("(")
		p.write("keys")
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

func (p *PrettyPrinter) pretty_functional_dependency_values(msg []*pb.Var) interface{} {
	flat1419 := p.tryFlat(msg, func() { p.pretty_functional_dependency_values(msg) })
	if flat1419 != nil {
		p.write(*flat1419)
		return nil
	} else {
		fields1416 := msg
		p.write("(")
		p.write("values")
		p.indentSexp()
		if !(len(fields1416) == 0) {
			p.newline()
			for i1418, elem1417 := range fields1416 {
				if (i1418 > 0) {
					p.newline()
				}
				p.pretty_var(elem1417)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_data(msg *pb.Data) interface{} {
	flat1428 := p.tryFlat(msg, func() { p.pretty_data(msg) })
	if flat1428 != nil {
		p.write(*flat1428)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1855 *pb.EDB
		if hasProtoField(_dollar_dollar, "edb") {
			_t1855 = _dollar_dollar.GetEdb()
		}
		deconstruct_result1426 := _t1855
		if deconstruct_result1426 != nil {
			unwrapped1427 := deconstruct_result1426
			p.pretty_edb(unwrapped1427)
		} else {
			_dollar_dollar := msg
			var _t1856 *pb.BeTreeRelation
			if hasProtoField(_dollar_dollar, "betree_relation") {
				_t1856 = _dollar_dollar.GetBetreeRelation()
			}
			deconstruct_result1424 := _t1856
			if deconstruct_result1424 != nil {
				unwrapped1425 := deconstruct_result1424
				p.pretty_betree_relation(unwrapped1425)
			} else {
				_dollar_dollar := msg
				var _t1857 *pb.CSVData
				if hasProtoField(_dollar_dollar, "csv_data") {
					_t1857 = _dollar_dollar.GetCsvData()
				}
				deconstruct_result1422 := _t1857
				if deconstruct_result1422 != nil {
					unwrapped1423 := deconstruct_result1422
					p.pretty_csv_data(unwrapped1423)
				} else {
					_dollar_dollar := msg
					var _t1858 *pb.IcebergData
					if hasProtoField(_dollar_dollar, "iceberg_data") {
						_t1858 = _dollar_dollar.GetIcebergData()
					}
					deconstruct_result1420 := _t1858
					if deconstruct_result1420 != nil {
						unwrapped1421 := deconstruct_result1420
						p.pretty_iceberg_data(unwrapped1421)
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
	flat1434 := p.tryFlat(msg, func() { p.pretty_edb(msg) })
	if flat1434 != nil {
		p.write(*flat1434)
		return nil
	} else {
		_dollar_dollar := msg
		fields1429 := []interface{}{_dollar_dollar.GetTargetId(), _dollar_dollar.GetPath(), _dollar_dollar.GetTypes()}
		unwrapped_fields1430 := fields1429
		p.write("(")
		p.write("edb")
		p.indentSexp()
		p.newline()
		field1431 := unwrapped_fields1430[0].(*pb.RelationId)
		p.pretty_relation_id(field1431)
		p.newline()
		field1432 := unwrapped_fields1430[1].([]string)
		p.pretty_edb_path(field1432)
		p.newline()
		field1433 := unwrapped_fields1430[2].([]*pb.Type)
		p.pretty_edb_types(field1433)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_edb_path(msg []string) interface{} {
	flat1438 := p.tryFlat(msg, func() { p.pretty_edb_path(msg) })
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
			p.write(p.formatStringValue(elem1436))
		}
		p.dedent()
		p.write("]")
	}
	return nil
}

func (p *PrettyPrinter) pretty_edb_types(msg []*pb.Type) interface{} {
	flat1442 := p.tryFlat(msg, func() { p.pretty_edb_types(msg) })
	if flat1442 != nil {
		p.write(*flat1442)
		return nil
	} else {
		fields1439 := msg
		p.write("[")
		p.indent()
		for i1441, elem1440 := range fields1439 {
			if (i1441 > 0) {
				p.newline()
			}
			p.pretty_type(elem1440)
		}
		p.dedent()
		p.write("]")
	}
	return nil
}

func (p *PrettyPrinter) pretty_betree_relation(msg *pb.BeTreeRelation) interface{} {
	flat1447 := p.tryFlat(msg, func() { p.pretty_betree_relation(msg) })
	if flat1447 != nil {
		p.write(*flat1447)
		return nil
	} else {
		_dollar_dollar := msg
		fields1443 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetRelationInfo()}
		unwrapped_fields1444 := fields1443
		p.write("(")
		p.write("betree_relation")
		p.indentSexp()
		p.newline()
		field1445 := unwrapped_fields1444[0].(*pb.RelationId)
		p.pretty_relation_id(field1445)
		p.newline()
		field1446 := unwrapped_fields1444[1].(*pb.BeTreeInfo)
		p.pretty_betree_info(field1446)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_betree_info(msg *pb.BeTreeInfo) interface{} {
	flat1453 := p.tryFlat(msg, func() { p.pretty_betree_info(msg) })
	if flat1453 != nil {
		p.write(*flat1453)
		return nil
	} else {
		_dollar_dollar := msg
		_t1859 := p.deconstruct_betree_info_config(_dollar_dollar)
		fields1448 := []interface{}{_dollar_dollar.GetKeyTypes(), _dollar_dollar.GetValueTypes(), _t1859}
		unwrapped_fields1449 := fields1448
		p.write("(")
		p.write("betree_info")
		p.indentSexp()
		p.newline()
		field1450 := unwrapped_fields1449[0].([]*pb.Type)
		p.pretty_betree_info_key_types(field1450)
		p.newline()
		field1451 := unwrapped_fields1449[1].([]*pb.Type)
		p.pretty_betree_info_value_types(field1451)
		p.newline()
		field1452 := unwrapped_fields1449[2].([][]interface{})
		p.pretty_config_dict(field1452)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_betree_info_key_types(msg []*pb.Type) interface{} {
	flat1457 := p.tryFlat(msg, func() { p.pretty_betree_info_key_types(msg) })
	if flat1457 != nil {
		p.write(*flat1457)
		return nil
	} else {
		fields1454 := msg
		p.write("(")
		p.write("key_types")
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

func (p *PrettyPrinter) pretty_betree_info_value_types(msg []*pb.Type) interface{} {
	flat1461 := p.tryFlat(msg, func() { p.pretty_betree_info_value_types(msg) })
	if flat1461 != nil {
		p.write(*flat1461)
		return nil
	} else {
		fields1458 := msg
		p.write("(")
		p.write("value_types")
		p.indentSexp()
		if !(len(fields1458) == 0) {
			p.newline()
			for i1460, elem1459 := range fields1458 {
				if (i1460 > 0) {
					p.newline()
				}
				p.pretty_type(elem1459)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csv_data(msg *pb.CSVData) interface{} {
	flat1471 := p.tryFlat(msg, func() { p.pretty_csv_data(msg) })
	if flat1471 != nil {
		p.write(*flat1471)
		return nil
	} else {
		_dollar_dollar := msg
		_t1860 := p.deconstruct_csv_data_columns_optional(_dollar_dollar)
		_t1861 := p.deconstruct_csv_data_relations_optional(_dollar_dollar)
		fields1462 := []interface{}{_dollar_dollar.GetLocator(), _dollar_dollar.GetConfig(), _t1860, _t1861, _dollar_dollar.GetAsof()}
		unwrapped_fields1463 := fields1462
		p.write("(")
		p.write("csv_data")
		p.indentSexp()
		p.newline()
		field1464 := unwrapped_fields1463[0].(*pb.CSVLocator)
		p.pretty_csvlocator(field1464)
		p.newline()
		field1465 := unwrapped_fields1463[1].(*pb.CSVConfig)
		p.pretty_csv_config(field1465)
		field1466 := unwrapped_fields1463[2].([]*pb.GNFColumn)
		if field1466 != nil {
			p.newline()
			opt_val1467 := field1466
			p.pretty_gnf_columns(opt_val1467)
		}
		field1468 := unwrapped_fields1463[3].(*pb.TargetRelations)
		if field1468 != nil {
			p.newline()
			opt_val1469 := field1468
			p.pretty_target_relations(opt_val1469)
		}
		p.newline()
		field1470 := unwrapped_fields1463[4].(string)
		p.pretty_csv_asof(field1470)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csvlocator(msg *pb.CSVLocator) interface{} {
	flat1480 := p.tryFlat(msg, func() { p.pretty_csvlocator(msg) })
	if flat1480 != nil {
		p.write(*flat1480)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1862 []string
		if !(len(_dollar_dollar.GetPaths()) == 0) {
			_t1862 = _dollar_dollar.GetPaths()
		}
		var _t1863 *string
		if string(_dollar_dollar.GetInlineData()) != "" {
			_t1863 = ptr(string(_dollar_dollar.GetInlineData()))
		}
		var _t1864 *bool
		if _dollar_dollar.GetSkipMissingFiles() {
			_t1864 = ptr(true)
		}
		fields1472 := []interface{}{_t1862, _t1863, _t1864}
		unwrapped_fields1473 := fields1472
		p.write("(")
		p.write("csv_locator")
		p.indentSexp()
		field1474 := unwrapped_fields1473[0].([]string)
		if field1474 != nil {
			p.newline()
			opt_val1475 := field1474
			p.pretty_csv_locator_paths(opt_val1475)
		}
		field1476 := unwrapped_fields1473[1].(*string)
		if field1476 != nil {
			p.newline()
			opt_val1477 := *field1476
			p.pretty_csv_locator_inline_data(opt_val1477)
		}
		field1478 := unwrapped_fields1473[2].(*bool)
		if field1478 != nil {
			p.newline()
			opt_val1479 := *field1478
			p.pretty_csv_locator_skip_missing_files(opt_val1479)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csv_locator_paths(msg []string) interface{} {
	flat1484 := p.tryFlat(msg, func() { p.pretty_csv_locator_paths(msg) })
	if flat1484 != nil {
		p.write(*flat1484)
		return nil
	} else {
		fields1481 := msg
		p.write("(")
		p.write("paths")
		p.indentSexp()
		if !(len(fields1481) == 0) {
			p.newline()
			for i1483, elem1482 := range fields1481 {
				if (i1483 > 0) {
					p.newline()
				}
				p.write(p.formatStringValue(elem1482))
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csv_locator_inline_data(msg string) interface{} {
	flat1486 := p.tryFlat(msg, func() { p.pretty_csv_locator_inline_data(msg) })
	if flat1486 != nil {
		p.write(*flat1486)
		return nil
	} else {
		fields1485 := msg
		p.write("(")
		p.write("inline_data")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1485))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csv_locator_skip_missing_files(msg bool) interface{} {
	flat1488 := p.tryFlat(msg, func() { p.pretty_csv_locator_skip_missing_files(msg) })
	if flat1488 != nil {
		p.write(*flat1488)
		return nil
	} else {
		fields1487 := msg
		p.write("(")
		p.write("skip_missing_files")
		p.indentSexp()
		p.newline()
		p.pretty_boolean_value(fields1487)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csv_config(msg *pb.CSVConfig) interface{} {
	flat1494 := p.tryFlat(msg, func() { p.pretty_csv_config(msg) })
	if flat1494 != nil {
		p.write(*flat1494)
		return nil
	} else {
		_dollar_dollar := msg
		_t1865 := p.deconstruct_csv_config(_dollar_dollar)
		_t1866 := p.deconstruct_csv_storage_integration_optional(_dollar_dollar)
		fields1489 := []interface{}{_t1865, _t1866}
		unwrapped_fields1490 := fields1489
		p.write("(")
		p.write("csv_config")
		p.indentSexp()
		p.newline()
		field1491 := unwrapped_fields1490[0].([][]interface{})
		p.pretty_config_dict(field1491)
		field1492 := unwrapped_fields1490[1].([][]interface{})
		if field1492 != nil {
			p.newline()
			opt_val1493 := field1492
			p.pretty__storage_integration(opt_val1493)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty__storage_integration(msg [][]interface{}) interface{} {
	flat1496 := p.tryFlat(msg, func() { p.pretty__storage_integration(msg) })
	if flat1496 != nil {
		p.write(*flat1496)
		return nil
	} else {
		fields1495 := msg
		p.write("(")
		p.write("storage_integration")
		p.indentSexp()
		p.newline()
		p.pretty_config_dict(fields1495)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_gnf_columns(msg []*pb.GNFColumn) interface{} {
	flat1500 := p.tryFlat(msg, func() { p.pretty_gnf_columns(msg) })
	if flat1500 != nil {
		p.write(*flat1500)
		return nil
	} else {
		fields1497 := msg
		p.write("(")
		p.write("columns")
		p.indentSexp()
		if !(len(fields1497) == 0) {
			p.newline()
			for i1499, elem1498 := range fields1497 {
				if (i1499 > 0) {
					p.newline()
				}
				p.pretty_gnf_column(elem1498)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_gnf_column(msg *pb.GNFColumn) interface{} {
	flat1509 := p.tryFlat(msg, func() { p.pretty_gnf_column(msg) })
	if flat1509 != nil {
		p.write(*flat1509)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1867 *pb.RelationId
		if hasProtoField(_dollar_dollar, "target_id") {
			_t1867 = _dollar_dollar.GetTargetId()
		}
		fields1501 := []interface{}{_dollar_dollar.GetColumnPath(), _t1867, _dollar_dollar.GetTypes()}
		unwrapped_fields1502 := fields1501
		p.write("(")
		p.write("column")
		p.indentSexp()
		p.newline()
		field1503 := unwrapped_fields1502[0].([]string)
		p.pretty_gnf_column_path(field1503)
		field1504 := unwrapped_fields1502[1].(*pb.RelationId)
		if field1504 != nil {
			p.newline()
			opt_val1505 := field1504
			p.pretty_relation_id(opt_val1505)
		}
		p.newline()
		p.write("[")
		field1506 := unwrapped_fields1502[2].([]*pb.Type)
		for i1508, elem1507 := range field1506 {
			if (i1508 > 0) {
				p.newline()
			}
			p.pretty_type(elem1507)
		}
		p.write("]")
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_gnf_column_path(msg []string) interface{} {
	flat1516 := p.tryFlat(msg, func() { p.pretty_gnf_column_path(msg) })
	if flat1516 != nil {
		p.write(*flat1516)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1868 *string
		if int64(len(_dollar_dollar)) == 1 {
			_t1868 = ptr(_dollar_dollar[0])
		}
		deconstruct_result1514 := _t1868
		if deconstruct_result1514 != nil {
			unwrapped1515 := *deconstruct_result1514
			p.write(p.formatStringValue(unwrapped1515))
		} else {
			_dollar_dollar := msg
			var _t1869 []string
			if int64(len(_dollar_dollar)) != 1 {
				_t1869 = _dollar_dollar
			}
			deconstruct_result1510 := _t1869
			if deconstruct_result1510 != nil {
				unwrapped1511 := deconstruct_result1510
				p.write("[")
				p.indent()
				for i1513, elem1512 := range unwrapped1511 {
					if (i1513 > 0) {
						p.newline()
					}
					p.write(p.formatStringValue(elem1512))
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
	flat1523 := p.tryFlat(msg, func() { p.pretty_target_relations(msg) })
	if flat1523 != nil {
		p.write(*flat1523)
		return nil
	} else {
		_dollar_dollar := msg
		_t1870 := p.deconstruct_relation_keys(_dollar_dollar)
		_t1871 := p.deconstruct_load_errors_optional(_dollar_dollar)
		fields1517 := []interface{}{_t1870, _dollar_dollar, _t1871}
		unwrapped_fields1518 := fields1517
		p.write("(")
		p.write("relations")
		p.indentSexp()
		p.newline()
		field1519 := unwrapped_fields1518[0].([]interface{})
		p.pretty_relation_keys(field1519)
		p.newline()
		field1520 := unwrapped_fields1518[1].(*pb.TargetRelations)
		p.pretty_relation_body(field1520)
		field1521 := unwrapped_fields1518[2].(*pb.RelationId)
		if field1521 != nil {
			p.newline()
			opt_val1522 := field1521
			p.pretty_load_errors(opt_val1522)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_relation_keys(msg []interface{}) interface{} {
	flat1530 := p.tryFlat(msg, func() { p.pretty_relation_keys(msg) })
	if flat1530 != nil {
		p.write(*flat1530)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1872 []*pb.NamedColumn
		if !(_dollar_dollar[1].(bool)) {
			_t1872 = _dollar_dollar[0].([]*pb.NamedColumn)
		}
		deconstruct_result1526 := _t1872
		if deconstruct_result1526 != nil {
			unwrapped1527 := deconstruct_result1526
			p.write("(")
			p.write("keys")
			p.indentSexp()
			if !(len(unwrapped1527) == 0) {
				p.newline()
				for i1529, elem1528 := range unwrapped1527 {
					if (i1529 > 0) {
						p.newline()
					}
					p.pretty_named_column(elem1528)
				}
			}
			p.dedent()
			p.write(")")
		} else {
			_dollar_dollar := msg
			var _t1873 []interface{}
			if _dollar_dollar[1].(bool) {
				_t1873 = []interface{}{}
			}
			deconstruct_result1524 := _t1873
			if deconstruct_result1524 != nil {
				unwrapped1525 := deconstruct_result1524
				_ = unwrapped1525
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
	flat1535 := p.tryFlat(msg, func() { p.pretty_named_column(msg) })
	if flat1535 != nil {
		p.write(*flat1535)
		return nil
	} else {
		_dollar_dollar := msg
		fields1531 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetType()}
		unwrapped_fields1532 := fields1531
		p.write("(")
		p.write("column")
		p.indentSexp()
		p.newline()
		field1533 := unwrapped_fields1532[0].(string)
		p.write(p.formatStringValue(field1533))
		p.newline()
		field1534 := unwrapped_fields1532[1].(*pb.Type)
		p.pretty_type(field1534)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_relation_body(msg *pb.TargetRelations) interface{} {
	flat1542 := p.tryFlat(msg, func() { p.pretty_relation_body(msg) })
	if flat1542 != nil {
		p.write(*flat1542)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1874 []*pb.TargetRelation
		if hasProtoField(_dollar_dollar, "plain") {
			_t1874 = _dollar_dollar.GetPlain().GetTargets()
		}
		deconstruct_result1540 := _t1874
		if deconstruct_result1540 != nil {
			unwrapped1541 := deconstruct_result1540
			p.pretty_non_cdc_relations(unwrapped1541)
		} else {
			_dollar_dollar := msg
			var _t1875 []interface{}
			if hasProtoField(_dollar_dollar, "cdc") {
				_t1875 = []interface{}{_dollar_dollar.GetCdc().GetInserts(), _dollar_dollar.GetCdc().GetDeletes()}
			}
			deconstruct_result1536 := _t1875
			if deconstruct_result1536 != nil {
				unwrapped1537 := deconstruct_result1536
				field1538 := unwrapped1537[0].([]*pb.TargetRelation)
				p.pretty_cdc_inserts(field1538)
				p.write(" ")
				field1539 := unwrapped1537[1].([]*pb.TargetRelation)
				p.pretty_cdc_deletes(field1539)
			} else {
				panic(ParseError{msg: "No matching rule for relation_body"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_non_cdc_relations(msg []*pb.TargetRelation) interface{} {
	flat1546 := p.tryFlat(msg, func() { p.pretty_non_cdc_relations(msg) })
	if flat1546 != nil {
		p.write(*flat1546)
		return nil
	} else {
		fields1543 := msg
		for i1545, elem1544 := range fields1543 {
			if (i1545 > 0) {
				p.newline()
			}
			p.pretty_target_relation(elem1544)
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_target_relation(msg *pb.TargetRelation) interface{} {
	flat1553 := p.tryFlat(msg, func() { p.pretty_target_relation(msg) })
	if flat1553 != nil {
		p.write(*flat1553)
		return nil
	} else {
		_dollar_dollar := msg
		fields1547 := []interface{}{_dollar_dollar.GetTargetId(), _dollar_dollar.GetValues()}
		unwrapped_fields1548 := fields1547
		p.write("(")
		p.write("relation")
		p.indentSexp()
		p.newline()
		field1549 := unwrapped_fields1548[0].(*pb.RelationId)
		p.pretty_relation_id(field1549)
		field1550 := unwrapped_fields1548[1].([]*pb.NamedColumn)
		if !(len(field1550) == 0) {
			p.newline()
			for i1552, elem1551 := range field1550 {
				if (i1552 > 0) {
					p.newline()
				}
				p.pretty_named_column(elem1551)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_cdc_inserts(msg []*pb.TargetRelation) interface{} {
	flat1557 := p.tryFlat(msg, func() { p.pretty_cdc_inserts(msg) })
	if flat1557 != nil {
		p.write(*flat1557)
		return nil
	} else {
		fields1554 := msg
		p.write("(")
		p.write("inserts")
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

func (p *PrettyPrinter) pretty_cdc_deletes(msg []*pb.TargetRelation) interface{} {
	flat1561 := p.tryFlat(msg, func() { p.pretty_cdc_deletes(msg) })
	if flat1561 != nil {
		p.write(*flat1561)
		return nil
	} else {
		fields1558 := msg
		p.write("(")
		p.write("deletes")
		p.indentSexp()
		if !(len(fields1558) == 0) {
			p.newline()
			for i1560, elem1559 := range fields1558 {
				if (i1560 > 0) {
					p.newline()
				}
				p.pretty_target_relation(elem1559)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_load_errors(msg *pb.RelationId) interface{} {
	flat1563 := p.tryFlat(msg, func() { p.pretty_load_errors(msg) })
	if flat1563 != nil {
		p.write(*flat1563)
		return nil
	} else {
		fields1562 := msg
		p.write("(")
		p.write("load_errors")
		p.indentSexp()
		p.newline()
		p.pretty_relation_id(fields1562)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_csv_asof(msg string) interface{} {
	flat1565 := p.tryFlat(msg, func() { p.pretty_csv_asof(msg) })
	if flat1565 != nil {
		p.write(*flat1565)
		return nil
	} else {
		fields1564 := msg
		p.write("(")
		p.write("asof")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1564))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_data(msg *pb.IcebergData) interface{} {
	flat1579 := p.tryFlat(msg, func() { p.pretty_iceberg_data(msg) })
	if flat1579 != nil {
		p.write(*flat1579)
		return nil
	} else {
		_dollar_dollar := msg
		_t1876 := p.deconstruct_iceberg_data_columns_optional(_dollar_dollar)
		_t1877 := p.deconstruct_iceberg_data_relations_optional(_dollar_dollar)
		_t1878 := p.deconstruct_iceberg_data_from_snapshot_optional(_dollar_dollar)
		_t1879 := p.deconstruct_iceberg_data_to_snapshot_optional(_dollar_dollar)
		fields1566 := []interface{}{_dollar_dollar.GetLocator(), _dollar_dollar.GetConfig(), _t1876, _t1877, _t1878, _t1879, _dollar_dollar.GetReturnsDelta()}
		unwrapped_fields1567 := fields1566
		p.write("(")
		p.write("iceberg_data")
		p.indentSexp()
		p.newline()
		field1568 := unwrapped_fields1567[0].(*pb.IcebergLocator)
		p.pretty_iceberg_locator(field1568)
		p.newline()
		field1569 := unwrapped_fields1567[1].(*pb.IcebergCatalogConfig)
		p.pretty_iceberg_catalog_config(field1569)
		field1570 := unwrapped_fields1567[2].([]*pb.GNFColumn)
		if field1570 != nil {
			p.newline()
			opt_val1571 := field1570
			p.pretty_gnf_columns(opt_val1571)
		}
		field1572 := unwrapped_fields1567[3].(*pb.TargetRelations)
		if field1572 != nil {
			p.newline()
			opt_val1573 := field1572
			p.pretty_target_relations(opt_val1573)
		}
		field1574 := unwrapped_fields1567[4].(*string)
		if field1574 != nil {
			p.newline()
			opt_val1575 := *field1574
			p.pretty_iceberg_from_snapshot(opt_val1575)
		}
		field1576 := unwrapped_fields1567[5].(*string)
		if field1576 != nil {
			p.newline()
			opt_val1577 := *field1576
			p.pretty_iceberg_to_snapshot(opt_val1577)
		}
		p.newline()
		field1578 := unwrapped_fields1567[6].(bool)
		p.pretty_boolean_value(field1578)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_locator(msg *pb.IcebergLocator) interface{} {
	flat1585 := p.tryFlat(msg, func() { p.pretty_iceberg_locator(msg) })
	if flat1585 != nil {
		p.write(*flat1585)
		return nil
	} else {
		_dollar_dollar := msg
		fields1580 := []interface{}{_dollar_dollar.GetTableName(), _dollar_dollar.GetNamespace(), _dollar_dollar.GetWarehouse()}
		unwrapped_fields1581 := fields1580
		p.write("(")
		p.write("iceberg_locator")
		p.indentSexp()
		p.newline()
		field1582 := unwrapped_fields1581[0].(string)
		p.pretty_iceberg_locator_table_name(field1582)
		p.newline()
		field1583 := unwrapped_fields1581[1].([]string)
		p.pretty_iceberg_locator_namespace(field1583)
		p.newline()
		field1584 := unwrapped_fields1581[2].(string)
		p.pretty_iceberg_locator_warehouse(field1584)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_locator_table_name(msg string) interface{} {
	flat1587 := p.tryFlat(msg, func() { p.pretty_iceberg_locator_table_name(msg) })
	if flat1587 != nil {
		p.write(*flat1587)
		return nil
	} else {
		fields1586 := msg
		p.write("(")
		p.write("table_name")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1586))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_locator_namespace(msg []string) interface{} {
	flat1591 := p.tryFlat(msg, func() { p.pretty_iceberg_locator_namespace(msg) })
	if flat1591 != nil {
		p.write(*flat1591)
		return nil
	} else {
		fields1588 := msg
		p.write("(")
		p.write("namespace")
		p.indentSexp()
		if !(len(fields1588) == 0) {
			p.newline()
			for i1590, elem1589 := range fields1588 {
				if (i1590 > 0) {
					p.newline()
				}
				p.write(p.formatStringValue(elem1589))
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_locator_warehouse(msg string) interface{} {
	flat1593 := p.tryFlat(msg, func() { p.pretty_iceberg_locator_warehouse(msg) })
	if flat1593 != nil {
		p.write(*flat1593)
		return nil
	} else {
		fields1592 := msg
		p.write("(")
		p.write("warehouse")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1592))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_catalog_config(msg *pb.IcebergCatalogConfig) interface{} {
	flat1601 := p.tryFlat(msg, func() { p.pretty_iceberg_catalog_config(msg) })
	if flat1601 != nil {
		p.write(*flat1601)
		return nil
	} else {
		_dollar_dollar := msg
		_t1880 := p.deconstruct_iceberg_catalog_config_scope_optional(_dollar_dollar)
		fields1594 := []interface{}{_dollar_dollar.GetCatalogUri(), _t1880, dictToPairs(_dollar_dollar.GetProperties()), dictToPairs(_dollar_dollar.GetAuthProperties())}
		unwrapped_fields1595 := fields1594
		p.write("(")
		p.write("iceberg_catalog_config")
		p.indentSexp()
		p.newline()
		field1596 := unwrapped_fields1595[0].(string)
		p.pretty_iceberg_catalog_uri(field1596)
		field1597 := unwrapped_fields1595[1].(*string)
		if field1597 != nil {
			p.newline()
			opt_val1598 := *field1597
			p.pretty_iceberg_catalog_config_scope(opt_val1598)
		}
		p.newline()
		field1599 := unwrapped_fields1595[2].([][]interface{})
		p.pretty_iceberg_properties(field1599)
		p.newline()
		field1600 := unwrapped_fields1595[3].([][]interface{})
		p.pretty_iceberg_auth_properties(field1600)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_catalog_uri(msg string) interface{} {
	flat1603 := p.tryFlat(msg, func() { p.pretty_iceberg_catalog_uri(msg) })
	if flat1603 != nil {
		p.write(*flat1603)
		return nil
	} else {
		fields1602 := msg
		p.write("(")
		p.write("catalog_uri")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1602))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_catalog_config_scope(msg string) interface{} {
	flat1605 := p.tryFlat(msg, func() { p.pretty_iceberg_catalog_config_scope(msg) })
	if flat1605 != nil {
		p.write(*flat1605)
		return nil
	} else {
		fields1604 := msg
		p.write("(")
		p.write("scope")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1604))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_properties(msg [][]interface{}) interface{} {
	flat1609 := p.tryFlat(msg, func() { p.pretty_iceberg_properties(msg) })
	if flat1609 != nil {
		p.write(*flat1609)
		return nil
	} else {
		fields1606 := msg
		p.write("(")
		p.write("properties")
		p.indentSexp()
		if !(len(fields1606) == 0) {
			p.newline()
			for i1608, elem1607 := range fields1606 {
				if (i1608 > 0) {
					p.newline()
				}
				p.pretty_iceberg_property_entry(elem1607)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_property_entry(msg []interface{}) interface{} {
	flat1614 := p.tryFlat(msg, func() { p.pretty_iceberg_property_entry(msg) })
	if flat1614 != nil {
		p.write(*flat1614)
		return nil
	} else {
		_dollar_dollar := msg
		fields1610 := []interface{}{_dollar_dollar[0].(string), _dollar_dollar[1].(string)}
		unwrapped_fields1611 := fields1610
		p.write("(")
		p.write("prop")
		p.indentSexp()
		p.newline()
		field1612 := unwrapped_fields1611[0].(string)
		p.write(p.formatStringValue(field1612))
		p.newline()
		field1613 := unwrapped_fields1611[1].(string)
		p.write(p.formatStringValue(field1613))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_auth_properties(msg [][]interface{}) interface{} {
	flat1618 := p.tryFlat(msg, func() { p.pretty_iceberg_auth_properties(msg) })
	if flat1618 != nil {
		p.write(*flat1618)
		return nil
	} else {
		fields1615 := msg
		p.write("(")
		p.write("auth_properties")
		p.indentSexp()
		if !(len(fields1615) == 0) {
			p.newline()
			for i1617, elem1616 := range fields1615 {
				if (i1617 > 0) {
					p.newline()
				}
				p.pretty_iceberg_masked_property_entry(elem1616)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_masked_property_entry(msg []interface{}) interface{} {
	flat1623 := p.tryFlat(msg, func() { p.pretty_iceberg_masked_property_entry(msg) })
	if flat1623 != nil {
		p.write(*flat1623)
		return nil
	} else {
		_dollar_dollar := msg
		_t1881 := p.mask_secret_value(_dollar_dollar)
		fields1619 := []interface{}{_dollar_dollar[0].(string), _t1881}
		unwrapped_fields1620 := fields1619
		p.write("(")
		p.write("prop")
		p.indentSexp()
		p.newline()
		field1621 := unwrapped_fields1620[0].(string)
		p.write(p.formatStringValue(field1621))
		p.newline()
		field1622 := unwrapped_fields1620[1].(string)
		p.write(p.formatStringValue(field1622))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_from_snapshot(msg string) interface{} {
	flat1625 := p.tryFlat(msg, func() { p.pretty_iceberg_from_snapshot(msg) })
	if flat1625 != nil {
		p.write(*flat1625)
		return nil
	} else {
		fields1624 := msg
		p.write("(")
		p.write("from_snapshot")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1624))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_to_snapshot(msg string) interface{} {
	flat1627 := p.tryFlat(msg, func() { p.pretty_iceberg_to_snapshot(msg) })
	if flat1627 != nil {
		p.write(*flat1627)
		return nil
	} else {
		fields1626 := msg
		p.write("(")
		p.write("to_snapshot")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1626))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_undefine(msg *pb.Undefine) interface{} {
	flat1630 := p.tryFlat(msg, func() { p.pretty_undefine(msg) })
	if flat1630 != nil {
		p.write(*flat1630)
		return nil
	} else {
		_dollar_dollar := msg
		fields1628 := _dollar_dollar.GetFragmentId()
		unwrapped_fields1629 := fields1628
		p.write("(")
		p.write("undefine")
		p.indentSexp()
		p.newline()
		p.pretty_fragment_id(unwrapped_fields1629)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_context(msg *pb.Context) interface{} {
	flat1635 := p.tryFlat(msg, func() { p.pretty_context(msg) })
	if flat1635 != nil {
		p.write(*flat1635)
		return nil
	} else {
		_dollar_dollar := msg
		fields1631 := _dollar_dollar.GetRelations()
		unwrapped_fields1632 := fields1631
		p.write("(")
		p.write("context")
		p.indentSexp()
		if !(len(unwrapped_fields1632) == 0) {
			p.newline()
			for i1634, elem1633 := range unwrapped_fields1632 {
				if (i1634 > 0) {
					p.newline()
				}
				p.pretty_relation_id(elem1633)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_snapshot(msg *pb.Snapshot) interface{} {
	flat1642 := p.tryFlat(msg, func() { p.pretty_snapshot(msg) })
	if flat1642 != nil {
		p.write(*flat1642)
		return nil
	} else {
		_dollar_dollar := msg
		fields1636 := []interface{}{_dollar_dollar.GetPrefix(), _dollar_dollar.GetMappings()}
		unwrapped_fields1637 := fields1636
		p.write("(")
		p.write("snapshot")
		p.indentSexp()
		p.newline()
		field1638 := unwrapped_fields1637[0].([]string)
		p.pretty_edb_path(field1638)
		field1639 := unwrapped_fields1637[1].([]*pb.SnapshotMapping)
		if !(len(field1639) == 0) {
			p.newline()
			for i1641, elem1640 := range field1639 {
				if (i1641 > 0) {
					p.newline()
				}
				p.pretty_snapshot_mapping(elem1640)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_snapshot_mapping(msg *pb.SnapshotMapping) interface{} {
	flat1647 := p.tryFlat(msg, func() { p.pretty_snapshot_mapping(msg) })
	if flat1647 != nil {
		p.write(*flat1647)
		return nil
	} else {
		_dollar_dollar := msg
		fields1643 := []interface{}{_dollar_dollar.GetDestinationPath(), _dollar_dollar.GetSourceRelation()}
		unwrapped_fields1644 := fields1643
		field1645 := unwrapped_fields1644[0].([]string)
		p.pretty_edb_path(field1645)
		p.write(" ")
		field1646 := unwrapped_fields1644[1].(*pb.RelationId)
		p.pretty_relation_id(field1646)
	}
	return nil
}

func (p *PrettyPrinter) pretty_epoch_reads(msg []*pb.Read) interface{} {
	flat1651 := p.tryFlat(msg, func() { p.pretty_epoch_reads(msg) })
	if flat1651 != nil {
		p.write(*flat1651)
		return nil
	} else {
		fields1648 := msg
		p.write("(")
		p.write("reads")
		p.indentSexp()
		if !(len(fields1648) == 0) {
			p.newline()
			for i1650, elem1649 := range fields1648 {
				if (i1650 > 0) {
					p.newline()
				}
				p.pretty_read(elem1649)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_read(msg *pb.Read) interface{} {
	flat1662 := p.tryFlat(msg, func() { p.pretty_read(msg) })
	if flat1662 != nil {
		p.write(*flat1662)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1882 *pb.Demand
		if hasProtoField(_dollar_dollar, "demand") {
			_t1882 = _dollar_dollar.GetDemand()
		}
		deconstruct_result1660 := _t1882
		if deconstruct_result1660 != nil {
			unwrapped1661 := deconstruct_result1660
			p.pretty_demand(unwrapped1661)
		} else {
			_dollar_dollar := msg
			var _t1883 *pb.Output
			if hasProtoField(_dollar_dollar, "output") {
				_t1883 = _dollar_dollar.GetOutput()
			}
			deconstruct_result1658 := _t1883
			if deconstruct_result1658 != nil {
				unwrapped1659 := deconstruct_result1658
				p.pretty_output(unwrapped1659)
			} else {
				_dollar_dollar := msg
				var _t1884 *pb.WhatIf
				if hasProtoField(_dollar_dollar, "what_if") {
					_t1884 = _dollar_dollar.GetWhatIf()
				}
				deconstruct_result1656 := _t1884
				if deconstruct_result1656 != nil {
					unwrapped1657 := deconstruct_result1656
					p.pretty_what_if(unwrapped1657)
				} else {
					_dollar_dollar := msg
					var _t1885 *pb.Abort
					if hasProtoField(_dollar_dollar, "abort") {
						_t1885 = _dollar_dollar.GetAbort()
					}
					deconstruct_result1654 := _t1885
					if deconstruct_result1654 != nil {
						unwrapped1655 := deconstruct_result1654
						p.pretty_abort(unwrapped1655)
					} else {
						_dollar_dollar := msg
						var _t1886 *pb.Export
						if hasProtoField(_dollar_dollar, "export") {
							_t1886 = _dollar_dollar.GetExport()
						}
						deconstruct_result1652 := _t1886
						if deconstruct_result1652 != nil {
							unwrapped1653 := deconstruct_result1652
							p.pretty_export(unwrapped1653)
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
	flat1665 := p.tryFlat(msg, func() { p.pretty_demand(msg) })
	if flat1665 != nil {
		p.write(*flat1665)
		return nil
	} else {
		_dollar_dollar := msg
		fields1663 := _dollar_dollar.GetRelationId()
		unwrapped_fields1664 := fields1663
		p.write("(")
		p.write("demand")
		p.indentSexp()
		p.newline()
		p.pretty_relation_id(unwrapped_fields1664)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_output(msg *pb.Output) interface{} {
	flat1670 := p.tryFlat(msg, func() { p.pretty_output(msg) })
	if flat1670 != nil {
		p.write(*flat1670)
		return nil
	} else {
		_dollar_dollar := msg
		fields1666 := []interface{}{_dollar_dollar.GetName(), _dollar_dollar.GetRelationId()}
		unwrapped_fields1667 := fields1666
		p.write("(")
		p.write("output")
		p.indentSexp()
		p.newline()
		field1668 := unwrapped_fields1667[0].(string)
		p.pretty_name(field1668)
		p.newline()
		field1669 := unwrapped_fields1667[1].(*pb.RelationId)
		p.pretty_relation_id(field1669)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_what_if(msg *pb.WhatIf) interface{} {
	flat1675 := p.tryFlat(msg, func() { p.pretty_what_if(msg) })
	if flat1675 != nil {
		p.write(*flat1675)
		return nil
	} else {
		_dollar_dollar := msg
		fields1671 := []interface{}{_dollar_dollar.GetBranch(), _dollar_dollar.GetEpoch()}
		unwrapped_fields1672 := fields1671
		p.write("(")
		p.write("what_if")
		p.indentSexp()
		p.newline()
		field1673 := unwrapped_fields1672[0].(string)
		p.pretty_name(field1673)
		p.newline()
		field1674 := unwrapped_fields1672[1].(*pb.Epoch)
		p.pretty_epoch(field1674)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_abort(msg *pb.Abort) interface{} {
	flat1681 := p.tryFlat(msg, func() { p.pretty_abort(msg) })
	if flat1681 != nil {
		p.write(*flat1681)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1887 *string
		if _dollar_dollar.GetName() != "abort" {
			_t1887 = ptr(_dollar_dollar.GetName())
		}
		fields1676 := []interface{}{_t1887, _dollar_dollar.GetRelationId()}
		unwrapped_fields1677 := fields1676
		p.write("(")
		p.write("abort")
		p.indentSexp()
		field1678 := unwrapped_fields1677[0].(*string)
		if field1678 != nil {
			p.newline()
			opt_val1679 := *field1678
			p.pretty_name(opt_val1679)
		}
		p.newline()
		field1680 := unwrapped_fields1677[1].(*pb.RelationId)
		p.pretty_relation_id(field1680)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_export(msg *pb.Export) interface{} {
	flat1686 := p.tryFlat(msg, func() { p.pretty_export(msg) })
	if flat1686 != nil {
		p.write(*flat1686)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1888 *pb.ExportCSVConfig
		if hasProtoField(_dollar_dollar, "csv_config") {
			_t1888 = _dollar_dollar.GetCsvConfig()
		}
		deconstruct_result1684 := _t1888
		if deconstruct_result1684 != nil {
			unwrapped1685 := deconstruct_result1684
			p.write("(")
			p.write("export")
			p.indentSexp()
			p.newline()
			p.pretty_export_csv_config(unwrapped1685)
			p.dedent()
			p.write(")")
		} else {
			_dollar_dollar := msg
			var _t1889 *pb.ExportIcebergConfig
			if hasProtoField(_dollar_dollar, "iceberg_config") {
				_t1889 = _dollar_dollar.GetIcebergConfig()
			}
			deconstruct_result1682 := _t1889
			if deconstruct_result1682 != nil {
				unwrapped1683 := deconstruct_result1682
				p.write("(")
				p.write("export_iceberg")
				p.indentSexp()
				p.newline()
				p.pretty_export_iceberg_config(unwrapped1683)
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
	flat1699 := p.tryFlat(msg, func() { p.pretty_export_csv_config(msg) })
	if flat1699 != nil {
		p.write(*flat1699)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1890 []interface{}
		if int64(len(_dollar_dollar.GetDataColumns())) == 0 {
			_t1891 := p.deconstruct_export_csv_output_location(_dollar_dollar)
			var _t1892 *bool
			if _dollar_dollar.GetExactPath() {
				_t1892 = ptr(true)
			}
			_t1890 = []interface{}{_t1891, _t1892, _dollar_dollar.GetCsvSource(), _dollar_dollar.GetCsvConfig()}
		}
		deconstruct_result1692 := _t1890
		if deconstruct_result1692 != nil {
			unwrapped1693 := deconstruct_result1692
			p.write("(")
			p.write("export_csv_config_v2")
			p.indentSexp()
			p.newline()
			field1694 := unwrapped1693[0].([]interface{})
			p.pretty_export_csv_output_location(field1694)
			field1695 := unwrapped1693[1].(*bool)
			if field1695 != nil {
				p.newline()
				opt_val1696 := *field1695
				p.pretty_export_csv_exact_path(opt_val1696)
			}
			p.newline()
			field1697 := unwrapped1693[2].(*pb.ExportCSVSource)
			p.pretty_export_csv_source(field1697)
			p.newline()
			field1698 := unwrapped1693[3].(*pb.CSVConfig)
			p.pretty_csv_config(field1698)
			p.dedent()
			p.write(")")
		} else {
			_dollar_dollar := msg
			var _t1893 []interface{}
			if int64(len(_dollar_dollar.GetDataColumns())) != 0 {
				_t1894 := p.deconstruct_export_csv_config(_dollar_dollar)
				_t1893 = []interface{}{_dollar_dollar.GetPath(), _dollar_dollar.GetDataColumns(), _t1894}
			}
			deconstruct_result1687 := _t1893
			if deconstruct_result1687 != nil {
				unwrapped1688 := deconstruct_result1687
				p.write("(")
				p.write("export_csv_config")
				p.indentSexp()
				p.newline()
				field1689 := unwrapped1688[0].(string)
				p.pretty_export_csv_path(field1689)
				p.newline()
				field1690 := unwrapped1688[1].([]*pb.ExportCSVColumn)
				p.pretty_export_csv_columns_list(field1690)
				p.newline()
				field1691 := unwrapped1688[2].([][]interface{})
				p.pretty_config_dict(field1691)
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
	flat1704 := p.tryFlat(msg, func() { p.pretty_export_csv_output_location(msg) })
	if flat1704 != nil {
		p.write(*flat1704)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1895 *string
		if _dollar_dollar[0].(string) != "" {
			_t1895 = ptr(_dollar_dollar[0].(string))
		}
		deconstruct_result1702 := _t1895
		if deconstruct_result1702 != nil {
			unwrapped1703 := *deconstruct_result1702
			p.write("(")
			p.write("path")
			p.indentSexp()
			p.newline()
			p.write(p.formatStringValue(unwrapped1703))
			p.dedent()
			p.write(")")
		} else {
			_dollar_dollar := msg
			var _t1896 *string
			if _dollar_dollar[1].(string) != "" {
				_t1896 = ptr(_dollar_dollar[1].(string))
			}
			deconstruct_result1700 := _t1896
			if deconstruct_result1700 != nil {
				unwrapped1701 := *deconstruct_result1700
				p.write("(")
				p.write("transaction_output_name")
				p.indentSexp()
				p.newline()
				p.pretty_name(unwrapped1701)
				p.dedent()
				p.write(")")
			} else {
				panic(ParseError{msg: "No matching rule for export_csv_output_location"})
			}
		}
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_csv_exact_path(msg bool) interface{} {
	flat1706 := p.tryFlat(msg, func() { p.pretty_export_csv_exact_path(msg) })
	if flat1706 != nil {
		p.write(*flat1706)
		return nil
	} else {
		fields1705 := msg
		p.write("(")
		p.write("exact_path")
		p.indentSexp()
		p.newline()
		p.pretty_boolean_value(fields1705)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_csv_source(msg *pb.ExportCSVSource) interface{} {
	flat1713 := p.tryFlat(msg, func() { p.pretty_export_csv_source(msg) })
	if flat1713 != nil {
		p.write(*flat1713)
		return nil
	} else {
		_dollar_dollar := msg
		var _t1897 []*pb.ExportCSVColumn
		if hasProtoField(_dollar_dollar, "gnf_columns") {
			_t1897 = _dollar_dollar.GetGnfColumns().GetColumns()
		}
		deconstruct_result1709 := _t1897
		if deconstruct_result1709 != nil {
			unwrapped1710 := deconstruct_result1709
			p.write("(")
			p.write("gnf_columns")
			p.indentSexp()
			if !(len(unwrapped1710) == 0) {
				p.newline()
				for i1712, elem1711 := range unwrapped1710 {
					if (i1712 > 0) {
						p.newline()
					}
					p.pretty_export_csv_column(elem1711)
				}
			}
			p.dedent()
			p.write(")")
		} else {
			_dollar_dollar := msg
			var _t1898 *pb.RelationId
			if hasProtoField(_dollar_dollar, "table_def") {
				_t1898 = _dollar_dollar.GetTableDef()
			}
			deconstruct_result1707 := _t1898
			if deconstruct_result1707 != nil {
				unwrapped1708 := deconstruct_result1707
				p.write("(")
				p.write("table_def")
				p.indentSexp()
				p.newline()
				p.pretty_relation_id(unwrapped1708)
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
	flat1718 := p.tryFlat(msg, func() { p.pretty_export_csv_column(msg) })
	if flat1718 != nil {
		p.write(*flat1718)
		return nil
	} else {
		_dollar_dollar := msg
		fields1714 := []interface{}{_dollar_dollar.GetColumnName(), _dollar_dollar.GetColumnData()}
		unwrapped_fields1715 := fields1714
		p.write("(")
		p.write("column")
		p.indentSexp()
		p.newline()
		field1716 := unwrapped_fields1715[0].(string)
		p.write(p.formatStringValue(field1716))
		p.newline()
		field1717 := unwrapped_fields1715[1].(*pb.RelationId)
		p.pretty_relation_id(field1717)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_csv_path(msg string) interface{} {
	flat1720 := p.tryFlat(msg, func() { p.pretty_export_csv_path(msg) })
	if flat1720 != nil {
		p.write(*flat1720)
		return nil
	} else {
		fields1719 := msg
		p.write("(")
		p.write("path")
		p.indentSexp()
		p.newline()
		p.write(p.formatStringValue(fields1719))
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_csv_columns_list(msg []*pb.ExportCSVColumn) interface{} {
	flat1724 := p.tryFlat(msg, func() { p.pretty_export_csv_columns_list(msg) })
	if flat1724 != nil {
		p.write(*flat1724)
		return nil
	} else {
		fields1721 := msg
		p.write("(")
		p.write("columns")
		p.indentSexp()
		if !(len(fields1721) == 0) {
			p.newline()
			for i1723, elem1722 := range fields1721 {
				if (i1723 > 0) {
					p.newline()
				}
				p.pretty_export_csv_column(elem1722)
			}
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_iceberg_config(msg *pb.ExportIcebergConfig) interface{} {
	flat1733 := p.tryFlat(msg, func() { p.pretty_export_iceberg_config(msg) })
	if flat1733 != nil {
		p.write(*flat1733)
		return nil
	} else {
		_dollar_dollar := msg
		_t1899 := p.deconstruct_export_iceberg_config_optional(_dollar_dollar)
		fields1725 := []interface{}{_dollar_dollar.GetLocator(), _dollar_dollar.GetConfig(), _dollar_dollar.GetTableDef(), dictToPairs(_dollar_dollar.GetTableProperties()), _t1899}
		unwrapped_fields1726 := fields1725
		p.write("(")
		p.write("export_iceberg_config")
		p.indentSexp()
		p.newline()
		field1727 := unwrapped_fields1726[0].(*pb.IcebergLocator)
		p.pretty_iceberg_locator(field1727)
		p.newline()
		field1728 := unwrapped_fields1726[1].(*pb.IcebergCatalogConfig)
		p.pretty_iceberg_catalog_config(field1728)
		p.newline()
		field1729 := unwrapped_fields1726[2].(*pb.RelationId)
		p.pretty_export_iceberg_table_def(field1729)
		p.newline()
		field1730 := unwrapped_fields1726[3].([][]interface{})
		p.pretty_iceberg_table_properties(field1730)
		field1731 := unwrapped_fields1726[4].([][]interface{})
		if field1731 != nil {
			p.newline()
			opt_val1732 := field1731
			p.pretty_config_dict(opt_val1732)
		}
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_export_iceberg_table_def(msg *pb.RelationId) interface{} {
	flat1735 := p.tryFlat(msg, func() { p.pretty_export_iceberg_table_def(msg) })
	if flat1735 != nil {
		p.write(*flat1735)
		return nil
	} else {
		fields1734 := msg
		p.write("(")
		p.write("table_def")
		p.indentSexp()
		p.newline()
		p.pretty_relation_id(fields1734)
		p.dedent()
		p.write(")")
	}
	return nil
}

func (p *PrettyPrinter) pretty_iceberg_table_properties(msg [][]interface{}) interface{} {
	flat1739 := p.tryFlat(msg, func() { p.pretty_iceberg_table_properties(msg) })
	if flat1739 != nil {
		p.write(*flat1739)
		return nil
	} else {
		fields1736 := msg
		p.write("(")
		p.write("table_properties")
		p.indentSexp()
		if !(len(fields1736) == 0) {
			p.newline()
			for i1738, elem1737 := range fields1736 {
				if (i1738 > 0) {
					p.newline()
				}
				p.pretty_iceberg_property_entry(elem1737)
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
		_t1956 := &pb.UInt128Value{Low: _rid.GetIdLow(), High: _rid.GetIdHigh()}
		p.pprintDispatch(_t1956)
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
