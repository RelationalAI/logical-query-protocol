// Auto-generated LL(k) recursive-descent parser.
//
// Generated from protobuf specifications.
// Do not modify this file! If you need to modify the parser, edit the generator code
// in `meta/` or edit the protobuf specification in `proto/v1`.
//
// Command: python -m meta.cli ../proto/relationalai/lqp/v1/fragments.proto ../proto/relationalai/lqp/v1/logic.proto ../proto/relationalai/lqp/v1/transactions.proto --grammar src/meta/grammar.y --parser go

package lqp

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	pb "github.com/RelationalAI/logical-query-protocol/sdks/go/src/lqp/v1"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Location represents a source location (1-based line/column, 0-based byte offset).
type Location struct {
	Line   int
	Column int
	Offset int
}

// Span represents a source span from start to stop location.
type Span struct {
	Start    Location
	Stop     Location
	TypeName string
}

// ParseError represents a parse error
type ParseError struct {
	msg string
}

func (e ParseError) Error() string {
	return e.msg
}

func ptr[T any](v T) *T { return &v }

func deref[T any](p *T, d T) T {
	if p != nil {
		return *p
	}
	return d
}

// tokenKind discriminates which field of TokenValue is active.
type tokenKind int

const (
	kindString tokenKind = iota
	kindInt64
	kindInt32
	kindUint32
	kindFloat64
	kindFloat32
	kindUint128
	kindInt128
	kindDecimal
)

// TokenValue holds a typed token value.
type TokenValue struct {
	kind    tokenKind
	str     string
	i64     int64
	i32     int32
	u32     uint32
	f64     float64
	f32     float32
	uint128 *pb.UInt128Value
	int128  *pb.Int128Value
	decimal *pb.DecimalValue
}

func (tv TokenValue) String() string {
	switch tv.kind {
	case kindInt64:
		return strconv.FormatInt(tv.i64, 10)
	case kindInt32:
		return fmt.Sprintf("%di32", tv.i32)
	case kindUint32:
		return fmt.Sprintf("%du32", tv.u32)
	case kindFloat64:
		return strconv.FormatFloat(tv.f64, 'g', -1, 64)
	case kindFloat32:
		if math.IsInf(float64(tv.f32), 0) {
			return "inf32"
		}
		if math.IsNaN(float64(tv.f32)) {
			return "nan32"
		}
		return fmt.Sprintf("%sf32", strconv.FormatFloat(float64(tv.f32), 'g', -1, 32))
	case kindUint128:
		return fmt.Sprintf("0x%016x%016x", tv.uint128.High, tv.uint128.Low)
	case kindInt128:
		return fmt.Sprintf("%v", tv.int128)
	case kindDecimal:
		return fmt.Sprintf("%v", tv.decimal)
	default:
		return tv.str
	}
}

// Token represents a lexer token
type Token struct {
	Type     string
	Value    TokenValue
	StartPos int
	EndPos   int
}

// Pos returns the start position for backwards compatibility.
func (t Token) Pos() int { return t.StartPos }

func (t Token) String() string {
	return fmt.Sprintf("Token(%s, %v, %d)", t.Type, t.Value, t.StartPos)
}

// tokenSpec represents a token specification for the lexer
type tokenSpec struct {
	name   string
	regex  *regexp.Regexp
	action func(string) TokenValue
}

