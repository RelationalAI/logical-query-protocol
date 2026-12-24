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
        _t2252 = nothing
    end
    if _has_proto_field(value, Symbol("int32_value"))
        return _get_oneof_field(value, :int32_value)
    else
        _t2253 = nothing
    end
    throw(ParseError("expected an int32 value (e.g. `1i32`) for this config field"))
end

function _extract_value_int64(parser::ParserState, value::Union{Nothing, Proto.Value}, default::Int64)::Int64
    if (!isnothing(value) && _has_proto_field(value, Symbol("int_value")))
        return _get_oneof_field(value, :int_value)
    else
        _t2254 = nothing
    end
    return default
end

function _extract_value_string(parser::ParserState, value::Union{Nothing, Proto.Value}, default::String)::String
    if (!isnothing(value) && _has_proto_field(value, Symbol("string_value")))
        return _get_oneof_field(value, :string_value)
    else
        _t2255 = nothing
    end
    return default
end

function _extract_value_boolean(parser::ParserState, value::Union{Nothing, Proto.Value}, default::Bool)::Bool
    if (!isnothing(value) && _has_proto_field(value, Symbol("boolean_value")))
        return _get_oneof_field(value, :boolean_value)
    else
        _t2256 = nothing
    end
    return default
end

function _extract_value_string_list(parser::ParserState, value::Union{Nothing, Proto.Value}, default::Vector{String})::Vector{String}
    if (!isnothing(value) && _has_proto_field(value, Symbol("string_value")))
        return String[_get_oneof_field(value, :string_value)]
    else
        _t2257 = nothing
    end
    return default
end

function _try_extract_value_int64(parser::ParserState, value::Union{Nothing, Proto.Value})::Union{Nothing, Int64}
    if (!isnothing(value) && _has_proto_field(value, Symbol("int_value")))
        return _get_oneof_field(value, :int_value)
    else
        _t2258 = nothing
    end
    return nothing
end

function _try_extract_value_float64(parser::ParserState, value::Union{Nothing, Proto.Value})::Union{Nothing, Float64}
    if (!isnothing(value) && _has_proto_field(value, Symbol("float_value")))
        return _get_oneof_field(value, :float_value)
    else
        _t2259 = nothing
    end
    return nothing
end

function _try_extract_value_bytes(parser::ParserState, value::Union{Nothing, Proto.Value})::Union{Nothing, Vector{UInt8}}
    if (!isnothing(value) && _has_proto_field(value, Symbol("string_value")))
        return Vector{UInt8}(_get_oneof_field(value, :string_value))
    else
        _t2260 = nothing
    end
    return nothing
end

function _try_extract_value_uint128(parser::ParserState, value::Union{Nothing, Proto.Value})::Union{Nothing, Proto.UInt128Value}
    if (!isnothing(value) && _has_proto_field(value, Symbol("uint128_value")))
        return _get_oneof_field(value, :uint128_value)
    else
        _t2261 = nothing
    end
    return nothing
end

function construct_non_cdc_relations(parser::ParserState, targets::Vector{Proto.TargetRelation})::Proto.TargetRelations
    _t2262 = Proto.PlainTargets(targets=targets)
    _t2263 = Proto.TargetRelations(body=OneOf(:plain, _t2262), keys=Proto.NamedColumn[])
    return _t2263
end

function construct_cdc_relations(parser::ParserState, inserts::Vector{Proto.TargetRelation}, deletes::Vector{Proto.TargetRelation})::Proto.TargetRelations
    _t2264 = Proto.CDCTargets(inserts=inserts, deletes=deletes)
    _t2265 = Proto.TargetRelations(body=OneOf(:cdc, _t2264), keys=Proto.NamedColumn[])
    return _t2265
end

function construct_relations(parser::ParserState, keys::Tuple{Vector{Proto.NamedColumn}, Bool}, body::Proto.TargetRelations, load_errors_opt::Union{Nothing, Proto.RelationId})::Proto.TargetRelations
    if _has_proto_field(body, Symbol("plain"))
        _t2267 = Proto.TargetRelations(body=OneOf(:plain, _get_oneof_field(body, :plain)), keys=keys[1], synthetic_key=keys[2], load_errors=load_errors_opt)
        return _t2267
    else
        _t2266 = nothing
    end
    _t2268 = Proto.TargetRelations(body=OneOf(:cdc, _get_oneof_field(body, :cdc)), keys=keys[1], synthetic_key=keys[2], load_errors=load_errors_opt)
    return _t2268
end

function construct_csv_data(parser::ParserState, locator::Proto.CSVLocator, config::Proto.CSVConfig, columns_opt::Union{Nothing, Vector{Proto.GNFColumn}}, relations_opt::Union{Nothing, Proto.TargetRelations}, asof::String)::Proto.CSVData
    if (!isnothing(columns_opt) && !isnothing(relations_opt))
        throw(ParseError("csv_data takes either `(columns ...)` or `(relations ...)`, not both"))
    else
        _t2269 = nothing
    end
    _t2270 = Proto.CSVData(locator=locator, config=config, columns=(!isnothing(columns_opt) ? columns_opt : Proto.GNFColumn[]), asof=asof, relations=relations_opt)
    return _t2270
end

function construct_csv_config(parser::ParserState, config_dict::Vector{Tuple{String, Proto.Value}}, storage_integration_opt::Union{Nothing, Vector{Tuple{String, Proto.Value}}})::Proto.CSVConfig
    config = Dict(config_dict)
    _t2271 = _extract_value_int32(parser, get(config, "csv_header_row", nothing), 1)
    header_row = _t2271
    _t2272 = _extract_value_int64(parser, get(config, "csv_skip", nothing), 0)
    skip = _t2272
    _t2273 = _extract_value_string(parser, get(config, "csv_new_line", nothing), "")
    new_line = _t2273
    _t2274 = _extract_value_string(parser, get(config, "csv_delimiter", nothing), ",")
    delimiter = _t2274
    _t2275 = _extract_value_string(parser, get(config, "csv_quotechar", nothing), "\"")
    quotechar = _t2275
    _t2276 = _extract_value_string(parser, get(config, "csv_escapechar", nothing), "\"")
    escapechar = _t2276
    _t2277 = _extract_value_string(parser, get(config, "csv_comment", nothing), "")
    comment = _t2277
    _t2278 = _extract_value_string_list(parser, get(config, "csv_missing_strings", nothing), String[])
    missing_strings = _t2278
    _t2279 = _extract_value_string(parser, get(config, "csv_decimal_separator", nothing), ".")
    decimal_separator = _t2279
    _t2280 = _extract_value_string(parser, get(config, "csv_encoding", nothing), "utf-8")
    encoding = _t2280
    _t2281 = _extract_value_string(parser, get(config, "csv_compression", nothing), "")
    compression = _t2281
    _t2282 = _extract_value_int64(parser, get(config, "csv_partition_size_mb", nothing), 0)
    partition_size_mb = _t2282
    _t2283 = construct_csv_storage_integration(parser, storage_integration_opt)
    storage_integration = _t2283
    _t2284 = Proto.CSVConfig(header_row=header_row, skip=skip, new_line=new_line, delimiter=delimiter, quotechar=quotechar, escapechar=escapechar, comment=comment, missing_strings=missing_strings, decimal_separator=decimal_separator, encoding=encoding, compression=compression, partition_size_mb=partition_size_mb, storage_integration=storage_integration)
    return _t2284
end

function construct_csv_storage_integration(parser::ParserState, storage_integration_opt::Union{Nothing, Vector{Tuple{String, Proto.Value}}})::Union{Nothing, Proto.StorageIntegration}
    if isnothing(storage_integration_opt)
        return nothing
    else
        _t2285 = nothing
    end
    config = Dict(storage_integration_opt)
    _t2286 = _extract_value_string(parser, get(config, "provider", nothing), "")
    _t2287 = _extract_value_string(parser, get(config, "azure_sas_token", nothing), "")
    _t2288 = _extract_value_string(parser, get(config, "s3_region", nothing), "")
    _t2289 = _extract_value_string(parser, get(config, "s3_access_key_id", nothing), "")
    _t2290 = _extract_value_string(parser, get(config, "s3_secret_access_key", nothing), "")
    _t2291 = Proto.StorageIntegration(provider=_t2286, azure_sas_token=_t2287, s3_region=_t2288, s3_access_key_id=_t2289, s3_secret_access_key=_t2290)
    return _t2291
end

function construct_betree_info(parser::ParserState, key_types::Vector{Proto.var"#Type"}, value_types::Vector{Proto.var"#Type"}, config_dict::Vector{Tuple{String, Proto.Value}})::Proto.BeTreeInfo
    config = Dict(config_dict)
    _t2292 = _try_extract_value_float64(parser, get(config, "betree_config_epsilon", nothing))
    epsilon = _t2292
    _t2293 = _try_extract_value_int64(parser, get(config, "betree_config_max_pivots", nothing))
    max_pivots = _t2293
    _t2294 = _try_extract_value_int64(parser, get(config, "betree_config_max_deltas", nothing))
    max_deltas = _t2294
    _t2295 = _try_extract_value_int64(parser, get(config, "betree_config_max_leaf", nothing))
    max_leaf = _t2295
    _t2296 = Proto.BeTreeConfig(epsilon=epsilon, max_pivots=max_pivots, max_deltas=max_deltas, max_leaf=max_leaf)
    storage_config = _t2296
    _t2297 = _try_extract_value_uint128(parser, get(config, "betree_locator_root_pageid", nothing))
    root_pageid = _t2297
    _t2298 = _try_extract_value_bytes(parser, get(config, "betree_locator_inline_data", nothing))
    inline_data = _t2298
    _t2299 = _try_extract_value_int64(parser, get(config, "betree_locator_element_count", nothing))
    element_count = _t2299
    _t2300 = _try_extract_value_int64(parser, get(config, "betree_locator_tree_height", nothing))
    tree_height = _t2300
    _t2301 = Proto.BeTreeLocator(location=(!isnothing(root_pageid) ? OneOf(:root_pageid, root_pageid) : (!isnothing(inline_data) ? OneOf(:inline_data, inline_data) : nothing)), element_count=element_count, tree_height=tree_height)
    relation_locator = _t2301
    _t2302 = Proto.BeTreeInfo(key_types=key_types, value_types=value_types, storage_config=storage_config, relation_locator=relation_locator)
    return _t2302
end

function default_configure(parser::ParserState)::Proto.Configure
    _t2303 = Proto.IVMConfig(level=Proto.MaintenanceLevel.MAINTENANCE_LEVEL_OFF)
    ivm_config = _t2303
    _t2304 = Proto.Configure(semantics_version=0, ivm_config=ivm_config)
    return _t2304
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
    _t2305 = Proto.IVMConfig(level=maintenance_level)
    ivm_config = _t2305
    _t2306 = _extract_value_int64(parser, get(config, "semantics_version", nothing), 0)
    semantics_version = _t2306
    config_values_pairs = Tuple{String, Proto.Value}[]
    for pair in config_dict
        if (pair[1] != "semantics_version" && pair[1] != "ivm.maintenance_level")
            push!(config_values_pairs, pair)
        end
    end
    configuration_values = Dict(config_values_pairs)
    _t2307 = Proto.Configure(semantics_version=semantics_version, ivm_config=ivm_config, configuration_values=configuration_values)
    return _t2307
end

function construct_export_csv_config(parser::ParserState, path::String, columns::Vector{Proto.ExportCSVColumn}, config_dict::Vector{Tuple{String, Proto.Value}})::Proto.ExportCSVConfig
    config = Dict(config_dict)
    _t2308 = _extract_value_int64(parser, get(config, "partition_size", nothing), 0)
    partition_size = _t2308
    _t2309 = _extract_value_string(parser, get(config, "compression", nothing), "")
    compression = _t2309
    _t2310 = _extract_value_boolean(parser, get(config, "syntax_header_row", nothing), true)
    syntax_header_row = _t2310
    _t2311 = _extract_value_string(parser, get(config, "syntax_missing_string", nothing), "")
    syntax_missing_string = _t2311
    _t2312 = _extract_value_string(parser, get(config, "syntax_delim", nothing), ",")
    syntax_delim = _t2312
    _t2313 = _extract_value_string(parser, get(config, "syntax_quotechar", nothing), "\"")
    syntax_quotechar = _t2313
    _t2314 = _extract_value_string(parser, get(config, "syntax_escapechar", nothing), "\\")
    syntax_escapechar = _t2314
    _t2315 = Proto.ExportCSVConfig(path=path, data_columns=columns, partition_size=partition_size, compression=compression, syntax_header_row=syntax_header_row, syntax_missing_string=syntax_missing_string, syntax_delim=syntax_delim, syntax_quotechar=syntax_quotechar, syntax_escapechar=syntax_escapechar)
    return _t2315
end

function construct_export_csv_config_with_location(parser::ParserState, location::Tuple{String, String}, exact_path::Bool, csv_source::Proto.ExportCSVSource, csv_config::Proto.CSVConfig)::Proto.ExportCSVConfig
    _t2316 = Proto.ExportCSVConfig(path=location[1], transaction_output_name=location[2], exact_path=exact_path, csv_source=csv_source, csv_config=csv_config)
    return _t2316
end

function construct_iceberg_catalog_config(parser::ParserState, catalog_uri::String, scope_opt::Union{Nothing, String}, property_pairs::Vector{Tuple{String, String}}, auth_property_pairs::Vector{Tuple{String, String}})::Proto.IcebergCatalogConfig
    props = Dict(property_pairs)
    auth_props = Dict(auth_property_pairs)
    _t2317 = Proto.IcebergCatalogConfig(catalog_uri=catalog_uri, scope=(!isnothing(scope_opt) ? scope_opt : ""), properties=props, auth_properties=auth_props)
    return _t2317
end

function construct_iceberg_data(parser::ParserState, locator::Proto.IcebergLocator, config::Proto.IcebergCatalogConfig, columns_opt::Union{Nothing, Vector{Proto.GNFColumn}}, relations_opt::Union{Nothing, Proto.TargetRelations}, from_snapshot_opt::Union{Nothing, String}, to_snapshot_opt::Union{Nothing, String}, returns_delta::Bool)::Proto.IcebergData
    if (!isnothing(columns_opt) && !isnothing(relations_opt))
        throw(ParseError("iceberg_data takes either `(columns ...)` or `(relations ...)`, not both"))
    else
        _t2318 = nothing
    end
    _t2319 = Proto.IcebergData(locator=locator, config=config, columns=(!isnothing(columns_opt) ? columns_opt : Proto.GNFColumn[]), from_snapshot=(!isnothing(from_snapshot_opt) ? from_snapshot_opt : ""), to_snapshot=(!isnothing(to_snapshot_opt) ? to_snapshot_opt : ""), returns_delta=returns_delta, relations=relations_opt)
    return _t2319
end

function construct_export_iceberg_config_full(parser::ParserState, locator::Proto.IcebergLocator, config::Proto.IcebergCatalogConfig, table_def::Proto.RelationId, table_property_pairs::Vector{Tuple{String, String}}, config_dict::Union{Nothing, Vector{Tuple{String, Proto.Value}}})::Proto.ExportIcebergConfig
    cfg = Dict((!isnothing(config_dict) ? config_dict : Tuple{String, Proto.Value}[]))
    _t2320 = _extract_value_string(parser, get(cfg, "prefix", nothing), "")
    prefix = _t2320
    _t2321 = _extract_value_int64(parser, get(cfg, "target_file_size_bytes", nothing), 0)
    target_file_size_bytes = _t2321
    _t2322 = _extract_value_string(parser, get(cfg, "compression", nothing), "")
    compression = _t2322
    table_props = Dict(table_property_pairs)
    _t2323 = Proto.ExportIcebergConfig(locator=locator, config=config, table_def=table_def, prefix=prefix, target_file_size_bytes=target_file_size_bytes, compression=compression, table_properties=table_props)
    return _t2323
end

# --- Parse functions ---

function parse_transaction(parser::ParserState)::Proto.Transaction
    span_start727 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "transaction")
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "configure", 1))
        _t1443 = parse_configure(parser)
        _t1442 = _t1443
    else
        _t1442 = nothing
    end
    configure721 = _t1442
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "sync", 1))
        _t1445 = parse_sync(parser)
        _t1444 = _t1445
    else
        _t1444 = nothing
    end
    sync722 = _t1444
    xs723 = Proto.Epoch[]
    cond724 = match_lookahead_literal(parser, "(", 0)
    while cond724
        _t1446 = parse_epoch(parser)
        item725 = _t1446
        push!(xs723, item725)
        cond724 = match_lookahead_literal(parser, "(", 0)
    end
    epochs726 = xs723
    consume_literal!(parser, ")")
    _t1447 = default_configure(parser)
    _t1448 = Proto.Transaction(epochs=epochs726, configure=(!isnothing(configure721) ? configure721 : _t1447), sync=sync722)
    result728 = _t1448
    record_span!(parser, span_start727, "Transaction")
    return result728
end

function parse_configure(parser::ParserState)::Proto.Configure
    span_start730 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "configure")
    _t1449 = parse_config_dict(parser)
    config_dict729 = _t1449
    consume_literal!(parser, ")")
    _t1450 = construct_configure(parser, config_dict729)
    result731 = _t1450
    record_span!(parser, span_start730, "Configure")
    return result731
end

function parse_config_dict(parser::ParserState)::Vector{Tuple{String, Proto.Value}}
    consume_literal!(parser, "{")
    xs732 = Tuple{String, Proto.Value}[]
    cond733 = match_lookahead_literal(parser, ":", 0)
    while cond733
        _t1451 = parse_config_key_value(parser)
        item734 = _t1451
        push!(xs732, item734)
        cond733 = match_lookahead_literal(parser, ":", 0)
    end
    config_key_values735 = xs732
    consume_literal!(parser, "}")
    return config_key_values735
end

function parse_config_key_value(parser::ParserState)::Tuple{String, Proto.Value}
    consume_literal!(parser, ":")
    symbol736 = consume_terminal!(parser, "SYMBOL")
    _t1452 = parse_raw_value(parser)
    raw_value737 = _t1452
    return (symbol736, raw_value737,)
end

