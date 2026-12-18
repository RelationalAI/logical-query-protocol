"""
    Parser

Auto-generated LL(k) recursive-descent parser module.

Generated from protobuf specifications.
Do not modify this file! If you need to modify the parser, edit the generator code
in `meta/` or edit the protobuf specification in `proto/v1`.

Command: python -m meta.cli ../proto/relationalai/lqp/v1/fragments.proto ../proto/relationalai/lqp/v1/logic.proto ../proto/relationalai/lqp/v1/transactions.proto --grammar src/meta/grammar.y --parser julia
"""
module Parser

using SHA
using ProtoBuf: OneOf

# Import protobuf modules and helpers from parent
using ..relationalai: relationalai
using ..relationalai.lqp.v1
using ..LogicalQueryProtocol: _has_proto_field, _get_oneof_field
const Proto = relationalai.lqp.v1


struct ParseError <: Exception
    msg::String
end

Base.showerror(io::IO, e::ParseError) = print(io, "ParseError: ", e.msg)


struct Location
    line::Int
    column::Int
    offset::Int
end

struct Span
    start::Location
    stop::Location
    type_name::String
end

struct Token
    type::String
    value::Any
    start_pos::Int
    end_pos::Int
end

Base.show(io::IO, t::Token) = print(io, "Token(", t.type, ", ", repr(t.value), ", ", t.start_pos, ")")
Base.getproperty(t::Token, s::Symbol) = s === :pos ? getfield(t, :start_pos) : getfield(t, s)


mutable struct Lexer
    input::String
    pos::Int
    tokens::Vector{Token}

    function Lexer(input::String)
        lexer = new(input, 1, Token[])
        tokenize!(lexer)
        return lexer
    end
end


# Scanner functions for each token type
scan_symbol(s::String) = s
function scan_string(s::String)
    # Strip quotes using Unicode-safe chop (handles multi-byte characters)
    content = chop(s, head=1, tail=1)
    # Process \\ first so that \\n doesn't become a newline.
    result = replace(content, "\\\\" => "\x00")
    result = replace(result, "\\n" => "\n")
    result = replace(result, "\\t" => "\t")
    result = replace(result, "\\r" => "\r")
    result = replace(result, "\\\"" => "\"")
    result = replace(result, "\x00" => "\\")
    return result
end

scan_int(n::String) = Base.parse(Int64, n)

scan_int32(n::String) = Base.parse(Int32, n[1:end-3])  # Remove "i32" suffix

scan_uint32(n::String) = Base.parse(UInt32, n[1:end-3])  # Remove "u32" suffix

function scan_float32(f::String)
    if f == "inf32"
        return Float32(Inf)
    elseif f == "nan32"
        return Float32(NaN)
    end
    return Base.parse(Float32, f[1:end-3])  # Remove "f32" suffix
end

function scan_float(f::String)
    if f == "inf"
        return Inf
    elseif f == "nan"
        return NaN
    end
    return Base.parse(Float64, f)
end

function scan_uint128(u::String)
    # Remove the '0x' prefix
    hex_str = u[3:end]
    uint128_val = Base.parse(UInt128, hex_str, base=16)
    low = UInt64(uint128_val & 0xFFFFFFFFFFFFFFFF)
    high = UInt64((uint128_val >> 64) & 0xFFFFFFFFFFFFFFFF)
    return Proto.UInt128Value(low, high)
end

function scan_int128(u::String)
    # Remove the 'i128' suffix
    u = u[1:end-4]
    int128_val = Base.parse(Int128, u)
    low = UInt64(int128_val & 0xFFFFFFFFFFFFFFFF)
    high = UInt64((int128_val >> 64) & 0xFFFFFFFFFFFFFFFF)
    return Proto.Int128Value(low, high)
end

function scan_decimal(d::String)
    # Decimal is a string like '123.456d12' where the last part after `d` is the
    # precision, and the scale is the number of digits between the decimal point and `d`
    parts = split(d, 'd')
    if length(parts) != 2
        throw(ArgumentError("Invalid decimal format: $d"))
    end
    scale = length(split(parts[1], '.')[2])
    precision = Base.parse(Int32, parts[2])
    # Parse the integer value
    int_str = replace(parts[1], "." => "")
    int128_val = Base.parse(Int128, int_str)
    low = UInt64(int128_val & 0xFFFFFFFFFFFFFFFF)
    high = UInt64((int128_val >> 64) & 0xFFFFFFFFFFFFFFFF)
    value = Proto.Int128Value(low, high)
    return Proto.DecimalValue(precision, scale, value)
end

# The lexer matches each regex at the current position only. It compiles every regex
# anchored, so that a match does not search the rest of the input for the next occurrence,
# and without PCRE's start optimizations, which search the rest of the input for a code unit
# that a match requires, such as the closing quote of a string. Either search makes
# tokenizing quadratic in the size of the input. Anchoring at compile time, rather than by
# passing `Base.PCRE.ANCHORED` to `match`, keeps PCRE's JIT.
function _lexer_regex(regex::Regex)
    options = regex.compile_options | Base.PCRE.ANCHORED | Base.PCRE.NO_START_OPTIMIZE
    return Regex(regex.pattern, options, regex.match_options)
end

const _WHITESPACE_RE = _lexer_regex(r"\s+")
const _COMMENT_RE = _lexer_regex(r";;.*")
const _TOKEN_SPECS = [(token_type, _lexer_regex(regex), action) for (token_type, regex, action) in [
    ("LITERAL", r"::", identity),
    ("LITERAL", r"<=", identity),
    ("LITERAL", r">=", identity),
    ("LITERAL", r"\#", identity),
    ("LITERAL", r"\(", identity),
    ("LITERAL", r"\)", identity),
    ("LITERAL", r"\*", identity),
    ("LITERAL", r"\+", identity),
    ("LITERAL", r"\-", identity),
    ("LITERAL", r"/", identity),
    ("LITERAL", r":", identity),
    ("LITERAL", r"<", identity),
    ("LITERAL", r"=", identity),
    ("LITERAL", r">", identity),
    ("LITERAL", r"\[", identity),
    ("LITERAL", r"\]", identity),
    ("LITERAL", r"\{", identity),
    ("LITERAL", r"\|", identity),
    ("LITERAL", r"\}", identity),
    ("DECIMAL", r"[-]?\d+\.\d+d\d+", scan_decimal),
    ("FLOAT32", r"([-]?\d+\.\d+f32|inf32|nan32)", scan_float32),
    ("FLOAT", r"([-]?\d+\.\d+|inf|nan)", scan_float),
    ("INT32", r"[-]?\d+i32", scan_int32),
    ("INT", r"[-]?\d+", scan_int),
    ("UINT32", r"\d+u32", scan_uint32),
    ("INT128", r"[-]?\d+i128", scan_int128),
    ("STRING", r"\"(?:[^\"\\]|\\.)*\"", scan_string),
    ("SYMBOL", r"[a-zA-Z_][a-zA-Z0-9_.#/-]*", scan_symbol),
    ("UINT128", r"0x[0-9a-fA-F]+", scan_uint128),
]]

function tokenize!(lexer::Lexer)
    # Use ncodeunits for byte-based position tracking (UTF-8 safe)
    while lexer.pos <= ncodeunits(lexer.input)
        # Skip whitespace
        m = match(_WHITESPACE_RE, lexer.input, lexer.pos)
        if m !== nothing && m.offset == lexer.pos
            lexer.pos = m.offset + ncodeunits(m.match)
            continue
        end

        # Skip comments
        m = match(_COMMENT_RE, lexer.input, lexer.pos)
        if m !== nothing && m.offset == lexer.pos
            lexer.pos = m.offset + ncodeunits(m.match)
            continue
        end

        # Collect all matching tokens
        candidates = Tuple{String,String,Function,Int}[]

        for (token_type, regex, action) in _TOKEN_SPECS
            m = match(regex, lexer.input, lexer.pos)
            if m !== nothing && m.offset == lexer.pos
                value = m.match
                push!(candidates, (token_type, value, action, m.offset + ncodeunits(value)))
            end
        end

        if isempty(candidates)
            throw(ParseError("Unexpected character at position $(lexer.pos): $(repr(lexer.input[lexer.pos]))"))
        end

        # Pick the longest match
        token_type, value, action, end_pos = candidates[argmax([c[4] for c in candidates])]
        push!(lexer.tokens, Token(token_type, action(value), lexer.pos, end_pos))
        lexer.pos = end_pos
    end

    push!(lexer.tokens, Token("\$", "", lexer.pos, lexer.pos))
    return nothing
end


function _compute_line_starts(text::String)::Vector{Int}
    starts = [1]
    for i in eachindex(text)
        if text[i] == '\n'
            push!(starts, nextind(text, i))
        end
    end
    return starts
end

mutable struct ParserState
    tokens::Vector{Token}
    pos::Int
    id_to_debuginfo::Dict{Vector{UInt8},Vector{Pair{Tuple{UInt64,UInt64},String}}}
    _current_fragment_id::Union{Nothing,Vector{UInt8}}
    _relation_id_to_name::Dict{Tuple{UInt64,UInt64},String}
    provenance::Dict{Any,Span}
    _line_starts::Vector{Int}

    function ParserState(tokens::Vector{Token}, input_str::String)
        return new(tokens, 1, Dict(), nothing, Dict(), Dict{Any,Span}(), _compute_line_starts(input_str))
    end
end


function _make_location(parser::ParserState, offset::Int)::Location
    line_idx = searchsortedlast(parser._line_starts, offset)
    col = offset - parser._line_starts[line_idx]
    return Location(line_idx, col + 1, offset)
end

function span_start(parser::ParserState)::Int
    return lookahead(parser, 0).start_pos
end

function record_span!(parser::ParserState, start_offset::Int, type_name::String="")
    # First-wins: innermost parse function records first; outer wrappers
    # that share the same offset do not overwrite.
    haskey(parser.provenance, start_offset) && return nothing
    if parser.pos > 1
        end_offset = parser.tokens[parser.pos - 1].end_pos
    else
        end_offset = start_offset
    end
    s = Span(_make_location(parser, start_offset), _make_location(parser, end_offset), type_name)
    parser.provenance[start_offset] = s
    return nothing
end

function lookahead(parser::ParserState, k::Int=0)::Token
    idx = parser.pos + k
    return idx <= length(parser.tokens) ? parser.tokens[idx] : Token("\$", "", -1, -1)
end


function consume_literal!(parser::ParserState, expected::String)
    if !match_lookahead_literal(parser, expected, 0)
        token = lookahead(parser, 0)
        throw(ParseError("Expected literal $(repr(expected)) but got $(token.type)=`$(repr(token.value))` at position $(token.pos)"))
    end
    parser.pos += 1
    return nothing
end


function consume_terminal!(parser::ParserState, expected::String)
    if !match_lookahead_terminal(parser, expected, 0)
        token = lookahead(parser, 0)
        throw(ParseError("Expected terminal $expected but got $(token.type)=`$(repr(token.value))` at position $(token.pos)"))
    end
    token = lookahead(parser, 0)
    parser.pos += 1
    return token.value
end


function match_lookahead_literal(parser::ParserState, literal::String, k::Int)::Bool
    token = lookahead(parser, k)
    # Support soft keywords: alphanumeric literals are lexed as SYMBOL tokens
    if token.type == "LITERAL" && token.value == literal
        return true
    end
    if token.type == "SYMBOL" && token.value == literal
        return true
    end
    return false
end


function match_lookahead_terminal(parser::ParserState, terminal::String, k::Int)::Bool
    token = lookahead(parser, k)
    return token.type == terminal
end


function start_fragment!(parser::ParserState, fragment_id::Proto.FragmentId)
    parser._current_fragment_id = fragment_id.id
    return fragment_id
end


function relation_id_from_string(parser::ParserState, name::String)
    # Create RelationId from string and track mapping for debug info
    hash_bytes = sha256(name)
    # Use big-endian and the lower 128 bits of the hash, consistent with pyrel.
    id_high = ntoh(reinterpret(UInt64, hash_bytes[17:24])[1])
    id_low = ntoh(reinterpret(UInt64, hash_bytes[25:32])[1])
    relation_id = Proto.RelationId(id_low, id_high)

    # Store the mapping for the current fragment if we're inside one
    if parser._current_fragment_id !== nothing
        if !haskey(parser.id_to_debuginfo, parser._current_fragment_id)
            parser.id_to_debuginfo[parser._current_fragment_id] = Pair{Tuple{UInt64,UInt64},String}[]
        end
        entries = parser.id_to_debuginfo[parser._current_fragment_id]
        key = (relation_id.id_low, relation_id.id_high)
        if !any(p -> p.first == key, entries)
            push!(entries, key => name)
        end
    end

    return relation_id
end

function construct_fragment(
    parser::ParserState,
    fragment_id::Proto.FragmentId,
    declarations::Vector{Proto.Declaration}
)
    # Get the debug info for this fragment
    debug_info_entries = get(parser.id_to_debuginfo, fragment_id.id, Pair{Tuple{UInt64,UInt64},String}[])

    # Convert to DebugInfo protobuf (preserving insertion order)
    ids = Proto.RelationId[]
    orig_names = String[]
    for (key, name) in debug_info_entries
        push!(ids, Proto.RelationId(key[1], key[2]))
        push!(orig_names, name)
    end

    # Create DebugInfo
    debug_info = Proto.DebugInfo(ids, orig_names)

    # Clear _current_fragment_id before the return
    parser._current_fragment_id = nothing

    # Create and return Fragment
    return Proto.Fragment(fragment_id, declarations, debug_info)
end

# --- Helper functions ---

function _extract_value_int32(parser::ParserState, value::Union{Nothing, Proto.Value}, default::Int64)::Int32
    if isnothing(value)
        return Int32(default)
    else
        _t2245 = nothing
    end
    if _has_proto_field(value, Symbol("int32_value"))
        return _get_oneof_field(value, :int32_value)
    else
        _t2246 = nothing
    end
    throw(ParseError("expected an int32 value (e.g. `1i32`) for this config field"))
end

function _extract_value_int64(parser::ParserState, value::Union{Nothing, Proto.Value}, default::Int64)::Int64
    if (!isnothing(value) && _has_proto_field(value, Symbol("int_value")))
        return _get_oneof_field(value, :int_value)
    else
        _t2247 = nothing
    end
    return default
end

function _extract_value_string(parser::ParserState, value::Union{Nothing, Proto.Value}, default::String)::String
    if (!isnothing(value) && _has_proto_field(value, Symbol("string_value")))
        return _get_oneof_field(value, :string_value)
    else
        _t2248 = nothing
    end
    return default
end

function _extract_value_boolean(parser::ParserState, value::Union{Nothing, Proto.Value}, default::Bool)::Bool
    if (!isnothing(value) && _has_proto_field(value, Symbol("boolean_value")))
        return _get_oneof_field(value, :boolean_value)
    else
        _t2249 = nothing
    end
    return default
end

function _extract_value_string_list(parser::ParserState, value::Union{Nothing, Proto.Value}, default::Vector{String})::Vector{String}
    if (!isnothing(value) && _has_proto_field(value, Symbol("string_value")))
        return String[_get_oneof_field(value, :string_value)]
    else
        _t2250 = nothing
    end
    return default
end

function _try_extract_value_int64(parser::ParserState, value::Union{Nothing, Proto.Value})::Union{Nothing, Int64}
    if (!isnothing(value) && _has_proto_field(value, Symbol("int_value")))
        return _get_oneof_field(value, :int_value)
    else
        _t2251 = nothing
    end
    return nothing
end

function _try_extract_value_float64(parser::ParserState, value::Union{Nothing, Proto.Value})::Union{Nothing, Float64}
    if (!isnothing(value) && _has_proto_field(value, Symbol("float_value")))
        return _get_oneof_field(value, :float_value)
    else
        _t2252 = nothing
    end
    return nothing
end

function _try_extract_value_bytes(parser::ParserState, value::Union{Nothing, Proto.Value})::Union{Nothing, Vector{UInt8}}
    if (!isnothing(value) && _has_proto_field(value, Symbol("string_value")))
        return Vector{UInt8}(_get_oneof_field(value, :string_value))
    else
        _t2253 = nothing
    end
    return nothing
end

function _try_extract_value_uint128(parser::ParserState, value::Union{Nothing, Proto.Value})::Union{Nothing, Proto.UInt128Value}
    if (!isnothing(value) && _has_proto_field(value, Symbol("uint128_value")))
        return _get_oneof_field(value, :uint128_value)
    else
        _t2254 = nothing
    end
    return nothing
end

function construct_non_cdc_relations(parser::ParserState, targets::Vector{Proto.TargetRelation})::Proto.TargetRelations
    _t2255 = Proto.PlainTargets(targets=targets)
    _t2256 = Proto.TargetRelations(body=OneOf(:plain, _t2255), keys=Proto.NamedColumn[])
    return _t2256
end

function construct_cdc_relations(parser::ParserState, inserts::Vector{Proto.TargetRelation}, deletes::Vector{Proto.TargetRelation})::Proto.TargetRelations
    _t2257 = Proto.CDCTargets(inserts=inserts, deletes=deletes)
    _t2258 = Proto.TargetRelations(body=OneOf(:cdc, _t2257), keys=Proto.NamedColumn[])
    return _t2258
end

function construct_relations(parser::ParserState, keys::Tuple{Vector{Proto.NamedColumn}, Bool}, body::Proto.TargetRelations, load_errors_opt::Union{Nothing, Proto.RelationId})::Proto.TargetRelations
    if _has_proto_field(body, Symbol("plain"))
        _t2260 = Proto.TargetRelations(body=OneOf(:plain, _get_oneof_field(body, :plain)), keys=keys[1], synthetic_key=keys[2], load_errors=load_errors_opt)
        return _t2260
    else
        _t2259 = nothing
    end
    _t2261 = Proto.TargetRelations(body=OneOf(:cdc, _get_oneof_field(body, :cdc)), keys=keys[1], synthetic_key=keys[2], load_errors=load_errors_opt)
    return _t2261
end

function construct_csv_data(parser::ParserState, locator::Proto.CSVLocator, config::Proto.CSVConfig, columns_opt::Union{Nothing, Vector{Proto.GNFColumn}}, relations_opt::Union{Nothing, Proto.TargetRelations}, asof::String)::Proto.CSVData
    if (!isnothing(columns_opt) && !isnothing(relations_opt))
        throw(ParseError("csv_data takes either `(columns ...)` or `(relations ...)`, not both"))
    else
        _t2262 = nothing
    end
    _t2263 = Proto.CSVData(locator=locator, config=config, columns=(!isnothing(columns_opt) ? columns_opt : Proto.GNFColumn[]), asof=asof, relations=relations_opt)
    return _t2263
end

function construct_csv_config(parser::ParserState, config_dict::Vector{Tuple{String, Proto.Value}}, storage_integration_opt::Union{Nothing, Vector{Tuple{String, Proto.Value}}})::Proto.CSVConfig
    config = Dict(config_dict)
    _t2264 = _extract_value_int32(parser, get(config, "csv_header_row", nothing), 1)
    header_row = _t2264
    _t2265 = _extract_value_int64(parser, get(config, "csv_skip", nothing), 0)
    skip = _t2265
    _t2266 = _extract_value_string(parser, get(config, "csv_new_line", nothing), "")
    new_line = _t2266
    _t2267 = _extract_value_string(parser, get(config, "csv_delimiter", nothing), ",")
    delimiter = _t2267
    _t2268 = _extract_value_string(parser, get(config, "csv_quotechar", nothing), "\"")
    quotechar = _t2268
    _t2269 = _extract_value_string(parser, get(config, "csv_escapechar", nothing), "\"")
    escapechar = _t2269
    _t2270 = _extract_value_string(parser, get(config, "csv_comment", nothing), "")
    comment = _t2270
    _t2271 = _extract_value_string_list(parser, get(config, "csv_missing_strings", nothing), String[])
    missing_strings = _t2271
    _t2272 = _extract_value_string(parser, get(config, "csv_decimal_separator", nothing), ".")
    decimal_separator = _t2272
    _t2273 = _extract_value_string(parser, get(config, "csv_encoding", nothing), "utf-8")
    encoding = _t2273
    _t2274 = _extract_value_string(parser, get(config, "csv_compression", nothing), "")
    compression = _t2274
    _t2275 = _extract_value_int64(parser, get(config, "csv_partition_size_mb", nothing), 0)
    partition_size_mb = _t2275
    _t2276 = construct_csv_storage_integration(parser, storage_integration_opt)
    storage_integration = _t2276
    _t2277 = Proto.CSVConfig(header_row=header_row, skip=skip, new_line=new_line, delimiter=delimiter, quotechar=quotechar, escapechar=escapechar, comment=comment, missing_strings=missing_strings, decimal_separator=decimal_separator, encoding=encoding, compression=compression, partition_size_mb=partition_size_mb, storage_integration=storage_integration)
    return _t2277