var (
	whitespaceRe = regexp.MustCompile(`^\s+`)
	commentRe    = regexp.MustCompile(`^;;.*`)
	tokenSpecs   = []tokenSpec{
		{"LITERAL", regexp.MustCompile(`^::`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^<=`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^>=`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^\#`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^\(`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^\)`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^\*`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^\+`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^\-`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^/`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^:`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^<`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^=`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^>`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^\[`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^\]`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^\{`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^\|`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"LITERAL", regexp.MustCompile(`^\}`), func(s string) TokenValue { return TokenValue{kind: kindString, str: s} }},
		{"DECIMAL", regexp.MustCompile(`^[-]?\d+\.\d+d\d+`), func(s string) TokenValue { return TokenValue{kind: kindDecimal, decimal: scanDecimal(s)} }},
		{"FLOAT32", regexp.MustCompile(`^([-]?\d+\.\d+f32|inf32|nan32)`), func(s string) TokenValue { return TokenValue{kind: kindFloat32, f32: scanFloat32(s)} }},
		{"FLOAT", regexp.MustCompile(`^([-]?\d+\.\d+|inf|nan)`), func(s string) TokenValue { return TokenValue{kind: kindFloat64, f64: scanFloat(s)} }},
		{"INT32", regexp.MustCompile(`^[-]?\d+i32`), func(s string) TokenValue { return TokenValue{kind: kindInt32, i32: scanInt32(s)} }},
		{"INT", regexp.MustCompile(`^[-]?\d+`), func(s string) TokenValue { return TokenValue{kind: kindInt64, i64: scanInt(s)} }},
		{"UINT32", regexp.MustCompile(`^\d+u32`), func(s string) TokenValue { return TokenValue{kind: kindUint32, u32: scanUint32(s)} }},
		{"INT128", regexp.MustCompile(`^[-]?\d+i128`), func(s string) TokenValue { return TokenValue{kind: kindInt128, int128: scanInt128(s)} }},
		{"STRING", regexp.MustCompile(`^"(?:[^"\\]|\\.)*"`), func(s string) TokenValue { return TokenValue{kind: kindString, str: scanString(s)} }},
		{"SYMBOL", regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_.#/-]*`), func(s string) TokenValue { return TokenValue{kind: kindString, str: scanSymbol(s)} }},
		{"UINT128", regexp.MustCompile(`^0x[0-9a-fA-F]+`), func(s string) TokenValue { return TokenValue{kind: kindUint128, uint128: scanUint128(s)} }},
	}
)

// Lexer tokenizes input
type Lexer struct {
	input  string
	pos    int
	tokens []Token
}

// NewLexer creates a new lexer and tokenizes the input
func NewLexer(input string) *Lexer {
	l := &Lexer{
		input:  input,
		pos:    0,
		tokens: make([]Token, 0),
	}
	l.tokenize()
	return l
}

func (l *Lexer) tokenize() {
	for l.pos < len(l.input) {
		remaining := l.input[l.pos:]

		// Skip whitespace
		if m := whitespaceRe.FindString(remaining); m != "" {
			l.pos += len(m)
			continue
		}

		// Skip comments
		if m := commentRe.FindString(remaining); m != "" {
			l.pos += len(m)
			continue
		}

		// Collect all matching tokens
		type candidate struct {
			tokenType string
			value     string
			action    func(string) TokenValue
			endPos    int
		}
		var candidates []candidate

		for _, spec := range tokenSpecs {
			if loc := spec.regex.FindStringIndex(remaining); loc != nil && loc[0] == 0 {
				value := remaining[:loc[1]]
				candidates = append(candidates, candidate{
					tokenType: spec.name,
					value:     value,
					action:    spec.action,
					endPos:    l.pos + loc[1],
				})
			}
		}

		if len(candidates) == 0 {
			panic(ParseError{msg: fmt.Sprintf("Unexpected character at position %d: %q", l.pos, string(l.input[l.pos]))})
		}

		// Pick the longest match
		best := candidates[0]
		for _, c := range candidates[1:] {
			if c.endPos > best.endPos {
				best = c
			}
		}

		l.tokens = append(l.tokens, Token{
			Type:     best.tokenType,
			Value:    best.action(best.value),
			StartPos: l.pos,
			EndPos:   best.endPos,
		})
		l.pos = best.endPos
	}

	l.tokens = append(l.tokens, Token{Type: "$", Value: TokenValue{}, StartPos: l.pos, EndPos: l.pos})
}

// Scanner functions for each token type

func scanSymbol(s string) string {
	return s
}

func scanString(s string) string {
	unquoted, err := strconv.Unquote(s)
	if err != nil {
		panic(ParseError{msg: fmt.Sprintf("Invalid string literal: %s", s)})
	}
	return unquoted
}

func scanInt(s string) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		panic(ParseError{msg: fmt.Sprintf("Invalid integer: %s", s)})
	}
	return n
}

func scanInt32(s string) int32 {
	numStr := s[:len(s)-3] // Remove "i32" suffix
	n, err := strconv.ParseInt(numStr, 10, 32)
	if err != nil {
		panic(ParseError{msg: fmt.Sprintf("Invalid int32: %s", s)})
	}
	return int32(n)
}

func scanUint32(s string) uint32 {
	numStr := s[:len(s)-3] // Remove "u32" suffix
	n, err := strconv.ParseUint(numStr, 10, 32)
	if err != nil {
		panic(ParseError{msg: fmt.Sprintf("Invalid uint32: %s", s)})
	}
	return uint32(n)
}

func scanFloat32(s string) float32 {
	if s == "inf32" {
		return float32(math.Inf(1))
	} else if s == "nan32" {
		return float32(math.NaN())
	}
	numStr := s[:len(s)-3] // Remove "f32" suffix
	f, err := strconv.ParseFloat(numStr, 32)
	if err != nil {
		panic(ParseError{msg: fmt.Sprintf("Invalid float32: %s", s)})
	}
	return float32(f)
}

func scanFloat(s string) float64 {
	if s == "inf" {
		return math.Inf(1)
	} else if s == "nan" {
		return math.NaN()
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic(ParseError{msg: fmt.Sprintf("Invalid float: %s", s)})
	}
	return f
}

func scanUint128(s string) *pb.UInt128Value {
	hexStr := s[2:]
	n := new(big.Int)
	if _, ok := n.SetString(hexStr, 16); !ok {
		panic(ParseError{msg: fmt.Sprintf("Invalid uint128: %s", s)})
	}
	mask := new(big.Int).SetUint64(0xFFFFFFFFFFFFFFFF)
	low := new(big.Int).And(n, mask).Uint64()
	high := new(big.Int).Rsh(n, 64).Uint64()
	return &pb.UInt128Value{Low: low, High: high}
}

func scanInt128(s string) *pb.Int128Value {
	numStr := s[:len(s)-4]
	n := new(big.Int)
	if _, ok := n.SetString(numStr, 10); !ok {
		panic(ParseError{msg: fmt.Sprintf("Invalid int128: %s", s)})
	}

	var low, high uint64
	if n.Sign() >= 0 {
		mask := new(big.Int).SetUint64(0xFFFFFFFFFFFFFFFF)
		low = new(big.Int).And(n, mask).Uint64()
		high = new(big.Int).Rsh(n, 64).Uint64()
	} else {
		twoTo128 := new(big.Int).Lsh(big.NewInt(1), 128)
		unsigned := new(big.Int).Add(n, twoTo128)
		mask := new(big.Int).SetUint64(0xFFFFFFFFFFFFFFFF)
		low = new(big.Int).And(unsigned, mask).Uint64()
		high = new(big.Int).Rsh(unsigned, 64).Uint64()
	}
	return &pb.Int128Value{Low: low, High: high}
}

func scanDecimal(s string) *pb.DecimalValue {
	parts := strings.Split(s, "d")
	if len(parts) != 2 {
		panic(ParseError{msg: fmt.Sprintf("Invalid decimal format: %s", s)})
	}
	decParts := strings.Split(parts[0], ".")
	scale := int32(0)
	if len(decParts) == 2 {
		scale = int32(len(decParts[1]))
	}
	precision, err := strconv.ParseInt(parts[1], 10, 32)
	if err != nil {
		panic(ParseError{msg: fmt.Sprintf("Invalid decimal precision: %s", s)})
	}

	intStr := strings.ReplaceAll(parts[0], ".", "")
	n := new(big.Int)
	if _, ok := n.SetString(intStr, 10); !ok {
		panic(ParseError{msg: fmt.Sprintf("Invalid decimal value: %s", s)})
	}

	var low, high uint64
	if n.Sign() >= 0 {
		mask := new(big.Int).SetUint64(0xFFFFFFFFFFFFFFFF)
		low = new(big.Int).And(n, mask).Uint64()
		high = new(big.Int).Rsh(n, 64).Uint64()
	} else {
		twoTo128 := new(big.Int).Lsh(big.NewInt(1), 128)
		unsigned := new(big.Int).Add(n, twoTo128)
		mask := new(big.Int).SetUint64(0xFFFFFFFFFFFFFFFF)
		low = new(big.Int).And(unsigned, mask).Uint64()
		high = new(big.Int).Rsh(unsigned, 64).Uint64()
	}
	value := &pb.Int128Value{Low: low, High: high}
	return &pb.DecimalValue{Precision: int32(precision), Scale: scale, Value: value}
}

// relationIdKey is used as a map key for RelationIds
type relationIdKey struct {
	Low  uint64
	High uint64
}

func computeLineStarts(text string) []int {
	starts := []int{0}
	for i, ch := range text {
		if ch == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// Parser is an LL(k) recursive-descent parser
type Parser struct {
	tokens            []Token
	pos               int
	idToDebugInfo     map[string]map[relationIdKey]string
	currentFragmentID []byte
	Provenance        map[int]Span
	lineStarts        []int
}

// NewParser creates a new parser
func NewParser(tokens []Token, input string) *Parser {
	return &Parser{
		tokens:            tokens,
		pos:               0,
		idToDebugInfo:     make(map[string]map[relationIdKey]string),
		currentFragmentID: nil,
		Provenance:        make(map[int]Span),
		lineStarts:        computeLineStarts(input),
	}
}

func (p *Parser) makeLocation(offset int) Location {
	lo, hi := 0, len(p.lineStarts)
	for lo < hi {
		mid := (lo + hi) / 2
		if p.lineStarts[mid] <= offset {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	lineIdx := lo - 1
	col := offset - p.lineStarts[lineIdx]
	return Location{Line: lineIdx + 1, Column: col + 1, Offset: offset}
}

func (p *Parser) spanStart() int {
	return p.lookahead(0).StartPos
}

func (p *Parser) recordSpan(startOffset int, typeName string) {
	// First-wins: innermost parse function records first; outer wrappers
	// that share the same offset do not overwrite.
	if _, exists := p.Provenance[startOffset]; exists {
		return
	}
	endOffset := startOffset
	if p.pos > 0 {
		endOffset = p.tokens[p.pos-1].EndPos
	}
	s := Span{
		Start:    p.makeLocation(startOffset),
		Stop:     p.makeLocation(endOffset),
		TypeName: typeName,
	}
	p.Provenance[startOffset] = s
}

func (p *Parser) lookahead(k int) Token {
	idx := p.pos + k
	if idx < len(p.tokens) {
		return p.tokens[idx]
	}
	return Token{Type: "$", Value: TokenValue{}, StartPos: -1, EndPos: -1}
}

func (p *Parser) consumeLiteral(expected string) {
	if !p.matchLookaheadLiteral(expected, 0) {
		token := p.lookahead(0)
		panic(ParseError{msg: fmt.Sprintf("Expected literal %q but got %s=`%v` at position %d", expected, token.Type, token.Value, token.StartPos)})
	}
	p.pos++
}

func (p *Parser) consumeTerminal(expected string) Token {
	if !p.matchLookaheadTerminal(expected, 0) {
		token := p.lookahead(0)
		panic(ParseError{msg: fmt.Sprintf("Expected terminal %s but got %s=`%v` at position %d", expected, token.Type, token.Value, token.StartPos)})
	}
	token := p.lookahead(0)
	p.pos++
	return token
}

func (p *Parser) matchLookaheadLiteral(literal string, k int) bool {
	token := p.lookahead(k)
	// Support soft keywords: alphanumeric literals are lexed as SYMBOL tokens
	if token.Type == "LITERAL" && token.Value.str == literal {
		return true
	}
	if token.Type == "SYMBOL" && token.Value.str == literal {
		return true
	}
	return false
}

func (p *Parser) matchLookaheadTerminal(terminal string, k int) bool {
	token := p.lookahead(k)
	return token.Type == terminal
}

func (p *Parser) startFragment(fragmentID *pb.FragmentId) *pb.FragmentId {
	p.currentFragmentID = fragmentID.Id
	return fragmentID
}

func (p *Parser) relationIdFromString(name string) *pb.RelationId {
	hash := sha256.Sum256([]byte(name))
	// Use big-endian and the lower 128 bits of the hash, consistent with pyrel.
	high := binary.BigEndian.Uint64(hash[16:24])
	low := binary.BigEndian.Uint64(hash[24:32])
	relationId := &pb.RelationId{IdLow: low, IdHigh: high}

	// Store the mapping for the current fragment if we're inside one
	if p.currentFragmentID != nil {
		fragKey := string(p.currentFragmentID)
		if _, ok := p.idToDebugInfo[fragKey]; !ok {
			p.idToDebugInfo[fragKey] = make(map[relationIdKey]string)
		}
		idKey := relationIdKey{Low: low, High: high}
		p.idToDebugInfo[fragKey][idKey] = name
	}

	return relationId
}

func (p *Parser) constructFragment(fragmentID *pb.FragmentId, declarations []*pb.Declaration) *pb.Fragment {
	fragKey := string(fragmentID.Id)
	debugInfoMap := p.idToDebugInfo[fragKey]

	var ids []*pb.RelationId
	var origNames []string
	for idKey, name := range debugInfoMap {
		ids = append(ids, &pb.RelationId{IdLow: idKey.Low, IdHigh: idKey.High})
		origNames = append(origNames, name)
	}

	debugInfo := &pb.DebugInfo{Ids: ids, OrigNames: origNames}
	p.currentFragmentID = nil
	return &pb.Fragment{Id: fragmentID, Declarations: declarations, DebugInfo: debugInfo}
}

func (p *Parser) relationIdToString(msg *pb.RelationId) string {
	key := relationIdKey{Low: msg.GetIdLow(), High: msg.GetIdHigh()}
	for _, debugInfoMap := range p.idToDebugInfo {
		if name, ok := debugInfoMap[key]; ok {
			return name
		}
	}
	return ""
}

func (p *Parser) relationIdToUint128(msg *pb.RelationId) *pb.UInt128Value {
	return &pb.UInt128Value{Low: msg.GetIdLow(), High: msg.GetIdHigh()}
}

// Helper functions
func dictFromList(pairs [][]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for _, pair := range pairs {
		if len(pair) >= 2 {
			result[pair[0].(string)] = pair[1]
		}
	}
	return result
}

// valueMapFromPairs builds map[string]*pb.Value from (key, *pb.Value) pair rows.
func valueMapFromPairs(pairs [][]interface{}) map[string]*pb.Value {
	out := make(map[string]*pb.Value)
	for _, pair := range pairs {
		if len(pair) >= 2 {
			k, _ := pair[0].(string)
			v, _ := pair[1].(*pb.Value)
			out[k] = v
		}
	}
	return out
}

// stringMapFromPairs builds map[string]string from (prop key value) pair rows.
func stringMapFromPairs(pairs [][]interface{}) map[string]string {
	out := make(map[string]string)
	for _, pair := range pairs {
		if len(pair) >= 2 {
			k, _ := pair[0].(string)
			v, _ := pair[1].(string)
			out[k] = v
		}
	}
	return out
}

// dictGetValue retrieves a Value from the config dict with type assertion
func dictGetValue(m map[string]interface{}, key string) *pb.Value {
	if v, ok := m[key]; ok {
		if val, ok := v.(*pb.Value); ok {
			return val
		}
	}
	return nil
}

func listConcat[T any](a []T, b []T) []T {
	if b == nil {
		return a
	}
	result := make([]T, len(a)+len(b))
	copy(result, a)
	copy(result[len(a):], b)
	return result
}

// hasProtoField checks if a proto message field is populated.
// Uses the proto reflection API for correct oneof detection.
func hasProtoField(msg interface{}, fieldName string) bool {
	if msg == nil {
		return false
	}
	if pm, ok := msg.(protoreflect.ProtoMessage); ok {
		m := pm.ProtoReflect()
		fd := m.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
		if fd != nil {
			return m.Has(fd)
		}
	}
	// Fallback: getter-based reflection for non-proto types.
	val := reflect.ValueOf(msg)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return false
	}
	methodName := "Get" + toPascalCase(fieldName)
	method := reflect.ValueOf(msg).MethodByName(methodName)
	if !method.IsValid() {
		return false
	}
	results := method.Call(nil)
	if len(results) == 0 {
		return false
	}
	result := results[0]
	if result.Kind() == reflect.Ptr || result.Kind() == reflect.Interface {
		return !result.IsNil()
	}
	return true
}

func toPascalCase(s string) string {
	parts := strings.Split(s, "_")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, "")
}

// --- Helper functions ---

func (p *Parser) _extract_value_int32(value *pb.Value, default_ int64) int32 {
	var _t2258 interface{}
	if value == nil {
		return int32(default_)
	}
	_ = _t2258
	var _t2259 interface{}
	if hasProtoField(value, "int32_value") {
		return value.GetInt32Value()
	}
	_ = _t2259
	panic(ParseError{msg: "expected an int32 value (e.g. `1i32`) for this config field"})
}

func (p *Parser) _extract_value_int64(value *pb.Value, default_ int64) int64 {
	var _t2260 interface{}
	if (value != nil && hasProtoField(value, "int_value")) {
		return value.GetIntValue()
	}
	_ = _t2260
	return default_
}

func (p *Parser) _extract_value_string(value *pb.Value, default_ string) string {
	var _t2261 interface{}
	if (value != nil && hasProtoField(value, "string_value")) {
		return value.GetStringValue()
	}
	_ = _t2261
	return default_
}

func (p *Parser) _extract_value_boolean(value *pb.Value, default_ bool) bool {
	var _t2262 interface{}
	if (value != nil && hasProtoField(value, "boolean_value")) {
		return value.GetBooleanValue()
	}
	_ = _t2262
	return default_
}

func (p *Parser) _extract_value_string_list(value *pb.Value, default_ []string) []string {
	var _t2263 interface{}
	if (value != nil && hasProtoField(value, "string_value")) {
		return []string{value.GetStringValue()}
	}
	_ = _t2263
	return default_
}

func (p *Parser) _try_extract_value_int64(value *pb.Value) *int64 {
	var _t2264 interface{}
	if (value != nil && hasProtoField(value, "int_value")) {
		return ptr(value.GetIntValue())
	}
	_ = _t2264
	return nil
}

func (p *Parser) _try_extract_value_float64(value *pb.Value) *float64 {
	var _t2265 interface{}
	if (value != nil && hasProtoField(value, "float_value")) {
		return ptr(value.GetFloatValue())
	}
	_ = _t2265
	return nil
}

func (p *Parser) _try_extract_value_bytes(value *pb.Value) []byte {
	var _t2266 interface{}
	if (value != nil && hasProtoField(value, "string_value")) {
		return []byte(value.GetStringValue())
	}
	_ = _t2266
	return nil
}

func (p *Parser) _try_extract_value_uint128(value *pb.Value) *pb.UInt128Value {
	var _t2267 interface{}
	if (value != nil && hasProtoField(value, "uint128_value")) {
		return value.GetUint128Value()
	}
	_ = _t2267
	return nil
}

func (p *Parser) construct_non_cdc_relations(targets []*pb.TargetRelation) *pb.TargetRelations {
	_t2268 := &pb.PlainTargets{Targets: targets}
	_t2269 := &pb.TargetRelations{Keys: []*pb.NamedColumn{}}
	_t2269.Body = &pb.TargetRelations_Plain{Plain: _t2268}
	return _t2269
}

func (p *Parser) construct_cdc_relations(inserts []*pb.TargetRelation, deletes []*pb.TargetRelation) *pb.TargetRelations {
	_t2270 := &pb.CDCTargets{Inserts: inserts, Deletes: deletes}
	_t2271 := &pb.TargetRelations{Keys: []*pb.NamedColumn{}}
	_t2271.Body = &pb.TargetRelations_Cdc{Cdc: _t2270}
	return _t2271
}

func (p *Parser) construct_relations(keys []interface{}, body *pb.TargetRelations, load_errors_opt *pb.RelationId) *pb.TargetRelations {
	var _t2272 interface{}
	if hasProtoField(body, "plain") {
		_t2273 := &pb.TargetRelations{Keys: keys[0].([]*pb.NamedColumn), SyntheticKey: keys[1].(bool), LoadErrors: load_errors_opt}
		_t2273.Body = &pb.TargetRelations_Plain{Plain: body.GetPlain()}
		return _t2273
	}
	_ = _t2272
	_t2274 := &pb.TargetRelations{Keys: keys[0].([]*pb.NamedColumn), SyntheticKey: keys[1].(bool), LoadErrors: load_errors_opt}
	_t2274.Body = &pb.TargetRelations_Cdc{Cdc: body.GetCdc()}
	return _t2274
}

func (p *Parser) construct_csv_data(locator *pb.CSVLocator, config *pb.CSVConfig, columns_opt []*pb.GNFColumn, relations_opt *pb.TargetRelations, asof string) *pb.CSVData {
	var _t2275 interface{}
	if (columns_opt != nil && relations_opt != nil) {
		panic(ParseError{msg: "csv_data takes either `(columns ...)` or `(relations ...)`, not both"})
	}
	_ = _t2275
	_t2276 := columns_opt
	if columns_opt == nil {
		_t2276 = []*pb.GNFColumn{}
	}
	_t2277 := &pb.CSVData{Locator: locator, Config: config, Columns: _t2276, Asof: asof, Relations: relations_opt}
	return _t2277
}

func (p *Parser) construct_csv_config(config_dict [][]interface{}, storage_integration_opt [][]interface{}) *pb.CSVConfig {
	config := dictFromList(config_dict)
	_t2278 := p._extract_value_int32(dictGetValue(config, "csv_header_row"), 1)
	header_row := _t2278
	_t2279 := p._extract_value_int64(dictGetValue(config, "csv_skip"), 0)
	skip := _t2279
	_t2280 := p._extract_value_string(dictGetValue(config, "csv_new_line"), "")
	new_line := _t2280
	_t2281 := p._extract_value_string(dictGetValue(config, "csv_delimiter"), ",")
	delimiter := _t2281
	_t2282 := p._extract_value_string(dictGetValue(config, "csv_quotechar"), "\"")
	quotechar := _t2282
	_t2283 := p._extract_value_string(dictGetValue(config, "csv_escapechar"), "\"")
	escapechar := _t2283
	_t2284 := p._extract_value_string(dictGetValue(config, "csv_comment"), "")
	comment := _t2284
	_t2285 := p._extract_value_string_list(dictGetValue(config, "csv_missing_strings"), []string{})
	missing_strings := _t2285
	_t2286 := p._extract_value_string(dictGetValue(config, "csv_decimal_separator"), ".")
	decimal_separator := _t2286
	_t2287 := p._extract_value_string(dictGetValue(config, "csv_encoding"), "utf-8")
	encoding := _t2287
	_t2288 := p._extract_value_string(dictGetValue(config, "csv_compression"), "")
	compression := _t2288
	_t2289 := p._extract_value_int64(dictGetValue(config, "csv_partition_size_mb"), 0)
	partition_size_mb := _t2289
	_t2290 := p.construct_csv_storage_integration(storage_integration_opt)
	storage_integration := _t2290
	_t2291 := &pb.CSVConfig{HeaderRow: header_row, Skip: skip, NewLine: new_line, Delimiter: delimiter, Quotechar: quotechar, Escapechar: escapechar, Comment: comment, MissingStrings: missing_strings, DecimalSeparator: decimal_separator, Encoding: encoding, Compression: compression, PartitionSizeMb: partition_size_mb, StorageIntegration: storage_integration}
	return _t2291
}

func (p *Parser) construct_csv_storage_integration(storage_integration_opt [][]interface{}) *pb.StorageIntegration {
	var _t2292 interface{}
	if storage_integration_opt == nil {
		return nil
	}
	_ = _t2292
	config := dictFromList(storage_integration_opt)
	_t2293 := p._extract_value_string(dictGetValue(config, "provider"), "")
	_t2294 := p._extract_value_string(dictGetValue(config, "azure_sas_token"), "")
	_t2295 := p._extract_value_string(dictGetValue(config, "s3_region"), "")
	_t2296 := p._extract_value_string(dictGetValue(config, "s3_access_key_id"), "")
	_t2297 := p._extract_value_string(dictGetValue(config, "s3_secret_access_key"), "")
	_t2298 := &pb.StorageIntegration{Provider: _t2293, AzureSasToken: _t2294, S3Region: _t2295, S3AccessKeyId: _t2296, S3SecretAccessKey: _t2297}
	return _t2298
}

func (p *Parser) construct_betree_info(key_types []*pb.Type, value_types []*pb.Type, config_dict [][]interface{}) *pb.BeTreeInfo {
	config := dictFromList(config_dict)
	_t2299 := p._try_extract_value_float64(dictGetValue(config, "betree_config_epsilon"))
	epsilon := _t2299
	_t2300 := p._try_extract_value_int64(dictGetValue(config, "betree_config_max_pivots"))
	max_pivots := _t2300
	_t2301 := p._try_extract_value_int64(dictGetValue(config, "betree_config_max_deltas"))
	max_deltas := _t2301
	_t2302 := p._try_extract_value_int64(dictGetValue(config, "betree_config_max_leaf"))
	max_leaf := _t2302
	_t2303 := &pb.BeTreeConfig{Epsilon: deref(epsilon, 0.0), MaxPivots: deref(max_pivots, 0), MaxDeltas: deref(max_deltas, 0), MaxLeaf: deref(max_leaf, 0)}
	storage_config := _t2303
	_t2304 := p._try_extract_value_uint128(dictGetValue(config, "betree_locator_root_pageid"))
	root_pageid := _t2304
	_t2305 := p._try_extract_value_bytes(dictGetValue(config, "betree_locator_inline_data"))
	inline_data := _t2305
	_t2306 := p._try_extract_value_int64(dictGetValue(config, "betree_locator_element_count"))
	element_count := _t2306
	_t2307 := p._try_extract_value_int64(dictGetValue(config, "betree_locator_tree_height"))
	tree_height := _t2307
	_t2308 := &pb.BeTreeLocator{ElementCount: deref(element_count, 0), TreeHeight: deref(tree_height, 0)}
	if root_pageid != nil {
		_t2308.Location = &pb.BeTreeLocator_RootPageid{RootPageid: root_pageid}
	} else {
		_t2308.Location = &pb.BeTreeLocator_InlineData{InlineData: inline_data}
	}
	relation_locator := _t2308
	_t2309 := &pb.BeTreeInfo{KeyTypes: key_types, ValueTypes: value_types, StorageConfig: storage_config, RelationLocator: relation_locator}
	return _t2309
}

func (p *Parser) default_configure() *pb.Configure {
	_t2310 := &pb.IVMConfig{Level: pb.MaintenanceLevel_MAINTENANCE_LEVEL_OFF}
	ivm_config := _t2310
	_t2311 := &pb.Configure{SemanticsVersion: 0, IvmConfig: ivm_config}
	return _t2311
}

func (p *Parser) construct_configure(config_dict [][]interface{}) *pb.Configure {
	config := dictFromList(config_dict)
	maintenance_level_val := dictGetValue(config, "ivm.maintenance_level")
	maintenance_level := pb.MaintenanceLevel_MAINTENANCE_LEVEL_OFF
	if (maintenance_level_val != nil && hasProtoField(maintenance_level_val, "string_value")) {
		if maintenance_level_val.GetStringValue() == "off" {
			maintenance_level = pb.MaintenanceLevel_MAINTENANCE_LEVEL_OFF
		} else {
			if maintenance_level_val.GetStringValue() == "auto" {
				maintenance_level = pb.MaintenanceLevel_MAINTENANCE_LEVEL_AUTO
			} else {
				if maintenance_level_val.GetStringValue() == "all" {
					maintenance_level = pb.MaintenanceLevel_MAINTENANCE_LEVEL_ALL
				} else {
					maintenance_level = pb.MaintenanceLevel_MAINTENANCE_LEVEL_OFF
				}
			}
		}
	}
	_t2312 := &pb.IVMConfig{Level: maintenance_level}
	ivm_config := _t2312
	_t2313 := p._extract_value_int64(dictGetValue(config, "semantics_version"), 0)
	semantics_version := _t2313
	config_values_pairs := [][]interface{}{}
	for _, pair := range config_dict {
		if (pair[0].(string) != "semantics_version" && pair[0].(string) != "ivm.maintenance_level") {
			config_values_pairs = append(config_values_pairs, pair)
		}
	}
	configuration_values := valueMapFromPairs(config_values_pairs)
	_t2314 := &pb.Configure{SemanticsVersion: semantics_version, IvmConfig: ivm_config, ConfigurationValues: configuration_values}
	return _t2314
}

func (p *Parser) construct_export_csv_config(path string, columns []*pb.ExportCSVColumn, config_dict [][]interface{}) *pb.ExportCSVConfig {
	config := dictFromList(config_dict)
	_t2315 := p._extract_value_int64(dictGetValue(config, "partition_size"), 0)
	partition_size := _t2315
	_t2316 := p._extract_value_string(dictGetValue(config, "compression"), "")
	compression := _t2316
	_t2317 := p._extract_value_boolean(dictGetValue(config, "syntax_header_row"), true)
	syntax_header_row := _t2317
	_t2318 := p._extract_value_string(dictGetValue(config, "syntax_missing_string"), "")
	syntax_missing_string := _t2318
	_t2319 := p._extract_value_string(dictGetValue(config, "syntax_delim"), ",")
	syntax_delim := _t2319
	_t2320 := p._extract_value_string(dictGetValue(config, "syntax_quotechar"), "\"")
	syntax_quotechar := _t2320
	_t2321 := p._extract_value_string(dictGetValue(config, "syntax_escapechar"), "\\")
	syntax_escapechar := _t2321
	_t2322 := &pb.ExportCSVConfig{Path: path, DataColumns: columns, PartitionSize: ptr(partition_size), Compression: ptr(compression), SyntaxHeaderRow: ptr(syntax_header_row), SyntaxMissingString: ptr(syntax_missing_string), SyntaxDelim: ptr(syntax_delim), SyntaxQuotechar: ptr(syntax_quotechar), SyntaxEscapechar: ptr(syntax_escapechar)}
	return _t2322
}

func (p *Parser) construct_export_csv_config_with_location(location []interface{}, csv_source *pb.ExportCSVSource, csv_config *pb.CSVConfig) *pb.ExportCSVConfig {
	_t2323 := &pb.ExportCSVConfig{Path: location[0].(string), TransactionOutputName: location[1].(string), CsvSource: csv_source, CsvConfig: csv_config}
	return _t2323
}

func (p *Parser) construct_iceberg_catalog_config(catalog_uri string, scope_opt *string, property_pairs [][]interface{}, auth_property_pairs [][]interface{}) *pb.IcebergCatalogConfig {
	props := stringMapFromPairs(property_pairs)
	auth_props := stringMapFromPairs(auth_property_pairs)
	_t2324 := &pb.IcebergCatalogConfig{CatalogUri: catalog_uri, Scope: ptr(deref(scope_opt, "")), Properties: props, AuthProperties: auth_props}
	return _t2324
}

func (p *Parser) construct_iceberg_data(locator *pb.IcebergLocator, config *pb.IcebergCatalogConfig, columns_opt []*pb.GNFColumn, relations_opt *pb.TargetRelations, from_snapshot_opt *string, to_snapshot_opt *string, returns_delta bool) *pb.IcebergData {
	var _t2325 interface{}
	if (columns_opt != nil && relations_opt != nil) {
		panic(ParseError{msg: "iceberg_data takes either `(columns ...)` or `(relations ...)`, not both"})
	}
	_ = _t2325
	_t2326 := columns_opt
	if columns_opt == nil {
		_t2326 = []*pb.GNFColumn{}
	}
	_t2327 := &pb.IcebergData{Locator: locator, Config: config, Columns: _t2326, FromSnapshot: ptr(deref(from_snapshot_opt, "")), ToSnapshot: ptr(deref(to_snapshot_opt, "")), ReturnsDelta: returns_delta, Relations: relations_opt}
	return _t2327
}

func (p *Parser) construct_export_iceberg_config_full(locator *pb.IcebergLocator, config *pb.IcebergCatalogConfig, table_def *pb.RelationId, table_property_pairs [][]interface{}, config_dict [][]interface{}) *pb.ExportIcebergConfig {
	_t2328 := config_dict
	if config_dict == nil {
		_t2328 = [][]interface{}{}
	}
	cfg := dictFromList(_t2328)
	_t2329 := p._extract_value_string(dictGetValue(cfg, "prefix"), "")
	prefix := _t2329
	_t2330 := p._extract_value_int64(dictGetValue(cfg, "target_file_size_bytes"), 0)
	target_file_size_bytes := _t2330
	_t2331 := p._extract_value_string(dictGetValue(cfg, "compression"), "")
	compression := _t2331
	table_props := stringMapFromPairs(table_property_pairs)
	_t2332 := &pb.ExportIcebergConfig{Locator: locator, Config: config, TableDef: table_def, Prefix: ptr(prefix), TargetFileSizeBytes: ptr(target_file_size_bytes), Compression: compression, TableProperties: table_props}
	return _t2332
}

// --- Parse functions ---

func (p *Parser) parse_transaction() *pb.Transaction {
	span_start725 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("transaction")
	var _t1438 *pb.Configure
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("configure", 1)) {
		_t1439 := p.parse_configure()
		_t1438 = _t1439
	}
	configure719 := _t1438
	var _t1440 *pb.Sync
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("sync", 1)) {
		_t1441 := p.parse_sync()
		_t1440 = _t1441
	}
	sync720 := _t1440
	xs721 := []*pb.Epoch{}
	cond722 := p.matchLookaheadLiteral("(", 0)
	for cond722 {
		_t1442 := p.parse_epoch()
		item723 := _t1442
		xs721 = append(xs721, item723)
		cond722 = p.matchLookaheadLiteral("(", 0)
	}
	epochs724 := xs721
	p.consumeLiteral(")")
	_t1443 := p.default_configure()
	_t1444 := configure719
	if configure719 == nil {
		_t1444 = _t1443
	}
	_t1445 := &pb.Transaction{Epochs: epochs724, Configure: _t1444, Sync: sync720}
	result726 := _t1445
	p.recordSpan(int(span_start725), "Transaction")
	return result726
}

func (p *Parser) parse_configure() *pb.Configure {
	span_start728 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("configure")
	_t1446 := p.parse_config_dict()
	config_dict727 := _t1446
	p.consumeLiteral(")")
	_t1447 := p.construct_configure(config_dict727)
	result729 := _t1447
	p.recordSpan(int(span_start728), "Configure")
	return result729
}

func (p *Parser) parse_config_dict() [][]interface{} {
	p.consumeLiteral("{")
	xs730 := [][]interface{}{}
	cond731 := p.matchLookaheadLiteral(":", 0)
	for cond731 {
		_t1448 := p.parse_config_key_value()
		item732 := _t1448
		xs730 = append(xs730, item732)
		cond731 = p.matchLookaheadLiteral(":", 0)
	}
	config_key_values733 := xs730
	p.consumeLiteral("}")
	return config_key_values733
}

func (p *Parser) parse_config_key_value() []interface{} {
	p.consumeLiteral(":")
	symbol734 := p.consumeTerminal("SYMBOL").Value.str
	_t1449 := p.parse_raw_value()
	raw_value735 := _t1449
	return []interface{}{symbol734, raw_value735}
}

func (p *Parser) parse_raw_value() *pb.Value {
	span_start749 := int64(p.spanStart())
	var _t1450 int64
	if p.matchLookaheadLiteral("true", 0) {
		_t1450 = 12
	} else {
		var _t1451 int64
		if p.matchLookaheadLiteral("missing", 0) {
			_t1451 = 11
		} else {
			var _t1452 int64
			if p.matchLookaheadLiteral("false", 0) {
				_t1452 = 12
			} else {
				var _t1453 int64
				if p.matchLookaheadLiteral("(", 0) {
					var _t1454 int64
					if p.matchLookaheadLiteral("datetime", 1) {
						_t1454 = 1
					} else {
						var _t1455 int64
						if p.matchLookaheadLiteral("date", 1) {
							_t1455 = 0
						} else {
							_t1455 = -1
						}
						_t1454 = _t1455
					}
					_t1453 = _t1454
				} else {
					var _t1456 int64
					if p.matchLookaheadTerminal("UINT32", 0) {
						_t1456 = 7
					} else {
						var _t1457 int64
						if p.matchLookaheadTerminal("UINT128", 0) {
							_t1457 = 8
						} else {
							var _t1458 int64
							if p.matchLookaheadTerminal("STRING", 0) {
								_t1458 = 2
							} else {
								var _t1459 int64
								if p.matchLookaheadTerminal("INT32", 0) {
									_t1459 = 3
								} else {
									var _t1460 int64
									if p.matchLookaheadTerminal("INT128", 0) {
										_t1460 = 9
									} else {
										var _t1461 int64
										if p.matchLookaheadTerminal("INT", 0) {
											_t1461 = 4
										} else {
											var _t1462 int64
											if p.matchLookaheadTerminal("FLOAT32", 0) {
												_t1462 = 5
											} else {
												var _t1463 int64
												if p.matchLookaheadTerminal("FLOAT", 0) {
													_t1463 = 6
												} else {
													var _t1464 int64
													if p.matchLookaheadTerminal("DECIMAL", 0) {
														_t1464 = 10
													} else {
														_t1464 = -1
													}
													_t1463 = _t1464
												}
												_t1462 = _t1463
											}
											_t1461 = _t1462
										}
										_t1460 = _t1461
									}
									_t1459 = _t1460
								}
								_t1458 = _t1459
							}
							_t1457 = _t1458
						}
						_t1456 = _t1457
					}
					_t1453 = _t1456
				}
				_t1452 = _t1453
			}
			_t1451 = _t1452
		}
		_t1450 = _t1451
	}
	prediction736 := _t1450
	var _t1465 *pb.Value
	if prediction736 == 12 {
		_t1466 := p.parse_boolean_value()
		boolean_value748 := _t1466
		_t1467 := &pb.Value{}
		_t1467.Value = &pb.Value_BooleanValue{BooleanValue: boolean_value748}
		_t1465 = _t1467
	} else {
		var _t1468 *pb.Value
		if prediction736 == 11 {
			p.consumeLiteral("missing")
			_t1469 := &pb.MissingValue{}
			_t1470 := &pb.Value{}
			_t1470.Value = &pb.Value_MissingValue{MissingValue: _t1469}
			_t1468 = _t1470
		} else {
			var _t1471 *pb.Value
			if prediction736 == 10 {
				decimal747 := p.consumeTerminal("DECIMAL").Value.decimal
				_t1472 := &pb.Value{}
				_t1472.Value = &pb.Value_DecimalValue{DecimalValue: decimal747}
				_t1471 = _t1472
			} else {
				var _t1473 *pb.Value
				if prediction736 == 9 {
					int128746 := p.consumeTerminal("INT128").Value.int128
					_t1474 := &pb.Value{}
					_t1474.Value = &pb.Value_Int128Value{Int128Value: int128746}
					_t1473 = _t1474
				} else {
					var _t1475 *pb.Value
					if prediction736 == 8 {
						uint128745 := p.consumeTerminal("UINT128").Value.uint128
						_t1476 := &pb.Value{}
						_t1476.Value = &pb.Value_Uint128Value{Uint128Value: uint128745}
						_t1475 = _t1476
					} else {
						var _t1477 *pb.Value
						if prediction736 == 7 {
							uint32744 := p.consumeTerminal("UINT32").Value.u32
							_t1478 := &pb.Value{}
							_t1478.Value = &pb.Value_Uint32Value{Uint32Value: uint32744}
							_t1477 = _t1478
						} else {
							var _t1479 *pb.Value
							if prediction736 == 6 {
								float743 := p.consumeTerminal("FLOAT").Value.f64
								_t1480 := &pb.Value{}
								_t1480.Value = &pb.Value_FloatValue{FloatValue: float743}
								_t1479 = _t1480
							} else {
								var _t1481 *pb.Value
								if prediction736 == 5 {
									float32742 := p.consumeTerminal("FLOAT32").Value.f32
									_t1482 := &pb.Value{}
									_t1482.Value = &pb.Value_Float32Value{Float32Value: float32742}
									_t1481 = _t1482
								} else {
									var _t1483 *pb.Value
									if prediction736 == 4 {
										int741 := p.consumeTerminal("INT").Value.i64
										_t1484 := &pb.Value{}
										_t1484.Value = &pb.Value_IntValue{IntValue: int741}
										_t1483 = _t1484
									} else {
										var _t1485 *pb.Value
										if prediction736 == 3 {
											int32740 := p.consumeTerminal("INT32").Value.i32
											_t1486 := &pb.Value{}
											_t1486.Value = &pb.Value_Int32Value{Int32Value: int32740}
											_t1485 = _t1486
										} else {
											var _t1487 *pb.Value
											if prediction736 == 2 {
												string739 := p.consumeTerminal("STRING").Value.str
												_t1488 := &pb.Value{}
												_t1488.Value = &pb.Value_StringValue{StringValue: string739}
												_t1487 = _t1488
											} else {
												var _t1489 *pb.Value
												if prediction736 == 1 {
													_t1490 := p.parse_raw_datetime()
													raw_datetime738 := _t1490
													_t1491 := &pb.Value{}
													_t1491.Value = &pb.Value_DatetimeValue{DatetimeValue: raw_datetime738}
													_t1489 = _t1491
												} else {
													var _t1492 *pb.Value
													if prediction736 == 0 {
														_t1493 := p.parse_raw_date()
														raw_date737 := _t1493
														_t1494 := &pb.Value{}
														_t1494.Value = &pb.Value_DateValue{DateValue: raw_date737}
														_t1492 = _t1494
													} else {
														panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in raw_value", p.lookahead(0).Type, p.lookahead(0).Value)})
													}
													_t1489 = _t1492
												}
												_t1487 = _t1489
											}
											_t1485 = _t1487
										}
										_t1483 = _t1485
									}
									_t1481 = _t1483
								}
								_t1479 = _t1481
							}
							_t1477 = _t1479
						}
						_t1475 = _t1477
					}
					_t1473 = _t1475
				}
				_t1471 = _t1473
			}
			_t1468 = _t1471
		}
		_t1465 = _t1468
	}
	result750 := _t1465
	p.recordSpan(int(span_start749), "Value")
	return result750
}

func (p *Parser) parse_raw_date() *pb.DateValue {
	span_start754 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("date")
	int751 := p.consumeTerminal("INT").Value.i64
	int_3752 := p.consumeTerminal("INT").Value.i64
	int_4753 := p.consumeTerminal("INT").Value.i64
	p.consumeLiteral(")")
	_t1495 := &pb.DateValue{Year: int32(int751), Month: int32(int_3752), Day: int32(int_4753)}
	result755 := _t1495
	p.recordSpan(int(span_start754), "DateValue")
	return result755
}

func (p *Parser) parse_raw_datetime() *pb.DateTimeValue {
	span_start763 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("datetime")
	int756 := p.consumeTerminal("INT").Value.i64
	int_3757 := p.consumeTerminal("INT").Value.i64
	int_4758 := p.consumeTerminal("INT").Value.i64
	int_5759 := p.consumeTerminal("INT").Value.i64
	int_6760 := p.consumeTerminal("INT").Value.i64
	int_7761 := p.consumeTerminal("INT").Value.i64
	var _t1496 *int64
	if p.matchLookaheadTerminal("INT", 0) {
		_t1496 = ptr(p.consumeTerminal("INT").Value.i64)
	}
	int_8762 := _t1496
	p.consumeLiteral(")")
	_t1497 := &pb.DateTimeValue{Year: int32(int756), Month: int32(int_3757), Day: int32(int_4758), Hour: int32(int_5759), Minute: int32(int_6760), Second: int32(int_7761), Microsecond: int32(deref(int_8762, 0))}
	result764 := _t1497
	p.recordSpan(int(span_start763), "DateTimeValue")
	return result764
}

func (p *Parser) parse_boolean_value() bool {
	var _t1498 int64
	if p.matchLookaheadLiteral("true", 0) {
		_t1498 = 0
	} else {
		var _t1499 int64
		if p.matchLookaheadLiteral("false", 0) {
			_t1499 = 1
		} else {
			_t1499 = -1
		}
		_t1498 = _t1499
	}
	prediction765 := _t1498
	var _t1500 bool
	if prediction765 == 1 {
		p.consumeLiteral("false")
		_t1500 = false
	} else {
		var _t1501 bool
		if prediction765 == 0 {
			p.consumeLiteral("true")
			_t1501 = true
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in boolean_value", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t1500 = _t1501
	}
	return _t1500
}

func (p *Parser) parse_sync() *pb.Sync {
	span_start770 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("sync")
	xs766 := []*pb.FragmentId{}
	cond767 := p.matchLookaheadLiteral(":", 0)
	for cond767 {
		_t1502 := p.parse_fragment_id()
		item768 := _t1502
		xs766 = append(xs766, item768)
		cond767 = p.matchLookaheadLiteral(":", 0)
	}
	fragment_ids769 := xs766
	p.consumeLiteral(")")
	_t1503 := &pb.Sync{Fragments: fragment_ids769}
	result771 := _t1503
	p.recordSpan(int(span_start770), "Sync")
	return result771
}

func (p *Parser) parse_fragment_id() *pb.FragmentId {
	span_start773 := int64(p.spanStart())
	p.consumeLiteral(":")
	symbol772 := p.consumeTerminal("SYMBOL").Value.str
	result774 := &pb.FragmentId{Id: []byte(symbol772)}
	p.recordSpan(int(span_start773), "FragmentId")
	return result774
}

func (p *Parser) parse_epoch() *pb.Epoch {
	span_start777 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("epoch")
	var _t1504 []*pb.Write
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("writes", 1)) {
		_t1505 := p.parse_epoch_writes()
		_t1504 = _t1505
	}
	epoch_writes775 := _t1504
	var _t1506 []*pb.Read
	if p.matchLookaheadLiteral("(", 0) {
		_t1507 := p.parse_epoch_reads()
		_t1506 = _t1507
	}
	epoch_reads776 := _t1506
	p.consumeLiteral(")")
	_t1508 := epoch_writes775
	if epoch_writes775 == nil {
		_t1508 = []*pb.Write{}
	}
	_t1509 := epoch_reads776
	if epoch_reads776 == nil {
		_t1509 = []*pb.Read{}
	}
	_t1510 := &pb.Epoch{Writes: _t1508, Reads: _t1509}
	result778 := _t1510
	p.recordSpan(int(span_start777), "Epoch")
	return result778
}

func (p *Parser) parse_epoch_writes() []*pb.Write {
	p.consumeLiteral("(")
	p.consumeLiteral("writes")
	xs779 := []*pb.Write{}
	cond780 := p.matchLookaheadLiteral("(", 0)
	for cond780 {
		_t1511 := p.parse_write()
		item781 := _t1511
		xs779 = append(xs779, item781)
		cond780 = p.matchLookaheadLiteral("(", 0)
	}
	writes782 := xs779
	p.consumeLiteral(")")
	return writes782
}

func (p *Parser) parse_write() *pb.Write {
	span_start788 := int64(p.spanStart())
	var _t1512 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t1513 int64
		if p.matchLookaheadLiteral("undefine", 1) {
			_t1513 = 1
		} else {
			var _t1514 int64
			if p.matchLookaheadLiteral("snapshot", 1) {
				_t1514 = 3
			} else {
				var _t1515 int64
				if p.matchLookaheadLiteral("define", 1) {
					_t1515 = 0
				} else {
					var _t1516 int64
					if p.matchLookaheadLiteral("context", 1) {
						_t1516 = 2
					} else {
						_t1516 = -1
					}
					_t1515 = _t1516
				}
				_t1514 = _t1515
			}
			_t1513 = _t1514
		}
		_t1512 = _t1513
	} else {
		_t1512 = -1
	}
	prediction783 := _t1512
	var _t1517 *pb.Write
	if prediction783 == 3 {
		_t1518 := p.parse_snapshot()
		snapshot787 := _t1518
		_t1519 := &pb.Write{}
		_t1519.WriteType = &pb.Write_Snapshot{Snapshot: snapshot787}
		_t1517 = _t1519
	} else {
		var _t1520 *pb.Write
		if prediction783 == 2 {
			_t1521 := p.parse_context()
			context786 := _t1521
			_t1522 := &pb.Write{}
			_t1522.WriteType = &pb.Write_Context{Context: context786}
			_t1520 = _t1522
		} else {
			var _t1523 *pb.Write
			if prediction783 == 1 {
				_t1524 := p.parse_undefine()
				undefine785 := _t1524
				_t1525 := &pb.Write{}
				_t1525.WriteType = &pb.Write_Undefine{Undefine: undefine785}
				_t1523 = _t1525
			} else {
				var _t1526 *pb.Write
				if prediction783 == 0 {
					_t1527 := p.parse_define()
					define784 := _t1527
					_t1528 := &pb.Write{}
					_t1528.WriteType = &pb.Write_Define{Define: define784}
					_t1526 = _t1528
				} else {
					panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in write", p.lookahead(0).Type, p.lookahead(0).Value)})
				}
				_t1523 = _t1526
			}
			_t1520 = _t1523
		}
		_t1517 = _t1520
	}
	result789 := _t1517
	p.recordSpan(int(span_start788), "Write")
	return result789
}