function parse_raw_value(parser::ParserState)::Proto.Value
    span_start751 = span_start(parser)
    if match_lookahead_literal(parser, "true", 0)
        _t1453 = 12
    else
        if match_lookahead_literal(parser, "missing", 0)
            _t1454 = 11
        else
            if match_lookahead_literal(parser, "false", 0)
                _t1455 = 12
            else
                if match_lookahead_literal(parser, "(", 0)
                    if match_lookahead_literal(parser, "datetime", 1)
                        _t1457 = 1
                    else
                        if match_lookahead_literal(parser, "date", 1)
                            _t1458 = 0
                        else
                            _t1458 = -1
                        end
                        _t1457 = _t1458
                    end
                    _t1456 = _t1457
                else
                    if match_lookahead_terminal(parser, "UINT32", 0)
                        _t1459 = 7
                    else
                        if match_lookahead_terminal(parser, "UINT128", 0)
                            _t1460 = 8
                        else
                            if match_lookahead_terminal(parser, "STRING", 0)
                                _t1461 = 2
                            else
                                if match_lookahead_terminal(parser, "INT32", 0)
                                    _t1462 = 3
                                else
                                    if match_lookahead_terminal(parser, "INT128", 0)
                                        _t1463 = 9
                                    else
                                        if match_lookahead_terminal(parser, "INT", 0)
                                            _t1464 = 4
                                        else
                                            if match_lookahead_terminal(parser, "FLOAT32", 0)
                                                _t1465 = 5
                                            else
                                                if match_lookahead_terminal(parser, "FLOAT", 0)
                                                    _t1466 = 6
                                                else
                                                    if match_lookahead_terminal(parser, "DECIMAL", 0)
                                                        _t1467 = 10
                                                    else
                                                        _t1467 = -1
                                                    end
                                                    _t1466 = _t1467
                                                end
                                                _t1465 = _t1466
                                            end
                                            _t1464 = _t1465
                                        end
                                        _t1463 = _t1464
                                    end
                                    _t1462 = _t1463
                                end
                                _t1461 = _t1462
                            end
                            _t1460 = _t1461
                        end
                        _t1459 = _t1460
                    end
                    _t1456 = _t1459
                end
                _t1455 = _t1456
            end
            _t1454 = _t1455
        end
        _t1453 = _t1454
    end
    prediction738 = _t1453
    if prediction738 == 12
        _t1469 = parse_boolean_value(parser)
        boolean_value750 = _t1469
        _t1470 = Proto.Value(value=OneOf(:boolean_value, boolean_value750))
        _t1468 = _t1470
    else
        if prediction738 == 11
            consume_literal!(parser, "missing")
            _t1472 = Proto.MissingValue()
            _t1473 = Proto.Value(value=OneOf(:missing_value, _t1472))
            _t1471 = _t1473
        else
            if prediction738 == 10
                decimal749 = consume_terminal!(parser, "DECIMAL")
                _t1475 = Proto.Value(value=OneOf(:decimal_value, decimal749))
                _t1474 = _t1475
            else
                if prediction738 == 9
                    int128748 = consume_terminal!(parser, "INT128")
                    _t1477 = Proto.Value(value=OneOf(:int128_value, int128748))
                    _t1476 = _t1477
                else
                    if prediction738 == 8
                        uint128747 = consume_terminal!(parser, "UINT128")
                        _t1479 = Proto.Value(value=OneOf(:uint128_value, uint128747))
                        _t1478 = _t1479
                    else
                        if prediction738 == 7
                            uint32746 = consume_terminal!(parser, "UINT32")
                            _t1481 = Proto.Value(value=OneOf(:uint32_value, uint32746))
                            _t1480 = _t1481
                        else
                            if prediction738 == 6
                                float745 = consume_terminal!(parser, "FLOAT")
                                _t1483 = Proto.Value(value=OneOf(:float_value, float745))
                                _t1482 = _t1483
                            else
                                if prediction738 == 5
                                    float32744 = consume_terminal!(parser, "FLOAT32")
                                    _t1485 = Proto.Value(value=OneOf(:float32_value, float32744))
                                    _t1484 = _t1485
                                else
                                    if prediction738 == 4
                                        int743 = consume_terminal!(parser, "INT")
                                        _t1487 = Proto.Value(value=OneOf(:int_value, int743))
                                        _t1486 = _t1487
                                    else
                                        if prediction738 == 3
                                            int32742 = consume_terminal!(parser, "INT32")
                                            _t1489 = Proto.Value(value=OneOf(:int32_value, int32742))
                                            _t1488 = _t1489
                                        else
                                            if prediction738 == 2
                                                string741 = consume_terminal!(parser, "STRING")
                                                _t1491 = Proto.Value(value=OneOf(:string_value, string741))
                                                _t1490 = _t1491
                                            else
                                                if prediction738 == 1
                                                    _t1493 = parse_raw_datetime(parser)
                                                    raw_datetime740 = _t1493
                                                    _t1494 = Proto.Value(value=OneOf(:datetime_value, raw_datetime740))
                                                    _t1492 = _t1494
                                                else
                                                    if prediction738 == 0
                                                        _t1496 = parse_raw_date(parser)
                                                        raw_date739 = _t1496
                                                        _t1497 = Proto.Value(value=OneOf(:date_value, raw_date739))
                                                        _t1495 = _t1497
                                                    else
                                                        throw(ParseError("Unexpected token in raw_value" * ": " * string(lookahead(parser, 0))))
                                                    end
                                                    _t1492 = _t1495
                                                end
                                                _t1490 = _t1492
                                            end
                                            _t1488 = _t1490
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
            _t1471 = _t1474
        end
        _t1468 = _t1471
    end
    result752 = _t1468
    record_span!(parser, span_start751, "Value")
    return result752
end

function parse_raw_date(parser::ParserState)::Proto.DateValue
    span_start756 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "date")
    int753 = consume_terminal!(parser, "INT")
    int_3754 = consume_terminal!(parser, "INT")
    int_4755 = consume_terminal!(parser, "INT")
    consume_literal!(parser, ")")
    _t1498 = Proto.DateValue(year=Int32(int753), month=Int32(int_3754), day=Int32(int_4755))
    result757 = _t1498
    record_span!(parser, span_start756, "DateValue")
    return result757
end

function parse_raw_datetime(parser::ParserState)::Proto.DateTimeValue
    span_start765 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "datetime")
    int758 = consume_terminal!(parser, "INT")
    int_3759 = consume_terminal!(parser, "INT")
    int_4760 = consume_terminal!(parser, "INT")
    int_5761 = consume_terminal!(parser, "INT")
    int_6762 = consume_terminal!(parser, "INT")
    int_7763 = consume_terminal!(parser, "INT")
    if match_lookahead_terminal(parser, "INT", 0)
        _t1499 = consume_terminal!(parser, "INT")
    else
        _t1499 = nothing
    end
    int_8764 = _t1499
    consume_literal!(parser, ")")
    _t1500 = Proto.DateTimeValue(year=Int32(int758), month=Int32(int_3759), day=Int32(int_4760), hour=Int32(int_5761), minute=Int32(int_6762), second=Int32(int_7763), microsecond=Int32((!isnothing(int_8764) ? int_8764 : 0)))
    result766 = _t1500
    record_span!(parser, span_start765, "DateTimeValue")
    return result766
end

function parse_boolean_value(parser::ParserState)::Bool
    if match_lookahead_literal(parser, "true", 0)
        _t1501 = 0
    else
        if match_lookahead_literal(parser, "false", 0)
            _t1502 = 1
        else
            _t1502 = -1
        end
        _t1501 = _t1502
    end
    prediction767 = _t1501
    if prediction767 == 1
        consume_literal!(parser, "false")
        _t1503 = false
    else
        if prediction767 == 0
            consume_literal!(parser, "true")
            _t1504 = true
        else
            throw(ParseError("Unexpected token in boolean_value" * ": " * string(lookahead(parser, 0))))
        end
        _t1503 = _t1504
    end
    return _t1503
end

function parse_sync(parser::ParserState)::Proto.Sync
    span_start772 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "sync")
    xs768 = Proto.FragmentId[]
    cond769 = match_lookahead_literal(parser, ":", 0)
    while cond769
        _t1505 = parse_fragment_id(parser)
        item770 = _t1505
        push!(xs768, item770)
        cond769 = match_lookahead_literal(parser, ":", 0)
    end
    fragment_ids771 = xs768
    consume_literal!(parser, ")")
    _t1506 = Proto.Sync(fragments=fragment_ids771)
    result773 = _t1506
    record_span!(parser, span_start772, "Sync")
    return result773
end

function parse_fragment_id(parser::ParserState)::Proto.FragmentId
    span_start775 = span_start(parser)
    consume_literal!(parser, ":")
    symbol774 = consume_terminal!(parser, "SYMBOL")
    result776 = Proto.FragmentId(Vector{UInt8}(symbol774))
    record_span!(parser, span_start775, "FragmentId")
    return result776
end

function parse_epoch(parser::ParserState)::Proto.Epoch
    span_start779 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "epoch")
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "writes", 1))
        _t1508 = parse_epoch_writes(parser)
        _t1507 = _t1508
    else
        _t1507 = nothing
    end
    epoch_writes777 = _t1507
    if match_lookahead_literal(parser, "(", 0)
        _t1510 = parse_epoch_reads(parser)
        _t1509 = _t1510
    else
        _t1509 = nothing
    end
    epoch_reads778 = _t1509
    consume_literal!(parser, ")")
    _t1511 = Proto.Epoch(writes=(!isnothing(epoch_writes777) ? epoch_writes777 : Proto.Write[]), reads=(!isnothing(epoch_reads778) ? epoch_reads778 : Proto.Read[]))
    result780 = _t1511
    record_span!(parser, span_start779, "Epoch")
    return result780
end

function parse_epoch_writes(parser::ParserState)::Vector{Proto.Write}
    consume_literal!(parser, "(")
    consume_literal!(parser, "writes")
    xs781 = Proto.Write[]
    cond782 = match_lookahead_literal(parser, "(", 0)
    while cond782
        _t1512 = parse_write(parser)
        item783 = _t1512
        push!(xs781, item783)
        cond782 = match_lookahead_literal(parser, "(", 0)
    end
    writes784 = xs781
    consume_literal!(parser, ")")
    return writes784
end

function parse_write(parser::ParserState)::Proto.Write
    span_start790 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "undefine", 1)
            _t1514 = 1
        else
            if match_lookahead_literal(parser, "snapshot", 1)
                _t1515 = 3
            else
                if match_lookahead_literal(parser, "define", 1)
                    _t1516 = 0
                else
                    if match_lookahead_literal(parser, "context", 1)
                        _t1517 = 2
                    else
                        _t1517 = -1
                    end
                    _t1516 = _t1517
                end
                _t1515 = _t1516
            end
            _t1514 = _t1515
        end
        _t1513 = _t1514
    else
        _t1513 = -1
    end
    prediction785 = _t1513
    if prediction785 == 3
        _t1519 = parse_snapshot(parser)
        snapshot789 = _t1519
        _t1520 = Proto.Write(write_type=OneOf(:snapshot, snapshot789))
        _t1518 = _t1520
    else
        if prediction785 == 2
            _t1522 = parse_context(parser)
            context788 = _t1522
            _t1523 = Proto.Write(write_type=OneOf(:context, context788))
            _t1521 = _t1523
        else
            if prediction785 == 1
                _t1525 = parse_undefine(parser)
                undefine787 = _t1525
                _t1526 = Proto.Write(write_type=OneOf(:undefine, undefine787))
                _t1524 = _t1526
            else
                if prediction785 == 0
                    _t1528 = parse_define(parser)
                    define786 = _t1528
                    _t1529 = Proto.Write(write_type=OneOf(:define, define786))
                    _t1527 = _t1529
                else
                    throw(ParseError("Unexpected token in write" * ": " * string(lookahead(parser, 0))))
                end
                _t1524 = _t1527
            end
            _t1521 = _t1524
        end
        _t1518 = _t1521
    end
    result791 = _t1518
    record_span!(parser, span_start790, "Write")
    return result791
end

function parse_define(parser::ParserState)::Proto.Define
    span_start793 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "define")
    _t1530 = parse_fragment(parser)
    fragment792 = _t1530
    consume_literal!(parser, ")")
    _t1531 = Proto.Define(fragment=fragment792)
    result794 = _t1531
    record_span!(parser, span_start793, "Define")
    return result794
end

function parse_fragment(parser::ParserState)::Proto.Fragment
    span_start800 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "fragment")
    _t1532 = parse_new_fragment_id(parser)
    new_fragment_id795 = _t1532
    xs796 = Proto.Declaration[]
    cond797 = match_lookahead_literal(parser, "(", 0)
    while cond797
        _t1533 = parse_declaration(parser)
        item798 = _t1533
        push!(xs796, item798)
        cond797 = match_lookahead_literal(parser, "(", 0)
    end
    declarations799 = xs796
    consume_literal!(parser, ")")
    result801 = construct_fragment(parser, new_fragment_id795, declarations799)
    record_span!(parser, span_start800, "Fragment")
    return result801
end

function parse_new_fragment_id(parser::ParserState)::Proto.FragmentId
    span_start803 = span_start(parser)
    _t1534 = parse_fragment_id(parser)
    fragment_id802 = _t1534
    start_fragment!(parser, fragment_id802)
    result804 = fragment_id802
    record_span!(parser, span_start803, "FragmentId")
    return result804
end

function parse_declaration(parser::ParserState)::Proto.Declaration
    span_start810 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "iceberg_data", 1)
            _t1536 = 3
        else
            if match_lookahead_literal(parser, "functional_dependency", 1)
                _t1537 = 2
            else
                if match_lookahead_literal(parser, "edb", 1)
                    _t1538 = 3
                else
                    if match_lookahead_literal(parser, "def", 1)
                        _t1539 = 0
                    else
                        if match_lookahead_literal(parser, "csv_data", 1)
                            _t1540 = 3
                        else
                            if match_lookahead_literal(parser, "betree_relation", 1)
                                _t1541 = 3
                            else
                                if match_lookahead_literal(parser, "algorithm", 1)
                                    _t1542 = 1
                                else
                                    _t1542 = -1
                                end
                                _t1541 = _t1542
                            end
                            _t1540 = _t1541
                        end
                        _t1539 = _t1540
                    end
                    _t1538 = _t1539
                end
                _t1537 = _t1538
            end
            _t1536 = _t1537
        end
        _t1535 = _t1536
    else
        _t1535 = -1
    end
    prediction805 = _t1535
    if prediction805 == 3
        _t1544 = parse_data(parser)
        data809 = _t1544
        _t1545 = Proto.Declaration(declaration_type=OneOf(:data, data809))
        _t1543 = _t1545
    else
        if prediction805 == 2
            _t1547 = parse_constraint(parser)
            constraint808 = _t1547
            _t1548 = Proto.Declaration(declaration_type=OneOf(:constraint, constraint808))
            _t1546 = _t1548
        else
            if prediction805 == 1
                _t1550 = parse_algorithm(parser)
                algorithm807 = _t1550
                _t1551 = Proto.Declaration(declaration_type=OneOf(:algorithm, algorithm807))
                _t1549 = _t1551
            else
                if prediction805 == 0
                    _t1553 = parse_def(parser)
                    def806 = _t1553
                    _t1554 = Proto.Declaration(declaration_type=OneOf(:def, def806))
                    _t1552 = _t1554
                else
                    throw(ParseError("Unexpected token in declaration" * ": " * string(lookahead(parser, 0))))
                end
                _t1549 = _t1552
            end
            _t1546 = _t1549
        end
        _t1543 = _t1546
    end
    result811 = _t1543
    record_span!(parser, span_start810, "Declaration")
    return result811
end

function parse_def(parser::ParserState)::Proto.Def
    span_start815 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "def")
    _t1555 = parse_relation_id(parser)
    relation_id812 = _t1555
    _t1556 = parse_abstraction(parser)
    abstraction813 = _t1556
    if match_lookahead_literal(parser, "(", 0)
        _t1558 = parse_attrs(parser)
        _t1557 = _t1558
    else
        _t1557 = nothing
    end
    attrs814 = _t1557
    consume_literal!(parser, ")")
    _t1559 = Proto.Def(name=relation_id812, body=abstraction813, attrs=(!isnothing(attrs814) ? attrs814 : Proto.Attribute[]))
    result816 = _t1559
    record_span!(parser, span_start815, "Def")
    return result816
end

function parse_relation_id(parser::ParserState)::Proto.RelationId
    span_start820 = span_start(parser)
    if match_lookahead_literal(parser, ":", 0)
        _t1560 = 0
    else
        if match_lookahead_terminal(parser, "UINT128", 0)
            _t1561 = 1
        else
            _t1561 = -1
        end
        _t1560 = _t1561
    end
    prediction817 = _t1560
    if prediction817 == 1
        uint128819 = consume_terminal!(parser, "UINT128")
        _t1562 = Proto.RelationId(uint128819.low, uint128819.high)
    else
        if prediction817 == 0
            consume_literal!(parser, ":")
            symbol818 = consume_terminal!(parser, "SYMBOL")
            _t1563 = relation_id_from_string(parser, symbol818)
        else
            throw(ParseError("Unexpected token in relation_id" * ": " * string(lookahead(parser, 0))))
        end
        _t1562 = _t1563
    end
    result821 = _t1562
    record_span!(parser, span_start820, "RelationId")
    return result821
end

function parse_abstraction(parser::ParserState)::Proto.Abstraction
    span_start824 = span_start(parser)
    consume_literal!(parser, "(")
    _t1564 = parse_bindings(parser)
    bindings822 = _t1564
    _t1565 = parse_formula(parser)
    formula823 = _t1565
    consume_literal!(parser, ")")
    _t1566 = Proto.Abstraction(vars=vcat(bindings822[1], !isnothing(bindings822[2]) ? bindings822[2] : []), value=formula823)
    result825 = _t1566
    record_span!(parser, span_start824, "Abstraction")
    return result825
end

function parse_bindings(parser::ParserState)::Tuple{Vector{Proto.Binding}, Vector{Proto.Binding}}
    consume_literal!(parser, "[")
    xs826 = Proto.Binding[]
    cond827 = match_lookahead_terminal(parser, "SYMBOL", 0)
    while cond827
        _t1567 = parse_binding(parser)
        item828 = _t1567
        push!(xs826, item828)
        cond827 = match_lookahead_terminal(parser, "SYMBOL", 0)
    end
    bindings829 = xs826
    if match_lookahead_literal(parser, "|", 0)
        _t1569 = parse_value_bindings(parser)
        _t1568 = _t1569
    else
        _t1568 = nothing
    end
    value_bindings830 = _t1568
    consume_literal!(parser, "]")
    return (bindings829, (!isnothing(value_bindings830) ? value_bindings830 : Proto.Binding[]),)
end

function parse_binding(parser::ParserState)::Proto.Binding
    span_start833 = span_start(parser)
    symbol831 = consume_terminal!(parser, "SYMBOL")
    consume_literal!(parser, "::")
    _t1570 = parse_type(parser)
    type832 = _t1570
    _t1571 = Proto.Var(name=symbol831)
    _t1572 = Proto.Binding(var=_t1571, var"#type"=type832)
    result834 = _t1572
    record_span!(parser, span_start833, "Binding")
    return result834
end