end

function construct_csv_storage_integration(parser::ParserState, storage_integration_opt::Union{Nothing, Vector{Tuple{String, Proto.Value}}})::Union{Nothing, Proto.StorageIntegration}
    if isnothing(storage_integration_opt)
        return nothing
    else
        _t2278 = nothing
    end
    config = Dict(storage_integration_opt)
    _t2279 = _extract_value_string(parser, get(config, "provider", nothing), "")
    _t2280 = _extract_value_string(parser, get(config, "azure_sas_token", nothing), "")
    _t2281 = _extract_value_string(parser, get(config, "s3_region", nothing), "")
    _t2282 = _extract_value_string(parser, get(config, "s3_access_key_id", nothing), "")
    _t2283 = _extract_value_string(parser, get(config, "s3_secret_access_key", nothing), "")
    _t2284 = Proto.StorageIntegration(provider=_t2279, azure_sas_token=_t2280, s3_region=_t2281, s3_access_key_id=_t2282, s3_secret_access_key=_t2283)
    return _t2284
end

function construct_betree_info(parser::ParserState, key_types::Vector{Proto.var"#Type"}, value_types::Vector{Proto.var"#Type"}, config_dict::Vector{Tuple{String, Proto.Value}})::Proto.BeTreeInfo
    config = Dict(config_dict)
    _t2285 = _try_extract_value_float64(parser, get(config, "betree_config_epsilon", nothing))
    epsilon = _t2285
    _t2286 = _try_extract_value_int64(parser, get(config, "betree_config_max_pivots", nothing))
    max_pivots = _t2286
    _t2287 = _try_extract_value_int64(parser, get(config, "betree_config_max_deltas", nothing))
    max_deltas = _t2287
    _t2288 = _try_extract_value_int64(parser, get(config, "betree_config_max_leaf", nothing))
    max_leaf = _t2288
    _t2289 = Proto.BeTreeConfig(epsilon=epsilon, max_pivots=max_pivots, max_deltas=max_deltas, max_leaf=max_leaf)
    storage_config = _t2289
    _t2290 = _try_extract_value_uint128(parser, get(config, "betree_locator_root_pageid", nothing))
    root_pageid = _t2290
    _t2291 = _try_extract_value_bytes(parser, get(config, "betree_locator_inline_data", nothing))
    inline_data = _t2291
    _t2292 = _try_extract_value_int64(parser, get(config, "betree_locator_element_count", nothing))
    element_count = _t2292
    _t2293 = _try_extract_value_int64(parser, get(config, "betree_locator_tree_height", nothing))
    tree_height = _t2293
    _t2294 = Proto.BeTreeLocator(location=(!isnothing(root_pageid) ? OneOf(:root_pageid, root_pageid) : (!isnothing(inline_data) ? OneOf(:inline_data, inline_data) : nothing)), element_count=element_count, tree_height=tree_height)
    relation_locator = _t2294
    _t2295 = Proto.BeTreeInfo(key_types=key_types, value_types=value_types, storage_config=storage_config, relation_locator=relation_locator)
    return _t2295
end

function default_configure(parser::ParserState)::Proto.Configure
    _t2296 = Proto.IVMConfig(level=Proto.MaintenanceLevel.MAINTENANCE_LEVEL_OFF)
    ivm_config = _t2296
    _t2297 = Proto.Configure(semantics_version=0, ivm_config=ivm_config)
    return _t2297
end

function construct_configure(parser::ParserState, config_dict::Vector{Tuple{String, Proto.Value}})::Proto.Configure
    config = Dict(config_dict)
    maintenance_level_val = get(config, "ivm.maintenance_level", nothing)
    maintenance_level = Proto.MaintenanceLevel.MAINTENANCE_LEVEL_OFF
    if (!isnothing(maintenance_level_val) && _has_proto_field(maintenance_level_val, Symbol("string_value")))
        if _get_oneof_field(maintenance_level_val, :string_value) == "off"
            maintenance_level = Proto.MaintenanceLevel.MAINTENANCE_LEVEL_OFF
        else
            if _get_oneof_field(maintenance_level_val, :string_value) == "auto"
                maintenance_level = Proto.MaintenanceLevel.MAINTENANCE_LEVEL_AUTO
            else
                if _get_oneof_field(maintenance_level_val, :string_value) == "all"
                    maintenance_level = Proto.MaintenanceLevel.MAINTENANCE_LEVEL_ALL
                else
                    maintenance_level = Proto.MaintenanceLevel.MAINTENANCE_LEVEL_OFF
                end
            end
        end
    end
    _t2298 = Proto.IVMConfig(level=maintenance_level)
    ivm_config = _t2298
    _t2299 = _extract_value_int64(parser, get(config, "semantics_version", nothing), 0)
    semantics_version = _t2299
    config_values_pairs = Tuple{String, Proto.Value}[]
    for pair in config_dict
        if (pair[1] != "semantics_version" && pair[1] != "ivm.maintenance_level")
            push!(config_values_pairs, pair)
        end
    end
    configuration_values = Dict(config_values_pairs)
    _t2300 = Proto.Configure(semantics_version=semantics_version, ivm_config=ivm_config, configuration_values=configuration_values)
    return _t2300
end

function construct_export_csv_config(parser::ParserState, path::String, columns::Vector{Proto.ExportCSVColumn}, config_dict::Vector{Tuple{String, Proto.Value}})::Proto.ExportCSVConfig
    config = Dict(config_dict)
    _t2301 = _extract_value_int64(parser, get(config, "partition_size", nothing), 0)
    partition_size = _t2301
    _t2302 = _extract_value_string(parser, get(config, "compression", nothing), "")
    compression = _t2302
    _t2303 = _extract_value_boolean(parser, get(config, "syntax_header_row", nothing), true)
    syntax_header_row = _t2303
    _t2304 = _extract_value_string(parser, get(config, "syntax_missing_string", nothing), "")
    syntax_missing_string = _t2304
    _t2305 = _extract_value_string(parser, get(config, "syntax_delim", nothing), ",")
    syntax_delim = _t2305
    _t2306 = _extract_value_string(parser, get(config, "syntax_quotechar", nothing), "\"")
    syntax_quotechar = _t2306
    _t2307 = _extract_value_string(parser, get(config, "syntax_escapechar", nothing), "\\")
    syntax_escapechar = _t2307
    _t2308 = Proto.ExportCSVConfig(path=path, data_columns=columns, partition_size=partition_size, compression=compression, syntax_header_row=syntax_header_row, syntax_missing_string=syntax_missing_string, syntax_delim=syntax_delim, syntax_quotechar=syntax_quotechar, syntax_escapechar=syntax_escapechar)
    return _t2308
end

function construct_export_csv_config_with_location(parser::ParserState, location::Tuple{String, String}, csv_source::Proto.ExportCSVSource, csv_config::Proto.CSVConfig)::Proto.ExportCSVConfig
    _t2309 = Proto.ExportCSVConfig(path=location[1], transaction_output_name=location[2], csv_source=csv_source, csv_config=csv_config)
    return _t2309
end

function construct_iceberg_catalog_config(parser::ParserState, catalog_uri::String, scope_opt::Union{Nothing, String}, property_pairs::Vector{Tuple{String, String}}, auth_property_pairs::Vector{Tuple{String, String}})::Proto.IcebergCatalogConfig
    props = Dict(property_pairs)
    auth_props = Dict(auth_property_pairs)
    _t2310 = Proto.IcebergCatalogConfig(catalog_uri=catalog_uri, scope=(!isnothing(scope_opt) ? scope_opt : ""), properties=props, auth_properties=auth_props)
    return _t2310
end

function construct_iceberg_data(parser::ParserState, locator::Proto.IcebergLocator, config::Proto.IcebergCatalogConfig, columns_opt::Union{Nothing, Vector{Proto.GNFColumn}}, relations_opt::Union{Nothing, Proto.TargetRelations}, from_snapshot_opt::Union{Nothing, String}, to_snapshot_opt::Union{Nothing, String}, returns_delta::Bool)::Proto.IcebergData
    if (!isnothing(columns_opt) && !isnothing(relations_opt))
        throw(ParseError("iceberg_data takes either `(columns ...)` or `(relations ...)`, not both"))
    else
        _t2311 = nothing
    end
    _t2312 = Proto.IcebergData(locator=locator, config=config, columns=(!isnothing(columns_opt) ? columns_opt : Proto.GNFColumn[]), from_snapshot=(!isnothing(from_snapshot_opt) ? from_snapshot_opt : ""), to_snapshot=(!isnothing(to_snapshot_opt) ? to_snapshot_opt : ""), returns_delta=returns_delta, relations=relations_opt)
    return _t2312
end

function construct_export_iceberg_config_full(parser::ParserState, locator::Proto.IcebergLocator, config::Proto.IcebergCatalogConfig, table_def::Proto.RelationId, table_property_pairs::Vector{Tuple{String, String}}, config_dict::Union{Nothing, Vector{Tuple{String, Proto.Value}}})::Proto.ExportIcebergConfig
    cfg = Dict((!isnothing(config_dict) ? config_dict : Tuple{String, Proto.Value}[]))
    _t2313 = _extract_value_string(parser, get(cfg, "prefix", nothing), "")
    prefix = _t2313
    _t2314 = _extract_value_int64(parser, get(cfg, "target_file_size_bytes", nothing), 0)
    target_file_size_bytes = _t2314
    _t2315 = _extract_value_string(parser, get(cfg, "compression", nothing), "")
    compression = _t2315
    table_props = Dict(table_property_pairs)
    _t2316 = Proto.ExportIcebergConfig(locator=locator, config=config, table_def=table_def, prefix=prefix, target_file_size_bytes=target_file_size_bytes, compression=compression, table_properties=table_props)
    return _t2316
end

# --- Parse functions ---

function parse_transaction(parser::ParserState)::Proto.Transaction
    span_start725 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "transaction")
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "configure", 1))
        _t1439 = parse_configure(parser)
        _t1438 = _t1439
    else
        _t1438 = nothing
    end
    configure719 = _t1438
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "sync", 1))
        _t1441 = parse_sync(parser)
        _t1440 = _t1441
    else
        _t1440 = nothing
    end
    sync720 = _t1440
    xs721 = Proto.Epoch[]
    cond722 = match_lookahead_literal(parser, "(", 0)
    while cond722
        _t1442 = parse_epoch(parser)
        item723 = _t1442
        push!(xs721, item723)
        cond722 = match_lookahead_literal(parser, "(", 0)
    end
    epochs724 = xs721
    consume_literal!(parser, ")")
    _t1443 = default_configure(parser)
    _t1444 = Proto.Transaction(epochs=epochs724, configure=(!isnothing(configure719) ? configure719 : _t1443), sync=sync720)
    result726 = _t1444
    record_span!(parser, span_start725, "Transaction")
    return result726
end

function parse_configure(parser::ParserState)::Proto.Configure
    span_start728 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "configure")
    _t1445 = parse_config_dict(parser)
    config_dict727 = _t1445
    consume_literal!(parser, ")")
    _t1446 = construct_configure(parser, config_dict727)
    result729 = _t1446
    record_span!(parser, span_start728, "Configure")
    return result729
end

function parse_config_dict(parser::ParserState)::Vector{Tuple{String, Proto.Value}}
    consume_literal!(parser, "{")
    xs730 = Tuple{String, Proto.Value}[]
    cond731 = match_lookahead_literal(parser, ":", 0)
    while cond731
        _t1447 = parse_config_key_value(parser)
        item732 = _t1447
        push!(xs730, item732)
        cond731 = match_lookahead_literal(parser, ":", 0)
    end
    config_key_values733 = xs730
    consume_literal!(parser, "}")
    return config_key_values733
end

function parse_config_key_value(parser::ParserState)::Tuple{String, Proto.Value}
    consume_literal!(parser, ":")
    symbol734 = consume_terminal!(parser, "SYMBOL")
    _t1448 = parse_raw_value(parser)
    raw_value735 = _t1448
    return (symbol734, raw_value735,)
end

function parse_raw_value(parser::ParserState)::Proto.Value
    span_start749 = span_start(parser)
    if match_lookahead_literal(parser, "true", 0)
        _t1449 = 12
    else
        if match_lookahead_literal(parser, "missing", 0)
            _t1450 = 11
        else
            if match_lookahead_literal(parser, "false", 0)
                _t1451 = 12
            else
                if match_lookahead_literal(parser, "(", 0)
                    if match_lookahead_literal(parser, "datetime", 1)
                        _t1453 = 1
                    else
                        if match_lookahead_literal(parser, "date", 1)
                            _t1454 = 0
                        else
                            _t1454 = -1
                        end
                        _t1453 = _t1454
                    end
                    _t1452 = _t1453
                else
                    if match_lookahead_terminal(parser, "UINT32", 0)
                        _t1455 = 7
                    else
                        if match_lookahead_terminal(parser, "UINT128", 0)
                            _t1456 = 8
                        else
                            if match_lookahead_terminal(parser, "STRING", 0)
                                _t1457 = 2
                            else
                                if match_lookahead_terminal(parser, "INT32", 0)
                                    _t1458 = 3
                                else
                                    if match_lookahead_terminal(parser, "INT128", 0)
                                        _t1459 = 9
                                    else
                                        if match_lookahead_terminal(parser, "INT", 0)
                                            _t1460 = 4
                                        else
                                            if match_lookahead_terminal(parser, "FLOAT32", 0)
                                                _t1461 = 5
                                            else
                                                if match_lookahead_terminal(parser, "FLOAT", 0)
                                                    _t1462 = 6
                                                else
                                                    if match_lookahead_terminal(parser, "DECIMAL", 0)
                                                        _t1463 = 10
                                                    else
                                                        _t1463 = -1
                                                    end
                                                    _t1462 = _t1463
                                                end
                                                _t1461 = _t1462
                                            end
                                            _t1460 = _t1461
                                        end
                                        _t1459 = _t1460
                                    end
                                    _t1458 = _t1459
                                end
                                _t1457 = _t1458
                            end
                            _t1456 = _t1457
                        end
                        _t1455 = _t1456
                    end
                    _t1452 = _t1455
                end
                _t1451 = _t1452
            end
            _t1450 = _t1451
        end
        _t1449 = _t1450
    end
    prediction736 = _t1449
    if prediction736 == 12
        _t1465 = parse_boolean_value(parser)
        boolean_value748 = _t1465
        _t1466 = Proto.Value(value=OneOf(:boolean_value, boolean_value748))
        _t1464 = _t1466
    else
        if prediction736 == 11
            consume_literal!(parser, "missing")
            _t1468 = Proto.MissingValue()
            _t1469 = Proto.Value(value=OneOf(:missing_value, _t1468))
            _t1467 = _t1469
        else
            if prediction736 == 10
                decimal747 = consume_terminal!(parser, "DECIMAL")
                _t1471 = Proto.Value(value=OneOf(:decimal_value, decimal747))
                _t1470 = _t1471
            else
                if prediction736 == 9
                    int128746 = consume_terminal!(parser, "INT128")
                    _t1473 = Proto.Value(value=OneOf(:int128_value, int128746))
                    _t1472 = _t1473
                else
                    if prediction736 == 8
                        uint128745 = consume_terminal!(parser, "UINT128")
                        _t1475 = Proto.Value(value=OneOf(:uint128_value, uint128745))
                        _t1474 = _t1475
                    else
                        if prediction736 == 7
                            uint32744 = consume_terminal!(parser, "UINT32")
                            _t1477 = Proto.Value(value=OneOf(:uint32_value, uint32744))
                            _t1476 = _t1477
                        else
                            if prediction736 == 6
                                float743 = consume_terminal!(parser, "FLOAT")
                                _t1479 = Proto.Value(value=OneOf(:float_value, float743))
                                _t1478 = _t1479
                            else
                                if prediction736 == 5
                                    float32742 = consume_terminal!(parser, "FLOAT32")
                                    _t1481 = Proto.Value(value=OneOf(:float32_value, float32742))
                                    _t1480 = _t1481
                                else
                                    if prediction736 == 4
                                        int741 = consume_terminal!(parser, "INT")
                                        _t1483 = Proto.Value(value=OneOf(:int_value, int741))
                                        _t1482 = _t1483
                                    else
                                        if prediction736 == 3
                                            int32740 = consume_terminal!(parser, "INT32")
                                            _t1485 = Proto.Value(value=OneOf(:int32_value, int32740))
                                            _t1484 = _t1485
                                        else
                                            if prediction736 == 2
                                                string739 = consume_terminal!(parser, "STRING")
                                                _t1487 = Proto.Value(value=OneOf(:string_value, string739))
                                                _t1486 = _t1487
                                            else
                                                if prediction736 == 1
                                                    _t1489 = parse_raw_datetime(parser)
                                                    raw_datetime738 = _t1489
                                                    _t1490 = Proto.Value(value=OneOf(:datetime_value, raw_datetime738))
                                                    _t1488 = _t1490
                                                else
                                                    if prediction736 == 0
                                                        _t1492 = parse_raw_date(parser)
                                                        raw_date737 = _t1492
                                                        _t1493 = Proto.Value(value=OneOf(:date_value, raw_date737))
                                                        _t1491 = _t1493
                                                    else
                                                        throw(ParseError("Unexpected token in raw_value" * ": " * string(lookahead(parser, 0))))
                                                    end
                                                    _t1488 = _t1491
                                                end
                                                _t1486 = _t1488
                                            end
                                            _t1484 = _t1486
                                        end
                                        _t1482 = _t1484
                                    end
                                    _t1480 = _t1482
                                end
                                _t1478 = _t1480
                            end
                            _t1476 = _t1478
                        end
                        _t1474 = _t1476
                    end
                    _t1472 = _t1474
                end
                _t1470 = _t1472
            end
            _t1467 = _t1470
        end
        _t1464 = _t1467
    end
    result750 = _t1464
    record_span!(parser, span_start749, "Value")
    return result750
end

function parse_raw_date(parser::ParserState)::Proto.DateValue
    span_start754 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "date")
    int751 = consume_terminal!(parser, "INT")
    int_3752 = consume_terminal!(parser, "INT")
    int_4753 = consume_terminal!(parser, "INT")
    consume_literal!(parser, ")")
    _t1494 = Proto.DateValue(year=Int32(int751), month=Int32(int_3752), day=Int32(int_4753))
    result755 = _t1494
    record_span!(parser, span_start754, "DateValue")
    return result755
end

function parse_raw_datetime(parser::ParserState)::Proto.DateTimeValue
    span_start763 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "datetime")
    int756 = consume_terminal!(parser, "INT")
    int_3757 = consume_terminal!(parser, "INT")
    int_4758 = consume_terminal!(parser, "INT")
    int_5759 = consume_terminal!(parser, "INT")
    int_6760 = consume_terminal!(parser, "INT")
    int_7761 = consume_terminal!(parser, "INT")
    if match_lookahead_terminal(parser, "INT", 0)
        _t1495 = consume_terminal!(parser, "INT")
    else
        _t1495 = nothing
    end
    int_8762 = _t1495
    consume_literal!(parser, ")")
    _t1496 = Proto.DateTimeValue(year=Int32(int756), month=Int32(int_3757), day=Int32(int_4758), hour=Int32(int_5759), minute=Int32(int_6760), second=Int32(int_7761), microsecond=Int32((!isnothing(int_8762) ? int_8762 : 0)))
    result764 = _t1496
    record_span!(parser, span_start763, "DateTimeValue")
    return result764
end

function parse_boolean_value(parser::ParserState)::Bool
    if match_lookahead_literal(parser, "true", 0)
        _t1497 = 0
    else
        if match_lookahead_literal(parser, "false", 0)
            _t1498 = 1
        else
            _t1498 = -1
        end
        _t1497 = _t1498
    end
    prediction765 = _t1497
    if prediction765 == 1
        consume_literal!(parser, "false")
        _t1499 = false
    else
        if prediction765 == 0
            consume_literal!(parser, "true")
            _t1500 = true
        else
            throw(ParseError("Unexpected token in boolean_value" * ": " * string(lookahead(parser, 0))))
        end
        _t1499 = _t1500
    end
    return _t1499
end

function parse_sync(parser::ParserState)::Proto.Sync
    span_start770 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "sync")
    xs766 = Proto.FragmentId[]
    cond767 = match_lookahead_literal(parser, ":", 0)
    while cond767
        _t1501 = parse_fragment_id(parser)
        item768 = _t1501
        push!(xs766, item768)
        cond767 = match_lookahead_literal(parser, ":", 0)
    end
    fragment_ids769 = xs766
    consume_literal!(parser, ")")
    _t1502 = Proto.Sync(fragments=fragment_ids769)
    result771 = _t1502
    record_span!(parser, span_start770, "Sync")
    return result771
end

