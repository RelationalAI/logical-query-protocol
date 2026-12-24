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
	var _t2265 interface{}
	if value == nil {
		return int32(default_)
	}
	_ = _t2265
	var _t2266 interface{}
	if hasProtoField(value, "int32_value") {
		return value.GetInt32Value()
	}
	_ = _t2266
	panic(ParseError{msg: "expected an int32 value (e.g. `1i32`) for this config field"})
}

func (p *Parser) _extract_value_int64(value *pb.Value, default_ int64) int64 {
	var _t2267 interface{}
	if (value != nil && hasProtoField(value, "int_value")) {
		return value.GetIntValue()
	}
	_ = _t2267
	return default_
}

func (p *Parser) _extract_value_string(value *pb.Value, default_ string) string {
	var _t2268 interface{}
	if (value != nil && hasProtoField(value, "string_value")) {
		return value.GetStringValue()
	}
	_ = _t2268
	return default_
}

func (p *Parser) _extract_value_boolean(value *pb.Value, default_ bool) bool {
	var _t2269 interface{}
	if (value != nil && hasProtoField(value, "boolean_value")) {
		return value.GetBooleanValue()
	}
	_ = _t2269
	return default_
}

func (p *Parser) _extract_value_string_list(value *pb.Value, default_ []string) []string {
	var _t2270 interface{}
	if (value != nil && hasProtoField(value, "string_value")) {
		return []string{value.GetStringValue()}
	}
	_ = _t2270
	return default_
}

func (p *Parser) _try_extract_value_int64(value *pb.Value) *int64 {
	var _t2271 interface{}
	if (value != nil && hasProtoField(value, "int_value")) {
		return ptr(value.GetIntValue())
	}
	_ = _t2271
	return nil
}

func (p *Parser) _try_extract_value_float64(value *pb.Value) *float64 {
	var _t2272 interface{}
	if (value != nil && hasProtoField(value, "float_value")) {
		return ptr(value.GetFloatValue())
	}
	_ = _t2272
	return nil
}

func (p *Parser) _try_extract_value_bytes(value *pb.Value) []byte {
	var _t2273 interface{}
	if (value != nil && hasProtoField(value, "string_value")) {
		return []byte(value.GetStringValue())
	}
	_ = _t2273
	return nil
}

func (p *Parser) _try_extract_value_uint128(value *pb.Value) *pb.UInt128Value {
	var _t2274 interface{}
	if (value != nil && hasProtoField(value, "uint128_value")) {
		return value.GetUint128Value()
	}
	_ = _t2274
	return nil
}

func (p *Parser) construct_non_cdc_relations(targets []*pb.TargetRelation) *pb.TargetRelations {
	_t2275 := &pb.PlainTargets{Targets: targets}
	_t2276 := &pb.TargetRelations{Keys: []*pb.NamedColumn{}}
	_t2276.Body = &pb.TargetRelations_Plain{Plain: _t2275}
	return _t2276
}

func (p *Parser) construct_cdc_relations(inserts []*pb.TargetRelation, deletes []*pb.TargetRelation) *pb.TargetRelations {
	_t2277 := &pb.CDCTargets{Inserts: inserts, Deletes: deletes}
	_t2278 := &pb.TargetRelations{Keys: []*pb.NamedColumn{}}
	_t2278.Body = &pb.TargetRelations_Cdc{Cdc: _t2277}
	return _t2278
}

func (p *Parser) construct_relations(keys []interface{}, body *pb.TargetRelations, load_errors_opt *pb.RelationId) *pb.TargetRelations {
	var _t2279 interface{}
	if hasProtoField(body, "plain") {
		_t2280 := &pb.TargetRelations{Keys: keys[0].([]*pb.NamedColumn), SyntheticKey: keys[1].(bool), LoadErrors: load_errors_opt}
		_t2280.Body = &pb.TargetRelations_Plain{Plain: body.GetPlain()}
		return _t2280
	}
	_ = _t2279
	_t2281 := &pb.TargetRelations{Keys: keys[0].([]*pb.NamedColumn), SyntheticKey: keys[1].(bool), LoadErrors: load_errors_opt}
	_t2281.Body = &pb.TargetRelations_Cdc{Cdc: body.GetCdc()}
	return _t2281
}

func (p *Parser) construct_csv_data(locator *pb.CSVLocator, config *pb.CSVConfig, columns_opt []*pb.GNFColumn, relations_opt *pb.TargetRelations, asof string) *pb.CSVData {
	var _t2282 interface{}
	if (columns_opt != nil && relations_opt != nil) {
		panic(ParseError{msg: "csv_data takes either `(columns ...)` or `(relations ...)`, not both"})
	}
	_ = _t2282
	_t2283 := columns_opt
	if columns_opt == nil {
		_t2283 = []*pb.GNFColumn{}
	}
	_t2284 := &pb.CSVData{Locator: locator, Config: config, Columns: _t2283, Asof: asof, Relations: relations_opt}
	return _t2284
}

func (p *Parser) construct_csv_config(config_dict [][]interface{}, storage_integration_opt [][]interface{}) *pb.CSVConfig {
	config := dictFromList(config_dict)
	_t2285 := p._extract_value_int32(dictGetValue(config, "csv_header_row"), 1)
	header_row := _t2285
	_t2286 := p._extract_value_int64(dictGetValue(config, "csv_skip"), 0)
	skip := _t2286
	_t2287 := p._extract_value_string(dictGetValue(config, "csv_new_line"), "")
	new_line := _t2287
	_t2288 := p._extract_value_string(dictGetValue(config, "csv_delimiter"), ",")
	delimiter := _t2288
	_t2289 := p._extract_value_string(dictGetValue(config, "csv_quotechar"), "\"")
	quotechar := _t2289
	_t2290 := p._extract_value_string(dictGetValue(config, "csv_escapechar"), "\"")
	escapechar := _t2290
	_t2291 := p._extract_value_string(dictGetValue(config, "csv_comment"), "")
	comment := _t2291
	_t2292 := p._extract_value_string_list(dictGetValue(config, "csv_missing_strings"), []string{})
	missing_strings := _t2292
	_t2293 := p._extract_value_string(dictGetValue(config, "csv_decimal_separator"), ".")
	decimal_separator := _t2293
	_t2294 := p._extract_value_string(dictGetValue(config, "csv_encoding"), "utf-8")
	encoding := _t2294
	_t2295 := p._extract_value_string(dictGetValue(config, "csv_compression"), "")
	compression := _t2295
	_t2296 := p._extract_value_int64(dictGetValue(config, "csv_partition_size_mb"), 0)
	partition_size_mb := _t2296
	_t2297 := p.construct_csv_storage_integration(storage_integration_opt)
	storage_integration := _t2297
	_t2298 := &pb.CSVConfig{HeaderRow: header_row, Skip: skip, NewLine: new_line, Delimiter: delimiter, Quotechar: quotechar, Escapechar: escapechar, Comment: comment, MissingStrings: missing_strings, DecimalSeparator: decimal_separator, Encoding: encoding, Compression: compression, PartitionSizeMb: partition_size_mb, StorageIntegration: storage_integration}
	return _t2298
}

func (p *Parser) construct_csv_storage_integration(storage_integration_opt [][]interface{}) *pb.StorageIntegration {
	var _t2299 interface{}
	if storage_integration_opt == nil {
		return nil
	}
	_ = _t2299
	config := dictFromList(storage_integration_opt)
	_t2300 := p._extract_value_string(dictGetValue(config, "provider"), "")
	_t2301 := p._extract_value_string(dictGetValue(config, "azure_sas_token"), "")
	_t2302 := p._extract_value_string(dictGetValue(config, "s3_region"), "")
	_t2303 := p._extract_value_string(dictGetValue(config, "s3_access_key_id"), "")
	_t2304 := p._extract_value_string(dictGetValue(config, "s3_secret_access_key"), "")
	_t2305 := &pb.StorageIntegration{Provider: _t2300, AzureSasToken: _t2301, S3Region: _t2302, S3AccessKeyId: _t2303, S3SecretAccessKey: _t2304}
	return _t2305
}

func (p *Parser) construct_betree_info(key_types []*pb.Type, value_types []*pb.Type, config_dict [][]interface{}) *pb.BeTreeInfo {
	config := dictFromList(config_dict)
	_t2306 := p._try_extract_value_float64(dictGetValue(config, "betree_config_epsilon"))
	epsilon := _t2306
	_t2307 := p._try_extract_value_int64(dictGetValue(config, "betree_config_max_pivots"))
	max_pivots := _t2307
	_t2308 := p._try_extract_value_int64(dictGetValue(config, "betree_config_max_deltas"))
	max_deltas := _t2308
	_t2309 := p._try_extract_value_int64(dictGetValue(config, "betree_config_max_leaf"))
	max_leaf := _t2309
	_t2310 := &pb.BeTreeConfig{Epsilon: deref(epsilon, 0.0), MaxPivots: deref(max_pivots, 0), MaxDeltas: deref(max_deltas, 0), MaxLeaf: deref(max_leaf, 0)}
	storage_config := _t2310
	_t2311 := p._try_extract_value_uint128(dictGetValue(config, "betree_locator_root_pageid"))
	root_pageid := _t2311
	_t2312 := p._try_extract_value_bytes(dictGetValue(config, "betree_locator_inline_data"))
	inline_data := _t2312
	_t2313 := p._try_extract_value_int64(dictGetValue(config, "betree_locator_element_count"))
	element_count := _t2313
	_t2314 := p._try_extract_value_int64(dictGetValue(config, "betree_locator_tree_height"))
	tree_height := _t2314
	_t2315 := &pb.BeTreeLocator{ElementCount: deref(element_count, 0), TreeHeight: deref(tree_height, 0)}
	if root_pageid != nil {
		_t2315.Location = &pb.BeTreeLocator_RootPageid{RootPageid: root_pageid}
	} else {
		_t2315.Location = &pb.BeTreeLocator_InlineData{InlineData: inline_data}
	}
	relation_locator := _t2315
	_t2316 := &pb.BeTreeInfo{KeyTypes: key_types, ValueTypes: value_types, StorageConfig: storage_config, RelationLocator: relation_locator}
	return _t2316
}

func (p *Parser) default_configure() *pb.Configure {
	_t2317 := &pb.IVMConfig{Level: pb.MaintenanceLevel_MAINTENANCE_LEVEL_OFF}
	ivm_config := _t2317
	_t2318 := &pb.Configure{SemanticsVersion: 0, IvmConfig: ivm_config}
	return _t2318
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
	_t2319 := &pb.IVMConfig{Level: maintenance_level}
	ivm_config := _t2319
	_t2320 := p._extract_value_int64(dictGetValue(config, "semantics_version"), 0)
	semantics_version := _t2320
	config_values_pairs := [][]interface{}{}
	for _, pair := range config_dict {
		if (pair[0].(string) != "semantics_version" && pair[0].(string) != "ivm.maintenance_level") {
			config_values_pairs = append(config_values_pairs, pair)
		}
	}
	configuration_values := valueMapFromPairs(config_values_pairs)
	_t2321 := &pb.Configure{SemanticsVersion: semantics_version, IvmConfig: ivm_config, ConfigurationValues: configuration_values}
	return _t2321
}

func (p *Parser) construct_export_csv_config(path string, columns []*pb.ExportCSVColumn, config_dict [][]interface{}) *pb.ExportCSVConfig {
	config := dictFromList(config_dict)
	_t2322 := p._extract_value_int64(dictGetValue(config, "partition_size"), 0)
	partition_size := _t2322
	_t2323 := p._extract_value_string(dictGetValue(config, "compression"), "")
	compression := _t2323
	_t2324 := p._extract_value_boolean(dictGetValue(config, "syntax_header_row"), true)
	syntax_header_row := _t2324
	_t2325 := p._extract_value_string(dictGetValue(config, "syntax_missing_string"), "")
	syntax_missing_string := _t2325
	_t2326 := p._extract_value_string(dictGetValue(config, "syntax_delim"), ",")
	syntax_delim := _t2326
	_t2327 := p._extract_value_string(dictGetValue(config, "syntax_quotechar"), "\"")
	syntax_quotechar := _t2327
	_t2328 := p._extract_value_string(dictGetValue(config, "syntax_escapechar"), "\\")
	syntax_escapechar := _t2328
	_t2329 := &pb.ExportCSVConfig{Path: path, DataColumns: columns, PartitionSize: ptr(partition_size), Compression: ptr(compression), SyntaxHeaderRow: ptr(syntax_header_row), SyntaxMissingString: ptr(syntax_missing_string), SyntaxDelim: ptr(syntax_delim), SyntaxQuotechar: ptr(syntax_quotechar), SyntaxEscapechar: ptr(syntax_escapechar)}
	return _t2329
}

func (p *Parser) construct_export_csv_config_with_location(location []interface{}, exact_path bool, csv_source *pb.ExportCSVSource, csv_config *pb.CSVConfig) *pb.ExportCSVConfig {
	_t2330 := &pb.ExportCSVConfig{Path: location[0].(string), TransactionOutputName: location[1].(string), ExactPath: exact_path, CsvSource: csv_source, CsvConfig: csv_config}
	return _t2330
}

func (p *Parser) construct_iceberg_catalog_config(catalog_uri string, scope_opt *string, property_pairs [][]interface{}, auth_property_pairs [][]interface{}) *pb.IcebergCatalogConfig {
	props := stringMapFromPairs(property_pairs)
	auth_props := stringMapFromPairs(auth_property_pairs)
	_t2331 := &pb.IcebergCatalogConfig{CatalogUri: catalog_uri, Scope: ptr(deref(scope_opt, "")), Properties: props, AuthProperties: auth_props}
	return _t2331
}

func (p *Parser) construct_iceberg_data(locator *pb.IcebergLocator, config *pb.IcebergCatalogConfig, columns_opt []*pb.GNFColumn, relations_opt *pb.TargetRelations, from_snapshot_opt *string, to_snapshot_opt *string, returns_delta bool) *pb.IcebergData {
	var _t2332 interface{}
	if (columns_opt != nil && relations_opt != nil) {
		panic(ParseError{msg: "iceberg_data takes either `(columns ...)` or `(relations ...)`, not both"})
	}
	_ = _t2332
	_t2333 := columns_opt
	if columns_opt == nil {
		_t2333 = []*pb.GNFColumn{}
	}
	_t2334 := &pb.IcebergData{Locator: locator, Config: config, Columns: _t2333, FromSnapshot: ptr(deref(from_snapshot_opt, "")), ToSnapshot: ptr(deref(to_snapshot_opt, "")), ReturnsDelta: returns_delta, Relations: relations_opt}
	return _t2334
}

func (p *Parser) construct_export_iceberg_config_full(locator *pb.IcebergLocator, config *pb.IcebergCatalogConfig, table_def *pb.RelationId, table_property_pairs [][]interface{}, config_dict [][]interface{}) *pb.ExportIcebergConfig {
	_t2335 := config_dict
	if config_dict == nil {
		_t2335 = [][]interface{}{}
	}
	cfg := dictFromList(_t2335)
	_t2336 := p._extract_value_string(dictGetValue(cfg, "prefix"), "")
	prefix := _t2336
	_t2337 := p._extract_value_int64(dictGetValue(cfg, "target_file_size_bytes"), 0)
	target_file_size_bytes := _t2337
	_t2338 := p._extract_value_string(dictGetValue(cfg, "compression"), "")
	compression := _t2338
	table_props := stringMapFromPairs(table_property_pairs)
	_t2339 := &pb.ExportIcebergConfig{Locator: locator, Config: config, TableDef: table_def, Prefix: ptr(prefix), TargetFileSizeBytes: ptr(target_file_size_bytes), Compression: compression, TableProperties: table_props}
	return _t2339
}

// --- Parse functions ---

func (p *Parser) parse_transaction() *pb.Transaction {
	span_start727 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("transaction")
	var _t1442 *pb.Configure
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("configure", 1)) {
		_t1443 := p.parse_configure()
		_t1442 = _t1443
	}
	configure721 := _t1442
	var _t1444 *pb.Sync
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("sync", 1)) {
		_t1445 := p.parse_sync()
		_t1444 = _t1445
	}
	sync722 := _t1444
	xs723 := []*pb.Epoch{}
	cond724 := p.matchLookaheadLiteral("(", 0)
	for cond724 {
		_t1446 := p.parse_epoch()
		item725 := _t1446
		xs723 = append(xs723, item725)
		cond724 = p.matchLookaheadLiteral("(", 0)
	}
	epochs726 := xs723
	p.consumeLiteral(")")
	_t1447 := p.default_configure()
	_t1448 := configure721
	if configure721 == nil {
		_t1448 = _t1447
	}
	_t1449 := &pb.Transaction{Epochs: epochs726, Configure: _t1448, Sync: sync722}
	result728 := _t1449
	p.recordSpan(int(span_start727), "Transaction")
	return result728
}

func (p *Parser) parse_configure() *pb.Configure {
	span_start730 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("configure")
	_t1450 := p.parse_config_dict()
	config_dict729 := _t1450
	p.consumeLiteral(")")
	_t1451 := p.construct_configure(config_dict729)
	result731 := _t1451
	p.recordSpan(int(span_start730), "Configure")
	return result731
}

func (p *Parser) parse_config_dict() [][]interface{} {
	p.consumeLiteral("{")
	xs732 := [][]interface{}{}
	cond733 := p.matchLookaheadLiteral(":", 0)
	for cond733 {
		_t1452 := p.parse_config_key_value()
		item734 := _t1452
		xs732 = append(xs732, item734)
		cond733 = p.matchLookaheadLiteral(":", 0)
	}
	config_key_values735 := xs732
	p.consumeLiteral("}")
	return config_key_values735
}

func (p *Parser) parse_config_key_value() []interface{} {
	p.consumeLiteral(":")
	symbol736 := p.consumeTerminal("SYMBOL").Value.str
	_t1453 := p.parse_raw_value()
	raw_value737 := _t1453
	return []interface{}{symbol736, raw_value737}
}