function parse_type(parser::ParserState)::Proto.var"#Type"
    span_start851 = span_start(parser)
    if match_lookahead_literal(parser, "UNKNOWN", 0)
        _t1573 = 0
    else
        if match_lookahead_literal(parser, "UINT32", 0)
            _t1574 = 13
        else
            if match_lookahead_literal(parser, "UINT128", 0)
                _t1575 = 4
            else
                if match_lookahead_literal(parser, "STRING", 0)
                    _t1576 = 1
                else
                    if match_lookahead_literal(parser, "MISSING", 0)
                        _t1577 = 8
                    else
                        if match_lookahead_literal(parser, "INT32", 0)
                            _t1578 = 11
                        else
                            if match_lookahead_literal(parser, "INT128", 0)
                                _t1579 = 5
                            else
                                if match_lookahead_literal(parser, "INT", 0)
                                    _t1580 = 2
                                else
                                    if match_lookahead_literal(parser, "FLOAT32", 0)
                                        _t1581 = 12
                                    else
                                        if match_lookahead_literal(parser, "FLOAT", 0)
                                            _t1582 = 3
                                        else
                                            if match_lookahead_literal(parser, "DATETIME", 0)
                                                _t1583 = 7
                                            else
                                                if match_lookahead_literal(parser, "DATE", 0)
                                                    _t1584 = 6
                                                else
                                                    if match_lookahead_literal(parser, "BOOLEAN", 0)
                                                        _t1585 = 10
                                                    else
                                                        if match_lookahead_literal(parser, "(", 0)
                                                            if match_lookahead_literal(parser, "FIXED", 1)
                                                                _t1587 = 14
                                                            else
                                                                if match_lookahead_literal(parser, "DECIMAL", 1)
                                                                    _t1588 = 9
                                                                else
                                                                    _t1588 = -1
                                                                end
                                                                _t1587 = _t1588
                                                            end
                                                            _t1586 = _t1587
                                                        else
                                                            _t1586 = -1
                                                        end
                                                        _t1585 = _t1586
                                                    end
                                                    _t1584 = _t1585
                                                end
                                                _t1583 = _t1584
                                            end
                                            _t1582 = _t1583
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
    prediction835 = _t1573
    if prediction835 == 14
        _t1590 = parse_fixed_type(parser)
        fixed_type850 = _t1590
        _t1591 = Proto.var"#Type"(var"#type"=OneOf(:fixed_type, fixed_type850))
        _t1589 = _t1591
    else
        if prediction835 == 13
            _t1593 = parse_uint32_type(parser)
            uint32_type849 = _t1593
            _t1594 = Proto.var"#Type"(var"#type"=OneOf(:uint32_type, uint32_type849))
            _t1592 = _t1594
        else
            if prediction835 == 12
                _t1596 = parse_float32_type(parser)
                float32_type848 = _t1596
                _t1597 = Proto.var"#Type"(var"#type"=OneOf(:float32_type, float32_type848))
                _t1595 = _t1597
            else
                if prediction835 == 11
                    _t1599 = parse_int32_type(parser)
                    int32_type847 = _t1599
                    _t1600 = Proto.var"#Type"(var"#type"=OneOf(:int32_type, int32_type847))
                    _t1598 = _t1600
                else
                    if prediction835 == 10
                        _t1602 = parse_boolean_type(parser)
                        boolean_type846 = _t1602
                        _t1603 = Proto.var"#Type"(var"#type"=OneOf(:boolean_type, boolean_type846))
                        _t1601 = _t1603
                    else
                        if prediction835 == 9
                            _t1605 = parse_decimal_type(parser)
                            decimal_type845 = _t1605
                            _t1606 = Proto.var"#Type"(var"#type"=OneOf(:decimal_type, decimal_type845))
                            _t1604 = _t1606
                        else
                            if prediction835 == 8
                                _t1608 = parse_missing_type(parser)
                                missing_type844 = _t1608
                                _t1609 = Proto.var"#Type"(var"#type"=OneOf(:missing_type, missing_type844))
                                _t1607 = _t1609
                            else
                                if prediction835 == 7
                                    _t1611 = parse_datetime_type(parser)
                                    datetime_type843 = _t1611
                                    _t1612 = Proto.var"#Type"(var"#type"=OneOf(:datetime_type, datetime_type843))
                                    _t1610 = _t1612
                                else
                                    if prediction835 == 6
                                        _t1614 = parse_date_type(parser)
                                        date_type842 = _t1614
                                        _t1615 = Proto.var"#Type"(var"#type"=OneOf(:date_type, date_type842))
                                        _t1613 = _t1615
                                    else
                                        if prediction835 == 5
                                            _t1617 = parse_int128_type(parser)
                                            int128_type841 = _t1617
                                            _t1618 = Proto.var"#Type"(var"#type"=OneOf(:int128_type, int128_type841))
                                            _t1616 = _t1618
                                        else
                                            if prediction835 == 4
                                                _t1620 = parse_uint128_type(parser)
                                                uint128_type840 = _t1620
                                                _t1621 = Proto.var"#Type"(var"#type"=OneOf(:uint128_type, uint128_type840))
                                                _t1619 = _t1621
                                            else
                                                if prediction835 == 3
                                                    _t1623 = parse_float_type(parser)
                                                    float_type839 = _t1623
                                                    _t1624 = Proto.var"#Type"(var"#type"=OneOf(:float_type, float_type839))
                                                    _t1622 = _t1624
                                                else
                                                    if prediction835 == 2
                                                        _t1626 = parse_int_type(parser)
                                                        int_type838 = _t1626
                                                        _t1627 = Proto.var"#Type"(var"#type"=OneOf(:int_type, int_type838))
                                                        _t1625 = _t1627
                                                    else
                                                        if prediction835 == 1
                                                            _t1629 = parse_string_type(parser)
                                                            string_type837 = _t1629
                                                            _t1630 = Proto.var"#Type"(var"#type"=OneOf(:string_type, string_type837))
                                                            _t1628 = _t1630
                                                        else
                                                            if prediction835 == 0
                                                                _t1632 = parse_unspecified_type(parser)
                                                                unspecified_type836 = _t1632
                                                                _t1633 = Proto.var"#Type"(var"#type"=OneOf(:unspecified_type, unspecified_type836))
                                                                _t1631 = _t1633
                                                            else
                                                                throw(ParseError("Unexpected token in type" * ": " * string(lookahead(parser, 0))))
                                                            end
                                                            _t1628 = _t1631
                                                        end
                                                        _t1625 = _t1628
                                                    end
                                                    _t1622 = _t1625
                                                end
                                                _t1619 = _t1622
                                            end
                                            _t1616 = _t1619
                                        end
                                        _t1613 = _t1616
                                    end
                                    _t1610 = _t1613
                                end
                                _t1607 = _t1610
                            end
                            _t1604 = _t1607
                        end
                        _t1601 = _t1604
                    end
                    _t1598 = _t1601
                end
                _t1595 = _t1598
            end
            _t1592 = _t1595
        end
        _t1589 = _t1592
    end
    result852 = _t1589
    record_span!(parser, span_start851, "Type")
    return result852
end

function parse_unspecified_type(parser::ParserState)::Proto.UnspecifiedType
    span_start853 = span_start(parser)
    consume_literal!(parser, "UNKNOWN")
    _t1634 = Proto.UnspecifiedType()
    result854 = _t1634
    record_span!(parser, span_start853, "UnspecifiedType")
    return result854
end

function parse_string_type(parser::ParserState)::Proto.StringType
    span_start855 = span_start(parser)
    consume_literal!(parser, "STRING")
    _t1635 = Proto.StringType()
    result856 = _t1635
    record_span!(parser, span_start855, "StringType")
    return result856
end

function parse_int_type(parser::ParserState)::Proto.IntType
    span_start857 = span_start(parser)
    consume_literal!(parser, "INT")
    _t1636 = Proto.IntType()
    result858 = _t1636
    record_span!(parser, span_start857, "IntType")
    return result858
end

function parse_float_type(parser::ParserState)::Proto.FloatType
    span_start859 = span_start(parser)
    consume_literal!(parser, "FLOAT")
    _t1637 = Proto.FloatType()
    result860 = _t1637
    record_span!(parser, span_start859, "FloatType")
    return result860
end

function parse_uint128_type(parser::ParserState)::Proto.UInt128Type
    span_start861 = span_start(parser)
    consume_literal!(parser, "UINT128")
    _t1638 = Proto.UInt128Type()
    result862 = _t1638
    record_span!(parser, span_start861, "UInt128Type")
    return result862
end

function parse_int128_type(parser::ParserState)::Proto.Int128Type
    span_start863 = span_start(parser)
    consume_literal!(parser, "INT128")
    _t1639 = Proto.Int128Type()
    result864 = _t1639
    record_span!(parser, span_start863, "Int128Type")
    return result864
end

function parse_date_type(parser::ParserState)::Proto.DateType
    span_start865 = span_start(parser)
    consume_literal!(parser, "DATE")
    _t1640 = Proto.DateType()
    result866 = _t1640
    record_span!(parser, span_start865, "DateType")
    return result866
end

function parse_datetime_type(parser::ParserState)::Proto.DateTimeType
    span_start867 = span_start(parser)
    consume_literal!(parser, "DATETIME")
    _t1641 = Proto.DateTimeType()
    result868 = _t1641
    record_span!(parser, span_start867, "DateTimeType")
    return result868
end

function parse_missing_type(parser::ParserState)::Proto.MissingType
    span_start869 = span_start(parser)
    consume_literal!(parser, "MISSING")
    _t1642 = Proto.MissingType()
    result870 = _t1642
    record_span!(parser, span_start869, "MissingType")
    return result870
end

function parse_decimal_type(parser::ParserState)::Proto.DecimalType
    span_start873 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "DECIMAL")
    int871 = consume_terminal!(parser, "INT")
    int_3872 = consume_terminal!(parser, "INT")
    consume_literal!(parser, ")")
    _t1643 = Proto.DecimalType(precision=Int32(int871), scale=Int32(int_3872))
    result874 = _t1643
    record_span!(parser, span_start873, "DecimalType")
    return result874
end

function parse_boolean_type(parser::ParserState)::Proto.BooleanType
    span_start875 = span_start(parser)
    consume_literal!(parser, "BOOLEAN")
    _t1644 = Proto.BooleanType()
    result876 = _t1644
    record_span!(parser, span_start875, "BooleanType")
    return result876
end

function parse_int32_type(parser::ParserState)::Proto.Int32Type
    span_start877 = span_start(parser)
    consume_literal!(parser, "INT32")
    _t1645 = Proto.Int32Type()
    result878 = _t1645
    record_span!(parser, span_start877, "Int32Type")
    return result878
end

function parse_float32_type(parser::ParserState)::Proto.Float32Type
    span_start879 = span_start(parser)
    consume_literal!(parser, "FLOAT32")
    _t1646 = Proto.Float32Type()
    result880 = _t1646
    record_span!(parser, span_start879, "Float32Type")
    return result880
end

function parse_uint32_type(parser::ParserState)::Proto.UInt32Type
    span_start881 = span_start(parser)
    consume_literal!(parser, "UINT32")
    _t1647 = Proto.UInt32Type()
    result882 = _t1647
    record_span!(parser, span_start881, "UInt32Type")
    return result882
end

function parse_fixed_type(parser::ParserState)::Proto.FixedType
    span_start884 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "FIXED")
    int883 = consume_terminal!(parser, "INT")
    consume_literal!(parser, ")")
    _t1648 = Proto.FixedType(length=Int32(int883))
    result885 = _t1648
    record_span!(parser, span_start884, "FixedType")
    return result885
end

function parse_value_bindings(parser::ParserState)::Vector{Proto.Binding}
    consume_literal!(parser, "|")
    xs886 = Proto.Binding[]
    cond887 = match_lookahead_terminal(parser, "SYMBOL", 0)
    while cond887
        _t1649 = parse_binding(parser)
        item888 = _t1649
        push!(xs886, item888)
        cond887 = match_lookahead_terminal(parser, "SYMBOL", 0)
    end
    bindings889 = xs886
    return bindings889
end

function parse_formula(parser::ParserState)::Proto.Formula
    span_start904 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "true", 1)
            _t1651 = 0
        else
            if match_lookahead_literal(parser, "relatom", 1)
                _t1652 = 11
            else
                if match_lookahead_literal(parser, "reduce", 1)
                    _t1653 = 3
                else
                    if match_lookahead_literal(parser, "primitive", 1)
                        _t1654 = 10
                    else
                        if match_lookahead_literal(parser, "pragma", 1)
                            _t1655 = 9
                        else
                            if match_lookahead_literal(parser, "or", 1)
                                _t1656 = 5
                            else
                                if match_lookahead_literal(parser, "not", 1)
                                    _t1657 = 6
                                else
                                    if match_lookahead_literal(parser, "ffi", 1)
                                        _t1658 = 7
                                    else
                                        if match_lookahead_literal(parser, "false", 1)
                                            _t1659 = 1
                                        else
                                            if match_lookahead_literal(parser, "exists", 1)
                                                _t1660 = 2
                                            else
                                                if match_lookahead_literal(parser, "cast", 1)
                                                    _t1661 = 12
                                                else
                                                    if match_lookahead_literal(parser, "atom", 1)
                                                        _t1662 = 8
                                                    else
                                                        if match_lookahead_literal(parser, "and", 1)
                                                            _t1663 = 4
                                                        else
                                                            if match_lookahead_literal(parser, ">=", 1)
                                                                _t1664 = 10
                                                            else
                                                                if match_lookahead_literal(parser, ">", 1)
                                                                    _t1665 = 10
                                                                else
                                                                    if match_lookahead_literal(parser, "=", 1)
                                                                        _t1666 = 10
                                                                    else
                                                                        if match_lookahead_literal(parser, "<=", 1)
                                                                            _t1667 = 10
                                                                        else
                                                                            if match_lookahead_literal(parser, "<", 1)
                                                                                _t1668 = 10
                                                                            else
                                                                                if match_lookahead_literal(parser, "/", 1)
                                                                                    _t1669 = 10
                                                                                else
                                                                                    if match_lookahead_literal(parser, "-", 1)
                                                                                        _t1670 = 10
                                                                                    else
                                                                                        if match_lookahead_literal(parser, "+", 1)
                                                                                            _t1671 = 10
                                                                                        else
                                                                                            if match_lookahead_literal(parser, "*", 1)
                                                                                                _t1672 = 10
                                                                                            else
                                                                                                _t1672 = -1
                                                                                            end
                                                                                            _t1671 = _t1672
                                                                                        end
                                                                                        _t1670 = _t1671
                                                                                    end
                                                                                    _t1669 = _t1670
                                                                                end
                                                                                _t1668 = _t1669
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
    else
        _t1650 = -1
    end
    prediction890 = _t1650
    if prediction890 == 12
        _t1674 = parse_cast(parser)
        cast903 = _t1674
        _t1675 = Proto.Formula(formula_type=OneOf(:cast, cast903))
        _t1673 = _t1675
    else
        if prediction890 == 11
            _t1677 = parse_rel_atom(parser)
            rel_atom902 = _t1677
            _t1678 = Proto.Formula(formula_type=OneOf(:rel_atom, rel_atom902))
            _t1676 = _t1678
        else
            if prediction890 == 10
                _t1680 = parse_primitive(parser)
                primitive901 = _t1680
                _t1681 = Proto.Formula(formula_type=OneOf(:primitive, primitive901))
                _t1679 = _t1681
            else
                if prediction890 == 9
                    _t1683 = parse_pragma(parser)
                    pragma900 = _t1683
                    _t1684 = Proto.Formula(formula_type=OneOf(:pragma, pragma900))
                    _t1682 = _t1684
                else
                    if prediction890 == 8
                        _t1686 = parse_atom(parser)
                        atom899 = _t1686
                        _t1687 = Proto.Formula(formula_type=OneOf(:atom, atom899))
                        _t1685 = _t1687
                    else
                        if prediction890 == 7
                            _t1689 = parse_ffi(parser)
                            ffi898 = _t1689
                            _t1690 = Proto.Formula(formula_type=OneOf(:ffi, ffi898))
                            _t1688 = _t1690
                        else
                            if prediction890 == 6
                                _t1692 = parse_not(parser)
                                not897 = _t1692
                                _t1693 = Proto.Formula(formula_type=OneOf(:not, not897))
                                _t1691 = _t1693
                            else
                                if prediction890 == 5
                                    _t1695 = parse_disjunction(parser)
                                    disjunction896 = _t1695
                                    _t1696 = Proto.Formula(formula_type=OneOf(:disjunction, disjunction896))
                                    _t1694 = _t1696
                                else
                                    if prediction890 == 4
                                        _t1698 = parse_conjunction(parser)
                                        conjunction895 = _t1698
                                        _t1699 = Proto.Formula(formula_type=OneOf(:conjunction, conjunction895))
                                        _t1697 = _t1699
                                    else
                                        if prediction890 == 3
                                            _t1701 = parse_reduce(parser)
                                            reduce894 = _t1701
                                            _t1702 = Proto.Formula(formula_type=OneOf(:reduce, reduce894))
                                            _t1700 = _t1702
                                        else
                                            if prediction890 == 2
                                                _t1704 = parse_exists(parser)
                                                exists893 = _t1704
                                                _t1705 = Proto.Formula(formula_type=OneOf(:exists, exists893))
                                                _t1703 = _t1705
                                            else
                                                if prediction890 == 1
                                                    _t1707 = parse_false(parser)
                                                    false892 = _t1707
                                                    _t1708 = Proto.Formula(formula_type=OneOf(:disjunction, false892))
                                                    _t1706 = _t1708
                                                else
                                                    if prediction890 == 0
                                                        _t1710 = parse_true(parser)
                                                        true891 = _t1710
                                                        _t1711 = Proto.Formula(formula_type=OneOf(:conjunction, true891))
                                                        _t1709 = _t1711
                                                    else
                                                        throw(ParseError("Unexpected token in formula" * ": " * string(lookahead(parser, 0))))
                                                    end
                                                    _t1706 = _t1709
                                                end
                                                _t1703 = _t1706
                                            end
                                            _t1700 = _t1703
                                        end
                                        _t1697 = _t1700
                                    end
                                    _t1694 = _t1697
                                end
                                _t1691 = _t1694
                            end
                            _t1688 = _t1691
                        end
                        _t1685 = _t1688
                    end
                    _t1682 = _t1685
                end
                _t1679 = _t1682
            end
            _t1676 = _t1679
        end
        _t1673 = _t1676
    end
    result905 = _t1673
    record_span!(parser, span_start904, "Formula")
    return result905
end

function parse_true(parser::ParserState)::Proto.Conjunction
    span_start906 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "true")
    consume_literal!(parser, ")")
    _t1712 = Proto.Conjunction(args=Proto.Formula[])
    result907 = _t1712
    record_span!(parser, span_start906, "Conjunction")
    return result907