func (p *Parser) parse_define() *pb.Define {
	span_start791 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("define")
	_t1529 := p.parse_fragment()
	fragment790 := _t1529
	p.consumeLiteral(")")
	_t1530 := &pb.Define{Fragment: fragment790}
	result792 := _t1530
	p.recordSpan(int(span_start791), "Define")
	return result792
}

func (p *Parser) parse_fragment() *pb.Fragment {
	span_start798 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("fragment")
	_t1531 := p.parse_new_fragment_id()
	new_fragment_id793 := _t1531
	xs794 := []*pb.Declaration{}
	cond795 := p.matchLookaheadLiteral("(", 0)
	for cond795 {
		_t1532 := p.parse_declaration()
		item796 := _t1532
		xs794 = append(xs794, item796)
		cond795 = p.matchLookaheadLiteral("(", 0)
	}
	declarations797 := xs794
	p.consumeLiteral(")")
	result799 := p.constructFragment(new_fragment_id793, declarations797)
	p.recordSpan(int(span_start798), "Fragment")
	return result799
}

func (p *Parser) parse_new_fragment_id() *pb.FragmentId {
	span_start801 := int64(p.spanStart())
	_t1533 := p.parse_fragment_id()
	fragment_id800 := _t1533
	p.startFragment(fragment_id800)
	result802 := fragment_id800
	p.recordSpan(int(span_start801), "FragmentId")
	return result802
}

func (p *Parser) parse_declaration() *pb.Declaration {
	span_start808 := int64(p.spanStart())
	var _t1534 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t1535 int64
		if p.matchLookaheadLiteral("iceberg_data", 1) {
			_t1535 = 3
		} else {
			var _t1536 int64
			if p.matchLookaheadLiteral("functional_dependency", 1) {
				_t1536 = 2
			} else {
				var _t1537 int64
				if p.matchLookaheadLiteral("edb", 1) {
					_t1537 = 3
				} else {
					var _t1538 int64
					if p.matchLookaheadLiteral("def", 1) {
						_t1538 = 0
					} else {
						var _t1539 int64
						if p.matchLookaheadLiteral("csv_data", 1) {
							_t1539 = 3
						} else {
							var _t1540 int64
							if p.matchLookaheadLiteral("betree_relation", 1) {
								_t1540 = 3
							} else {
								var _t1541 int64
								if p.matchLookaheadLiteral("algorithm", 1) {
									_t1541 = 1
								} else {
									_t1541 = -1
								}
								_t1540 = _t1541
							}
							_t1539 = _t1540
						}
						_t1538 = _t1539
					}
					_t1537 = _t1538
				}
				_t1536 = _t1537
			}
			_t1535 = _t1536
		}
		_t1534 = _t1535
	} else {
		_t1534 = -1
	}
	prediction803 := _t1534
	var _t1542 *pb.Declaration
	if prediction803 == 3 {
		_t1543 := p.parse_data()
		data807 := _t1543
		_t1544 := &pb.Declaration{}
		_t1544.DeclarationType = &pb.Declaration_Data{Data: data807}
		_t1542 = _t1544
	} else {
		var _t1545 *pb.Declaration
		if prediction803 == 2 {
			_t1546 := p.parse_constraint()
			constraint806 := _t1546
			_t1547 := &pb.Declaration{}
			_t1547.DeclarationType = &pb.Declaration_Constraint{Constraint: constraint806}
			_t1545 = _t1547
		} else {
			var _t1548 *pb.Declaration
			if prediction803 == 1 {
				_t1549 := p.parse_algorithm()
				algorithm805 := _t1549
				_t1550 := &pb.Declaration{}
				_t1550.DeclarationType = &pb.Declaration_Algorithm{Algorithm: algorithm805}
				_t1548 = _t1550
			} else {
				var _t1551 *pb.Declaration
				if prediction803 == 0 {
					_t1552 := p.parse_def()
					def804 := _t1552
					_t1553 := &pb.Declaration{}
					_t1553.DeclarationType = &pb.Declaration_Def{Def: def804}
					_t1551 = _t1553
				} else {
					panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in declaration", p.lookahead(0).Type, p.lookahead(0).Value)})
				}
				_t1548 = _t1551
			}
			_t1545 = _t1548
		}
		_t1542 = _t1545
	}
	result809 := _t1542
	p.recordSpan(int(span_start808), "Declaration")
	return result809
}

func (p *Parser) parse_def() *pb.Def {
	span_start813 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("def")
	_t1554 := p.parse_relation_id()
	relation_id810 := _t1554
	_t1555 := p.parse_abstraction()
	abstraction811 := _t1555
	var _t1556 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t1557 := p.parse_attrs()
		_t1556 = _t1557
	}
	attrs812 := _t1556
	p.consumeLiteral(")")
	_t1558 := attrs812
	if attrs812 == nil {
		_t1558 = []*pb.Attribute{}
	}
	_t1559 := &pb.Def{Name: relation_id810, Body: abstraction811, Attrs: _t1558}
	result814 := _t1559
	p.recordSpan(int(span_start813), "Def")
	return result814
}