function parse_fragment_id(parser::ParserState)::Proto.FragmentId
    span_start773 = span_start(parser)
    consume_literal!(parser, ":")
    symbol772 = consume_terminal!(parser, "SYMBOL")
    result774 = Proto.FragmentId(Vector{UInt8}(symbol772))
    record_span!(parser, span_start773, "FragmentId")
    return result774
end

function parse_epoch(parser::ParserState)::Proto.Epoch
    span_start777 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "epoch")
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "writes", 1))
        _t1504 = parse_epoch_writes(parser)
        _t1503 = _t1504
    else
        _t1503 = nothing
    end
    epoch_writes775 = _t1503
    if match_lookahead_literal(parser, "(", 0)
        _t1506 = parse_epoch_reads(parser)
        _t1505 = _t1506
    else
        _t1505 = nothing
    end
    epoch_reads776 = _t1505
    consume_literal!(parser, ")")
    _t1507 = Proto.Epoch(writes=(!isnothing(epoch_writes775) ? epoch_writes775 : Proto.Write[]), reads=(!isnothing(epoch_reads776) ? epoch_reads776 : Proto.Read[]))
    result778 = _t1507
    record_span!(parser, span_start777, "Epoch")
    return result778
end

function parse_epoch_writes(parser::ParserState)::Vector{Proto.Write}
    consume_literal!(parser, "(")
    consume_literal!(parser, "writes")
    xs779 = Proto.Write[]
    cond780 = match_lookahead_literal(parser, "(", 0)
    while cond780
        _t1508 = parse_write(parser)
        item781 = _t1508
        push!(xs779, item781)
        cond780 = match_lookahead_literal(parser, "(", 0)
    end
    writes782 = xs779
    consume_literal!(parser, ")")
    return writes782
end

function parse_write(parser::ParserState)::Proto.Write
    span_start788 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "undefine", 1)
            _t1510 = 1
        else
            if match_lookahead_literal(parser, "snapshot", 1)
                _t1511 = 3
            else
                if match_lookahead_literal(parser, "define", 1)
                    _t1512 = 0
                else
                    if match_lookahead_literal(parser, "context", 1)
                        _t1513 = 2
                    else
                        _t1513 = -1
                    end
                    _t1512 = _t1513
                end
                _t1511 = _t1512
            end
            _t1510 = _t1511
        end
        _t1509 = _t1510
    else
        _t1509 = -1
    end
    prediction783 = _t1509
    if prediction783 == 3
        _t1515 = parse_snapshot(parser)
        snapshot787 = _t1515
        _t1516 = Proto.Write(write_type=OneOf(:snapshot, snapshot787))
        _t1514 = _t1516
    else
        if prediction783 == 2
            _t1518 = parse_context(parser)
            context786 = _t1518
            _t1519 = Proto.Write(write_type=OneOf(:context, context786))
            _t1517 = _t1519
        else
            if prediction783 == 1
                _t1521 = parse_undefine(parser)
                undefine785 = _t1521
                _t1522 = Proto.Write(write_type=OneOf(:undefine, undefine785))
                _t1520 = _t1522
            else
                if prediction783 == 0
                    _t1524 = parse_define(parser)
                    define784 = _t1524
                    _t1525 = Proto.Write(write_type=OneOf(:define, define784))
                    _t1523 = _t1525
                else
                    throw(ParseError("Unexpected token in write" * ": " * string(lookahead(parser, 0))))
                end
                _t1520 = _t1523
            end
            _t1517 = _t1520
        end
        _t1514 = _t1517
    end
    result789 = _t1514
    record_span!(parser, span_start788, "Write")
    return result789
end

function parse_define(parser::ParserState)::Proto.Define
    span_start791 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "define")
    _t1526 = parse_fragment(parser)
    fragment790 = _t1526
    consume_literal!(parser, ")")
    _t1527 = Proto.Define(fragment=fragment790)
    result792 = _t1527
    record_span!(parser, span_start791, "Define")
    return result792
end

function parse_fragment(parser::ParserState)::Proto.Fragment
    span_start798 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "fragment")
    _t1528 = parse_new_fragment_id(parser)
    new_fragment_id793 = _t1528
    xs794 = Proto.Declaration[]
    cond795 = match_lookahead_literal(parser, "(", 0)
    while cond795
        _t1529 = parse_declaration(parser)
        item796 = _t1529
        push!(xs794, item796)
        cond795 = match_lookahead_literal(parser, "(", 0)
    end
    declarations797 = xs794
    consume_literal!(parser, ")")
    result799 = construct_fragment(parser, new_fragment_id793, declarations797)
    record_span!(parser, span_start798, "Fragment")
    return result799
end

function parse_new_fragment_id(parser::ParserState)::Proto.FragmentId
    span_start801 = span_start(parser)
    _t1530 = parse_fragment_id(parser)
    fragment_id800 = _t1530
    start_fragment!(parser, fragment_id800)
    result802 = fragment_id800
    record_span!(parser, span_start801, "FragmentId")
    return result802
end

function parse_declaration(parser::ParserState)::Proto.Declaration
    span_start808 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "iceberg_data", 1)
            _t1532 = 3
        else
            if match_lookahead_literal(parser, "functional_dependency", 1)
                _t1533 = 2
            else
                if match_lookahead_literal(parser, "edb", 1)
                    _t1534 = 3
                else
                    if match_lookahead_literal(parser, "def", 1)
                        _t1535 = 0
                    else
                        if match_lookahead_literal(parser, "csv_data", 1)
                            _t1536 = 3
                        else
                            if match_lookahead_literal(parser, "betree_relation", 1)
                                _t1537 = 3
                            else
                                if match_lookahead_literal(parser, "algorithm", 1)
                                    _t1538 = 1
                                else
                                    _t1538 = -1
                                end
                                _t1537 = _t1538
                            end
                            _t1536 = _t1537
                        end
                        _t1535 = _t1536
                    end
                    _t1534 = _t1535
                end
                _t1533 = _t1534
            end
            _t1532 = _t1533
        end
        _t1531 = _t1532
    else
        _t1531 = -1
    end
    prediction803 = _t1531
    if prediction803 == 3
        _t1540 = parse_data(parser)
        data807 = _t1540
        _t1541 = Proto.Declaration(declaration_type=OneOf(:data, data807))
        _t1539 = _t1541
    else
        if prediction803 == 2
            _t1543 = parse_constraint(parser)
            constraint806 = _t1543
            _t1544 = Proto.Declaration(declaration_type=OneOf(:constraint, constraint806))
            _t1542 = _t1544
        else
            if prediction803 == 1
                _t1546 = parse_algorithm(parser)
                algorithm805 = _t1546
                _t1547 = Proto.Declaration(declaration_type=OneOf(:algorithm, algorithm805))
                _t1545 = _t1547
            else
                if prediction803 == 0
                    _t1549 = parse_def(parser)
                    def804 = _t1549
                    _t1550 = Proto.Declaration(declaration_type=OneOf(:def, def804))
                    _t1548 = _t1550
                else
                    throw(ParseError("Unexpected token in declaration" * ": " * string(lookahead(parser, 0))))
                end
                _t1545 = _t1548
            end
            _t1542 = _t1545
        end
        _t1539 = _t1542
    end
    result809 = _t1539
    record_span!(parser, span_start808, "Declaration")
    return result809
end

function parse_def(parser::ParserState)::Proto.Def
    span_start813 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "def")
    _t1551 = parse_relation_id(parser)
    relation_id810 = _t1551
    _t1552 = parse_abstraction(parser)
    abstraction811 = _t1552
    if match_lookahead_literal(parser, "(", 0)
        _t1554 = parse_attrs(parser)
        _t1553 = _t1554
    else
        _t1553 = nothing
    end
    attrs812 = _t1553
    consume_literal!(parser, ")")
    _t1555 = Proto.Def(name=relation_id810, body=abstraction811, attrs=(!isnothing(attrs812) ? attrs812 : Proto.Attribute[]))
    result814 = _t1555
    record_span!(parser, span_start813, "Def")
    return result814
end

function parse_relation_id(parser::ParserState)::Proto.RelationId
    span_start818 = span_start(parser)
    if match_lookahead_literal(parser, ":", 0)
        _t1556 = 0
    else
        if match_lookahead_terminal(parser, "UINT128", 0)
            _t1557 = 1
        else
            _t1557 = -1
        end
        _t1556 = _t1557
    end
    prediction815 = _t1556
    if prediction815 == 1
        uint128817 = consume_terminal!(parser, "UINT128")
        _t1558 = Proto.RelationId(uint128817.low, uint128817.high)
    else
        if prediction815 == 0
            consume_literal!(parser, ":")
            symbol816 = consume_terminal!(parser, "SYMBOL")
            _t1559 = relation_id_from_string(parser, symbol816)
        else
            throw(ParseError("Unexpected token in relation_id" * ": " * string(lookahead(parser, 0))))
        end
        _t1558 = _t1559
    end
    result819 = _t1558
    record_span!(parser, span_start818, "RelationId")
    return result819
end

function parse_abstraction(parser::ParserState)::Proto.Abstraction
    span_start822 = span_start(parser)
    consume_literal!(parser, "(")
    _t1560 = parse_bindings(parser)
    bindings820 = _t1560
    _t1561 = parse_formula(parser)
    formula821 = _t1561
    consume_literal!(parser, ")")
    _t1562 = Proto.Abstraction(vars=vcat(bindings820[1], !isnothing(bindings820[2]) ? bindings820[2] : []), value=formula821)
    result823 = _t1562
    record_span!(parser, span_start822, "Abstraction")
    return result823
end

function parse_bindings(parser::ParserState)::Tuple{Vector{Proto.Binding}, Vector{Proto.Binding}}
    consume_literal!(parser, "[")
    xs824 = Proto.Binding[]
    cond825 = match_lookahead_terminal(parser, "SYMBOL", 0)
    while cond825
        _t1563 = parse_binding(parser)
        item826 = _t1563
        push!(xs824, item826)
        cond825 = match_lookahead_terminal(parser, "SYMBOL", 0)
    end
    bindings827 = xs824
    if match_lookahead_literal(parser, "|", 0)
        _t1565 = parse_value_bindings(parser)
        _t1564 = _t1565
    else
        _t1564 = nothing
    end
    value_bindings828 = _t1564
    consume_literal!(parser, "]")
    return (bindings827, (!isnothing(value_bindings828) ? value_bindings828 : Proto.Binding[]),)
end

function parse_binding(parser::ParserState)::Proto.Binding
    span_start831 = span_start(parser)
    symbol829 = consume_terminal!(parser, "SYMBOL")
    consume_literal!(parser, "::")
    _t1566 = parse_type(parser)
    type830 = _t1566
    _t1567 = Proto.Var(name=symbol829)
    _t1568 = Proto.Binding(var=_t1567, var"#type"=type830)
    result832 = _t1568
    record_span!(parser, span_start831, "Binding")
    return result832
end

function parse_type(parser::ParserState)::Proto.var"#Type"
    span_start849 = span_start(parser)
    if match_lookahead_literal(parser, "UNKNOWN", 0)
        _t1569 = 0
    else
        if match_lookahead_literal(parser, "UINT32", 0)
            _t1570 = 13
        else
            if match_lookahead_literal(parser, "UINT128", 0)
                _t1571 = 4
            else
                if match_lookahead_literal(parser, "STRING", 0)
                    _t1572 = 1
                else
                    if match_lookahead_literal(parser, "MISSING", 0)
                        _t1573 = 8
                    else
                        if match_lookahead_literal(parser, "INT32", 0)
                            _t1574 = 11
                        else
                            if match_lookahead_literal(parser, "INT128", 0)
                                _t1575 = 5
                            else
                                if match_lookahead_literal(parser, "INT", 0)
                                    _t1576 = 2
                                else
                                    if match_lookahead_literal(parser, "FLOAT32", 0)
                                        _t1577 = 12
                                    else
                                        if match_lookahead_literal(parser, "FLOAT", 0)
                                            _t1578 = 3
                                        else
                                            if match_lookahead_literal(parser, "DATETIME", 0)
                                                _t1579 = 7
                                            else
                                                if match_lookahead_literal(parser, "DATE", 0)
                                                    _t1580 = 6
                                                else
                                                    if match_lookahead_literal(parser, "BOOLEAN", 0)
                                                        _t1581 = 10
                                                    else
                                                        if match_lookahead_literal(parser, "(", 0)
                                                            if match_lookahead_literal(parser, "FIXED", 1)
                                                                _t1583 = 14
                                                            else
                                                                if match_lookahead_literal(parser, "DECIMAL", 1)
                                                                    _t1584 = 9
                                                                else
                                                                    _t1584 = -1
                                                                end
                                                                _t1583 = _t1584
                                                            end
                                                            _t1582 = _t1583
                                                        else
                                                            _t1582 = -1
                                                        end
                                                        _t1581 = _t1582
                                                    end
                                                    _t1580 = _t1581
                                                end
                                                _t1579 = _t1580
                                            end
                                            _t1578 = _t1579
                                        end
                                        _t1577 = _t1578
                                    end
                                    _t1576 = _t1577
                                end
                                _t1575 = _t1576
                            end
                            _t1574 = _t1575
                        end
                        _t1573 = _t1574
                    end
                    _t1572 = _t1573
                end
                _t1571 = _t1572
            end
            _t1570 = _t1571
        end
        _t1569 = _t1570
    end
    prediction833 = _t1569
    if prediction833 == 14
        _t1586 = parse_fixed_type(parser)
        fixed_type848 = _t1586
        _t1587 = Proto.var"#Type"(var"#type"=OneOf(:fixed_type, fixed_type848))
        _t1585 = _t1587
    else
        if prediction833 == 13
            _t1589 = parse_uint32_type(parser)
            uint32_type847 = _t1589
            _t1590 = Proto.var"#Type"(var"#type"=OneOf(:uint32_type, uint32_type847))
            _t1588 = _t1590
        else
            if prediction833 == 12
                _t1592 = parse_float32_type(parser)
                float32_type846 = _t1592
                _t1593 = Proto.var"#Type"(var"#type"=OneOf(:float32_type, float32_type846))
                _t1591 = _t1593
            else
                if prediction833 == 11
                    _t1595 = parse_int32_type(parser)
                    int32_type845 = _t1595
                    _t1596 = Proto.var"#Type"(var"#type"=OneOf(:int32_type, int32_type845))
                    _t1594 = _t1596
                else
                    if prediction833 == 10
                        _t1598 = parse_boolean_type(parser)
                        boolean_type844 = _t1598
                        _t1599 = Proto.var"#Type"(var"#type"=OneOf(:boolean_type, boolean_type844))
                        _t1597 = _t1599
                    else
                        if prediction833 == 9
                            _t1601 = parse_decimal_type(parser)
                            decimal_type843 = _t1601
                            _t1602 = Proto.var"#Type"(var"#type"=OneOf(:decimal_type, decimal_type843))
                            _t1600 = _t1602
                        else
                            if prediction833 == 8
                                _t1604 = parse_missing_type(parser)
                                missing_type842 = _t1604
                                _t1605 = Proto.var"#Type"(var"#type"=OneOf(:missing_type, missing_type842))
                                _t1603 = _t1605
                            else
                                if prediction833 == 7
                                    _t1607 = parse_datetime_type(parser)
                                    datetime_type841 = _t1607
                                    _t1608 = Proto.var"#Type"(var"#type"=OneOf(:datetime_type, datetime_type841))
                                    _t1606 = _t1608
                                else
                                    if prediction833 == 6
                                        _t1610 = parse_date_type(parser)
                                        date_type840 = _t1610
                                        _t1611 = Proto.var"#Type"(var"#type"=OneOf(:date_type, date_type840))
                                        _t1609 = _t1611
                                    else
                                        if prediction833 == 5
                                            _t1613 = parse_int128_type(parser)
                                            int128_type839 = _t1613
                                            _t1614 = Proto.var"#Type"(var"#type"=OneOf(:int128_type, int128_type839))
                                            _t1612 = _t1614
                                        else
                                            if prediction833 == 4
                                                _t1616 = parse_uint128_type(parser)
                                                uint128_type838 = _t1616
                                                _t1617 = Proto.var"#Type"(var"#type"=OneOf(:uint128_type, uint128_type838))
                                                _t1615 = _t1617
                                            else
                                                if prediction833 == 3
                                                    _t1619 = parse_float_type(parser)
                                                    float_type837 = _t1619
                                                    _t1620 = Proto.var"#Type"(var"#type"=OneOf(:float_type, float_type837))
                                                    _t1618 = _t1620
                                                else
                                                    if prediction833 == 2
                                                        _t1622 = parse_int_type(parser)
                                                        int_type836 = _t1622
                                                        _t1623 = Proto.var"#Type"(var"#type"=OneOf(:int_type, int_type836))
                                                        _t1621 = _t1623
                                                    else
                                                        if prediction833 == 1
                                                            _t1625 = parse_string_type(parser)
                                                            string_type835 = _t1625
                                                            _t1626 = Proto.var"#Type"(var"#type"=OneOf(:string_type, string_type835))
                                                            _t1624 = _t1626
                                                        else
                                                            if prediction833 == 0
                                                                _t1628 = parse_unspecified_type(parser)
                                                                unspecified_type834 = _t1628
                                                                _t1629 = Proto.var"#Type"(var"#type"=OneOf(:unspecified_type, unspecified_type834))
                                                                _t1627 = _t1629
                                                            else
                                                                throw(ParseError("Unexpected token in type" * ": " * string(lookahead(parser, 0))))
                                                            end
                                                            _t1624 = _t1627
                                                        end
                                                        _t1621 = _t1624
                                                    end
                                                    _t1618 = _t1621
                                                end
                                                _t1615 = _t1618
                                            end
                                            _t1612 = _t1615
                                        end
                                        _t1609 = _t1612
                                    end
                                    _t1606 = _t1609
                                end
                                _t1603 = _t1606
                            end
                            _t1600 = _t1603
                        end
                        _t1597 = _t1600
                    end
                    _t1594 = _t1597
                end
                _t1591 = _t1594
            end
            _t1588 = _t1591
        end
        _t1585 = _t1588
    end
    result850 = _t1585
    record_span!(parser, span_start849, "Type")
    return result850
end

function parse_unspecified_type(parser::ParserState)::Proto.UnspecifiedType
    span_start851 = span_start(parser)
    consume_literal!(parser, "UNKNOWN")
    _t1630 = Proto.UnspecifiedType()
    result852 = _t1630
    record_span!(parser, span_start851, "UnspecifiedType")
    return result852
end

function parse_string_type(parser::ParserState)::Proto.StringType
    span_start853 = span_start(parser)
    consume_literal!(parser, "STRING")
    _t1631 = Proto.StringType()
    result854 = _t1631
    record_span!(parser, span_start853, "StringType")
    return result854
end

function parse_int_type(parser::ParserState)::Proto.IntType
    span_start855 = span_start(parser)
    consume_literal!(parser, "INT")
    _t1632 = Proto.IntType()
    result856 = _t1632
    record_span!(parser, span_start855, "IntType")
    return result856
end

function parse_float_type(parser::ParserState)::Proto.FloatType
    span_start857 = span_start(parser)
    consume_literal!(parser, "FLOAT")
    _t1633 = Proto.FloatType()
    result858 = _t1633
    record_span!(parser, span_start857, "FloatType")
    return result858
end

function parse_uint128_type(parser::ParserState)::Proto.UInt128Type
    span_start859 = span_start(parser)
    consume_literal!(parser, "UINT128")
    _t1634 = Proto.UInt128Type()
    result860 = _t1634
    record_span!(parser, span_start859, "UInt128Type")
    return result860
end

function parse_int128_type(parser::ParserState)::Proto.Int128Type
    span_start861 = span_start(parser)
    consume_literal!(parser, "INT128")
    _t1635 = Proto.Int128Type()
    result862 = _t1635
    record_span!(parser, span_start861, "Int128Type")
    return result862
end

function parse_date_type(parser::ParserState)::Proto.DateType
    span_start863 = span_start(parser)
    consume_literal!(parser, "DATE")
    _t1636 = Proto.DateType()
    result864 = _t1636
    record_span!(parser, span_start863, "DateType")
    return result864
end

function parse_datetime_type(parser::ParserState)::Proto.DateTimeType
    span_start865 = span_start(parser)
    consume_literal!(parser, "DATETIME")
    _t1637 = Proto.DateTimeType()
    result866 = _t1637
    record_span!(parser, span_start865, "DateTimeType")
    return result866
end

function parse_missing_type(parser::ParserState)::Proto.MissingType
    span_start867 = span_start(parser)
    consume_literal!(parser, "MISSING")
    _t1638 = Proto.MissingType()
    result868 = _t1638
    record_span!(parser, span_start867, "MissingType")
    return result868
end