end

function parse_false(parser::ParserState)::Proto.Disjunction
    span_start908 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "false")
    consume_literal!(parser, ")")
    _t1713 = Proto.Disjunction(args=Proto.Formula[])
    result909 = _t1713
    record_span!(parser, span_start908, "Disjunction")
    return result909
end

function parse_exists(parser::ParserState)::Proto.Exists
    span_start912 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "exists")
    _t1714 = parse_bindings(parser)
    bindings910 = _t1714
    _t1715 = parse_formula(parser)
    formula911 = _t1715
    consume_literal!(parser, ")")
    _t1716 = Proto.Abstraction(vars=vcat(bindings910[1], !isnothing(bindings910[2]) ? bindings910[2] : []), value=formula911)
    _t1717 = Proto.Exists(body=_t1716)
    result913 = _t1717
    record_span!(parser, span_start912, "Exists")
    return result913
end

function parse_reduce(parser::ParserState)::Proto.Reduce
    span_start917 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "reduce")
    _t1718 = parse_abstraction(parser)
    abstraction914 = _t1718
    _t1719 = parse_abstraction(parser)
    abstraction_3915 = _t1719
    _t1720 = parse_terms(parser)
    terms916 = _t1720
    consume_literal!(parser, ")")
    _t1721 = Proto.Reduce(op=abstraction914, body=abstraction_3915, terms=terms916)
    result918 = _t1721
    record_span!(parser, span_start917, "Reduce")
    return result918
end

function parse_terms(parser::ParserState)::Vector{Proto.Term}
    consume_literal!(parser, "(")
    consume_literal!(parser, "terms")
    xs919 = Proto.Term[]
    cond920 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    while cond920
        _t1722 = parse_term(parser)
        item921 = _t1722
        push!(xs919, item921)
        cond920 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    end
    terms922 = xs919
    consume_literal!(parser, ")")
    return terms922
end

function parse_term(parser::ParserState)::Proto.Term
    span_start926 = span_start(parser)
    if match_lookahead_literal(parser, "true", 0)
        _t1723 = 1
    else
        if match_lookahead_literal(parser, "missing", 0)
            _t1724 = 1
        else
            if match_lookahead_literal(parser, "false", 0)
                _t1725 = 1
            else
                if match_lookahead_literal(parser, "(", 0)
                    _t1726 = 1
                else
                    if match_lookahead_terminal(parser, "SYMBOL", 0)
                        _t1727 = 0
                    else
                        if match_lookahead_terminal(parser, "UINT32", 0)
                            _t1728 = 1
                        else
                            if match_lookahead_terminal(parser, "UINT128", 0)
                                _t1729 = 1
                            else
                                if match_lookahead_terminal(parser, "STRING", 0)
                                    _t1730 = 1
                                else
                                    if match_lookahead_terminal(parser, "INT32", 0)
                                        _t1731 = 1
                                    else
                                        if match_lookahead_terminal(parser, "INT128", 0)
                                            _t1732 = 1
                                        else
                                            if match_lookahead_terminal(parser, "INT", 0)
                                                _t1733 = 1
                                            else
                                                if match_lookahead_terminal(parser, "FLOAT32", 0)
                                                    _t1734 = 1
                                                else
                                                    if match_lookahead_terminal(parser, "FLOAT", 0)
                                                        _t1735 = 1
                                                    else
                                                        if match_lookahead_terminal(parser, "DECIMAL", 0)
                                                            _t1736 = 1
                                                        else
                                                            _t1736 = -1
                                                        end
                                                        _t1735 = _t1736
                                                    end
                                                    _t1734 = _t1735
                                                end
                                                _t1733 = _t1734
                                            end
                                            _t1732 = _t1733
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
    prediction923 = _t1723
    if prediction923 == 1
        _t1738 = parse_value(parser)
        value925 = _t1738
        _t1739 = Proto.Term(term_type=OneOf(:constant, value925))
        _t1737 = _t1739
    else
        if prediction923 == 0
            _t1741 = parse_var(parser)
            var924 = _t1741
            _t1742 = Proto.Term(term_type=OneOf(:var, var924))
            _t1740 = _t1742
        else
            throw(ParseError("Unexpected token in term" * ": " * string(lookahead(parser, 0))))
        end
        _t1737 = _t1740
    end
    result927 = _t1737
    record_span!(parser, span_start926, "Term")
    return result927
end

function parse_var(parser::ParserState)::Proto.Var
    span_start929 = span_start(parser)
    symbol928 = consume_terminal!(parser, "SYMBOL")
    _t1743 = Proto.Var(name=symbol928)
    result930 = _t1743
    record_span!(parser, span_start929, "Var")
    return result930
end

function parse_value(parser::ParserState)::Proto.Value
    span_start944 = span_start(parser)
    if match_lookahead_literal(parser, "true", 0)
        _t1744 = 12
    else
        if match_lookahead_literal(parser, "missing", 0)
            _t1745 = 11
        else
            if match_lookahead_literal(parser, "false", 0)
                _t1746 = 12
            else
                if match_lookahead_literal(parser, "(", 0)
                    if match_lookahead_literal(parser, "datetime", 1)
                        _t1748 = 1
                    else
                        if match_lookahead_literal(parser, "date", 1)
                            _t1749 = 0
                        else
                            _t1749 = -1
                        end
                        _t1748 = _t1749
                    end
                    _t1747 = _t1748
                else
                    if match_lookahead_terminal(parser, "UINT32", 0)
                        _t1750 = 7
                    else
                        if match_lookahead_terminal(parser, "UINT128", 0)
                            _t1751 = 8
                        else
                            if match_lookahead_terminal(parser, "STRING", 0)
                                _t1752 = 2
                            else
                                if match_lookahead_terminal(parser, "INT32", 0)
                                    _t1753 = 3
                                else
                                    if match_lookahead_terminal(parser, "INT128", 0)
                                        _t1754 = 9
                                    else
                                        if match_lookahead_terminal(parser, "INT", 0)
                                            _t1755 = 4
                                        else
                                            if match_lookahead_terminal(parser, "FLOAT32", 0)
                                                _t1756 = 5
                                            else
                                                if match_lookahead_terminal(parser, "FLOAT", 0)
                                                    _t1757 = 6
                                                else
                                                    if match_lookahead_terminal(parser, "DECIMAL", 0)
                                                        _t1758 = 10
                                                    else
                                                        _t1758 = -1
                                                    end
                                                    _t1757 = _t1758
                                                end
                                                _t1756 = _t1757
                                            end
                                            _t1755 = _t1756
                                        end
                                        _t1754 = _t1755
                                    end
                                    _t1753 = _t1754
                                end
                                _t1752 = _t1753
                            end
                            _t1751 = _t1752
                        end
                        _t1750 = _t1751
                    end
                    _t1747 = _t1750
                end
                _t1746 = _t1747
            end
            _t1745 = _t1746
        end
        _t1744 = _t1745
    end
    prediction931 = _t1744
    if prediction931 == 12
        _t1760 = parse_boolean_value(parser)
        boolean_value943 = _t1760
        _t1761 = Proto.Value(value=OneOf(:boolean_value, boolean_value943))
        _t1759 = _t1761
    else
        if prediction931 == 11
            consume_literal!(parser, "missing")
            _t1763 = Proto.MissingValue()
            _t1764 = Proto.Value(value=OneOf(:missing_value, _t1763))
            _t1762 = _t1764
        else
            if prediction931 == 10
                formatted_decimal942 = consume_terminal!(parser, "DECIMAL")
                _t1766 = Proto.Value(value=OneOf(:decimal_value, formatted_decimal942))
                _t1765 = _t1766
            else
                if prediction931 == 9
                    formatted_int128941 = consume_terminal!(parser, "INT128")
                    _t1768 = Proto.Value(value=OneOf(:int128_value, formatted_int128941))
                    _t1767 = _t1768
                else
                    if prediction931 == 8
                        formatted_uint128940 = consume_terminal!(parser, "UINT128")
                        _t1770 = Proto.Value(value=OneOf(:uint128_value, formatted_uint128940))
                        _t1769 = _t1770
                    else
                        if prediction931 == 7
                            formatted_uint32939 = consume_terminal!(parser, "UINT32")
                            _t1772 = Proto.Value(value=OneOf(:uint32_value, formatted_uint32939))
                            _t1771 = _t1772
                        else
                            if prediction931 == 6
                                formatted_float938 = consume_terminal!(parser, "FLOAT")
                                _t1774 = Proto.Value(value=OneOf(:float_value, formatted_float938))
                                _t1773 = _t1774
                            else
                                if prediction931 == 5
                                    formatted_float32937 = consume_terminal!(parser, "FLOAT32")
                                    _t1776 = Proto.Value(value=OneOf(:float32_value, formatted_float32937))
                                    _t1775 = _t1776
                                else
                                    if prediction931 == 4
                                        formatted_int936 = consume_terminal!(parser, "INT")
                                        _t1778 = Proto.Value(value=OneOf(:int_value, formatted_int936))
                                        _t1777 = _t1778
                                    else
                                        if prediction931 == 3
                                            formatted_int32935 = consume_terminal!(parser, "INT32")
                                            _t1780 = Proto.Value(value=OneOf(:int32_value, formatted_int32935))
                                            _t1779 = _t1780
                                        else
                                            if prediction931 == 2
                                                formatted_string934 = consume_terminal!(parser, "STRING")
                                                _t1782 = Proto.Value(value=OneOf(:string_value, formatted_string934))
                                                _t1781 = _t1782
                                            else
                                                if prediction931 == 1
                                                    _t1784 = parse_datetime(parser)
                                                    datetime933 = _t1784
                                                    _t1785 = Proto.Value(value=OneOf(:datetime_value, datetime933))
                                                    _t1783 = _t1785
                                                else
                                                    if prediction931 == 0
                                                        _t1787 = parse_date(parser)
                                                        date932 = _t1787
                                                        _t1788 = Proto.Value(value=OneOf(:date_value, date932))
                                                        _t1786 = _t1788
                                                    else
                                                        throw(ParseError("Unexpected token in value" * ": " * string(lookahead(parser, 0))))
                                                    end
                                                    _t1783 = _t1786
                                                end
                                                _t1781 = _t1783
                                            end
                                            _t1779 = _t1781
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
            _t1762 = _t1765
        end
        _t1759 = _t1762
    end
    result945 = _t1759
    record_span!(parser, span_start944, "Value")
    return result945
end

function parse_date(parser::ParserState)::Proto.DateValue
    span_start949 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "date")
    formatted_int946 = consume_terminal!(parser, "INT")
    formatted_int_3947 = consume_terminal!(parser, "INT")
    formatted_int_4948 = consume_terminal!(parser, "INT")
    consume_literal!(parser, ")")
    _t1789 = Proto.DateValue(year=Int32(formatted_int946), month=Int32(formatted_int_3947), day=Int32(formatted_int_4948))
    result950 = _t1789
    record_span!(parser, span_start949, "DateValue")
    return result950
end

function parse_datetime(parser::ParserState)::Proto.DateTimeValue
    span_start958 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "datetime")
    formatted_int951 = consume_terminal!(parser, "INT")
    formatted_int_3952 = consume_terminal!(parser, "INT")
    formatted_int_4953 = consume_terminal!(parser, "INT")
    formatted_int_5954 = consume_terminal!(parser, "INT")
    formatted_int_6955 = consume_terminal!(parser, "INT")
    formatted_int_7956 = consume_terminal!(parser, "INT")
    if match_lookahead_terminal(parser, "INT", 0)
        _t1790 = consume_terminal!(parser, "INT")
    else
        _t1790 = nothing
    end
    formatted_int_8957 = _t1790
    consume_literal!(parser, ")")
    _t1791 = Proto.DateTimeValue(year=Int32(formatted_int951), month=Int32(formatted_int_3952), day=Int32(formatted_int_4953), hour=Int32(formatted_int_5954), minute=Int32(formatted_int_6955), second=Int32(formatted_int_7956), microsecond=Int32((!isnothing(formatted_int_8957) ? formatted_int_8957 : 0)))
    result959 = _t1791
    record_span!(parser, span_start958, "DateTimeValue")
    return result959
end

function parse_conjunction(parser::ParserState)::Proto.Conjunction
    span_start964 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "and")
    xs960 = Proto.Formula[]
    cond961 = match_lookahead_literal(parser, "(", 0)
    while cond961
        _t1792 = parse_formula(parser)
        item962 = _t1792
        push!(xs960, item962)
        cond961 = match_lookahead_literal(parser, "(", 0)
    end
    formulas963 = xs960
    consume_literal!(parser, ")")
    _t1793 = Proto.Conjunction(args=formulas963)
    result965 = _t1793
    record_span!(parser, span_start964, "Conjunction")
    return result965
end

function parse_disjunction(parser::ParserState)::Proto.Disjunction
    span_start970 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "or")
    xs966 = Proto.Formula[]
    cond967 = match_lookahead_literal(parser, "(", 0)
    while cond967
        _t1794 = parse_formula(parser)
        item968 = _t1794
        push!(xs966, item968)
        cond967 = match_lookahead_literal(parser, "(", 0)
    end
    formulas969 = xs966
    consume_literal!(parser, ")")
    _t1795 = Proto.Disjunction(args=formulas969)
    result971 = _t1795
    record_span!(parser, span_start970, "Disjunction")
    return result971
end

function parse_not(parser::ParserState)::Proto.Not
    span_start973 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "not")
    _t1796 = parse_formula(parser)
    formula972 = _t1796
    consume_literal!(parser, ")")
    _t1797 = Proto.Not(arg=formula972)
    result974 = _t1797
    record_span!(parser, span_start973, "Not")
    return result974
end

function parse_ffi(parser::ParserState)::Proto.FFI
    span_start978 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "ffi")
    _t1798 = parse_name(parser)
    name975 = _t1798
    _t1799 = parse_ffi_args(parser)
    ffi_args976 = _t1799
    _t1800 = parse_terms(parser)
    terms977 = _t1800
    consume_literal!(parser, ")")
    _t1801 = Proto.FFI(name=name975, args=ffi_args976, terms=terms977)
    result979 = _t1801
    record_span!(parser, span_start978, "FFI")
    return result979
end

function parse_name(parser::ParserState)::String
    consume_literal!(parser, ":")
    symbol980 = consume_terminal!(parser, "SYMBOL")
    return symbol980
end

function parse_ffi_args(parser::ParserState)::Vector{Proto.Abstraction}
    consume_literal!(parser, "(")
    consume_literal!(parser, "args")
    xs981 = Proto.Abstraction[]
    cond982 = match_lookahead_literal(parser, "(", 0)
    while cond982
        _t1802 = parse_abstraction(parser)
        item983 = _t1802
        push!(xs981, item983)
        cond982 = match_lookahead_literal(parser, "(", 0)
    end
    abstractions984 = xs981
    consume_literal!(parser, ")")
    return abstractions984
end

function parse_atom(parser::ParserState)::Proto.Atom
    span_start990 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "atom")
    _t1803 = parse_relation_id(parser)
    relation_id985 = _t1803
    xs986 = Proto.Term[]
    cond987 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    while cond987
        _t1804 = parse_term(parser)
        item988 = _t1804
        push!(xs986, item988)
        cond987 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    end
    terms989 = xs986
    consume_literal!(parser, ")")
    _t1805 = Proto.Atom(name=relation_id985, terms=terms989)
    result991 = _t1805
    record_span!(parser, span_start990, "Atom")
    return result991
end

function parse_pragma(parser::ParserState)::Proto.Pragma
    span_start997 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "pragma")
    _t1806 = parse_name(parser)
    name992 = _t1806
    xs993 = Proto.Term[]
    cond994 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    while cond994
        _t1807 = parse_term(parser)
        item995 = _t1807
        push!(xs993, item995)
        cond994 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    end
    terms996 = xs993
    consume_literal!(parser, ")")
    _t1808 = Proto.Pragma(name=name992, terms=terms996)
    result998 = _t1808
    record_span!(parser, span_start997, "Pragma")
    return result998
end