func (p *Parser) parse_relation_id() *pb.RelationId {
	span_start818 := int64(p.spanStart())
	var _t1560 int64
	if p.matchLookaheadLiteral(":", 0) {
		_t1560 = 0
	} else {
		var _t1561 int64
		if p.matchLookaheadTerminal("UINT128", 0) {
			_t1561 = 1
		} else {
			_t1561 = -1
		}
		_t1560 = _t1561
	}
	prediction815 := _t1560
	var _t1562 *pb.RelationId
	if prediction815 == 1 {
		uint128817 := p.consumeTerminal("UINT128").Value.uint128
		_ = uint128817
		_t1562 = &pb.RelationId{IdLow: uint128817.Low, IdHigh: uint128817.High}
	} else {
		var _t1563 *pb.RelationId
		if prediction815 == 0 {
			p.consumeLiteral(":")
			symbol816 := p.consumeTerminal("SYMBOL").Value.str
			_t1563 = p.relationIdFromString(symbol816)
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in relation_id", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t1562 = _t1563
	}
	result819 := _t1562
	p.recordSpan(int(span_start818), "RelationId")
	return result819
}

func (p *Parser) parse_abstraction() *pb.Abstraction {
	span_start822 := int64(p.spanStart())
	p.consumeLiteral("(")
	_t1564 := p.parse_bindings()
	bindings820 := _t1564
	_t1565 := p.parse_formula()
	formula821 := _t1565
	p.consumeLiteral(")")
	_t1566 := &pb.Abstraction{Vars: listConcat(bindings820[0].([]*pb.Binding), bindings820[1].([]*pb.Binding)), Value: formula821}
	result823 := _t1566
	p.recordSpan(int(span_start822), "Abstraction")
	return result823
}

func (p *Parser) parse_bindings() []interface{} {
	p.consumeLiteral("[")
	xs824 := []*pb.Binding{}
	cond825 := p.matchLookaheadTerminal("SYMBOL", 0)
	for cond825 {
		_t1567 := p.parse_binding()
		item826 := _t1567
		xs824 = append(xs824, item826)
		cond825 = p.matchLookaheadTerminal("SYMBOL", 0)
	}
	bindings827 := xs824
	var _t1568 []*pb.Binding
	if p.matchLookaheadLiteral("|", 0) {
		_t1569 := p.parse_value_bindings()
		_t1568 = _t1569
	}
	value_bindings828 := _t1568
	p.consumeLiteral("]")
	_t1570 := value_bindings828
	if value_bindings828 == nil {
		_t1570 = []*pb.Binding{}
	}
	return []interface{}{bindings827, _t1570}
}

func (p *Parser) parse_binding() *pb.Binding {
	span_start831 := int64(p.spanStart())
	symbol829 := p.consumeTerminal("SYMBOL").Value.str
	p.consumeLiteral("::")
	_t1571 := p.parse_type()
	type830 := _t1571
	_t1572 := &pb.Var{Name: symbol829}
	_t1573 := &pb.Binding{Var: _t1572, Type: type830}
	result832 := _t1573
	p.recordSpan(int(span_start831), "Binding")
	return result832
}

func (p *Parser) parse_type() *pb.Type {
	span_start849 := int64(p.spanStart())
	var _t1574 int64
	if p.matchLookaheadLiteral("UNKNOWN", 0) {
		_t1574 = 0
	} else {
		var _t1575 int64
		if p.matchLookaheadLiteral("UINT32", 0) {
			_t1575 = 13
		} else {
			var _t1576 int64
			if p.matchLookaheadLiteral("UINT128", 0) {
				_t1576 = 4
			} else {
				var _t1577 int64
				if p.matchLookaheadLiteral("STRING", 0) {
					_t1577 = 1
				} else {
					var _t1578 int64
					if p.matchLookaheadLiteral("MISSING", 0) {
						_t1578 = 8
					} else {
						var _t1579 int64
						if p.matchLookaheadLiteral("INT32", 0) {
							_t1579 = 11
						} else {
							var _t1580 int64
							if p.matchLookaheadLiteral("INT128", 0) {
								_t1580 = 5
							} else {
								var _t1581 int64
								if p.matchLookaheadLiteral("INT", 0) {
									_t1581 = 2
								} else {
									var _t1582 int64
									if p.matchLookaheadLiteral("FLOAT32", 0) {
										_t1582 = 12
									} else {
										var _t1583 int64
										if p.matchLookaheadLiteral("FLOAT", 0) {
											_t1583 = 3
										} else {
											var _t1584 int64
											if p.matchLookaheadLiteral("DATETIME", 0) {
												_t1584 = 7
											} else {
												var _t1585 int64
												if p.matchLookaheadLiteral("DATE", 0) {
													_t1585 = 6
												} else {
													var _t1586 int64
													if p.matchLookaheadLiteral("BOOLEAN", 0) {
														_t1586 = 10
													} else {
														var _t1587 int64
														if p.matchLookaheadLiteral("(", 0) {
															var _t1588 int64
															if p.matchLookaheadLiteral("FIXED", 1) {
																_t1588 = 14
															} else {
																var _t1589 int64
																if p.matchLookaheadLiteral("DECIMAL", 1) {
																	_t1589 = 9
																} else {
																	_t1589 = -1
																}
																_t1588 = _t1589
															}
															_t1587 = _t1588
														} else {
															_t1587 = -1
														}
														_t1586 = _t1587
													}
													_t1585 = _t1586
												}
												_t1584 = _t1585
											}
											_t1583 = _t1584
										}
										_t1582 = _t1583
									}
									_t1581 = _t1582
								}
								_t1580 = _t1581
							}
							_t1579 = _t1580
						}
						_t1578 = _t1579
					}
					_t1577 = _t1578
				}
				_t1576 = _t1577
			}
			_t1575 = _t1576
		}
		_t1574 = _t1575
	}
	prediction833 := _t1574
	var _t1590 *pb.Type
	if prediction833 == 14 {
		_t1591 := p.parse_fixed_type()
		fixed_type848 := _t1591
		_t1592 := &pb.Type{}
		_t1592.Type = &pb.Type_FixedType{FixedType: fixed_type848}
		_t1590 = _t1592
	} else {
		var _t1593 *pb.Type
		if prediction833 == 13 {
			_t1594 := p.parse_uint32_type()
			uint32_type847 := _t1594
			_t1595 := &pb.Type{}
			_t1595.Type = &pb.Type_Uint32Type{Uint32Type: uint32_type847}
			_t1593 = _t1595
		} else {
			var _t1596 *pb.Type
			if prediction833 == 12 {
				_t1597 := p.parse_float32_type()
				float32_type846 := _t1597
				_t1598 := &pb.Type{}
				_t1598.Type = &pb.Type_Float32Type{Float32Type: float32_type846}
				_t1596 = _t1598
			} else {
				var _t1599 *pb.Type
				if prediction833 == 11 {
					_t1600 := p.parse_int32_type()
					int32_type845 := _t1600
					_t1601 := &pb.Type{}
					_t1601.Type = &pb.Type_Int32Type{Int32Type: int32_type845}
					_t1599 = _t1601
				} else {
					var _t1602 *pb.Type
					if prediction833 == 10 {
						_t1603 := p.parse_boolean_type()
						boolean_type844 := _t1603
						_t1604 := &pb.Type{}
						_t1604.Type = &pb.Type_BooleanType{BooleanType: boolean_type844}
						_t1602 = _t1604
					} else {
						var _t1605 *pb.Type
						if prediction833 == 9 {
							_t1606 := p.parse_decimal_type()
							decimal_type843 := _t1606
							_t1607 := &pb.Type{}
							_t1607.Type = &pb.Type_DecimalType{DecimalType: decimal_type843}
							_t1605 = _t1607
						} else {
							var _t1608 *pb.Type
							if prediction833 == 8 {
								_t1609 := p.parse_missing_type()
								missing_type842 := _t1609
								_t1610 := &pb.Type{}
								_t1610.Type = &pb.Type_MissingType{MissingType: missing_type842}
								_t1608 = _t1610
							} else {
								var _t1611 *pb.Type
								if prediction833 == 7 {
									_t1612 := p.parse_datetime_type()
									datetime_type841 := _t1612
									_t1613 := &pb.Type{}
									_t1613.Type = &pb.Type_DatetimeType{DatetimeType: datetime_type841}
									_t1611 = _t1613
								} else {
									var _t1614 *pb.Type
									if prediction833 == 6 {
										_t1615 := p.parse_date_type()
										date_type840 := _t1615
										_t1616 := &pb.Type{}
										_t1616.Type = &pb.Type_DateType{DateType: date_type840}
										_t1614 = _t1616
									} else {
										var _t1617 *pb.Type
										if prediction833 == 5 {
											_t1618 := p.parse_int128_type()
											int128_type839 := _t1618
											_t1619 := &pb.Type{}
											_t1619.Type = &pb.Type_Int128Type{Int128Type: int128_type839}
											_t1617 = _t1619
										} else {
											var _t1620 *pb.Type
											if prediction833 == 4 {
												_t1621 := p.parse_uint128_type()
												uint128_type838 := _t1621
												_t1622 := &pb.Type{}
												_t1622.Type = &pb.Type_Uint128Type{Uint128Type: uint128_type838}
												_t1620 = _t1622
											} else {
												var _t1623 *pb.Type
												if prediction833 == 3 {
													_t1624 := p.parse_float_type()
													float_type837 := _t1624
													_t1625 := &pb.Type{}
													_t1625.Type = &pb.Type_FloatType{FloatType: float_type837}
													_t1623 = _t1625
												} else {
													var _t1626 *pb.Type
													if prediction833 == 2 {
														_t1627 := p.parse_int_type()
														int_type836 := _t1627
														_t1628 := &pb.Type{}
														_t1628.Type = &pb.Type_IntType{IntType: int_type836}
														_t1626 = _t1628
													} else {
														var _t1629 *pb.Type
														if prediction833 == 1 {
															_t1630 := p.parse_string_type()
															string_type835 := _t1630
															_t1631 := &pb.Type{}
															_t1631.Type = &pb.Type_StringType{StringType: string_type835}
															_t1629 = _t1631
														} else {
															var _t1632 *pb.Type
															if prediction833 == 0 {
																_t1633 := p.parse_unspecified_type()
																unspecified_type834 := _t1633
																_t1634 := &pb.Type{}
																_t1634.Type = &pb.Type_UnspecifiedType{UnspecifiedType: unspecified_type834}
																_t1632 = _t1634
															} else {
																panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in type", p.lookahead(0).Type, p.lookahead(0).Value)})
															}
															_t1629 = _t1632
														}
														_t1626 = _t1629
													}
													_t1623 = _t1626
												}
												_t1620 = _t1623
											}
											_t1617 = _t1620
										}
										_t1614 = _t1617
									}
									_t1611 = _t1614
								}
								_t1608 = _t1611
							}
							_t1605 = _t1608
						}
						_t1602 = _t1605
					}
					_t1599 = _t1602
				}
				_t1596 = _t1599
			}
			_t1593 = _t1596
		}
		_t1590 = _t1593
	}
	result850 := _t1590
	p.recordSpan(int(span_start849), "Type")
	return result850
}

func (p *Parser) parse_unspecified_type() *pb.UnspecifiedType {
	span_start851 := int64(p.spanStart())
	p.consumeLiteral("UNKNOWN")
	_t1635 := &pb.UnspecifiedType{}
	result852 := _t1635
	p.recordSpan(int(span_start851), "UnspecifiedType")
	return result852
}

func (p *Parser) parse_string_type() *pb.StringType {
	span_start853 := int64(p.spanStart())
	p.consumeLiteral("STRING")
	_t1636 := &pb.StringType{}
	result854 := _t1636
	p.recordSpan(int(span_start853), "StringType")
	return result854
}

func (p *Parser) parse_int_type() *pb.IntType {
	span_start855 := int64(p.spanStart())
	p.consumeLiteral("INT")
	_t1637 := &pb.IntType{}
	result856 := _t1637
	p.recordSpan(int(span_start855), "IntType")
	return result856
}

func (p *Parser) parse_float_type() *pb.FloatType {
	span_start857 := int64(p.spanStart())
	p.consumeLiteral("FLOAT")
	_t1638 := &pb.FloatType{}
	result858 := _t1638
	p.recordSpan(int(span_start857), "FloatType")
	return result858
}

func (p *Parser) parse_uint128_type() *pb.UInt128Type {
	span_start859 := int64(p.spanStart())
	p.consumeLiteral("UINT128")
	_t1639 := &pb.UInt128Type{}
	result860 := _t1639
	p.recordSpan(int(span_start859), "UInt128Type")
	return result860
}

func (p *Parser) parse_int128_type() *pb.Int128Type {
	span_start861 := int64(p.spanStart())
	p.consumeLiteral("INT128")
	_t1640 := &pb.Int128Type{}
	result862 := _t1640
	p.recordSpan(int(span_start861), "Int128Type")
	return result862
}

func (p *Parser) parse_date_type() *pb.DateType {
	span_start863 := int64(p.spanStart())
	p.consumeLiteral("DATE")
	_t1641 := &pb.DateType{}
	result864 := _t1641
	p.recordSpan(int(span_start863), "DateType")
	return result864
}

func (p *Parser) parse_datetime_type() *pb.DateTimeType {
	span_start865 := int64(p.spanStart())
	p.consumeLiteral("DATETIME")
	_t1642 := &pb.DateTimeType{}
	result866 := _t1642
	p.recordSpan(int(span_start865), "DateTimeType")
	return result866
}

func (p *Parser) parse_missing_type() *pb.MissingType {
	span_start867 := int64(p.spanStart())
	p.consumeLiteral("MISSING")
	_t1643 := &pb.MissingType{}
	result868 := _t1643
	p.recordSpan(int(span_start867), "MissingType")
	return result868
}

func (p *Parser) parse_decimal_type() *pb.DecimalType {
	span_start871 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("DECIMAL")
	int869 := p.consumeTerminal("INT").Value.i64
	int_3870 := p.consumeTerminal("INT").Value.i64
	p.consumeLiteral(")")
	_t1644 := &pb.DecimalType{Precision: int32(int869), Scale: int32(int_3870)}
	result872 := _t1644
	p.recordSpan(int(span_start871), "DecimalType")
	return result872
}

func (p *Parser) parse_boolean_type() *pb.BooleanType {
	span_start873 := int64(p.spanStart())
	p.consumeLiteral("BOOLEAN")
	_t1645 := &pb.BooleanType{}
	result874 := _t1645
	p.recordSpan(int(span_start873), "BooleanType")
	return result874
}

func (p *Parser) parse_int32_type() *pb.Int32Type {
	span_start875 := int64(p.spanStart())
	p.consumeLiteral("INT32")
	_t1646 := &pb.Int32Type{}
	result876 := _t1646
	p.recordSpan(int(span_start875), "Int32Type")
	return result876
}

func (p *Parser) parse_float32_type() *pb.Float32Type {
	span_start877 := int64(p.spanStart())
	p.consumeLiteral("FLOAT32")
	_t1647 := &pb.Float32Type{}
	result878 := _t1647
	p.recordSpan(int(span_start877), "Float32Type")
	return result878
}

func (p *Parser) parse_uint32_type() *pb.UInt32Type {
	span_start879 := int64(p.spanStart())
	p.consumeLiteral("UINT32")
	_t1648 := &pb.UInt32Type{}
	result880 := _t1648
	p.recordSpan(int(span_start879), "UInt32Type")
	return result880
}

func (p *Parser) parse_fixed_type() *pb.FixedType {
	span_start882 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("FIXED")
	int881 := p.consumeTerminal("INT").Value.i64
	p.consumeLiteral(")")
	_t1649 := &pb.FixedType{Length: int32(int881)}
	result883 := _t1649
	p.recordSpan(int(span_start882), "FixedType")
	return result883
}

func (p *Parser) parse_value_bindings() []*pb.Binding {
	p.consumeLiteral("|")
	xs884 := []*pb.Binding{}
	cond885 := p.matchLookaheadTerminal("SYMBOL", 0)
	for cond885 {
		_t1650 := p.parse_binding()
		item886 := _t1650
		xs884 = append(xs884, item886)
		cond885 = p.matchLookaheadTerminal("SYMBOL", 0)
	}
	bindings887 := xs884
	return bindings887
}

func (p *Parser) parse_formula() *pb.Formula {
	span_start902 := int64(p.spanStart())
	var _t1651 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t1652 int64
		if p.matchLookaheadLiteral("true", 1) {
			_t1652 = 0
		} else {
			var _t1653 int64
			if p.matchLookaheadLiteral("relatom", 1) {
				_t1653 = 11
			} else {
				var _t1654 int64
				if p.matchLookaheadLiteral("reduce", 1) {
					_t1654 = 3
				} else {
					var _t1655 int64
					if p.matchLookaheadLiteral("primitive", 1) {
						_t1655 = 10
					} else {
						var _t1656 int64
						if p.matchLookaheadLiteral("pragma", 1) {
							_t1656 = 9
						} else {
							var _t1657 int64
							if p.matchLookaheadLiteral("or", 1) {
								_t1657 = 5
							} else {
								var _t1658 int64
								if p.matchLookaheadLiteral("not", 1) {
									_t1658 = 6
								} else {
									var _t1659 int64
									if p.matchLookaheadLiteral("ffi", 1) {
										_t1659 = 7
									} else {
										var _t1660 int64
										if p.matchLookaheadLiteral("false", 1) {
											_t1660 = 1
										} else {
											var _t1661 int64
											if p.matchLookaheadLiteral("exists", 1) {
												_t1661 = 2
											} else {
												var _t1662 int64
												if p.matchLookaheadLiteral("cast", 1) {
													_t1662 = 12
												} else {
													var _t1663 int64
													if p.matchLookaheadLiteral("atom", 1) {
														_t1663 = 8
													} else {
														var _t1664 int64
														if p.matchLookaheadLiteral("and", 1) {
															_t1664 = 4
														} else {
															var _t1665 int64
															if p.matchLookaheadLiteral(">=", 1) {
																_t1665 = 10
															} else {
																var _t1666 int64
																if p.matchLookaheadLiteral(">", 1) {
																	_t1666 = 10
																} else {
																	var _t1667 int64
																	if p.matchLookaheadLiteral("=", 1) {
																		_t1667 = 10
																	} else {
																		var _t1668 int64
																		if p.matchLookaheadLiteral("<=", 1) {
																			_t1668 = 10
																		} else {
																			var _t1669 int64
																			if p.matchLookaheadLiteral("<", 1) {
																				_t1669 = 10
																			} else {
																				var _t1670 int64
																				if p.matchLookaheadLiteral("/", 1) {
																					_t1670 = 10
																				} else {
																					var _t1671 int64
																					if p.matchLookaheadLiteral("-", 1) {
																						_t1671 = 10
																					} else {
																						var _t1672 int64
																						if p.matchLookaheadLiteral("+", 1) {
																							_t1672 = 10
																						} else {
																							var _t1673 int64
																							if p.matchLookaheadLiteral("*", 1) {
																								_t1673 = 10
																							} else {
																								_t1673 = -1
																							}
																							_t1672 = _t1673
																						}
																						_t1671 = _t1672
																					}
																					_t1670 = _t1671
																				}
																				_t1669 = _t1670
																			}
																			_t1668 = _t1669
																		}
																		_t1667 = _t1668
																	}
																	_t1666 = _t1667
																}
																_t1665 = _t1666
															}
															_t1664 = _t1665
														}
														_t1663 = _t1664
													}
													_t1662 = _t1663
												}
												_t1661 = _t1662
											}
											_t1660 = _t1661
										}
										_t1659 = _t1660
									}
									_t1658 = _t1659
								}
								_t1657 = _t1658
							}
							_t1656 = _t1657
						}
						_t1655 = _t1656
					}
					_t1654 = _t1655
				}
				_t1653 = _t1654
			}
			_t1652 = _t1653
		}
		_t1651 = _t1652
	} else {
		_t1651 = -1
	}
	prediction888 := _t1651
	var _t1674 *pb.Formula
	if prediction888 == 12 {
		_t1675 := p.parse_cast()
		cast901 := _t1675
		_t1676 := &pb.Formula{}
		_t1676.FormulaType = &pb.Formula_Cast{Cast: cast901}
		_t1674 = _t1676
	} else {
		var _t1677 *pb.Formula
		if prediction888 == 11 {
			_t1678 := p.parse_rel_atom()
			rel_atom900 := _t1678
			_t1679 := &pb.Formula{}
			_t1679.FormulaType = &pb.Formula_RelAtom{RelAtom: rel_atom900}
			_t1677 = _t1679
		} else {
			var _t1680 *pb.Formula
			if prediction888 == 10 {
				_t1681 := p.parse_primitive()
				primitive899 := _t1681
				_t1682 := &pb.Formula{}
				_t1682.FormulaType = &pb.Formula_Primitive{Primitive: primitive899}
				_t1680 = _t1682
			} else {
				var _t1683 *pb.Formula
				if prediction888 == 9 {
					_t1684 := p.parse_pragma()
					pragma898 := _t1684
					_t1685 := &pb.Formula{}
					_t1685.FormulaType = &pb.Formula_Pragma{Pragma: pragma898}
					_t1683 = _t1685
				} else {
					var _t1686 *pb.Formula
					if prediction888 == 8 {
						_t1687 := p.parse_atom()
						atom897 := _t1687
						_t1688 := &pb.Formula{}
						_t1688.FormulaType = &pb.Formula_Atom{Atom: atom897}
						_t1686 = _t1688
					} else {
						var _t1689 *pb.Formula
						if prediction888 == 7 {
							_t1690 := p.parse_ffi()
							ffi896 := _t1690
							_t1691 := &pb.Formula{}
							_t1691.FormulaType = &pb.Formula_Ffi{Ffi: ffi896}
							_t1689 = _t1691
						} else {
							var _t1692 *pb.Formula
							if prediction888 == 6 {
								_t1693 := p.parse_not()
								not895 := _t1693
								_t1694 := &pb.Formula{}
								_t1694.FormulaType = &pb.Formula_Not{Not: not895}
								_t1692 = _t1694
							} else {
								var _t1695 *pb.Formula
								if prediction888 == 5 {
									_t1696 := p.parse_disjunction()
									disjunction894 := _t1696
									_t1697 := &pb.Formula{}
									_t1697.FormulaType = &pb.Formula_Disjunction{Disjunction: disjunction894}
									_t1695 = _t1697
								} else {
									var _t1698 *pb.Formula
									if prediction888 == 4 {
										_t1699 := p.parse_conjunction()
										conjunction893 := _t1699
										_t1700 := &pb.Formula{}
										_t1700.FormulaType = &pb.Formula_Conjunction{Conjunction: conjunction893}
										_t1698 = _t1700
									} else {
										var _t1701 *pb.Formula
										if prediction888 == 3 {
											_t1702 := p.parse_reduce()
											reduce892 := _t1702
											_t1703 := &pb.Formula{}
											_t1703.FormulaType = &pb.Formula_Reduce{Reduce: reduce892}
											_t1701 = _t1703
										} else {
											var _t1704 *pb.Formula
											if prediction888 == 2 {
												_t1705 := p.parse_exists()
												exists891 := _t1705
												_t1706 := &pb.Formula{}
												_t1706.FormulaType = &pb.Formula_Exists{Exists: exists891}
												_t1704 = _t1706
											} else {
												var _t1707 *pb.Formula
												if prediction888 == 1 {
													_t1708 := p.parse_false()
													false890 := _t1708
													_t1709 := &pb.Formula{}
													_t1709.FormulaType = &pb.Formula_Disjunction{Disjunction: false890}
													_t1707 = _t1709
												} else {
													var _t1710 *pb.Formula
													if prediction888 == 0 {
														_t1711 := p.parse_true()
														true889 := _t1711
														_t1712 := &pb.Formula{}
														_t1712.FormulaType = &pb.Formula_Conjunction{Conjunction: true889}
														_t1710 = _t1712
													} else {
														panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in formula", p.lookahead(0).Type, p.lookahead(0).Value)})
													}
													_t1707 = _t1710
												}
												_t1704 = _t1707
											}
											_t1701 = _t1704
										}
										_t1698 = _t1701
									}
									_t1695 = _t1698
								}
								_t1692 = _t1695
							}
							_t1689 = _t1692
						}
						_t1686 = _t1689
					}
					_t1683 = _t1686
				}
				_t1680 = _t1683
			}
			_t1677 = _t1680
		}
		_t1674 = _t1677
	}
	result903 := _t1674
	p.recordSpan(int(span_start902), "Formula")
	return result903
}

func (p *Parser) parse_true() *pb.Conjunction {
	span_start904 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("true")
	p.consumeLiteral(")")
	_t1713 := &pb.Conjunction{Args: []*pb.Formula{}}
	result905 := _t1713
	p.recordSpan(int(span_start904), "Conjunction")
	return result905
}

func (p *Parser) parse_false() *pb.Disjunction {
	span_start906 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("false")
	p.consumeLiteral(")")
	_t1714 := &pb.Disjunction{Args: []*pb.Formula{}}
	result907 := _t1714
	p.recordSpan(int(span_start906), "Disjunction")
	return result907
}

func (p *Parser) parse_exists() *pb.Exists {
	span_start910 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("exists")
	_t1715 := p.parse_bindings()
	bindings908 := _t1715
	_t1716 := p.parse_formula()
	formula909 := _t1716
	p.consumeLiteral(")")
	_t1717 := &pb.Abstraction{Vars: listConcat(bindings908[0].([]*pb.Binding), bindings908[1].([]*pb.Binding)), Value: formula909}
	_t1718 := &pb.Exists{Body: _t1717}
	result911 := _t1718
	p.recordSpan(int(span_start910), "Exists")
	return result911
}

func (p *Parser) parse_reduce() *pb.Reduce {
	span_start915 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("reduce")
	_t1719 := p.parse_abstraction()
	abstraction912 := _t1719
	_t1720 := p.parse_abstraction()
	abstraction_3913 := _t1720
	_t1721 := p.parse_terms()
	terms914 := _t1721
	p.consumeLiteral(")")
	_t1722 := &pb.Reduce{Op: abstraction912, Body: abstraction_3913, Terms: terms914}
	result916 := _t1722
	p.recordSpan(int(span_start915), "Reduce")
	return result916
}

func (p *Parser) parse_terms() []*pb.Term {
	p.consumeLiteral("(")
	p.consumeLiteral("terms")
	xs917 := []*pb.Term{}
	cond918 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	for cond918 {
		_t1723 := p.parse_term()
		item919 := _t1723
		xs917 = append(xs917, item919)
		cond918 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	}
	terms920 := xs917
	p.consumeLiteral(")")
	return terms920
}