function parse_decimal_type(parser::ParserState)::Proto.DecimalType
    span_start871 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "DECIMAL")
    int869 = consume_terminal!(parser, "INT")
    int_3870 = consume_terminal!(parser, "INT")
    consume_literal!(parser, ")")
    _t1639 = Proto.DecimalType(precision=Int32(int869), scale=Int32(int_3870))
    result872 = _t1639
    record_span!(parser, span_start871, "DecimalType")
    return result872
end

function parse_boolean_type(parser::ParserState)::Proto.BooleanType
    span_start873 = span_start(parser)
    consume_literal!(parser, "BOOLEAN")
    _t1640 = Proto.BooleanType()
    result874 = _t1640
    record_span!(parser, span_start873, "BooleanType")
    return result874
end

function parse_int32_type(parser::ParserState)::Proto.Int32Type
    span_start875 = span_start(parser)
    consume_literal!(parser, "INT32")
    _t1641 = Proto.Int32Type()
    result876 = _t1641
    record_span!(parser, span_start875, "Int32Type")
    return result876
end

function parse_float32_type(parser::ParserState)::Proto.Float32Type
    span_start877 = span_start(parser)
    consume_literal!(parser, "FLOAT32")
    _t1642 = Proto.Float32Type()
    result878 = _t1642
    record_span!(parser, span_start877, "Float32Type")
    return result878
end

function parse_uint32_type(parser::ParserState)::Proto.UInt32Type
    span_start879 = span_start(parser)
    consume_literal!(parser, "UINT32")
    _t1643 = Proto.UInt32Type()
    result880 = _t1643
    record_span!(parser, span_start879, "UInt32Type")
    return result880
end

function parse_fixed_type(parser::ParserState)::Proto.FixedType
    span_start882 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "FIXED")
    int881 = consume_terminal!(parser, "INT")
    consume_literal!(parser, ")")
    _t1644 = Proto.FixedType(length=Int32(int881))
    result883 = _t1644
    record_span!(parser, span_start882, "FixedType")
    return result883
end

function parse_value_bindings(parser::ParserState)::Vector{Proto.Binding}
    consume_literal!(parser, "|")
    xs884 = Proto.Binding[]
    cond885 = match_lookahead_terminal(parser, "SYMBOL", 0)
    while cond885
        _t1645 = parse_binding(parser)
        item886 = _t1645
        push!(xs884, item886)
        cond885 = match_lookahead_terminal(parser, "SYMBOL", 0)
    end
    bindings887 = xs884
    return bindings887
end

function parse_formula(parser::ParserState)::Proto.Formula
    span_start902 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "true", 1)
            _t1647 = 0
        else
            if match_lookahead_literal(parser, "relatom", 1)
                _t1648 = 11
            else
                if match_lookahead_literal(parser, "reduce", 1)
                    _t1649 = 3
                else
                    if match_lookahead_literal(parser, "primitive", 1)
                        _t1650 = 10
                    else
                        if match_lookahead_literal(parser, "pragma", 1)
                            _t1651 = 9
                        else
                            if match_lookahead_literal(parser, "or", 1)
                                _t1652 = 5
                            else
                                if match_lookahead_literal(parser, "not", 1)
                                    _t1653 = 6
                                else
                                    if match_lookahead_literal(parser, "ffi", 1)
                                        _t1654 = 7
                                    else
                                        if match_lookahead_literal(parser, "false", 1)
                                            _t1655 = 1
                                        else
                                            if match_lookahead_literal(parser, "exists", 1)
                                                _t1656 = 2
                                            else
                                                if match_lookahead_literal(parser, "cast", 1)
                                                    _t1657 = 12
                                                else
                                                    if match_lookahead_literal(parser, "atom", 1)
                                                        _t1658 = 8
                                                    else
                                                        if match_lookahead_literal(parser, "and", 1)
                                                            _t1659 = 4
                                                        else
                                                            if match_lookahead_literal(parser, ">=", 1)
                                                                _t1660 = 10
                                                            else
                                                                if match_lookahead_literal(parser, ">", 1)
                                                                    _t1661 = 10
                                                                else
                                                                    if match_lookahead_literal(parser, "=", 1)
                                                                        _t1662 = 10
                                                                    else
                                                                        if match_lookahead_literal(parser, "<=", 1)
                                                                            _t1663 = 10
                                                                        else
                                                                            if match_lookahead_literal(parser, "<", 1)
                                                                                _t1664 = 10
                                                                            else
                                                                                if match_lookahead_literal(parser, "/", 1)
                                                                                    _t1665 = 10
                                                                                else
                                                                                    if match_lookahead_literal(parser, "-", 1)
                                                                                        _t1666 = 10
                                                                                    else
                                                                                        if match_lookahead_literal(parser, "+", 1)
                                                                                            _t1667 = 10
                                                                                        else
                                                                                            if match_lookahead_literal(parser, "*", 1)
                                                                                                _t1668 = 10
                                                                                            else
                                                                                                _t1668 = -1
                                                                                            end
                                                                                            _t1667 = _t1668
                                                                                        end
                                                                                        _t1666 = _t1667
                                                                                    end
                                                                                    _t1665 = _t1666
                                                                                end
                                                                                _t1664 = _t1665
                                                                            end
                                                                            _t1663 = _t1664
                                                                        end
                                                                        _t1662 = _t1663
                                                                    end
                                                                    _t1661 = _t1662
                                                                end
                                                                _t1660 = _t1661
                                                            end
                                                            _t1659 = _t1660
                                                        end
                                                        _t1658 = _t1659
                                                    end
                                                    _t1657 = _t1658
                                                end
                                                _t1656 = _t1657
                                            end
                                            _t1655 = _t1656
                                        end
                                        _t1654 = _t1655
                                    end
                                    _t1653 = _t1654
                                end
                                _t1652 = _t1653
                            end
                            _t1651 = _t1652
                        end
                        _t1650 = _t1651
                    end
                    _t1649 = _t1650
                end
                _t1648 = _t1649
            end
            _t1647 = _t1648
        end
        _t1646 = _t1647
    else
        _t1646 = -1
    end
    prediction888 = _t1646
    if prediction888 == 12
        _t1670 = parse_cast(parser)
        cast901 = _t1670
        _t1671 = Proto.Formula(formula_type=OneOf(:cast, cast901))
        _t1669 = _t1671
    else
        if prediction888 == 11
            _t1673 = parse_rel_atom(parser)
            rel_atom900 = _t1673
            _t1674 = Proto.Formula(formula_type=OneOf(:rel_atom, rel_atom900))
            _t1672 = _t1674
        else
            if prediction888 == 10
                _t1676 = parse_primitive(parser)
                primitive899 = _t1676
                _t1677 = Proto.Formula(formula_type=OneOf(:primitive, primitive899))
                _t1675 = _t1677
            else
                if prediction888 == 9
                    _t1679 = parse_pragma(parser)
                    pragma898 = _t1679
                    _t1680 = Proto.Formula(formula_type=OneOf(:pragma, pragma898))
                    _t1678 = _t1680
                else
                    if prediction888 == 8
                        _t1682 = parse_atom(parser)
                        atom897 = _t1682
                        _t1683 = Proto.Formula(formula_type=OneOf(:atom, atom897))
                        _t1681 = _t1683
                    else
                        if prediction888 == 7
                            _t1685 = parse_ffi(parser)
                            ffi896 = _t1685
                            _t1686 = Proto.Formula(formula_type=OneOf(:ffi, ffi896))
                            _t1684 = _t1686
                        else
                            if prediction888 == 6
                                _t1688 = parse_not(parser)
                                not895 = _t1688
                                _t1689 = Proto.Formula(formula_type=OneOf(:not, not895))
                                _t1687 = _t1689
                            else
                                if prediction888 == 5
                                    _t1691 = parse_disjunction(parser)
                                    disjunction894 = _t1691
                                    _t1692 = Proto.Formula(formula_type=OneOf(:disjunction, disjunction894))
                                    _t1690 = _t1692
                                else
                                    if prediction888 == 4
                                        _t1694 = parse_conjunction(parser)
                                        conjunction893 = _t1694
                                        _t1695 = Proto.Formula(formula_type=OneOf(:conjunction, conjunction893))
                                        _t1693 = _t1695
                                    else
                                        if prediction888 == 3
                                            _t1697 = parse_reduce(parser)
                                            reduce892 = _t1697
                                            _t1698 = Proto.Formula(formula_type=OneOf(:reduce, reduce892))
                                            _t1696 = _t1698
                                        else
                                            if prediction888 == 2
                                                _t1700 = parse_exists(parser)
                                                exists891 = _t1700
                                                _t1701 = Proto.Formula(formula_type=OneOf(:exists, exists891))
                                                _t1699 = _t1701
                                            else
                                                if prediction888 == 1
                                                    _t1703 = parse_false(parser)
                                                    false890 = _t1703
                                                    _t1704 = Proto.Formula(formula_type=OneOf(:disjunction, false890))
                                                    _t1702 = _t1704
                                                else
                                                    if prediction888 == 0
                                                        _t1706 = parse_true(parser)
                                                        true889 = _t1706
                                                        _t1707 = Proto.Formula(formula_type=OneOf(:conjunction, true889))
                                                        _t1705 = _t1707
                                                    else
                                                        throw(ParseError("Unexpected token in formula" * ": " * string(lookahead(parser, 0))))
                                                    end
                                                    _t1702 = _t1705
                                                end
                                                _t1699 = _t1702
                                            end
                                            _t1696 = _t1699
                                        end
                                        _t1693 = _t1696
                                    end
                                    _t1690 = _t1693
                                end
                                _t1687 = _t1690
                            end
                            _t1684 = _t1687
                        end
                        _t1681 = _t1684
                    end
                    _t1678 = _t1681
                end
                _t1675 = _t1678
            end
            _t1672 = _t1675
        end
        _t1669 = _t1672
    end
    result903 = _t1669
    record_span!(parser, span_start902, "Formula")
    return result903
end

function parse_true(parser::ParserState)::Proto.Conjunction
    span_start904 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "true")
    consume_literal!(parser, ")")
    _t1708 = Proto.Conjunction(args=Proto.Formula[])
    result905 = _t1708
    record_span!(parser, span_start904, "Conjunction")
    return result905
end

function parse_false(parser::ParserState)::Proto.Disjunction
    span_start906 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "false")
    consume_literal!(parser, ")")
    _t1709 = Proto.Disjunction(args=Proto.Formula[])
    result907 = _t1709
    record_span!(parser, span_start906, "Disjunction")
    return result907
end

function parse_exists(parser::ParserState)::Proto.Exists
    span_start910 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "exists")
    _t1710 = parse_bindings(parser)
    bindings908 = _t1710
    _t1711 = parse_formula(parser)
    formula909 = _t1711
    consume_literal!(parser, ")")
    _t1712 = Proto.Abstraction(vars=vcat(bindings908[1], !isnothing(bindings908[2]) ? bindings908[2] : []), value=formula909)
    _t1713 = Proto.Exists(body=_t1712)
    result911 = _t1713
    record_span!(parser, span_start910, "Exists")
    return result911
end

function parse_reduce(parser::ParserState)::Proto.Reduce
    span_start915 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "reduce")
    _t1714 = parse_abstraction(parser)
    abstraction912 = _t1714
    _t1715 = parse_abstraction(parser)
    abstraction_3913 = _t1715
    _t1716 = parse_terms(parser)
    terms914 = _t1716
    consume_literal!(parser, ")")
    _t1717 = Proto.Reduce(op=abstraction912, body=abstraction_3913, terms=terms914)
    result916 = _t1717
    record_span!(parser, span_start915, "Reduce")
    return result916
end

function parse_terms(parser::ParserState)::Vector{Proto.Term}
    consume_literal!(parser, "(")
    consume_literal!(parser, "terms")
    xs917 = Proto.Term[]
    cond918 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    while cond918
        _t1718 = parse_term(parser)
        item919 = _t1718
        push!(xs917, item919)
        cond918 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    end
    terms920 = xs917
    consume_literal!(parser, ")")
    return terms920
end

function parse_term(parser::ParserState)::Proto.Term
    span_start924 = span_start(parser)
    if match_lookahead_literal(parser, "true", 0)
        _t1719 = 1
    else
        if match_lookahead_literal(parser, "missing", 0)
            _t1720 = 1
        else
            if match_lookahead_literal(parser, "false", 0)
                _t1721 = 1
            else
                if match_lookahead_literal(parser, "(", 0)
                    _t1722 = 1
                else
                    if match_lookahead_terminal(parser, "SYMBOL", 0)
                        _t1723 = 0
                    else
                        if match_lookahead_terminal(parser, "UINT32", 0)
                            _t1724 = 1
                        else
                            if match_lookahead_terminal(parser, "UINT128", 0)
                                _t1725 = 1
                            else
                                if match_lookahead_terminal(parser, "STRING", 0)
                                    _t1726 = 1
                                else
                                    if match_lookahead_terminal(parser, "INT32", 0)
                                        _t1727 = 1
                                    else
                                        if match_lookahead_terminal(parser, "INT128", 0)
                                            _t1728 = 1
                                        else
                                            if match_lookahead_terminal(parser, "INT", 0)
                                                _t1729 = 1
                                            else
                                                if match_lookahead_terminal(parser, "FLOAT32", 0)
                                                    _t1730 = 1
                                                else
                                                    if match_lookahead_terminal(parser, "FLOAT", 0)
                                                        _t1731 = 1
                                                    else
                                                        if match_lookahead_terminal(parser, "DECIMAL", 0)
                                                            _t1732 = 1
                                                        else
                                                            _t1732 = -1
                                                        end
                                                        _t1731 = _t1732
                                                    end
                                                    _t1730 = _t1731
                                                end
                                                _t1729 = _t1730
                                            end
                                            _t1728 = _t1729
                                        end
                                        _t1727 = _t1728
                                    end
                                    _t1726 = _t1727
                                end
                                _t1725 = _t1726
                            end
                            _t1724 = _t1725
                        end
                        _t1723 = _t1724
                    end
                    _t1722 = _t1723
                end
                _t1721 = _t1722
            end
            _t1720 = _t1721
        end
        _t1719 = _t1720
    end
    prediction921 = _t1719
    if prediction921 == 1
        _t1734 = parse_value(parser)
        value923 = _t1734
        _t1735 = Proto.Term(term_type=OneOf(:constant, value923))
        _t1733 = _t1735
    else
        if prediction921 == 0
            _t1737 = parse_var(parser)
            var922 = _t1737
            _t1738 = Proto.Term(term_type=OneOf(:var, var922))
            _t1736 = _t1738
        else
            throw(ParseError("Unexpected token in term" * ": " * string(lookahead(parser, 0))))
        end
        _t1733 = _t1736
    end
    result925 = _t1733
    record_span!(parser, span_start924, "Term")
    return result925
end

function parse_var(parser::ParserState)::Proto.Var
    span_start927 = span_start(parser)
    symbol926 = consume_terminal!(parser, "SYMBOL")
    _t1739 = Proto.Var(name=symbol926)
    result928 = _t1739
    record_span!(parser, span_start927, "Var")
    return result928
end

function parse_value(parser::ParserState)::Proto.Value
    span_start942 = span_start(parser)
    if match_lookahead_literal(parser, "true", 0)
        _t1740 = 12
    else
        if match_lookahead_literal(parser, "missing", 0)
            _t1741 = 11
        else
            if match_lookahead_literal(parser, "false", 0)
                _t1742 = 12
            else
                if match_lookahead_literal(parser, "(", 0)
                    if match_lookahead_literal(parser, "datetime", 1)
                        _t1744 = 1
                    else
                        if match_lookahead_literal(parser, "date", 1)
                            _t1745 = 0
                        else
                            _t1745 = -1
                        end
                        _t1744 = _t1745
                    end
                    _t1743 = _t1744
                else
                    if match_lookahead_terminal(parser, "UINT32", 0)
                        _t1746 = 7
                    else
                        if match_lookahead_terminal(parser, "UINT128", 0)
                            _t1747 = 8
                        else
                            if match_lookahead_terminal(parser, "STRING", 0)
                                _t1748 = 2
                            else
                                if match_lookahead_terminal(parser, "INT32", 0)
                                    _t1749 = 3
                                else
                                    if match_lookahead_terminal(parser, "INT128", 0)
                                        _t1750 = 9
                                    else
                                        if match_lookahead_terminal(parser, "INT", 0)
                                            _t1751 = 4
                                        else
                                            if match_lookahead_terminal(parser, "FLOAT32", 0)
                                                _t1752 = 5
                                            else
                                                if match_lookahead_terminal(parser, "FLOAT", 0)
                                                    _t1753 = 6
                                                else
                                                    if match_lookahead_terminal(parser, "DECIMAL", 0)
                                                        _t1754 = 10
                                                    else
                                                        _t1754 = -1
                                                    end
                                                    _t1753 = _t1754
                                                end
                                                _t1752 = _t1753
                                            end
                                            _t1751 = _t1752
                                        end
                                        _t1750 = _t1751
                                    end
                                    _t1749 = _t1750
                                end
                                _t1748 = _t1749
                            end
                            _t1747 = _t1748
                        end
                        _t1746 = _t1747
                    end
                    _t1743 = _t1746
                end
                _t1742 = _t1743
            end
            _t1741 = _t1742
        end
        _t1740 = _t1741
    end
    prediction929 = _t1740
    if prediction929 == 12
        _t1756 = parse_boolean_value(parser)
        boolean_value941 = _t1756
        _t1757 = Proto.Value(value=OneOf(:boolean_value, boolean_value941))
        _t1755 = _t1757
    else
        if prediction929 == 11
            consume_literal!(parser, "missing")
            _t1759 = Proto.MissingValue()
            _t1760 = Proto.Value(value=OneOf(:missing_value, _t1759))
            _t1758 = _t1760
        else
            if prediction929 == 10
                formatted_decimal940 = consume_terminal!(parser, "DECIMAL")
                _t1762 = Proto.Value(value=OneOf(:decimal_value, formatted_decimal940))
                _t1761 = _t1762
            else
                if prediction929 == 9
                    formatted_int128939 = consume_terminal!(parser, "INT128")
                    _t1764 = Proto.Value(value=OneOf(:int128_value, formatted_int128939))
                    _t1763 = _t1764
                else
                    if prediction929 == 8
                        formatted_uint128938 = consume_terminal!(parser, "UINT128")
                        _t1766 = Proto.Value(value=OneOf(:uint128_value, formatted_uint128938))
                        _t1765 = _t1766
                    else
                        if prediction929 == 7
                            formatted_uint32937 = consume_terminal!(parser, "UINT32")
                            _t1768 = Proto.Value(value=OneOf(:uint32_value, formatted_uint32937))
                            _t1767 = _t1768
                        else
                            if prediction929 == 6
                                formatted_float936 = consume_terminal!(parser, "FLOAT")
                                _t1770 = Proto.Value(value=OneOf(:float_value, formatted_float936))
                                _t1769 = _t1770
                            else
                                if prediction929 == 5
                                    formatted_float32935 = consume_terminal!(parser, "FLOAT32")
                                    _t1772 = Proto.Value(value=OneOf(:float32_value, formatted_float32935))
                                    _t1771 = _t1772
                                else
                                    if prediction929 == 4
                                        formatted_int934 = consume_terminal!(parser, "INT")
                                        _t1774 = Proto.Value(value=OneOf(:int_value, formatted_int934))
                                        _t1773 = _t1774
                                    else
                                        if prediction929 == 3
                                            formatted_int32933 = consume_terminal!(parser, "INT32")
                                            _t1776 = Proto.Value(value=OneOf(:int32_value, formatted_int32933))
                                            _t1775 = _t1776
                                        else
                                            if prediction929 == 2
                                                formatted_string932 = consume_terminal!(parser, "STRING")
                                                _t1778 = Proto.Value(value=OneOf(:string_value, formatted_string932))
                                                _t1777 = _t1778
                                            else
                                                if prediction929 == 1
                                                    _t1780 = parse_datetime(parser)
                                                    datetime931 = _t1780
                                                    _t1781 = Proto.Value(value=OneOf(:datetime_value, datetime931))
                                                    _t1779 = _t1781
                                                else
                                                    if prediction929 == 0
                                                        _t1783 = parse_date(parser)
                                                        date930 = _t1783
                                                        _t1784 = Proto.Value(value=OneOf(:date_value, date930))
                                                        _t1782 = _t1784
                                                    else
                                                        throw(ParseError("Unexpected token in value" * ": " * string(lookahead(parser, 0))))
                                                    end
                                                    _t1779 = _t1782
                                                end
                                                _t1777 = _t1779
                                            end
                                            _t1775 = _t1777
                                        end
                                        _t1773 = _t1775
                                    end
                                    _t1771 = _t1773
                                end
                                _t1769 = _t1771
                            end
                            _t1767 = _t1769
                        end
                        _t1765 = _t1767
                    end
                    _t1763 = _t1765
                end
                _t1761 = _t1763
            end
            _t1758 = _t1761
        end
        _t1755 = _t1758
    end
    result943 = _t1755
    record_span!(parser, span_start942, "Value")
    return result943