function parse_primitive(parser::ParserState)::Proto.Primitive
    span_start1014 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "primitive", 1)
            _t1810 = 9
        else
            if match_lookahead_literal(parser, ">=", 1)
                _t1811 = 4
            else
                if match_lookahead_literal(parser, ">", 1)
                    _t1812 = 3
                else
                    if match_lookahead_literal(parser, "=", 1)
                        _t1813 = 0
                    else
                        if match_lookahead_literal(parser, "<=", 1)
                            _t1814 = 2
                        else
                            if match_lookahead_literal(parser, "<", 1)
                                _t1815 = 1
                            else
                                if match_lookahead_literal(parser, "/", 1)
                                    _t1816 = 8
                                else
                                    if match_lookahead_literal(parser, "-", 1)
                                        _t1817 = 6
                                    else
                                        if match_lookahead_literal(parser, "+", 1)
                                            _t1818 = 5
                                        else
                                            if match_lookahead_literal(parser, "*", 1)
                                                _t1819 = 7
                                            else
                                                _t1819 = -1
                                            end
                                            _t1818 = _t1819
                                        end
                                        _t1817 = _t1818
                                    end
                                    _t1816 = _t1817
                                end
                                _t1815 = _t1816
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
    else
        _t1809 = -1
    end
    prediction999 = _t1809
    if prediction999 == 9
        consume_literal!(parser, "(")
        consume_literal!(parser, "primitive")
        _t1821 = parse_name(parser)
        name1009 = _t1821
        xs1010 = Proto.RelTerm[]
        cond1011 = ((((((((((((((match_lookahead_literal(parser, "#", 0) || match_lookahead_literal(parser, "(", 0)) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
        while cond1011
            _t1822 = parse_rel_term(parser)
            item1012 = _t1822
            push!(xs1010, item1012)
            cond1011 = ((((((((((((((match_lookahead_literal(parser, "#", 0) || match_lookahead_literal(parser, "(", 0)) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
        end
        rel_terms1013 = xs1010
        consume_literal!(parser, ")")
        _t1823 = Proto.Primitive(name=name1009, terms=rel_terms1013)
        _t1820 = _t1823
    else
        if prediction999 == 8
            _t1825 = parse_divide(parser)
            divide1008 = _t1825
            _t1824 = divide1008
        else
            if prediction999 == 7
                _t1827 = parse_multiply(parser)
                multiply1007 = _t1827
                _t1826 = multiply1007
            else
                if prediction999 == 6
                    _t1829 = parse_minus(parser)
                    minus1006 = _t1829
                    _t1828 = minus1006
                else
                    if prediction999 == 5
                        _t1831 = parse_add(parser)
                        add1005 = _t1831
                        _t1830 = add1005
                    else
                        if prediction999 == 4
                            _t1833 = parse_gt_eq(parser)
                            gt_eq1004 = _t1833
                            _t1832 = gt_eq1004
                        else
                            if prediction999 == 3
                                _t1835 = parse_gt(parser)
                                gt1003 = _t1835
                                _t1834 = gt1003
                            else
                                if prediction999 == 2
                                    _t1837 = parse_lt_eq(parser)
                                    lt_eq1002 = _t1837
                                    _t1836 = lt_eq1002
                                else
                                    if prediction999 == 1
                                        _t1839 = parse_lt(parser)
                                        lt1001 = _t1839
                                        _t1838 = lt1001
                                    else
                                        if prediction999 == 0
                                            _t1841 = parse_eq(parser)
                                            eq1000 = _t1841
                                            _t1840 = eq1000
                                        else
                                            throw(ParseError("Unexpected token in primitive" * ": " * string(lookahead(parser, 0))))
                                        end
                                        _t1838 = _t1840
                                    end
                                    _t1836 = _t1838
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
        _t1820 = _t1824
    end
    result1015 = _t1820
    record_span!(parser, span_start1014, "Primitive")
    return result1015
end

function parse_eq(parser::ParserState)::Proto.Primitive
    span_start1018 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "=")
    _t1842 = parse_term(parser)
    term1016 = _t1842
    _t1843 = parse_term(parser)
    term_31017 = _t1843
    consume_literal!(parser, ")")
    _t1844 = Proto.RelTerm(rel_term_type=OneOf(:term, term1016))
    _t1845 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31017))
    _t1846 = Proto.Primitive(name="rel_primitive_eq", terms=Proto.RelTerm[_t1844, _t1845])
    result1019 = _t1846
    record_span!(parser, span_start1018, "Primitive")
    return result1019
end

function parse_lt(parser::ParserState)::Proto.Primitive
    span_start1022 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "<")
    _t1847 = parse_term(parser)
    term1020 = _t1847
    _t1848 = parse_term(parser)
    term_31021 = _t1848
    consume_literal!(parser, ")")
    _t1849 = Proto.RelTerm(rel_term_type=OneOf(:term, term1020))
    _t1850 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31021))
    _t1851 = Proto.Primitive(name="rel_primitive_lt_monotype", terms=Proto.RelTerm[_t1849, _t1850])
    result1023 = _t1851
    record_span!(parser, span_start1022, "Primitive")
    return result1023
end

function parse_lt_eq(parser::ParserState)::Proto.Primitive
    span_start1026 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "<=")
    _t1852 = parse_term(parser)
    term1024 = _t1852
    _t1853 = parse_term(parser)
    term_31025 = _t1853
    consume_literal!(parser, ")")
    _t1854 = Proto.RelTerm(rel_term_type=OneOf(:term, term1024))
    _t1855 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31025))
    _t1856 = Proto.Primitive(name="rel_primitive_lt_eq_monotype", terms=Proto.RelTerm[_t1854, _t1855])
    result1027 = _t1856
    record_span!(parser, span_start1026, "Primitive")
    return result1027
end

function parse_gt(parser::ParserState)::Proto.Primitive
    span_start1030 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, ">")
    _t1857 = parse_term(parser)
    term1028 = _t1857
    _t1858 = parse_term(parser)
    term_31029 = _t1858
    consume_literal!(parser, ")")
    _t1859 = Proto.RelTerm(rel_term_type=OneOf(:term, term1028))
    _t1860 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31029))
    _t1861 = Proto.Primitive(name="rel_primitive_gt_monotype", terms=Proto.RelTerm[_t1859, _t1860])
    result1031 = _t1861
    record_span!(parser, span_start1030, "Primitive")
    return result1031
end

function parse_gt_eq(parser::ParserState)::Proto.Primitive
    span_start1034 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, ">=")
    _t1862 = parse_term(parser)
    term1032 = _t1862
    _t1863 = parse_term(parser)
    term_31033 = _t1863
    consume_literal!(parser, ")")
    _t1864 = Proto.RelTerm(rel_term_type=OneOf(:term, term1032))
    _t1865 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31033))
    _t1866 = Proto.Primitive(name="rel_primitive_gt_eq_monotype", terms=Proto.RelTerm[_t1864, _t1865])
    result1035 = _t1866
    record_span!(parser, span_start1034, "Primitive")
    return result1035
end

function parse_add(parser::ParserState)::Proto.Primitive
    span_start1039 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "+")
    _t1867 = parse_term(parser)
    term1036 = _t1867
    _t1868 = parse_term(parser)
    term_31037 = _t1868
    _t1869 = parse_term(parser)
    term_41038 = _t1869
    consume_literal!(parser, ")")
    _t1870 = Proto.RelTerm(rel_term_type=OneOf(:term, term1036))
    _t1871 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31037))
    _t1872 = Proto.RelTerm(rel_term_type=OneOf(:term, term_41038))
    _t1873 = Proto.Primitive(name="rel_primitive_add_monotype", terms=Proto.RelTerm[_t1870, _t1871, _t1872])
    result1040 = _t1873
    record_span!(parser, span_start1039, "Primitive")
    return result1040
end

function parse_minus(parser::ParserState)::Proto.Primitive
    span_start1044 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "-")
    _t1874 = parse_term(parser)
    term1041 = _t1874
    _t1875 = parse_term(parser)
    term_31042 = _t1875
    _t1876 = parse_term(parser)
    term_41043 = _t1876
    consume_literal!(parser, ")")
    _t1877 = Proto.RelTerm(rel_term_type=OneOf(:term, term1041))
    _t1878 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31042))
    _t1879 = Proto.RelTerm(rel_term_type=OneOf(:term, term_41043))
    _t1880 = Proto.Primitive(name="rel_primitive_subtract_monotype", terms=Proto.RelTerm[_t1877, _t1878, _t1879])
    result1045 = _t1880
    record_span!(parser, span_start1044, "Primitive")
    return result1045
end

function parse_multiply(parser::ParserState)::Proto.Primitive
    span_start1049 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "*")
    _t1881 = parse_term(parser)
    term1046 = _t1881
    _t1882 = parse_term(parser)
    term_31047 = _t1882
    _t1883 = parse_term(parser)
    term_41048 = _t1883
    consume_literal!(parser, ")")
    _t1884 = Proto.RelTerm(rel_term_type=OneOf(:term, term1046))
    _t1885 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31047))
    _t1886 = Proto.RelTerm(rel_term_type=OneOf(:term, term_41048))
    _t1887 = Proto.Primitive(name="rel_primitive_multiply_monotype", terms=Proto.RelTerm[_t1884, _t1885, _t1886])
    result1050 = _t1887
    record_span!(parser, span_start1049, "Primitive")
    return result1050
end

function parse_divide(parser::ParserState)::Proto.Primitive
    span_start1054 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "/")
    _t1888 = parse_term(parser)
    term1051 = _t1888
    _t1889 = parse_term(parser)
    term_31052 = _t1889
    _t1890 = parse_term(parser)
    term_41053 = _t1890
    consume_literal!(parser, ")")
    _t1891 = Proto.RelTerm(rel_term_type=OneOf(:term, term1051))
    _t1892 = Proto.RelTerm(rel_term_type=OneOf(:term, term_31052))
    _t1893 = Proto.RelTerm(rel_term_type=OneOf(:term, term_41053))
    _t1894 = Proto.Primitive(name="rel_primitive_divide_monotype", terms=Proto.RelTerm[_t1891, _t1892, _t1893])
    result1055 = _t1894
    record_span!(parser, span_start1054, "Primitive")
    return result1055
end

function parse_rel_term(parser::ParserState)::Proto.RelTerm
    span_start1059 = span_start(parser)
    if match_lookahead_literal(parser, "true", 0)
        _t1895 = 1
    else
        if match_lookahead_literal(parser, "missing", 0)
            _t1896 = 1
        else
            if match_lookahead_literal(parser, "false", 0)
                _t1897 = 1
            else
                if match_lookahead_literal(parser, "(", 0)
                    _t1898 = 1
                else
                    if match_lookahead_literal(parser, "#", 0)
                        _t1899 = 0
                    else
                        if match_lookahead_terminal(parser, "SYMBOL", 0)
                            _t1900 = 1
                        else
                            if match_lookahead_terminal(parser, "UINT32", 0)
                                _t1901 = 1
                            else
                                if match_lookahead_terminal(parser, "UINT128", 0)
                                    _t1902 = 1
                                else
                                    if match_lookahead_terminal(parser, "STRING", 0)
                                        _t1903 = 1
                                    else
                                        if match_lookahead_terminal(parser, "INT32", 0)
                                            _t1904 = 1
                                        else
                                            if match_lookahead_terminal(parser, "INT128", 0)
                                                _t1905 = 1
                                            else
                                                if match_lookahead_terminal(parser, "INT", 0)
                                                    _t1906 = 1
                                                else
                                                    if match_lookahead_terminal(parser, "FLOAT32", 0)
                                                        _t1907 = 1
                                                    else
                                                        if match_lookahead_terminal(parser, "FLOAT", 0)
                                                            _t1908 = 1
                                                        else
                                                            if match_lookahead_terminal(parser, "DECIMAL", 0)
                                                                _t1909 = 1
                                                            else
                                                                _t1909 = -1
                                                            end
                                                            _t1908 = _t1909
                                                        end
                                                        _t1907 = _t1908
                                                    end
                                                    _t1906 = _t1907
                                                end
                                                _t1905 = _t1906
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
    prediction1056 = _t1895
    if prediction1056 == 1
        _t1911 = parse_term(parser)
        term1058 = _t1911
        _t1912 = Proto.RelTerm(rel_term_type=OneOf(:term, term1058))
        _t1910 = _t1912
    else
        if prediction1056 == 0
            _t1914 = parse_specialized_value(parser)
            specialized_value1057 = _t1914
            _t1915 = Proto.RelTerm(rel_term_type=OneOf(:specialized_value, specialized_value1057))
            _t1913 = _t1915
        else
            throw(ParseError("Unexpected token in rel_term" * ": " * string(lookahead(parser, 0))))
        end
        _t1910 = _t1913
    end
    result1060 = _t1910
    record_span!(parser, span_start1059, "RelTerm")
    return result1060
end

function parse_specialized_value(parser::ParserState)::Proto.Value
    span_start1062 = span_start(parser)
    consume_literal!(parser, "#")
    _t1916 = parse_raw_value(parser)
    raw_value1061 = _t1916
    result1063 = raw_value1061
    record_span!(parser, span_start1062, "Value")
    return result1063
end

function parse_rel_atom(parser::ParserState)::Proto.RelAtom
    span_start1069 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "relatom")
    _t1917 = parse_name(parser)
    name1064 = _t1917
    xs1065 = Proto.RelTerm[]
    cond1066 = ((((((((((((((match_lookahead_literal(parser, "#", 0) || match_lookahead_literal(parser, "(", 0)) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    while cond1066
        _t1918 = parse_rel_term(parser)
        item1067 = _t1918
        push!(xs1065, item1067)
        cond1066 = ((((((((((((((match_lookahead_literal(parser, "#", 0) || match_lookahead_literal(parser, "(", 0)) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0)) || match_lookahead_terminal(parser, "SYMBOL", 0))
    end
    rel_terms1068 = xs1065
    consume_literal!(parser, ")")
    _t1919 = Proto.RelAtom(name=name1064, terms=rel_terms1068)
    result1070 = _t1919
    record_span!(parser, span_start1069, "RelAtom")
    return result1070
end

function parse_cast(parser::ParserState)::Proto.Cast
    span_start1073 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "cast")
    _t1920 = parse_term(parser)
    term1071 = _t1920
    _t1921 = parse_term(parser)
    term_31072 = _t1921
    consume_literal!(parser, ")")
    _t1922 = Proto.Cast(input=term1071, result=term_31072)
    result1074 = _t1922
    record_span!(parser, span_start1073, "Cast")
    return result1074
end

function parse_attrs(parser::ParserState)::Vector{Proto.Attribute}
    consume_literal!(parser, "(")
    consume_literal!(parser, "attrs")
    xs1075 = Proto.Attribute[]
    cond1076 = match_lookahead_literal(parser, "(", 0)
    while cond1076
        _t1923 = parse_attribute(parser)
        item1077 = _t1923
        push!(xs1075, item1077)
        cond1076 = match_lookahead_literal(parser, "(", 0)
    end
    attributes1078 = xs1075
    consume_literal!(parser, ")")
    return attributes1078
end

function parse_attribute(parser::ParserState)::Proto.Attribute
    span_start1084 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "attribute")
    _t1924 = parse_name(parser)
    name1079 = _t1924
    xs1080 = Proto.Value[]
    cond1081 = ((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0))
    while cond1081
        _t1925 = parse_raw_value(parser)
        item1082 = _t1925
        push!(xs1080, item1082)
        cond1081 = ((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "false", 0)) || match_lookahead_literal(parser, "missing", 0)) || match_lookahead_literal(parser, "true", 0)) || match_lookahead_terminal(parser, "DECIMAL", 0)) || match_lookahead_terminal(parser, "FLOAT", 0)) || match_lookahead_terminal(parser, "FLOAT32", 0)) || match_lookahead_terminal(parser, "INT", 0)) || match_lookahead_terminal(parser, "INT128", 0)) || match_lookahead_terminal(parser, "INT32", 0)) || match_lookahead_terminal(parser, "STRING", 0)) || match_lookahead_terminal(parser, "UINT128", 0)) || match_lookahead_terminal(parser, "UINT32", 0))
    end
    raw_values1083 = xs1080
    consume_literal!(parser, ")")
    _t1926 = Proto.Attribute(name=name1079, args=raw_values1083)
    result1085 = _t1926
    record_span!(parser, span_start1084, "Attribute")
    return result1085
end

function parse_algorithm(parser::ParserState)::Proto.Algorithm
    span_start1092 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "algorithm")
    xs1086 = Proto.RelationId[]
    cond1087 = (match_lookahead_literal(parser, ":", 0) || match_lookahead_terminal(parser, "UINT128", 0))
    while cond1087
        _t1927 = parse_relation_id(parser)
        item1088 = _t1927
        push!(xs1086, item1088)
        cond1087 = (match_lookahead_literal(parser, ":", 0) || match_lookahead_terminal(parser, "UINT128", 0))
    end
    relation_ids1089 = xs1086
    _t1928 = parse_script(parser)
    script1090 = _t1928
    if match_lookahead_literal(parser, "(", 0)
        _t1930 = parse_attrs(parser)
        _t1929 = _t1930
    else
        _t1929 = nothing
    end
    attrs1091 = _t1929
    consume_literal!(parser, ")")
    _t1931 = Proto.Algorithm(var"#global"=relation_ids1089, body=script1090, attrs=(!isnothing(attrs1091) ? attrs1091 : Proto.Attribute[]))
    result1093 = _t1931
    record_span!(parser, span_start1092, "Algorithm")
    return result1093
end

function parse_script(parser::ParserState)::Proto.Script
    span_start1098 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "script")
    xs1094 = Proto.Construct[]
    cond1095 = match_lookahead_literal(parser, "(", 0)
    while cond1095
        _t1932 = parse_construct(parser)
        item1096 = _t1932
        push!(xs1094, item1096)
        cond1095 = match_lookahead_literal(parser, "(", 0)
    end
    constructs1097 = xs1094
    consume_literal!(parser, ")")
    _t1933 = Proto.Script(constructs=constructs1097)
    result1099 = _t1933
    record_span!(parser, span_start1098, "Script")
    return result1099
end

function parse_construct(parser::ParserState)::Proto.Construct
    span_start1103 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "upsert", 1)
            _t1935 = 1
        else
            if match_lookahead_literal(parser, "monus", 1)
                _t1936 = 1
            else
                if match_lookahead_literal(parser, "monoid", 1)
                    _t1937 = 1
                else
                    if match_lookahead_literal(parser, "loop", 1)
                        _t1938 = 0
                    else
                        if match_lookahead_literal(parser, "break", 1)
                            _t1939 = 1
                        else
                            if match_lookahead_literal(parser, "assign", 1)
                                _t1940 = 1
                            else
                                _t1940 = -1
                            end
                            _t1939 = _t1940
                        end
                        _t1938 = _t1939
                    end
                    _t1937 = _t1938
                end
                _t1936 = _t1937
            end
            _t1935 = _t1936
        end
        _t1934 = _t1935
    else
        _t1934 = -1
    end
    prediction1100 = _t1934
    if prediction1100 == 1
        _t1942 = parse_instruction(parser)
        instruction1102 = _t1942
        _t1943 = Proto.Construct(construct_type=OneOf(:instruction, instruction1102))
        _t1941 = _t1943
    else
        if prediction1100 == 0
            _t1945 = parse_loop(parser)
            loop1101 = _t1945
            _t1946 = Proto.Construct(construct_type=OneOf(:loop, loop1101))
            _t1944 = _t1946
        else
            throw(ParseError("Unexpected token in construct" * ": " * string(lookahead(parser, 0))))
        end
        _t1941 = _t1944
    end
    result1104 = _t1941
    record_span!(parser, span_start1103, "Construct")
    return result1104
end

function parse_loop(parser::ParserState)::Proto.Loop
    span_start1108 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "loop")
    _t1947 = parse_init(parser)
    init1105 = _t1947
    _t1948 = parse_script(parser)
    script1106 = _t1948
    if match_lookahead_literal(parser, "(", 0)
        _t1950 = parse_attrs(parser)
        _t1949 = _t1950
    else
        _t1949 = nothing
    end
    attrs1107 = _t1949
    consume_literal!(parser, ")")
    _t1951 = Proto.Loop(init=init1105, body=script1106, attrs=(!isnothing(attrs1107) ? attrs1107 : Proto.Attribute[]))
    result1109 = _t1951
    record_span!(parser, span_start1108, "Loop")
    return result1109
end

function parse_init(parser::ParserState)::Vector{Proto.Instruction}
    consume_literal!(parser, "(")
    consume_literal!(parser, "init")
    xs1110 = Proto.Instruction[]
    cond1111 = match_lookahead_literal(parser, "(", 0)
    while cond1111
        _t1952 = parse_instruction(parser)
        item1112 = _t1952
        push!(xs1110, item1112)
        cond1111 = match_lookahead_literal(parser, "(", 0)
    end
    instructions1113 = xs1110
    consume_literal!(parser, ")")
    return instructions1113
end

function parse_instruction(parser::ParserState)::Proto.Instruction
    span_start1120 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "upsert", 1)
            _t1954 = 1
        else
            if match_lookahead_literal(parser, "monus", 1)
                _t1955 = 4
            else
                if match_lookahead_literal(parser, "monoid", 1)
                    _t1956 = 3
                else
                    if match_lookahead_literal(parser, "break", 1)
                        _t1957 = 2
                    else
                        if match_lookahead_literal(parser, "assign", 1)
                            _t1958 = 0
                        else
                            _t1958 = -1
                        end
                        _t1957 = _t1958
                    end
                    _t1956 = _t1957
                end
                _t1955 = _t1956
            end
            _t1954 = _t1955
        end
        _t1953 = _t1954
    else
        _t1953 = -1
    end
    prediction1114 = _t1953
    if prediction1114 == 4
        _t1960 = parse_monus_def(parser)
        monus_def1119 = _t1960
        _t1961 = Proto.Instruction(instr_type=OneOf(:monus_def, monus_def1119))
        _t1959 = _t1961
    else
        if prediction1114 == 3
            _t1963 = parse_monoid_def(parser)
            monoid_def1118 = _t1963
            _t1964 = Proto.Instruction(instr_type=OneOf(:monoid_def, monoid_def1118))
            _t1962 = _t1964
        else
            if prediction1114 == 2
                _t1966 = parse_break(parser)
                break1117 = _t1966
                _t1967 = Proto.Instruction(instr_type=OneOf(:var"#break", break1117))
                _t1965 = _t1967
            else
                if prediction1114 == 1
                    _t1969 = parse_upsert(parser)
                    upsert1116 = _t1969
                    _t1970 = Proto.Instruction(instr_type=OneOf(:upsert, upsert1116))
                    _t1968 = _t1970
                else
                    if prediction1114 == 0
                        _t1972 = parse_assign(parser)
                        assign1115 = _t1972
                        _t1973 = Proto.Instruction(instr_type=OneOf(:assign, assign1115))
                        _t1971 = _t1973
                    else
                        throw(ParseError("Unexpected token in instruction" * ": " * string(lookahead(parser, 0))))
                    end
                    _t1968 = _t1971
                end
                _t1965 = _t1968
            end
            _t1962 = _t1965
        end
        _t1959 = _t1962
    end
    result1121 = _t1959
    record_span!(parser, span_start1120, "Instruction")
    return result1121
end

function parse_assign(parser::ParserState)::Proto.Assign
    span_start1125 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "assign")
    _t1974 = parse_relation_id(parser)
    relation_id1122 = _t1974
    _t1975 = parse_abstraction(parser)
    abstraction1123 = _t1975
    if match_lookahead_literal(parser, "(", 0)
        _t1977 = parse_attrs(parser)
        _t1976 = _t1977
    else
        _t1976 = nothing
    end
    attrs1124 = _t1976
    consume_literal!(parser, ")")
    _t1978 = Proto.Assign(name=relation_id1122, body=abstraction1123, attrs=(!isnothing(attrs1124) ? attrs1124 : Proto.Attribute[]))
    result1126 = _t1978
    record_span!(parser, span_start1125, "Assign")
    return result1126
end

function parse_upsert(parser::ParserState)::Proto.Upsert
    span_start1130 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "upsert")
    _t1979 = parse_relation_id(parser)
    relation_id1127 = _t1979
    _t1980 = parse_abstraction_with_arity(parser)
    abstraction_with_arity1128 = _t1980
    if match_lookahead_literal(parser, "(", 0)
        _t1982 = parse_attrs(parser)
        _t1981 = _t1982
    else
        _t1981 = nothing
    end
    attrs1129 = _t1981
    consume_literal!(parser, ")")
    _t1983 = Proto.Upsert(name=relation_id1127, body=abstraction_with_arity1128[1], attrs=(!isnothing(attrs1129) ? attrs1129 : Proto.Attribute[]), value_arity=abstraction_with_arity1128[2])
    result1131 = _t1983
    record_span!(parser, span_start1130, "Upsert")
    return result1131
end

function parse_abstraction_with_arity(parser::ParserState)::Tuple{Proto.Abstraction, Int64}
    consume_literal!(parser, "(")
    _t1984 = parse_bindings(parser)
    bindings1132 = _t1984
    _t1985 = parse_formula(parser)
    formula1133 = _t1985
    consume_literal!(parser, ")")
    _t1986 = Proto.Abstraction(vars=vcat(bindings1132[1], !isnothing(bindings1132[2]) ? bindings1132[2] : []), value=formula1133)
    return (_t1986, length(bindings1132[2]),)
end

function parse_break(parser::ParserState)::Proto.Break
    span_start1137 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "break")
    _t1987 = parse_relation_id(parser)
    relation_id1134 = _t1987
    _t1988 = parse_abstraction(parser)
    abstraction1135 = _t1988
    if match_lookahead_literal(parser, "(", 0)
        _t1990 = parse_attrs(parser)
        _t1989 = _t1990
    else
        _t1989 = nothing
    end
    attrs1136 = _t1989
    consume_literal!(parser, ")")
    _t1991 = Proto.Break(name=relation_id1134, body=abstraction1135, attrs=(!isnothing(attrs1136) ? attrs1136 : Proto.Attribute[]))
    result1138 = _t1991
    record_span!(parser, span_start1137, "Break")
    return result1138
end

function parse_monoid_def(parser::ParserState)::Proto.MonoidDef
    span_start1143 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "monoid")
    _t1992 = parse_monoid(parser)
    monoid1139 = _t1992
    _t1993 = parse_relation_id(parser)
    relation_id1140 = _t1993
    _t1994 = parse_abstraction_with_arity(parser)
    abstraction_with_arity1141 = _t1994
    if match_lookahead_literal(parser, "(", 0)
        _t1996 = parse_attrs(parser)
        _t1995 = _t1996
    else
        _t1995 = nothing
    end
    attrs1142 = _t1995
    consume_literal!(parser, ")")
    _t1997 = Proto.MonoidDef(monoid=monoid1139, name=relation_id1140, body=abstraction_with_arity1141[1], attrs=(!isnothing(attrs1142) ? attrs1142 : Proto.Attribute[]), value_arity=abstraction_with_arity1141[2])
    result1144 = _t1997
    record_span!(parser, span_start1143, "MonoidDef")
    return result1144
end

function parse_monoid(parser::ParserState)::Proto.Monoid
    span_start1150 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "sum", 1)
            _t1999 = 3
        else
            if match_lookahead_literal(parser, "or", 1)
                _t2000 = 0
            else
                if match_lookahead_literal(parser, "min", 1)
                    _t2001 = 1
                else
                    if match_lookahead_literal(parser, "max", 1)
                        _t2002 = 2
                    else
                        _t2002 = -1
                    end
                    _t2001 = _t2002
                end
                _t2000 = _t2001
            end
            _t1999 = _t2000
        end
        _t1998 = _t1999
    else
        _t1998 = -1
    end
    prediction1145 = _t1998
    if prediction1145 == 3
        _t2004 = parse_sum_monoid(parser)
        sum_monoid1149 = _t2004
        _t2005 = Proto.Monoid(value=OneOf(:sum_monoid, sum_monoid1149))
        _t2003 = _t2005
    else
        if prediction1145 == 2
            _t2007 = parse_max_monoid(parser)
            max_monoid1148 = _t2007
            _t2008 = Proto.Monoid(value=OneOf(:max_monoid, max_monoid1148))
            _t2006 = _t2008
        else
            if prediction1145 == 1
                _t2010 = parse_min_monoid(parser)
                min_monoid1147 = _t2010
                _t2011 = Proto.Monoid(value=OneOf(:min_monoid, min_monoid1147))
                _t2009 = _t2011
            else
                if prediction1145 == 0
                    _t2013 = parse_or_monoid(parser)
                    or_monoid1146 = _t2013
                    _t2014 = Proto.Monoid(value=OneOf(:or_monoid, or_monoid1146))
                    _t2012 = _t2014
                else
                    throw(ParseError("Unexpected token in monoid" * ": " * string(lookahead(parser, 0))))
                end
                _t2009 = _t2012
            end
            _t2006 = _t2009
        end
        _t2003 = _t2006
    end
    result1151 = _t2003
    record_span!(parser, span_start1150, "Monoid")
    return result1151