func (p *Parser) parse_term() *pb.Term {
	span_start924 := int64(p.spanStart())
	var _t1724 int64
	if p.matchLookaheadLiteral("true", 0) {
		_t1724 = 1
	} else {
		var _t1725 int64
		if p.matchLookaheadLiteral("missing", 0) {
			_t1725 = 1
		} else {
			var _t1726 int64
			if p.matchLookaheadLiteral("false", 0) {
				_t1726 = 1
			} else {
				var _t1727 int64
				if p.matchLookaheadLiteral("(", 0) {
					_t1727 = 1
				} else {
					var _t1728 int64
					if p.matchLookaheadTerminal("SYMBOL", 0) {
						_t1728 = 0
					} else {
						var _t1729 int64
						if p.matchLookaheadTerminal("UINT32", 0) {
							_t1729 = 1
						} else {
							var _t1730 int64
							if p.matchLookaheadTerminal("UINT128", 0) {
								_t1730 = 1
							} else {
								var _t1731 int64
								if p.matchLookaheadTerminal("STRING", 0) {
									_t1731 = 1
								} else {
									var _t1732 int64
									if p.matchLookaheadTerminal("INT32", 0) {
										_t1732 = 1
									} else {
										var _t1733 int64
										if p.matchLookaheadTerminal("INT128", 0) {
											_t1733 = 1
										} else {
											var _t1734 int64
											if p.matchLookaheadTerminal("INT", 0) {
												_t1734 = 1
											} else {
												var _t1735 int64
												if p.matchLookaheadTerminal("FLOAT32", 0) {
													_t1735 = 1
												} else {
													var _t1736 int64
													if p.matchLookaheadTerminal("FLOAT", 0) {
														_t1736 = 1
													} else {
														var _t1737 int64
														if p.matchLookaheadTerminal("DECIMAL", 0) {
															_t1737 = 1
														} else {
															_t1737 = -1
														}
														_t1736 = _t1737
													}
													_t1735 = _t1736
												}
												_t1734 = _t1735
											}
											_t1733 = _t1734
										}
										_t1732 = _t1733
									}
									_t1731 = _t1732
								}
								_t1730 = _t1731
							}
							_t1729 = _t1730
						}
						_t1728 = _t1729
					}
					_t1727 = _t1728
				}
				_t1726 = _t1727
			}
			_t1725 = _t1726
		}
		_t1724 = _t1725
	}
	prediction921 := _t1724
	var _t1738 *pb.Term
	if prediction921 == 1 {
		_t1739 := p.parse_value()
		value923 := _t1739
		_t1740 := &pb.Term{}
		_t1740.TermType = &pb.Term_Constant{Constant: value923}
		_t1738 = _t1740
	} else {
		var _t1741 *pb.Term
		if prediction921 == 0 {
			_t1742 := p.parse_var()
			var922 := _t1742
			_t1743 := &pb.Term{}
			_t1743.TermType = &pb.Term_Var{Var: var922}
			_t1741 = _t1743
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in term", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t1738 = _t1741
	}
	result925 := _t1738
	p.recordSpan(int(span_start924), "Term")
	return result925
}

func (p *Parser) parse_var() *pb.Var {
	span_start927 := int64(p.spanStart())
	symbol926 := p.consumeTerminal("SYMBOL").Value.str
	_t1744 := &pb.Var{Name: symbol926}
	result928 := _t1744
	p.recordSpan(int(span_start927), "Var")
	return result928
}

func (p *Parser) parse_value() *pb.Value {
	span_start942 := int64(p.spanStart())
	var _t1745 int64
	if p.matchLookaheadLiteral("true", 0) {
		_t1745 = 12
	} else {
		var _t1746 int64
		if p.matchLookaheadLiteral("missing", 0) {
			_t1746 = 11
		} else {
			var _t1747 int64
			if p.matchLookaheadLiteral("false", 0) {
				_t1747 = 12
			} else {
				var _t1748 int64
				if p.matchLookaheadLiteral("(", 0) {
					var _t1749 int64
					if p.matchLookaheadLiteral("datetime", 1) {
						_t1749 = 1
					} else {
						var _t1750 int64
						if p.matchLookaheadLiteral("date", 1) {
							_t1750 = 0
						} else {
							_t1750 = -1
						}
						_t1749 = _t1750
					}
					_t1748 = _t1749
				} else {
					var _t1751 int64
					if p.matchLookaheadTerminal("UINT32", 0) {
						_t1751 = 7
					} else {
						var _t1752 int64
						if p.matchLookaheadTerminal("UINT128", 0) {
							_t1752 = 8
						} else {
							var _t1753 int64
							if p.matchLookaheadTerminal("STRING", 0) {
								_t1753 = 2
							} else {
								var _t1754 int64
								if p.matchLookaheadTerminal("INT32", 0) {
									_t1754 = 3
								} else {
									var _t1755 int64
									if p.matchLookaheadTerminal("INT128", 0) {
										_t1755 = 9
									} else {
										var _t1756 int64
										if p.matchLookaheadTerminal("INT", 0) {
											_t1756 = 4
										} else {
											var _t1757 int64
											if p.matchLookaheadTerminal("FLOAT32", 0) {
												_t1757 = 5
											} else {
												var _t1758 int64
												if p.matchLookaheadTerminal("FLOAT", 0) {
													_t1758 = 6
												} else {
													var _t1759 int64
													if p.matchLookaheadTerminal("DECIMAL", 0) {
														_t1759 = 10
													} else {
														_t1759 = -1
													}
													_t1758 = _t1759
												}
												_t1757 = _t1758
											}
											_t1756 = _t1757
										}
										_t1755 = _t1756
									}
									_t1754 = _t1755
								}
								_t1753 = _t1754
							}
							_t1752 = _t1753
						}
						_t1751 = _t1752
					}
					_t1748 = _t1751
				}
				_t1747 = _t1748
			}
			_t1746 = _t1747
		}
		_t1745 = _t1746
	}
	prediction929 := _t1745
	var _t1760 *pb.Value
	if prediction929 == 12 {
		_t1761 := p.parse_boolean_value()
		boolean_value941 := _t1761
		_t1762 := &pb.Value{}
		_t1762.Value = &pb.Value_BooleanValue{BooleanValue: boolean_value941}
		_t1760 = _t1762
	} else {
		var _t1763 *pb.Value
		if prediction929 == 11 {
			p.consumeLiteral("missing")
			_t1764 := &pb.MissingValue{}
			_t1765 := &pb.Value{}
			_t1765.Value = &pb.Value_MissingValue{MissingValue: _t1764}
			_t1763 = _t1765
		} else {
			var _t1766 *pb.Value
			if prediction929 == 10 {
				formatted_decimal940 := p.consumeTerminal("DECIMAL").Value.decimal
				_t1767 := &pb.Value{}
				_t1767.Value = &pb.Value_DecimalValue{DecimalValue: formatted_decimal940}
				_t1766 = _t1767
			} else {
				var _t1768 *pb.Value
				if prediction929 == 9 {
					formatted_int128939 := p.consumeTerminal("INT128").Value.int128
					_t1769 := &pb.Value{}
					_t1769.Value = &pb.Value_Int128Value{Int128Value: formatted_int128939}
					_t1768 = _t1769
				} else {
					var _t1770 *pb.Value
					if prediction929 == 8 {
						formatted_uint128938 := p.consumeTerminal("UINT128").Value.uint128
						_t1771 := &pb.Value{}
						_t1771.Value = &pb.Value_Uint128Value{Uint128Value: formatted_uint128938}
						_t1770 = _t1771
					} else {
						var _t1772 *pb.Value
						if prediction929 == 7 {
							formatted_uint32937 := p.consumeTerminal("UINT32").Value.u32
							_t1773 := &pb.Value{}
							_t1773.Value = &pb.Value_Uint32Value{Uint32Value: formatted_uint32937}
							_t1772 = _t1773
						} else {
							var _t1774 *pb.Value
							if prediction929 == 6 {
								formatted_float936 := p.consumeTerminal("FLOAT").Value.f64
								_t1775 := &pb.Value{}
								_t1775.Value = &pb.Value_FloatValue{FloatValue: formatted_float936}
								_t1774 = _t1775
							} else {
								var _t1776 *pb.Value
								if prediction929 == 5 {
									formatted_float32935 := p.consumeTerminal("FLOAT32").Value.f32
									_t1777 := &pb.Value{}
									_t1777.Value = &pb.Value_Float32Value{Float32Value: formatted_float32935}
									_t1776 = _t1777
								} else {
									var _t1778 *pb.Value
									if prediction929 == 4 {
										formatted_int934 := p.consumeTerminal("INT").Value.i64
										_t1779 := &pb.Value{}
										_t1779.Value = &pb.Value_IntValue{IntValue: formatted_int934}
										_t1778 = _t1779
									} else {
										var _t1780 *pb.Value
										if prediction929 == 3 {
											formatted_int32933 := p.consumeTerminal("INT32").Value.i32
											_t1781 := &pb.Value{}
											_t1781.Value = &pb.Value_Int32Value{Int32Value: formatted_int32933}
											_t1780 = _t1781
										} else {
											var _t1782 *pb.Value
											if prediction929 == 2 {
												formatted_string932 := p.consumeTerminal("STRING").Value.str
												_t1783 := &pb.Value{}
												_t1783.Value = &pb.Value_StringValue{StringValue: formatted_string932}
												_t1782 = _t1783
											} else {
												var _t1784 *pb.Value
												if prediction929 == 1 {
													_t1785 := p.parse_datetime()
													datetime931 := _t1785
													_t1786 := &pb.Value{}
													_t1786.Value = &pb.Value_DatetimeValue{DatetimeValue: datetime931}
													_t1784 = _t1786
												} else {
													var _t1787 *pb.Value
													if prediction929 == 0 {
														_t1788 := p.parse_date()
														date930 := _t1788
														_t1789 := &pb.Value{}
														_t1789.Value = &pb.Value_DateValue{DateValue: date930}
														_t1787 = _t1789
													} else {
														panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in value", p.lookahead(0).Type, p.lookahead(0).Value)})
													}
													_t1784 = _t1787
												}
												_t1782 = _t1784
											}
											_t1780 = _t1782
										}
										_t1778 = _t1780
									}
									_t1776 = _t1778
								}
								_t1774 = _t1776
							}
							_t1772 = _t1774
						}
						_t1770 = _t1772
					}
					_t1768 = _t1770
				}
				_t1766 = _t1768
			}
			_t1763 = _t1766
		}
		_t1760 = _t1763
	}
	result943 := _t1760
	p.recordSpan(int(span_start942), "Value")
	return result943
}

func (p *Parser) parse_date() *pb.DateValue {
	span_start947 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("date")
	formatted_int944 := p.consumeTerminal("INT").Value.i64
	formatted_int_3945 := p.consumeTerminal("INT").Value.i64
	formatted_int_4946 := p.consumeTerminal("INT").Value.i64
	p.consumeLiteral(")")
	_t1790 := &pb.DateValue{Year: int32(formatted_int944), Month: int32(formatted_int_3945), Day: int32(formatted_int_4946)}
	result948 := _t1790
	p.recordSpan(int(span_start947), "DateValue")
	return result948
}

func (p *Parser) parse_datetime() *pb.DateTimeValue {
	span_start956 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("datetime")
	formatted_int949 := p.consumeTerminal("INT").Value.i64
	formatted_int_3950 := p.consumeTerminal("INT").Value.i64
	formatted_int_4951 := p.consumeTerminal("INT").Value.i64
	formatted_int_5952 := p.consumeTerminal("INT").Value.i64
	formatted_int_6953 := p.consumeTerminal("INT").Value.i64
	formatted_int_7954 := p.consumeTerminal("INT").Value.i64
	var _t1791 *int64
	if p.matchLookaheadTerminal("INT", 0) {
		_t1791 = ptr(p.consumeTerminal("INT").Value.i64)
	}
	formatted_int_8955 := _t1791
	p.consumeLiteral(")")
	_t1792 := &pb.DateTimeValue{Year: int32(formatted_int949), Month: int32(formatted_int_3950), Day: int32(formatted_int_4951), Hour: int32(formatted_int_5952), Minute: int32(formatted_int_6953), Second: int32(formatted_int_7954), Microsecond: int32(deref(formatted_int_8955, 0))}
	result957 := _t1792
	p.recordSpan(int(span_start956), "DateTimeValue")
	return result957
}

func (p *Parser) parse_conjunction() *pb.Conjunction {
	span_start962 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("and")
	xs958 := []*pb.Formula{}
	cond959 := p.matchLookaheadLiteral("(", 0)
	for cond959 {
		_t1793 := p.parse_formula()
		item960 := _t1793
		xs958 = append(xs958, item960)
		cond959 = p.matchLookaheadLiteral("(", 0)
	}
	formulas961 := xs958
	p.consumeLiteral(")")
	_t1794 := &pb.Conjunction{Args: formulas961}
	result963 := _t1794
	p.recordSpan(int(span_start962), "Conjunction")
	return result963
}

func (p *Parser) parse_disjunction() *pb.Disjunction {
	span_start968 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("or")
	xs964 := []*pb.Formula{}
	cond965 := p.matchLookaheadLiteral("(", 0)
	for cond965 {
		_t1795 := p.parse_formula()
		item966 := _t1795
		xs964 = append(xs964, item966)
		cond965 = p.matchLookaheadLiteral("(", 0)
	}
	formulas967 := xs964
	p.consumeLiteral(")")
	_t1796 := &pb.Disjunction{Args: formulas967}
	result969 := _t1796
	p.recordSpan(int(span_start968), "Disjunction")
	return result969
}

func (p *Parser) parse_not() *pb.Not {
	span_start971 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("not")
	_t1797 := p.parse_formula()
	formula970 := _t1797
	p.consumeLiteral(")")
	_t1798 := &pb.Not{Arg: formula970}
	result972 := _t1798
	p.recordSpan(int(span_start971), "Not")
	return result972
}

func (p *Parser) parse_ffi() *pb.FFI {
	span_start976 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("ffi")
	_t1799 := p.parse_name()
	name973 := _t1799
	_t1800 := p.parse_ffi_args()
	ffi_args974 := _t1800
	_t1801 := p.parse_terms()
	terms975 := _t1801
	p.consumeLiteral(")")
	_t1802 := &pb.FFI{Name: name973, Args: ffi_args974, Terms: terms975}
	result977 := _t1802
	p.recordSpan(int(span_start976), "FFI")
	return result977
}

func (p *Parser) parse_name() string {
	p.consumeLiteral(":")
	symbol978 := p.consumeTerminal("SYMBOL").Value.str
	return symbol978
}

func (p *Parser) parse_ffi_args() []*pb.Abstraction {
	p.consumeLiteral("(")
	p.consumeLiteral("args")
	xs979 := []*pb.Abstraction{}
	cond980 := p.matchLookaheadLiteral("(", 0)
	for cond980 {
		_t1803 := p.parse_abstraction()
		item981 := _t1803
		xs979 = append(xs979, item981)
		cond980 = p.matchLookaheadLiteral("(", 0)
	}
	abstractions982 := xs979
	p.consumeLiteral(")")
	return abstractions982
}

func (p *Parser) parse_atom() *pb.Atom {
	span_start988 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("atom")
	_t1804 := p.parse_relation_id()
	relation_id983 := _t1804
	xs984 := []*pb.Term{}
	cond985 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	for cond985 {
		_t1805 := p.parse_term()
		item986 := _t1805
		xs984 = append(xs984, item986)
		cond985 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	}
	terms987 := xs984
	p.consumeLiteral(")")
	_t1806 := &pb.Atom{Name: relation_id983, Terms: terms987}
	result989 := _t1806
	p.recordSpan(int(span_start988), "Atom")
	return result989
}

func (p *Parser) parse_pragma() *pb.Pragma {
	span_start995 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("pragma")
	_t1807 := p.parse_name()
	name990 := _t1807
	xs991 := []*pb.Term{}
	cond992 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	for cond992 {
		_t1808 := p.parse_term()
		item993 := _t1808
		xs991 = append(xs991, item993)
		cond992 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	}
	terms994 := xs991
	p.consumeLiteral(")")
	_t1809 := &pb.Pragma{Name: name990, Terms: terms994}
	result996 := _t1809
	p.recordSpan(int(span_start995), "Pragma")
	return result996
}

func (p *Parser) parse_primitive() *pb.Primitive {
	span_start1012 := int64(p.spanStart())
	var _t1810 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t1811 int64
		if p.matchLookaheadLiteral("primitive", 1) {
			_t1811 = 9
		} else {
			var _t1812 int64
			if p.matchLookaheadLiteral(">=", 1) {
				_t1812 = 4
			} else {
				var _t1813 int64
				if p.matchLookaheadLiteral(">", 1) {
					_t1813 = 3
				} else {
					var _t1814 int64
					if p.matchLookaheadLiteral("=", 1) {
						_t1814 = 0
					} else {
						var _t1815 int64
						if p.matchLookaheadLiteral("<=", 1) {
							_t1815 = 2
						} else {
							var _t1816 int64
							if p.matchLookaheadLiteral("<", 1) {
								_t1816 = 1
							} else {
								var _t1817 int64
								if p.matchLookaheadLiteral("/", 1) {
									_t1817 = 8
								} else {
									var _t1818 int64
									if p.matchLookaheadLiteral("-", 1) {
										_t1818 = 6
									} else {
										var _t1819 int64
										if p.matchLookaheadLiteral("+", 1) {
											_t1819 = 5
										} else {
											var _t1820 int64
											if p.matchLookaheadLiteral("*", 1) {
												_t1820 = 7
											} else {
												_t1820 = -1
											}
											_t1819 = _t1820
										}
										_t1818 = _t1819
									}
									_t1817 = _t1818
								}
								_t1816 = _t1817
							}
							_t1815 = _t1816
						}
						_t1814 = _t1815
					}
					_t1813 = _t1814
				}
				_t1812 = _t1813
			}
			_t1811 = _t1812
		}
		_t1810 = _t1811
	} else {
		_t1810 = -1
	}
	prediction997 := _t1810
	var _t1821 *pb.Primitive
	if prediction997 == 9 {
		p.consumeLiteral("(")
		p.consumeLiteral("primitive")
		_t1822 := p.parse_name()
		name1007 := _t1822
		xs1008 := []*pb.RelTerm{}
		cond1009 := ((((((((((((((p.matchLookaheadLiteral("#", 0) || p.matchLookaheadLiteral("(", 0)) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
		for cond1009 {
			_t1823 := p.parse_rel_term()
			item1010 := _t1823
			xs1008 = append(xs1008, item1010)
			cond1009 = ((((((((((((((p.matchLookaheadLiteral("#", 0) || p.matchLookaheadLiteral("(", 0)) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
		}
		rel_terms1011 := xs1008
		p.consumeLiteral(")")
		_t1824 := &pb.Primitive{Name: name1007, Terms: rel_terms1011}
		_t1821 = _t1824
	} else {
		var _t1825 *pb.Primitive
		if prediction997 == 8 {
			_t1826 := p.parse_divide()
			divide1006 := _t1826
			_t1825 = divide1006
		} else {
			var _t1827 *pb.Primitive
			if prediction997 == 7 {
				_t1828 := p.parse_multiply()
				multiply1005 := _t1828
				_t1827 = multiply1005
			} else {
				var _t1829 *pb.Primitive
				if prediction997 == 6 {
					_t1830 := p.parse_minus()
					minus1004 := _t1830
					_t1829 = minus1004
				} else {
					var _t1831 *pb.Primitive
					if prediction997 == 5 {
						_t1832 := p.parse_add()
						add1003 := _t1832
						_t1831 = add1003
					} else {
						var _t1833 *pb.Primitive
						if prediction997 == 4 {
							_t1834 := p.parse_gt_eq()
							gt_eq1002 := _t1834
							_t1833 = gt_eq1002
						} else {
							var _t1835 *pb.Primitive
							if prediction997 == 3 {
								_t1836 := p.parse_gt()
								gt1001 := _t1836
								_t1835 = gt1001
							} else {
								var _t1837 *pb.Primitive
								if prediction997 == 2 {
									_t1838 := p.parse_lt_eq()
									lt_eq1000 := _t1838
									_t1837 = lt_eq1000
								} else {
									var _t1839 *pb.Primitive
									if prediction997 == 1 {
										_t1840 := p.parse_lt()
										lt999 := _t1840
										_t1839 = lt999
									} else {
										var _t1841 *pb.Primitive
										if prediction997 == 0 {
											_t1842 := p.parse_eq()
											eq998 := _t1842
											_t1841 = eq998
										} else {
											panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in primitive", p.lookahead(0).Type, p.lookahead(0).Value)})
										}
										_t1839 = _t1841
									}
									_t1837 = _t1839
								}
								_t1835 = _t1837
							}
							_t1833 = _t1835
						}
						_t1831 = _t1833
					}
					_t1829 = _t1831
				}
				_t1827 = _t1829
			}
			_t1825 = _t1827
		}
		_t1821 = _t1825
	}
	result1013 := _t1821
	p.recordSpan(int(span_start1012), "Primitive")
	return result1013
}

func (p *Parser) parse_eq() *pb.Primitive {
	span_start1016 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("=")
	_t1843 := p.parse_term()
	term1014 := _t1843
	_t1844 := p.parse_term()
	term_31015 := _t1844
	p.consumeLiteral(")")
	_t1845 := &pb.RelTerm{}
	_t1845.RelTermType = &pb.RelTerm_Term{Term: term1014}
	_t1846 := &pb.RelTerm{}
	_t1846.RelTermType = &pb.RelTerm_Term{Term: term_31015}
	_t1847 := &pb.Primitive{Name: "rel_primitive_eq", Terms: []*pb.RelTerm{_t1845, _t1846}}
	result1017 := _t1847
	p.recordSpan(int(span_start1016), "Primitive")
	return result1017
}

func (p *Parser) parse_lt() *pb.Primitive {
	span_start1020 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("<")
	_t1848 := p.parse_term()
	term1018 := _t1848
	_t1849 := p.parse_term()
	term_31019 := _t1849
	p.consumeLiteral(")")
	_t1850 := &pb.RelTerm{}
	_t1850.RelTermType = &pb.RelTerm_Term{Term: term1018}
	_t1851 := &pb.RelTerm{}
	_t1851.RelTermType = &pb.RelTerm_Term{Term: term_31019}
	_t1852 := &pb.Primitive{Name: "rel_primitive_lt_monotype", Terms: []*pb.RelTerm{_t1850, _t1851}}
	result1021 := _t1852
	p.recordSpan(int(span_start1020), "Primitive")
	return result1021
}

func (p *Parser) parse_lt_eq() *pb.Primitive {
	span_start1024 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("<=")
	_t1853 := p.parse_term()
	term1022 := _t1853
	_t1854 := p.parse_term()
	term_31023 := _t1854
	p.consumeLiteral(")")
	_t1855 := &pb.RelTerm{}
	_t1855.RelTermType = &pb.RelTerm_Term{Term: term1022}
	_t1856 := &pb.RelTerm{}
	_t1856.RelTermType = &pb.RelTerm_Term{Term: term_31023}
	_t1857 := &pb.Primitive{Name: "rel_primitive_lt_eq_monotype", Terms: []*pb.RelTerm{_t1855, _t1856}}
	result1025 := _t1857
	p.recordSpan(int(span_start1024), "Primitive")
	return result1025
}

func (p *Parser) parse_gt() *pb.Primitive {
	span_start1028 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral(">")
	_t1858 := p.parse_term()
	term1026 := _t1858
	_t1859 := p.parse_term()
	term_31027 := _t1859
	p.consumeLiteral(")")
	_t1860 := &pb.RelTerm{}
	_t1860.RelTermType = &pb.RelTerm_Term{Term: term1026}
	_t1861 := &pb.RelTerm{}
	_t1861.RelTermType = &pb.RelTerm_Term{Term: term_31027}
	_t1862 := &pb.Primitive{Name: "rel_primitive_gt_monotype", Terms: []*pb.RelTerm{_t1860, _t1861}}
	result1029 := _t1862
	p.recordSpan(int(span_start1028), "Primitive")
	return result1029
}

func (p *Parser) parse_gt_eq() *pb.Primitive {
	span_start1032 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral(">=")
	_t1863 := p.parse_term()
	term1030 := _t1863
	_t1864 := p.parse_term()
	term_31031 := _t1864
	p.consumeLiteral(")")
	_t1865 := &pb.RelTerm{}
	_t1865.RelTermType = &pb.RelTerm_Term{Term: term1030}
	_t1866 := &pb.RelTerm{}
	_t1866.RelTermType = &pb.RelTerm_Term{Term: term_31031}
	_t1867 := &pb.Primitive{Name: "rel_primitive_gt_eq_monotype", Terms: []*pb.RelTerm{_t1865, _t1866}}
	result1033 := _t1867
	p.recordSpan(int(span_start1032), "Primitive")
	return result1033
}

func (p *Parser) parse_add() *pb.Primitive {
	span_start1037 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("+")
	_t1868 := p.parse_term()
	term1034 := _t1868
	_t1869 := p.parse_term()
	term_31035 := _t1869
	_t1870 := p.parse_term()
	term_41036 := _t1870
	p.consumeLiteral(")")
	_t1871 := &pb.RelTerm{}
	_t1871.RelTermType = &pb.RelTerm_Term{Term: term1034}
	_t1872 := &pb.RelTerm{}
	_t1872.RelTermType = &pb.RelTerm_Term{Term: term_31035}
	_t1873 := &pb.RelTerm{}
	_t1873.RelTermType = &pb.RelTerm_Term{Term: term_41036}
	_t1874 := &pb.Primitive{Name: "rel_primitive_add_monotype", Terms: []*pb.RelTerm{_t1871, _t1872, _t1873}}
	result1038 := _t1874
	p.recordSpan(int(span_start1037), "Primitive")
	return result1038
}

func (p *Parser) parse_minus() *pb.Primitive {
	span_start1042 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("-")
	_t1875 := p.parse_term()
	term1039 := _t1875
	_t1876 := p.parse_term()
	term_31040 := _t1876
	_t1877 := p.parse_term()
	term_41041 := _t1877
	p.consumeLiteral(")")
	_t1878 := &pb.RelTerm{}
	_t1878.RelTermType = &pb.RelTerm_Term{Term: term1039}
	_t1879 := &pb.RelTerm{}
	_t1879.RelTermType = &pb.RelTerm_Term{Term: term_31040}
	_t1880 := &pb.RelTerm{}
	_t1880.RelTermType = &pb.RelTerm_Term{Term: term_41041}
	_t1881 := &pb.Primitive{Name: "rel_primitive_subtract_monotype", Terms: []*pb.RelTerm{_t1878, _t1879, _t1880}}
	result1043 := _t1881
	p.recordSpan(int(span_start1042), "Primitive")
	return result1043
}

func (p *Parser) parse_multiply() *pb.Primitive {
	span_start1047 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("*")
	_t1882 := p.parse_term()
	term1044 := _t1882
	_t1883 := p.parse_term()
	term_31045 := _t1883
	_t1884 := p.parse_term()
	term_41046 := _t1884
	p.consumeLiteral(")")
	_t1885 := &pb.RelTerm{}
	_t1885.RelTermType = &pb.RelTerm_Term{Term: term1044}
	_t1886 := &pb.RelTerm{}
	_t1886.RelTermType = &pb.RelTerm_Term{Term: term_31045}
	_t1887 := &pb.RelTerm{}
	_t1887.RelTermType = &pb.RelTerm_Term{Term: term_41046}
	_t1888 := &pb.Primitive{Name: "rel_primitive_multiply_monotype", Terms: []*pb.RelTerm{_t1885, _t1886, _t1887}}
	result1048 := _t1888
	p.recordSpan(int(span_start1047), "Primitive")
	return result1048
}

func (p *Parser) parse_divide() *pb.Primitive {
	span_start1052 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("/")
	_t1889 := p.parse_term()
	term1049 := _t1889
	_t1890 := p.parse_term()
	term_31050 := _t1890
	_t1891 := p.parse_term()
	term_41051 := _t1891
	p.consumeLiteral(")")
	_t1892 := &pb.RelTerm{}
	_t1892.RelTermType = &pb.RelTerm_Term{Term: term1049}
	_t1893 := &pb.RelTerm{}
	_t1893.RelTermType = &pb.RelTerm_Term{Term: term_31050}
	_t1894 := &pb.RelTerm{}
	_t1894.RelTermType = &pb.RelTerm_Term{Term: term_41051}
	_t1895 := &pb.Primitive{Name: "rel_primitive_divide_monotype", Terms: []*pb.RelTerm{_t1892, _t1893, _t1894}}
	result1053 := _t1895
	p.recordSpan(int(span_start1052), "Primitive")
	return result1053
}

func (p *Parser) parse_rel_term() *pb.RelTerm {
	span_start1057 := int64(p.spanStart())
	var _t1896 int64
	if p.matchLookaheadLiteral("true", 0) {
		_t1896 = 1
	} else {
		var _t1897 int64
		if p.matchLookaheadLiteral("missing", 0) {
			_t1897 = 1
		} else {
			var _t1898 int64
			if p.matchLookaheadLiteral("false", 0) {
				_t1898 = 1
			} else {
				var _t1899 int64
				if p.matchLookaheadLiteral("(", 0) {
					_t1899 = 1
				} else {
					var _t1900 int64
					if p.matchLookaheadLiteral("#", 0) {
						_t1900 = 0
					} else {
						var _t1901 int64
						if p.matchLookaheadTerminal("SYMBOL", 0) {
							_t1901 = 1
						} else {
							var _t1902 int64
							if p.matchLookaheadTerminal("UINT32", 0) {
								_t1902 = 1
							} else {
								var _t1903 int64
								if p.matchLookaheadTerminal("UINT128", 0) {
									_t1903 = 1
								} else {
									var _t1904 int64
									if p.matchLookaheadTerminal("STRING", 0) {
										_t1904 = 1
									} else {
										var _t1905 int64
										if p.matchLookaheadTerminal("INT32", 0) {
											_t1905 = 1
										} else {
											var _t1906 int64
											if p.matchLookaheadTerminal("INT128", 0) {
												_t1906 = 1
											} else {
												var _t1907 int64
												if p.matchLookaheadTerminal("INT", 0) {
													_t1907 = 1
												} else {
													var _t1908 int64
													if p.matchLookaheadTerminal("FLOAT32", 0) {
														_t1908 = 1
													} else {
														var _t1909 int64
														if p.matchLookaheadTerminal("FLOAT", 0) {
															_t1909 = 1
														} else {
															var _t1910 int64
															if p.matchLookaheadTerminal("DECIMAL", 0) {
																_t1910 = 1
															} else {
																_t1910 = -1
															}
															_t1909 = _t1910
														}
														_t1908 = _t1909
													}
													_t1907 = _t1908
												}
												_t1906 = _t1907
											}
											_t1905 = _t1906
										}
										_t1904 = _t1905
									}
									_t1903 = _t1904
								}
								_t1902 = _t1903
							}
							_t1901 = _t1902
						}
						_t1900 = _t1901
					}
					_t1899 = _t1900
				}
				_t1898 = _t1899
			}
			_t1897 = _t1898
		}
		_t1896 = _t1897
	}
	prediction1054 := _t1896
	var _t1911 *pb.RelTerm
	if prediction1054 == 1 {
		_t1912 := p.parse_term()
		term1056 := _t1912
		_t1913 := &pb.RelTerm{}
		_t1913.RelTermType = &pb.RelTerm_Term{Term: term1056}
		_t1911 = _t1913
	} else {
		var _t1914 *pb.RelTerm
		if prediction1054 == 0 {
			_t1915 := p.parse_specialized_value()
			specialized_value1055 := _t1915
			_t1916 := &pb.RelTerm{}
			_t1916.RelTermType = &pb.RelTerm_SpecializedValue{SpecializedValue: specialized_value1055}
			_t1914 = _t1916
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in rel_term", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t1911 = _t1914
	}
	result1058 := _t1911
	p.recordSpan(int(span_start1057), "RelTerm")
	return result1058
}

func (p *Parser) parse_specialized_value() *pb.Value {
	span_start1060 := int64(p.spanStart())
	p.consumeLiteral("#")
	_t1917 := p.parse_raw_value()
	raw_value1059 := _t1917
	result1061 := raw_value1059
	p.recordSpan(int(span_start1060), "Value")
	return result1061
}

func (p *Parser) parse_rel_atom() *pb.RelAtom {
	span_start1067 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("relatom")
	_t1918 := p.parse_name()
	name1062 := _t1918
	xs1063 := []*pb.RelTerm{}
	cond1064 := ((((((((((((((p.matchLookaheadLiteral("#", 0) || p.matchLookaheadLiteral("(", 0)) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	for cond1064 {
		_t1919 := p.parse_rel_term()
		item1065 := _t1919
		xs1063 = append(xs1063, item1065)
		cond1064 = ((((((((((((((p.matchLookaheadLiteral("#", 0) || p.matchLookaheadLiteral("(", 0)) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	}
	rel_terms1066 := xs1063
	p.consumeLiteral(")")
	_t1920 := &pb.RelAtom{Name: name1062, Terms: rel_terms1066}
	result1068 := _t1920
	p.recordSpan(int(span_start1067), "RelAtom")
	return result1068
}

func (p *Parser) parse_cast() *pb.Cast {
	span_start1071 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("cast")
	_t1921 := p.parse_term()
	term1069 := _t1921
	_t1922 := p.parse_term()
	term_31070 := _t1922
	p.consumeLiteral(")")
	_t1923 := &pb.Cast{Input: term1069, Result: term_31070}
	result1072 := _t1923
	p.recordSpan(int(span_start1071), "Cast")
	return result1072
}

func (p *Parser) parse_attrs() []*pb.Attribute {
	p.consumeLiteral("(")
	p.consumeLiteral("attrs")
	xs1073 := []*pb.Attribute{}
	cond1074 := p.matchLookaheadLiteral("(", 0)
	for cond1074 {
		_t1924 := p.parse_attribute()
		item1075 := _t1924
		xs1073 = append(xs1073, item1075)
		cond1074 = p.matchLookaheadLiteral("(", 0)
	}
	attributes1076 := xs1073
	p.consumeLiteral(")")
	return attributes1076
}

func (p *Parser) parse_attribute() *pb.Attribute {
	span_start1082 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("attribute")
	_t1925 := p.parse_name()
	name1077 := _t1925
	xs1078 := []*pb.Value{}
	cond1079 := ((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0))
	for cond1079 {
		_t1926 := p.parse_raw_value()
		item1080 := _t1926
		xs1078 = append(xs1078, item1080)
		cond1079 = ((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0))
	}
	raw_values1081 := xs1078
	p.consumeLiteral(")")
	_t1927 := &pb.Attribute{Name: name1077, Args: raw_values1081}
	result1083 := _t1927
	p.recordSpan(int(span_start1082), "Attribute")
	return result1083
}

func (p *Parser) parse_algorithm() *pb.Algorithm {
	span_start1090 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("algorithm")
	xs1084 := []*pb.RelationId{}
	cond1085 := (p.matchLookaheadLiteral(":", 0) || p.matchLookaheadTerminal("UINT128", 0))
	for cond1085 {
		_t1928 := p.parse_relation_id()
		item1086 := _t1928
		xs1084 = append(xs1084, item1086)
		cond1085 = (p.matchLookaheadLiteral(":", 0) || p.matchLookaheadTerminal("UINT128", 0))
	}
	relation_ids1087 := xs1084
	_t1929 := p.parse_script()
	script1088 := _t1929
	var _t1930 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t1931 := p.parse_attrs()
		_t1930 = _t1931
	}
	attrs1089 := _t1930
	p.consumeLiteral(")")
	_t1932 := attrs1089
	if attrs1089 == nil {
		_t1932 = []*pb.Attribute{}
	}
	_t1933 := &pb.Algorithm{Global: relation_ids1087, Body: script1088, Attrs: _t1932}
	result1091 := _t1933
	p.recordSpan(int(span_start1090), "Algorithm")
	return result1091
}

func (p *Parser) parse_script() *pb.Script {
	span_start1096 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("script")
	xs1092 := []*pb.Construct{}
	cond1093 := p.matchLookaheadLiteral("(", 0)
	for cond1093 {
		_t1934 := p.parse_construct()
		item1094 := _t1934
		xs1092 = append(xs1092, item1094)
		cond1093 = p.matchLookaheadLiteral("(", 0)
	}
	constructs1095 := xs1092
	p.consumeLiteral(")")
	_t1935 := &pb.Script{Constructs: constructs1095}
	result1097 := _t1935
	p.recordSpan(int(span_start1096), "Script")
	return result1097
}

func (p *Parser) parse_construct() *pb.Construct {
	span_start1101 := int64(p.spanStart())
	var _t1936 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t1937 int64
		if p.matchLookaheadLiteral("upsert", 1) {
			_t1937 = 1
		} else {
			var _t1938 int64
			if p.matchLookaheadLiteral("monus", 1) {
				_t1938 = 1
			} else {
				var _t1939 int64
				if p.matchLookaheadLiteral("monoid", 1) {
					_t1939 = 1
				} else {
					var _t1940 int64
					if p.matchLookaheadLiteral("loop", 1) {
						_t1940 = 0
					} else {
						var _t1941 int64
						if p.matchLookaheadLiteral("break", 1) {
							_t1941 = 1
						} else {
							var _t1942 int64
							if p.matchLookaheadLiteral("assign", 1) {
								_t1942 = 1
							} else {
								_t1942 = -1
							}
							_t1941 = _t1942
						}
						_t1940 = _t1941
					}
					_t1939 = _t1940
				}
				_t1938 = _t1939
			}
			_t1937 = _t1938
		}
		_t1936 = _t1937
	} else {
		_t1936 = -1
	}
	prediction1098 := _t1936
	var _t1943 *pb.Construct
	if prediction1098 == 1 {
		_t1944 := p.parse_instruction()
		instruction1100 := _t1944
		_t1945 := &pb.Construct{}
		_t1945.ConstructType = &pb.Construct_Instruction{Instruction: instruction1100}
		_t1943 = _t1945
	} else {
		var _t1946 *pb.Construct
		if prediction1098 == 0 {
			_t1947 := p.parse_loop()
			loop1099 := _t1947
			_t1948 := &pb.Construct{}
			_t1948.ConstructType = &pb.Construct_Loop{Loop: loop1099}
			_t1946 = _t1948
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in construct", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t1943 = _t1946
	}
	result1102 := _t1943
	p.recordSpan(int(span_start1101), "Construct")
	return result1102
}

func (p *Parser) parse_loop() *pb.Loop {
	span_start1106 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("loop")
	_t1949 := p.parse_init()
	init1103 := _t1949
	_t1950 := p.parse_script()
	script1104 := _t1950
	var _t1951 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t1952 := p.parse_attrs()
		_t1951 = _t1952
	}
	attrs1105 := _t1951
	p.consumeLiteral(")")
	_t1953 := attrs1105
	if attrs1105 == nil {
		_t1953 = []*pb.Attribute{}
	}
	_t1954 := &pb.Loop{Init: init1103, Body: script1104, Attrs: _t1953}
	result1107 := _t1954
	p.recordSpan(int(span_start1106), "Loop")
	return result1107
}

func (p *Parser) parse_init() []*pb.Instruction {
	p.consumeLiteral("(")
	p.consumeLiteral("init")
	xs1108 := []*pb.Instruction{}
	cond1109 := p.matchLookaheadLiteral("(", 0)
	for cond1109 {
		_t1955 := p.parse_instruction()
		item1110 := _t1955
		xs1108 = append(xs1108, item1110)
		cond1109 = p.matchLookaheadLiteral("(", 0)
	}
	instructions1111 := xs1108
	p.consumeLiteral(")")
	return instructions1111
}

func (p *Parser) parse_instruction() *pb.Instruction {
	span_start1118 := int64(p.spanStart())
	var _t1956 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t1957 int64
		if p.matchLookaheadLiteral("upsert", 1) {
			_t1957 = 1
		} else {
			var _t1958 int64
			if p.matchLookaheadLiteral("monus", 1) {
				_t1958 = 4
			} else {
				var _t1959 int64
				if p.matchLookaheadLiteral("monoid", 1) {
					_t1959 = 3
				} else {
					var _t1960 int64
					if p.matchLookaheadLiteral("break", 1) {
						_t1960 = 2
					} else {
						var _t1961 int64
						if p.matchLookaheadLiteral("assign", 1) {
							_t1961 = 0
						} else {
							_t1961 = -1
						}
						_t1960 = _t1961
					}
					_t1959 = _t1960
				}
				_t1958 = _t1959
			}
			_t1957 = _t1958
		}
		_t1956 = _t1957
	} else {
		_t1956 = -1
	}
	prediction1112 := _t1956
	var _t1962 *pb.Instruction
	if prediction1112 == 4 {
		_t1963 := p.parse_monus_def()
		monus_def1117 := _t1963
		_t1964 := &pb.Instruction{}
		_t1964.InstrType = &pb.Instruction_MonusDef{MonusDef: monus_def1117}
		_t1962 = _t1964
	} else {
		var _t1965 *pb.Instruction
		if prediction1112 == 3 {
			_t1966 := p.parse_monoid_def()
			monoid_def1116 := _t1966
			_t1967 := &pb.Instruction{}
			_t1967.InstrType = &pb.Instruction_MonoidDef{MonoidDef: monoid_def1116}
			_t1965 = _t1967
		} else {
			var _t1968 *pb.Instruction
			if prediction1112 == 2 {
				_t1969 := p.parse_break()
				break1115 := _t1969
				_t1970 := &pb.Instruction{}
				_t1970.InstrType = &pb.Instruction_Break{Break: break1115}
				_t1968 = _t1970
			} else {
				var _t1971 *pb.Instruction
				if prediction1112 == 1 {
					_t1972 := p.parse_upsert()
					upsert1114 := _t1972
					_t1973 := &pb.Instruction{}
					_t1973.InstrType = &pb.Instruction_Upsert{Upsert: upsert1114}
					_t1971 = _t1973
				} else {
					var _t1974 *pb.Instruction
					if prediction1112 == 0 {
						_t1975 := p.parse_assign()
						assign1113 := _t1975
						_t1976 := &pb.Instruction{}
						_t1976.InstrType = &pb.Instruction_Assign{Assign: assign1113}
						_t1974 = _t1976
					} else {
						panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in instruction", p.lookahead(0).Type, p.lookahead(0).Value)})
					}
					_t1971 = _t1974
				}
				_t1968 = _t1971
			}
			_t1965 = _t1968
		}
		_t1962 = _t1965
	}
	result1119 := _t1962
	p.recordSpan(int(span_start1118), "Instruction")
	return result1119
}

func (p *Parser) parse_assign() *pb.Assign {
	span_start1123 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("assign")
	_t1977 := p.parse_relation_id()
	relation_id1120 := _t1977
	_t1978 := p.parse_abstraction()
	abstraction1121 := _t1978
	var _t1979 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t1980 := p.parse_attrs()
		_t1979 = _t1980
	}
	attrs1122 := _t1979
	p.consumeLiteral(")")
	_t1981 := attrs1122
	if attrs1122 == nil {
		_t1981 = []*pb.Attribute{}
	}
	_t1982 := &pb.Assign{Name: relation_id1120, Body: abstraction1121, Attrs: _t1981}
	result1124 := _t1982
	p.recordSpan(int(span_start1123), "Assign")
	return result1124
}

func (p *Parser) parse_upsert() *pb.Upsert {
	span_start1128 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("upsert")
	_t1983 := p.parse_relation_id()
	relation_id1125 := _t1983
	_t1984 := p.parse_abstraction_with_arity()
	abstraction_with_arity1126 := _t1984
	var _t1985 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t1986 := p.parse_attrs()
		_t1985 = _t1986
	}
	attrs1127 := _t1985
	p.consumeLiteral(")")
	_t1987 := attrs1127
	if attrs1127 == nil {
		_t1987 = []*pb.Attribute{}
	}
	_t1988 := &pb.Upsert{Name: relation_id1125, Body: abstraction_with_arity1126[0].(*pb.Abstraction), Attrs: _t1987, ValueArity: abstraction_with_arity1126[1].(int64)}
	result1129 := _t1988
	p.recordSpan(int(span_start1128), "Upsert")
	return result1129
}

func (p *Parser) parse_abstraction_with_arity() []interface{} {
	p.consumeLiteral("(")
	_t1989 := p.parse_bindings()
	bindings1130 := _t1989
	_t1990 := p.parse_formula()
	formula1131 := _t1990
	p.consumeLiteral(")")
	_t1991 := &pb.Abstraction{Vars: listConcat(bindings1130[0].([]*pb.Binding), bindings1130[1].([]*pb.Binding)), Value: formula1131}
	return []interface{}{_t1991, int64(len(bindings1130[1].([]*pb.Binding)))}
}

func (p *Parser) parse_break() *pb.Break {
	span_start1135 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("break")
	_t1992 := p.parse_relation_id()
	relation_id1132 := _t1992
	_t1993 := p.parse_abstraction()
	abstraction1133 := _t1993
	var _t1994 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t1995 := p.parse_attrs()
		_t1994 = _t1995
	}
	attrs1134 := _t1994
	p.consumeLiteral(")")
	_t1996 := attrs1134
	if attrs1134 == nil {
		_t1996 = []*pb.Attribute{}
	}
	_t1997 := &pb.Break{Name: relation_id1132, Body: abstraction1133, Attrs: _t1996}
	result1136 := _t1997
	p.recordSpan(int(span_start1135), "Break")
	return result1136
}

func (p *Parser) parse_monoid_def() *pb.MonoidDef {
	span_start1141 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("monoid")
	_t1998 := p.parse_monoid()
	monoid1137 := _t1998
	_t1999 := p.parse_relation_id()
	relation_id1138 := _t1999
	_t2000 := p.parse_abstraction_with_arity()
	abstraction_with_arity1139 := _t2000
	var _t2001 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t2002 := p.parse_attrs()
		_t2001 = _t2002
	}
	attrs1140 := _t2001
	p.consumeLiteral(")")
	_t2003 := attrs1140
	if attrs1140 == nil {
		_t2003 = []*pb.Attribute{}
	}
	_t2004 := &pb.MonoidDef{Monoid: monoid1137, Name: relation_id1138, Body: abstraction_with_arity1139[0].(*pb.Abstraction), Attrs: _t2003, ValueArity: abstraction_with_arity1139[1].(int64)}
	result1142 := _t2004
	p.recordSpan(int(span_start1141), "MonoidDef")
	return result1142
}

func (p *Parser) parse_monoid() *pb.Monoid {
	span_start1148 := int64(p.spanStart())
	var _t2005 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2006 int64
		if p.matchLookaheadLiteral("sum", 1) {
			_t2006 = 3
		} else {
			var _t2007 int64
			if p.matchLookaheadLiteral("or", 1) {
				_t2007 = 0
			} else {
				var _t2008 int64
				if p.matchLookaheadLiteral("min", 1) {
					_t2008 = 1
				} else {
					var _t2009 int64
					if p.matchLookaheadLiteral("max", 1) {
						_t2009 = 2
					} else {
						_t2009 = -1
					}
					_t2008 = _t2009
				}
				_t2007 = _t2008
			}
			_t2006 = _t2007
		}
		_t2005 = _t2006
	} else {
		_t2005 = -1
	}
	prediction1143 := _t2005
	var _t2010 *pb.Monoid
	if prediction1143 == 3 {
		_t2011 := p.parse_sum_monoid()
		sum_monoid1147 := _t2011
		_t2012 := &pb.Monoid{}
		_t2012.Value = &pb.Monoid_SumMonoid{SumMonoid: sum_monoid1147}
		_t2010 = _t2012
	} else {
		var _t2013 *pb.Monoid
		if prediction1143 == 2 {
			_t2014 := p.parse_max_monoid()
			max_monoid1146 := _t2014
			_t2015 := &pb.Monoid{}
			_t2015.Value = &pb.Monoid_MaxMonoid{MaxMonoid: max_monoid1146}
			_t2013 = _t2015
		} else {
			var _t2016 *pb.Monoid
			if prediction1143 == 1 {
				_t2017 := p.parse_min_monoid()
				min_monoid1145 := _t2017
				_t2018 := &pb.Monoid{}
				_t2018.Value = &pb.Monoid_MinMonoid{MinMonoid: min_monoid1145}
				_t2016 = _t2018
			} else {
				var _t2019 *pb.Monoid
				if prediction1143 == 0 {
					_t2020 := p.parse_or_monoid()
					or_monoid1144 := _t2020
					_t2021 := &pb.Monoid{}
					_t2021.Value = &pb.Monoid_OrMonoid{OrMonoid: or_monoid1144}
					_t2019 = _t2021
				} else {
					panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in monoid", p.lookahead(0).Type, p.lookahead(0).Value)})
				}
				_t2016 = _t2019
			}
			_t2013 = _t2016
		}
		_t2010 = _t2013
	}
	result1149 := _t2010
	p.recordSpan(int(span_start1148), "Monoid")
	return result1149
}

func (p *Parser) parse_or_monoid() *pb.OrMonoid {
	span_start1150 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("or")
	p.consumeLiteral(")")
	_t2022 := &pb.OrMonoid{}
	result1151 := _t2022
	p.recordSpan(int(span_start1150), "OrMonoid")
	return result1151
}

func (p *Parser) parse_min_monoid() *pb.MinMonoid {
	span_start1153 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("min")
	_t2023 := p.parse_type()
	type1152 := _t2023
	p.consumeLiteral(")")
	_t2024 := &pb.MinMonoid{Type: type1152}
	result1154 := _t2024
	p.recordSpan(int(span_start1153), "MinMonoid")
	return result1154
}

func (p *Parser) parse_max_monoid() *pb.MaxMonoid {
	span_start1156 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("max")
	_t2025 := p.parse_type()
	type1155 := _t2025
	p.consumeLiteral(")")
	_t2026 := &pb.MaxMonoid{Type: type1155}
	result1157 := _t2026
	p.recordSpan(int(span_start1156), "MaxMonoid")
	return result1157
}

func (p *Parser) parse_sum_monoid() *pb.SumMonoid {
	span_start1159 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("sum")
	_t2027 := p.parse_type()
	type1158 := _t2027
	p.consumeLiteral(")")
	_t2028 := &pb.SumMonoid{Type: type1158}
	result1160 := _t2028
	p.recordSpan(int(span_start1159), "SumMonoid")
	return result1160
}

func (p *Parser) parse_monus_def() *pb.MonusDef {
	span_start1165 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("monus")
	_t2029 := p.parse_monoid()
	monoid1161 := _t2029
	_t2030 := p.parse_relation_id()
	relation_id1162 := _t2030
	_t2031 := p.parse_abstraction_with_arity()
	abstraction_with_arity1163 := _t2031
	var _t2032 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t2033 := p.parse_attrs()
		_t2032 = _t2033
	}
	attrs1164 := _t2032
	p.consumeLiteral(")")
	_t2034 := attrs1164
	if attrs1164 == nil {
		_t2034 = []*pb.Attribute{}
	}
	_t2035 := &pb.MonusDef{Monoid: monoid1161, Name: relation_id1162, Body: abstraction_with_arity1163[0].(*pb.Abstraction), Attrs: _t2034, ValueArity: abstraction_with_arity1163[1].(int64)}
	result1166 := _t2035
	p.recordSpan(int(span_start1165), "MonusDef")
	return result1166
}

func (p *Parser) parse_constraint() *pb.Constraint {
	span_start1171 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("functional_dependency")
	_t2036 := p.parse_relation_id()
	relation_id1167 := _t2036
	_t2037 := p.parse_abstraction()
	abstraction1168 := _t2037
	_t2038 := p.parse_functional_dependency_keys()
	functional_dependency_keys1169 := _t2038
	_t2039 := p.parse_functional_dependency_values()
	functional_dependency_values1170 := _t2039
	p.consumeLiteral(")")
	_t2040 := &pb.FunctionalDependency{Guard: abstraction1168, Keys: functional_dependency_keys1169, Values: functional_dependency_values1170}
	_t2041 := &pb.Constraint{Name: relation_id1167}
	_t2041.ConstraintType = &pb.Constraint_FunctionalDependency{FunctionalDependency: _t2040}
	result1172 := _t2041
	p.recordSpan(int(span_start1171), "Constraint")
	return result1172
}

func (p *Parser) parse_functional_dependency_keys() []*pb.Var {
	p.consumeLiteral("(")
	p.consumeLiteral("keys")
	xs1173 := []*pb.Var{}
	cond1174 := p.matchLookaheadTerminal("SYMBOL", 0)
	for cond1174 {
		_t2042 := p.parse_var()
		item1175 := _t2042
		xs1173 = append(xs1173, item1175)
		cond1174 = p.matchLookaheadTerminal("SYMBOL", 0)
	}
	vars1176 := xs1173
	p.consumeLiteral(")")
	return vars1176
}

func (p *Parser) parse_functional_dependency_values() []*pb.Var {
	p.consumeLiteral("(")
	p.consumeLiteral("values")
	xs1177 := []*pb.Var{}
	cond1178 := p.matchLookaheadTerminal("SYMBOL", 0)
	for cond1178 {
		_t2043 := p.parse_var()
		item1179 := _t2043
		xs1177 = append(xs1177, item1179)
		cond1178 = p.matchLookaheadTerminal("SYMBOL", 0)
	}
	vars1180 := xs1177
	p.consumeLiteral(")")
	return vars1180
}

func (p *Parser) parse_data() *pb.Data {
	span_start1186 := int64(p.spanStart())
	var _t2044 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2045 int64
		if p.matchLookaheadLiteral("iceberg_data", 1) {
			_t2045 = 3
		} else {
			var _t2046 int64
			if p.matchLookaheadLiteral("edb", 1) {
				_t2046 = 0
			} else {
				var _t2047 int64
				if p.matchLookaheadLiteral("csv_data", 1) {
					_t2047 = 2
				} else {
					var _t2048 int64
					if p.matchLookaheadLiteral("betree_relation", 1) {
						_t2048 = 1
					} else {
						_t2048 = -1
					}
					_t2047 = _t2048
				}
				_t2046 = _t2047
			}
			_t2045 = _t2046
		}
		_t2044 = _t2045
	} else {
		_t2044 = -1
	}
	prediction1181 := _t2044
	var _t2049 *pb.Data
	if prediction1181 == 3 {
		_t2050 := p.parse_iceberg_data()
		iceberg_data1185 := _t2050
		_t2051 := &pb.Data{}
		_t2051.DataType = &pb.Data_IcebergData{IcebergData: iceberg_data1185}
		_t2049 = _t2051
	} else {
		var _t2052 *pb.Data
		if prediction1181 == 2 {
			_t2053 := p.parse_csv_data()
			csv_data1184 := _t2053
			_t2054 := &pb.Data{}
			_t2054.DataType = &pb.Data_CsvData{CsvData: csv_data1184}
			_t2052 = _t2054
		} else {
			var _t2055 *pb.Data
			if prediction1181 == 1 {
				_t2056 := p.parse_betree_relation()
				betree_relation1183 := _t2056
				_t2057 := &pb.Data{}
				_t2057.DataType = &pb.Data_BetreeRelation{BetreeRelation: betree_relation1183}
				_t2055 = _t2057
			} else {
				var _t2058 *pb.Data
				if prediction1181 == 0 {
					_t2059 := p.parse_edb()
					edb1182 := _t2059
					_t2060 := &pb.Data{}
					_t2060.DataType = &pb.Data_Edb{Edb: edb1182}
					_t2058 = _t2060
				} else {
					panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in data", p.lookahead(0).Type, p.lookahead(0).Value)})
				}
				_t2055 = _t2058
			}
			_t2052 = _t2055
		}
		_t2049 = _t2052
	}
	result1187 := _t2049
	p.recordSpan(int(span_start1186), "Data")
	return result1187
}

func (p *Parser) parse_edb() *pb.EDB {
	span_start1191 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("edb")
	_t2061 := p.parse_relation_id()
	relation_id1188 := _t2061
	_t2062 := p.parse_edb_path()
	edb_path1189 := _t2062
	_t2063 := p.parse_edb_types()
	edb_types1190 := _t2063
	p.consumeLiteral(")")
	_t2064 := &pb.EDB{TargetId: relation_id1188, Path: edb_path1189, Types: edb_types1190}
	result1192 := _t2064
	p.recordSpan(int(span_start1191), "EDB")
	return result1192
}

func (p *Parser) parse_edb_path() []string {
	p.consumeLiteral("[")
	xs1193 := []string{}
	cond1194 := p.matchLookaheadTerminal("STRING", 0)
	for cond1194 {
		item1195 := p.consumeTerminal("STRING").Value.str
		xs1193 = append(xs1193, item1195)
		cond1194 = p.matchLookaheadTerminal("STRING", 0)
	}
	strings1196 := xs1193
	p.consumeLiteral("]")
	return strings1196
}

func (p *Parser) parse_edb_types() []*pb.Type {
	p.consumeLiteral("[")
	xs1197 := []*pb.Type{}
	cond1198 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	for cond1198 {
		_t2065 := p.parse_type()
		item1199 := _t2065
		xs1197 = append(xs1197, item1199)
		cond1198 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	}
	types1200 := xs1197
	p.consumeLiteral("]")
	return types1200
}

func (p *Parser) parse_betree_relation() *pb.BeTreeRelation {
	span_start1203 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("betree_relation")
	_t2066 := p.parse_relation_id()
	relation_id1201 := _t2066
	_t2067 := p.parse_betree_info()
	betree_info1202 := _t2067
	p.consumeLiteral(")")
	_t2068 := &pb.BeTreeRelation{Name: relation_id1201, RelationInfo: betree_info1202}
	result1204 := _t2068
	p.recordSpan(int(span_start1203), "BeTreeRelation")
	return result1204
}

func (p *Parser) parse_betree_info() *pb.BeTreeInfo {
	span_start1208 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("betree_info")
	_t2069 := p.parse_betree_info_key_types()
	betree_info_key_types1205 := _t2069
	_t2070 := p.parse_betree_info_value_types()
	betree_info_value_types1206 := _t2070
	_t2071 := p.parse_config_dict()
	config_dict1207 := _t2071
	p.consumeLiteral(")")
	_t2072 := p.construct_betree_info(betree_info_key_types1205, betree_info_value_types1206, config_dict1207)
	result1209 := _t2072
	p.recordSpan(int(span_start1208), "BeTreeInfo")
	return result1209
}

func (p *Parser) parse_betree_info_key_types() []*pb.Type {
	p.consumeLiteral("(")
	p.consumeLiteral("key_types")
	xs1210 := []*pb.Type{}
	cond1211 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	for cond1211 {
		_t2073 := p.parse_type()
		item1212 := _t2073
		xs1210 = append(xs1210, item1212)
		cond1211 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	}
	types1213 := xs1210
	p.consumeLiteral(")")
	return types1213
}

func (p *Parser) parse_betree_info_value_types() []*pb.Type {
	p.consumeLiteral("(")
	p.consumeLiteral("value_types")
	xs1214 := []*pb.Type{}
	cond1215 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	for cond1215 {
		_t2074 := p.parse_type()
		item1216 := _t2074
		xs1214 = append(xs1214, item1216)
		cond1215 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	}
	types1217 := xs1214
	p.consumeLiteral(")")
	return types1217
}

func (p *Parser) parse_csv_data() *pb.CSVData {
	span_start1223 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("csv_data")
	_t2075 := p.parse_csvlocator()
	csvlocator1218 := _t2075
	_t2076 := p.parse_csv_config()
	csv_config1219 := _t2076
	var _t2077 []*pb.GNFColumn
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("columns", 1)) {
		_t2078 := p.parse_gnf_columns()
		_t2077 = _t2078
	}
	gnf_columns1220 := _t2077
	var _t2079 *pb.TargetRelations
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("relations", 1)) {
		_t2080 := p.parse_target_relations()
		_t2079 = _t2080
	}
	target_relations1221 := _t2079
	_t2081 := p.parse_csv_asof()
	csv_asof1222 := _t2081
	p.consumeLiteral(")")
	_t2082 := p.construct_csv_data(csvlocator1218, csv_config1219, gnf_columns1220, target_relations1221, csv_asof1222)
	result1224 := _t2082
	p.recordSpan(int(span_start1223), "CSVData")
	return result1224
}

func (p *Parser) parse_csvlocator() *pb.CSVLocator {
	span_start1228 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("csv_locator")
	var _t2083 []string
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("paths", 1)) {
		_t2084 := p.parse_csv_locator_paths()
		_t2083 = _t2084
	}
	csv_locator_paths1225 := _t2083
	var _t2085 *string
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("inline_data", 1)) {
		_t2086 := p.parse_csv_locator_inline_data()
		_t2085 = ptr(_t2086)
	}
	csv_locator_inline_data1226 := _t2085
	var _t2087 *bool
	if p.matchLookaheadLiteral("(", 0) {
		_t2088 := p.parse_csv_locator_skip_missing_files()
		_t2087 = ptr(_t2088)
	}
	csv_locator_skip_missing_files1227 := _t2087
	p.consumeLiteral(")")
	_t2089 := csv_locator_paths1225
	if csv_locator_paths1225 == nil {
		_t2089 = []string{}
	}
	_t2090 := &pb.CSVLocator{Paths: _t2089, InlineData: []byte(deref(csv_locator_inline_data1226, "")), SkipMissingFiles: deref(csv_locator_skip_missing_files1227, false)}
	result1229 := _t2090
	p.recordSpan(int(span_start1228), "CSVLocator")
	return result1229
}

func (p *Parser) parse_csv_locator_paths() []string {
	p.consumeLiteral("(")
	p.consumeLiteral("paths")
	xs1230 := []string{}
	cond1231 := p.matchLookaheadTerminal("STRING", 0)
	for cond1231 {
		item1232 := p.consumeTerminal("STRING").Value.str
		xs1230 = append(xs1230, item1232)
		cond1231 = p.matchLookaheadTerminal("STRING", 0)
	}
	strings1233 := xs1230
	p.consumeLiteral(")")
	return strings1233
}

func (p *Parser) parse_csv_locator_inline_data() string {
	p.consumeLiteral("(")
	p.consumeLiteral("inline_data")
	formatted_string1234 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return formatted_string1234
}

func (p *Parser) parse_csv_locator_skip_missing_files() bool {
	p.consumeLiteral("(")
	p.consumeLiteral("skip_missing_files")
	_t2091 := p.parse_boolean_value()
	boolean_value1235 := _t2091
	p.consumeLiteral(")")
	return boolean_value1235
}

func (p *Parser) parse_csv_config() *pb.CSVConfig {
	span_start1238 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("csv_config")
	_t2092 := p.parse_config_dict()
	config_dict1236 := _t2092
	var _t2093 [][]interface{}
	if p.matchLookaheadLiteral("(", 0) {
		_t2094 := p.parse__storage_integration()
		_t2093 = _t2094
	}
	_storage_integration1237 := _t2093
	p.consumeLiteral(")")
	_t2095 := p.construct_csv_config(config_dict1236, _storage_integration1237)
	result1239 := _t2095
	p.recordSpan(int(span_start1238), "CSVConfig")
	return result1239
}

func (p *Parser) parse__storage_integration() [][]interface{} {
	p.consumeLiteral("(")
	p.consumeLiteral("storage_integration")
	_t2096 := p.parse_config_dict()
	config_dict1240 := _t2096
	p.consumeLiteral(")")
	return config_dict1240
}

func (p *Parser) parse_gnf_columns() []*pb.GNFColumn {
	p.consumeLiteral("(")
	p.consumeLiteral("columns")
	xs1241 := []*pb.GNFColumn{}
	cond1242 := p.matchLookaheadLiteral("(", 0)
	for cond1242 {
		_t2097 := p.parse_gnf_column()
		item1243 := _t2097
		xs1241 = append(xs1241, item1243)
		cond1242 = p.matchLookaheadLiteral("(", 0)
	}
	gnf_columns1244 := xs1241
	p.consumeLiteral(")")
	return gnf_columns1244
}

func (p *Parser) parse_gnf_column() *pb.GNFColumn {
	span_start1251 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("column")
	_t2098 := p.parse_gnf_column_path()
	gnf_column_path1245 := _t2098
	var _t2099 *pb.RelationId
	if (p.matchLookaheadLiteral(":", 0) || p.matchLookaheadTerminal("UINT128", 0)) {
		_t2100 := p.parse_relation_id()
		_t2099 = _t2100
	}
	relation_id1246 := _t2099
	p.consumeLiteral("[")
	xs1247 := []*pb.Type{}
	cond1248 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	for cond1248 {
		_t2101 := p.parse_type()
		item1249 := _t2101
		xs1247 = append(xs1247, item1249)
		cond1248 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	}
	types1250 := xs1247
	p.consumeLiteral("]")
	p.consumeLiteral(")")
	_t2102 := &pb.GNFColumn{ColumnPath: gnf_column_path1245, TargetId: relation_id1246, Types: types1250}
	result1252 := _t2102
	p.recordSpan(int(span_start1251), "GNFColumn")
	return result1252
}

func (p *Parser) parse_gnf_column_path() []string {
	var _t2103 int64
	if p.matchLookaheadLiteral("[", 0) {
		_t2103 = 1
	} else {
		var _t2104 int64
		if p.matchLookaheadTerminal("STRING", 0) {
			_t2104 = 0
		} else {
			_t2104 = -1
		}
		_t2103 = _t2104
	}
	prediction1253 := _t2103
	var _t2105 []string
	if prediction1253 == 1 {
		p.consumeLiteral("[")
		xs1255 := []string{}
		cond1256 := p.matchLookaheadTerminal("STRING", 0)
		for cond1256 {
			item1257 := p.consumeTerminal("STRING").Value.str
			xs1255 = append(xs1255, item1257)
			cond1256 = p.matchLookaheadTerminal("STRING", 0)
		}
		strings1258 := xs1255
		p.consumeLiteral("]")
		_t2105 = strings1258
	} else {
		var _t2106 []string
		if prediction1253 == 0 {
			string1254 := p.consumeTerminal("STRING").Value.str
			_ = string1254
			_t2106 = []string{string1254}
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in gnf_column_path", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2105 = _t2106
	}
	return _t2105
}

func (p *Parser) parse_target_relations() *pb.TargetRelations {
	span_start1262 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("relations")
	_t2107 := p.parse_relation_keys()
	relation_keys1259 := _t2107
	_t2108 := p.parse_relation_body()
	relation_body1260 := _t2108
	var _t2109 *pb.RelationId
	if p.matchLookaheadLiteral("(", 0) {
		_t2110 := p.parse_load_errors()
		_t2109 = _t2110
	}
	load_errors1261 := _t2109
	p.consumeLiteral(")")
	_t2111 := p.construct_relations(relation_keys1259, relation_body1260, load_errors1261)
	result1263 := _t2111
	p.recordSpan(int(span_start1262), "TargetRelations")
	return result1263
}

func (p *Parser) parse_relation_keys() []interface{} {
	var _t2112 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2113 int64
		if p.matchLookaheadLiteral("keys", 1) {
			var _t2114 int64
			if p.matchLookaheadLiteral("synthetic", 2) {
				_t2114 = 1
			} else {
				var _t2115 int64
				if p.matchLookaheadLiteral(")", 2) {
					_t2115 = 0
				} else {
					var _t2116 int64
					if p.matchLookaheadLiteral("(", 2) {
						_t2116 = 0
					} else {
						_t2116 = -1
					}
					_t2115 = _t2116
				}
				_t2114 = _t2115
			}
			_t2113 = _t2114
		} else {
			_t2113 = -1
		}
		_t2112 = _t2113
	} else {
		_t2112 = -1
	}
	prediction1264 := _t2112
	var _t2117 []interface{}
	if prediction1264 == 1 {
		p.consumeLiteral("(")
		p.consumeLiteral("keys")
		p.consumeLiteral("synthetic")
		p.consumeLiteral(")")
		_t2117 = []interface{}{[]*pb.NamedColumn{}, true}
	} else {
		var _t2118 []interface{}
		if prediction1264 == 0 {
			p.consumeLiteral("(")
			p.consumeLiteral("keys")
			xs1265 := []*pb.NamedColumn{}
			cond1266 := p.matchLookaheadLiteral("(", 0)
			for cond1266 {
				_t2119 := p.parse_named_column()
				item1267 := _t2119
				xs1265 = append(xs1265, item1267)
				cond1266 = p.matchLookaheadLiteral("(", 0)
			}
			named_columns1268 := xs1265
			p.consumeLiteral(")")
			_t2118 = []interface{}{named_columns1268, false}
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in relation_keys", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2117 = _t2118
	}
	return _t2117
}

func (p *Parser) parse_named_column() *pb.NamedColumn {
	span_start1271 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("column")
	string1269 := p.consumeTerminal("STRING").Value.str
	_t2120 := p.parse_type()
	type1270 := _t2120
	p.consumeLiteral(")")
	_t2121 := &pb.NamedColumn{Name: string1269, Type: type1270}
	result1272 := _t2121
	p.recordSpan(int(span_start1271), "NamedColumn")
	return result1272
}

func (p *Parser) parse_relation_body() *pb.TargetRelations {
	span_start1277 := int64(p.spanStart())
	var _t2122 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2123 int64
		if p.matchLookaheadLiteral("relation", 1) {
			_t2123 = 0
		} else {
			var _t2124 int64
			if p.matchLookaheadLiteral("inserts", 1) {
				_t2124 = 1
			} else {
				_t2124 = 0
			}
			_t2123 = _t2124
		}
		_t2122 = _t2123
	} else {
		_t2122 = 0
	}
	prediction1273 := _t2122
	var _t2125 *pb.TargetRelations
	if prediction1273 == 1 {
		_t2126 := p.parse_cdc_inserts()
		cdc_inserts1275 := _t2126
		_t2127 := p.parse_cdc_deletes()
		cdc_deletes1276 := _t2127
		_t2128 := p.construct_cdc_relations(cdc_inserts1275, cdc_deletes1276)
		_t2125 = _t2128
	} else {
		var _t2129 *pb.TargetRelations
		if prediction1273 == 0 {
			_t2130 := p.parse_non_cdc_relations()
			non_cdc_relations1274 := _t2130
			_t2131 := p.construct_non_cdc_relations(non_cdc_relations1274)
			_t2129 = _t2131
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in relation_body", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2125 = _t2129
	}
	result1278 := _t2125
	p.recordSpan(int(span_start1277), "TargetRelations")
	return result1278
}

func (p *Parser) parse_non_cdc_relations() []*pb.TargetRelation {
	xs1279 := []*pb.TargetRelation{}
	cond1280 := (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("relation", 1))
	for cond1280 {
		_t2132 := p.parse_target_relation()
		item1281 := _t2132
		xs1279 = append(xs1279, item1281)
		cond1280 = (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("relation", 1))
	}
	return xs1279
}

func (p *Parser) parse_target_relation() *pb.TargetRelation {
	span_start1287 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("relation")
	_t2133 := p.parse_relation_id()
	relation_id1282 := _t2133
	xs1283 := []*pb.NamedColumn{}
	cond1284 := p.matchLookaheadLiteral("(", 0)
	for cond1284 {
		_t2134 := p.parse_named_column()
		item1285 := _t2134
		xs1283 = append(xs1283, item1285)
		cond1284 = p.matchLookaheadLiteral("(", 0)
	}
	named_columns1286 := xs1283
	p.consumeLiteral(")")
	_t2135 := &pb.TargetRelation{TargetId: relation_id1282, Values: named_columns1286}
	result1288 := _t2135
	p.recordSpan(int(span_start1287), "TargetRelation")
	return result1288
}

func (p *Parser) parse_cdc_inserts() []*pb.TargetRelation {
	p.consumeLiteral("(")
	p.consumeLiteral("inserts")
	xs1289 := []*pb.TargetRelation{}
	cond1290 := p.matchLookaheadLiteral("(", 0)
	for cond1290 {
		_t2136 := p.parse_target_relation()
		item1291 := _t2136
		xs1289 = append(xs1289, item1291)
		cond1290 = p.matchLookaheadLiteral("(", 0)
	}
	target_relations1292 := xs1289
	p.consumeLiteral(")")
	return target_relations1292
}

func (p *Parser) parse_cdc_deletes() []*pb.TargetRelation {
	p.consumeLiteral("(")
	p.consumeLiteral("deletes")
	xs1293 := []*pb.TargetRelation{}
	cond1294 := p.matchLookaheadLiteral("(", 0)
	for cond1294 {
		_t2137 := p.parse_target_relation()
		item1295 := _t2137
		xs1293 = append(xs1293, item1295)
		cond1294 = p.matchLookaheadLiteral("(", 0)
	}
	target_relations1296 := xs1293
	p.consumeLiteral(")")
	return target_relations1296
}

func (p *Parser) parse_load_errors() *pb.RelationId {
	span_start1298 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("load_errors")
	_t2138 := p.parse_relation_id()
	relation_id1297 := _t2138
	p.consumeLiteral(")")
	result1299 := relation_id1297
	p.recordSpan(int(span_start1298), "RelationId")
	return result1299
}

func (p *Parser) parse_csv_asof() string {
	p.consumeLiteral("(")
	p.consumeLiteral("asof")
	string1300 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1300
}

func (p *Parser) parse_iceberg_data() *pb.IcebergData {
	span_start1308 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("iceberg_data")
	_t2139 := p.parse_iceberg_locator()
	iceberg_locator1301 := _t2139
	_t2140 := p.parse_iceberg_catalog_config()
	iceberg_catalog_config1302 := _t2140
	var _t2141 []*pb.GNFColumn
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("columns", 1)) {
		_t2142 := p.parse_gnf_columns()
		_t2141 = _t2142
	}
	gnf_columns1303 := _t2141
	var _t2143 *pb.TargetRelations
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("relations", 1)) {
		_t2144 := p.parse_target_relations()
		_t2143 = _t2144
	}
	target_relations1304 := _t2143
	var _t2145 *string
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("from_snapshot", 1)) {
		_t2146 := p.parse_iceberg_from_snapshot()
		_t2145 = ptr(_t2146)
	}
	iceberg_from_snapshot1305 := _t2145
	var _t2147 *string
	if p.matchLookaheadLiteral("(", 0) {
		_t2148 := p.parse_iceberg_to_snapshot()
		_t2147 = ptr(_t2148)
	}
	iceberg_to_snapshot1306 := _t2147
	_t2149 := p.parse_boolean_value()
	boolean_value1307 := _t2149
	p.consumeLiteral(")")
	_t2150 := p.construct_iceberg_data(iceberg_locator1301, iceberg_catalog_config1302, gnf_columns1303, target_relations1304, iceberg_from_snapshot1305, iceberg_to_snapshot1306, boolean_value1307)
	result1309 := _t2150
	p.recordSpan(int(span_start1308), "IcebergData")
	return result1309
}

func (p *Parser) parse_iceberg_locator() *pb.IcebergLocator {
	span_start1313 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("iceberg_locator")
	_t2151 := p.parse_iceberg_locator_table_name()
	iceberg_locator_table_name1310 := _t2151
	_t2152 := p.parse_iceberg_locator_namespace()
	iceberg_locator_namespace1311 := _t2152
	_t2153 := p.parse_iceberg_locator_warehouse()
	iceberg_locator_warehouse1312 := _t2153
	p.consumeLiteral(")")
	_t2154 := &pb.IcebergLocator{TableName: iceberg_locator_table_name1310, Namespace: iceberg_locator_namespace1311, Warehouse: iceberg_locator_warehouse1312}
	result1314 := _t2154
	p.recordSpan(int(span_start1313), "IcebergLocator")
	return result1314
}

func (p *Parser) parse_iceberg_locator_table_name() string {
	p.consumeLiteral("(")
	p.consumeLiteral("table_name")
	string1315 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1315
}

func (p *Parser) parse_iceberg_locator_namespace() []string {
	p.consumeLiteral("(")
	p.consumeLiteral("namespace")
	xs1316 := []string{}
	cond1317 := p.matchLookaheadTerminal("STRING", 0)
	for cond1317 {
		item1318 := p.consumeTerminal("STRING").Value.str
		xs1316 = append(xs1316, item1318)
		cond1317 = p.matchLookaheadTerminal("STRING", 0)
	}
	strings1319 := xs1316
	p.consumeLiteral(")")
	return strings1319
}

func (p *Parser) parse_iceberg_locator_warehouse() string {
	p.consumeLiteral("(")
	p.consumeLiteral("warehouse")
	string1320 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1320
}

func (p *Parser) parse_iceberg_catalog_config() *pb.IcebergCatalogConfig {
	span_start1325 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("iceberg_catalog_config")
	_t2155 := p.parse_iceberg_catalog_uri()
	iceberg_catalog_uri1321 := _t2155
	var _t2156 *string
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("scope", 1)) {
		_t2157 := p.parse_iceberg_catalog_config_scope()
		_t2156 = ptr(_t2157)
	}
	iceberg_catalog_config_scope1322 := _t2156
	_t2158 := p.parse_iceberg_properties()
	iceberg_properties1323 := _t2158
	_t2159 := p.parse_iceberg_auth_properties()
	iceberg_auth_properties1324 := _t2159
	p.consumeLiteral(")")
	_t2160 := p.construct_iceberg_catalog_config(iceberg_catalog_uri1321, iceberg_catalog_config_scope1322, iceberg_properties1323, iceberg_auth_properties1324)
	result1326 := _t2160
	p.recordSpan(int(span_start1325), "IcebergCatalogConfig")
	return result1326
}

func (p *Parser) parse_iceberg_catalog_uri() string {
	p.consumeLiteral("(")
	p.consumeLiteral("catalog_uri")
	string1327 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1327
}

func (p *Parser) parse_iceberg_catalog_config_scope() string {
	p.consumeLiteral("(")
	p.consumeLiteral("scope")
	string1328 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1328
}

func (p *Parser) parse_iceberg_properties() [][]interface{} {
	p.consumeLiteral("(")
	p.consumeLiteral("properties")
	xs1329 := [][]interface{}{}
	cond1330 := p.matchLookaheadLiteral("(", 0)
	for cond1330 {
		_t2161 := p.parse_iceberg_property_entry()
		item1331 := _t2161
		xs1329 = append(xs1329, item1331)
		cond1330 = p.matchLookaheadLiteral("(", 0)
	}
	iceberg_property_entrys1332 := xs1329
	p.consumeLiteral(")")
	return iceberg_property_entrys1332
}

func (p *Parser) parse_iceberg_property_entry() []interface{} {
	p.consumeLiteral("(")
	p.consumeLiteral("prop")
	string1333 := p.consumeTerminal("STRING").Value.str
	string_31334 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return []interface{}{string1333, string_31334}
}

func (p *Parser) parse_iceberg_auth_properties() [][]interface{} {
	p.consumeLiteral("(")
	p.consumeLiteral("auth_properties")
	xs1335 := [][]interface{}{}
	cond1336 := p.matchLookaheadLiteral("(", 0)
	for cond1336 {
		_t2162 := p.parse_iceberg_masked_property_entry()
		item1337 := _t2162
		xs1335 = append(xs1335, item1337)
		cond1336 = p.matchLookaheadLiteral("(", 0)
	}
	iceberg_masked_property_entrys1338 := xs1335
	p.consumeLiteral(")")
	return iceberg_masked_property_entrys1338
}

func (p *Parser) parse_iceberg_masked_property_entry() []interface{} {
	p.consumeLiteral("(")
	p.consumeLiteral("prop")
	string1339 := p.consumeTerminal("STRING").Value.str
	string_31340 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return []interface{}{string1339, string_31340}
}

func (p *Parser) parse_iceberg_from_snapshot() string {
	p.consumeLiteral("(")
	p.consumeLiteral("from_snapshot")
	string1341 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1341
}

func (p *Parser) parse_iceberg_to_snapshot() string {
	p.consumeLiteral("(")
	p.consumeLiteral("to_snapshot")
	string1342 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1342
}

func (p *Parser) parse_undefine() *pb.Undefine {
	span_start1344 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("undefine")
	_t2163 := p.parse_fragment_id()
	fragment_id1343 := _t2163
	p.consumeLiteral(")")
	_t2164 := &pb.Undefine{FragmentId: fragment_id1343}
	result1345 := _t2164
	p.recordSpan(int(span_start1344), "Undefine")
	return result1345
}

func (p *Parser) parse_context() *pb.Context {
	span_start1350 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("context")
	xs1346 := []*pb.RelationId{}
	cond1347 := (p.matchLookaheadLiteral(":", 0) || p.matchLookaheadTerminal("UINT128", 0))
	for cond1347 {
		_t2165 := p.parse_relation_id()
		item1348 := _t2165
		xs1346 = append(xs1346, item1348)
		cond1347 = (p.matchLookaheadLiteral(":", 0) || p.matchLookaheadTerminal("UINT128", 0))
	}
	relation_ids1349 := xs1346
	p.consumeLiteral(")")
	_t2166 := &pb.Context{Relations: relation_ids1349}
	result1351 := _t2166
	p.recordSpan(int(span_start1350), "Context")
	return result1351
}

func (p *Parser) parse_snapshot() *pb.Snapshot {
	span_start1357 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("snapshot")
	_t2167 := p.parse_edb_path()
	edb_path1352 := _t2167
	xs1353 := []*pb.SnapshotMapping{}
	cond1354 := p.matchLookaheadLiteral("[", 0)
	for cond1354 {
		_t2168 := p.parse_snapshot_mapping()
		item1355 := _t2168
		xs1353 = append(xs1353, item1355)
		cond1354 = p.matchLookaheadLiteral("[", 0)
	}
	snapshot_mappings1356 := xs1353
	p.consumeLiteral(")")
	_t2169 := &pb.Snapshot{Prefix: edb_path1352, Mappings: snapshot_mappings1356}
	result1358 := _t2169
	p.recordSpan(int(span_start1357), "Snapshot")
	return result1358
}

func (p *Parser) parse_snapshot_mapping() *pb.SnapshotMapping {
	span_start1361 := int64(p.spanStart())
	_t2170 := p.parse_edb_path()
	edb_path1359 := _t2170
	_t2171 := p.parse_relation_id()
	relation_id1360 := _t2171
	_t2172 := &pb.SnapshotMapping{DestinationPath: edb_path1359, SourceRelation: relation_id1360}
	result1362 := _t2172
	p.recordSpan(int(span_start1361), "SnapshotMapping")
	return result1362
}

func (p *Parser) parse_epoch_reads() []*pb.Read {
	p.consumeLiteral("(")
	p.consumeLiteral("reads")
	xs1363 := []*pb.Read{}
	cond1364 := p.matchLookaheadLiteral("(", 0)
	for cond1364 {
		_t2173 := p.parse_read()
		item1365 := _t2173
		xs1363 = append(xs1363, item1365)
		cond1364 = p.matchLookaheadLiteral("(", 0)
	}
	reads1366 := xs1363
	p.consumeLiteral(")")
	return reads1366
}

func (p *Parser) parse_read() *pb.Read {
	span_start1373 := int64(p.spanStart())
	var _t2174 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2175 int64
		if p.matchLookaheadLiteral("what_if", 1) {
			_t2175 = 2
		} else {
			var _t2176 int64
			if p.matchLookaheadLiteral("output", 1) {
				_t2176 = 1
			} else {
				var _t2177 int64
				if p.matchLookaheadLiteral("export_iceberg", 1) {
					_t2177 = 4
				} else {
					var _t2178 int64
					if p.matchLookaheadLiteral("export", 1) {
						_t2178 = 4
					} else {
						var _t2179 int64
						if p.matchLookaheadLiteral("demand", 1) {
							_t2179 = 0
						} else {
							var _t2180 int64
							if p.matchLookaheadLiteral("abort", 1) {
								_t2180 = 3
							} else {
								_t2180 = -1
							}
							_t2179 = _t2180
						}
						_t2178 = _t2179
					}
					_t2177 = _t2178
				}
				_t2176 = _t2177
			}
			_t2175 = _t2176
		}
		_t2174 = _t2175
	} else {
		_t2174 = -1
	}
	prediction1367 := _t2174
	var _t2181 *pb.Read
	if prediction1367 == 4 {
		_t2182 := p.parse_export()
		export1372 := _t2182
		_t2183 := &pb.Read{}
		_t2183.ReadType = &pb.Read_Export{Export: export1372}
		_t2181 = _t2183
	} else {
		var _t2184 *pb.Read
		if prediction1367 == 3 {
			_t2185 := p.parse_abort()
			abort1371 := _t2185
			_t2186 := &pb.Read{}
			_t2186.ReadType = &pb.Read_Abort{Abort: abort1371}
			_t2184 = _t2186
		} else {
			var _t2187 *pb.Read
			if prediction1367 == 2 {
				_t2188 := p.parse_what_if()
				what_if1370 := _t2188
				_t2189 := &pb.Read{}
				_t2189.ReadType = &pb.Read_WhatIf{WhatIf: what_if1370}
				_t2187 = _t2189
			} else {
				var _t2190 *pb.Read
				if prediction1367 == 1 {
					_t2191 := p.parse_output()
					output1369 := _t2191
					_t2192 := &pb.Read{}
					_t2192.ReadType = &pb.Read_Output{Output: output1369}
					_t2190 = _t2192
				} else {
					var _t2193 *pb.Read
					if prediction1367 == 0 {
						_t2194 := p.parse_demand()
						demand1368 := _t2194
						_t2195 := &pb.Read{}
						_t2195.ReadType = &pb.Read_Demand{Demand: demand1368}
						_t2193 = _t2195
					} else {
						panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in read", p.lookahead(0).Type, p.lookahead(0).Value)})
					}
					_t2190 = _t2193
				}
				_t2187 = _t2190
			}
			_t2184 = _t2187
		}
		_t2181 = _t2184
	}
	result1374 := _t2181
	p.recordSpan(int(span_start1373), "Read")
	return result1374
}

func (p *Parser) parse_demand() *pb.Demand {
	span_start1376 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("demand")
	_t2196 := p.parse_relation_id()
	relation_id1375 := _t2196
	p.consumeLiteral(")")
	_t2197 := &pb.Demand{RelationId: relation_id1375}
	result1377 := _t2197
	p.recordSpan(int(span_start1376), "Demand")
	return result1377
}

func (p *Parser) parse_output() *pb.Output {
	span_start1380 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("output")
	_t2198 := p.parse_name()
	name1378 := _t2198
	_t2199 := p.parse_relation_id()
	relation_id1379 := _t2199
	p.consumeLiteral(")")
	_t2200 := &pb.Output{Name: name1378, RelationId: relation_id1379}
	result1381 := _t2200
	p.recordSpan(int(span_start1380), "Output")
	return result1381
}

func (p *Parser) parse_what_if() *pb.WhatIf {
	span_start1384 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("what_if")
	_t2201 := p.parse_name()
	name1382 := _t2201
	_t2202 := p.parse_epoch()
	epoch1383 := _t2202
	p.consumeLiteral(")")
	_t2203 := &pb.WhatIf{Branch: name1382, Epoch: epoch1383}
	result1385 := _t2203
	p.recordSpan(int(span_start1384), "WhatIf")
	return result1385
}

func (p *Parser) parse_abort() *pb.Abort {
	span_start1388 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("abort")
	var _t2204 *string
	if (p.matchLookaheadLiteral(":", 0) && p.matchLookaheadTerminal("SYMBOL", 1)) {
		_t2205 := p.parse_name()
		_t2204 = ptr(_t2205)
	}
	name1386 := _t2204
	_t2206 := p.parse_relation_id()
	relation_id1387 := _t2206
	p.consumeLiteral(")")
	_t2207 := &pb.Abort{Name: deref(name1386, "abort"), RelationId: relation_id1387}
	result1389 := _t2207
	p.recordSpan(int(span_start1388), "Abort")
	return result1389
}

func (p *Parser) parse_export() *pb.Export {
	span_start1393 := int64(p.spanStart())
	var _t2208 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2209 int64
		if p.matchLookaheadLiteral("export_iceberg", 1) {
			_t2209 = 1
		} else {
			var _t2210 int64
			if p.matchLookaheadLiteral("export", 1) {
				_t2210 = 0
			} else {
				_t2210 = -1
			}
			_t2209 = _t2210
		}
		_t2208 = _t2209
	} else {
		_t2208 = -1
	}
	prediction1390 := _t2208
	var _t2211 *pb.Export
	if prediction1390 == 1 {
		p.consumeLiteral("(")
		p.consumeLiteral("export_iceberg")
		_t2212 := p.parse_export_iceberg_config()
		export_iceberg_config1392 := _t2212
		p.consumeLiteral(")")
		_t2213 := &pb.Export{}
		_t2213.ExportConfig = &pb.Export_IcebergConfig{IcebergConfig: export_iceberg_config1392}
		_t2211 = _t2213
	} else {
		var _t2214 *pb.Export
		if prediction1390 == 0 {
			p.consumeLiteral("(")
			p.consumeLiteral("export")
			_t2215 := p.parse_export_csv_config()
			export_csv_config1391 := _t2215
			p.consumeLiteral(")")
			_t2216 := &pb.Export{}
			_t2216.ExportConfig = &pb.Export_CsvConfig{CsvConfig: export_csv_config1391}
			_t2214 = _t2216
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in export", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2211 = _t2214
	}
	result1394 := _t2211
	p.recordSpan(int(span_start1393), "Export")
	return result1394
}

func (p *Parser) parse_export_csv_config() *pb.ExportCSVConfig {
	span_start1402 := int64(p.spanStart())
	var _t2217 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2218 int64
		if p.matchLookaheadLiteral("export_csv_config_v2", 1) {
			_t2218 = 0
		} else {
			var _t2219 int64
			if p.matchLookaheadLiteral("export_csv_config", 1) {
				_t2219 = 1
			} else {
				_t2219 = -1
			}
			_t2218 = _t2219
		}
		_t2217 = _t2218
	} else {
		_t2217 = -1
	}
	prediction1395 := _t2217
	var _t2220 *pb.ExportCSVConfig
	if prediction1395 == 1 {
		p.consumeLiteral("(")
		p.consumeLiteral("export_csv_config")
		_t2221 := p.parse_export_csv_path()
		export_csv_path1399 := _t2221
		_t2222 := p.parse_export_csv_columns_list()
		export_csv_columns_list1400 := _t2222
		_t2223 := p.parse_config_dict()
		config_dict1401 := _t2223
		p.consumeLiteral(")")
		_t2224 := p.construct_export_csv_config(export_csv_path1399, export_csv_columns_list1400, config_dict1401)
		_t2220 = _t2224
	} else {
		var _t2225 *pb.ExportCSVConfig
		if prediction1395 == 0 {
			p.consumeLiteral("(")
			p.consumeLiteral("export_csv_config_v2")
			_t2226 := p.parse_export_csv_output_location()
			export_csv_output_location1396 := _t2226
			_t2227 := p.parse_export_csv_source()
			export_csv_source1397 := _t2227
			_t2228 := p.parse_csv_config()
			csv_config1398 := _t2228
			p.consumeLiteral(")")
			_t2229 := p.construct_export_csv_config_with_location(export_csv_output_location1396, export_csv_source1397, csv_config1398)
			_t2225 = _t2229
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in export_csv_config", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2220 = _t2225
	}
	result1403 := _t2220
	p.recordSpan(int(span_start1402), "ExportCSVConfig")
	return result1403
}

func (p *Parser) parse_export_csv_output_location() []interface{} {
	var _t2230 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2231 int64
		if p.matchLookaheadLiteral("transaction_output_name", 1) {
			_t2231 = 1
		} else {
			var _t2232 int64
			if p.matchLookaheadLiteral("path", 1) {
				_t2232 = 0
			} else {
				_t2232 = -1
			}
			_t2231 = _t2232
		}
		_t2230 = _t2231
	} else {
		_t2230 = -1
	}
	prediction1404 := _t2230
	var _t2233 []interface{}
	if prediction1404 == 1 {
		p.consumeLiteral("(")
		p.consumeLiteral("transaction_output_name")
		_t2234 := p.parse_name()
		name1406 := _t2234
		p.consumeLiteral(")")
		_t2233 = []interface{}{"", name1406}
	} else {
		var _t2235 []interface{}
		if prediction1404 == 0 {
			p.consumeLiteral("(")
			p.consumeLiteral("path")
			string1405 := p.consumeTerminal("STRING").Value.str
			p.consumeLiteral(")")
			_t2235 = []interface{}{string1405, ""}
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in export_csv_output_location", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2233 = _t2235
	}
	return _t2233
}

func (p *Parser) parse_export_csv_source() *pb.ExportCSVSource {
	span_start1413 := int64(p.spanStart())
	var _t2236 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2237 int64
		if p.matchLookaheadLiteral("table_def", 1) {
			_t2237 = 1
		} else {
			var _t2238 int64
			if p.matchLookaheadLiteral("gnf_columns", 1) {
				_t2238 = 0
			} else {
				_t2238 = -1
			}
			_t2237 = _t2238
		}
		_t2236 = _t2237
	} else {
		_t2236 = -1
	}
	prediction1407 := _t2236
	var _t2239 *pb.ExportCSVSource
	if prediction1407 == 1 {
		p.consumeLiteral("(")
		p.consumeLiteral("table_def")
		_t2240 := p.parse_relation_id()
		relation_id1412 := _t2240
		p.consumeLiteral(")")
		_t2241 := &pb.ExportCSVSource{}
		_t2241.CsvSource = &pb.ExportCSVSource_TableDef{TableDef: relation_id1412}
		_t2239 = _t2241
	} else {
		var _t2242 *pb.ExportCSVSource
		if prediction1407 == 0 {
			p.consumeLiteral("(")
			p.consumeLiteral("gnf_columns")
			xs1408 := []*pb.ExportCSVColumn{}
			cond1409 := p.matchLookaheadLiteral("(", 0)
			for cond1409 {
				_t2243 := p.parse_export_csv_column()
				item1410 := _t2243
				xs1408 = append(xs1408, item1410)
				cond1409 = p.matchLookaheadLiteral("(", 0)
			}
			export_csv_columns1411 := xs1408
			p.consumeLiteral(")")
			_t2244 := &pb.ExportCSVColumns{Columns: export_csv_columns1411}
			_t2245 := &pb.ExportCSVSource{}
			_t2245.CsvSource = &pb.ExportCSVSource_GnfColumns{GnfColumns: _t2244}
			_t2242 = _t2245
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in export_csv_source", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2239 = _t2242
	}
	result1414 := _t2239
	p.recordSpan(int(span_start1413), "ExportCSVSource")
	return result1414
}

func (p *Parser) parse_export_csv_column() *pb.ExportCSVColumn {
	span_start1417 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("column")
	string1415 := p.consumeTerminal("STRING").Value.str
	_t2246 := p.parse_relation_id()
	relation_id1416 := _t2246
	p.consumeLiteral(")")
	_t2247 := &pb.ExportCSVColumn{ColumnName: string1415, ColumnData: relation_id1416}
	result1418 := _t2247
	p.recordSpan(int(span_start1417), "ExportCSVColumn")
	return result1418
}

func (p *Parser) parse_export_csv_path() string {
	p.consumeLiteral("(")
	p.consumeLiteral("path")
	string1419 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1419
}

func (p *Parser) parse_export_csv_columns_list() []*pb.ExportCSVColumn {
	p.consumeLiteral("(")
	p.consumeLiteral("columns")
	xs1420 := []*pb.ExportCSVColumn{}
	cond1421 := p.matchLookaheadLiteral("(", 0)
	for cond1421 {
		_t2248 := p.parse_export_csv_column()
		item1422 := _t2248
		xs1420 = append(xs1420, item1422)
		cond1421 = p.matchLookaheadLiteral("(", 0)
	}
	export_csv_columns1423 := xs1420
	p.consumeLiteral(")")
	return export_csv_columns1423
}

func (p *Parser) parse_export_iceberg_config() *pb.ExportIcebergConfig {
	span_start1429 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("export_iceberg_config")
	_t2249 := p.parse_iceberg_locator()
	iceberg_locator1424 := _t2249
	_t2250 := p.parse_iceberg_catalog_config()
	iceberg_catalog_config1425 := _t2250
	_t2251 := p.parse_export_iceberg_table_def()
	export_iceberg_table_def1426 := _t2251
	_t2252 := p.parse_iceberg_table_properties()
	iceberg_table_properties1427 := _t2252
	var _t2253 [][]interface{}
	if p.matchLookaheadLiteral("{", 0) {
		_t2254 := p.parse_config_dict()
		_t2253 = _t2254
	}
	config_dict1428 := _t2253
	p.consumeLiteral(")")
	_t2255 := p.construct_export_iceberg_config_full(iceberg_locator1424, iceberg_catalog_config1425, export_iceberg_table_def1426, iceberg_table_properties1427, config_dict1428)
	result1430 := _t2255
	p.recordSpan(int(span_start1429), "ExportIcebergConfig")
	return result1430
}

func (p *Parser) parse_export_iceberg_table_def() *pb.RelationId {
	span_start1432 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("table_def")
	_t2256 := p.parse_relation_id()
	relation_id1431 := _t2256
	p.consumeLiteral(")")
	result1433 := relation_id1431
	p.recordSpan(int(span_start1432), "RelationId")
	return result1433
}

func (p *Parser) parse_iceberg_table_properties() [][]interface{} {
	p.consumeLiteral("(")
	p.consumeLiteral("table_properties")
	xs1434 := [][]interface{}{}
	cond1435 := p.matchLookaheadLiteral("(", 0)
	for cond1435 {
		_t2257 := p.parse_iceberg_property_entry()
		item1436 := _t2257
		xs1434 = append(xs1434, item1436)
		cond1435 = p.matchLookaheadLiteral("(", 0)
	}
	iceberg_property_entrys1437 := xs1434
	p.consumeLiteral(")")
	return iceberg_property_entrys1437
}


// ParseTransaction parses the input string and returns (result, provenance, error).
func ParseTransaction(input string) (result *pb.Transaction, provenance map[int]Span, err error) {
	defer func() {
		if r := recover(); r != nil {
			if pe, ok := r.(ParseError); ok {
				err = pe
				return
			}
			panic(r)
		}
	}()

	lexer := NewLexer(input)
	parser := NewParser(lexer.tokens, input)
	result = parser.parse_transaction()

	// Check for unconsumed tokens (except EOF)
	if parser.pos < len(parser.tokens) {
		remainingToken := parser.lookahead(0)
		if remainingToken.Type != "$" {
			return nil, nil, ParseError{msg: fmt.Sprintf("Unexpected token at end of input: %v", remainingToken)}
		}
	}
	return result, parser.Provenance, nil
}

// ParseFragment parses the input string and returns (result, provenance, error).
func ParseFragment(input string) (result *pb.Fragment, provenance map[int]Span, err error) {
	defer func() {
		if r := recover(); r != nil {
			if pe, ok := r.(ParseError); ok {
				err = pe
				return
			}
			panic(r)
		}
	}()

	lexer := NewLexer(input)
	parser := NewParser(lexer.tokens, input)
	result = parser.parse_fragment()

	// Check for unconsumed tokens (except EOF)
	if parser.pos < len(parser.tokens) {
		remainingToken := parser.lookahead(0)
		if remainingToken.Type != "$" {
			return nil, nil, ParseError{msg: fmt.Sprintf("Unexpected token at end of input: %v", remainingToken)}
		}
	}
	return result, parser.Provenance, nil
}

// Parse parses the input string and returns (result, provenance, error).
func Parse(input string) (result *pb.Transaction, provenance map[int]Span, err error) {
	return ParseTransaction(input)
}