end

function parse_date(parser::ParserState)::Proto.DateValue
    span_start947 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "date")
    formatted_int944 = consume_terminal!(parser, "INT")
    formatted_int_3945 = consume_terminal!(parser, "INT")
    formatted_int_4946 = consume_terminal!(parser, "INT")
    consume_literal!(parser, ")")
    _t1785 = Proto.DateValue(year=Int32(formatted_int944), month=Int32(formatted_int_3945), day=Int32(formatted_int_4946))
    result948 = _t1785
    record_span!(parser, span_start947, "DateValue")
    return result948
end

function parse_datetime(parser::ParserState)::Proto.DateTimeValue
    span_start956 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "datetime")
    formatted_int949 = consume_terminal!(parser, "INT")
    formatted_int_3950 = consume_terminal!(parser, "INT")
    formatted_int_4951 = consume_terminal!(parser, "INT")
    formatted_int_5952 = consume_terminal!(parser, "INT")
    formatted_int_6953 = consume_terminal!(parser, "INT")
    formatted_int_7954 = consume_terminal!(parser, "INT")
    if match_lookahead_terminal(parser, "INT", 0)
        _t1786 = consume_terminal!(parser, "INT")
    else
        _t1786 = nothing
    end
    formatted_int_8955 = _t1786
    consume_literal!(parser, ")")
    _t1787 = Proto.DateTimeValue(year=Int32(formatted_int949), month=Int32(formatted_int_3950), day=Int32(formatted_int_4951), hour=Int32(formatted_int_5952), minute=Int32(formatted_int_6953), second=Int32(formatted_int_7954), microsecond=Int32((!isnothing(formatted_int_8955) ? formatted_int_8955 : 0)))
    result957 = _t1787
    record_span!(parser, span_start956, "DateTimeValue")
    return result957
end

function parse_conjunction(parser::ParserState)::Proto.Conjunction
    span_start962 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "and")
    xs958 = Proto.Formula[]
    cond959 = match_lookahead_literal(parser, "(", 0)
    while cond959
        _t1788 = parse_formula(parser)
        item960 = _t1788
        push!(xs958, item960)
        cond959 = match_lookahead_literal(parser, "(", 0)
    end
    formulas961 = xs958
    consume_literal!(parser, ")")
    _t1789 = Proto.Conjunction(args=formulas961)
    result963 = _t1789
    record_span!(parser, span_start962, "Conjunction")
    return result963
end

function parse_disjunction(parser::ParserState)::Proto.Disjunction
    span_start968 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "or")
    xs964 = Proto.Formula[]
    cond965 = match_lookahead_literal(parser, "(", 0)
    while cond965
        _t1790 = parse_formula(parser)
        item966 = _t1790
        push!(xs964, item966)
        cond965 = match_lookahead_literal(parser, "(", 0)
    end
    formulas967 = xs964
    consume_literal!(parser, ")")
    _t1791 = Proto.Disjunction(args=formulas967)
    result969 = _t1791
    record_span!(parser, span_start968, "Disjunction")
    return result969
end

function parse_not(parser::ParserState)::Proto.Not
    span_start971 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "not")
    _t1792 = parse_formula(parser)
    formula970 = _t1792
    consume_literal!(parser, ")")
    _t1793 = Proto.Not(arg=formula970)
    result972 = _t1793
    record_span!(parser, span_start971, "Not")
    return result972
end

function parse_ffi(parser::ParserState)::Proto.FFI
    span_start976 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "ffi")
    _t1794 = parse_name(parser)
    name973 = _t1794
    _t1795 = parse_ffi_args(parser)
    ffi_args974 = _t1795
    _t1796 = parse_terms(parser)
    terms975 = _t1796
    consume_literal!(parser, ")")
    _t1797 = Proto.FFI(name=name973, args=ffi_args974, terms=terms975)
    result977 = _t1797
    record_span!(parser, span_start976, "FFI")
    return result977
end

function parse_name(parser::ParserState)::String
    consume_literal!(parser, ":")
    symbol978 = consume_terminal!(parser, "SYMBOL")
    return symbol978
end

function parse_ffi_args(parser::ParserState)::Vector{Proto.Abstraction}
    consume_literal!(parser, "(")
    consume_literal!(parser, "args")
    xs979 = Proto.Abstraction[]
    cond980 = match_lookahead_literal(parser, "(", 0)
    while cond980
        _t1798 = parse_abstraction(parser)
        item981 = _t1798
        push!(xs979, item981)
        cond980 = match_lookahead_literal(parser, "(", 0)
    end
    abstractions982 = xs979
    consume_literal!(parser, ")")
    return abstractions982
end

function parse_atom(parser::ParserState)::Proto.Atom
    span_start988 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "atom")
    _t1799 = parse_relation_id(parser)
    relation_id983 = _t1799
    xs984 = Proto.Term[]
    cond985 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    while cond985
        _t1800 = parse_term(parser)
        item986 = _t1800
        push!(xs984, item986)
        cond985 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    end
    terms987 = xs984
    consume_literal!(parser, ")")
    _t1801 = Proto.Atom(name=relation_id983, terms=terms987)
    result989 = _t1801
    record_span!(parser, span_start988, "Atom")
    return result989
end

function parse_pragma(parser::ParserState)::Proto.Pragma
    span_start995 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "pragma")
    _t1802 = parse_name(parser)
    name990 = _t1802
    xs991 = Proto.Term[]
    cond992 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    while cond992
        _t1803 = parse_term(parser)
        item993 = _t1803
        push!(xs991, item993)
        cond992 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    end
    terms994 = xs991
    consume_literal!(parser, ")")
    _t1804 = Proto.Pragma(name=name990, terms=terms994)
    result996 = _t1804
    record_span!(parser, span_start995, "Pragma")
    return result996
end

function parse_primitive(parser::ParserState)::Proto.Primitive
    span_start1012 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "primitive", 1)
            _t1806 = 9
        else
            if match_lookahead_literal(parser, ">=", 1)
                _t1807 = 4
            else
                if match_lookahead_literal(parser, ">", 1)
                    _t1808 = 3
                else
                    if match_lookahead_literal(parser, "=", 1)
                        _t1809 = 0
                    else
                        if match_lookahead_literal(parser, "<=", 1)
                            _t1810 = 2
                        else
                            if match_lookahead_literal(parser, "<", 1)
                                _t1811 = 1
                            else
                                if match_lookahead_literal(parser, "/", 1)
                                    _t1812 = 8
                                else
                                    if match_lookahead_literal(parser, "-", 1)
                                        _t1813 = 6
                                    else
                                        if match_lookahead_literal(parser, "+", 1)
                                            _t1814 = 5
                                        else
                                            if match_lookahead_literal(parser, "*", 1)
                                                _t1815 = 7
                                            else
                                                _t1815 = -1
                                            end
                                            _t1814 = _t1815
                                        end
                                        _t1813 = _t1814
                                    end
                                    _t1812 = _t1813
                                end
                                _t1811 = _t1812
                            end
                            _t1810 = _t1811
                        end
                        _t1809 = _t1810
                    end
                    _t1808 = _t1809
                end
                _t1807 = _t1808
            end
            _t1806 = _t1807
        end
        _t1805 = _t1806
    else
        _t1805 = -1
    end
    prediction997 = _t1805
    if prediction997 == 9
        consume_literal!(parser, "(")
        consume_literal!(parser, "primitive")
        _t1817 = parse_name(parser)
        name1007 = _t1817
        xs1008 = Proto.RelTerm[]
        cond1009 = ((((((((((((((match_lookahead_literal(parser, "#", 0) || match_lookahead_literal(parser, "(", 0)) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
        while cond1009
            _t1818 = parse_rel_term(parser)
            item1010 = _t1818
            push!(xs1008, item1010)
            cond1009 = ((((((((((((((match_lookahead_literal(parser, "#", 0) || match_lookahead_literal(parser, "(", 0)) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
        end
        rel_terms1011 = xs1008
        consume_literal!(parser, ")")
        _t1819 = Proto.Primitive(name=name1007, terms=rel_terms1011)
        _t1816 = _t1819
    else
        if prediction997 == 8
            _t1821 = parse_divide(parser)
            divide1006 = _t1821
            _t1820 = divide1006
        else
            if prediction997 == 7
                _t1823 = parse_multiply(parser)
                multiply1005 = _t1823
                _t1822 = multiply1005
            else
                if prediction997 == 6
                    _t1825 = parse_minus(parser)
                    minus1004 = _t1825
                    _t1824 = minus1004
                else
                    if prediction997 == 5
                        _t1827 = parse_add(parser)
                        add1003 = _t1827
                        _t1826 = add1003
                    else
                        if prediction997 == 4
                            _t1829 = parse_gt_eq(parser)
                            gt_eq1002 = _t1829
                            _t1828 = gt_eq1002
                        else
                            if prediction997 == 3
                                _t1831 = parse_gt(parser)
                                gt1001 = _t1831
                                _t1830 = gt1001
                            else
                                if prediction997 == 2
                                    _t1833 = parse_lt_eq(parser)
                                    lt_eq1000 = _t1833
                                    _t1832 = lt_eq1000
                                else
                                    if prediction997 == 1
                                        _t1835 = parse_lt(parser)
                                        lt999 = _t1835
                                        _t1834 = lt999
                                    else
                                        if prediction997 == 0
                                            _t1837 = parse_eq(parser)
                                            eq998 = _t1837
                                            _t1836 = eq998
                                        else
                                            throw(ParseError("Unexpected token in primitive" * ": " * string(lookahead(parser, 0))))
                                        end
                                        _t1834 = _t1836
                                    end
                                    _t1832 = _t1834
                                end
                                _t1830 = _t1832
                            end
                            _t1828 = _t1830
                        end
                        _t1826 = _t1828
                    end
                    _t1824 = _t1826
                end
                _t1822 = _t1824
            end
            _t1820 = _t1822
        end
        _t1816 = _t1820
    end
    result1013 = _t1816
    record_span!(parser, span_start1012, "Primitive")
    return result1013
end

function parse_eq(parser::ParserState)::Proto.Primitive
    span_start1016 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "=")
    _t1838 = parse_term(parser)
    term1014 = _t1838
    _t1839 = parse_term(parser)
    term_31015 = _t1839
    consume_literal!(parser, ")")
    _t1840 = Proto.RelTerm(rel_term_type=OneOf(:term, term1014))
    _t1841 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31015))
    _t1842 = Proto.Primitive(name="rel_primitive_eq", terms=Proto.RelTerm[_t1840, _t1841])
    result1017 = _t1842
    record_span!(parser, span_start1016, "Primitive")
    return result1017
end

function parse_lt(parser::ParserState)::Proto.Primitive
    span_start1020 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "<")
    _t1843 = parse_term(parser)
    term1018 = _t1843
    _t1844 = parse_term(parser)
    term_31019 = _t1844
    consume_literal!(parser, ")")
    _t1845 = Proto.RelTerm(rel_term_type=OneOf(:term, term1018))
    _t1846 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31019))
    _t1847 = Proto.Primitive(name="rel_primitive_lt_monotype", terms=Proto.RelTerm[_t1845, _t1846])
    result1021 = _t1847
    record_span!(parser, span_start1020, "Primitive")
    return result1021
end

function parse_lt_eq(parser::ParserState)::Proto.Primitive
    span_start1024 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "<=")
    _t1848 = parse_term(parser)
    term1022 = _t1848
    _t1849 = parse_term(parser)
    term_31023 = _t1849
    consume_literal!(parser, ")")
    _t1850 = Proto.RelTerm(rel_term_type=OneOf(:term, term1022))
    _t1851 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31023))
    _t1852 = Proto.Primitive(name="rel_primitive_lt_eq_monotype", terms=Proto.RelTerm[_t1850, _t1851])
    result1025 = _t1852
    record_span!(parser, span_start1024, "Primitive")
    return result1025
end

function parse_gt(parser::ParserState)::Proto.Primitive
    span_start1028 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, ">")
    _t1853 = parse_term(parser)
    term1026 = _t1853
    _t1854 = parse_term(parser)
    term_31027 = _t1854
    consume_literal!(parser, ")")
    _t1855 = Proto.RelTerm(rel_term_type=OneOf(:term, term1026))
    _t1856 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31027))
    _t1857 = Proto.Primitive(name="rel_primitive_gt_monotype", terms=Proto.RelTerm[_t1855, _t1856])
    result1029 = _t1857
    record_span!(parser, span_start1028, "Primitive")
    return result1029
end

function parse_gt_eq(parser::ParserState)::Proto.Primitive
    span_start1032 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, ">=")
    _t1858 = parse_term(parser)
    term1030 = _t1858
    _t1859 = parse_term(parser)
    term_31031 = _t1859
    consume_literal!(parser, ")")
    _t1860 = Proto.RelTerm(rel_term_type=OneOf(:term, term1030))
    _t1861 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31031))
    _t1862 = Proto.Primitive(name="rel_primitive_gt_eq_monotype", terms=Proto.RelTerm[_t1860, _t1861])
    result1033 = _t1862
    record_span!(parser, span_start1032, "Primitive")
    return result1033
end

function parse_add(parser::ParserState)::Proto.Primitive
    span_start1037 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "+")
    _t1863 = parse_term(parser)
    term1034 = _t1863
    _t1864 = parse_term(parser)
    term_31035 = _t1864
    _t1865 = parse_term(parser)
    term_41036 = _t1865
    consume_literal!(parser, ")")
    _t1866 = Proto.RelTerm(rel_term_type=OneOf(:term, term1034))
    _t1867 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31035))
    _t1868 = Proto.RelTerm(rel_term_type=OneOf(:term, term_41036))
    _t1869 = Proto.Primitive(name="rel_primitive_add_monotype", terms=Proto.RelTerm[_t1866, _t1867, _t1868])
    result1038 = _t1869
    record_span!(parser, span_start1037, "Primitive")
    return result1038
end

function parse_minus(parser::ParserState)::Proto.Primitive
    span_start1042 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "-")
    _t1870 = parse_term(parser)
    term1039 = _t1870
    _t1871 = parse_term(parser)
    term_31040 = _t1871
    _t1872 = parse_term(parser)
    term_41041 = _t1872
    consume_literal!(parser, ")")
    _t1873 = Proto.RelTerm(rel_term_type=OneOf(:term, term1039))
    _t1874 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31040))
    _t1875 = Proto.RelTerm(rel_term_type=OneOf(:term, term_41041))
    _t1876 = Proto.Primitive(name="rel_primitive_subtract_monotype", terms=Proto.RelTerm[_t1873, _t1874, _t1875])
    result1043 = _t1876
    record_span!(parser, span_start1042, "Primitive")
    return result1043
end

function parse_multiply(parser::ParserState)::Proto.Primitive
    span_start1047 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "*")
    _t1877 = parse_term(parser)
    term1044 = _t1877
    _t1878 = parse_term(parser)
    term_31045 = _t1878
    _t1879 = parse_term(parser)
    term_41046 = _t1879
    consume_literal!(parser, ")")
    _t1880 = Proto.RelTerm(rel_term_type=OneOf(:term, term1044))
    _t1881 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31045))
    _t1882 = Proto.RelTerm(rel_term_type=OneOf(:term, term_41046))
    _t1883 = Proto.Primitive(name="rel_primitive_multiply_monotype", terms=Proto.RelTerm[_t1880, _t1881, _t1882])
    result1048 = _t1883
    record_span!(parser, span_start1047, "Primitive")
    return result1048
end

function parse_divide(parser::ParserState)::Proto.Primitive
    span_start1052 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "/")
    _t1884 = parse_term(parser)
    term1049 = _t1884
    _t1885 = parse_term(parser)
    term_31050 = _t1885
    _t1886 = parse_term(parser)
    term_41051 = _t1886
    consume_literal!(parser, ")")
    _t1887 = Proto.RelTerm(rel_term_type=OneOf(:term, term1049))
    _t1888 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31050))
    _t1889 = Proto.RelTerm(rel_term_type=OneOf(:term, term_41051))
    _t1890 = Proto.Primitive(name="rel_primitive_divide_monotype", terms=Proto.RelTerm[_t1887, _t1888, _t1889])
    result1053 = _t1890
    record_span!(parser, span_start1052, "Primitive")
    return result1053
end

function parse_rel_term(parser::ParserState)::Proto.RelTerm
    span_start1057 = span_start(parser)
    if match_lookahead_literal(parser, "true", 0)
        _t1891 = 1
    else
        if match_lookahead_literal(parser, "missing", 0)
            _t1892 = 1
        else
            if match_lookahead_literal(parser, "false", 0)
                _t1893 = 1
            else
                if match_lookahead_literal(parser, "(", 0)
                    _t1894 = 1
                else
                    if match_lookahead_literal(parser, "#", 0)
                        _t1895 = 0
                    else
                        if match_lookahead_terminal(parser, "SYMBOL", 0)
                            _t1896 = 1
                        else
                            if match_lookahead_terminal(parser, "UINT32", 0)
                                _t1897 = 1
                            else
                                if match_lookahead_terminal(parser, "UINT128", 0)
                                    _t1898 = 1
                                else
                                    if match_lookahead_terminal(parser, "STRING", 0)
                                        _t1899 = 1
                                    else
                                        if match_lookahead_terminal(parser, "INT32", 0)
                                            _t1900 = 1
                                        else
                                            if match_lookahead_terminal(parser, "INT128", 0)
                                                _t1901 = 1
                                            else
                                                if match_lookahead_terminal(parser, "INT", 0)
                                                    _t1902 = 1
                                                else
                                                    if match_lookahead_terminal(parser, "FLOAT32", 0)
                                                        _t1903 = 1
                                                    else
                                                        if match_lookahead_terminal(parser, "FLOAT", 0)
                                                            _t1904 = 1
                                                        else
                                                            if match_lookahead_terminal(parser, "DECIMAL", 0)
                                                                _t1905 = 1
                                                            else
                                                                _t1905 = -1
                                                            end
                                                            _t1904 = _t1905
                                                        end
                                                        _t1903 = _t1904
                                                    end
                                                    _t1902 = _t1903
                                                end
                                                _t1901 = _t1902
                                            end
                                            _t1900 = _t1901
                                        end
                                        _t1899 = _t1900
                                    end
                                    _t1898 = _t1899
                                end
                                _t1897 = _t1898
                            end
                            _t1896 = _t1897
                        end
                        _t1895 = _t1896
                    end
                    _t1894 = _t1895
                end
                _t1893 = _t1894
            end
            _t1892 = _t1893
        end
        _t1891 = _t1892
    end
    prediction1054 = _t1891
    if prediction1054 == 1
        _t1907 = parse_term(parser)
        term1056 = _t1907
        _t1908 = Proto.RelTerm(rel_term_type=OneOf(:term, term1056))
        _t1906 = _t1908
    else
        if prediction1054 == 0
            _t1910 = parse_specialized_value(parser)
            specialized_value1055 = _t1910
            _t1911 = Proto.RelTerm(rel_term_type=OneOf(:specialized_value, specialized_value1055))
            _t1909 = _t1911
        else
            throw(ParseError("Unexpected token in rel_term" * ": " * string(lookahead(parser, 0))))
        end
        _t1906 = _t1909
    end
    result1058 = _t1906
    record_span!(parser, span_start1057, "RelTerm")
    return result1058
end

function parse_specialized_value(parser::ParserState)::Proto.Value
    span_start1060 = span_start(parser)
    consume_literal!(parser, "#")
    _t1912 = parse_raw_value(parser)
    raw_value1059 = _t1912
    result1061 = raw_value1059
    record_span!(parser, span_start1060, "Value")
    return result1061
end