end

function parse_or_monoid(parser::ParserState)::Proto.OrMonoid
    span_start1152 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "or")
    consume_literal!(parser, ")")
    _t2015 = Proto.OrMonoid()
    result1153 = _t2015
    record_span!(parser, span_start1152, "OrMonoid")
    return result1153
end

function parse_min_monoid(parser::ParserState)::Proto.MinMonoid
    span_start1155 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "min")
    _t2016 = parse_type(parser)
    type1154 = _t2016
    consume_literal!(parser, ")")
    _t2017 = Proto.MinMonoid(var"#type"=type1154)
    result1156 = _t2017
    record_span!(parser, span_start1155, "MinMonoid")
    return result1156
end

function parse_max_monoid(parser::ParserState)::Proto.MaxMonoid
    span_start1158 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "max")
    _t2018 = parse_type(parser)
    type1157 = _t2018
    consume_literal!(parser, ")")
    _t2019 = Proto.MaxMonoid(var"#type"=type1157)
    result1159 = _t2019
    record_span!(parser, span_start1158, "MaxMonoid")
    return result1159
end

function parse_sum_monoid(parser::ParserState)::Proto.SumMonoid
    span_start1161 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "sum")
    _t2020 = parse_type(parser)
    type1160 = _t2020
    consume_literal!(parser, ")")
    _t2021 = Proto.SumMonoid(var"#type"=type1160)
    result1162 = _t2021
    record_span!(parser, span_start1161, "SumMonoid")
    return result1162
end

function parse_monus_def(parser::ParserState)::Proto.MonusDef
    span_start1167 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "monus")
    _t2022 = parse_monoid(parser)
    monoid1163 = _t2022
    _t2023 = parse_relation_id(parser)
    relation_id1164 = _t2023
    _t2024 = parse_abstraction_with_arity(parser)
    abstraction_with_arity1165 = _t2024
    if match_lookahead_literal(parser, "(", 0)
        _t2026 = parse_attrs(parser)
        _t2025 = _t2026
    else
        _t2025 = nothing
    end
    attrs1166 = _t2025
    consume_literal!(parser, ")")
    _t2027 = Proto.MonusDef(monoid=monoid1163, name=relation_id1164, body=abstraction_with_arity1165[1], attrs=(!isnothing(attrs1166) ? attrs1166 : Proto.Attribute[]), value_arity=abstraction_with_arity1165[2])
    result1168 = _t2027
    record_span!(parser, span_start1167, "MonusDef")
    return result1168
end

function parse_constraint(parser::ParserState)::Proto.Constraint
    span_start1173 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "functional_dependency")
    _t2028 = parse_relation_id(parser)
    relation_id1169 = _t2028
    _t2029 = parse_abstraction(parser)
    abstraction1170 = _t2029
    _t2030 = parse_functional_dependency_keys(parser)
    functional_dependency_keys1171 = _t2030
    _t2031 = parse_functional_dependency_values(parser)
    functional_dependency_values1172 = _t2031
    consume_literal!(parser, ")")
    _t2032 = Proto.FunctionalDependency(guard=abstraction1170, keys=functional_dependency_keys1171, values=functional_dependency_values1172)
    _t2033 = Proto.Constraint(constraint_type=OneOf(:functional_dependency, _t2032), name=relation_id1169)
    result1174 = _t2033
    record_span!(parser, span_start1173, "Constraint")
    return result1174
end

function parse_functional_dependency_keys(parser::ParserState)::Vector{Proto.Var}
    consume_literal!(parser, "(")
    consume_literal!(parser, "keys")
    xs1175 = Proto.Var[]
    cond1176 = match_lookahead_terminal(parser, "SYMBOL", 0)
    while cond1176
        _t2034 = parse_var(parser)
        item1177 = _t2034
        push!(xs1175, item1177)
        cond1176 = match_lookahead_terminal(parser, "SYMBOL", 0)
    end
    vars1178 = xs1175
    consume_literal!(parser, ")")
    return vars1178
end

function parse_functional_dependency_values(parser::ParserState)::Vector{Proto.Var}
    consume_literal!(parser, "(")
    consume_literal!(parser, "values")
    xs1179 = Proto.Var[]
    cond1180 = match_lookahead_terminal(parser, "SYMBOL", 0)
    while cond1180
        _t2035 = parse_var(parser)
        item1181 = _t2035
        push!(xs1179, item1181)
        cond1180 = match_lookahead_terminal(parser, "SYMBOL", 0)
    end
    vars1182 = xs1179
    consume_literal!(parser, ")")
    return vars1182
end

function parse_data(parser::ParserState)::Proto.Data
    span_start1188 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "iceberg_data", 1)
            _t2037 = 3
        else
            if match_lookahead_literal(parser, "edb", 1)
                _t2038 = 0
            else
                if match_lookahead_literal(parser, "csv_data", 1)
                    _t2039 = 2
                else
                    if match_lookahead_literal(parser, "betree_relation", 1)
                        _t2040 = 1
                    else
                        _t2040 = -1
                    end
                    _t2039 = _t2040
                end
                _t2038 = _t2039
            end
            _t2037 = _t2038
        end
        _t2036 = _t2037
    else
        _t2036 = -1
    end
    prediction1183 = _t2036
    if prediction1183 == 3
        _t2042 = parse_iceberg_data(parser)
        iceberg_data1187 = _t2042
        _t2043 = Proto.Data(data_type=OneOf(:iceberg_data, iceberg_data1187))
        _t2041 = _t2043
    else
        if prediction1183 == 2
            _t2045 = parse_csv_data(parser)
            csv_data1186 = _t2045
            _t2046 = Proto.Data(data_type=OneOf(:csv_data, csv_data1186))
            _t2044 = _t2046
        else
            if prediction1183 == 1
                _t2048 = parse_betree_relation(parser)
                betree_relation1185 = _t2048
                _t2049 = Proto.Data(data_type=OneOf(:betree_relation, betree_relation1185))
                _t2047 = _t2049
            else
                if prediction1183 == 0
                    _t2051 = parse_edb(parser)
                    edb1184 = _t2051
                    _t2052 = Proto.Data(data_type=OneOf(:edb, edb1184))
                    _t2050 = _t2052
                else
                    throw(ParseError("Unexpected token in data" * ": " * string(lookahead(parser, 0))))
                end
                _t2047 = _t2050
            end
            _t2044 = _t2047
        end
        _t2041 = _t2044
    end
    result1189 = _t2041
    record_span!(parser, span_start1188, "Data")
    return result1189
end

function parse_edb(parser::ParserState)::Proto.EDB
    span_start1193 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "edb")
    _t2053 = parse_relation_id(parser)
    relation_id1190 = _t2053
    _t2054 = parse_edb_path(parser)
    edb_path1191 = _t2054
    _t2055 = parse_edb_types(parser)
    edb_types1192 = _t2055
    consume_literal!(parser, ")")
    _t2056 = Proto.EDB(target_id=relation_id1190, path=edb_path1191, types=edb_types1192)
    result1194 = _t2056
    record_span!(parser, span_start1193, "EDB")
    return result1194
end

function parse_edb_path(parser::ParserState)::Vector{String}
    consume_literal!(parser, "[")
    xs1195 = String[]
    cond1196 = match_lookahead_terminal(parser, "STRING", 0)
    while cond1196
        item1197 = consume_terminal!(parser, "STRING")
        push!(xs1195, item1197)
        cond1196 = match_lookahead_terminal(parser, "STRING", 0)
    end
    strings1198 = xs1195
    consume_literal!(parser, "]")
    return strings1198
end

function parse_edb_types(parser::ParserState)::Vector{Proto.var"#Type"}
    consume_literal!(parser, "[")
    xs1199 = Proto.var"#Type"[]
    cond1200 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    while cond1200
        _t2057 = parse_type(parser)
        item1201 = _t2057
        push!(xs1199, item1201)
        cond1200 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    end
    types1202 = xs1199
    consume_literal!(parser, "]")
    return types1202
end

function parse_betree_relation(parser::ParserState)::Proto.BeTreeRelation
    span_start1205 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "betree_relation")
    _t2058 = parse_relation_id(parser)
    relation_id1203 = _t2058
    _t2059 = parse_betree_info(parser)
    betree_info1204 = _t2059
    consume_literal!(parser, ")")
    _t2060 = Proto.BeTreeRelation(name=relation_id1203, relation_info=betree_info1204)
    result1206 = _t2060
    record_span!(parser, span_start1205, "BeTreeRelation")
    return result1206
end

function parse_betree_info(parser::ParserState)::Proto.BeTreeInfo
    span_start1210 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "betree_info")
    _t2061 = parse_betree_info_key_types(parser)
    betree_info_key_types1207 = _t2061
    _t2062 = parse_betree_info_value_types(parser)
    betree_info_value_types1208 = _t2062
    _t2063 = parse_config_dict(parser)
    config_dict1209 = _t2063
    consume_literal!(parser, ")")
    _t2064 = construct_betree_info(parser, betree_info_key_types1207, betree_info_value_types1208, config_dict1209)
    result1211 = _t2064
    record_span!(parser, span_start1210, "BeTreeInfo")
    return result1211
end

function parse_betree_info_key_types(parser::ParserState)::Vector{Proto.var"#Type"}
    consume_literal!(parser, "(")
    consume_literal!(parser, "key_types")
    xs1212 = Proto.var"#Type"[]
    cond1213 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    while cond1213
        _t2065 = parse_type(parser)
        item1214 = _t2065
        push!(xs1212, item1214)
        cond1213 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    end
    types1215 = xs1212
    consume_literal!(parser, ")")
    return types1215
end

function parse_betree_info_value_types(parser::ParserState)::Vector{Proto.var"#Type"}
    consume_literal!(parser, "(")
    consume_literal!(parser, "value_types")
    xs1216 = Proto.var"#Type"[]
    cond1217 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    while cond1217
        _t2066 = parse_type(parser)
        item1218 = _t2066
        push!(xs1216, item1218)
        cond1217 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    end
    types1219 = xs1216
    consume_literal!(parser, ")")
    return types1219
end

function parse_csv_data(parser::ParserState)::Proto.CSVData
    span_start1225 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "csv_data")
    _t2067 = parse_csvlocator(parser)
    csvlocator1220 = _t2067
    _t2068 = parse_csv_config(parser)
    csv_config1221 = _t2068
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "columns", 1))
        _t2070 = parse_gnf_columns(parser)
        _t2069 = _t2070
    else
        _t2069 = nothing
    end
    gnf_columns1222 = _t2069
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "relations", 1))
        _t2072 = parse_target_relations(parser)
        _t2071 = _t2072
    else
        _t2071 = nothing
    end
    target_relations1223 = _t2071
    _t2073 = parse_csv_asof(parser)
    csv_asof1224 = _t2073
    consume_literal!(parser, ")")
    _t2074 = construct_csv_data(parser, csvlocator1220, csv_config1221, gnf_columns1222, target_relations1223, csv_asof1224)
    result1226 = _t2074
    record_span!(parser, span_start1225, "CSVData")
    return result1226