func (p *Parser) parse_raw_value() *pb.Value {
	span_start751 := int64(p.spanStart())
	var _t1454 int64
	if p.matchLookaheadLiteral("true", 0) {
		_t1454 = 12
	} else {
		var _t1455 int64
		if p.matchLookaheadLiteral("missing", 0) {
			_t1455 = 11
		} else {
			var _t1456 int64
			if p.matchLookaheadLiteral("false", 0) {
				_t1456 = 12
			} else {
				var _t1457 int64
				if p.matchLookaheadLiteral("(", 0) {
					var _t1458 int64
					if p.matchLookaheadLiteral("datetime", 1) {
						_t1458 = 1
					} else {
						var _t1459 int64
						if p.matchLookaheadLiteral("date", 1) {
							_t1459 = 0
						} else {
							_t1459 = -1
						}
						_t1458 = _t1459
					}
					_t1457 = _t1458
				} else {
					var _t1460 int64
					if p.matchLookaheadTerminal("UINT32", 0) {
						_t1460 = 7
					} else {
						var _t1461 int64
						if p.matchLookaheadTerminal("UINT128", 0) {
							_t1461 = 8
						} else {
							var _t1462 int64
							if p.matchLookaheadTerminal("STRING", 0) {
								_t1462 = 2
							} else {
								var _t1463 int64
								if p.matchLookaheadTerminal("INT32", 0) {
									_t1463 = 3
								} else {
									var _t1464 int64
									if p.matchLookaheadTerminal("INT128", 0) {
										_t1464 = 9
									} else {
										var _t1465 int64
										if p.matchLookaheadTerminal("INT", 0) {
											_t1465 = 4
										} else {
											var _t1466 int64
											if p.matchLookaheadTerminal("FLOAT32", 0) {
												_t1466 = 5
											} else {
												var _t1467 int64
												if p.matchLookaheadTerminal("FLOAT", 0) {
													_t1467 = 6
												} else {
													var _t1468 int64
													if p.matchLookaheadTerminal("DECIMAL", 0) {
														_t1468 = 10
													} else {
														_t1468 = -1
													}
													_t1467 = _t1468
												}
												_t1466 = _t1467
											}
											_t1465 = _t1466
										}
										_t1464 = _t1465
									}
									_t1463 = _t1464
								}
								_t1462 = _t1463
							}
							_t1461 = _t1462
						}
						_t1460 = _t1461
					}
					_t1457 = _t1460
				}
				_t1456 = _t1457
			}
			_t1455 = _t1456
		}
		_t1454 = _t1455
	}
	prediction738 := _t1454
	var _t1469 *pb.Value
	if prediction738 == 12 {
		_t1470 := p.parse_boolean_value()
		boolean_value750 := _t1470
		_t1471 := &pb.Value{}
		_t1471.Value = &pb.Value_BooleanValue{BooleanValue: boolean_value750}
		_t1469 = _t1471
	} else {
		var _t1472 *pb.Value
		if prediction738 == 11 {
			p.consumeLiteral("missing")
			_t1473 := &pb.MissingValue{}
			_t1474 := &pb.Value{}
			_t1474.Value = &pb.Value_MissingValue{MissingValue: _t1473}
			_t1472 = _t1474
		} else {
			var _t1475 *pb.Value
			if prediction738 == 10 {
				decimal749 := p.consumeTerminal("DECIMAL").Value.decimal
				_t1476 := &pb.Value{}
				_t1476.Value = &pb.Value_DecimalValue{DecimalValue: decimal749}
				_t1475 = _t1476
			} else {
				var _t1477 *pb.Value
				if prediction738 == 9 {
					int128748 := p.consumeTerminal("INT128").Value.int128
					_t1478 := &pb.Value{}
					_t1478.Value = &pb.Value_Int128Value{Int128Value: int128748}
					_t1477 = _t1478
				} else {
					var _t1479 *pb.Value
					if prediction738 == 8 {
						uint128747 := p.consumeTerminal("UINT128").Value.uint128
						_t1480 := &pb.Value{}
						_t1480.Value = &pb.Value_Uint128Value{Uint128Value: uint128747}
						_t1479 = _t1480
					} else {
						var _t1481 *pb.Value
						if prediction738 == 7 {
							uint32746 := p.consumeTerminal("UINT32").Value.u32
							_t1482 := &pb.Value{}
							_t1482.Value = &pb.Value_Uint32Value{Uint32Value: uint32746}
							_t1481 = _t1482
						} else {
							var _t1483 *pb.Value
							if prediction738 == 6 {
								float745 := p.consumeTerminal("FLOAT").Value.f64
								_t1484 := &pb.Value{}
								_t1484.Value = &pb.Value_FloatValue{FloatValue: float745}
								_t1483 = _t1484
							} else {
								var _t1485 *pb.Value
								if prediction738 == 5 {
									float32744 := p.consumeTerminal("FLOAT32").Value.f32
									_t1486 := &pb.Value{}
									_t1486.Value = &pb.Value_Float32Value{Float32Value: float32744}
									_t1485 = _t1486
								} else {
									var _t1487 *pb.Value
									if prediction738 == 4 {
										int743 := p.consumeTerminal("INT").Value.i64
										_t1488 := &pb.Value{}
										_t1488.Value = &pb.Value_IntValue{IntValue: int743}
										_t1487 = _t1488
									} else {
										var _t1489 *pb.Value
										if prediction738 == 3 {
											int32742 := p.consumeTerminal("INT32").Value.i32
											_t1490 := &pb.Value{}
											_t1490.Value = &pb.Value_Int32Value{Int32Value: int32742}
											_t1489 = _t1490
										} else {
											var _t1491 *pb.Value
											if prediction738 == 2 {
												string741 := p.consumeTerminal("STRING").Value.str
												_t1492 := &pb.Value{}
												_t1492.Value = &pb.Value_StringValue{StringValue: string741}
												_t1491 = _t1492
											} else {
												var _t1493 *pb.Value
												if prediction738 == 1 {
													_t1494 := p.parse_raw_datetime()
													raw_datetime740 := _t1494
													_t1495 := &pb.Value{}
													_t1495.Value = &pb.Value_DatetimeValue{DatetimeValue: raw_datetime740}
													_t1493 = _t1495
												} else {
													var _t1496 *pb.Value
													if prediction738 == 0 {
														_t1497 := p.parse_raw_date()
														raw_date739 := _t1497
														_t1498 := &pb.Value{}
														_t1498.Value = &pb.Value_DateValue{DateValue: raw_date739}
														_t1496 = _t1498
													} else {
														panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in raw_value", p.lookahead(0).Type, p.lookahead(0).Value)})
													}
													_t1493 = _t1496
												}
												_t1491 = _t1493
											}
											_t1489 = _t1491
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
			_t1472 = _t1475
		}
		_t1469 = _t1472
	}
	result752 := _t1469
	p.recordSpan(int(span_start751), "Value")
	return result752
}

func (p *Parser) parse_raw_date() *pb.DateValue {
	span_start756 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("date")
	int753 := p.consumeTerminal("INT").Value.i64
	int_3754 := p.consumeTerminal("INT").Value.i64
	int_4755 := p.consumeTerminal("INT").Value.i64
	p.consumeLiteral(")")
	_t1499 := &pb.DateValue{Year: int32(int753), Month: int32(int_3754), Day: int32(int_4755)}
	result757 := _t1499
	p.recordSpan(int(span_start756), "DateValue")
	return result757
}

func (p *Parser) parse_raw_datetime() *pb.DateTimeValue {
	span_start765 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("datetime")
	int758 := p.consumeTerminal("INT").Value.i64
	int_3759 := p.consumeTerminal("INT").Value.i64
	int_4760 := p.consumeTerminal("INT").Value.i64
	int_5761 := p.consumeTerminal("INT").Value.i64
	int_6762 := p.consumeTerminal("INT").Value.i64
	int_7763 := p.consumeTerminal("INT").Value.i64
	var _t1500 *int64
	if p.matchLookaheadTerminal("INT", 0) {
		_t1500 = ptr(p.consumeTerminal("INT").Value.i64)
	}
	int_8764 := _t1500
	p.consumeLiteral(")")
	_t1501 := &pb.DateTimeValue{Year: int32(int758), Month: int32(int_3759), Day: int32(int_4760), Hour: int32(int_5761), Minute: int32(int_6762), Second: int32(int_7763), Microsecond: int32(deref(int_8764, 0))}
	result766 := _t1501
	p.recordSpan(int(span_start765), "DateTimeValue")
	return result766
}

func (p *Parser) parse_boolean_value() bool {
	var _t1502 int64
	if p.matchLookaheadLiteral("true", 0) {
		_t1502 = 0
	} else {
		var _t1503 int64
		if p.matchLookaheadLiteral("false", 0) {
			_t1503 = 1
		} else {
			_t1503 = -1
		}
		_t1502 = _t1503
	}
	prediction767 := _t1502
	var _t1504 bool
	if prediction767 == 1 {
		p.consumeLiteral("false")
		_t1504 = false
	} else {
		var _t1505 bool
		if prediction767 == 0 {
			p.consumeLiteral("true")
			_t1505 = true
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in boolean_value", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t1504 = _t1505
	}
	return _t1504
}

func (p *Parser) parse_sync() *pb.Sync {
	span_start772 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("sync")
	xs768 := []*pb.FragmentId{}
	cond769 := p.matchLookaheadLiteral(":", 0)
	for cond769 {
		_t1506 := p.parse_fragment_id()
		item770 := _t1506
		xs768 = append(xs768, item770)
		cond769 = p.matchLookaheadLiteral(":", 0)
	}
	fragment_ids771 := xs768
	p.consumeLiteral(")")
	_t1507 := &pb.Sync{Fragments: fragment_ids771}
	result773 := _t1507
	p.recordSpan(int(span_start772), "Sync")
	return result773
}

func (p *Parser) parse_fragment_id() *pb.FragmentId {
	span_start775 := int64(p.spanStart())
	p.consumeLiteral(":")
	symbol774 := p.consumeTerminal("SYMBOL").Value.str
	result776 := &pb.FragmentId{Id: []byte(symbol774)}
	p.recordSpan(int(span_start775), "FragmentId")
	return result776
}

func (p *Parser) parse_epoch() *pb.Epoch {
	span_start779 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("epoch")
	var _t1508 []*pb.Write
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("writes", 1)) {
		_t1509 := p.parse_epoch_writes()
		_t1508 = _t1509
	}
	epoch_writes777 := _t1508
	var _t1510 []*pb.Read
	if p.matchLookaheadLiteral("(", 0) {
		_t1511 := p.parse_epoch_reads()
		_t1510 = _t1511
	}
	epoch_reads778 := _t1510
	p.consumeLiteral(")")
	_t1512 := epoch_writes777
	if epoch_writes777 == nil {
		_t1512 = []*pb.Write{}
	}
	_t1513 := epoch_reads778
	if epoch_reads778 == nil {
		_t1513 = []*pb.Read{}
	}
	_t1514 := &pb.Epoch{Writes: _t1512, Reads: _t1513}
	result780 := _t1514
	p.recordSpan(int(span_start779), "Epoch")
	return result780
}

func (p *Parser) parse_epoch_writes() []*pb.Write {
	p.consumeLiteral("(")
	p.consumeLiteral("writes")
	xs781 := []*pb.Write{}
	cond782 := p.matchLookaheadLiteral("(", 0)
	for cond782 {
		_t1515 := p.parse_write()
		item783 := _t1515
		xs781 = append(xs781, item783)
		cond782 = p.matchLookaheadLiteral("(", 0)
	}
	writes784 := xs781
	p.consumeLiteral(")")
	return writes784
}

func (p *Parser) parse_write() *pb.Write {
	span_start790 := int64(p.spanStart())
	var _t1516 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t1517 int64
		if p.matchLookaheadLiteral("undefine", 1) {
			_t1517 = 1
		} else {
			var _t1518 int64
			if p.matchLookaheadLiteral("snapshot", 1) {
				_t1518 = 3
			} else {
				var _t1519 int64
				if p.matchLookaheadLiteral("define", 1) {
					_t1519 = 0
				} else {
					var _t1520 int64
					if p.matchLookaheadLiteral("context", 1) {
						_t1520 = 2
					} else {
						_t1520 = -1
					}
					_t1519 = _t1520
				}
				_t1518 = _t1519
			}
			_t1517 = _t1518
		}
		_t1516 = _t1517
	} else {
		_t1516 = -1
	}
	prediction785 := _t1516
	var _t1521 *pb.Write
	if prediction785 == 3 {
		_t1522 := p.parse_snapshot()
		snapshot789 := _t1522
		_t1523 := &pb.Write{}
		_t1523.WriteType = &pb.Write_Snapshot{Snapshot: snapshot789}
		_t1521 = _t1523
	} else {
		var _t1524 *pb.Write
		if prediction785 == 2 {
			_t1525 := p.parse_context()
			context788 := _t1525
			_t1526 := &pb.Write{}
			_t1526.WriteType = &pb.Write_Context{Context: context788}
			_t1524 = _t1526
		} else {
			var _t1527 *pb.Write
			if prediction785 == 1 {
				_t1528 := p.parse_undefine()
				undefine787 := _t1528
				_t1529 := &pb.Write{}
				_t1529.WriteType = &pb.Write_Undefine{Undefine: undefine787}
				_t1527 = _t1529
			} else {
				var _t1530 *pb.Write
				if prediction785 == 0 {
					_t1531 := p.parse_define()
					define786 := _t1531
					_t1532 := &pb.Write{}
					_t1532.WriteType = &pb.Write_Define{Define: define786}
					_t1530 = _t1532
				} else {
					panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in write", p.lookahead(0).Type, p.lookahead(0).Value)})
				}
				_t1527 = _t1530
			}
			_t1524 = _t1527
		}
		_t1521 = _t1524
	}
	result791 := _t1521
	p.recordSpan(int(span_start790), "Write")
	return result791
}

func (p *Parser) parse_define() *pb.Define {
	span_start793 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("define")
	_t1533 := p.parse_fragment()
	fragment792 := _t1533
	p.consumeLiteral(")")
	_t1534 := &pb.Define{Fragment: fragment792}
	result794 := _t1534
	p.recordSpan(int(span_start793), "Define")
	return result794
}

func (p *Parser) parse_fragment() *pb.Fragment {
	span_start800 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("fragment")
	_t1535 := p.parse_new_fragment_id()
	new_fragment_id795 := _t1535
	xs796 := []*pb.Declaration{}
	cond797 := p.matchLookaheadLiteral("(", 0)
	for cond797 {
		_t1536 := p.parse_declaration()
		item798 := _t1536
		xs796 = append(xs796, item798)
		cond797 = p.matchLookaheadLiteral("(", 0)
	}
	declarations799 := xs796
	p.consumeLiteral(")")
	result801 := p.constructFragment(new_fragment_id795, declarations799)
	p.recordSpan(int(span_start800), "Fragment")
	return result801
}

func (p *Parser) parse_new_fragment_id() *pb.FragmentId {
	span_start803 := int64(p.spanStart())
	_t1537 := p.parse_fragment_id()
	fragment_id802 := _t1537
	p.startFragment(fragment_id802)
	result804 := fragment_id802
	p.recordSpan(int(span_start803), "FragmentId")
	return result804
}

func (p *Parser) parse_declaration() *pb.Declaration {
	span_start810 := int64(p.spanStart())
	var _t1538 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t1539 int64
		if p.matchLookaheadLiteral("iceberg_data", 1) {
			_t1539 = 3
		} else {
			var _t1540 int64
			if p.matchLookaheadLiteral("functional_dependency", 1) {
				_t1540 = 2
			} else {
				var _t1541 int64
				if p.matchLookaheadLiteral("edb", 1) {
					_t1541 = 3
				} else {
					var _t1542 int64
					if p.matchLookaheadLiteral("def", 1) {
						_t1542 = 0
					} else {
						var _t1543 int64
						if p.matchLookaheadLiteral("csv_data", 1) {
							_t1543 = 3
						} else {
							var _t1544 int64
							if p.matchLookaheadLiteral("betree_relation", 1) {
								_t1544 = 3
							} else {
								var _t1545 int64
								if p.matchLookaheadLiteral("algorithm", 1) {
									_t1545 = 1
								} else {
									_t1545 = -1
								}
								_t1544 = _t1545
							}
							_t1543 = _t1544
						}
						_t1542 = _t1543
					}
					_t1541 = _t1542
				}
				_t1540 = _t1541
			}
			_t1539 = _t1540
		}
		_t1538 = _t1539
	} else {
		_t1538 = -1
	}
	prediction805 := _t1538
	var _t1546 *pb.Declaration
	if prediction805 == 3 {
		_t1547 := p.parse_data()
		data809 := _t1547
		_t1548 := &pb.Declaration{}
		_t1548.DeclarationType = &pb.Declaration_Data{Data: data809}
		_t1546 = _t1548
	} else {
		var _t1549 *pb.Declaration
		if prediction805 == 2 {
			_t1550 := p.parse_constraint()
			constraint808 := _t1550
			_t1551 := &pb.Declaration{}
			_t1551.DeclarationType = &pb.Declaration_Constraint{Constraint: constraint808}
			_t1549 = _t1551
		} else {
			var _t1552 *pb.Declaration
			if prediction805 == 1 {
				_t1553 := p.parse_algorithm()
				algorithm807 := _t1553
				_t1554 := &pb.Declaration{}
				_t1554.DeclarationType = &pb.Declaration_Algorithm{Algorithm: algorithm807}
				_t1552 = _t1554
			} else {
				var _t1555 *pb.Declaration
				if prediction805 == 0 {
					_t1556 := p.parse_def()
					def806 := _t1556
					_t1557 := &pb.Declaration{}
					_t1557.DeclarationType = &pb.Declaration_Def{Def: def806}
					_t1555 = _t1557
				} else {
					panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in declaration", p.lookahead(0).Type, p.lookahead(0).Value)})
				}
				_t1552 = _t1555
			}
			_t1549 = _t1552
		}
		_t1546 = _t1549
	}
	result811 := _t1546
	p.recordSpan(int(span_start810), "Declaration")
	return result811
}

func (p *Parser) parse_def() *pb.Def {
	span_start815 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("def")
	_t1558 := p.parse_relation_id()
	relation_id812 := _t1558
	_t1559 := p.parse_abstraction()
	abstraction813 := _t1559
	var _t1560 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t1561 := p.parse_attrs()
		_t1560 = _t1561
	}
	attrs814 := _t1560
	p.consumeLiteral(")")
	_t1562 := attrs814
	if attrs814 == nil {
		_t1562 = []*pb.Attribute{}
	}
	_t1563 := &pb.Def{Name: relation_id812, Body: abstraction813, Attrs: _t1562}
	result816 := _t1563
	p.recordSpan(int(span_start815), "Def")
	return result816
}

func (p *Parser) parse_relation_id() *pb.RelationId {
	span_start820 := int64(p.spanStart())
	var _t1564 int64
	if p.matchLookaheadLiteral(":", 0) {
		_t1564 = 0
	} else {
		var _t1565 int64
		if p.matchLookaheadTerminal("UINT128", 0) {
			_t1565 = 1
		} else {
			_t1565 = -1
		}
		_t1564 = _t1565
	}
	prediction817 := _t1564
	var _t1566 *pb.RelationId
	if prediction817 == 1 {
		uint128819 := p.consumeTerminal("UINT128").Value.uint128
		_ = uint128819
		_t1566 = &pb.RelationId{IdLow: uint128819.Low, IdHigh: uint128819.High}
	} else {
		var _t1567 *pb.RelationId
		if prediction817 == 0 {
			p.consumeLiteral(":")
			symbol818 := p.consumeTerminal("SYMBOL").Value.str
			_t1567 = p.relationIdFromString(symbol818)
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in relation_id", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t1566 = _t1567
	}
	result821 := _t1566
	p.recordSpan(int(span_start820), "RelationId")
	return result821
}

func (p *Parser) parse_abstraction() *pb.Abstraction {
	span_start824 := int64(p.spanStart())
	p.consumeLiteral("(")
	_t1568 := p.parse_bindings()
	bindings822 := _t1568
	_t1569 := p.parse_formula()
	formula823 := _t1569
	p.consumeLiteral(")")
	_t1570 := &pb.Abstraction{Vars: listConcat(bindings822[0].([]*pb.Binding), bindings822[1].([]*pb.Binding)), Value: formula823}
	result825 := _t1570
	p.recordSpan(int(span_start824), "Abstraction")
	return result825
}

func (p *Parser) parse_bindings() []interface{} {
	p.consumeLiteral("[")
	xs826 := []*pb.Binding{}
	cond827 := p.matchLookaheadTerminal("SYMBOL", 0)
	for cond827 {
		_t1571 := p.parse_binding()
		item828 := _t1571
		xs826 = append(xs826, item828)
		cond827 = p.matchLookaheadTerminal("SYMBOL", 0)
	}
	bindings829 := xs826
	var _t1572 []*pb.Binding
	if p.matchLookaheadLiteral("|", 0) {
		_t1573 := p.parse_value_bindings()
		_t1572 = _t1573
	}
	value_bindings830 := _t1572
	p.consumeLiteral("]")
	_t1574 := value_bindings830
	if value_bindings830 == nil {
		_t1574 = []*pb.Binding{}
	}
	return []interface{}{bindings829, _t1574}
}

func (p *Parser) parse_binding() *pb.Binding {
	span_start833 := int64(p.spanStart())
	symbol831 := p.consumeTerminal("SYMBOL").Value.str
	p.consumeLiteral("::")
	_t1575 := p.parse_type()
	type832 := _t1575
	_t1576 := &pb.Var{Name: symbol831}
	_t1577 := &pb.Binding{Var: _t1576, Type: type832}
	result834 := _t1577
	p.recordSpan(int(span_start833), "Binding")
	return result834
}

func (p *Parser) parse_type() *pb.Type {
	span_start851 := int64(p.spanStart())
	var _t1578 int64
	if p.matchLookaheadLiteral("UNKNOWN", 0) {
		_t1578 = 0
	} else {
		var _t1579 int64
		if p.matchLookaheadLiteral("UINT32", 0) {
			_t1579 = 13
		} else {
			var _t1580 int64
			if p.matchLookaheadLiteral("UINT128", 0) {
				_t1580 = 4
			} else {
				var _t1581 int64
				if p.matchLookaheadLiteral("STRING", 0) {
					_t1581 = 1
				} else {
					var _t1582 int64
					if p.matchLookaheadLiteral("MISSING", 0) {
						_t1582 = 8
					} else {
						var _t1583 int64
						if p.matchLookaheadLiteral("INT32", 0) {
							_t1583 = 11
						} else {
							var _t1584 int64
							if p.matchLookaheadLiteral("INT128", 0) {
								_t1584 = 5
							} else {
								var _t1585 int64
								if p.matchLookaheadLiteral("INT", 0) {
									_t1585 = 2
								} else {
									var _t1586 int64
									if p.matchLookaheadLiteral("FLOAT32", 0) {
										_t1586 = 12
									} else {
										var _t1587 int64
										if p.matchLookaheadLiteral("FLOAT", 0) {
											_t1587 = 3
										} else {
											var _t1588 int64
											if p.matchLookaheadLiteral("DATETIME", 0) {
												_t1588 = 7
											} else {
												var _t1589 int64
												if p.matchLookaheadLiteral("DATE", 0) {
													_t1589 = 6
												} else {
													var _t1590 int64
													if p.matchLookaheadLiteral("BOOLEAN", 0) {
														_t1590 = 10
													} else {
														var _t1591 int64
														if p.matchLookaheadLiteral("(", 0) {
															var _t1592 int64
															if p.matchLookaheadLiteral("FIXED", 1) {
																_t1592 = 14
															} else {
																var _t1593 int64
																if p.matchLookaheadLiteral("DECIMAL", 1) {
																	_t1593 = 9
																} else {
																	_t1593 = -1
																}
																_t1592 = _t1593
															}
															_t1591 = _t1592
														} else {
															_t1591 = -1
														}
														_t1590 = _t1591
													}
													_t1589 = _t1590
												}
												_t1588 = _t1589
											}
											_t1587 = _t1588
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
	prediction835 := _t1578
	var _t1594 *pb.Type
	if prediction835 == 14 {
		_t1595 := p.parse_fixed_type()
		fixed_type850 := _t1595
		_t1596 := &pb.Type{}
		_t1596.Type = &pb.Type_FixedType{FixedType: fixed_type850}
		_t1594 = _t1596
	} else {
		var _t1597 *pb.Type
		if prediction835 == 13 {
			_t1598 := p.parse_uint32_type()
			uint32_type849 := _t1598
			_t1599 := &pb.Type{}
			_t1599.Type = &pb.Type_Uint32Type{Uint32Type: uint32_type849}
			_t1597 = _t1599
		} else {
			var _t1600 *pb.Type
			if prediction835 == 12 {
				_t1601 := p.parse_float32_type()
				float32_type848 := _t1601
				_t1602 := &pb.Type{}
				_t1602.Type = &pb.Type_Float32Type{Float32Type: float32_type848}
				_t1600 = _t1602
			} else {
				var _t1603 *pb.Type
				if prediction835 == 11 {
					_t1604 := p.parse_int32_type()
					int32_type847 := _t1604
					_t1605 := &pb.Type{}
					_t1605.Type = &pb.Type_Int32Type{Int32Type: int32_type847}
					_t1603 = _t1605
				} else {
					var _t1606 *pb.Type
					if prediction835 == 10 {
						_t1607 := p.parse_boolean_type()
						boolean_type846 := _t1607
						_t1608 := &pb.Type{}
						_t1608.Type = &pb.Type_BooleanType{BooleanType: boolean_type846}
						_t1606 = _t1608
					} else {
						var _t1609 *pb.Type
						if prediction835 == 9 {
							_t1610 := p.parse_decimal_type()
							decimal_type845 := _t1610
							_t1611 := &pb.Type{}
							_t1611.Type = &pb.Type_DecimalType{DecimalType: decimal_type845}
							_t1609 = _t1611
						} else {
							var _t1612 *pb.Type
							if prediction835 == 8 {
								_t1613 := p.parse_missing_type()
								missing_type844 := _t1613
								_t1614 := &pb.Type{}
								_t1614.Type = &pb.Type_MissingType{MissingType: missing_type844}
								_t1612 = _t1614
							} else {
								var _t1615 *pb.Type
								if prediction835 == 7 {
									_t1616 := p.parse_datetime_type()
									datetime_type843 := _t1616
									_t1617 := &pb.Type{}
									_t1617.Type = &pb.Type_DatetimeType{DatetimeType: datetime_type843}
									_t1615 = _t1617
								} else {
									var _t1618 *pb.Type
									if prediction835 == 6 {
										_t1619 := p.parse_date_type()
										date_type842 := _t1619
										_t1620 := &pb.Type{}
										_t1620.Type = &pb.Type_DateType{DateType: date_type842}
										_t1618 = _t1620
									} else {
										var _t1621 *pb.Type
										if prediction835 == 5 {
											_t1622 := p.parse_int128_type()
											int128_type841 := _t1622
											_t1623 := &pb.Type{}
											_t1623.Type = &pb.Type_Int128Type{Int128Type: int128_type841}
											_t1621 = _t1623
										} else {
											var _t1624 *pb.Type
											if prediction835 == 4 {
												_t1625 := p.parse_uint128_type()
												uint128_type840 := _t1625
												_t1626 := &pb.Type{}
												_t1626.Type = &pb.Type_Uint128Type{Uint128Type: uint128_type840}
												_t1624 = _t1626
											} else {
												var _t1627 *pb.Type
												if prediction835 == 3 {
													_t1628 := p.parse_float_type()
													float_type839 := _t1628
													_t1629 := &pb.Type{}
													_t1629.Type = &pb.Type_FloatType{FloatType: float_type839}
													_t1627 = _t1629
												} else {
													var _t1630 *pb.Type
													if prediction835 == 2 {
														_t1631 := p.parse_int_type()
														int_type838 := _t1631
														_t1632 := &pb.Type{}
														_t1632.Type = &pb.Type_IntType{IntType: int_type838}
														_t1630 = _t1632
													} else {
														var _t1633 *pb.Type
														if prediction835 == 1 {
															_t1634 := p.parse_string_type()
															string_type837 := _t1634
															_t1635 := &pb.Type{}
															_t1635.Type = &pb.Type_StringType{StringType: string_type837}
															_t1633 = _t1635
														} else {
															var _t1636 *pb.Type
															if prediction835 == 0 {
																_t1637 := p.parse_unspecified_type()
																unspecified_type836 := _t1637
																_t1638 := &pb.Type{}
																_t1638.Type = &pb.Type_UnspecifiedType{UnspecifiedType: unspecified_type836}
																_t1636 = _t1638
															} else {
																panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in type", p.lookahead(0).Type, p.lookahead(0).Value)})
															}
															_t1633 = _t1636
														}
														_t1630 = _t1633
													}
													_t1627 = _t1630
												}
												_t1624 = _t1627
											}
											_t1621 = _t1624
										}
										_t1618 = _t1621
									}
									_t1615 = _t1618
								}
								_t1612 = _t1615
							}
							_t1609 = _t1612
						}
						_t1606 = _t1609
					}
					_t1603 = _t1606
				}
				_t1600 = _t1603
			}
			_t1597 = _t1600
		}
		_t1594 = _t1597
	}
	result852 := _t1594
	p.recordSpan(int(span_start851), "Type")
	return result852
}

func (p *Parser) parse_unspecified_type() *pb.UnspecifiedType {
	span_start853 := int64(p.spanStart())
	p.consumeLiteral("UNKNOWN")
	_t1639 := &pb.UnspecifiedType{}
	result854 := _t1639
	p.recordSpan(int(span_start853), "UnspecifiedType")
	return result854
}

func (p *Parser) parse_string_type() *pb.StringType {
	span_start855 := int64(p.spanStart())
	p.consumeLiteral("STRING")
	_t1640 := &pb.StringType{}
	result856 := _t1640
	p.recordSpan(int(span_start855), "StringType")
	return result856
}

func (p *Parser) parse_int_type() *pb.IntType {
	span_start857 := int64(p.spanStart())
	p.consumeLiteral("INT")
	_t1641 := &pb.IntType{}
	result858 := _t1641
	p.recordSpan(int(span_start857), "IntType")
	return result858
}

func (p *Parser) parse_float_type() *pb.FloatType {
	span_start859 := int64(p.spanStart())
	p.consumeLiteral("FLOAT")
	_t1642 := &pb.FloatType{}
	result860 := _t1642
	p.recordSpan(int(span_start859), "FloatType")
	return result860
}

func (p *Parser) parse_uint128_type() *pb.UInt128Type {
	span_start861 := int64(p.spanStart())
	p.consumeLiteral("UINT128")
	_t1643 := &pb.UInt128Type{}
	result862 := _t1643
	p.recordSpan(int(span_start861), "UInt128Type")
	return result862
}

func (p *Parser) parse_int128_type() *pb.Int128Type {
	span_start863 := int64(p.spanStart())
	p.consumeLiteral("INT128")
	_t1644 := &pb.Int128Type{}
	result864 := _t1644
	p.recordSpan(int(span_start863), "Int128Type")
	return result864
}

func (p *Parser) parse_date_type() *pb.DateType {
	span_start865 := int64(p.spanStart())
	p.consumeLiteral("DATE")
	_t1645 := &pb.DateType{}
	result866 := _t1645
	p.recordSpan(int(span_start865), "DateType")
	return result866
}

func (p *Parser) parse_datetime_type() *pb.DateTimeType {
	span_start867 := int64(p.spanStart())
	p.consumeLiteral("DATETIME")
	_t1646 := &pb.DateTimeType{}
	result868 := _t1646
	p.recordSpan(int(span_start867), "DateTimeType")
	return result868
}

func (p *Parser) parse_missing_type() *pb.MissingType {
	span_start869 := int64(p.spanStart())
	p.consumeLiteral("MISSING")
	_t1647 := &pb.MissingType{}
	result870 := _t1647
	p.recordSpan(int(span_start869), "MissingType")
	return result870
}

func (p *Parser) parse_decimal_type() *pb.DecimalType {
	span_start873 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("DECIMAL")
	int871 := p.consumeTerminal("INT").Value.i64
	int_3872 := p.consumeTerminal("INT").Value.i64
	p.consumeLiteral(")")
	_t1648 := &pb.DecimalType{Precision: int32(int871), Scale: int32(int_3872)}
	result874 := _t1648
	p.recordSpan(int(span_start873), "DecimalType")
	return result874
}

func (p *Parser) parse_boolean_type() *pb.BooleanType {
	span_start875 := int64(p.spanStart())
	p.consumeLiteral("BOOLEAN")
	_t1649 := &pb.BooleanType{}
	result876 := _t1649
	p.recordSpan(int(span_start875), "BooleanType")
	return result876
}

func (p *Parser) parse_int32_type() *pb.Int32Type {
	span_start877 := int64(p.spanStart())
	p.consumeLiteral("INT32")
	_t1650 := &pb.Int32Type{}
	result878 := _t1650
	p.recordSpan(int(span_start877), "Int32Type")
	return result878
}

func (p *Parser) parse_float32_type() *pb.Float32Type {
	span_start879 := int64(p.spanStart())
	p.consumeLiteral("FLOAT32")
	_t1651 := &pb.Float32Type{}
	result880 := _t1651
	p.recordSpan(int(span_start879), "Float32Type")
	return result880
}

func (p *Parser) parse_uint32_type() *pb.UInt32Type {
	span_start881 := int64(p.spanStart())
	p.consumeLiteral("UINT32")
	_t1652 := &pb.UInt32Type{}
	result882 := _t1652
	p.recordSpan(int(span_start881), "UInt32Type")
	return result882
}

func (p *Parser) parse_fixed_type() *pb.FixedType {
	span_start884 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("FIXED")
	int883 := p.consumeTerminal("INT").Value.i64
	p.consumeLiteral(")")
	_t1653 := &pb.FixedType{Length: int32(int883)}
	result885 := _t1653
	p.recordSpan(int(span_start884), "FixedType")
	return result885
}

func (p *Parser) parse_value_bindings() []*pb.Binding {
	p.consumeLiteral("|")
	xs886 := []*pb.Binding{}
	cond887 := p.matchLookaheadTerminal("SYMBOL", 0)
	for cond887 {
		_t1654 := p.parse_binding()
		item888 := _t1654
		xs886 = append(xs886, item888)
		cond887 = p.matchLookaheadTerminal("SYMBOL", 0)
	}
	bindings889 := xs886
	return bindings889
}

func (p *Parser) parse_formula() *pb.Formula {
	span_start904 := int64(p.spanStart())
	var _t1655 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t1656 int64
		if p.matchLookaheadLiteral("true", 1) {
			_t1656 = 0
		} else {
			var _t1657 int64
			if p.matchLookaheadLiteral("relatom", 1) {
				_t1657 = 11
			} else {
				var _t1658 int64
				if p.matchLookaheadLiteral("reduce", 1) {
					_t1658 = 3
				} else {
					var _t1659 int64
					if p.matchLookaheadLiteral("primitive", 1) {
						_t1659 = 10
					} else {
						var _t1660 int64
						if p.matchLookaheadLiteral("pragma", 1) {
							_t1660 = 9
						} else {
							var _t1661 int64
							if p.matchLookaheadLiteral("or", 1) {
								_t1661 = 5
							} else {
								var _t1662 int64
								if p.matchLookaheadLiteral("not", 1) {
									_t1662 = 6
								} else {
									var _t1663 int64
									if p.matchLookaheadLiteral("ffi", 1) {
										_t1663 = 7
									} else {
										var _t1664 int64
										if p.matchLookaheadLiteral("false", 1) {
											_t1664 = 1
										} else {
											var _t1665 int64
											if p.matchLookaheadLiteral("exists", 1) {
												_t1665 = 2
											} else {
												var _t1666 int64
												if p.matchLookaheadLiteral("cast", 1) {
													_t1666 = 12
												} else {
													var _t1667 int64
													if p.matchLookaheadLiteral("atom", 1) {
														_t1667 = 8
													} else {
														var _t1668 int64
														if p.matchLookaheadLiteral("and", 1) {
															_t1668 = 4
														} else {
															var _t1669 int64
															if p.matchLookaheadLiteral(">=", 1) {
																_t1669 = 10
															} else {
																var _t1670 int64
																if p.matchLookaheadLiteral(">", 1) {
																	_t1670 = 10
																} else {
																	var _t1671 int64
																	if p.matchLookaheadLiteral("=", 1) {
																		_t1671 = 10
																	} else {
																		var _t1672 int64
																		if p.matchLookaheadLiteral("<=", 1) {
																			_t1672 = 10
																		} else {
																			var _t1673 int64
																			if p.matchLookaheadLiteral("<", 1) {
																				_t1673 = 10
																			} else {
																				var _t1674 int64
																				if p.matchLookaheadLiteral("/", 1) {
																					_t1674 = 10
																				} else {
																					var _t1675 int64
																					if p.matchLookaheadLiteral("-", 1) {
																						_t1675 = 10
																					} else {
																						var _t1676 int64
																						if p.matchLookaheadLiteral("+", 1) {
																							_t1676 = 10
																						} else {
																							var _t1677 int64
																							if p.matchLookaheadLiteral("*", 1) {
																								_t1677 = 10
																							} else {
																								_t1677 = -1
																							}
																							_t1676 = _t1677
																						}
																						_t1675 = _t1676
																					}
																					_t1674 = _t1675
																				}
																				_t1673 = _t1674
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
	} else {
		_t1655 = -1
	}
	prediction890 := _t1655
	var _t1678 *pb.Formula
	if prediction890 == 12 {
		_t1679 := p.parse_cast()
		cast903 := _t1679
		_t1680 := &pb.Formula{}
		_t1680.FormulaType = &pb.Formula_Cast{Cast: cast903}
		_t1678 = _t1680
	} else {
		var _t1681 *pb.Formula
		if prediction890 == 11 {
			_t1682 := p.parse_rel_atom()
			rel_atom902 := _t1682
			_t1683 := &pb.Formula{}
			_t1683.FormulaType = &pb.Formula_RelAtom{RelAtom: rel_atom902}
			_t1681 = _t1683
		} else {
			var _t1684 *pb.Formula
			if prediction890 == 10 {
				_t1685 := p.parse_primitive()
				primitive901 := _t1685
				_t1686 := &pb.Formula{}
				_t1686.FormulaType = &pb.Formula_Primitive{Primitive: primitive901}
				_t1684 = _t1686
			} else {
				var _t1687 *pb.Formula
				if prediction890 == 9 {
					_t1688 := p.parse_pragma()
					pragma900 := _t1688
					_t1689 := &pb.Formula{}
					_t1689.FormulaType = &pb.Formula_Pragma{Pragma: pragma900}
					_t1687 = _t1689
				} else {
					var _t1690 *pb.Formula
					if prediction890 == 8 {
						_t1691 := p.parse_atom()
						atom899 := _t1691
						_t1692 := &pb.Formula{}
						_t1692.FormulaType = &pb.Formula_Atom{Atom: atom899}
						_t1690 = _t1692
					} else {
						var _t1693 *pb.Formula
						if prediction890 == 7 {
							_t1694 := p.parse_ffi()
							ffi898 := _t1694
							_t1695 := &pb.Formula{}
							_t1695.FormulaType = &pb.Formula_Ffi{Ffi: ffi898}
							_t1693 = _t1695
						} else {
							var _t1696 *pb.Formula
							if prediction890 == 6 {
								_t1697 := p.parse_not()
								not897 := _t1697
								_t1698 := &pb.Formula{}
								_t1698.FormulaType = &pb.Formula_Not{Not: not897}
								_t1696 = _t1698
							} else {
								var _t1699 *pb.Formula
								if prediction890 == 5 {
									_t1700 := p.parse_disjunction()
									disjunction896 := _t1700
									_t1701 := &pb.Formula{}
									_t1701.FormulaType = &pb.Formula_Disjunction{Disjunction: disjunction896}
									_t1699 = _t1701
								} else {
									var _t1702 *pb.Formula
									if prediction890 == 4 {
										_t1703 := p.parse_conjunction()
										conjunction895 := _t1703
										_t1704 := &pb.Formula{}
										_t1704.FormulaType = &pb.Formula_Conjunction{Conjunction: conjunction895}
										_t1702 = _t1704
									} else {
										var _t1705 *pb.Formula
										if prediction890 == 3 {
											_t1706 := p.parse_reduce()
											reduce894 := _t1706
											_t1707 := &pb.Formula{}
											_t1707.FormulaType = &pb.Formula_Reduce{Reduce: reduce894}
											_t1705 = _t1707
										} else {
											var _t1708 *pb.Formula
											if prediction890 == 2 {
												_t1709 := p.parse_exists()
												exists893 := _t1709
												_t1710 := &pb.Formula{}
												_t1710.FormulaType = &pb.Formula_Exists{Exists: exists893}
												_t1708 = _t1710
											} else {
												var _t1711 *pb.Formula
												if prediction890 == 1 {
													_t1712 := p.parse_false()
													false892 := _t1712
													_t1713 := &pb.Formula{}
													_t1713.FormulaType = &pb.Formula_Disjunction{Disjunction: false892}
													_t1711 = _t1713
												} else {
													var _t1714 *pb.Formula
													if prediction890 == 0 {
														_t1715 := p.parse_true()
														true891 := _t1715
														_t1716 := &pb.Formula{}
														_t1716.FormulaType = &pb.Formula_Conjunction{Conjunction: true891}
														_t1714 = _t1716
													} else {
														panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in formula", p.lookahead(0).Type, p.lookahead(0).Value)})
													}
													_t1711 = _t1714
												}
												_t1708 = _t1711
											}
											_t1705 = _t1708
										}
										_t1702 = _t1705
									}
									_t1699 = _t1702
								}
								_t1696 = _t1699
							}
							_t1693 = _t1696
						}
						_t1690 = _t1693
					}
					_t1687 = _t1690
				}
				_t1684 = _t1687
			}
			_t1681 = _t1684
		}
		_t1678 = _t1681
	}
	result905 := _t1678
	p.recordSpan(int(span_start904), "Formula")
	return result905
}

func (p *Parser) parse_true() *pb.Conjunction {
	span_start906 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("true")
	p.consumeLiteral(")")
	_t1717 := &pb.Conjunction{Args: []*pb.Formula{}}
	result907 := _t1717
	p.recordSpan(int(span_start906), "Conjunction")
	return result907
}

func (p *Parser) parse_false() *pb.Disjunction {
	span_start908 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("false")
	p.consumeLiteral(")")
	_t1718 := &pb.Disjunction{Args: []*pb.Formula{}}
	result909 := _t1718
	p.recordSpan(int(span_start908), "Disjunction")
	return result909
}

func (p *Parser) parse_exists() *pb.Exists {
	span_start912 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("exists")
	_t1719 := p.parse_bindings()
	bindings910 := _t1719
	_t1720 := p.parse_formula()
	formula911 := _t1720
	p.consumeLiteral(")")
	_t1721 := &pb.Abstraction{Vars: listConcat(bindings910[0].([]*pb.Binding), bindings910[1].([]*pb.Binding)), Value: formula911}
	_t1722 := &pb.Exists{Body: _t1721}
	result913 := _t1722
	p.recordSpan(int(span_start912), "Exists")
	return result913
}

func (p *Parser) parse_reduce() *pb.Reduce {
	span_start917 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("reduce")
	_t1723 := p.parse_abstraction()
	abstraction914 := _t1723
	_t1724 := p.parse_abstraction()
	abstraction_3915 := _t1724
	_t1725 := p.parse_terms()
	terms916 := _t1725
	p.consumeLiteral(")")
	_t1726 := &pb.Reduce{Op: abstraction914, Body: abstraction_3915, Terms: terms916}
	result918 := _t1726
	p.recordSpan(int(span_start917), "Reduce")
	return result918
}

func (p *Parser) parse_terms() []*pb.Term {
	p.consumeLiteral("(")
	p.consumeLiteral("terms")
	xs919 := []*pb.Term{}
	cond920 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	for cond920 {
		_t1727 := p.parse_term()
		item921 := _t1727
		xs919 = append(xs919, item921)
		cond920 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	}
	terms922 := xs919
	p.consumeLiteral(")")
	return terms922
}

func (p *Parser) parse_term() *pb.Term {
	span_start926 := int64(p.spanStart())
	var _t1728 int64
	if p.matchLookaheadLiteral("true", 0) {
		_t1728 = 1
	} else {
		var _t1729 int64
		if p.matchLookaheadLiteral("missing", 0) {
			_t1729 = 1
		} else {
			var _t1730 int64
			if p.matchLookaheadLiteral("false", 0) {
				_t1730 = 1
			} else {
				var _t1731 int64
				if p.matchLookaheadLiteral("(", 0) {
					_t1731 = 1
				} else {
					var _t1732 int64
					if p.matchLookaheadTerminal("SYMBOL", 0) {
						_t1732 = 0
					} else {
						var _t1733 int64
						if p.matchLookaheadTerminal("UINT32", 0) {
							_t1733 = 1
						} else {
							var _t1734 int64
							if p.matchLookaheadTerminal("UINT128", 0) {
								_t1734 = 1
							} else {
								var _t1735 int64
								if p.matchLookaheadTerminal("STRING", 0) {
									_t1735 = 1
								} else {
									var _t1736 int64
									if p.matchLookaheadTerminal("INT32", 0) {
										_t1736 = 1
									} else {
										var _t1737 int64
										if p.matchLookaheadTerminal("INT128", 0) {
											_t1737 = 1
										} else {
											var _t1738 int64
											if p.matchLookaheadTerminal("INT", 0) {
												_t1738 = 1
											} else {
												var _t1739 int64
												if p.matchLookaheadTerminal("FLOAT32", 0) {
													_t1739 = 1
												} else {
													var _t1740 int64
													if p.matchLookaheadTerminal("FLOAT", 0) {
														_t1740 = 1
													} else {
														var _t1741 int64
														if p.matchLookaheadTerminal("DECIMAL", 0) {
															_t1741 = 1
														} else {
															_t1741 = -1
														}
														_t1740 = _t1741
													}
													_t1739 = _t1740
												}
												_t1738 = _t1739
											}
											_t1737 = _t1738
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
	prediction923 := _t1728
	var _t1742 *pb.Term
	if prediction923 == 1 {
		_t1743 := p.parse_value()
		value925 := _t1743
		_t1744 := &pb.Term{}
		_t1744.TermType = &pb.Term_Constant{Constant: value925}
		_t1742 = _t1744
	} else {
		var _t1745 *pb.Term
		if prediction923 == 0 {
			_t1746 := p.parse_var()
			var924 := _t1746
			_t1747 := &pb.Term{}
			_t1747.TermType = &pb.Term_Var{Var: var924}
			_t1745 = _t1747
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in term", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t1742 = _t1745
	}
	result927 := _t1742
	p.recordSpan(int(span_start926), "Term")
	return result927
}

func (p *Parser) parse_var() *pb.Var {
	span_start929 := int64(p.spanStart())
	symbol928 := p.consumeTerminal("SYMBOL").Value.str
	_t1748 := &pb.Var{Name: symbol928}
	result930 := _t1748
	p.recordSpan(int(span_start929), "Var")
	return result930
}

func (p *Parser) parse_value() *pb.Value {
	span_start944 := int64(p.spanStart())
	var _t1749 int64
	if p.matchLookaheadLiteral("true", 0) {
		_t1749 = 12
	} else {
		var _t1750 int64
		if p.matchLookaheadLiteral("missing", 0) {
			_t1750 = 11
		} else {
			var _t1751 int64
			if p.matchLookaheadLiteral("false", 0) {
				_t1751 = 12
			} else {
				var _t1752 int64
				if p.matchLookaheadLiteral("(", 0) {
					var _t1753 int64
					if p.matchLookaheadLiteral("datetime", 1) {
						_t1753 = 1
					} else {
						var _t1754 int64
						if p.matchLookaheadLiteral("date", 1) {
							_t1754 = 0
						} else {
							_t1754 = -1
						}
						_t1753 = _t1754
					}
					_t1752 = _t1753
				} else {
					var _t1755 int64
					if p.matchLookaheadTerminal("UINT32", 0) {
						_t1755 = 7
					} else {
						var _t1756 int64
						if p.matchLookaheadTerminal("UINT128", 0) {
							_t1756 = 8
						} else {
							var _t1757 int64
							if p.matchLookaheadTerminal("STRING", 0) {
								_t1757 = 2
							} else {
								var _t1758 int64
								if p.matchLookaheadTerminal("INT32", 0) {
									_t1758 = 3
								} else {
									var _t1759 int64
									if p.matchLookaheadTerminal("INT128", 0) {
										_t1759 = 9
									} else {
										var _t1760 int64
										if p.matchLookaheadTerminal("INT", 0) {
											_t1760 = 4
										} else {
											var _t1761 int64
											if p.matchLookaheadTerminal("FLOAT32", 0) {
												_t1761 = 5
											} else {
												var _t1762 int64
												if p.matchLookaheadTerminal("FLOAT", 0) {
													_t1762 = 6
												} else {
													var _t1763 int64
													if p.matchLookaheadTerminal("DECIMAL", 0) {
														_t1763 = 10
													} else {
														_t1763 = -1
													}
													_t1762 = _t1763
												}
												_t1761 = _t1762
											}
											_t1760 = _t1761
										}
										_t1759 = _t1760
									}
									_t1758 = _t1759
								}
								_t1757 = _t1758
							}
							_t1756 = _t1757
						}
						_t1755 = _t1756
					}
					_t1752 = _t1755
				}
				_t1751 = _t1752
			}
			_t1750 = _t1751
		}
		_t1749 = _t1750
	}
	prediction931 := _t1749
	var _t1764 *pb.Value
	if prediction931 == 12 {
		_t1765 := p.parse_boolean_value()
		boolean_value943 := _t1765
		_t1766 := &pb.Value{}
		_t1766.Value = &pb.Value_BooleanValue{BooleanValue: boolean_value943}
		_t1764 = _t1766
	} else {
		var _t1767 *pb.Value
		if prediction931 == 11 {
			p.consumeLiteral("missing")
			_t1768 := &pb.MissingValue{}
			_t1769 := &pb.Value{}
			_t1769.Value = &pb.Value_MissingValue{MissingValue: _t1768}
			_t1767 = _t1769
		} else {
			var _t1770 *pb.Value
			if prediction931 == 10 {
				formatted_decimal942 := p.consumeTerminal("DECIMAL").Value.decimal
				_t1771 := &pb.Value{}
				_t1771.Value = &pb.Value_DecimalValue{DecimalValue: formatted_decimal942}
				_t1770 = _t1771
			} else {
				var _t1772 *pb.Value
				if prediction931 == 9 {
					formatted_int128941 := p.consumeTerminal("INT128").Value.int128
					_t1773 := &pb.Value{}
					_t1773.Value = &pb.Value_Int128Value{Int128Value: formatted_int128941}
					_t1772 = _t1773
				} else {
					var _t1774 *pb.Value
					if prediction931 == 8 {
						formatted_uint128940 := p.consumeTerminal("UINT128").Value.uint128
						_t1775 := &pb.Value{}
						_t1775.Value = &pb.Value_Uint128Value{Uint128Value: formatted_uint128940}
						_t1774 = _t1775
					} else {
						var _t1776 *pb.Value
						if prediction931 == 7 {
							formatted_uint32939 := p.consumeTerminal("UINT32").Value.u32
							_t1777 := &pb.Value{}
							_t1777.Value = &pb.Value_Uint32Value{Uint32Value: formatted_uint32939}
							_t1776 = _t1777
						} else {
							var _t1778 *pb.Value
							if prediction931 == 6 {
								formatted_float938 := p.consumeTerminal("FLOAT").Value.f64
								_t1779 := &pb.Value{}
								_t1779.Value = &pb.Value_FloatValue{FloatValue: formatted_float938}
								_t1778 = _t1779
							} else {
								var _t1780 *pb.Value
								if prediction931 == 5 {
									formatted_float32937 := p.consumeTerminal("FLOAT32").Value.f32
									_t1781 := &pb.Value{}
									_t1781.Value = &pb.Value_Float32Value{Float32Value: formatted_float32937}
									_t1780 = _t1781
								} else {
									var _t1782 *pb.Value
									if prediction931 == 4 {
										formatted_int936 := p.consumeTerminal("INT").Value.i64
										_t1783 := &pb.Value{}
										_t1783.Value = &pb.Value_IntValue{IntValue: formatted_int936}
										_t1782 = _t1783
									} else {
										var _t1784 *pb.Value
										if prediction931 == 3 {
											formatted_int32935 := p.consumeTerminal("INT32").Value.i32
											_t1785 := &pb.Value{}
											_t1785.Value = &pb.Value_Int32Value{Int32Value: formatted_int32935}
											_t1784 = _t1785
										} else {
											var _t1786 *pb.Value
											if prediction931 == 2 {
												formatted_string934 := p.consumeTerminal("STRING").Value.str
												_t1787 := &pb.Value{}
												_t1787.Value = &pb.Value_StringValue{StringValue: formatted_string934}
												_t1786 = _t1787
											} else {
												var _t1788 *pb.Value
												if prediction931 == 1 {
													_t1789 := p.parse_datetime()
													datetime933 := _t1789
													_t1790 := &pb.Value{}
													_t1790.Value = &pb.Value_DatetimeValue{DatetimeValue: datetime933}
													_t1788 = _t1790
												} else {
													var _t1791 *pb.Value
													if prediction931 == 0 {
														_t1792 := p.parse_date()
														date932 := _t1792
														_t1793 := &pb.Value{}
														_t1793.Value = &pb.Value_DateValue{DateValue: date932}
														_t1791 = _t1793
													} else {
														panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in value", p.lookahead(0).Type, p.lookahead(0).Value)})
													}
													_t1788 = _t1791
												}
												_t1786 = _t1788
											}
											_t1784 = _t1786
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
			_t1767 = _t1770
		}
		_t1764 = _t1767
	}
	result945 := _t1764
	p.recordSpan(int(span_start944), "Value")
	return result945
}

func (p *Parser) parse_date() *pb.DateValue {
	span_start949 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("date")
	formatted_int946 := p.consumeTerminal("INT").Value.i64
	formatted_int_3947 := p.consumeTerminal("INT").Value.i64
	formatted_int_4948 := p.consumeTerminal("INT").Value.i64
	p.consumeLiteral(")")
	_t1794 := &pb.DateValue{Year: int32(formatted_int946), Month: int32(formatted_int_3947), Day: int32(formatted_int_4948)}
	result950 := _t1794
	p.recordSpan(int(span_start949), "DateValue")
	return result950
}

func (p *Parser) parse_datetime() *pb.DateTimeValue {
	span_start958 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("datetime")
	formatted_int951 := p.consumeTerminal("INT").Value.i64
	formatted_int_3952 := p.consumeTerminal("INT").Value.i64
	formatted_int_4953 := p.consumeTerminal("INT").Value.i64
	formatted_int_5954 := p.consumeTerminal("INT").Value.i64
	formatted_int_6955 := p.consumeTerminal("INT").Value.i64
	formatted_int_7956 := p.consumeTerminal("INT").Value.i64
	var _t1795 *int64
	if p.matchLookaheadTerminal("INT", 0) {
		_t1795 = ptr(p.consumeTerminal("INT").Value.i64)
	}
	formatted_int_8957 := _t1795
	p.consumeLiteral(")")
	_t1796 := &pb.DateTimeValue{Year: int32(formatted_int951), Month: int32(formatted_int_3952), Day: int32(formatted_int_4953), Hour: int32(formatted_int_5954), Minute: int32(formatted_int_6955), Second: int32(formatted_int_7956), Microsecond: int32(deref(formatted_int_8957, 0))}
	result959 := _t1796
	p.recordSpan(int(span_start958), "DateTimeValue")
	return result959
}

func (p *Parser) parse_conjunction() *pb.Conjunction {
	span_start964 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("and")
	xs960 := []*pb.Formula{}
	cond961 := p.matchLookaheadLiteral("(", 0)
	for cond961 {
		_t1797 := p.parse_formula()
		item962 := _t1797
		xs960 = append(xs960, item962)
		cond961 = p.matchLookaheadLiteral("(", 0)
	}
	formulas963 := xs960
	p.consumeLiteral(")")
	_t1798 := &pb.Conjunction{Args: formulas963}
	result965 := _t1798
	p.recordSpan(int(span_start964), "Conjunction")
	return result965
}

func (p *Parser) parse_disjunction() *pb.Disjunction {
	span_start970 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("or")
	xs966 := []*pb.Formula{}
	cond967 := p.matchLookaheadLiteral("(", 0)
	for cond967 {
		_t1799 := p.parse_formula()
		item968 := _t1799
		xs966 = append(xs966, item968)
		cond967 = p.matchLookaheadLiteral("(", 0)
	}
	formulas969 := xs966
	p.consumeLiteral(")")
	_t1800 := &pb.Disjunction{Args: formulas969}
	result971 := _t1800
	p.recordSpan(int(span_start970), "Disjunction")
	return result971
}

func (p *Parser) parse_not() *pb.Not {
	span_start973 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("not")
	_t1801 := p.parse_formula()
	formula972 := _t1801
	p.consumeLiteral(")")
	_t1802 := &pb.Not{Arg: formula972}
	result974 := _t1802
	p.recordSpan(int(span_start973), "Not")
	return result974
}

func (p *Parser) parse_ffi() *pb.FFI {
	span_start978 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("ffi")
	_t1803 := p.parse_name()
	name975 := _t1803
	_t1804 := p.parse_ffi_args()
	ffi_args976 := _t1804
	_t1805 := p.parse_terms()
	terms977 := _t1805
	p.consumeLiteral(")")
	_t1806 := &pb.FFI{Name: name975, Args: ffi_args976, Terms: terms977}
	result979 := _t1806
	p.recordSpan(int(span_start978), "FFI")
	return result979
}

func (p *Parser) parse_name() string {
	p.consumeLiteral(":")
	symbol980 := p.consumeTerminal("SYMBOL").Value.str
	return symbol980
}

func (p *Parser) parse_ffi_args() []*pb.Abstraction {
	p.consumeLiteral("(")
	p.consumeLiteral("args")
	xs981 := []*pb.Abstraction{}
	cond982 := p.matchLookaheadLiteral("(", 0)
	for cond982 {
		_t1807 := p.parse_abstraction()
		item983 := _t1807
		xs981 = append(xs981, item983)
		cond982 = p.matchLookaheadLiteral("(", 0)
	}
	abstractions984 := xs981
	p.consumeLiteral(")")
	return abstractions984
}

func (p *Parser) parse_atom() *pb.Atom {
	span_start990 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("atom")
	_t1808 := p.parse_relation_id()
	relation_id985 := _t1808
	xs986 := []*pb.Term{}
	cond987 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	for cond987 {
		_t1809 := p.parse_term()
		item988 := _t1809
		xs986 = append(xs986, item988)
		cond987 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	}
	terms989 := xs986
	p.consumeLiteral(")")
	_t1810 := &pb.Atom{Name: relation_id985, Terms: terms989}
	result991 := _t1810
	p.recordSpan(int(span_start990), "Atom")
	return result991
}

func (p *Parser) parse_pragma() *pb.Pragma {
	span_start997 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("pragma")
	_t1811 := p.parse_name()
	name992 := _t1811
	xs993 := []*pb.Term{}
	cond994 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	for cond994 {
		_t1812 := p.parse_term()
		item995 := _t1812
		xs993 = append(xs993, item995)
		cond994 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	}
	terms996 := xs993
	p.consumeLiteral(")")
	_t1813 := &pb.Pragma{Name: name992, Terms: terms996}
	result998 := _t1813
	p.recordSpan(int(span_start997), "Pragma")
	return result998
}

func (p *Parser) parse_primitive() *pb.Primitive {
	span_start1014 := int64(p.spanStart())
	var _t1814 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t1815 int64
		if p.matchLookaheadLiteral("primitive", 1) {
			_t1815 = 9
		} else {
			var _t1816 int64
			if p.matchLookaheadLiteral(">=", 1) {
				_t1816 = 4
			} else {
				var _t1817 int64
				if p.matchLookaheadLiteral(">", 1) {
					_t1817 = 3
				} else {
					var _t1818 int64
					if p.matchLookaheadLiteral("=", 1) {
						_t1818 = 0
					} else {
						var _t1819 int64
						if p.matchLookaheadLiteral("<=", 1) {
							_t1819 = 2
						} else {
							var _t1820 int64
							if p.matchLookaheadLiteral("<", 1) {
								_t1820 = 1
							} else {
								var _t1821 int64
								if p.matchLookaheadLiteral("/", 1) {
									_t1821 = 8
								} else {
									var _t1822 int64
									if p.matchLookaheadLiteral("-", 1) {
										_t1822 = 6
									} else {
										var _t1823 int64
										if p.matchLookaheadLiteral("+", 1) {
											_t1823 = 5
										} else {
											var _t1824 int64
											if p.matchLookaheadLiteral("*", 1) {
												_t1824 = 7
											} else {
												_t1824 = -1
											}
											_t1823 = _t1824
										}
										_t1822 = _t1823
									}
									_t1821 = _t1822
								}
								_t1820 = _t1821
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
	} else {
		_t1814 = -1
	}
	prediction999 := _t1814
	var _t1825 *pb.Primitive
	if prediction999 == 9 {
		p.consumeLiteral("(")
		p.consumeLiteral("primitive")
		_t1826 := p.parse_name()
		name1009 := _t1826
		xs1010 := []*pb.RelTerm{}
		cond1011 := ((((((((((((((p.matchLookaheadLiteral("#", 0) || p.matchLookaheadLiteral("(", 0)) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
		for cond1011 {
			_t1827 := p.parse_rel_term()
			item1012 := _t1827
			xs1010 = append(xs1010, item1012)
			cond1011 = ((((((((((((((p.matchLookaheadLiteral("#", 0) || p.matchLookaheadLiteral("(", 0)) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
		}
		rel_terms1013 := xs1010
		p.consumeLiteral(")")
		_t1828 := &pb.Primitive{Name: name1009, Terms: rel_terms1013}
		_t1825 = _t1828
	} else {
		var _t1829 *pb.Primitive
		if prediction999 == 8 {
			_t1830 := p.parse_divide()
			divide1008 := _t1830
			_t1829 = divide1008
		} else {
			var _t1831 *pb.Primitive
			if prediction999 == 7 {
				_t1832 := p.parse_multiply()
				multiply1007 := _t1832
				_t1831 = multiply1007
			} else {
				var _t1833 *pb.Primitive
				if prediction999 == 6 {
					_t1834 := p.parse_minus()
					minus1006 := _t1834
					_t1833 = minus1006
				} else {
					var _t1835 *pb.Primitive
					if prediction999 == 5 {
						_t1836 := p.parse_add()
						add1005 := _t1836
						_t1835 = add1005
					} else {
						var _t1837 *pb.Primitive
						if prediction999 == 4 {
							_t1838 := p.parse_gt_eq()
							gt_eq1004 := _t1838
							_t1837 = gt_eq1004
						} else {
							var _t1839 *pb.Primitive
							if prediction999 == 3 {
								_t1840 := p.parse_gt()
								gt1003 := _t1840
								_t1839 = gt1003
							} else {
								var _t1841 *pb.Primitive
								if prediction999 == 2 {
									_t1842 := p.parse_lt_eq()
									lt_eq1002 := _t1842
									_t1841 = lt_eq1002
								} else {
									var _t1843 *pb.Primitive
									if prediction999 == 1 {
										_t1844 := p.parse_lt()
										lt1001 := _t1844
										_t1843 = lt1001
									} else {
										var _t1845 *pb.Primitive
										if prediction999 == 0 {
											_t1846 := p.parse_eq()
											eq1000 := _t1846
											_t1845 = eq1000
										} else {
											panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in primitive", p.lookahead(0).Type, p.lookahead(0).Value)})
										}
										_t1843 = _t1845
									}
									_t1841 = _t1843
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
		_t1825 = _t1829
	}
	result1015 := _t1825
	p.recordSpan(int(span_start1014), "Primitive")
	return result1015
}

func (p *Parser) parse_eq() *pb.Primitive {
	span_start1018 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("=")
	_t1847 := p.parse_term()
	term1016 := _t1847
	_t1848 := p.parse_term()
	term_31017 := _t1848
	p.consumeLiteral(")")
	_t1849 := &pb.RelTerm{}
	_t1849.RelTermType = &pb.RelTerm_Term{Term: term1016}
	_t1850 := &pb.RelTerm{}
	_t1850.RelTermType = &pb.RelTerm_Term{Term: term_31017}
	_t1851 := &pb.Primitive{Name: "rel_primitive_eq", Terms: []*pb.RelTerm{_t1849, _t1850}}
	result1019 := _t1851
	p.recordSpan(int(span_start1018), "Primitive")
	return result1019
}

func (p *Parser) parse_lt() *pb.Primitive {
	span_start1022 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("<")
	_t1852 := p.parse_term()
	term1020 := _t1852
	_t1853 := p.parse_term()
	term_31021 := _t1853
	p.consumeLiteral(")")
	_t1854 := &pb.RelTerm{}
	_t1854.RelTermType = &pb.RelTerm_Term{Term: term1020}
	_t1855 := &pb.RelTerm{}
	_t1855.RelTermType = &pb.RelTerm_Term{Term: term_31021}
	_t1856 := &pb.Primitive{Name: "rel_primitive_lt_monotype", Terms: []*pb.RelTerm{_t1854, _t1855}}
	result1023 := _t1856
	p.recordSpan(int(span_start1022), "Primitive")
	return result1023
}

func (p *Parser) parse_lt_eq() *pb.Primitive {
	span_start1026 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("<=")
	_t1857 := p.parse_term()
	term1024 := _t1857
	_t1858 := p.parse_term()
	term_31025 := _t1858
	p.consumeLiteral(")")
	_t1859 := &pb.RelTerm{}
	_t1859.RelTermType = &pb.RelTerm_Term{Term: term1024}
	_t1860 := &pb.RelTerm{}
	_t1860.RelTermType = &pb.RelTerm_Term{Term: term_31025}
	_t1861 := &pb.Primitive{Name: "rel_primitive_lt_eq_monotype", Terms: []*pb.RelTerm{_t1859, _t1860}}
	result1027 := _t1861
	p.recordSpan(int(span_start1026), "Primitive")
	return result1027
}

func (p *Parser) parse_gt() *pb.Primitive {
	span_start1030 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral(">")
	_t1862 := p.parse_term()
	term1028 := _t1862
	_t1863 := p.parse_term()
	term_31029 := _t1863
	p.consumeLiteral(")")
	_t1864 := &pb.RelTerm{}
	_t1864.RelTermType = &pb.RelTerm_Term{Term: term1028}
	_t1865 := &pb.RelTerm{}
	_t1865.RelTermType = &pb.RelTerm_Term{Term: term_31029}
	_t1866 := &pb.Primitive{Name: "rel_primitive_gt_monotype", Terms: []*pb.RelTerm{_t1864, _t1865}}
	result1031 := _t1866
	p.recordSpan(int(span_start1030), "Primitive")
	return result1031
}

func (p *Parser) parse_gt_eq() *pb.Primitive {
	span_start1034 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral(">=")
	_t1867 := p.parse_term()
	term1032 := _t1867
	_t1868 := p.parse_term()
	term_31033 := _t1868
	p.consumeLiteral(")")
	_t1869 := &pb.RelTerm{}
	_t1869.RelTermType = &pb.RelTerm_Term{Term: term1032}
	_t1870 := &pb.RelTerm{}
	_t1870.RelTermType = &pb.RelTerm_Term{Term: term_31033}
	_t1871 := &pb.Primitive{Name: "rel_primitive_gt_eq_monotype", Terms: []*pb.RelTerm{_t1869, _t1870}}
	result1035 := _t1871
	p.recordSpan(int(span_start1034), "Primitive")
	return result1035
}

func (p *Parser) parse_add() *pb.Primitive {
	span_start1039 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("+")
	_t1872 := p.parse_term()
	term1036 := _t1872
	_t1873 := p.parse_term()
	term_31037 := _t1873
	_t1874 := p.parse_term()
	term_41038 := _t1874
	p.consumeLiteral(")")
	_t1875 := &pb.RelTerm{}
	_t1875.RelTermType = &pb.RelTerm_Term{Term: term1036}
	_t1876 := &pb.RelTerm{}
	_t1876.RelTermType = &pb.RelTerm_Term{Term: term_31037}
	_t1877 := &pb.RelTerm{}
	_t1877.RelTermType = &pb.RelTerm_Term{Term: term_41038}
	_t1878 := &pb.Primitive{Name: "rel_primitive_add_monotype", Terms: []*pb.RelTerm{_t1875, _t1876, _t1877}}
	result1040 := _t1878
	p.recordSpan(int(span_start1039), "Primitive")
	return result1040
}

func (p *Parser) parse_minus() *pb.Primitive {
	span_start1044 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("-")
	_t1879 := p.parse_term()
	term1041 := _t1879
	_t1880 := p.parse_term()
	term_31042 := _t1880
	_t1881 := p.parse_term()
	term_41043 := _t1881
	p.consumeLiteral(")")
	_t1882 := &pb.RelTerm{}
	_t1882.RelTermType = &pb.RelTerm_Term{Term: term1041}
	_t1883 := &pb.RelTerm{}
	_t1883.RelTermType = &pb.RelTerm_Term{Term: term_31042}
	_t1884 := &pb.RelTerm{}
	_t1884.RelTermType = &pb.RelTerm_Term{Term: term_41043}
	_t1885 := &pb.Primitive{Name: "rel_primitive_subtract_monotype", Terms: []*pb.RelTerm{_t1882, _t1883, _t1884}}
	result1045 := _t1885
	p.recordSpan(int(span_start1044), "Primitive")
	return result1045
}

func (p *Parser) parse_multiply() *pb.Primitive {
	span_start1049 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("*")
	_t1886 := p.parse_term()
	term1046 := _t1886
	_t1887 := p.parse_term()
	term_31047 := _t1887
	_t1888 := p.parse_term()
	term_41048 := _t1888
	p.consumeLiteral(")")
	_t1889 := &pb.RelTerm{}
	_t1889.RelTermType = &pb.RelTerm_Term{Term: term1046}
	_t1890 := &pb.RelTerm{}
	_t1890.RelTermType = &pb.RelTerm_Term{Term: term_31047}
	_t1891 := &pb.RelTerm{}
	_t1891.RelTermType = &pb.RelTerm_Term{Term: term_41048}
	_t1892 := &pb.Primitive{Name: "rel_primitive_multiply_monotype", Terms: []*pb.RelTerm{_t1889, _t1890, _t1891}}
	result1050 := _t1892
	p.recordSpan(int(span_start1049), "Primitive")
	return result1050
}

func (p *Parser) parse_divide() *pb.Primitive {
	span_start1054 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("/")
	_t1893 := p.parse_term()
	term1051 := _t1893
	_t1894 := p.parse_term()
	term_31052 := _t1894
	_t1895 := p.parse_term()
	term_41053 := _t1895
	p.consumeLiteral(")")
	_t1896 := &pb.RelTerm{}
	_t1896.RelTermType = &pb.RelTerm_Term{Term: term1051}
	_t1897 := &pb.RelTerm{}
	_t1897.RelTermType = &pb.RelTerm_Term{Term: term_31052}
	_t1898 := &pb.RelTerm{}
	_t1898.RelTermType = &pb.RelTerm_Term{Term: term_41053}
	_t1899 := &pb.Primitive{Name: "rel_primitive_divide_monotype", Terms: []*pb.RelTerm{_t1896, _t1897, _t1898}}
	result1055 := _t1899
	p.recordSpan(int(span_start1054), "Primitive")
	return result1055
}

func (p *Parser) parse_rel_term() *pb.RelTerm {
	span_start1059 := int64(p.spanStart())
	var _t1900 int64
	if p.matchLookaheadLiteral("true", 0) {
		_t1900 = 1
	} else {
		var _t1901 int64
		if p.matchLookaheadLiteral("missing", 0) {
			_t1901 = 1
		} else {
			var _t1902 int64
			if p.matchLookaheadLiteral("false", 0) {
				_t1902 = 1
			} else {
				var _t1903 int64
				if p.matchLookaheadLiteral("(", 0) {
					_t1903 = 1
				} else {
					var _t1904 int64
					if p.matchLookaheadLiteral("#", 0) {
						_t1904 = 0
					} else {
						var _t1905 int64
						if p.matchLookaheadTerminal("SYMBOL", 0) {
							_t1905 = 1
						} else {
							var _t1906 int64
							if p.matchLookaheadTerminal("UINT32", 0) {
								_t1906 = 1
							} else {
								var _t1907 int64
								if p.matchLookaheadTerminal("UINT128", 0) {
									_t1907 = 1
								} else {
									var _t1908 int64
									if p.matchLookaheadTerminal("STRING", 0) {
										_t1908 = 1
									} else {
										var _t1909 int64
										if p.matchLookaheadTerminal("INT32", 0) {
											_t1909 = 1
										} else {
											var _t1910 int64
											if p.matchLookaheadTerminal("INT128", 0) {
												_t1910 = 1
											} else {
												var _t1911 int64
												if p.matchLookaheadTerminal("INT", 0) {
													_t1911 = 1
												} else {
													var _t1912 int64
													if p.matchLookaheadTerminal("FLOAT32", 0) {
														_t1912 = 1
													} else {
														var _t1913 int64
														if p.matchLookaheadTerminal("FLOAT", 0) {
															_t1913 = 1
														} else {
															var _t1914 int64
															if p.matchLookaheadTerminal("DECIMAL", 0) {
																_t1914 = 1
															} else {
																_t1914 = -1
															}
															_t1913 = _t1914
														}
														_t1912 = _t1913
													}
													_t1911 = _t1912
												}
												_t1910 = _t1911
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
	prediction1056 := _t1900
	var _t1915 *pb.RelTerm
	if prediction1056 == 1 {
		_t1916 := p.parse_term()
		term1058 := _t1916
		_t1917 := &pb.RelTerm{}
		_t1917.RelTermType = &pb.RelTerm_Term{Term: term1058}
		_t1915 = _t1917
	} else {
		var _t1918 *pb.RelTerm
		if prediction1056 == 0 {
			_t1919 := p.parse_specialized_value()
			specialized_value1057 := _t1919
			_t1920 := &pb.RelTerm{}
			_t1920.RelTermType = &pb.RelTerm_SpecializedValue{SpecializedValue: specialized_value1057}
			_t1918 = _t1920
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in rel_term", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t1915 = _t1918
	}
	result1060 := _t1915
	p.recordSpan(int(span_start1059), "RelTerm")
	return result1060
}

func (p *Parser) parse_specialized_value() *pb.Value {
	span_start1062 := int64(p.spanStart())
	p.consumeLiteral("#")
	_t1921 := p.parse_raw_value()
	raw_value1061 := _t1921
	result1063 := raw_value1061
	p.recordSpan(int(span_start1062), "Value")
	return result1063
}

func (p *Parser) parse_rel_atom() *pb.RelAtom {
	span_start1069 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("relatom")
	_t1922 := p.parse_name()
	name1064 := _t1922
	xs1065 := []*pb.RelTerm{}
	cond1066 := ((((((((((((((p.matchLookaheadLiteral("#", 0) || p.matchLookaheadLiteral("(", 0)) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	for cond1066 {
		_t1923 := p.parse_rel_term()
		item1067 := _t1923
		xs1065 = append(xs1065, item1067)
		cond1066 = ((((((((((((((p.matchLookaheadLiteral("#", 0) || p.matchLookaheadLiteral("(", 0)) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0)) || p.matchLookaheadTerminal("SYMBOL", 0))
	}
	rel_terms1068 := xs1065
	p.consumeLiteral(")")
	_t1924 := &pb.RelAtom{Name: name1064, Terms: rel_terms1068}
	result1070 := _t1924
	p.recordSpan(int(span_start1069), "RelAtom")
	return result1070
}

func (p *Parser) parse_cast() *pb.Cast {
	span_start1073 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("cast")
	_t1925 := p.parse_term()
	term1071 := _t1925
	_t1926 := p.parse_term()
	term_31072 := _t1926
	p.consumeLiteral(")")
	_t1927 := &pb.Cast{Input: term1071, Result: term_31072}
	result1074 := _t1927
	p.recordSpan(int(span_start1073), "Cast")
	return result1074
}

func (p *Parser) parse_attrs() []*pb.Attribute {
	p.consumeLiteral("(")
	p.consumeLiteral("attrs")
	xs1075 := []*pb.Attribute{}
	cond1076 := p.matchLookaheadLiteral("(", 0)
	for cond1076 {
		_t1928 := p.parse_attribute()
		item1077 := _t1928
		xs1075 = append(xs1075, item1077)
		cond1076 = p.matchLookaheadLiteral("(", 0)
	}
	attributes1078 := xs1075
	p.consumeLiteral(")")
	return attributes1078
}

func (p *Parser) parse_attribute() *pb.Attribute {
	span_start1084 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("attribute")
	_t1929 := p.parse_name()
	name1079 := _t1929
	xs1080 := []*pb.Value{}
	cond1081 := ((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0))
	for cond1081 {
		_t1930 := p.parse_raw_value()
		item1082 := _t1930
		xs1080 = append(xs1080, item1082)
		cond1081 = ((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("false", 0)) || p.matchLookaheadLiteral("missing", 0)) || p.matchLookaheadLiteral("true", 0)) || p.matchLookaheadTerminal("DECIMAL", 0)) || p.matchLookaheadTerminal("FLOAT", 0)) || p.matchLookaheadTerminal("FLOAT32", 0)) || p.matchLookaheadTerminal("INT", 0)) || p.matchLookaheadTerminal("INT128", 0)) || p.matchLookaheadTerminal("INT32", 0)) || p.matchLookaheadTerminal("STRING", 0)) || p.matchLookaheadTerminal("UINT128", 0)) || p.matchLookaheadTerminal("UINT32", 0))
	}
	raw_values1083 := xs1080
	p.consumeLiteral(")")
	_t1931 := &pb.Attribute{Name: name1079, Args: raw_values1083}
	result1085 := _t1931
	p.recordSpan(int(span_start1084), "Attribute")
	return result1085
}

func (p *Parser) parse_algorithm() *pb.Algorithm {
	span_start1092 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("algorithm")
	xs1086 := []*pb.RelationId{}
	cond1087 := (p.matchLookaheadLiteral(":", 0) || p.matchLookaheadTerminal("UINT128", 0))
	for cond1087 {
		_t1932 := p.parse_relation_id()
		item1088 := _t1932
		xs1086 = append(xs1086, item1088)
		cond1087 = (p.matchLookaheadLiteral(":", 0) || p.matchLookaheadTerminal("UINT128", 0))
	}
	relation_ids1089 := xs1086
	_t1933 := p.parse_script()
	script1090 := _t1933
	var _t1934 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t1935 := p.parse_attrs()
		_t1934 = _t1935
	}
	attrs1091 := _t1934
	p.consumeLiteral(")")
	_t1936 := attrs1091
	if attrs1091 == nil {
		_t1936 = []*pb.Attribute{}
	}
	_t1937 := &pb.Algorithm{Global: relation_ids1089, Body: script1090, Attrs: _t1936}
	result1093 := _t1937
	p.recordSpan(int(span_start1092), "Algorithm")
	return result1093
}

func (p *Parser) parse_script() *pb.Script {
	span_start1098 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("script")
	xs1094 := []*pb.Construct{}
	cond1095 := p.matchLookaheadLiteral("(", 0)
	for cond1095 {
		_t1938 := p.parse_construct()
		item1096 := _t1938
		xs1094 = append(xs1094, item1096)
		cond1095 = p.matchLookaheadLiteral("(", 0)
	}
	constructs1097 := xs1094
	p.consumeLiteral(")")
	_t1939 := &pb.Script{Constructs: constructs1097}
	result1099 := _t1939
	p.recordSpan(int(span_start1098), "Script")
	return result1099
}

func (p *Parser) parse_construct() *pb.Construct {
	span_start1103 := int64(p.spanStart())
	var _t1940 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t1941 int64
		if p.matchLookaheadLiteral("upsert", 1) {
			_t1941 = 1
		} else {
			var _t1942 int64
			if p.matchLookaheadLiteral("monus", 1) {
				_t1942 = 1
			} else {
				var _t1943 int64
				if p.matchLookaheadLiteral("monoid", 1) {
					_t1943 = 1
				} else {
					var _t1944 int64
					if p.matchLookaheadLiteral("loop", 1) {
						_t1944 = 0
					} else {
						var _t1945 int64
						if p.matchLookaheadLiteral("break", 1) {
							_t1945 = 1
						} else {
							var _t1946 int64
							if p.matchLookaheadLiteral("assign", 1) {
								_t1946 = 1
							} else {
								_t1946 = -1
							}
							_t1945 = _t1946
						}
						_t1944 = _t1945
					}
					_t1943 = _t1944
				}
				_t1942 = _t1943
			}
			_t1941 = _t1942
		}
		_t1940 = _t1941
	} else {
		_t1940 = -1
	}
	prediction1100 := _t1940
	var _t1947 *pb.Construct
	if prediction1100 == 1 {
		_t1948 := p.parse_instruction()
		instruction1102 := _t1948
		_t1949 := &pb.Construct{}
		_t1949.ConstructType = &pb.Construct_Instruction{Instruction: instruction1102}
		_t1947 = _t1949
	} else {
		var _t1950 *pb.Construct
		if prediction1100 == 0 {
			_t1951 := p.parse_loop()
			loop1101 := _t1951
			_t1952 := &pb.Construct{}
			_t1952.ConstructType = &pb.Construct_Loop{Loop: loop1101}
			_t1950 = _t1952
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in construct", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t1947 = _t1950
	}
	result1104 := _t1947
	p.recordSpan(int(span_start1103), "Construct")
	return result1104
}

func (p *Parser) parse_loop() *pb.Loop {
	span_start1108 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("loop")
	_t1953 := p.parse_init()
	init1105 := _t1953
	_t1954 := p.parse_script()
	script1106 := _t1954
	var _t1955 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t1956 := p.parse_attrs()
		_t1955 = _t1956
	}
	attrs1107 := _t1955
	p.consumeLiteral(")")
	_t1957 := attrs1107
	if attrs1107 == nil {
		_t1957 = []*pb.Attribute{}
	}
	_t1958 := &pb.Loop{Init: init1105, Body: script1106, Attrs: _t1957}
	result1109 := _t1958
	p.recordSpan(int(span_start1108), "Loop")
	return result1109
}

func (p *Parser) parse_init() []*pb.Instruction {
	p.consumeLiteral("(")
	p.consumeLiteral("init")
	xs1110 := []*pb.Instruction{}
	cond1111 := p.matchLookaheadLiteral("(", 0)
	for cond1111 {
		_t1959 := p.parse_instruction()
		item1112 := _t1959
		xs1110 = append(xs1110, item1112)
		cond1111 = p.matchLookaheadLiteral("(", 0)
	}
	instructions1113 := xs1110
	p.consumeLiteral(")")
	return instructions1113
}

func (p *Parser) parse_instruction() *pb.Instruction {
	span_start1120 := int64(p.spanStart())
	var _t1960 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t1961 int64
		if p.matchLookaheadLiteral("upsert", 1) {
			_t1961 = 1
		} else {
			var _t1962 int64
			if p.matchLookaheadLiteral("monus", 1) {
				_t1962 = 4
			} else {
				var _t1963 int64
				if p.matchLookaheadLiteral("monoid", 1) {
					_t1963 = 3
				} else {
					var _t1964 int64
					if p.matchLookaheadLiteral("break", 1) {
						_t1964 = 2
					} else {
						var _t1965 int64
						if p.matchLookaheadLiteral("assign", 1) {
							_t1965 = 0
						} else {
							_t1965 = -1
						}
						_t1964 = _t1965
					}
					_t1963 = _t1964
				}
				_t1962 = _t1963
			}
			_t1961 = _t1962
		}
		_t1960 = _t1961
	} else {
		_t1960 = -1
	}
	prediction1114 := _t1960
	var _t1966 *pb.Instruction
	if prediction1114 == 4 {
		_t1967 := p.parse_monus_def()
		monus_def1119 := _t1967
		_t1968 := &pb.Instruction{}
		_t1968.InstrType = &pb.Instruction_MonusDef{MonusDef: monus_def1119}
		_t1966 = _t1968
	} else {
		var _t1969 *pb.Instruction
		if prediction1114 == 3 {
			_t1970 := p.parse_monoid_def()
			monoid_def1118 := _t1970
			_t1971 := &pb.Instruction{}
			_t1971.InstrType = &pb.Instruction_MonoidDef{MonoidDef: monoid_def1118}
			_t1969 = _t1971
		} else {
			var _t1972 *pb.Instruction
			if prediction1114 == 2 {
				_t1973 := p.parse_break()
				break1117 := _t1973
				_t1974 := &pb.Instruction{}
				_t1974.InstrType = &pb.Instruction_Break{Break: break1117}
				_t1972 = _t1974
			} else {
				var _t1975 *pb.Instruction
				if prediction1114 == 1 {
					_t1976 := p.parse_upsert()
					upsert1116 := _t1976
					_t1977 := &pb.Instruction{}
					_t1977.InstrType = &pb.Instruction_Upsert{Upsert: upsert1116}
					_t1975 = _t1977
				} else {
					var _t1978 *pb.Instruction
					if prediction1114 == 0 {
						_t1979 := p.parse_assign()
						assign1115 := _t1979
						_t1980 := &pb.Instruction{}
						_t1980.InstrType = &pb.Instruction_Assign{Assign: assign1115}
						_t1978 = _t1980
					} else {
						panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in instruction", p.lookahead(0).Type, p.lookahead(0).Value)})
					}
					_t1975 = _t1978
				}
				_t1972 = _t1975
			}
			_t1969 = _t1972
		}
		_t1966 = _t1969
	}
	result1121 := _t1966
	p.recordSpan(int(span_start1120), "Instruction")
	return result1121
}

func (p *Parser) parse_assign() *pb.Assign {
	span_start1125 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("assign")
	_t1981 := p.parse_relation_id()
	relation_id1122 := _t1981
	_t1982 := p.parse_abstraction()
	abstraction1123 := _t1982
	var _t1983 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t1984 := p.parse_attrs()
		_t1983 = _t1984
	}
	attrs1124 := _t1983
	p.consumeLiteral(")")
	_t1985 := attrs1124
	if attrs1124 == nil {
		_t1985 = []*pb.Attribute{}
	}
	_t1986 := &pb.Assign{Name: relation_id1122, Body: abstraction1123, Attrs: _t1985}
	result1126 := _t1986
	p.recordSpan(int(span_start1125), "Assign")
	return result1126
}

func (p *Parser) parse_upsert() *pb.Upsert {
	span_start1130 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("upsert")
	_t1987 := p.parse_relation_id()
	relation_id1127 := _t1987
	_t1988 := p.parse_abstraction_with_arity()
	abstraction_with_arity1128 := _t1988
	var _t1989 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t1990 := p.parse_attrs()
		_t1989 = _t1990
	}
	attrs1129 := _t1989
	p.consumeLiteral(")")
	_t1991 := attrs1129
	if attrs1129 == nil {
		_t1991 = []*pb.Attribute{}
	}
	_t1992 := &pb.Upsert{Name: relation_id1127, Body: abstraction_with_arity1128[0].(*pb.Abstraction), Attrs: _t1991, ValueArity: abstraction_with_arity1128[1].(int64)}
	result1131 := _t1992
	p.recordSpan(int(span_start1130), "Upsert")
	return result1131
}

func (p *Parser) parse_abstraction_with_arity() []interface{} {
	p.consumeLiteral("(")
	_t1993 := p.parse_bindings()
	bindings1132 := _t1993
	_t1994 := p.parse_formula()
	formula1133 := _t1994
	p.consumeLiteral(")")
	_t1995 := &pb.Abstraction{Vars: listConcat(bindings1132[0].([]*pb.Binding), bindings1132[1].([]*pb.Binding)), Value: formula1133}
	return []interface{}{_t1995, int64(len(bindings1132[1].([]*pb.Binding)))}
}

func (p *Parser) parse_break() *pb.Break {
	span_start1137 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("break")
	_t1996 := p.parse_relation_id()
	relation_id1134 := _t1996
	_t1997 := p.parse_abstraction()
	abstraction1135 := _t1997
	var _t1998 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t1999 := p.parse_attrs()
		_t1998 = _t1999
	}
	attrs1136 := _t1998
	p.consumeLiteral(")")
	_t2000 := attrs1136
	if attrs1136 == nil {
		_t2000 = []*pb.Attribute{}
	}
	_t2001 := &pb.Break{Name: relation_id1134, Body: abstraction1135, Attrs: _t2000}
	result1138 := _t2001
	p.recordSpan(int(span_start1137), "Break")
	return result1138
}

func (p *Parser) parse_monoid_def() *pb.MonoidDef {
	span_start1143 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("monoid")
	_t2002 := p.parse_monoid()
	monoid1139 := _t2002
	_t2003 := p.parse_relation_id()
	relation_id1140 := _t2003
	_t2004 := p.parse_abstraction_with_arity()
	abstraction_with_arity1141 := _t2004
	var _t2005 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t2006 := p.parse_attrs()
		_t2005 = _t2006
	}
	attrs1142 := _t2005
	p.consumeLiteral(")")
	_t2007 := attrs1142
	if attrs1142 == nil {
		_t2007 = []*pb.Attribute{}
	}
	_t2008 := &pb.MonoidDef{Monoid: monoid1139, Name: relation_id1140, Body: abstraction_with_arity1141[0].(*pb.Abstraction), Attrs: _t2007, ValueArity: abstraction_with_arity1141[1].(int64)}
	result1144 := _t2008
	p.recordSpan(int(span_start1143), "MonoidDef")
	return result1144
}

func (p *Parser) parse_monoid() *pb.Monoid {
	span_start1150 := int64(p.spanStart())
	var _t2009 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2010 int64
		if p.matchLookaheadLiteral("sum", 1) {
			_t2010 = 3
		} else {
			var _t2011 int64
			if p.matchLookaheadLiteral("or", 1) {
				_t2011 = 0
			} else {
				var _t2012 int64
				if p.matchLookaheadLiteral("min", 1) {
					_t2012 = 1
				} else {
					var _t2013 int64
					if p.matchLookaheadLiteral("max", 1) {
						_t2013 = 2
					} else {
						_t2013 = -1
					}
					_t2012 = _t2013
				}
				_t2011 = _t2012
			}
			_t2010 = _t2011
		}
		_t2009 = _t2010
	} else {
		_t2009 = -1
	}
	prediction1145 := _t2009
	var _t2014 *pb.Monoid
	if prediction1145 == 3 {
		_t2015 := p.parse_sum_monoid()
		sum_monoid1149 := _t2015
		_t2016 := &pb.Monoid{}
		_t2016.Value = &pb.Monoid_SumMonoid{SumMonoid: sum_monoid1149}
		_t2014 = _t2016
	} else {
		var _t2017 *pb.Monoid
		if prediction1145 == 2 {
			_t2018 := p.parse_max_monoid()
			max_monoid1148 := _t2018
			_t2019 := &pb.Monoid{}
			_t2019.Value = &pb.Monoid_MaxMonoid{MaxMonoid: max_monoid1148}
			_t2017 = _t2019
		} else {
			var _t2020 *pb.Monoid
			if prediction1145 == 1 {
				_t2021 := p.parse_min_monoid()
				min_monoid1147 := _t2021
				_t2022 := &pb.Monoid{}
				_t2022.Value = &pb.Monoid_MinMonoid{MinMonoid: min_monoid1147}
				_t2020 = _t2022
			} else {
				var _t2023 *pb.Monoid
				if prediction1145 == 0 {
					_t2024 := p.parse_or_monoid()
					or_monoid1146 := _t2024
					_t2025 := &pb.Monoid{}
					_t2025.Value = &pb.Monoid_OrMonoid{OrMonoid: or_monoid1146}
					_t2023 = _t2025
				} else {
					panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in monoid", p.lookahead(0).Type, p.lookahead(0).Value)})
				}
				_t2020 = _t2023
			}
			_t2017 = _t2020
		}
		_t2014 = _t2017
	}
	result1151 := _t2014
	p.recordSpan(int(span_start1150), "Monoid")
	return result1151
}

func (p *Parser) parse_or_monoid() *pb.OrMonoid {
	span_start1152 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("or")
	p.consumeLiteral(")")
	_t2026 := &pb.OrMonoid{}
	result1153 := _t2026
	p.recordSpan(int(span_start1152), "OrMonoid")
	return result1153
}

func (p *Parser) parse_min_monoid() *pb.MinMonoid {
	span_start1155 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("min")
	_t2027 := p.parse_type()
	type1154 := _t2027
	p.consumeLiteral(")")
	_t2028 := &pb.MinMonoid{Type: type1154}
	result1156 := _t2028
	p.recordSpan(int(span_start1155), "MinMonoid")
	return result1156
}

func (p *Parser) parse_max_monoid() *pb.MaxMonoid {
	span_start1158 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("max")
	_t2029 := p.parse_type()
	type1157 := _t2029
	p.consumeLiteral(")")
	_t2030 := &pb.MaxMonoid{Type: type1157}
	result1159 := _t2030
	p.recordSpan(int(span_start1158), "MaxMonoid")
	return result1159
}

func (p *Parser) parse_sum_monoid() *pb.SumMonoid {
	span_start1161 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("sum")
	_t2031 := p.parse_type()
	type1160 := _t2031
	p.consumeLiteral(")")
	_t2032 := &pb.SumMonoid{Type: type1160}
	result1162 := _t2032
	p.recordSpan(int(span_start1161), "SumMonoid")
	return result1162
}

func (p *Parser) parse_monus_def() *pb.MonusDef {
	span_start1167 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("monus")
	_t2033 := p.parse_monoid()
	monoid1163 := _t2033
	_t2034 := p.parse_relation_id()
	relation_id1164 := _t2034
	_t2035 := p.parse_abstraction_with_arity()
	abstraction_with_arity1165 := _t2035
	var _t2036 []*pb.Attribute
	if p.matchLookaheadLiteral("(", 0) {
		_t2037 := p.parse_attrs()
		_t2036 = _t2037
	}
	attrs1166 := _t2036
	p.consumeLiteral(")")
	_t2038 := attrs1166
	if attrs1166 == nil {
		_t2038 = []*pb.Attribute{}
	}
	_t2039 := &pb.MonusDef{Monoid: monoid1163, Name: relation_id1164, Body: abstraction_with_arity1165[0].(*pb.Abstraction), Attrs: _t2038, ValueArity: abstraction_with_arity1165[1].(int64)}
	result1168 := _t2039
	p.recordSpan(int(span_start1167), "MonusDef")
	return result1168
}

func (p *Parser) parse_constraint() *pb.Constraint {
	span_start1173 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("functional_dependency")
	_t2040 := p.parse_relation_id()
	relation_id1169 := _t2040
	_t2041 := p.parse_abstraction()
	abstraction1170 := _t2041
	_t2042 := p.parse_functional_dependency_keys()
	functional_dependency_keys1171 := _t2042
	_t2043 := p.parse_functional_dependency_values()
	functional_dependency_values1172 := _t2043
	p.consumeLiteral(")")
	_t2044 := &pb.FunctionalDependency{Guard: abstraction1170, Keys: functional_dependency_keys1171, Values: functional_dependency_values1172}
	_t2045 := &pb.Constraint{Name: relation_id1169}
	_t2045.ConstraintType = &pb.Constraint_FunctionalDependency{FunctionalDependency: _t2044}
	result1174 := _t2045
	p.recordSpan(int(span_start1173), "Constraint")
	return result1174
}

func (p *Parser) parse_functional_dependency_keys() []*pb.Var {
	p.consumeLiteral("(")
	p.consumeLiteral("keys")
	xs1175 := []*pb.Var{}
	cond1176 := p.matchLookaheadTerminal("SYMBOL", 0)
	for cond1176 {
		_t2046 := p.parse_var()
		item1177 := _t2046
		xs1175 = append(xs1175, item1177)
		cond1176 = p.matchLookaheadTerminal("SYMBOL", 0)
	}
	vars1178 := xs1175
	p.consumeLiteral(")")
	return vars1178
}

func (p *Parser) parse_functional_dependency_values() []*pb.Var {
	p.consumeLiteral("(")
	p.consumeLiteral("values")
	xs1179 := []*pb.Var{}
	cond1180 := p.matchLookaheadTerminal("SYMBOL", 0)
	for cond1180 {
		_t2047 := p.parse_var()
		item1181 := _t2047
		xs1179 = append(xs1179, item1181)
		cond1180 = p.matchLookaheadTerminal("SYMBOL", 0)
	}
	vars1182 := xs1179
	p.consumeLiteral(")")
	return vars1182
}

func (p *Parser) parse_data() *pb.Data {
	span_start1188 := int64(p.spanStart())
	var _t2048 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2049 int64
		if p.matchLookaheadLiteral("iceberg_data", 1) {
			_t2049 = 3
		} else {
			var _t2050 int64
			if p.matchLookaheadLiteral("edb", 1) {
				_t2050 = 0
			} else {
				var _t2051 int64
				if p.matchLookaheadLiteral("csv_data", 1) {
					_t2051 = 2
				} else {
					var _t2052 int64
					if p.matchLookaheadLiteral("betree_relation", 1) {
						_t2052 = 1
					} else {
						_t2052 = -1
					}
					_t2051 = _t2052
				}
				_t2050 = _t2051
			}
			_t2049 = _t2050
		}
		_t2048 = _t2049
	} else {
		_t2048 = -1
	}
	prediction1183 := _t2048
	var _t2053 *pb.Data
	if prediction1183 == 3 {
		_t2054 := p.parse_iceberg_data()
		iceberg_data1187 := _t2054
		_t2055 := &pb.Data{}
		_t2055.DataType = &pb.Data_IcebergData{IcebergData: iceberg_data1187}
		_t2053 = _t2055
	} else {
		var _t2056 *pb.Data
		if prediction1183 == 2 {
			_t2057 := p.parse_csv_data()
			csv_data1186 := _t2057
			_t2058 := &pb.Data{}
			_t2058.DataType = &pb.Data_CsvData{CsvData: csv_data1186}
			_t2056 = _t2058
		} else {
			var _t2059 *pb.Data
			if prediction1183 == 1 {
				_t2060 := p.parse_betree_relation()
				betree_relation1185 := _t2060
				_t2061 := &pb.Data{}
				_t2061.DataType = &pb.Data_BetreeRelation{BetreeRelation: betree_relation1185}
				_t2059 = _t2061
			} else {
				var _t2062 *pb.Data
				if prediction1183 == 0 {
					_t2063 := p.parse_edb()
					edb1184 := _t2063
					_t2064 := &pb.Data{}
					_t2064.DataType = &pb.Data_Edb{Edb: edb1184}
					_t2062 = _t2064
				} else {
					panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in data", p.lookahead(0).Type, p.lookahead(0).Value)})
				}
				_t2059 = _t2062
			}
			_t2056 = _t2059
		}
		_t2053 = _t2056
	}
	result1189 := _t2053
	p.recordSpan(int(span_start1188), "Data")
	return result1189
}

func (p *Parser) parse_edb() *pb.EDB {
	span_start1193 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("edb")
	_t2065 := p.parse_relation_id()
	relation_id1190 := _t2065
	_t2066 := p.parse_edb_path()
	edb_path1191 := _t2066
	_t2067 := p.parse_edb_types()
	edb_types1192 := _t2067
	p.consumeLiteral(")")
	_t2068 := &pb.EDB{TargetId: relation_id1190, Path: edb_path1191, Types: edb_types1192}
	result1194 := _t2068
	p.recordSpan(int(span_start1193), "EDB")
	return result1194
}

func (p *Parser) parse_edb_path() []string {
	p.consumeLiteral("[")
	xs1195 := []string{}
	cond1196 := p.matchLookaheadTerminal("STRING", 0)
	for cond1196 {
		item1197 := p.consumeTerminal("STRING").Value.str
		xs1195 = append(xs1195, item1197)
		cond1196 = p.matchLookaheadTerminal("STRING", 0)
	}
	strings1198 := xs1195
	p.consumeLiteral("]")
	return strings1198
}

func (p *Parser) parse_edb_types() []*pb.Type {
	p.consumeLiteral("[")
	xs1199 := []*pb.Type{}
	cond1200 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	for cond1200 {
		_t2069 := p.parse_type()
		item1201 := _t2069
		xs1199 = append(xs1199, item1201)
		cond1200 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	}
	types1202 := xs1199
	p.consumeLiteral("]")
	return types1202
}

func (p *Parser) parse_betree_relation() *pb.BeTreeRelation {
	span_start1205 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("betree_relation")
	_t2070 := p.parse_relation_id()
	relation_id1203 := _t2070
	_t2071 := p.parse_betree_info()
	betree_info1204 := _t2071
	p.consumeLiteral(")")
	_t2072 := &pb.BeTreeRelation{Name: relation_id1203, RelationInfo: betree_info1204}
	result1206 := _t2072
	p.recordSpan(int(span_start1205), "BeTreeRelation")
	return result1206
}

func (p *Parser) parse_betree_info() *pb.BeTreeInfo {
	span_start1210 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("betree_info")
	_t2073 := p.parse_betree_info_key_types()
	betree_info_key_types1207 := _t2073
	_t2074 := p.parse_betree_info_value_types()
	betree_info_value_types1208 := _t2074
	_t2075 := p.parse_config_dict()
	config_dict1209 := _t2075
	p.consumeLiteral(")")
	_t2076 := p.construct_betree_info(betree_info_key_types1207, betree_info_value_types1208, config_dict1209)
	result1211 := _t2076
	p.recordSpan(int(span_start1210), "BeTreeInfo")
	return result1211
}

func (p *Parser) parse_betree_info_key_types() []*pb.Type {
	p.consumeLiteral("(")
	p.consumeLiteral("key_types")
	xs1212 := []*pb.Type{}
	cond1213 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	for cond1213 {
		_t2077 := p.parse_type()
		item1214 := _t2077
		xs1212 = append(xs1212, item1214)
		cond1213 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	}
	types1215 := xs1212
	p.consumeLiteral(")")
	return types1215
}

func (p *Parser) parse_betree_info_value_types() []*pb.Type {
	p.consumeLiteral("(")
	p.consumeLiteral("value_types")
	xs1216 := []*pb.Type{}
	cond1217 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	for cond1217 {
		_t2078 := p.parse_type()
		item1218 := _t2078
		xs1216 = append(xs1216, item1218)
		cond1217 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	}
	types1219 := xs1216
	p.consumeLiteral(")")
	return types1219
}

func (p *Parser) parse_csv_data() *pb.CSVData {
	span_start1225 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("csv_data")
	_t2079 := p.parse_csvlocator()
	csvlocator1220 := _t2079
	_t2080 := p.parse_csv_config()
	csv_config1221 := _t2080
	var _t2081 []*pb.GNFColumn
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("columns", 1)) {
		_t2082 := p.parse_gnf_columns()
		_t2081 = _t2082
	}
	gnf_columns1222 := _t2081
	var _t2083 *pb.TargetRelations
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("relations", 1)) {
		_t2084 := p.parse_target_relations()
		_t2083 = _t2084
	}
	target_relations1223 := _t2083
	_t2085 := p.parse_csv_asof()
	csv_asof1224 := _t2085
	p.consumeLiteral(")")
	_t2086 := p.construct_csv_data(csvlocator1220, csv_config1221, gnf_columns1222, target_relations1223, csv_asof1224)
	result1226 := _t2086
	p.recordSpan(int(span_start1225), "CSVData")
	return result1226
}

func (p *Parser) parse_csvlocator() *pb.CSVLocator {
	span_start1230 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("csv_locator")
	var _t2087 []string
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("paths", 1)) {
		_t2088 := p.parse_csv_locator_paths()
		_t2087 = _t2088
	}
	csv_locator_paths1227 := _t2087
	var _t2089 *string
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("inline_data", 1)) {
		_t2090 := p.parse_csv_locator_inline_data()
		_t2089 = ptr(_t2090)
	}
	csv_locator_inline_data1228 := _t2089
	var _t2091 *bool
	if p.matchLookaheadLiteral("(", 0) {
		_t2092 := p.parse_csv_locator_skip_missing_files()
		_t2091 = ptr(_t2092)
	}
	csv_locator_skip_missing_files1229 := _t2091
	p.consumeLiteral(")")
	_t2093 := csv_locator_paths1227
	if csv_locator_paths1227 == nil {
		_t2093 = []string{}
	}
	_t2094 := &pb.CSVLocator{Paths: _t2093, InlineData: []byte(deref(csv_locator_inline_data1228, "")), SkipMissingFiles: deref(csv_locator_skip_missing_files1229, false)}
	result1231 := _t2094
	p.recordSpan(int(span_start1230), "CSVLocator")
	return result1231
}

func (p *Parser) parse_csv_locator_paths() []string {
	p.consumeLiteral("(")
	p.consumeLiteral("paths")
	xs1232 := []string{}
	cond1233 := p.matchLookaheadTerminal("STRING", 0)
	for cond1233 {
		item1234 := p.consumeTerminal("STRING").Value.str
		xs1232 = append(xs1232, item1234)
		cond1233 = p.matchLookaheadTerminal("STRING", 0)
	}
	strings1235 := xs1232
	p.consumeLiteral(")")
	return strings1235
}

func (p *Parser) parse_csv_locator_inline_data() string {
	p.consumeLiteral("(")
	p.consumeLiteral("inline_data")
	formatted_string1236 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return formatted_string1236
}

func (p *Parser) parse_csv_locator_skip_missing_files() bool {
	p.consumeLiteral("(")
	p.consumeLiteral("skip_missing_files")
	_t2095 := p.parse_boolean_value()
	boolean_value1237 := _t2095
	p.consumeLiteral(")")
	return boolean_value1237
}

func (p *Parser) parse_csv_config() *pb.CSVConfig {
	span_start1240 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("csv_config")
	_t2096 := p.parse_config_dict()
	config_dict1238 := _t2096
	var _t2097 [][]interface{}
	if p.matchLookaheadLiteral("(", 0) {
		_t2098 := p.parse__storage_integration()
		_t2097 = _t2098
	}
	_storage_integration1239 := _t2097
	p.consumeLiteral(")")
	_t2099 := p.construct_csv_config(config_dict1238, _storage_integration1239)
	result1241 := _t2099
	p.recordSpan(int(span_start1240), "CSVConfig")
	return result1241
}

func (p *Parser) parse__storage_integration() [][]interface{} {
	p.consumeLiteral("(")
	p.consumeLiteral("storage_integration")
	_t2100 := p.parse_config_dict()
	config_dict1242 := _t2100
	p.consumeLiteral(")")
	return config_dict1242
}

func (p *Parser) parse_gnf_columns() []*pb.GNFColumn {
	p.consumeLiteral("(")
	p.consumeLiteral("columns")
	xs1243 := []*pb.GNFColumn{}
	cond1244 := p.matchLookaheadLiteral("(", 0)
	for cond1244 {
		_t2101 := p.parse_gnf_column()
		item1245 := _t2101
		xs1243 = append(xs1243, item1245)
		cond1244 = p.matchLookaheadLiteral("(", 0)
	}
	gnf_columns1246 := xs1243
	p.consumeLiteral(")")
	return gnf_columns1246
}

func (p *Parser) parse_gnf_column() *pb.GNFColumn {
	span_start1253 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("column")
	_t2102 := p.parse_gnf_column_path()
	gnf_column_path1247 := _t2102
	var _t2103 *pb.RelationId
	if (p.matchLookaheadLiteral(":", 0) || p.matchLookaheadTerminal("UINT128", 0)) {
		_t2104 := p.parse_relation_id()
		_t2103 = _t2104
	}
	relation_id1248 := _t2103
	p.consumeLiteral("[")
	xs1249 := []*pb.Type{}
	cond1250 := (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	for cond1250 {
		_t2105 := p.parse_type()
		item1251 := _t2105
		xs1249 = append(xs1249, item1251)
		cond1250 = (((((((((((((p.matchLookaheadLiteral("(", 0) || p.matchLookaheadLiteral("BOOLEAN", 0)) || p.matchLookaheadLiteral("DATE", 0)) || p.matchLookaheadLiteral("DATETIME", 0)) || p.matchLookaheadLiteral("FLOAT", 0)) || p.matchLookaheadLiteral("FLOAT32", 0)) || p.matchLookaheadLiteral("INT", 0)) || p.matchLookaheadLiteral("INT128", 0)) || p.matchLookaheadLiteral("INT32", 0)) || p.matchLookaheadLiteral("MISSING", 0)) || p.matchLookaheadLiteral("STRING", 0)) || p.matchLookaheadLiteral("UINT128", 0)) || p.matchLookaheadLiteral("UINT32", 0)) || p.matchLookaheadLiteral("UNKNOWN", 0))
	}
	types1252 := xs1249
	p.consumeLiteral("]")
	p.consumeLiteral(")")
	_t2106 := &pb.GNFColumn{ColumnPath: gnf_column_path1247, TargetId: relation_id1248, Types: types1252}
	result1254 := _t2106
	p.recordSpan(int(span_start1253), "GNFColumn")
	return result1254
}

func (p *Parser) parse_gnf_column_path() []string {
	var _t2107 int64
	if p.matchLookaheadLiteral("[", 0) {
		_t2107 = 1
	} else {
		var _t2108 int64
		if p.matchLookaheadTerminal("STRING", 0) {
			_t2108 = 0
		} else {
			_t2108 = -1
		}
		_t2107 = _t2108
	}
	prediction1255 := _t2107
	var _t2109 []string
	if prediction1255 == 1 {
		p.consumeLiteral("[")
		xs1257 := []string{}
		cond1258 := p.matchLookaheadTerminal("STRING", 0)
		for cond1258 {
			item1259 := p.consumeTerminal("STRING").Value.str
			xs1257 = append(xs1257, item1259)
			cond1258 = p.matchLookaheadTerminal("STRING", 0)
		}
		strings1260 := xs1257
		p.consumeLiteral("]")
		_t2109 = strings1260
	} else {
		var _t2110 []string
		if prediction1255 == 0 {
			string1256 := p.consumeTerminal("STRING").Value.str
			_ = string1256
			_t2110 = []string{string1256}
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in gnf_column_path", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2109 = _t2110
	}
	return _t2109
}

func (p *Parser) parse_target_relations() *pb.TargetRelations {
	span_start1264 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("relations")
	_t2111 := p.parse_relation_keys()
	relation_keys1261 := _t2111
	_t2112 := p.parse_relation_body()
	relation_body1262 := _t2112
	var _t2113 *pb.RelationId
	if p.matchLookaheadLiteral("(", 0) {
		_t2114 := p.parse_load_errors()
		_t2113 = _t2114
	}
	load_errors1263 := _t2113
	p.consumeLiteral(")")
	_t2115 := p.construct_relations(relation_keys1261, relation_body1262, load_errors1263)
	result1265 := _t2115
	p.recordSpan(int(span_start1264), "TargetRelations")
	return result1265
}

func (p *Parser) parse_relation_keys() []interface{} {
	var _t2116 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2117 int64
		if p.matchLookaheadLiteral("keys", 1) {
			var _t2118 int64
			if p.matchLookaheadLiteral("synthetic", 2) {
				_t2118 = 1
			} else {
				var _t2119 int64
				if p.matchLookaheadLiteral(")", 2) {
					_t2119 = 0
				} else {
					var _t2120 int64
					if p.matchLookaheadLiteral("(", 2) {
						_t2120 = 0
					} else {
						_t2120 = -1
					}
					_t2119 = _t2120
				}
				_t2118 = _t2119
			}
			_t2117 = _t2118
		} else {
			_t2117 = -1
		}
		_t2116 = _t2117
	} else {
		_t2116 = -1
	}
	prediction1266 := _t2116
	var _t2121 []interface{}
	if prediction1266 == 1 {
		p.consumeLiteral("(")
		p.consumeLiteral("keys")
		p.consumeLiteral("synthetic")
		p.consumeLiteral(")")
		_t2121 = []interface{}{[]*pb.NamedColumn{}, true}
	} else {
		var _t2122 []interface{}
		if prediction1266 == 0 {
			p.consumeLiteral("(")
			p.consumeLiteral("keys")
			xs1267 := []*pb.NamedColumn{}
			cond1268 := p.matchLookaheadLiteral("(", 0)
			for cond1268 {
				_t2123 := p.parse_named_column()
				item1269 := _t2123
				xs1267 = append(xs1267, item1269)
				cond1268 = p.matchLookaheadLiteral("(", 0)
			}
			named_columns1270 := xs1267
			p.consumeLiteral(")")
			_t2122 = []interface{}{named_columns1270, false}
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in relation_keys", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2121 = _t2122
	}
	return _t2121
}

func (p *Parser) parse_named_column() *pb.NamedColumn {
	span_start1273 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("column")
	string1271 := p.consumeTerminal("STRING").Value.str
	_t2124 := p.parse_type()
	type1272 := _t2124
	p.consumeLiteral(")")
	_t2125 := &pb.NamedColumn{Name: string1271, Type: type1272}
	result1274 := _t2125
	p.recordSpan(int(span_start1273), "NamedColumn")
	return result1274
}

func (p *Parser) parse_relation_body() *pb.TargetRelations {
	span_start1279 := int64(p.spanStart())
	var _t2126 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2127 int64
		if p.matchLookaheadLiteral("relation", 1) {
			_t2127 = 0
		} else {
			var _t2128 int64
			if p.matchLookaheadLiteral("inserts", 1) {
				_t2128 = 1
			} else {
				_t2128 = 0
			}
			_t2127 = _t2128
		}
		_t2126 = _t2127
	} else {
		_t2126 = 0
	}
	prediction1275 := _t2126
	var _t2129 *pb.TargetRelations
	if prediction1275 == 1 {
		_t2130 := p.parse_cdc_inserts()
		cdc_inserts1277 := _t2130
		_t2131 := p.parse_cdc_deletes()
		cdc_deletes1278 := _t2131
		_t2132 := p.construct_cdc_relations(cdc_inserts1277, cdc_deletes1278)
		_t2129 = _t2132
	} else {
		var _t2133 *pb.TargetRelations
		if prediction1275 == 0 {
			_t2134 := p.parse_non_cdc_relations()
			non_cdc_relations1276 := _t2134
			_t2135 := p.construct_non_cdc_relations(non_cdc_relations1276)
			_t2133 = _t2135
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in relation_body", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2129 = _t2133
	}
	result1280 := _t2129
	p.recordSpan(int(span_start1279), "TargetRelations")
	return result1280
}

func (p *Parser) parse_non_cdc_relations() []*pb.TargetRelation {
	xs1281 := []*pb.TargetRelation{}
	cond1282 := (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("relation", 1))
	for cond1282 {
		_t2136 := p.parse_target_relation()
		item1283 := _t2136
		xs1281 = append(xs1281, item1283)
		cond1282 = (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("relation", 1))
	}
	return xs1281
}

func (p *Parser) parse_target_relation() *pb.TargetRelation {
	span_start1289 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("relation")
	_t2137 := p.parse_relation_id()
	relation_id1284 := _t2137
	xs1285 := []*pb.NamedColumn{}
	cond1286 := p.matchLookaheadLiteral("(", 0)
	for cond1286 {
		_t2138 := p.parse_named_column()
		item1287 := _t2138
		xs1285 = append(xs1285, item1287)
		cond1286 = p.matchLookaheadLiteral("(", 0)
	}
	named_columns1288 := xs1285
	p.consumeLiteral(")")
	_t2139 := &pb.TargetRelation{TargetId: relation_id1284, Values: named_columns1288}
	result1290 := _t2139
	p.recordSpan(int(span_start1289), "TargetRelation")
	return result1290
}

func (p *Parser) parse_cdc_inserts() []*pb.TargetRelation {
	p.consumeLiteral("(")
	p.consumeLiteral("inserts")
	xs1291 := []*pb.TargetRelation{}
	cond1292 := p.matchLookaheadLiteral("(", 0)
	for cond1292 {
		_t2140 := p.parse_target_relation()
		item1293 := _t2140
		xs1291 = append(xs1291, item1293)
		cond1292 = p.matchLookaheadLiteral("(", 0)
	}
	target_relations1294 := xs1291
	p.consumeLiteral(")")
	return target_relations1294
}

func (p *Parser) parse_cdc_deletes() []*pb.TargetRelation {
	p.consumeLiteral("(")
	p.consumeLiteral("deletes")
	xs1295 := []*pb.TargetRelation{}
	cond1296 := p.matchLookaheadLiteral("(", 0)
	for cond1296 {
		_t2141 := p.parse_target_relation()
		item1297 := _t2141
		xs1295 = append(xs1295, item1297)
		cond1296 = p.matchLookaheadLiteral("(", 0)
	}
	target_relations1298 := xs1295
	p.consumeLiteral(")")
	return target_relations1298
}

func (p *Parser) parse_load_errors() *pb.RelationId {
	span_start1300 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("load_errors")
	_t2142 := p.parse_relation_id()
	relation_id1299 := _t2142
	p.consumeLiteral(")")
	result1301 := relation_id1299
	p.recordSpan(int(span_start1300), "RelationId")
	return result1301
}

func (p *Parser) parse_csv_asof() string {
	p.consumeLiteral("(")
	p.consumeLiteral("asof")
	string1302 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1302
}

func (p *Parser) parse_iceberg_data() *pb.IcebergData {
	span_start1310 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("iceberg_data")
	_t2143 := p.parse_iceberg_locator()
	iceberg_locator1303 := _t2143
	_t2144 := p.parse_iceberg_catalog_config()
	iceberg_catalog_config1304 := _t2144
	var _t2145 []*pb.GNFColumn
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("columns", 1)) {
		_t2146 := p.parse_gnf_columns()
		_t2145 = _t2146
	}
	gnf_columns1305 := _t2145
	var _t2147 *pb.TargetRelations
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("relations", 1)) {
		_t2148 := p.parse_target_relations()
		_t2147 = _t2148
	}
	target_relations1306 := _t2147
	var _t2149 *string
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("from_snapshot", 1)) {
		_t2150 := p.parse_iceberg_from_snapshot()
		_t2149 = ptr(_t2150)
	}
	iceberg_from_snapshot1307 := _t2149
	var _t2151 *string
	if p.matchLookaheadLiteral("(", 0) {
		_t2152 := p.parse_iceberg_to_snapshot()
		_t2151 = ptr(_t2152)
	}
	iceberg_to_snapshot1308 := _t2151
	_t2153 := p.parse_boolean_value()
	boolean_value1309 := _t2153
	p.consumeLiteral(")")
	_t2154 := p.construct_iceberg_data(iceberg_locator1303, iceberg_catalog_config1304, gnf_columns1305, target_relations1306, iceberg_from_snapshot1307, iceberg_to_snapshot1308, boolean_value1309)
	result1311 := _t2154
	p.recordSpan(int(span_start1310), "IcebergData")
	return result1311
}

func (p *Parser) parse_iceberg_locator() *pb.IcebergLocator {
	span_start1315 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("iceberg_locator")
	_t2155 := p.parse_iceberg_locator_table_name()
	iceberg_locator_table_name1312 := _t2155
	_t2156 := p.parse_iceberg_locator_namespace()
	iceberg_locator_namespace1313 := _t2156
	_t2157 := p.parse_iceberg_locator_warehouse()
	iceberg_locator_warehouse1314 := _t2157
	p.consumeLiteral(")")
	_t2158 := &pb.IcebergLocator{TableName: iceberg_locator_table_name1312, Namespace: iceberg_locator_namespace1313, Warehouse: iceberg_locator_warehouse1314}
	result1316 := _t2158
	p.recordSpan(int(span_start1315), "IcebergLocator")
	return result1316
}

func (p *Parser) parse_iceberg_locator_table_name() string {
	p.consumeLiteral("(")
	p.consumeLiteral("table_name")
	string1317 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1317
}

func (p *Parser) parse_iceberg_locator_namespace() []string {
	p.consumeLiteral("(")
	p.consumeLiteral("namespace")
	xs1318 := []string{}
	cond1319 := p.matchLookaheadTerminal("STRING", 0)
	for cond1319 {
		item1320 := p.consumeTerminal("STRING").Value.str
		xs1318 = append(xs1318, item1320)
		cond1319 = p.matchLookaheadTerminal("STRING", 0)
	}
	strings1321 := xs1318
	p.consumeLiteral(")")
	return strings1321
}

func (p *Parser) parse_iceberg_locator_warehouse() string {
	p.consumeLiteral("(")
	p.consumeLiteral("warehouse")
	string1322 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1322
}

func (p *Parser) parse_iceberg_catalog_config() *pb.IcebergCatalogConfig {
	span_start1327 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("iceberg_catalog_config")
	_t2159 := p.parse_iceberg_catalog_uri()
	iceberg_catalog_uri1323 := _t2159
	var _t2160 *string
	if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("scope", 1)) {
		_t2161 := p.parse_iceberg_catalog_config_scope()
		_t2160 = ptr(_t2161)
	}
	iceberg_catalog_config_scope1324 := _t2160
	_t2162 := p.parse_iceberg_properties()
	iceberg_properties1325 := _t2162
	_t2163 := p.parse_iceberg_auth_properties()
	iceberg_auth_properties1326 := _t2163
	p.consumeLiteral(")")
	_t2164 := p.construct_iceberg_catalog_config(iceberg_catalog_uri1323, iceberg_catalog_config_scope1324, iceberg_properties1325, iceberg_auth_properties1326)
	result1328 := _t2164
	p.recordSpan(int(span_start1327), "IcebergCatalogConfig")
	return result1328
}

func (p *Parser) parse_iceberg_catalog_uri() string {
	p.consumeLiteral("(")
	p.consumeLiteral("catalog_uri")
	string1329 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1329
}

func (p *Parser) parse_iceberg_catalog_config_scope() string {
	p.consumeLiteral("(")
	p.consumeLiteral("scope")
	string1330 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1330
}

func (p *Parser) parse_iceberg_properties() [][]interface{} {
	p.consumeLiteral("(")
	p.consumeLiteral("properties")
	xs1331 := [][]interface{}{}
	cond1332 := p.matchLookaheadLiteral("(", 0)
	for cond1332 {
		_t2165 := p.parse_iceberg_property_entry()
		item1333 := _t2165
		xs1331 = append(xs1331, item1333)
		cond1332 = p.matchLookaheadLiteral("(", 0)
	}
	iceberg_property_entrys1334 := xs1331
	p.consumeLiteral(")")
	return iceberg_property_entrys1334
}

func (p *Parser) parse_iceberg_property_entry() []interface{} {
	p.consumeLiteral("(")
	p.consumeLiteral("prop")
	string1335 := p.consumeTerminal("STRING").Value.str
	string_31336 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return []interface{}{string1335, string_31336}
}

func (p *Parser) parse_iceberg_auth_properties() [][]interface{} {
	p.consumeLiteral("(")
	p.consumeLiteral("auth_properties")
	xs1337 := [][]interface{}{}
	cond1338 := p.matchLookaheadLiteral("(", 0)
	for cond1338 {
		_t2166 := p.parse_iceberg_masked_property_entry()
		item1339 := _t2166
		xs1337 = append(xs1337, item1339)
		cond1338 = p.matchLookaheadLiteral("(", 0)
	}
	iceberg_masked_property_entrys1340 := xs1337
	p.consumeLiteral(")")
	return iceberg_masked_property_entrys1340
}

func (p *Parser) parse_iceberg_masked_property_entry() []interface{} {
	p.consumeLiteral("(")
	p.consumeLiteral("prop")
	string1341 := p.consumeTerminal("STRING").Value.str
	string_31342 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return []interface{}{string1341, string_31342}
}

func (p *Parser) parse_iceberg_from_snapshot() string {
	p.consumeLiteral("(")
	p.consumeLiteral("from_snapshot")
	string1343 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1343
}

func (p *Parser) parse_iceberg_to_snapshot() string {
	p.consumeLiteral("(")
	p.consumeLiteral("to_snapshot")
	string1344 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1344
}

func (p *Parser) parse_undefine() *pb.Undefine {
	span_start1346 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("undefine")
	_t2167 := p.parse_fragment_id()
	fragment_id1345 := _t2167
	p.consumeLiteral(")")
	_t2168 := &pb.Undefine{FragmentId: fragment_id1345}
	result1347 := _t2168
	p.recordSpan(int(span_start1346), "Undefine")
	return result1347
}

func (p *Parser) parse_context() *pb.Context {
	span_start1352 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("context")
	xs1348 := []*pb.RelationId{}
	cond1349 := (p.matchLookaheadLiteral(":", 0) || p.matchLookaheadTerminal("UINT128", 0))
	for cond1349 {
		_t2169 := p.parse_relation_id()
		item1350 := _t2169
		xs1348 = append(xs1348, item1350)
		cond1349 = (p.matchLookaheadLiteral(":", 0) || p.matchLookaheadTerminal("UINT128", 0))
	}
	relation_ids1351 := xs1348
	p.consumeLiteral(")")
	_t2170 := &pb.Context{Relations: relation_ids1351}
	result1353 := _t2170
	p.recordSpan(int(span_start1352), "Context")
	return result1353
}

func (p *Parser) parse_snapshot() *pb.Snapshot {
	span_start1359 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("snapshot")
	_t2171 := p.parse_edb_path()
	edb_path1354 := _t2171
	xs1355 := []*pb.SnapshotMapping{}
	cond1356 := p.matchLookaheadLiteral("[", 0)
	for cond1356 {
		_t2172 := p.parse_snapshot_mapping()
		item1357 := _t2172
		xs1355 = append(xs1355, item1357)
		cond1356 = p.matchLookaheadLiteral("[", 0)
	}
	snapshot_mappings1358 := xs1355
	p.consumeLiteral(")")
	_t2173 := &pb.Snapshot{Prefix: edb_path1354, Mappings: snapshot_mappings1358}
	result1360 := _t2173
	p.recordSpan(int(span_start1359), "Snapshot")
	return result1360
}

func (p *Parser) parse_snapshot_mapping() *pb.SnapshotMapping {
	span_start1363 := int64(p.spanStart())
	_t2174 := p.parse_edb_path()
	edb_path1361 := _t2174
	_t2175 := p.parse_relation_id()
	relation_id1362 := _t2175
	_t2176 := &pb.SnapshotMapping{DestinationPath: edb_path1361, SourceRelation: relation_id1362}
	result1364 := _t2176
	p.recordSpan(int(span_start1363), "SnapshotMapping")
	return result1364
}

func (p *Parser) parse_epoch_reads() []*pb.Read {
	p.consumeLiteral("(")
	p.consumeLiteral("reads")
	xs1365 := []*pb.Read{}
	cond1366 := p.matchLookaheadLiteral("(", 0)
	for cond1366 {
		_t2177 := p.parse_read()
		item1367 := _t2177
		xs1365 = append(xs1365, item1367)
		cond1366 = p.matchLookaheadLiteral("(", 0)
	}
	reads1368 := xs1365
	p.consumeLiteral(")")
	return reads1368
}

func (p *Parser) parse_read() *pb.Read {
	span_start1375 := int64(p.spanStart())
	var _t2178 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2179 int64
		if p.matchLookaheadLiteral("what_if", 1) {
			_t2179 = 2
		} else {
			var _t2180 int64
			if p.matchLookaheadLiteral("output", 1) {
				_t2180 = 1
			} else {
				var _t2181 int64
				if p.matchLookaheadLiteral("export_iceberg", 1) {
					_t2181 = 4
				} else {
					var _t2182 int64
					if p.matchLookaheadLiteral("export", 1) {
						_t2182 = 4
					} else {
						var _t2183 int64
						if p.matchLookaheadLiteral("demand", 1) {
							_t2183 = 0
						} else {
							var _t2184 int64
							if p.matchLookaheadLiteral("abort", 1) {
								_t2184 = 3
							} else {
								_t2184 = -1
							}
							_t2183 = _t2184
						}
						_t2182 = _t2183
					}
					_t2181 = _t2182
				}
				_t2180 = _t2181
			}
			_t2179 = _t2180
		}
		_t2178 = _t2179
	} else {
		_t2178 = -1
	}
	prediction1369 := _t2178
	var _t2185 *pb.Read
	if prediction1369 == 4 {
		_t2186 := p.parse_export()
		export1374 := _t2186
		_t2187 := &pb.Read{}
		_t2187.ReadType = &pb.Read_Export{Export: export1374}
		_t2185 = _t2187
	} else {
		var _t2188 *pb.Read
		if prediction1369 == 3 {
			_t2189 := p.parse_abort()
			abort1373 := _t2189
			_t2190 := &pb.Read{}
			_t2190.ReadType = &pb.Read_Abort{Abort: abort1373}
			_t2188 = _t2190
		} else {
			var _t2191 *pb.Read
			if prediction1369 == 2 {
				_t2192 := p.parse_what_if()
				what_if1372 := _t2192
				_t2193 := &pb.Read{}
				_t2193.ReadType = &pb.Read_WhatIf{WhatIf: what_if1372}
				_t2191 = _t2193
			} else {
				var _t2194 *pb.Read
				if prediction1369 == 1 {
					_t2195 := p.parse_output()
					output1371 := _t2195
					_t2196 := &pb.Read{}
					_t2196.ReadType = &pb.Read_Output{Output: output1371}
					_t2194 = _t2196
				} else {
					var _t2197 *pb.Read
					if prediction1369 == 0 {
						_t2198 := p.parse_demand()
						demand1370 := _t2198
						_t2199 := &pb.Read{}
						_t2199.ReadType = &pb.Read_Demand{Demand: demand1370}
						_t2197 = _t2199
					} else {
						panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in read", p.lookahead(0).Type, p.lookahead(0).Value)})
					}
					_t2194 = _t2197
				}
				_t2191 = _t2194
			}
			_t2188 = _t2191
		}
		_t2185 = _t2188
	}
	result1376 := _t2185
	p.recordSpan(int(span_start1375), "Read")
	return result1376
}

func (p *Parser) parse_demand() *pb.Demand {
	span_start1378 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("demand")
	_t2200 := p.parse_relation_id()
	relation_id1377 := _t2200
	p.consumeLiteral(")")
	_t2201 := &pb.Demand{RelationId: relation_id1377}
	result1379 := _t2201
	p.recordSpan(int(span_start1378), "Demand")
	return result1379
}

func (p *Parser) parse_output() *pb.Output {
	span_start1382 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("output")
	_t2202 := p.parse_name()
	name1380 := _t2202
	_t2203 := p.parse_relation_id()
	relation_id1381 := _t2203
	p.consumeLiteral(")")
	_t2204 := &pb.Output{Name: name1380, RelationId: relation_id1381}
	result1383 := _t2204
	p.recordSpan(int(span_start1382), "Output")
	return result1383
}

func (p *Parser) parse_what_if() *pb.WhatIf {
	span_start1386 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("what_if")
	_t2205 := p.parse_name()
	name1384 := _t2205
	_t2206 := p.parse_epoch()
	epoch1385 := _t2206
	p.consumeLiteral(")")
	_t2207 := &pb.WhatIf{Branch: name1384, Epoch: epoch1385}
	result1387 := _t2207
	p.recordSpan(int(span_start1386), "WhatIf")
	return result1387
}

func (p *Parser) parse_abort() *pb.Abort {
	span_start1390 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("abort")
	var _t2208 *string
	if (p.matchLookaheadLiteral(":", 0) && p.matchLookaheadTerminal("SYMBOL", 1)) {
		_t2209 := p.parse_name()
		_t2208 = ptr(_t2209)
	}
	name1388 := _t2208
	_t2210 := p.parse_relation_id()
	relation_id1389 := _t2210
	p.consumeLiteral(")")
	_t2211 := &pb.Abort{Name: deref(name1388, "abort"), RelationId: relation_id1389}
	result1391 := _t2211
	p.recordSpan(int(span_start1390), "Abort")
	return result1391
}

func (p *Parser) parse_export() *pb.Export {
	span_start1395 := int64(p.spanStart())
	var _t2212 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2213 int64
		if p.matchLookaheadLiteral("export_iceberg", 1) {
			_t2213 = 1
		} else {
			var _t2214 int64
			if p.matchLookaheadLiteral("export", 1) {
				_t2214 = 0
			} else {
				_t2214 = -1
			}
			_t2213 = _t2214
		}
		_t2212 = _t2213
	} else {
		_t2212 = -1
	}
	prediction1392 := _t2212
	var _t2215 *pb.Export
	if prediction1392 == 1 {
		p.consumeLiteral("(")
		p.consumeLiteral("export_iceberg")
		_t2216 := p.parse_export_iceberg_config()
		export_iceberg_config1394 := _t2216
		p.consumeLiteral(")")
		_t2217 := &pb.Export{}
		_t2217.ExportConfig = &pb.Export_IcebergConfig{IcebergConfig: export_iceberg_config1394}
		_t2215 = _t2217
	} else {
		var _t2218 *pb.Export
		if prediction1392 == 0 {
			p.consumeLiteral("(")
			p.consumeLiteral("export")
			_t2219 := p.parse_export_csv_config()
			export_csv_config1393 := _t2219
			p.consumeLiteral(")")
			_t2220 := &pb.Export{}
			_t2220.ExportConfig = &pb.Export_CsvConfig{CsvConfig: export_csv_config1393}
			_t2218 = _t2220
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in export", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2215 = _t2218
	}
	result1396 := _t2215
	p.recordSpan(int(span_start1395), "Export")
	return result1396
}

func (p *Parser) parse_export_csv_config() *pb.ExportCSVConfig {
	span_start1405 := int64(p.spanStart())
	var _t2221 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2222 int64
		if p.matchLookaheadLiteral("export_csv_config_v2", 1) {
			_t2222 = 0
		} else {
			var _t2223 int64
			if p.matchLookaheadLiteral("export_csv_config", 1) {
				_t2223 = 1
			} else {
				_t2223 = -1
			}
			_t2222 = _t2223
		}
		_t2221 = _t2222
	} else {
		_t2221 = -1
	}
	prediction1397 := _t2221
	var _t2224 *pb.ExportCSVConfig
	if prediction1397 == 1 {
		p.consumeLiteral("(")
		p.consumeLiteral("export_csv_config")
		_t2225 := p.parse_export_csv_path()
		export_csv_path1402 := _t2225
		_t2226 := p.parse_export_csv_columns_list()
		export_csv_columns_list1403 := _t2226
		_t2227 := p.parse_config_dict()
		config_dict1404 := _t2227
		p.consumeLiteral(")")
		_t2228 := p.construct_export_csv_config(export_csv_path1402, export_csv_columns_list1403, config_dict1404)
		_t2224 = _t2228
	} else {
		var _t2229 *pb.ExportCSVConfig
		if prediction1397 == 0 {
			p.consumeLiteral("(")
			p.consumeLiteral("export_csv_config_v2")
			_t2230 := p.parse_export_csv_output_location()
			export_csv_output_location1398 := _t2230
			var _t2231 *bool
			if (p.matchLookaheadLiteral("(", 0) && p.matchLookaheadLiteral("exact_path", 1)) {
				_t2232 := p.parse_export_csv_exact_path()
				_t2231 = ptr(_t2232)
			}
			export_csv_exact_path1399 := _t2231
			_t2233 := p.parse_export_csv_source()
			export_csv_source1400 := _t2233
			_t2234 := p.parse_csv_config()
			csv_config1401 := _t2234
			p.consumeLiteral(")")
			_t2235 := p.construct_export_csv_config_with_location(export_csv_output_location1398, deref(export_csv_exact_path1399, false), export_csv_source1400, csv_config1401)
			_t2229 = _t2235
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in export_csv_config", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2224 = _t2229
	}
	result1406 := _t2224
	p.recordSpan(int(span_start1405), "ExportCSVConfig")
	return result1406
}

func (p *Parser) parse_export_csv_output_location() []interface{} {
	var _t2236 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2237 int64
		if p.matchLookaheadLiteral("transaction_output_name", 1) {
			_t2237 = 1
		} else {
			var _t2238 int64
			if p.matchLookaheadLiteral("path", 1) {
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
	var _t2239 []interface{}
	if prediction1407 == 1 {
		p.consumeLiteral("(")
		p.consumeLiteral("transaction_output_name")
		_t2240 := p.parse_name()
		name1409 := _t2240
		p.consumeLiteral(")")
		_t2239 = []interface{}{"", name1409}
	} else {
		var _t2241 []interface{}
		if prediction1407 == 0 {
			p.consumeLiteral("(")
			p.consumeLiteral("path")
			string1408 := p.consumeTerminal("STRING").Value.str
			p.consumeLiteral(")")
			_t2241 = []interface{}{string1408, ""}
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in export_csv_output_location", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2239 = _t2241
	}
	return _t2239
}

func (p *Parser) parse_export_csv_exact_path() bool {
	p.consumeLiteral("(")
	p.consumeLiteral("exact_path")
	_t2242 := p.parse_boolean_value()
	boolean_value1410 := _t2242
	p.consumeLiteral(")")
	return boolean_value1410
}

func (p *Parser) parse_export_csv_source() *pb.ExportCSVSource {
	span_start1417 := int64(p.spanStart())
	var _t2243 int64
	if p.matchLookaheadLiteral("(", 0) {
		var _t2244 int64
		if p.matchLookaheadLiteral("table_def", 1) {
			_t2244 = 1
		} else {
			var _t2245 int64
			if p.matchLookaheadLiteral("gnf_columns", 1) {
				_t2245 = 0
			} else {
				_t2245 = -1
			}
			_t2244 = _t2245
		}
		_t2243 = _t2244
	} else {
		_t2243 = -1
	}
	prediction1411 := _t2243
	var _t2246 *pb.ExportCSVSource
	if prediction1411 == 1 {
		p.consumeLiteral("(")
		p.consumeLiteral("table_def")
		_t2247 := p.parse_relation_id()
		relation_id1416 := _t2247
		p.consumeLiteral(")")
		_t2248 := &pb.ExportCSVSource{}
		_t2248.CsvSource = &pb.ExportCSVSource_TableDef{TableDef: relation_id1416}
		_t2246 = _t2248
	} else {
		var _t2249 *pb.ExportCSVSource
		if prediction1411 == 0 {
			p.consumeLiteral("(")
			p.consumeLiteral("gnf_columns")
			xs1412 := []*pb.ExportCSVColumn{}
			cond1413 := p.matchLookaheadLiteral("(", 0)
			for cond1413 {
				_t2250 := p.parse_export_csv_column()
				item1414 := _t2250
				xs1412 = append(xs1412, item1414)
				cond1413 = p.matchLookaheadLiteral("(", 0)
			}
			export_csv_columns1415 := xs1412
			p.consumeLiteral(")")
			_t2251 := &pb.ExportCSVColumns{Columns: export_csv_columns1415}
			_t2252 := &pb.ExportCSVSource{}
			_t2252.CsvSource = &pb.ExportCSVSource_GnfColumns{GnfColumns: _t2251}
			_t2249 = _t2252
		} else {
			panic(ParseError{msg: fmt.Sprintf("%s: %s=`%v`", "Unexpected token in export_csv_source", p.lookahead(0).Type, p.lookahead(0).Value)})
		}
		_t2246 = _t2249
	}
	result1418 := _t2246
	p.recordSpan(int(span_start1417), "ExportCSVSource")
	return result1418
}

func (p *Parser) parse_export_csv_column() *pb.ExportCSVColumn {
	span_start1421 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("column")
	string1419 := p.consumeTerminal("STRING").Value.str
	_t2253 := p.parse_relation_id()
	relation_id1420 := _t2253
	p.consumeLiteral(")")
	_t2254 := &pb.ExportCSVColumn{ColumnName: string1419, ColumnData: relation_id1420}
	result1422 := _t2254
	p.recordSpan(int(span_start1421), "ExportCSVColumn")
	return result1422
}

func (p *Parser) parse_export_csv_path() string {
	p.consumeLiteral("(")
	p.consumeLiteral("path")
	string1423 := p.consumeTerminal("STRING").Value.str
	p.consumeLiteral(")")
	return string1423
}

func (p *Parser) parse_export_csv_columns_list() []*pb.ExportCSVColumn {
	p.consumeLiteral("(")
	p.consumeLiteral("columns")
	xs1424 := []*pb.ExportCSVColumn{}
	cond1425 := p.matchLookaheadLiteral("(", 0)
	for cond1425 {
		_t2255 := p.parse_export_csv_column()
		item1426 := _t2255
		xs1424 = append(xs1424, item1426)
		cond1425 = p.matchLookaheadLiteral("(", 0)
	}
	export_csv_columns1427 := xs1424
	p.consumeLiteral(")")
	return export_csv_columns1427
}

func (p *Parser) parse_export_iceberg_config() *pb.ExportIcebergConfig {
	span_start1433 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("export_iceberg_config")
	_t2256 := p.parse_iceberg_locator()
	iceberg_locator1428 := _t2256
	_t2257 := p.parse_iceberg_catalog_config()
	iceberg_catalog_config1429 := _t2257
	_t2258 := p.parse_export_iceberg_table_def()
	export_iceberg_table_def1430 := _t2258
	_t2259 := p.parse_iceberg_table_properties()
	iceberg_table_properties1431 := _t2259
	var _t2260 [][]interface{}
	if p.matchLookaheadLiteral("{", 0) {
		_t2261 := p.parse_config_dict()
		_t2260 = _t2261
	}
	config_dict1432 := _t2260
	p.consumeLiteral(")")
	_t2262 := p.construct_export_iceberg_config_full(iceberg_locator1428, iceberg_catalog_config1429, export_iceberg_table_def1430, iceberg_table_properties1431, config_dict1432)
	result1434 := _t2262
	p.recordSpan(int(span_start1433), "ExportIcebergConfig")
	return result1434
}

func (p *Parser) parse_export_iceberg_table_def() *pb.RelationId {
	span_start1436 := int64(p.spanStart())
	p.consumeLiteral("(")
	p.consumeLiteral("table_def")
	_t2263 := p.parse_relation_id()
	relation_id1435 := _t2263
	p.consumeLiteral(")")
	result1437 := relation_id1435
	p.recordSpan(int(span_start1436), "RelationId")
	return result1437
}

func (p *Parser) parse_iceberg_table_properties() [][]interface{} {
	p.consumeLiteral("(")
	p.consumeLiteral("table_properties")
	xs1438 := [][]interface{}{}
	cond1439 := p.matchLookaheadLiteral("(", 0)
	for cond1439 {
		_t2264 := p.parse_iceberg_property_entry()
		item1440 := _t2264
		xs1438 = append(xs1438, item1440)
		cond1439 = p.matchLookaheadLiteral("(", 0)
	}
	iceberg_property_entrys1441 := xs1438
	p.consumeLiteral(")")
	return iceberg_property_entrys1441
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