function parse_rel_atom(parser::ParserState)::Proto.RelAtom
    span_start1067 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "relatom")
    _t1913 = parse_name(parser)
    name1062 = _t1913
    xs1063 = Proto.RelTerm[]
    cond1064 = ((((((((((((((match_lookahead_literal(parser, "#", 0) || match_lookahead_literal(parser, "(", 0)) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    while cond1064
        _t1914 = parse_rel_term(parser)
        item1065 = _t1914
        push!(xs1063, item1065)
        cond1064 = ((((((((((((((match_lookahead_literal(parser, "#", 0) || match_lookahead_literal(parser, "(", 0)) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    end
    rel_terms1066 = xs1063
    consume_literal!(parser, ")")
    _t1915 = Proto.RelAtom(name=name1062, terms=rel_terms1066)
    result1068 = _t1915
    record_span!(parser, span_start1067, "RelAtom")
    return result1068
end

function parse_cast(parser::ParserState)::Proto.Cast
    span_start1071 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "cast")
    _t1916 = parse_term(parser)
    term1069 = _t1916
    _t1917 = parse_term(parser)
    term_31070 = _t1917
    consume_literal!(parser, ")")
    _t1918 = Proto.Cast(input=term1069, result=term_31070)
    result1072 = _t1918
    record_span!(parser, span_start1071, "Cast")
    return result1072
end

function parse_attrs(parser::ParserState)::Vector{Proto.Attribute}
    consume_literal!(parser, "(")
    consume_literal!(parser, "attrs")
    xs1073 = Proto.Attribute[]
    cond1074 = match_lookahead_literal(parser, "(", 0)
    while cond1074
        _t1919 = parse_attribute(parser)
        item1075 = _t1919
        push!(xs1073, item1075)
        cond1074 = match_lookahead_literal(parser, "(", 0)
    end
    attributes1076 = xs1073
    consume_literal!(parser, ")")
    return attributes1076
end

function parse_attribute(parser::ParserState)::Proto.Attribute
    span_start1082 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "attribute")
    _t1920 = parse_name(parser)
    name1077 = _t1920
    xs1078 = Proto.Value[]
    cond1079 = ((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0))
    while cond1079
        _t1921 = parse_raw_value(parser)
        item1080 = _t1921
        push!(xs1078, item1080)
        cond1079 = ((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0))
    end
    raw_values1081 = xs1078
    consume_literal!(parser, ")")
    _t1922 = Proto.Attribute(name=name1077, args=raw_values1081)
    result1083 = _t1922
    record_span!(parser, span_start1082, "Attribute")
    return result1083
end

function parse_algorithm(parser::ParserState)::Proto.Algorithm
    span_start1090 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "algorithm")
    xs1084 = Proto.RelationId[]
    cond1085 = (match_lookahead_literal(parser, ":", 0) || match_lookahead_terminal(parser, "UINT128", 0))
    while cond1085
        _t1923 = parse_relation_id(parser)
        item1086 = _t1923
        push!(xs1084, item1086)
        cond1085 = (match_lookahead_literal(parser, ":", 0) || match_lookahead_terminal(parser, "UINT128", 0))
    end
    relation_ids1087 = xs1084
    _t1924 = parse_script(parser)
    script1088 = _t1924
    if match_lookahead_literal(parser, "(", 0)
        _t1926 = parse_attrs(parser)
        _t1925 = _t1926
    else
        _t1925 = nothing
    end
    attrs1089 = _t1925
    consume_literal!(parser, ")")
    _t1927 = Proto.Algorithm(var"#global"=relation_ids1087, body=script1088, attrs=(!isnothing(attrs1089) ? attrs1089 : Proto.Attribute[]))
    result1091 = _t1927
    record_span!(parser, span_start1090, "Algorithm")
    return result1091
end

function parse_script(parser::ParserState)::Proto.Script
    span_start1096 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "script")
    xs1092 = Proto.Construct[]
    cond1093 = match_lookahead_literal(parser, "(", 0)
    while cond1093
        _t1928 = parse_construct(parser)
        item1094 = _t1928
        push!(xs1092, item1094)
        cond1093 = match_lookahead_literal(parser, "(", 0)
    end
    constructs1095 = xs1092
    consume_literal!(parser, ")")
    _t1929 = Proto.Script(constructs=constructs1095)
    result1097 = _t1929
    record_span!(parser, span_start1096, "Script")
    return result1097
end

function parse_construct(parser::ParserState)::Proto.Construct
    span_start1101 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "upsert", 1)
            _t1931 = 1
        else
            if match_lookahead_literal(parser, "monus", 1)
                _t1932 = 1
            else
                if match_lookahead_literal(parser, "monoid", 1)
                    _t1933 = 1
                else
                    if match_lookahead_literal(parser, "loop", 1)
                        _t1934 = 0
                    else
                        if match_lookahead_literal(parser, "break", 1)
                            _t1935 = 1
                        else
                            if match_lookahead_literal(parser, "assign", 1)
                                _t1936 = 1
                            else
                                _t1936 = -1
                            end
                            _t1935 = _t1936
                        end
                        _t1934 = _t1935
                    end
                    _t1933 = _t1934
                end
                _t1932 = _t1933
            end
            _t1931 = _t1932
        end
        _t1930 = _t1931
    else
        _t1930 = -1
    end
    prediction1098 = _t1930
    if prediction1098 == 1
        _t1938 = parse_instruction(parser)
        instruction1100 = _t1938
        _t1939 = Proto.Construct(construct_type=OneOf(:instruction, instruction1100))
        _t1937 = _t1939
    else
        if prediction1098 == 0
            _t1941 = parse_loop(parser)
            loop1099 = _t1941
            _t1942 = Proto.Construct(construct_type=OneOf(:loop, loop1099))
            _t1940 = _t1942
        else
            throw(ParseError("Unexpected token in construct" * ": " * string(lookahead(parser, 0))))
        end
        _t1937 = _t1940
    end
    result1102 = _t1937
    record_span!(parser, span_start1101, "Construct")
    return result1102
end

function parse_loop(parser::ParserState)::Proto.Loop
    span_start1106 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "loop")
    _t1943 = parse_init(parser)
    init1103 = _t1943
    _t1944 = parse_script(parser)
    script1104 = _t1944
    if match_lookahead_literal(parser, "(", 0)
        _t1946 = parse_attrs(parser)
        _t1945 = _t1946
    else
        _t1945 = nothing
    end
    attrs1105 = _t1945
    consume_literal!(parser, ")")
    _t1947 = Proto.Loop(init=init1103, body=script1104, attrs=(!isnothing(attrs1105) ? attrs1105 : Proto.Attribute[]))
    result1107 = _t1947
    record_span!(parser, span_start1106, "Loop")
    return result1107
end

function parse_init(parser::ParserState)::Vector{Proto.Instruction}
    consume_literal!(parser, "(")
    consume_literal!(parser, "init")
    xs1108 = Proto.Instruction[]
    cond1109 = match_lookahead_literal(parser, "(", 0)
    while cond1109
        _t1948 = parse_instruction(parser)
        item1110 = _t1948
        push!(xs1108, item1110)
        cond1109 = match_lookahead_literal(parser, "(", 0)
    end
    instructions1111 = xs1108
    consume_literal!(parser, ")")
    return instructions1111
end

function parse_instruction(parser::ParserState)::Proto.Instruction
    span_start1118 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "upsert", 1)
            _t1950 = 1
        else
            if match_lookahead_literal(parser, "monus", 1)
                _t1951 = 4
            else
                if match_lookahead_literal(parser, "monoid", 1)
                    _t1952 = 3
                else
                    if match_lookahead_literal(parser, "break", 1)
                        _t1953 = 2
                    else
                        if match_lookahead_literal(parser, "assign", 1)
                            _t1954 = 0
                        else
                            _t1954 = -1
                        end
                        _t1953 = _t1954
                    end
                    _t1952 = _t1953
                end
                _t1951 = _t1952
            end
            _t1950 = _t1951
        end
        _t1949 = _t1950
    else
        _t1949 = -1
    end
    prediction1112 = _t1949
    if prediction1112 == 4
        _t1956 = parse_monus_def(parser)
        monus_def1117 = _t1956
        _t1957 = Proto.Instruction(instr_type=OneOf(:monus_def, monus_def1117))
        _t1955 = _t1957
    else
        if prediction1112 == 3
            _t1959 = parse_monoid_def(parser)
            monoid_def1116 = _t1959
            _t1960 = Proto.Instruction(instr_type=OneOf(:monoid_def, monoid_def1116))
            _t1958 = _t1960
        else
            if prediction1112 == 2
                _t1962 = parse_break(parser)
                break1115 = _t1962
                _t1963 = Proto.Instruction(instr_type=OneOf(:var"#break", break1115))
                _t1961 = _t1963
            else
                if prediction1112 == 1
                    _t1965 = parse_upsert(parser)
                    upsert1114 = _t1965
                    _t1966 = Proto.Instruction(instr_type=OneOf(:upsert, upsert1114))
                    _t1964 = _t1966
                else
                    if prediction1112 == 0
                        _t1968 = parse_assign(parser)
                        assign1113 = _t1968
                        _t1969 = Proto.Instruction(instr_type=OneOf(:assign, assign1113))
                        _t1967 = _t1969
                    else
                        throw(ParseError("Unexpected token in instruction" * ": " * string(lookahead(parser, 0))))
                    end
                    _t1964 = _t1967
                end
                _t1961 = _t1964
            end
            _t1958 = _t1961
        end
        _t1955 = _t1958
    end
    result1119 = _t1955
    record_span!(parser, span_start1118, "Instruction")
    return result1119
end

function parse_assign(parser::ParserState)::Proto.Assign
    span_start1123 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "assign")
    _t1970 = parse_relation_id(parser)
    relation_id1120 = _t1970
    _t1971 = parse_abstraction(parser)
    abstraction1121 = _t1971
    if match_lookahead_literal(parser, "(", 0)
        _t1973 = parse_attrs(parser)
        _t1972 = _t1973
    else
        _t1972 = nothing
    end
    attrs1122 = _t1972
    consume_literal!(parser, ")")
    _t1974 = Proto.Assign(name=relation_id1120, body=abstraction1121, attrs=(!isnothing(attrs1122) ? attrs1122 : Proto.Attribute[]))
    result1124 = _t1974
    record_span!(parser, span_start1123, "Assign")
    return result1124
end

function parse_upsert(parser::ParserState)::Proto.Upsert
    span_start1128 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "upsert")
    _t1975 = parse_relation_id(parser)
    relation_id1125 = _t1975
    _t1976 = parse_abstraction_with_arity(parser)
    abstraction_with_arity1126 = _t1976
    if match_lookahead_literal(parser, "(", 0)
        _t1978 = parse_attrs(parser)
        _t1977 = _t1978
    else
        _t1977 = nothing
    end
    attrs1127 = _t1977
    consume_literal!(parser, ")")
    _t1979 = Proto.Upsert(name=relation_id1125, body=abstraction_with_arity1126[1], attrs=(!isnothing(attrs1127) ? attrs1127 : Proto.Attribute[]), value_arity=abstraction_with_arity1126[2])
    result1129 = _t1979
    record_span!(parser, span_start1128, "Upsert")
    return result1129
end

function parse_abstraction_with_arity(parser::ParserState)::Tuple{Proto.Abstraction, Int64}
    consume_literal!(parser, "(")
    _t1980 = parse_bindings(parser)
    bindings1130 = _t1980
    _t1981 = parse_formula(parser)
    formula1131 = _t1981
    consume_literal!(parser, ")")
    _t1982 = Proto.Abstraction(vars=vcat(bindings1130[1], !isnothing(bindings1130[2]) ? bindings1130[2] : []), value=formula1131)
    return (_t1982, length(bindings1130[2]),)
end

function parse_break(parser::ParserState)::Proto.Break
    span_start1135 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "break")
    _t1983 = parse_relation_id(parser)
    relation_id1132 = _t1983
    _t1984 = parse_abstraction(parser)
    abstraction1133 = _t1984
    if match_lookahead_literal(parser, "(", 0)
        _t1986 = parse_attrs(parser)
        _t1985 = _t1986
    else
        _t1985 = nothing
    end
    attrs1134 = _t1985
    consume_literal!(parser, ")")
    _t1987 = Proto.Break(name=relation_id1132, body=abstraction1133, attrs=(!isnothing(attrs1134) ? attrs1134 : Proto.Attribute[]))
    result1136 = _t1987
    record_span!(parser, span_start1135, "Break")
    return result1136
end

function parse_monoid_def(parser::ParserState)::Proto.MonoidDef
    span_start1141 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "monoid")
    _t1988 = parse_monoid(parser)
    monoid1137 = _t1988
    _t1989 = parse_relation_id(parser)
    relation_id1138 = _t1989
    _t1990 = parse_abstraction_with_arity(parser)
    abstraction_with_arity1139 = _t1990
    if match_lookahead_literal(parser, "(", 0)
        _t1992 = parse_attrs(parser)
        _t1991 = _t1992
    else
        _t1991 = nothing
    end
    attrs1140 = _t1991
    consume_literal!(parser, ")")
    _t1993 = Proto.MonoidDef(monoid=monoid1137, name=relation_id1138, body=abstraction_with_arity1139[1], attrs=(!isnothing(attrs1140) ? attrs1140 : Proto.Attribute[]), value_arity=abstraction_with_arity1139[2])
    result1142 = _t1993
    record_span!(parser, span_start1141, "MonoidDef")
    return result1142
end

function parse_monoid(parser::ParserState)::Proto.Monoid
    span_start1148 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "sum", 1)
            _t1995 = 3
        else
            if match_lookahead_literal(parser, "or", 1)
                _t1996 = 0
            else
                if match_lookahead_literal(parser, "min", 1)
                    _t1997 = 1
                else
                    if match_lookahead_literal(parser, "max", 1)
                        _t1998 = 2
                    else
                        _t1998 = -1
                    end
                    _t1997 = _t1998
                end
                _t1996 = _t1997
            end
            _t1995 = _t1996
        end
        _t1994 = _t1995
    else
        _t1994 = -1
    end
    prediction1143 = _t1994
    if prediction1143 == 3
        _t2000 = parse_sum_monoid(parser)
        sum_monoid1147 = _t2000
        _t2001 = Proto.Monoid(value=OneOf(:sum_monoid, sum_monoid1147))
        _t1999 = _t2001
    else
        if prediction1143 == 2
            _t2003 = parse_max_monoid(parser)
            max_monoid1146 = _t2003
            _t2004 = Proto.Monoid(value=OneOf(:max_monoid, max_monoid1146))
            _t2002 = _t2004
        else
            if prediction1143 == 1
                _t2006 = parse_min_monoid(parser)
                min_monoid1145 = _t2006
                _t2007 = Proto.Monoid(value=OneOf(:min_monoid, min_monoid1145))
                _t2005 = _t2007
            else
                if prediction1143 == 0
                    _t2009 = parse_or_monoid(parser)
                    or_monoid1144 = _t2009
                    _t2010 = Proto.Monoid(value=OneOf(:or_monoid, or_monoid1144))
                    _t2008 = _t2010
                else
                    throw(ParseError("Unexpected token in monoid" * ": " * string(lookahead(parser, 0))))
                end
                _t2005 = _t2008
            end
            _t2002 = _t2005
        end
        _t1999 = _t2002
    end
    result1149 = _t1999
    record_span!(parser, span_start1148, "Monoid")
    return result1149
end

function parse_or_monoid(parser::ParserState)::Proto.OrMonoid
    span_start1150 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "or")
    consume_literal!(parser, ")")
    _t2011 = Proto.OrMonoid()
    result1151 = _t2011
    record_span!(parser, span_start1150, "OrMonoid")
    return result1151
end

function parse_min_monoid(parser::ParserState)::Proto.MinMonoid
    span_start1153 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "min")
    _t2012 = parse_type(parser)
    type1152 = _t2012
    consume_literal!(parser, ")")
    _t2013 = Proto.MinMonoid(var"#type"=type1152)
    result1154 = _t2013
    record_span!(parser, span_start1153, "MinMonoid")
    return result1154
end

function parse_max_monoid(parser::ParserState)::Proto.MaxMonoid
    span_start1156 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "max")
    _t2014 = parse_type(parser)
    type1155 = _t2014
    consume_literal!(parser, ")")
    _t2015 = Proto.MaxMonoid(var"#type"=type1155)
    result1157 = _t2015
    record_span!(parser, span_start1156, "MaxMonoid")
    return result1157
end

function parse_sum_monoid(parser::ParserState)::Proto.SumMonoid
    span_start1159 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "sum")
    _t2016 = parse_type(parser)
    type1158 = _t2016
    consume_literal!(parser, ")")
    _t2017 = Proto.SumMonoid(var"#type"=type1158)
    result1160 = _t2017
    record_span!(parser, span_start1159, "SumMonoid")
    return result1160
end

function parse_monus_def(parser::ParserState)::Proto.MonusDef
    span_start1165 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "monus")
    _t2018 = parse_monoid(parser)
    monoid1161 = _t2018
    _t2019 = parse_relation_id(parser)
    relation_id1162 = _t2019
    _t2020 = parse_abstraction_with_arity(parser)
    abstraction_with_arity1163 = _t2020
    if match_lookahead_literal(parser, "(", 0)
        _t2022 = parse_attrs(parser)
        _t2021 = _t2022
    else
        _t2021 = nothing
    end
    attrs1164 = _t2021
    consume_literal!(parser, ")")
    _t2023 = Proto.MonusDef(monoid=monoid1161, name=relation_id1162, body=abstraction_with_arity1163[1], attrs=(!isnothing(attrs1164) ? attrs1164 : Proto.Attribute[]), value_arity=abstraction_with_arity1163[2])
    result1166 = _t2023
    record_span!(parser, span_start1165, "MonusDef")
    return result1166
end

function parse_constraint(parser::ParserState)::Proto.Constraint
    span_start1171 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "functional_dependency")
    _t2024 = parse_relation_id(parser)
    relation_id1167 = _t2024
    _t2025 = parse_abstraction(parser)
    abstraction1168 = _t2025
    _t2026 = parse_functional_dependency_keys(parser)
    functional_dependency_keys1169 = _t2026
    _t2027 = parse_functional_dependency_values(parser)
    functional_dependency_values1170 = _t2027
    consume_literal!(parser, ")")
    _t2028 = Proto.FunctionalDependency(guard=abstraction1168, keys=functional_dependency_keys1169, values=functional_dependency_values1170)
    _t2029 = Proto.Constraint(constraint_type=OneOf(:functional_dependency, _t2028), name=relation_id1167)
    result1172 = _t2029
    record_span!(parser, span_start1171, "Constraint")
    return result1172
end

function parse_functional_dependency_keys(parser::ParserState)::Vector{Proto.Var}
    consume_literal!(parser, "(")
    consume_literal!(parser, "keys")
    xs1173 = Proto.Var[]
    cond1174 = match_lookahead_terminal(parser, "SYMBOL", 0)
    while cond1174
        _t2030 = parse_var(parser)
        item1175 = _t2030
        push!(xs1173, item1175)
        cond1174 = match_lookahead_terminal(parser, "SYMBOL", 0)
    end
    vars1176 = xs1173
    consume_literal!(parser, ")")
    return vars1176
end

function parse_functional_dependency_values(parser::ParserState)::Vector{Proto.Var}
    consume_literal!(parser, "(")
    consume_literal!(parser, "values")
    xs1177 = Proto.Var[]
    cond1178 = match_lookahead_terminal(parser, "SYMBOL", 0)
    while cond1178
        _t2031 = parse_var(parser)
        item1179 = _t2031
        push!(xs1177, item1179)
        cond1178 = match_lookahead_terminal(parser, "SYMBOL", 0)
    end
    vars1180 = xs1177
    consume_literal!(parser, ")")
    return vars1180
end

function parse_data(parser::ParserState)::Proto.Data
    span_start1186 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "iceberg_data", 1)
            _t2033 = 3
        else
            if match_lookahead_literal(parser, "edb", 1)
                _t2034 = 0
            else
                if match_lookahead_literal(parser, "csv_data", 1)
                    _t2035 = 2
                else
                    if match_lookahead_literal(parser, "betree_relation", 1)
                        _t2036 = 1
                    else
                        _t2036 = -1
                    end
                    _t2035 = _t2036
                end
                _t2034 = _t2035
            end
            _t2033 = _t2034
        end
        _t2032 = _t2033
    else
        _t2032 = -1
    end
    prediction1181 = _t2032
    if prediction1181 == 3
        _t2038 = parse_iceberg_data(parser)
        iceberg_data1185 = _t2038
        _t2039 = Proto.Data(data_type=OneOf(:iceberg_data, iceberg_data1185))
        _t2037 = _t2039
    else
        if prediction1181 == 2
            _t2041 = parse_csv_data(parser)
            csv_data1184 = _t2041
            _t2042 = Proto.Data(data_type=OneOf(:csv_data, csv_data1184))
            _t2040 = _t2042
        else
            if prediction1181 == 1
                _t2044 = parse_betree_relation(parser)
                betree_relation1183 = _t2044
                _t2045 = Proto.Data(data_type=OneOf(:betree_relation, betree_relation1183))
                _t2043 = _t2045
            else
                if prediction1181 == 0
                    _t2047 = parse_edb(parser)
                    edb1182 = _t2047
                    _t2048 = Proto.Data(data_type=OneOf(:edb, edb1182))
                    _t2046 = _t2048
                else
                    throw(ParseError("Unexpected token in data" * ": " * string(lookahead(parser, 0))))
                end
                _t2043 = _t2046
            end
            _t2040 = _t2043
        end
        _t2037 = _t2040
    end
    result1187 = _t2037
    record_span!(parser, span_start1186, "Data")
    return result1187
end

function parse_edb(parser::ParserState)::Proto.EDB
    span_start1191 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "edb")
    _t2049 = parse_relation_id(parser)
    relation_id1188 = _t2049
    _t2050 = parse_edb_path(parser)
    edb_path1189 = _t2050
    _t2051 = parse_edb_types(parser)
    edb_types1190 = _t2051
    consume_literal!(parser, ")")
    _t2052 = Proto.EDB(target_id=relation_id1188, path=edb_path1189, types=edb_types1190)
    result1192 = _t2052
    record_span!(parser, span_start1191, "EDB")
    return result1192
end

function parse_edb_path(parser::ParserState)::Vector{String}
    consume_literal!(parser, "[")
    xs1193 = String[]
    cond1194 = match_lookahead_terminal(parser, "STRING", 0)
    while cond1194
        item1195 = consume_terminal!(parser, "STRING")
        push!(xs1193, item1195)
        cond1194 = match_lookahead_terminal(parser, "STRING", 0)
    end
    strings1196 = xs1193
    consume_literal!(parser, "]")
    return strings1196
end

function parse_edb_types(parser::ParserState)::Vector{Proto.var"#Type"}
    consume_literal!(parser, "[")
    xs1197 = Proto.var"#Type"[]
    cond1198 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    while cond1198
        _t2053 = parse_type(parser)
        item1199 = _t2053
        push!(xs1197, item1199)
        cond1198 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    end
    types1200 = xs1197
    consume_literal!(parser, "]")
    return types1200
end

function parse_betree_relation(parser::ParserState)::Proto.BeTreeRelation
    span_start1203 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "betree_relation")
    _t2054 = parse_relation_id(parser)
    relation_id1201 = _t2054
    _t2055 = parse_betree_info(parser)
    betree_info1202 = _t2055
    consume_literal!(parser, ")")
    _t2056 = Proto.BeTreeRelation(name=relation_id1201, relation_info=betree_info1202)
    result1204 = _t2056
    record_span!(parser, span_start1203, "BeTreeRelation")
    return result1204
end

function parse_betree_info(parser::ParserState)::Proto.BeTreeInfo
    span_start1208 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "betree_info")
    _t2057 = parse_betree_info_key_types(parser)
    betree_info_key_types1205 = _t2057
    _t2058 = parse_betree_info_value_types(parser)
    betree_info_value_types1206 = _t2058
    _t2059 = parse_config_dict(parser)
    config_dict1207 = _t2059
    consume_literal!(parser, ")")
    _t2060 = construct_betree_info(parser, betree_info_key_types1205, betree_info_value_types1206, config_dict1207)
    result1209 = _t2060
    record_span!(parser, span_start1208, "BeTreeInfo")
    return result1209
end

function parse_betree_info_key_types(parser::ParserState)::Vector{Proto.var"#Type"}
    consume_literal!(parser, "(")
    consume_literal!(parser, "key_types")
    xs1210 = Proto.var"#Type"[]
    cond1211 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    while cond1211
        _t2061 = parse_type(parser)
        item1212 = _t2061
        push!(xs1210, item1212)
        cond1211 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    end
    types1213 = xs1210
    consume_literal!(parser, ")")
    return types1213
end

function parse_betree_info_value_types(parser::ParserState)::Vector{Proto.var"#Type"}
    consume_literal!(parser, "(")
    consume_literal!(parser, "value_types")
    xs1214 = Proto.var"#Type"[]
    cond1215 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    while cond1215
        _t2062 = parse_type(parser)
        item1216 = _t2062
        push!(xs1214, item1216)
        cond1215 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    end
    types1217 = xs1214
    consume_literal!(parser, ")")
    return types1217
end

function parse_csv_data(parser::ParserState)::Proto.CSVData
    span_start1223 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "csv_data")
    _t2063 = parse_csvlocator(parser)
    csvlocator1218 = _t2063
    _t2064 = parse_csv_config(parser)
    csv_config1219 = _t2064
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "columns", 1))
        _t2066 = parse_gnf_columns(parser)
        _t2065 = _t2066
    else
        _t2065 = nothing
    end
    gnf_columns1220 = _t2065
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "relations", 1))
        _t2068 = parse_target_relations(parser)
        _t2067 = _t2068
    else
        _t2067 = nothing
    end
    target_relations1221 = _t2067
    _t2069 = parse_csv_asof(parser)
    csv_asof1222 = _t2069
    consume_literal!(parser, ")")
    _t2070 = construct_csv_data(parser, csvlocator1218, csv_config1219, gnf_columns1220, target_relations1221, csv_asof1222)
    result1224 = _t2070
    record_span!(parser, span_start1223, "CSVData")
    return result1224