end

function parse_csvlocator(parser::ParserState)::Proto.CSVLocator
    span_start1230 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "csv_locator")
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "paths", 1))
        _t2076 = parse_csv_locator_paths(parser)
        _t2075 = _t2076
    else
        _t2075 = nothing
    end
    csv_locator_paths1227 = _t2075
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "inline_data", 1))
        _t2078 = parse_csv_locator_inline_data(parser)
        _t2077 = _t2078
    else
        _t2077 = nothing
    end
    csv_locator_inline_data1228 = _t2077
    if match_lookahead_literal(parser, "(", 0)
        _t2080 = parse_csv_locator_skip_missing_files(parser)
        _t2079 = _t2080
    else
        _t2079 = nothing
    end
    csv_locator_skip_missing_files1229 = _t2079
    consume_literal!(parser, ")")
    _t2081 = Proto.CSVLocator(paths=(!isnothing(csv_locator_paths1227) ? csv_locator_paths1227 : String[]), inline_data=Vector{UInt8}((!isnothing(csv_locator_inline_data1228) ? csv_locator_inline_data1228 : "")), skip_missing_files=(!isnothing(csv_locator_skip_missing_files1229) ? csv_locator_skip_missing_files1229 : false))
    result1231 = _t2081
    record_span!(parser, span_start1230, "CSVLocator")
    return result1231
end

function parse_csv_locator_paths(parser::ParserState)::Vector{String}
    consume_literal!(parser, "(")
    consume_literal!(parser, "paths")
    xs1232 = String[]
    cond1233 = match_lookahead_terminal(parser, "STRING", 0)
    while cond1233
        item1234 = consume_terminal!(parser, "STRING")
        push!(xs1232, item1234)
        cond1233 = match_lookahead_terminal(parser, "STRING", 0)
    end
    strings1235 = xs1232
    consume_literal!(parser, ")")
    return strings1235
end

function parse_csv_locator_inline_data(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "inline_data")
    formatted_string1236 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return formatted_string1236
end

function parse_csv_locator_skip_missing_files(parser::ParserState)::Bool
    consume_literal!(parser, "(")
    consume_literal!(parser, "skip_missing_files")
    _t2082 = parse_boolean_value(parser)
    boolean_value1237 = _t2082
    consume_literal!(parser, ")")
    return boolean_value1237
end

function parse_csv_config(parser::ParserState)::Proto.CSVConfig
    span_start1240 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "csv_config")
    _t2083 = parse_config_dict(parser)
    config_dict1238 = _t2083
    if match_lookahead_literal(parser, "(", 0)
        _t2085 = parse__storage_integration(parser)
        _t2084 = _t2085
    else
        _t2084 = nothing
    end
    _storage_integration1239 = _t2084
    consume_literal!(parser, ")")
    _t2086 = construct_csv_config(parser, config_dict1238, _storage_integration1239)
    result1241 = _t2086
    record_span!(parser, span_start1240, "CSVConfig")
    return result1241
end

function parse__storage_integration(parser::ParserState)::Vector{Tuple{String, Proto.Value}}
    consume_literal!(parser, "(")
    consume_literal!(parser, "storage_integration")
    _t2087 = parse_config_dict(parser)
    config_dict1242 = _t2087
    consume_literal!(parser, ")")
    return config_dict1242
end

function parse_gnf_columns(parser::ParserState)::Vector{Proto.GNFColumn}
    consume_literal!(parser, "(")
    consume_literal!(parser, "columns")
    xs1243 = Proto.GNFColumn[]
    cond1244 = match_lookahead_literal(parser, "(", 0)
    while cond1244
        _t2088 = parse_gnf_column(parser)
        item1245 = _t2088
        push!(xs1243, item1245)
        cond1244 = match_lookahead_literal(parser, "(", 0)
    end
    gnf_columns1246 = xs1243
    consume_literal!(parser, ")")
    return gnf_columns1246
end

function parse_gnf_column(parser::ParserState)::Proto.GNFColumn
    span_start1253 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "column")
    _t2089 = parse_gnf_column_path(parser)
    gnf_column_path1247 = _t2089
    if (match_lookahead_literal(parser, ":", 0) || match_lookahead_terminal(parser, "UINT128", 0))
        _t2091 = parse_relation_id(parser)
        _t2090 = _t2091
    else
        _t2090 = nothing
    end
    relation_id1248 = _t2090
    consume_literal!(parser, "[")
    xs1249 = Proto.var"#Type"[]
    cond1250 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    while cond1250
        _t2092 = parse_type(parser)
        item1251 = _t2092
        push!(xs1249, item1251)
        cond1250 = (((((((((((((match_lookahead_literal(parser, "(", 0) || match_lookahead_literal(parser, "BOOLEAN", 0)) || match_lookahead_literal(parser, "DATE", 0)) || match_lookahead_literal(parser, "DATETIME", 0)) || match_lookahead_literal(parser, "FLOAT", 0)) || match_lookahead_literal(parser, "FLOAT32", 0)) || match_lookahead_literal(parser, "INT", 0)) || match_lookahead_literal(parser, "INT128", 0)) || match_lookahead_literal(parser, "INT32", 0)) || match_lookahead_literal(parser, "MISSING", 0)) || match_lookahead_literal(parser, "STRING", 0)) || match_lookahead_literal(parser, "UINT128", 0)) || match_lookahead_literal(parser, "UINT32", 0)) || match_lookahead_literal(parser, "UNKNOWN", 0))
    end
    types1252 = xs1249
    consume_literal!(parser, "]")
    consume_literal!(parser, ")")
    _t2093 = Proto.GNFColumn(column_path=gnf_column_path1247, target_id=relation_id1248, types=types1252)
    result1254 = _t2093
    record_span!(parser, span_start1253, "GNFColumn")
    return result1254
end

function parse_gnf_column_path(parser::ParserState)::Vector{String}
    if match_lookahead_literal(parser, "[", 0)
        _t2094 = 1
    else
        if match_lookahead_terminal(parser, "STRING", 0)
            _t2095 = 0
        else
            _t2095 = -1
        end
        _t2094 = _t2095
    end
    prediction1255 = _t2094
    if prediction1255 == 1
        consume_literal!(parser, "[")
        xs1257 = String[]
        cond1258 = match_lookahead_terminal(parser, "STRING", 0)
        while cond1258
            item1259 = consume_terminal!(parser, "STRING")
            push!(xs1257, item1259)
            cond1258 = match_lookahead_terminal(parser, "STRING", 0)
        end
        strings1260 = xs1257
        consume_literal!(parser, "]")
        _t2096 = strings1260
    else
        if prediction1255 == 0
            string1256 = consume_terminal!(parser, "STRING")
            _t2097 = String[string1256]
        else
            throw(ParseError("Unexpected token in gnf_column_path" * ": " * string(lookahead(parser, 0))))
        end
        _t2096 = _t2097
    end
    return _t2096
end

function parse_target_relations(parser::ParserState)::Proto.TargetRelations
    span_start1264 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "relations")
    _t2098 = parse_relation_keys(parser)
    relation_keys1261 = _t2098
    _t2099 = parse_relation_body(parser)
    relation_body1262 = _t2099
    if match_lookahead_literal(parser, "(", 0)
        _t2101 = parse_load_errors(parser)
        _t2100 = _t2101
    else
        _t2100 = nothing
    end
    load_errors1263 = _t2100
    consume_literal!(parser, ")")
    _t2102 = construct_relations(parser, relation_keys1261, relation_body1262, load_errors1263)
    result1265 = _t2102
    record_span!(parser, span_start1264, "TargetRelations")
    return result1265
end

function parse_relation_keys(parser::ParserState)::Tuple{Vector{Proto.NamedColumn}, Bool}
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "keys", 1)
            if match_lookahead_literal(parser, "synthetic", 2)
                _t2105 = 1
            else
                if match_lookahead_literal(parser, ")", 2)
                    _t2106 = 0
                else
                    if match_lookahead_literal(parser, "(", 2)
                        _t2107 = 0
                    else
                        _t2107 = -1
                    end
                    _t2106 = _t2107
                end
                _t2105 = _t2106
            end
            _t2104 = _t2105
        else
            _t2104 = -1
        end
        _t2103 = _t2104
    else
        _t2103 = -1
    end
    prediction1266 = _t2103
    if prediction1266 == 1
        consume_literal!(parser, "(")
        consume_literal!(parser, "keys")
        consume_literal!(parser, "synthetic")
        consume_literal!(parser, ")")
        _t2108 = (Proto.NamedColumn[], true,)
    else
        if prediction1266 == 0
            consume_literal!(parser, "(")
            consume_literal!(parser, "keys")
            xs1267 = Proto.NamedColumn[]
            cond1268 = match_lookahead_literal(parser, "(", 0)
            while cond1268
                _t2110 = parse_named_column(parser)
                item1269 = _t2110
                push!(xs1267, item1269)
                cond1268 = match_lookahead_literal(parser, "(", 0)
            end
            named_columns1270 = xs1267
            consume_literal!(parser, ")")
            _t2109 = (named_columns1270, false,)
        else
            throw(ParseError("Unexpected token in relation_keys" * ": " * string(lookahead(parser, 0))))
        end
        _t2108 = _t2109
    end
    return _t2108
end

function parse_named_column(parser::ParserState)::Proto.NamedColumn
    span_start1273 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "column")
    string1271 = consume_terminal!(parser, "STRING")
    _t2111 = parse_type(parser)
    type1272 = _t2111
    consume_literal!(parser, ")")
    _t2112 = Proto.NamedColumn(name=string1271, var"#type"=type1272)
    result1274 = _t2112
    record_span!(parser, span_start1273, "NamedColumn")
    return result1274
end

function parse_relation_body(parser::ParserState)::Proto.TargetRelations
    span_start1279 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "relation", 1)
            _t2114 = 0
        else
            if match_lookahead_literal(parser, "inserts", 1)
                _t2115 = 1
            else
                _t2115 = 0
            end
            _t2114 = _t2115
        end
        _t2113 = _t2114
    else
        _t2113 = 0
    end
    prediction1275 = _t2113
    if prediction1275 == 1
        _t2117 = parse_cdc_inserts(parser)
        cdc_inserts1277 = _t2117
        _t2118 = parse_cdc_deletes(parser)
        cdc_deletes1278 = _t2118
        _t2119 = construct_cdc_relations(parser, cdc_inserts1277, cdc_deletes1278)
        _t2116 = _t2119
    else
        if prediction1275 == 0
            _t2121 = parse_non_cdc_relations(parser)
            non_cdc_relations1276 = _t2121
            _t2122 = construct_non_cdc_relations(parser, non_cdc_relations1276)
            _t2120 = _t2122
        else
            throw(ParseError("Unexpected token in relation_body" * ": " * string(lookahead(parser, 0))))
        end
        _t2116 = _t2120
    end
    result1280 = _t2116
    record_span!(parser, span_start1279, "TargetRelations")
    return result1280
end

function parse_non_cdc_relations(parser::ParserState)::Vector{Proto.TargetRelation}
    xs1281 = Proto.TargetRelation[]
    cond1282 = (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "relation", 1))
    while cond1282
        _t2123 = parse_target_relation(parser)
        item1283 = _t2123
        push!(xs1281, item1283)
        cond1282 = (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "relation", 1))
    end
    return xs1281
end

function parse_target_relation(parser::ParserState)::Proto.TargetRelation
    span_start1289 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "relation")
    _t2124 = parse_relation_id(parser)
    relation_id1284 = _t2124
    xs1285 = Proto.NamedColumn[]
    cond1286 = match_lookahead_literal(parser, "(", 0)
    while cond1286
        _t2125 = parse_named_column(parser)
        item1287 = _t2125
        push!(xs1285, item1287)
        cond1286 = match_lookahead_literal(parser, "(", 0)
    end
    named_columns1288 = xs1285
    consume_literal!(parser, ")")
    _t2126 = Proto.TargetRelation(target_id=relation_id1284, values=named_columns1288)
    result1290 = _t2126
    record_span!(parser, span_start1289, "TargetRelation")
    return result1290
end

function parse_cdc_inserts(parser::ParserState)::Vector{Proto.TargetRelation}
    consume_literal!(parser, "(")
    consume_literal!(parser, "inserts")
    xs1291 = Proto.TargetRelation[]
    cond1292 = match_lookahead_literal(parser, "(", 0)
    while cond1292
        _t2127 = parse_target_relation(parser)
        item1293 = _t2127
        push!(xs1291, item1293)
        cond1292 = match_lookahead_literal(parser, "(", 0)
    end
    target_relations1294 = xs1291
    consume_literal!(parser, ")")
    return target_relations1294
end

function parse_cdc_deletes(parser::ParserState)::Vector{Proto.TargetRelation}
    consume_literal!(parser, "(")
    consume_literal!(parser, "deletes")
    xs1295 = Proto.TargetRelation[]
    cond1296 = match_lookahead_literal(parser, "(", 0)
    while cond1296
        _t2128 = parse_target_relation(parser)
        item1297 = _t2128
        push!(xs1295, item1297)
        cond1296 = match_lookahead_literal(parser, "(", 0)
    end
    target_relations1298 = xs1295
    consume_literal!(parser, ")")
    return target_relations1298
end

function parse_load_errors(parser::ParserState)::Proto.RelationId
    span_start1300 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "load_errors")
    _t2129 = parse_relation_id(parser)
    relation_id1299 = _t2129
    consume_literal!(parser, ")")
    result1301 = relation_id1299
    record_span!(parser, span_start1300, "RelationId")
    return result1301
end

function parse_csv_asof(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "asof")
    string1302 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1302
end

function parse_iceberg_data(parser::ParserState)::Proto.IcebergData
    span_start1310 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "iceberg_data")
    _t2130 = parse_iceberg_locator(parser)
    iceberg_locator1303 = _t2130
    _t2131 = parse_iceberg_catalog_config(parser)
    iceberg_catalog_config1304 = _t2131
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "columns", 1))
        _t2133 = parse_gnf_columns(parser)
        _t2132 = _t2133
    else
        _t2132 = nothing
    end
    gnf_columns1305 = _t2132
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "relations", 1))
        _t2135 = parse_target_relations(parser)
        _t2134 = _t2135
    else
        _t2134 = nothing
    end
    target_relations1306 = _t2134
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "from_snapshot", 1))
        _t2137 = parse_iceberg_from_snapshot(parser)
        _t2136 = _t2137
    else
        _t2136 = nothing
    end
    iceberg_from_snapshot1307 = _t2136
    if match_lookahead_literal(parser, "(", 0)
        _t2139 = parse_iceberg_to_snapshot(parser)
        _t2138 = _t2139
    else
        _t2138 = nothing
    end
    iceberg_to_snapshot1308 = _t2138
    _t2140 = parse_boolean_value(parser)
    boolean_value1309 = _t2140
    consume_literal!(parser, ")")
    _t2141 = construct_iceberg_data(parser, iceberg_locator1303, iceberg_catalog_config1304, gnf_columns1305, target_relations1306, iceberg_from_snapshot1307, iceberg_to_snapshot1308, boolean_value1309)
    result1311 = _t2141
    record_span!(parser, span_start1310, "IcebergData")
    return result1311
end

function parse_iceberg_locator(parser::ParserState)::Proto.IcebergLocator
    span_start1315 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "iceberg_locator")
    _t2142 = parse_iceberg_locator_table_name(parser)
    iceberg_locator_table_name1312 = _t2142
    _t2143 = parse_iceberg_locator_namespace(parser)
    iceberg_locator_namespace1313 = _t2143
    _t2144 = parse_iceberg_locator_warehouse(parser)
    iceberg_locator_warehouse1314 = _t2144
    consume_literal!(parser, ")")
    _t2145 = Proto.IcebergLocator(table_name=iceberg_locator_table_name1312, namespace=iceberg_locator_namespace1313, warehouse=iceberg_locator_warehouse1314)
    result1316 = _t2145
    record_span!(parser, span_start1315, "IcebergLocator")
    return result1316
end

function parse_iceberg_locator_table_name(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "table_name")
    string1317 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1317
end

function parse_iceberg_locator_namespace(parser::ParserState)::Vector{String}
    consume_literal!(parser, "(")
    consume_literal!(parser, "namespace")
    xs1318 = String[]
    cond1319 = match_lookahead_terminal(parser, "STRING", 0)
    while cond1319
        item1320 = consume_terminal!(parser, "STRING")
        push!(xs1318, item1320)
        cond1319 = match_lookahead_terminal(parser, "STRING", 0)
    end
    strings1321 = xs1318
    consume_literal!(parser, ")")
    return strings1321
end

function parse_iceberg_locator_warehouse(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "warehouse")
    string1322 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1322
end

function parse_iceberg_catalog_config(parser::ParserState)::Proto.IcebergCatalogConfig
    span_start1327 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "iceberg_catalog_config")
    _t2146 = parse_iceberg_catalog_uri(parser)
    iceberg_catalog_uri1323 = _t2146
    if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "scope", 1))
        _t2148 = parse_iceberg_catalog_config_scope(parser)
        _t2147 = _t2148
    else
        _t2147 = nothing
    end
    iceberg_catalog_config_scope1324 = _t2147
    _t2149 = parse_iceberg_properties(parser)
    iceberg_properties1325 = _t2149
    _t2150 = parse_iceberg_auth_properties(parser)
    iceberg_auth_properties1326 = _t2150
    consume_literal!(parser, ")")
    _t2151 = construct_iceberg_catalog_config(parser, iceberg_catalog_uri1323, iceberg_catalog_config_scope1324, iceberg_properties1325, iceberg_auth_properties1326)
    result1328 = _t2151
    record_span!(parser, span_start1327, "IcebergCatalogConfig")
    return result1328
end

function parse_iceberg_catalog_uri(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "catalog_uri")
    string1329 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1329
end

function parse_iceberg_catalog_config_scope(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "scope")
    string1330 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1330
end

function parse_iceberg_properties(parser::ParserState)::Vector{Tuple{String, String}}
    consume_literal!(parser, "(")
    consume_literal!(parser, "properties")
    xs1331 = Tuple{String, String}[]
    cond1332 = match_lookahead_literal(parser, "(", 0)
    while cond1332
        _t2152 = parse_iceberg_property_entry(parser)
        item1333 = _t2152
        push!(xs1331, item1333)
        cond1332 = match_lookahead_literal(parser, "(", 0)
    end
    iceberg_property_entrys1334 = xs1331
    consume_literal!(parser, ")")
    return iceberg_property_entrys1334
end

function parse_iceberg_property_entry(parser::ParserState)::Tuple{String, String}
    consume_literal!(parser, "(")
    consume_literal!(parser, "prop")
    string1335 = consume_terminal!(parser, "STRING")
    string_31336 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return (string1335, string_31336,)