end

function parse_csvlocator(parser::ParserState)::Proto.CSVLocator
    span_start1228 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "csv_locator")
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "paths", 1))
        _t2072 = parse_csv_locator_paths(parser)
        _t2071 = _t2072
    else
        _t2071 = nothing
    end
    csv_locator_paths1225 = _t2071
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "inline_data", 1))
        _t2074 = parse_csv_locator_inline_data(parser)
        _t2073 = _t2074
    else
        _t2073 = nothing
    end
    csv_locator_inline_data1226 = _t2073
    if match_lookahead_literal(parser, "(", 0)
        _t2076 = parse_csv_locator_skip_missing_files(parser)
        _t2075 = _t2076
    else
        _t2075 = nothing
    end
    csv_locator_skip_missing_files1227 = _t2075
    consume_literal!(parser, ")")
    _t2077 = Proto.CSVLocator(paths=(!isnothing(csv_locator_paths1225) ? csv_locator_paths1225 : String[]), inline_data=Vector{UInt8}((!isnothing(csv_locator_inline_data1226) ? csv_locator_inline_data1226 : "")), skip_missing_files=(!isnothing(csv_locator_skip_missing_files1227) ? csv_locator_skip_missing_files1227 : false))
    result1229 = _t2077
    record_span!(parser, span_start1228, "CSVLocator")
    return result1229
end

function parse_csv_locator_paths(parser::ParserState)::Vector{String}
    consume_literal!(parser, "(")
    consume_literal!(parser, "paths")
    xs1230 = String[]
    cond1231 = match_lookahead_terminal(parser, "STRING", 0)
    while cond1231
        item1232 = consume_terminal!(parser, "STRING")
        push!(xs1230, item1232)
        cond1231 = match_lookahead_terminal(parser, "STRING", 0)
    end
    strings1233 = xs1230
    consume_literal!(parser, ")")
    return strings1233
end

function parse_csv_locator_inline_data(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "inline_data")
    formatted_string1234 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return formatted_string1234
end

function parse_csv_locator_skip_missing_files(parser::ParserState)::Bool
    consume_literal!(parser, "(")
    consume_literal!(parser, "skip_missing_files")
    _t2078 = parse_boolean_value(parser)
    boolean_value1235 = _t2078
    consume_literal!(parser, ")")
    return boolean_value1235
end

function parse_csv_config(parser::ParserState)::Proto.CSVConfig
    span_start1238 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "csv_config")
    _t2079 = parse_config_dict(parser)
    config_dict1236 = _t2079
    if match_lookahead_literal(parser, "(", 0)
        _t2081 = parse__storage_integration(parser)
        _t2080 = _t2081
    else
        _t2080 = nothing
    end
    _storage_integration1237 = _t2080
    consume_literal!(parser, ")")
    _t2082 = construct_csv_config(parser, config_dict1236, _storage_integration1237)
    result1239 = _t2082
    record_span!(parser, span_start1238, "CSVConfig")
    return result1239
end

function parse__storage_integration(parser::ParserState)::Vector{Tuple{String, Proto.Value}}
    consume_literal!(parser, "(")
    consume_literal!(parser, "storage_integration")
    _t2083 = parse_config_dict(parser)
    config_dict1240 = _t2083
    consume_literal!(parser, ")")
    return config_dict1240
end

function parse_gnf_columns(parser::ParserState)::Vector{Proto.GNFColumn}
    consume_literal!(parser, "(")
    consume_literal!(parser, "columns")
    xs1241 = Proto.GNFColumn[]
    cond1242 = match_lookahead_literal(parser, "(", 0)
    while cond1242
        _t2084 = parse_gnf_column(parser)
        item1243 = _t2084
        push!(xs1241, item1243)
        cond1242 = match_lookahead_literal(parser, "(", 0)
    end
    gnf_columns1244 = xs1241
    consume_literal!(parser, ")")
    return gnf_columns1244
end

function parse_gnf_column(parser::ParserState)::Proto.GNFColumn
    span_start1251 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "column")
    _t2085 = parse_gnf_column_path(parser)
    gnf_column_path1245 = _t2085
    if (match_lookahead_literal(parser, ":", 0) || match_lookahead_terminal(parser, "UINT128", 0))
        _t2087 = parse_relation_id(parser)
        _t2086 = _t2087
    else
        _t2086 = nothing
    end
    relation_id1246 = _t2086
    consume_literal!(parser, "[")
    xs1247 = Proto.var"#Type"[]
    cond1248 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    while cond1248
        _t2088 = parse_type(parser)
        item1249 = _t2088
        push!(xs1247, item1249)
        cond1248 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    end
    types1250 = xs1247
    consume_literal!(parser, "]")
    consume_literal!(parser, ")")
    _t2089 = Proto.GNFColumn(column_path=gnf_column_path1245, target_id=relation_id1246, types=types1250)
    result1252 = _t2089
    record_span!(parser, span_start1251, "GNFColumn")
    return result1252
end

function parse_gnf_column_path(parser::ParserState)::Vector{String}
    if match_lookahead_literal(parser, "[", 0)
        _t2090 = 1
    else
        if match_lookahead_terminal(parser, "STRING", 0)
            _t2091 = 0
        else
            _t2091 = -1
        end
        _t2090 = _t2091
    end
    prediction1253 = _t2090
    if prediction1253 == 1
        consume_literal!(parser, "[")
        xs1255 = String[]
        cond1256 = match_lookahead_terminal(parser, "STRING", 0)
        while cond1256
            item1257 = consume_terminal!(parser, "STRING")
            push!(xs1255, item1257)
            cond1256 = match_lookahead_terminal(parser, "STRING", 0)
        end
        strings1258 = xs1255
        consume_literal!(parser, "]")
        _t2092 = strings1258
    else
        if prediction1253 == 0
            string1254 = consume_terminal!(parser, "STRING")
            _t2093 = String[string1254]
        else
            throw(ParseError("Unexpected token in gnf_column_path" * ": " * string(lookahead(parser, 0))))
        end
        _t2092 = _t2093
    end
    return _t2092
end

function parse_target_relations(parser::ParserState)::Proto.TargetRelations
    span_start1262 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "relations")
    _t2094 = parse_relation_keys(parser)
    relation_keys1259 = _t2094
    _t2095 = parse_relation_body(parser)
    relation_body1260 = _t2095
    if match_lookahead_literal(parser, "(", 0)
        _t2097 = parse_load_errors(parser)
        _t2096 = _t2097
    else
        _t2096 = nothing
    end
    load_errors1261 = _t2096
    consume_literal!(parser, ")")
    _t2098 = construct_relations(parser, relation_keys1259, relation_body1260, load_errors1261)
    result1263 = _t2098
    record_span!(parser, span_start1262, "TargetRelations")
    return result1263
end

function parse_relation_keys(parser::ParserState)::Tuple{Vector{Proto.NamedColumn}, Bool}
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "keys", 1)
            if match_lookahead_literal(parser, "synthetic", 2)
                _t2101 = 1
            else
                if match_lookahead_literal(parser, ")", 2)
                    _t2102 = 0
                else
                    if match_lookahead_literal(parser, "(", 2)
                        _t2103 = 0
                    else
                        _t2103 = -1
                    end
                    _t2102 = _t2103
                end
                _t2101 = _t2102
            end
            _t2100 = _t2101
        else
            _t2100 = -1
        end
        _t2099 = _t2100
    else
        _t2099 = -1
    end
    prediction1264 = _t2099
    if prediction1264 == 1
        consume_literal!(parser, "(")
        consume_literal!(parser, "keys")
        consume_literal!(parser, "synthetic")
        consume_literal!(parser, ")")
        _t2104 = (Proto.NamedColumn[], true,)
    else
        if prediction1264 == 0
            consume_literal!(parser, "(")
            consume_literal!(parser, "keys")
            xs1265 = Proto.NamedColumn[]
            cond1266 = match_lookahead_literal(parser, "(", 0)
            while cond1266
                _t2106 = parse_named_column(parser)
                item1267 = _t2106
                push!(xs1265, item1267)
                cond1266 = match_lookahead_literal(parser, "(", 0)
            end
            named_columns1268 = xs1265
            consume_literal!(parser, ")")
            _t2105 = (named_columns1268, false,)
        else
            throw(ParseError("Unexpected token in relation_keys" * ": " * string(lookahead(parser, 0))))
        end
        _t2104 = _t2105
    end
    return _t2104
end

function parse_named_column(parser::ParserState)::Proto.NamedColumn
    span_start1271 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "column")
    string1269 = consume_terminal!(parser, "STRING")
    _t2107 = parse_type(parser)
    type1270 = _t2107
    consume_literal!(parser, ")")
    _t2108 = Proto.NamedColumn(name=string1269, var"#type"=type1270)
    result1272 = _t2108
    record_span!(parser, span_start1271, "NamedColumn")
    return result1272
end

function parse_relation_body(parser::ParserState)::Proto.TargetRelations
    span_start1277 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "relation", 1)
            _t2110 = 0
        else
            if match_lookahead_literal(parser, "inserts", 1)
                _t2111 = 1
            else
                _t2111 = 0
            end
            _t2110 = _t2111
        end
        _t2109 = _t2110
    else
        _t2109 = 0
    end
    prediction1273 = _t2109
    if prediction1273 == 1
        _t2113 = parse_cdc_inserts(parser)
        cdc_inserts1275 = _t2113
        _t2114 = parse_cdc_deletes(parser)
        cdc_deletes1276 = _t2114
        _t2115 = construct_cdc_relations(parser, cdc_inserts1275, cdc_deletes1276)
        _t2112 = _t2115
    else
        if prediction1273 == 0
            _t2117 = parse_non_cdc_relations(parser)
            non_cdc_relations1274 = _t2117
            _t2118 = construct_non_cdc_relations(parser, non_cdc_relations1274)
            _t2116 = _t2118
        else
            throw(ParseError("Unexpected token in relation_body" * ": " * string(lookahead(parser, 0))))
        end
        _t2112 = _t2116
    end
    result1278 = _t2112
    record_span!(parser, span_start1277, "TargetRelations")
    return result1278
end

function parse_non_cdc_relations(parser::ParserState)::Vector{Proto.TargetRelation}
    xs1279 = Proto.TargetRelation[]
    cond1280 = (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "relation", 1))
    while cond1280
        _t2119 = parse_target_relation(parser)
        item1281 = _t2119
        push!(xs1279, item1281)
        cond1280 = (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "relation", 1))
    end
    return xs1279
end

function parse_target_relation(parser::ParserState)::Proto.TargetRelation
    span_start1287 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "relation")
    _t2120 = parse_relation_id(parser)
    relation_id1282 = _t2120
    xs1283 = Proto.NamedColumn[]
    cond1284 = match_lookahead_literal(parser, "(", 0)
    while cond1284
        _t2121 = parse_named_column(parser)
        item1285 = _t2121
        push!(xs1283, item1285)
        cond1284 = match_lookahead_literal(parser, "(", 0)
    end
    named_columns1286 = xs1283
    consume_literal!(parser, ")")
    _t2122 = Proto.TargetRelation(target_id=relation_id1282, values=named_columns1286)
    result1288 = _t2122
    record_span!(parser, span_start1287, "TargetRelation")
    return result1288
end

function parse_cdc_inserts(parser::ParserState)::Vector{Proto.TargetRelation}
    consume_literal!(parser, "(")
    consume_literal!(parser, "inserts")
    xs1289 = Proto.TargetRelation[]
    cond1290 = match_lookahead_literal(parser, "(", 0)
    while cond1290
        _t2123 = parse_target_relation(parser)
        item1291 = _t2123
        push!(xs1289, item1291)
        cond1290 = match_lookahead_literal(parser, "(", 0)
    end
    target_relations1292 = xs1289
    consume_literal!(parser, ")")
    return target_relations1292
end

function parse_cdc_deletes(parser::ParserState)::Vector{Proto.TargetRelation}
    consume_literal!(parser, "(")
    consume_literal!(parser, "deletes")
    xs1293 = Proto.TargetRelation[]
    cond1294 = match_lookahead_literal(parser, "(", 0)
    while cond1294
        _t2124 = parse_target_relation(parser)
        item1295 = _t2124
        push!(xs1293, item1295)
        cond1294 = match_lookahead_literal(parser, "(", 0)
    end
    target_relations1296 = xs1293
    consume_literal!(parser, ")")
    return target_relations1296
end

function parse_load_errors(parser::ParserState)::Proto.RelationId
    span_start1298 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "load_errors")
    _t2125 = parse_relation_id(parser)
    relation_id1297 = _t2125
    consume_literal!(parser, ")")
    result1299 = relation_id1297
    record_span!(parser, span_start1298, "RelationId")
    return result1299
end

function parse_csv_asof(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "asof")
    string1300 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1300
end

function parse_iceberg_data(parser::ParserState)::Proto.IcebergData
    span_start1308 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "iceberg_data")
    _t2126 = parse_iceberg_locator(parser)
    iceberg_locator1301 = _t2126
    _t2127 = parse_iceberg_catalog_config(parser)
    iceberg_catalog_config1302 = _t2127
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "columns", 1))
        _t2129 = parse_gnf_columns(parser)
        _t2128 = _t2129
    else
        _t2128 = nothing
    end
    gnf_columns1303 = _t2128
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "relations", 1))
        _t2131 = parse_target_relations(parser)
        _t2130 = _t2131
    else
        _t2130 = nothing
    end
    target_relations1304 = _t2130
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "from_snapshot", 1))
        _t2133 = parse_iceberg_from_snapshot(parser)
        _t2132 = _t2133
    else
        _t2132 = nothing
    end
    iceberg_from_snapshot1305 = _t2132
    if match_lookahead_literal(parser, "(", 0)
        _t2135 = parse_iceberg_to_snapshot(parser)
        _t2134 = _t2135
    else
        _t2134 = nothing
    end
    iceberg_to_snapshot1306 = _t2134
    _t2136 = parse_boolean_value(parser)
    boolean_value1307 = _t2136
    consume_literal!(parser, ")")
    _t2137 = construct_iceberg_data(parser, iceberg_locator1301, iceberg_catalog_config1302, gnf_columns1303, target_relations1304, iceberg_from_snapshot1305, iceberg_to_snapshot1306, boolean_value1307)
    result1309 = _t2137
    record_span!(parser, span_start1308, "IcebergData")
    return result1309
end

function parse_iceberg_locator(parser::ParserState)::Proto.IcebergLocator
    span_start1313 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "iceberg_locator")
    _t2138 = parse_iceberg_locator_table_name(parser)
    iceberg_locator_table_name1310 = _t2138
    _t2139 = parse_iceberg_locator_namespace(parser)
    iceberg_locator_namespace1311 = _t2139
    _t2140 = parse_iceberg_locator_warehouse(parser)
    iceberg_locator_warehouse1312 = _t2140
    consume_literal!(parser, ")")
    _t2141 = Proto.IcebergLocator(table_name=iceberg_locator_table_name1310, namespace=iceberg_locator_namespace1311, warehouse=iceberg_locator_warehouse1312)
    result1314 = _t2141
    record_span!(parser, span_start1313, "IcebergLocator")
    return result1314
end

function parse_iceberg_locator_table_name(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "table_name")
    string1315 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1315
end

function parse_iceberg_locator_namespace(parser::ParserState)::Vector{String}
    consume_literal!(parser, "(")
    consume_literal!(parser, "namespace")
    xs1316 = String[]
    cond1317 = match_lookahead_terminal(parser, "STRING", 0)
    while cond1317
        item1318 = consume_terminal!(parser, "STRING")
        push!(xs1316, item1318)
        cond1317 = match_lookahead_terminal(parser, "STRING", 0)
    end
    strings1319 = xs1316
    consume_literal!(parser, ")")
    return strings1319
end

function parse_iceberg_locator_warehouse(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "warehouse")
    string1320 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1320
end

function parse_iceberg_catalog_config(parser::ParserState)::Proto.IcebergCatalogConfig
    span_start1325 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "iceberg_catalog_config")
    _t2142 = parse_iceberg_catalog_uri(parser)
    iceberg_catalog_uri1321 = _t2142
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "scope", 1))
        _t2144 = parse_iceberg_catalog_config_scope(parser)
        _t2143 = _t2144
    else
        _t2143 = nothing
    end
    iceberg_catalog_config_scope1322 = _t2143
    _t2145 = parse_iceberg_properties(parser)
    iceberg_properties1323 = _t2145
    _t2146 = parse_iceberg_auth_properties(parser)
    iceberg_auth_properties1324 = _t2146
    consume_literal!(parser, ")")
    _t2147 = construct_iceberg_catalog_config(parser, iceberg_catalog_uri1321, iceberg_catalog_config_scope1322, iceberg_properties1323, iceberg_auth_properties1324)
    result1326 = _t2147
    record_span!(parser, span_start1325, "IcebergCatalogConfig")
    return result1326
end

function parse_iceberg_catalog_uri(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "catalog_uri")
    string1327 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1327
end

function parse_iceberg_catalog_config_scope(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "scope")
    string1328 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1328
end

function parse_iceberg_properties(parser::ParserState)::Vector{Tuple{String, String}}
    consume_literal!(parser, "(")
    consume_literal!(parser, "properties")
    xs1329 = Tuple{String, String}[]
    cond1330 = match_lookahead_literal(parser, "(", 0)
    while cond1330
        _t2148 = parse_iceberg_property_entry(parser)
        item1331 = _t2148
        push!(xs1329, item1331)
        cond1330 = match_lookahead_literal(parser, "(", 0)
    end
    iceberg_property_entrys1332 = xs1329
    consume_literal!(parser, ")")
    return iceberg_property_entrys1332
end

function parse_iceberg_property_entry(parser::ParserState)::Tuple{String, String}
    consume_literal!(parser, "(")
    consume_literal!(parser, "prop")
    string1333 = consume_terminal!(parser, "STRING")
    string_31334 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return (string1333, string_31334,)
end

function parse_iceberg_auth_properties(parser::ParserState)::Vector{Tuple{String, String}}
    consume_literal!(parser, "(")
    consume_literal!(parser, "auth_properties")
    xs1335 = Tuple{String, String}[]
    cond1336 = match_lookahead_literal(parser, "(", 0)
    while cond1336
        _t2149 = parse_iceberg_masked_property_entry(parser)
        item1337 = _t2149
        push!(xs1335, item1337)
        cond1336 = match_lookahead_literal(parser, "(", 0)
    end
    iceberg_masked_property_entrys1338 = xs1335
    consume_literal!(parser, ")")
    return iceberg_masked_property_entrys1338
end

function parse_iceberg_masked_property_entry(parser::ParserState)::Tuple{String, String}
    consume_literal!(parser, "(")
    consume_literal!(parser, "prop")
    string1339 = consume_terminal!(parser, "STRING")
    string_31340 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return (string1339, string_31340,)
end

function parse_iceberg_from_snapshot(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "from_snapshot")
    string1341 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1341
end

function parse_iceberg_to_snapshot(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "to_snapshot")
    string1342 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1342
end

function parse_undefine(parser::ParserState)::Proto.Undefine
    span_start1344 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "undefine")
    _t2150 = parse_fragment_id(parser)
    fragment_id1343 = _t2150
    consume_literal!(parser, ")")
    _t2151 = Proto.Undefine(fragment_id=fragment_id1343)
    result1345 = _t2151
    record_span!(parser, span_start1344, "Undefine")
    return result1345
end

function parse_context(parser::ParserState)::Proto.Context
    span_start1350 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "context")
    xs1346 = Proto.RelationId[]
    cond1347 = (match_lookahead_literal(parser, ":", 0) || match_lookahead_terminal(parser, "UINT128", 0))
    while cond1347
        _t2152 = parse_relation_id(parser)
        item1348 = _t2152
        push!(xs1346, item1348)
        cond1347 = (match_lookahead_literal(parser, ":", 0) || match_lookahead_terminal(parser, "UINT128", 0))
    end
    relation_ids1349 = xs1346
    consume_literal!(parser, ")")
    _t2153 = Proto.Context(relations=relation_ids1349)
    result1351 = _t2153
    record_span!(parser, span_start1350, "Context")
    return result1351
end

function parse_snapshot(parser::ParserState)::Proto.Snapshot
    span_start1357 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "snapshot")
    _t2154 = parse_edb_path(parser)
    edb_path1352 = _t2154
    xs1353 = Proto.SnapshotMapping[]
    cond1354 = match_lookahead_literal(parser, "[", 0)
    while cond1354
        _t2155 = parse_snapshot_mapping(parser)
        item1355 = _t2155
        push!(xs1353, item1355)
        cond1354 = match_lookahead_literal(parser, "[", 0)
    end
    snapshot_mappings1356 = xs1353
    consume_literal!(parser, ")")
    _t2156 = Proto.Snapshot(mappings=snapshot_mappings1356, prefix=edb_path1352)
    result1358 = _t2156
    record_span!(parser, span_start1357, "Snapshot")
    return result1358
end

function parse_snapshot_mapping(parser::ParserState)::Proto.SnapshotMapping
    span_start1361 = span_start(parser)
    _t2157 = parse_edb_path(parser)
    edb_path1359 = _t2157
    _t2158 = parse_relation_id(parser)
    relation_id1360 = _t2158
    _t2159 = Proto.SnapshotMapping(destination_path=edb_path1359, source_relation=relation_id1360)
    result1362 = _t2159
    record_span!(parser, span_start1361, "SnapshotMapping")
    return result1362
end

function parse_epoch_reads(parser::ParserState)::Vector{Proto.Read}
    consume_literal!(parser, "(")
    consume_literal!(parser, "reads")
    xs1363 = Proto.Read[]
    cond1364 = match_lookahead_literal(parser, "(", 0)
    while cond1364
        _t2160 = parse_read(parser)
        item1365 = _t2160
        push!(xs1363, item1365)
        cond1364 = match_lookahead_literal(parser, "(", 0)
    end
    reads1366 = xs1363
    consume_literal!(parser, ")")
    return reads1366
end

function parse_read(parser::ParserState)::Proto.Read
    span_start1373 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "what_if", 1)
            _t2162 = 2
        else
            if match_lookahead_literal(parser, "output", 1)
                _t2163 = 1
            else
                if match_lookahead_literal(parser, "export_iceberg", 1)
                    _t2164 = 4
                else
                    if match_lookahead_literal(parser, "export", 1)
                        _t2165 = 4
                    else
                        if match_lookahead_literal(parser, "demand", 1)
                            _t2166 = 0
                        else
                            if match_lookahead_literal(parser, "abort", 1)
                                _t2167 = 3
                            else
                                _t2167 = -1
                            end
                            _t2166 = _t2167
                        end
                        _t2165 = _t2166
                    end
                    _t2164 = _t2165
                end
                _t2163 = _t2164
            end
            _t2162 = _t2163
        end
        _t2161 = _t2162
    else
        _t2161 = -1
    end
    prediction1367 = _t2161
    if prediction1367 == 4
        _t2169 = parse_export(parser)
        export1372 = _t2169
        _t2170 = Proto.Read(read_type=OneOf(:var"#export", export1372))
        _t2168 = _t2170
    else
        if prediction1367 == 3
            _t2172 = parse_abort(parser)
            abort1371 = _t2172
            _t2173 = Proto.Read(read_type=OneOf(:abort, abort1371))
            _t2171 = _t2173
        else
            if prediction1367 == 2
                _t2175 = parse_what_if(parser)
                what_if1370 = _t2175
                _t2176 = Proto.Read(read_type=OneOf(:what_if, what_if1370))
                _t2174 = _t2176
            else
                if prediction1367 == 1
                    _t2178 = parse_output(parser)
                    output1369 = _t2178
                    _t2179 = Proto.Read(read_type=OneOf(:output, output1369))
                    _t2177 = _t2179
                else
                    if prediction1367 == 0
                        _t2181 = parse_demand(parser)
                        demand1368 = _t2181
                        _t2182 = Proto.Read(read_type=OneOf(:demand, demand1368))
                        _t2180 = _t2182
                    else
                        throw(ParseError("Unexpected token in read" * ": " * string(lookahead(parser, 0))))
                    end
                    _t2177 = _t2180
                end
                _t2174 = _t2177
            end
            _t2171 = _t2174
        end
        _t2168 = _t2171
    end
    result1374 = _t2168
    record_span!(parser, span_start1373, "Read")
    return result1374
end

function parse_demand(parser::ParserState)::Proto.Demand
    span_start1376 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "demand")
    _t2183 = parse_relation_id(parser)
    relation_id1375 = _t2183
    consume_literal!(parser, ")")
    _t2184 = Proto.Demand(relation_id=relation_id1375)
    result1377 = _t2184
    record_span!(parser, span_start1376, "Demand")
    return result1377
end

function parse_output(parser::ParserState)::Proto.Output
    span_start1380 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "output")
    _t2185 = parse_name(parser)
    name1378 = _t2185
    _t2186 = parse_relation_id(parser)
    relation_id1379 = _t2186
    consume_literal!(parser, ")")
    _t2187 = Proto.Output(name=name1378, relation_id=relation_id1379)
    result1381 = _t2187
    record_span!(parser, span_start1380, "Output")
    return result1381
end

function parse_what_if(parser::ParserState)::Proto.WhatIf
    span_start1384 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "what_if")
    _t2188 = parse_name(parser)
    name1382 = _t2188
    _t2189 = parse_epoch(parser)
    epoch1383 = _t2189
    consume_literal!(parser, ")")
    _t2190 = Proto.WhatIf(branch=name1382, epoch=epoch1383)
    result1385 = _t2190
    record_span!(parser, span_start1384, "WhatIf")
    return result1385
end

function parse_abort(parser::ParserState)::Proto.Abort
    span_start1388 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "abort")
    if (match_lookahead_literal(parser, ":", 0) && match_lookahead_terminal(parser, "SYMBOL", 1))
        _t2192 = parse_name(parser)
        _t2191 = _t2192
    else
        _t2191 = nothing
    end
    name1386 = _t2191
    _t2193 = parse_relation_id(parser)
    relation_id1387 = _t2193
    consume_literal!(parser, ")")
    _t2194 = Proto.Abort(name=(!isnothing(name1386) ? name1386 : "abort"), relation_id=relation_id1387)
    result1389 = _t2194
    record_span!(parser, span_start1388, "Abort")
    return result1389
end

function parse_export(parser::ParserState)::Proto.Export
    span_start1393 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "export_iceberg", 1)
            _t2196 = 1
        else
            if match_lookahead_literal(parser, "export", 1)
                _t2197 = 0
            else
                _t2197 = -1
            end
            _t2196 = _t2197
        end
        _t2195 = _t2196
    else
        _t2195 = -1
    end
    prediction1390 = _t2195
    if prediction1390 == 1
        consume_literal!(parser, "(")
        consume_literal!(parser, "export_iceberg")
        _t2199 = parse_export_iceberg_config(parser)
        export_iceberg_config1392 = _t2199
        consume_literal!(parser, ")")
        _t2200 = Proto.Export(export_config=OneOf(:iceberg_config, export_iceberg_config1392))
        _t2198 = _t2200
    else
        if prediction1390 == 0
            consume_literal!(parser, "(")
            consume_literal!(parser, "export")
            _t2202 = parse_export_csv_config(parser)
            export_csv_config1391 = _t2202
            consume_literal!(parser, ")")
            _t2203 = Proto.Export(export_config=OneOf(:csv_config, export_csv_config1391))
            _t2201 = _t2203
        else
            throw(ParseError("Unexpected token in export" * ": " * string(lookahead(parser, 0))))
        end
        _t2198 = _t2201
    end
    result1394 = _t2198
    record_span!(parser, span_start1393, "Export")
    return result1394
end

function parse_export_csv_config(parser::ParserState)::Proto.ExportCSVConfig
    span_start1402 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "export_csv_config_v2", 1)
            _t2205 = 0
        else
            if match_lookahead_literal(parser, "export_csv_config", 1)
                _t2206 = 1
            else
                _t2206 = -1
            end
            _t2205 = _t2206
        end
        _t2204 = _t2205
    else
        _t2204 = -1
    end
    prediction1395 = _t2204
    if prediction1395 == 1
        consume_literal!(parser, "(")
        consume_literal!(parser, "export_csv_config")
        _t2208 = parse_export_csv_path(parser)
        export_csv_path1399 = _t2208
        _t2209 = parse_export_csv_columns_list(parser)
        export_csv_columns_list1400 = _t2209
        _t2210 = parse_config_dict(parser)
        config_dict1401 = _t2210
        consume_literal!(parser, ")")
        _t2211 = construct_export_csv_config(parser, export_csv_path1399, export_csv_columns_list1400, config_dict1401)
        _t2207 = _t2211
    else
        if prediction1395 == 0
            consume_literal!(parser, "(")
            consume_literal!(parser, "export_csv_config_v2")
            _t2213 = parse_export_csv_output_location(parser)
            export_csv_output_location1396 = _t2213
            _t2214 = parse_export_csv_source(parser)
            export_csv_source1397 = _t2214
            _t2215 = parse_csv_config(parser)
            csv_config1398 = _t2215
            consume_literal!(parser, ")")
            _t2216 = construct_export_csv_config_with_location(parser, export_csv_output_location1396, export_csv_source1397, csv_config1398)
            _t2212 = _t2216
        else
            throw(ParseError("Unexpected token in export_csv_config" * ": " * string(lookahead(parser, 0))))
        end
        _t2207 = _t2212
    end
    result1403 = _t2207
    record_span!(parser, span_start1402, "ExportCSVConfig")
    return result1403
end

function parse_export_csv_output_location(parser::ParserState)::Tuple{String, String}
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "transaction_output_name", 1)
            _t2218 = 1
        else
            if match_lookahead_literal(parser, "path", 1)
                _t2219 = 0
            else
                _t2219 = -1
            end
            _t2218 = _t2219
        end
        _t2217 = _t2218
    else
        _t2217 = -1
    end
    prediction1404 = _t2217
    if prediction1404 == 1
        consume_literal!(parser, "(")
        consume_literal!(parser, "transaction_output_name")
        _t2221 = parse_name(parser)
        name1406 = _t2221
        consume_literal!(parser, ")")
        _t2220 = ("", name1406,)
    else
        if prediction1404 == 0
            consume_literal!(parser, "(")
            consume_literal!(parser, "path")
            string1405 = consume_terminal!(parser, "STRING")
            consume_literal!(parser, ")")
            _t2222 = (string1405, "",)
        else
            throw(ParseError("Unexpected token in export_csv_output_location" * ": " * string(lookahead(parser, 0))))
        end
        _t2220 = _t2222
    end
    return _t2220
end

function parse_export_csv_source(parser::ParserState)::Proto.ExportCSVSource
    span_start1413 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "table_def", 1)
            _t2224 = 1
        else
            if match_lookahead_literal(parser, "gnf_columns", 1)
                _t2225 = 0
            else
                _t2225 = -1
            end
            _t2224 = _t2225
        end
        _t2223 = _t2224
    else
        _t2223 = -1
    end
    prediction1407 = _t2223
    if prediction1407 == 1
        consume_literal!(parser, "(")
        consume_literal!(parser, "table_def")
        _t2227 = parse_relation_id(parser)
        relation_id1412 = _t2227
        consume_literal!(parser, ")")
        _t2228 = Proto.ExportCSVSource(csv_source=OneOf(:table_def, relation_id1412))
        _t2226 = _t2228
    else
        if prediction1407 == 0
            consume_literal!(parser, "(")
            consume_literal!(parser, "gnf_columns")
            xs1408 = Proto.ExportCSVColumn[]
            cond1409 = match_lookahead_literal(parser, "(", 0)
            while cond1409
                _t2230 = parse_export_csv_column(parser)
                item1410 = _t2230
                push!(xs1408, item1410)
                cond1409 = match_lookahead_literal(parser, "(", 0)
            end
            export_csv_columns1411 = xs1408
            consume_literal!(parser, ")")
            _t2231 = Proto.ExportCSVColumns(columns=export_csv_columns1411)
            _t2232 = Proto.ExportCSVSource(csv_source=OneOf(:gnf_columns, _t2231))
            _t2229 = _t2232
        else
            throw(ParseError("Unexpected token in export_csv_source" * ": " * string(lookahead(parser, 0))))
        end
        _t2226 = _t2229
    end
    result1414 = _t2226
    record_span!(parser, span_start1413, "ExportCSVSource")
    return result1414
end

function parse_export_csv_column(parser::ParserState)::Proto.ExportCSVColumn
    span_start1417 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "column")
    string1415 = consume_terminal!(parser, "STRING")
    _t2233 = parse_relation_id(parser)
    relation_id1416 = _t2233
    consume_literal!(parser, ")")
    _t2234 = Proto.ExportCSVColumn(column_name=string1415, column_data=relation_id1416)
    result1418 = _t2234
    record_span!(parser, span_start1417, "ExportCSVColumn")
    return result1418
end

function parse_export_csv_path(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "path")
    string1419 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1419
end

function parse_export_csv_columns_list(parser::ParserState)::Vector{Proto.ExportCSVColumn}
    consume_literal!(parser, "(")
    consume_literal!(parser, "columns")
    xs1420 = Proto.ExportCSVColumn[]
    cond1421 = match_lookahead_literal(parser, "(", 0)
    while cond1421
        _t2235 = parse_export_csv_column(parser)
        item1422 = _t2235
        push!(xs1420, item1422)
        cond1421 = match_lookahead_literal(parser, "(", 0)
    end
    export_csv_columns1423 = xs1420
    consume_literal!(parser, ")")
    return export_csv_columns1423
end

function parse_export_iceberg_config(parser::ParserState)::Proto.ExportIcebergConfig
    span_start1429 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "export_iceberg_config")
    _t2236 = parse_iceberg_locator(parser)
    iceberg_locator1424 = _t2236
    _t2237 = parse_iceberg_catalog_config(parser)
    iceberg_catalog_config1425 = _t2237
    _t2238 = parse_export_iceberg_table_def(parser)
    export_iceberg_table_def1426 = _t2238
    _t2239 = parse_iceberg_table_properties(parser)
    iceberg_table_properties1427 = _t2239
    if match_lookahead_literal(parser, "{", 0)
        _t2241 = parse_config_dict(parser)
        _t2240 = _t2241
    else
        _t2240 = nothing
    end
    config_dict1428 = _t2240
    consume_literal!(parser, ")")
    _t2242 = construct_export_iceberg_config_full(parser, iceberg_locator1424, iceberg_catalog_config1425, export_iceberg_table_def1426, iceberg_table_properties1427, config_dict1428)
    result1430 = _t2242
    record_span!(parser, span_start1429, "ExportIcebergConfig")
    return result1430
end

function parse_export_iceberg_table_def(parser::ParserState)::Proto.RelationId
    span_start1432 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "table_def")
    _t2243 = parse_relation_id(parser)
    relation_id1431 = _t2243
    consume_literal!(parser, ")")
    result1433 = relation_id1431
    record_span!(parser, span_start1432, "RelationId")
    return result1433
end

function parse_iceberg_table_properties(parser::ParserState)::Vector{Tuple{String, String}}
    consume_literal!(parser, "(")
    consume_literal!(parser, "table_properties")
    xs1434 = Tuple{String, String}[]
    cond1435 = match_lookahead_literal(parser, "(", 0)
    while cond1435
        _t2244 = parse_iceberg_property_entry(parser)
        item1436 = _t2244
        push!(xs1434, item1436)
        cond1435 = match_lookahead_literal(parser, "(", 0)
    end
    iceberg_property_entrys1437 = xs1434
    consume_literal!(parser, ")")
    return iceberg_property_entrys1437
end


function _check_eof(parser::ParserState)
    if parser.pos <= length(parser.tokens)
        remaining_token = lookahead(parser, 0)
        if remaining_token.type != "\$"
            throw(ParseError("Unexpected token at end of input: $remaining_token"))
        end
    end
    return nothing
end

function parse_transaction(input::String)
    lexer = Lexer(input)
    parser = ParserState(lexer.tokens, input)
    result = parse_transaction(parser)
    _check_eof(parser)
    return result
end

function parse_fragment(input::String)
    lexer = Lexer(input)
    parser = ParserState(lexer.tokens, input)
    result = parse_fragment(parser)
    _check_eof(parser)
    return result
end

function parse(input::String)
    lexer = Lexer(input)
    parser = ParserState(lexer.tokens, input)
    result = parse_transaction(parser)
    _check_eof(parser)
    # Add root span at () key
    root_offset = lexer.tokens[1].start_pos
    if haskey(parser.provenance, root_offset)
        parser.provenance[()] = parser.provenance[root_offset]
    end
    return result, parser.provenance
end

# Export main parse functions and error type
export parse, parse_transaction, parse_fragment, ParseError
# Export scanner functions for testing
export scan_string, scan_int, scan_int32, scan_uint32, scan_float, scan_float32, scan_int128, scan_uint128, scan_decimal
# Export Lexer and provenance types for testing
export Lexer, Location, Span

end # module Parser