end

function parse_iceberg_auth_properties(parser::ParserState)::Vector{Tuple{String, String}}
    consume_literal!(parser, "(")
    consume_literal!(parser, "auth_properties")
    xs1337 = Tuple{String, String}[]
    cond1338 = match_lookahead_literal(parser, "(", 0)
    while cond1338
        _t2153 = parse_iceberg_masked_property_entry(parser)
        item1339 = _t2153
        push!(xs1337, item1339)
        cond1338 = match_lookahead_literal(parser, "(", 0)
    end
    iceberg_masked_property_entrys1340 = xs1337
    consume_literal!(parser, ")")
    return iceberg_masked_property_entrys1340
end

function parse_iceberg_masked_property_entry(parser::ParserState)::Tuple{String, String}
    consume_literal!(parser, "(")
    consume_literal!(parser, "prop")
    string1341 = consume_terminal!(parser, "STRING")
    string_31342 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return (string1341, string_31342,)
end

function parse_iceberg_from_snapshot(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "from_snapshot")
    string1343 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1343
end

function parse_iceberg_to_snapshot(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "to_snapshot")
    string1344 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1344
end

function parse_undefine(parser::ParserState)::Proto.Undefine
    span_start1346 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "undefine")
    _t2154 = parse_fragment_id(parser)
    fragment_id1345 = _t2154
    consume_literal!(parser, ")")
    _t2155 = Proto.Undefine(fragment_id=fragment_id1345)
    result1347 = _t2155
    record_span!(parser, span_start1346, "Undefine")
    return result1347
end

function parse_context(parser::ParserState)::Proto.Context
    span_start1352 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "context")
    xs1348 = Proto.RelationId[]
    cond1349 = (match_lookahead_literal(parser, ":", 0) || match_lookahead_terminal(parser, "UINT128", 0))
    while cond1349
        _t2156 = parse_relation_id(parser)
        item1350 = _t2156
        push!(xs1348, item1350)
        cond1349 = (match_lookahead_literal(parser, ":", 0) || match_lookahead_terminal(parser, "UINT128", 0))
    end
    relation_ids1351 = xs1348
    consume_literal!(parser, ")")
    _t2157 = Proto.Context(relations=relation_ids1351)
    result1353 = _t2157
    record_span!(parser, span_start1352, "Context")
    return result1353
end

function parse_snapshot(parser::ParserState)::Proto.Snapshot
    span_start1359 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "snapshot")
    _t2158 = parse_edb_path(parser)
    edb_path1354 = _t2158
    xs1355 = Proto.SnapshotMapping[]
    cond1356 = match_lookahead_literal(parser, "[", 0)
    while cond1356
        _t2159 = parse_snapshot_mapping(parser)
        item1357 = _t2159
        push!(xs1355, item1357)
        cond1356 = match_lookahead_literal(parser, "[", 0)
    end
    snapshot_mappings1358 = xs1355
    consume_literal!(parser, ")")
    _t2160 = Proto.Snapshot(mappings=snapshot_mappings1358, prefix=edb_path1354)
    result1360 = _t2160
    record_span!(parser, span_start1359, "Snapshot")
    return result1360
end

function parse_snapshot_mapping(parser::ParserState)::Proto.SnapshotMapping
    span_start1363 = span_start(parser)
    _t2161 = parse_edb_path(parser)
    edb_path1361 = _t2161
    _t2162 = parse_relation_id(parser)
    relation_id1362 = _t2162
    _t2163 = Proto.SnapshotMapping(destination_path=edb_path1361, source_relation=relation_id1362)
    result1364 = _t2163
    record_span!(parser, span_start1363, "SnapshotMapping")
    return result1364
end

function parse_epoch_reads(parser::ParserState)::Vector{Proto.Read}
    consume_literal!(parser, "(")
    consume_literal!(parser, "reads")
    xs1365 = Proto.Read[]
    cond1366 = match_lookahead_literal(parser, "(", 0)
    while cond1366
        _t2164 = parse_read(parser)
        item1367 = _t2164
        push!(xs1365, item1367)
        cond1366 = match_lookahead_literal(parser, "(", 0)
    end
    reads1368 = xs1365
    consume_literal!(parser, ")")
    return reads1368
end

function parse_read(parser::ParserState)::Proto.Read
    span_start1375 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "what_if", 1)
            _t2166 = 2
        else
            if match_lookahead_literal(parser, "output", 1)
                _t2167 = 1
            else
                if match_lookahead_literal(parser, "export_iceberg", 1)
                    _t2168 = 4
                else
                    if match_lookahead_literal(parser, "export", 1)
                        _t2169 = 4
                    else
                        if match_lookahead_literal(parser, "demand", 1)
                            _t2170 = 0
                        else
                            if match_lookahead_literal(parser, "abort", 1)
                                _t2171 = 3
                            else
                                _t2171 = -1
                            end
                            _t2170 = _t2171
                        end
                        _t2169 = _t2170
                    end
                    _t2168 = _t2169
                end
                _t2167 = _t2168
            end
            _t2166 = _t2167
        end
        _t2165 = _t2166
    else
        _t2165 = -1
    end
    prediction1369 = _t2165
    if prediction1369 == 4
        _t2173 = parse_export(parser)
        export1374 = _t2173
        _t2174 = Proto.Read(read_type=OneOf(:var"#export", export1374))
        _t2172 = _t2174
    else
        if prediction1369 == 3
            _t2176 = parse_abort(parser)
            abort1373 = _t2176
            _t2177 = Proto.Read(read_type=OneOf(:abort, abort1373))
            _t2175 = _t2177
        else
            if prediction1369 == 2
                _t2179 = parse_what_if(parser)
                what_if1372 = _t2179
                _t2180 = Proto.Read(read_type=OneOf(:what_if, what_if1372))
                _t2178 = _t2180
            else
                if prediction1369 == 1
                    _t2182 = parse_output(parser)
                    output1371 = _t2182
                    _t2183 = Proto.Read(read_type=OneOf(:output, output1371))
                    _t2181 = _t2183
                else
                    if prediction1369 == 0
                        _t2185 = parse_demand(parser)
                        demand1370 = _t2185
                        _t2186 = Proto.Read(read_type=OneOf(:demand, demand1370))
                        _t2184 = _t2186
                    else
                        throw(ParseError("Unexpected token in read" * ": " * string(lookahead(parser, 0))))
                    end
                    _t2181 = _t2184
                end
                _t2178 = _t2181
            end
            _t2175 = _t2178
        end
        _t2172 = _t2175
    end
    result1376 = _t2172
    record_span!(parser, span_start1375, "Read")
    return result1376
end

function parse_demand(parser::ParserState)::Proto.Demand
    span_start1378 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "demand")
    _t2187 = parse_relation_id(parser)
    relation_id1377 = _t2187
    consume_literal!(parser, ")")
    _t2188 = Proto.Demand(relation_id=relation_id1377)
    result1379 = _t2188
    record_span!(parser, span_start1378, "Demand")
    return result1379
end

function parse_output(parser::ParserState)::Proto.Output
    span_start1382 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "output")
    _t2189 = parse_name(parser)
    name1380 = _t2189
    _t2190 = parse_relation_id(parser)
    relation_id1381 = _t2190
    consume_literal!(parser, ")")
    _t2191 = Proto.Output(name=name1380, relation_id=relation_id1381)
    result1383 = _t2191
    record_span!(parser, span_start1382, "Output")
    return result1383
end

function parse_what_if(parser::ParserState)::Proto.WhatIf
    span_start1386 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "what_if")
    _t2192 = parse_name(parser)
    name1384 = _t2192
    _t2193 = parse_epoch(parser)
    epoch1385 = _t2193
    consume_literal!(parser, ")")
    _t2194 = Proto.WhatIf(branch=name1384, epoch=epoch1385)
    result1387 = _t2194
    record_span!(parser, span_start1386, "WhatIf")
    return result1387
end

function parse_abort(parser::ParserState)::Proto.Abort
    span_start1390 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "abort")
    if (match_lookahead_literal(parser, ":", 0) && match_lookahead_terminal(parser, "SYMBOL", 1))
        _t2196 = parse_name(parser)
        _t2195 = _t2196
    else
        _t2195 = nothing
    end
    name1388 = _t2195
    _t2197 = parse_relation_id(parser)
    relation_id1389 = _t2197
    consume_literal!(parser, ")")
    _t2198 = Proto.Abort(name=(!isnothing(name1388) ? name1388 : "abort"), relation_id=relation_id1389)
    result1391 = _t2198
    record_span!(parser, span_start1390, "Abort")
    return result1391
end

function parse_export(parser::ParserState)::Proto.Export
    span_start1395 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "export_iceberg", 1)
            _t2200 = 1
        else
            if match_lookahead_literal(parser, "export", 1)
                _t2201 = 0
            else
                _t2201 = -1
            end
            _t2200 = _t2201
        end
        _t2199 = _t2200
    else
        _t2199 = -1
    end
    prediction1392 = _t2199
    if prediction1392 == 1
        consume_literal!(parser, "(")
        consume_literal!(parser, "export_iceberg")
        _t2203 = parse_export_iceberg_config(parser)
        export_iceberg_config1394 = _t2203
        consume_literal!(parser, ")")
        _t2204 = Proto.Export(export_config=OneOf(:iceberg_config, export_iceberg_config1394))
        _t2202 = _t2204
    else
        if prediction1392 == 0
            consume_literal!(parser, "(")
            consume_literal!(parser, "export")
            _t2206 = parse_export_csv_config(parser)
            export_csv_config1393 = _t2206
            consume_literal!(parser, ")")
            _t2207 = Proto.Export(export_config=OneOf(:csv_config, export_csv_config1393))
            _t2205 = _t2207
        else
            throw(ParseError("Unexpected token in export" * ": " * string(lookahead(parser, 0))))
        end
        _t2202 = _t2205
    end
    result1396 = _t2202
    record_span!(parser, span_start1395, "Export")
    return result1396
end

function parse_export_csv_config(parser::ParserState)::Proto.ExportCSVConfig
    span_start1405 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "export_csv_config_v2", 1)
            _t2209 = 0
        else
            if match_lookahead_literal(parser, "export_csv_config", 1)
                _t2210 = 1
            else
                _t2210 = -1
            end
            _t2209 = _t2210
        end
        _t2208 = _t2209
    else
        _t2208 = -1
    end
    prediction1397 = _t2208
    if prediction1397 == 1
        consume_literal!(parser, "(")
        consume_literal!(parser, "export_csv_config")
        _t2212 = parse_export_csv_path(parser)
        export_csv_path1402 = _t2212
        _t2213 = parse_export_csv_columns_list(parser)
        export_csv_columns_list1403 = _t2213
        _t2214 = parse_config_dict(parser)
        config_dict1404 = _t2214
        consume_literal!(parser, ")")
        _t2215 = construct_export_csv_config(parser, export_csv_path1402, export_csv_columns_list1403, config_dict1404)
        _t2211 = _t2215
    else
        if prediction1397 == 0
            consume_literal!(parser, "(")
            consume_literal!(parser, "export_csv_config_v2")
            _t2217 = parse_export_csv_output_location(parser)
            export_csv_output_location1398 = _t2217
            if (match_lookahead_literal(parser, "(", 0) && match_lookahead_literal(parser, "exact_path", 1))
                _t2219 = parse_export_csv_exact_path(parser)
                _t2218 = _t2219
            else
                _t2218 = nothing
            end
            export_csv_exact_path1399 = _t2218
            _t2220 = parse_export_csv_source(parser)
            export_csv_source1400 = _t2220
            _t2221 = parse_csv_config(parser)
            csv_config1401 = _t2221
            consume_literal!(parser, ")")
            _t2222 = construct_export_csv_config_with_location(parser, export_csv_output_location1398, (!isnothing(export_csv_exact_path1399) ? export_csv_exact_path1399 : false), export_csv_source1400, csv_config1401)
            _t2216 = _t2222
        else
            throw(ParseError("Unexpected token in export_csv_config" * ": " * string(lookahead(parser, 0))))
        end
        _t2211 = _t2216
    end
    result1406 = _t2211
    record_span!(parser, span_start1405, "ExportCSVConfig")
    return result1406
end

function parse_export_csv_output_location(parser::ParserState)::Tuple{String, String}
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "transaction_output_name", 1)
            _t2224 = 1
        else
            if match_lookahead_literal(parser, "path", 1)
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
        consume_literal!(parser, "transaction_output_name")
        _t2227 = parse_name(parser)
        name1409 = _t2227
        consume_literal!(parser, ")")
        _t2226 = ("", name1409,)
    else
        if prediction1407 == 0
            consume_literal!(parser, "(")
            consume_literal!(parser, "path")
            string1408 = consume_terminal!(parser, "STRING")
            consume_literal!(parser, ")")
            _t2228 = (string1408, "",)
        else
            throw(ParseError("Unexpected token in export_csv_output_location" * ": " * string(lookahead(parser, 0))))
        end
        _t2226 = _t2228
    end
    return _t2226
end

function parse_export_csv_exact_path(parser::ParserState)::Bool
    consume_literal!(parser, "(")
    consume_literal!(parser, "exact_path")
    _t2229 = parse_boolean_value(parser)
    boolean_value1410 = _t2229
    consume_literal!(parser, ")")
    return boolean_value1410
end

function parse_export_csv_source(parser::ParserState)::Proto.ExportCSVSource
    span_start1417 = span_start(parser)
    if match_lookahead_literal(parser, "(", 0)
        if match_lookahead_literal(parser, "table_def", 1)
            _t2231 = 1
        else
            if match_lookahead_literal(parser, "gnf_columns", 1)
                _t2232 = 0
            else
                _t2232 = -1
            end
            _t2231 = _t2232
        end
        _t2230 = _t2231
    else
        _t2230 = -1
    end
    prediction1411 = _t2230
    if prediction1411 == 1
        consume_literal!(parser, "(")
        consume_literal!(parser, "table_def")
        _t2234 = parse_relation_id(parser)
        relation_id1416 = _t2234
        consume_literal!(parser, ")")
        _t2235 = Proto.ExportCSVSource(csv_source=OneOf(:table_def, relation_id1416))
        _t2233 = _t2235
    else
        if prediction1411 == 0
            consume_literal!(parser, "(")
            consume_literal!(parser, "gnf_columns")
            xs1412 = Proto.ExportCSVColumn[]
            cond1413 = match_lookahead_literal(parser, "(", 0)
            while cond1413
                _t2237 = parse_export_csv_column(parser)
                item1414 = _t2237
                push!(xs1412, item1414)
                cond1413 = match_lookahead_literal(parser, "(", 0)
            end
            export_csv_columns1415 = xs1412
            consume_literal!(parser, ")")
            _t2238 = Proto.ExportCSVColumns(columns=export_csv_columns1415)
            _t2239 = Proto.ExportCSVSource(csv_source=OneOf(:gnf_columns, _t2238))
            _t2236 = _t2239
        else
            throw(ParseError("Unexpected token in export_csv_source" * ": " * string(lookahead(parser, 0))))
        end
        _t2233 = _t2236
    end
    result1418 = _t2233
    record_span!(parser, span_start1417, "ExportCSVSource")
    return result1418
end

function parse_export_csv_column(parser::ParserState)::Proto.ExportCSVColumn
    span_start1421 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "column")
    string1419 = consume_terminal!(parser, "STRING")
    _t2240 = parse_relation_id(parser)
    relation_id1420 = _t2240
    consume_literal!(parser, ")")
    _t2241 = Proto.ExportCSVColumn(column_name=string1419, column_data=relation_id1420)
    result1422 = _t2241
    record_span!(parser, span_start1421, "ExportCSVColumn")
    return result1422
end

function parse_export_csv_path(parser::ParserState)::String
    consume_literal!(parser, "(")
    consume_literal!(parser, "path")
    string1423 = consume_terminal!(parser, "STRING")
    consume_literal!(parser, ")")
    return string1423
end

function parse_export_csv_columns_list(parser::ParserState)::Vector{Proto.ExportCSVColumn}
    consume_literal!(parser, "(")
    consume_literal!(parser, "columns")
    xs1424 = Proto.ExportCSVColumn[]
    cond1425 = match_lookahead_literal(parser, "(", 0)
    while cond1425
        _t2242 = parse_export_csv_column(parser)
        item1426 = _t2242
        push!(xs1424, item1426)
        cond1425 = match_lookahead_literal(parser, "(", 0)
    end
    export_csv_columns1427 = xs1424
    consume_literal!(parser, ")")
    return export_csv_columns1427
end

function parse_export_iceberg_config(parser::ParserState)::Proto.ExportIcebergConfig
    span_start1433 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "export_iceberg_config")
    _t2243 = parse_iceberg_locator(parser)
    iceberg_locator1428 = _t2243
    _t2244 = parse_iceberg_catalog_config(parser)
    iceberg_catalog_config1429 = _t2244
    _t2245 = parse_export_iceberg_table_def(parser)
    export_iceberg_table_def1430 = _t2245
    _t2246 = parse_iceberg_table_properties(parser)
    iceberg_table_properties1431 = _t2246
    if match_lookahead_literal(parser, "{", 0)
        _t2248 = parse_config_dict(parser)
        _t2247 = _t2248
    else
        _t2247 = nothing
    end
    config_dict1432 = _t2247
    consume_literal!(parser, ")")
    _t2249 = construct_export_iceberg_config_full(parser, iceberg_locator1428, iceberg_catalog_config1429, export_iceberg_table_def1430, iceberg_table_properties1431, config_dict1432)
    result1434 = _t2249
    record_span!(parser, span_start1433, "ExportIcebergConfig")
    return result1434
end

function parse_export_iceberg_table_def(parser::ParserState)::Proto.RelationId
    span_start1436 = span_start(parser)
    consume_literal!(parser, "(")
    consume_literal!(parser, "table_def")
    _t2250 = parse_relation_id(parser)
    relation_id1435 = _t2250
    consume_literal!(parser, ")")
    result1437 = relation_id1435
    record_span!(parser, span_start1436, "RelationId")
    return result1437
end

function parse_iceberg_table_properties(parser::ParserState)::Vector{Tuple{String, String}}
    consume_literal!(parser, "(")
    consume_literal!(parser, "table_properties")
    xs1438 = Tuple{String, String}[]
    cond1439 = match_lookahead_literal(parser, "(", 0)
    while cond1439
        _t2251 = parse_iceberg_property_entry(parser)
        item1440 = _t2251
        push!(xs1438, item1440)
        cond1439 = match_lookahead_literal(parser, "(", 0)
    end
    iceberg_property_entrys1441 = xs1438
    consume_literal!(parser, ")")
    return iceberg_property_entrys1441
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
