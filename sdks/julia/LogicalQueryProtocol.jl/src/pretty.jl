"""
    Pretty

Auto-generated pretty printer module.

Generated from protobuf specifications.
# Do not modify this file! If you need to modify the pretty printer, edit the generator code
in `meta/` or edit the protobuf specification in `proto/v1`.

Command: python -m meta.cli ../proto/relationalai/lqp/v1/fragments.proto ../proto/relationalai/lqp/v1/logic.proto ../proto/relationalai/lqp/v1/transactions.proto --grammar src/meta/grammar.y --printer julia
"""
module Pretty

using ProtoBuf: OneOf

# Import protobuf modules and helpers from parent
using ..relationalai: relationalai
using ..relationalai.lqp.v1
using ..LogicalQueryProtocol: LQPSyntax, LQPFragmentId, _has_proto_field, _get_oneof_field
using ..Parser: ParseError
const Proto = relationalai.lqp.v1

"""
    ConstantFormatter

Abstract type for customizing how constants are formatted in the pretty printer.

Users can define subtypes of `ConstantFormatter` and override format functions
(like `format_decimal`, `format_int128`, `format_uint128`) to customize how
constants are displayed.

See `DefaultConstantFormatter` for the default implementation.
"""
abstract type ConstantFormatter end

"""
    DefaultConstantFormatter <: ConstantFormatter

Default constant formatter that produces standard formatting for all constants.
"""
struct DefaultConstantFormatter <: ConstantFormatter end

"""
    DEFAULT_CONSTANT_FORMATTER

Singleton instance of DefaultConstantFormatter.
"""
const DEFAULT_CONSTANT_FORMATTER = DefaultConstantFormatter()

mutable struct PrettyPrinter
    io::IOBuffer
    indent_stack::Vector{Int}
    column::Int
    at_line_start::Bool
    separator::String
    max_width::Int
    _computing::Set{Tuple{UInt,UInt}}
    _memo::Dict{Tuple{UInt,UInt},String}
    _memo_refs::Vector{Any}
    print_symbolic_relation_ids::Bool
    debug_info::Dict{Tuple{UInt64,UInt64},String}
    constant_formatter::ConstantFormatter
end

function PrettyPrinter(; max_width::Int=92, print_symbolic_relation_ids::Bool=true, constant_formatter::ConstantFormatter=DEFAULT_CONSTANT_FORMATTER)
    return PrettyPrinter(
        IOBuffer(), [0], 0, true, "\n", max_width,
        Set{Tuple{UInt,UInt}}(), Dict{Tuple{UInt,UInt},String}(), Any[],
        print_symbolic_relation_ids,
        Dict{Tuple{UInt64,UInt64},String}(),
        constant_formatter,
    )
end

function indent_level(pp::PrettyPrinter)::Int
    return isempty(pp.indent_stack) ? 0 : last(pp.indent_stack)
end

function Base.write(pp::PrettyPrinter, s::AbstractString)
    if pp.separator == "\n" && pp.at_line_start && !isempty(strip(s))
        spaces = indent_level(pp)
        Base.write(pp.io, " " ^ spaces)
        pp.column = spaces
        pp.at_line_start = false
    end
    Base.write(pp.io, s)
    nl_pos = findlast('\n', s)
    if !isnothing(nl_pos)
        pp.column = length(s) - nl_pos
    else
        pp.column += length(s)
    end
    return nothing
end

function newline(pp::PrettyPrinter)
    Base.write(pp.io, pp.separator)
    if pp.separator == "\n"
        pp.at_line_start = true
        pp.column = 0
    end
    return nothing
end

function indent!(pp::PrettyPrinter)
    if pp.separator == "\n"
        push!(pp.indent_stack, pp.column)
    end
    return nothing
end

function indent_sexp!(pp::PrettyPrinter)
    if pp.separator == "\n"
        push!(pp.indent_stack, indent_level(pp) + 2)
    end
    return nothing
end

function dedent!(pp::PrettyPrinter)
    if pp.separator == "\n" && length(pp.indent_stack) > 1
        pop!(pp.indent_stack)
    end
    return nothing
end

function try_flat(pp::PrettyPrinter, msg, pretty_fn::Function)
    memo_key = (objectid(msg), objectid(pretty_fn))
    if !haskey(pp._memo, memo_key) && !(memo_key in pp._computing)
        push!(pp._computing, memo_key)
        saved_io = pp.io
        saved_sep = pp.separator
        saved_indent = pp.indent_stack
        saved_col = pp.column
        saved_at_line_start = pp.at_line_start
        try
            pp.io = IOBuffer()
            pp.separator = " "
            pp.indent_stack = [0]
            pp.column = 0
            pp.at_line_start = false
            pretty_fn(pp, msg)
            pp._memo[memo_key] = String(copy(pp.io.data[1:pp.io.size]))
            push!(pp._memo_refs, msg)
        finally
            pp.io = saved_io
            pp.separator = saved_sep
            pp.indent_stack = saved_indent
            pp.column = saved_col
            pp.at_line_start = saved_at_line_start
            delete!(pp._computing, memo_key)
        end
    end
    if haskey(pp._memo, memo_key)
        flat = pp._memo[memo_key]
        if pp.separator != "\n"
            return flat
        end
        effective_col = pp.at_line_start ? indent_level(pp) : pp.column
        if length(flat) + effective_col <= pp.max_width
            return flat
        end
    end
    return nothing
end

function get_output(pp::PrettyPrinter)::String
    return String(copy(pp.io.data[1:pp.io.size]))
end

"""
    format_decimal(formatter::ConstantFormatter, pp::PrettyPrinter, msg::Proto.DecimalValue)::String

Format a DecimalValue as a string.

Override this function for custom ConstantFormatter subtypes to customize decimal formatting.
"""
function format_decimal(formatter::DefaultConstantFormatter, pp::PrettyPrinter, msg::Proto.DecimalValue)::String
    int_val = Int128(msg.value.high) << 64 | Int128(msg.value.low)
    if msg.value.high & (UInt64(1) << 63) != 0
        int_val -= Int128(1) << 128
    end
    sign = ""
    if int_val < 0
        sign = "-"
        int_val = -int_val
    end
    digits = string(int_val)
    scale = Int(msg.scale)
    if scale <= 0
        decimal_str = digits * "." * repeat("0", -scale)
    elseif scale >= length(digits)
        decimal_str = "0." * repeat("0", scale - length(digits)) * digits
    else
        decimal_str = digits[1:end-scale] * "." * digits[end-scale+1:end]
    end
    return sign * decimal_str * "d" * string(msg.precision)
end

"""
    format_int128(formatter::ConstantFormatter, pp::PrettyPrinter, msg::Proto.Int128Value)::String

Format an Int128Value as a string.

Override this function for custom ConstantFormatter subtypes to customize int128 formatting.
"""
function format_int128(formatter::DefaultConstantFormatter, pp::PrettyPrinter, msg::Proto.Int128Value)::String
    value = Int128(msg.high) << 64 | Int128(msg.low)
    if msg.high & (UInt64(1) << 63) != 0
        value -= Int128(1) << 128
    end
    return string(value) * "i128"
end

"""
    format_uint128(formatter::ConstantFormatter, pp::PrettyPrinter, msg::Proto.UInt128Value)::String

Format a UInt128Value as a string.

Override this function for custom ConstantFormatter subtypes to customize uint128 formatting.
"""
function format_uint128(formatter::DefaultConstantFormatter, pp::PrettyPrinter, msg::Proto.UInt128Value)::String
    value = UInt128(msg.high) << 64 | UInt128(msg.low)
    return "0x" * string(value, base=16)
end

"""
    format_int(formatter::ConstantFormatter, pp::PrettyPrinter, v::Int64)::String

Format an integer value as a string.

Override this function for custom ConstantFormatter subtypes to customize integer formatting.
"""
format_int(formatter::DefaultConstantFormatter, pp::PrettyPrinter, v::Int64)::String = string(v)

"""
    format_float(formatter::ConstantFormatter, pp::PrettyPrinter, v::Float64)::String

Format a Float64 value as a string.

Override this function for custom ConstantFormatter subtypes to customize float formatting.
"""
format_float(formatter::DefaultConstantFormatter, pp::PrettyPrinter, v::Float64)::String = lowercase(string(v))

"""
    format_string(formatter::ConstantFormatter, pp::PrettyPrinter, s::AbstractString)::String

Format a string value with proper escaping.

Override this function for custom ConstantFormatter subtypes to customize string formatting.
"""
function format_string(formatter::DefaultConstantFormatter, pp::PrettyPrinter, s::AbstractString)::String
    escaped = replace(s, "\\" => "\\\\")
    escaped = replace(escaped, "\"" => "\\\"")
    escaped = replace(escaped, "\n" => "\\n")
    escaped = replace(escaped, "\r" => "\\r")
    escaped = replace(escaped, "\t" => "\\t")
    return "\"" * escaped * "\""
end

"""
    format_bool(formatter::ConstantFormatter, pp::PrettyPrinter, v::Bool)::String

Format a boolean value as a string.

Override this function for custom ConstantFormatter subtypes to customize boolean formatting.
"""
format_bool(formatter::DefaultConstantFormatter, pp::PrettyPrinter, v::Bool)::String = v ? "true" : "false"

"""
    format_int32(formatter::ConstantFormatter, pp::PrettyPrinter, v::Int32)::String

Format an Int32 value as a string with the `i32` suffix.

Override this function for custom ConstantFormatter subtypes to customize Int32 formatting.
"""
format_int32(formatter::DefaultConstantFormatter, pp::PrettyPrinter, v::Int32)::String = string(Int64(v)) * "i32"

"""
    format_float32(formatter::ConstantFormatter, pp::PrettyPrinter, v::Float32)::String

Format a Float32 value as a string with the `f32` suffix.

Override this function for custom ConstantFormatter subtypes to customize Float32 formatting.
"""
format_float32(formatter::DefaultConstantFormatter, pp::PrettyPrinter, v::Float32)::String = format_float32_literal(v)

"""
    format_uint32(formatter::ConstantFormatter, pp::PrettyPrinter, v::UInt32)::String

Format a UInt32 value as a string with the `u32` suffix.

Override this function for custom ConstantFormatter subtypes to customize UInt32 formatting.
"""
format_uint32(formatter::DefaultConstantFormatter, pp::PrettyPrinter, v::UInt32)::String = string(Int64(v)) * "u32"

# Fallback methods for custom formatters that don't override all types
# These delegate to the default formatter
format_decimal(formatter::ConstantFormatter, pp::PrettyPrinter, msg::Proto.DecimalValue)::String = format_decimal(DEFAULT_CONSTANT_FORMATTER, pp, msg)
format_int128(formatter::ConstantFormatter, pp::PrettyPrinter, msg::Proto.Int128Value)::String = format_int128(DEFAULT_CONSTANT_FORMATTER, pp, msg)
format_uint128(formatter::ConstantFormatter, pp::PrettyPrinter, msg::Proto.UInt128Value)::String = format_uint128(DEFAULT_CONSTANT_FORMATTER, pp, msg)
format_int(formatter::ConstantFormatter, pp::PrettyPrinter, v::Int64)::String = format_int(DEFAULT_CONSTANT_FORMATTER, pp, v)
format_float(formatter::ConstantFormatter, pp::PrettyPrinter, v::Float64)::String = format_float(DEFAULT_CONSTANT_FORMATTER, pp, v)
format_string(formatter::ConstantFormatter, pp::PrettyPrinter, s::AbstractString)::String = format_string(DEFAULT_CONSTANT_FORMATTER, pp, s)
format_bool(formatter::ConstantFormatter, pp::PrettyPrinter, v::Bool)::String = format_bool(DEFAULT_CONSTANT_FORMATTER, pp, v)
format_int32(formatter::ConstantFormatter, pp::PrettyPrinter, v::Int32)::String = format_int32(DEFAULT_CONSTANT_FORMATTER, pp, v)
format_uint32(formatter::ConstantFormatter, pp::PrettyPrinter, v::UInt32)::String = format_uint32(DEFAULT_CONSTANT_FORMATTER, pp, v)
format_float32(formatter::ConstantFormatter, pp::PrettyPrinter, v::Float32)::String = format_float32(DEFAULT_CONSTANT_FORMATTER, pp, v)

# Convenience methods that use pp.constant_formatter
format_decimal(pp::PrettyPrinter, msg::Proto.DecimalValue)::String = format_decimal(pp.constant_formatter, pp, msg)
format_int128(pp::PrettyPrinter, msg::Proto.Int128Value)::String = format_int128(pp.constant_formatter, pp, msg)
format_uint128(pp::PrettyPrinter, msg::Proto.UInt128Value)::String = format_uint128(pp.constant_formatter, pp, msg)
format_int(pp::PrettyPrinter, v::Int64)::String = format_int(pp.constant_formatter, pp, v)
format_float(pp::PrettyPrinter, v::Float64)::String = format_float(pp.constant_formatter, pp, v)
format_string(pp::PrettyPrinter, s::AbstractString)::String = format_string(pp.constant_formatter, pp, s)
format_bool(pp::PrettyPrinter, v::Bool)::String = format_bool(pp.constant_formatter, pp, v)
format_int32(pp::PrettyPrinter, v::Int32)::String = format_int32(pp.constant_formatter, pp, v)
format_uint32(pp::PrettyPrinter, v::UInt32)::String = format_uint32(pp.constant_formatter, pp, v)
format_float32(pp::PrettyPrinter, v::Float32)::String = format_float32(pp.constant_formatter, pp, v)

function format_float32_literal(v::Float32)::String
    isinf(v) && return "inf32"
    isnan(v) && return "nan32"
    return lowercase(string(v)) * "f32"
end

# Legacy function names for backward compatibility
format_float64(v::Float64)::String = lowercase(string(v))
function format_string_value(s::AbstractString)::String
    escaped = replace(s, "\\" => "\\\\")
    escaped = replace(escaped, "\"" => "\\\"")
    escaped = replace(escaped, "\n" => "\\n")
    escaped = replace(escaped, "\r" => "\\r")
    escaped = replace(escaped, "\t" => "\\t")
    return "\"" * escaped * "\""
end

function fragment_id_to_string(pp::PrettyPrinter, msg::Proto.FragmentId)::String
    if isempty(msg.id)
        return ""
    end
    return String(copy(msg.id))
end

function start_pretty_fragment(pp::PrettyPrinter, msg::Proto.Fragment)::Nothing
    debug_info = msg.debug_info
    if isnothing(debug_info)
        return nothing
    end
    for (rid, name) in zip(debug_info.ids, debug_info.orig_names)
        pp.debug_info[(rid.id_low, rid.id_high)] = name
    end
    return nothing
end

function relation_id_to_string(pp::PrettyPrinter, msg::Proto.RelationId)::Union{String,Nothing}
    !pp.print_symbolic_relation_ids && return nothing
    return get(pp.debug_info, (msg.id_low, msg.id_high), nothing)
end

function relation_id_to_uint128(pp::PrettyPrinter, msg::Proto.RelationId)
    return Proto.UInt128Value(msg.id_low, msg.id_high)
end

function write_debug_info(pp::PrettyPrinter)::Nothing
    isempty(pp.debug_info) && return nothing
    Base.write(pp.io, "\n;; Debug information\n")
    Base.write(pp.io, ";; -----------------------\n")
    Base.write(pp.io, ";; Original names\n")
    for ((id_low, id_high), name) in sort(collect(pp.debug_info); by=x -> x[2])
        value = UInt128(id_high) << 64 | UInt128(id_low)
        Base.write(pp.io, ";; \t ID `0x" * string(value, base=16) * "` -> `" * name * "`\n")
    end
    return nothing
end

# --- Helper functions ---

function deconstruct_relation_keys(pp::PrettyPrinter, msg::Proto.TargetRelations)::Tuple{Vector{Proto.NamedColumn}, Bool}
    return (msg.keys, msg.synthetic_key,)
end

function deconstruct_load_errors_optional(pp::PrettyPrinter, msg::Proto.TargetRelations)::Union{Nothing, Proto.RelationId}
    if _has_proto_field(msg, Symbol("load_errors"))
        return msg.load_errors
    else
        _t1935 = nothing
    end
    return nothing
end

function deconstruct_csv_data_columns_optional(pp::PrettyPrinter, msg::Proto.CSVData)::Union{Nothing, Vector{Proto.GNFColumn}}
    if _has_proto_field(msg, Symbol("relations"))
        return nothing
    else
        _t1936 = nothing
    end
    return msg.columns
end

function deconstruct_csv_data_relations_optional(pp::PrettyPrinter, msg::Proto.CSVData)::Union{Nothing, Proto.TargetRelations}
    if _has_proto_field(msg, Symbol("relations"))
        return msg.relations
    else
        _t1937 = nothing
    end
    return nothing
end

function deconstruct_export_csv_output_location(pp::PrettyPrinter, msg::Proto.ExportCSVConfig)::Tuple{String, String}
    return (msg.path, msg.transaction_output_name,)
end

function _make_value_int32(pp::PrettyPrinter, v::Int32)::Proto.Value
    _t1938 = Proto.Value(value=OneOf(:int32_value, v))
    return _t1938
end

function _make_value_int64(pp::PrettyPrinter, v::Int64)::Proto.Value
    _t1939 = Proto.Value(value=OneOf(:int_value, v))
    return _t1939
end

function _make_value_float64(pp::PrettyPrinter, v::Float64)::Proto.Value
    _t1940 = Proto.Value(value=OneOf(:float_value, v))
    return _t1940
end

function _make_value_string(pp::PrettyPrinter, v::String)::Proto.Value
    _t1941 = Proto.Value(value=OneOf(:string_value, v))
    return _t1941
end

function _make_value_boolean(pp::PrettyPrinter, v::Bool)::Proto.Value
    _t1942 = Proto.Value(value=OneOf(:boolean_value, v))
    return _t1942
end

function _make_value_uint128(pp::PrettyPrinter, v::Proto.UInt128Value)::Proto.Value
    _t1943 = Proto.Value(value=OneOf(:uint128_value, v))
    return _t1943
end

function deconstruct_configure(pp::PrettyPrinter, msg::Proto.Configure)::Vector{Tuple{String, Proto.Value}}
    result = Tuple{String, Proto.Value}[]
    if msg.ivm_config.level == Proto.MaintenanceLevel.MAINTENANCE_LEVEL_AUTO
        _t1944 = _make_value_string(pp, "auto")
        push!(result, ("ivm.maintenance_level", _t1944,))
    else
        if msg.ivm_config.level == Proto.MaintenanceLevel.MAINTENANCE_LEVEL_ALL
            _t1945 = _make_value_string(pp, "all")
            push!(result, ("ivm.maintenance_level", _t1945,))
        else
            if msg.ivm_config.level == Proto.MaintenanceLevel.MAINTENANCE_LEVEL_OFF
                _t1946 = _make_value_string(pp, "off")
                push!(result, ("ivm.maintenance_level", _t1946,))
            end
        end
    end
    _t1947 = _make_value_int64(pp, msg.semantics_version)
    push!(result, ("semantics_version", _t1947,))
    for pair in sort([(k, v) for (k, v) in msg.configuration_values])
        push!(result, pair)
    end
    return sort(result)
end

function deconstruct_csv_config(pp::PrettyPrinter, msg::Proto.CSVConfig)::Vector{Tuple{String, Proto.Value}}
    result = Tuple{String, Proto.Value}[]
    _t1948 = _make_value_int32(pp, msg.header_row)
    push!(result, ("csv_header_row", _t1948,))
    _t1949 = _make_value_int64(pp, msg.skip)
    push!(result, ("csv_skip", _t1949,))
    if msg.new_line != ""
        _t1950 = _make_value_string(pp, msg.new_line)
        push!(result, ("csv_new_line", _t1950,))
    end
    _t1951 = _make_value_string(pp, msg.delimiter)
    push!(result, ("csv_delimiter", _t1951,))
    _t1952 = _make_value_string(pp, msg.quotechar)
    push!(result, ("csv_quotechar", _t1952,))
    _t1953 = _make_value_string(pp, msg.escapechar)
    push!(result, ("csv_escapechar", _t1953,))
    if msg.comment != ""
        _t1954 = _make_value_string(pp, msg.comment)
        push!(result, ("csv_comment", _t1954,))
    end
    for missing_string in msg.missing_strings
        _t1955 = _make_value_string(pp, missing_string)
        push!(result, ("csv_missing_strings", _t1955,))
    end
    _t1956 = _make_value_string(pp, msg.decimal_separator)
    push!(result, ("csv_decimal_separator", _t1956,))
    _t1957 = _make_value_string(pp, msg.encoding)
    push!(result, ("csv_encoding", _t1957,))
    _t1958 = _make_value_string(pp, msg.compression)
    push!(result, ("csv_compression", _t1958,))
    if msg.partition_size_mb != 0
        _t1959 = _make_value_int64(pp, msg.partition_size_mb)
        push!(result, ("csv_partition_size_mb", _t1959,))
    end
    return sort(result)
end

function deconstruct_csv_storage_integration_optional(pp::PrettyPrinter, msg::Proto.CSVConfig)::Union{Nothing, Vector{Tuple{String, Proto.Value}}}
    if !_has_proto_field(msg, Symbol("storage_integration"))
        return nothing
    else
        _t1960 = nothing
    end
    si = msg.storage_integration
    result = Tuple{String, Proto.Value}[]
    if si.provider != ""
        _t1961 = _make_value_string(pp, si.provider)
        push!(result, ("provider", _t1961,))
    end
    if si.azure_sas_token != ""
        _t1962 = _make_value_string(pp, "***")
        push!(result, ("azure_sas_token", _t1962,))
    end
    if si.s3_region != ""
        _t1963 = _make_value_string(pp, si.s3_region)
        push!(result, ("s3_region", _t1963,))
    end
    if si.s3_access_key_id != ""
        _t1964 = _make_value_string(pp, "***")
        push!(result, ("s3_access_key_id", _t1964,))
    end
    if si.s3_secret_access_key != ""
        _t1965 = _make_value_string(pp, "***")
        push!(result, ("s3_secret_access_key", _t1965,))
    end
    return sort(result)
end

function deconstruct_betree_info_config(pp::PrettyPrinter, msg::Proto.BeTreeInfo)::Vector{Tuple{String, Proto.Value}}
    result = Tuple{String, Proto.Value}[]
    _t1966 = _make_value_float64(pp, msg.storage_config.epsilon)
    push!(result, ("betree_config_epsilon", _t1966,))
    _t1967 = _make_value_int64(pp, msg.storage_config.max_pivots)
    push!(result, ("betree_config_max_pivots", _t1967,))
    _t1968 = _make_value_int64(pp, msg.storage_config.max_deltas)
    push!(result, ("betree_config_max_deltas", _t1968,))
    _t1969 = _make_value_int64(pp, msg.storage_config.max_leaf)
    push!(result, ("betree_config_max_leaf", _t1969,))
    if _has_proto_field(msg.relation_locator, Symbol("root_pageid"))
        if !isnothing(_get_oneof_field(msg.relation_locator, :root_pageid))
            _t1970 = _make_value_uint128(pp, _get_oneof_field(msg.relation_locator, :root_pageid))
            push!(result, ("betree_locator_root_pageid", _t1970,))
        end
    end
    if _has_proto_field(msg.relation_locator, Symbol("inline_data"))
        if !isnothing(_get_oneof_field(msg.relation_locator, :inline_data))
            _t1971 = _make_value_string(pp, String(copy(_get_oneof_field(msg.relation_locator, :inline_data))))
            push!(result, ("betree_locator_inline_data", _t1971,))
        end
    end
    _t1972 = _make_value_int64(pp, msg.relation_locator.element_count)
    push!(result, ("betree_locator_element_count", _t1972,))
    _t1973 = _make_value_int64(pp, msg.relation_locator.tree_height)
    push!(result, ("betree_locator_tree_height", _t1973,))
    return sort(result)
end

function deconstruct_export_csv_config(pp::PrettyPrinter, msg::Proto.ExportCSVConfig)::Vector{Tuple{String, Proto.Value}}
    result = Tuple{String, Proto.Value}[]
    if !isnothing(msg.partition_size)
        _t1974 = _make_value_int64(pp, msg.partition_size)
        push!(result, ("partition_size", _t1974,))
    end
    if !isnothing(msg.compression)
        _t1975 = _make_value_string(pp, msg.compression)
        push!(result, ("compression", _t1975,))
    end
    if !isnothing(msg.syntax_header_row)
        _t1976 = _make_value_boolean(pp, msg.syntax_header_row)
        push!(result, ("syntax_header_row", _t1976,))
    end
    if !isnothing(msg.syntax_missing_string)
        _t1977 = _make_value_string(pp, msg.syntax_missing_string)
        push!(result, ("syntax_missing_string", _t1977,))
    end
    if !isnothing(msg.syntax_delim)
        _t1978 = _make_value_string(pp, msg.syntax_delim)
        push!(result, ("syntax_delim", _t1978,))
    end
    if !isnothing(msg.syntax_quotechar)
        _t1979 = _make_value_string(pp, msg.syntax_quotechar)
        push!(result, ("syntax_quotechar", _t1979,))
    end
    if !isnothing(msg.syntax_escapechar)
        _t1980 = _make_value_string(pp, msg.syntax_escapechar)
        push!(result, ("syntax_escapechar", _t1980,))
    end
    return sort(result)
end

function mask_secret_value(pp::PrettyPrinter, pair::Tuple{String, String})::String
    return "***"
end

function deconstruct_iceberg_catalog_config_scope_optional(pp::PrettyPrinter, msg::Proto.IcebergCatalogConfig)::Union{Nothing, String}
    if msg.scope != ""
        return msg.scope
    else
        _t1981 = nothing
    end
    return nothing
end

function deconstruct_iceberg_data_columns_optional(pp::PrettyPrinter, msg::Proto.IcebergData)::Union{Nothing, Vector{Proto.GNFColumn}}
    if _has_proto_field(msg, Symbol("relations"))
        return nothing
    else
        _t1982 = nothing
    end
    return msg.columns
end

function deconstruct_iceberg_data_relations_optional(pp::PrettyPrinter, msg::Proto.IcebergData)::Union{Nothing, Proto.TargetRelations}
    if _has_proto_field(msg, Symbol("relations"))
        return msg.relations
    else
        _t1983 = nothing
    end
    return nothing
end

function deconstruct_iceberg_data_from_snapshot_optional(pp::PrettyPrinter, msg::Proto.IcebergData)::Union{Nothing, String}
    if msg.from_snapshot != ""
        return msg.from_snapshot
    else
        _t1984 = nothing
    end
    return nothing
end

function deconstruct_iceberg_data_to_snapshot_optional(pp::PrettyPrinter, msg::Proto.IcebergData)::Union{Nothing, String}
    if msg.to_snapshot != ""
        return msg.to_snapshot
    else
        _t1985 = nothing
    end
    return nothing
end

function deconstruct_export_iceberg_config_optional(pp::PrettyPrinter, msg::Proto.ExportIcebergConfig)::Union{Nothing, Vector{Tuple{String, Proto.Value}}}
    result = Tuple{String, Proto.Value}[]
    if msg.prefix != ""
        _t1986 = _make_value_string(pp, msg.prefix)
        push!(result, ("prefix", _t1986,))
    end
    if msg.target_file_size_bytes != 0
        _t1987 = _make_value_int64(pp, msg.target_file_size_bytes)
        push!(result, ("target_file_size_bytes", _t1987,))
    end
    if msg.compression != ""
        _t1988 = _make_value_string(pp, msg.compression)
        push!(result, ("compression", _t1988,))
    end
    if length(result) == 0
        return nothing
    else
        _t1989 = nothing
    end
    return sort(result)
end

function deconstruct_relation_id_string(pp::PrettyPrinter, msg::Proto.RelationId)::String
    name = relation_id_to_string(pp, msg)
    return name
end

function deconstruct_relation_id_uint128(pp::PrettyPrinter, msg::Proto.RelationId)::Union{Nothing, Proto.UInt128Value}
    name = relation_id_to_string(pp, msg)
    if isnothing(name)
        return relation_id_to_uint128(pp, msg)
    else
        _t1990 = nothing
    end
    return nothing
end

function deconstruct_bindings(pp::PrettyPrinter, abs::Proto.Abstraction)::Tuple{Vector{Proto.Binding}, Vector{Proto.Binding}}
    n = length(abs.vars)
    return (abs.vars[0 + 1:n], Proto.Binding[],)
end

function deconstruct_bindings_with_arity(pp::PrettyPrinter, abs::Proto.Abstraction, value_arity::Int64)::Tuple{Vector{Proto.Binding}, Vector{Proto.Binding}}
    n = length(abs.vars)
    key_end = (n - value_arity)
    return (abs.vars[0 + 1:key_end], abs.vars[key_end + 1:n],)
end

# --- Pretty-print functions ---

function pretty_transaction(pp::PrettyPrinter, msg::Proto.Transaction)
    flat875 = try_flat(pp, msg, pretty_transaction)
    if !isnothing(flat875)
        write(pp, flat875)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("configure"))
            _t1732 = _dollar_dollar.configure
        else
            _t1732 = nothing
        end
        if _has_proto_field(_dollar_dollar, Symbol("sync"))
            _t1733 = _dollar_dollar.sync
        else
            _t1733 = nothing
        end
        fields866 = (_t1732, _t1733, _dollar_dollar.epochs,)
        unwrapped_fields867 = fields866
        write(pp, "(transaction")
        indent_sexp!(pp)
        field868 = unwrapped_fields867[1]
        if !isnothing(field868)
            newline(pp)
            opt_val869 = field868
            pretty_configure(pp, opt_val869)
        end
        field870 = unwrapped_fields867[2]
        if !isnothing(field870)
            newline(pp)
            opt_val871 = field870
            pretty_sync(pp, opt_val871)
        end
        field872 = unwrapped_fields867[3]
        if !isempty(field872)
            newline(pp)
            for (i1734, elem873) in enumerate(field872)
                i874 = i1734 - 1
                if (i874 > 0)
                    newline(pp)
                end
                pretty_epoch(pp, elem873)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_configure(pp::PrettyPrinter, msg::Proto.Configure)
    flat878 = try_flat(pp, msg, pretty_configure)
    if !isnothing(flat878)
        write(pp, flat878)
        return nothing
    else
        _dollar_dollar = msg
        _t1735 = deconstruct_configure(pp, _dollar_dollar)
        fields876 = _t1735
        unwrapped_fields877 = fields876
        write(pp, "(configure")
        indent_sexp!(pp)
        newline(pp)
        pretty_config_dict(pp, unwrapped_fields877)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_config_dict(pp::PrettyPrinter, msg::Vector{Tuple{String, Proto.Value}})
    flat882 = try_flat(pp, msg, pretty_config_dict)
    if !isnothing(flat882)
        write(pp, flat882)
        return nothing
    else
        fields879 = msg
        write(pp, "{")
        indent!(pp)
        if !isempty(fields879)
            newline(pp)
            for (i1736, elem880) in enumerate(fields879)
                i881 = i1736 - 1
                if (i881 > 0)
                    newline(pp)
                end
                pretty_config_key_value(pp, elem880)
            end
        end
        dedent!(pp)
        write(pp, "}")
    end
    return nothing
end

function pretty_config_key_value(pp::PrettyPrinter, msg::Tuple{String, Proto.Value})
    flat887 = try_flat(pp, msg, pretty_config_key_value)
    if !isnothing(flat887)
        write(pp, flat887)
        return nothing
    else
        _dollar_dollar = msg
        fields883 = (_dollar_dollar[1], _dollar_dollar[2],)
        unwrapped_fields884 = fields883
        write(pp, ":")
        field885 = unwrapped_fields884[1]
        write(pp, field885)
        write(pp, " ")
        field886 = unwrapped_fields884[2]
        pretty_raw_value(pp, field886)
    end
    return nothing
end

function pretty_raw_value(pp::PrettyPrinter, msg::Proto.Value)
    flat913 = try_flat(pp, msg, pretty_raw_value)
    if !isnothing(flat913)
        write(pp, flat913)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("date_value"))
            _t1737 = _get_oneof_field(_dollar_dollar, :date_value)
        else
            _t1737 = nothing
        end
        deconstruct_result911 = _t1737
        if !isnothing(deconstruct_result911)
            unwrapped912 = deconstruct_result911
            pretty_raw_date(pp, unwrapped912)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("datetime_value"))
                _t1738 = _get_oneof_field(_dollar_dollar, :datetime_value)
            else
                _t1738 = nothing
            end
            deconstruct_result909 = _t1738
            if !isnothing(deconstruct_result909)
                unwrapped910 = deconstruct_result909
                pretty_raw_datetime(pp, unwrapped910)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("string_value"))
                    _t1739 = _get_oneof_field(_dollar_dollar, :string_value)
                else
                    _t1739 = nothing
                end
                deconstruct_result907 = _t1739
                if !isnothing(deconstruct_result907)
                    unwrapped908 = deconstruct_result907
                    write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped908))
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("int32_value"))
                        _t1740 = _get_oneof_field(_dollar_dollar, :int32_value)
                    else
                        _t1740 = nothing
                    end
                    deconstruct_result905 = _t1740
                    if !isnothing(deconstruct_result905)
                        unwrapped906 = deconstruct_result905
                        write(pp, (string(Int64(unwrapped906)) * "i32"))
                    else
                        _dollar_dollar = msg
                        if _has_proto_field(_dollar_dollar, Symbol("int_value"))
                            _t1741 = _get_oneof_field(_dollar_dollar, :int_value)
                        else
                            _t1741 = nothing
                        end
                        deconstruct_result903 = _t1741
                        if !isnothing(deconstruct_result903)
                            unwrapped904 = deconstruct_result903
                            write(pp, string(unwrapped904))
                        else
                            _dollar_dollar = msg
                            if _has_proto_field(_dollar_dollar, Symbol("float32_value"))
                                _t1742 = _get_oneof_field(_dollar_dollar, :float32_value)
                            else
                                _t1742 = nothing
                            end
                            deconstruct_result901 = _t1742
                            if !isnothing(deconstruct_result901)
                                unwrapped902 = deconstruct_result901
                                write(pp, format_float32_literal(unwrapped902))
                            else
                                _dollar_dollar = msg
                                if _has_proto_field(_dollar_dollar, Symbol("float_value"))
                                    _t1743 = _get_oneof_field(_dollar_dollar, :float_value)
                                else
                                    _t1743 = nothing
                                end
                                deconstruct_result899 = _t1743
                                if !isnothing(deconstruct_result899)
                                    unwrapped900 = deconstruct_result899
                                    write(pp, lowercase(string(unwrapped900)))
                                else
                                    _dollar_dollar = msg
                                    if _has_proto_field(_dollar_dollar, Symbol("uint32_value"))
                                        _t1744 = _get_oneof_field(_dollar_dollar, :uint32_value)
                                    else
                                        _t1744 = nothing
                                    end
                                    deconstruct_result897 = _t1744
                                    if !isnothing(deconstruct_result897)
                                        unwrapped898 = deconstruct_result897
                                        write(pp, (string(Int64(unwrapped898)) * "u32"))
                                    else
                                        _dollar_dollar = msg
                                        if _has_proto_field(_dollar_dollar, Symbol("uint128_value"))
                                            _t1745 = _get_oneof_field(_dollar_dollar, :uint128_value)
                                        else
                                            _t1745 = nothing
                                        end
                                        deconstruct_result895 = _t1745
                                        if !isnothing(deconstruct_result895)
                                            unwrapped896 = deconstruct_result895
                                            write(pp, format_uint128(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped896))
                                        else
                                            _dollar_dollar = msg
                                            if _has_proto_field(_dollar_dollar, Symbol("int128_value"))
                                                _t1746 = _get_oneof_field(_dollar_dollar, :int128_value)
                                            else
                                                _t1746 = nothing
                                            end
                                            deconstruct_result893 = _t1746
                                            if !isnothing(deconstruct_result893)
                                                unwrapped894 = deconstruct_result893
                                                write(pp, format_int128(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped894))
                                            else
                                                _dollar_dollar = msg
                                                if _has_proto_field(_dollar_dollar, Symbol("decimal_value"))
                                                    _t1747 = _get_oneof_field(_dollar_dollar, :decimal_value)
                                                else
                                                    _t1747 = nothing
                                                end
                                                deconstruct_result891 = _t1747
                                                if !isnothing(deconstruct_result891)
                                                    unwrapped892 = deconstruct_result891
                                                    write(pp, format_decimal(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped892))
                                                else
                                                    _dollar_dollar = msg
                                                    if _has_proto_field(_dollar_dollar, Symbol("boolean_value"))
                                                        _t1748 = _get_oneof_field(_dollar_dollar, :boolean_value)
                                                    else
                                                        _t1748 = nothing
                                                    end
                                                    deconstruct_result889 = _t1748
                                                    if !isnothing(deconstruct_result889)
                                                        unwrapped890 = deconstruct_result889
                                                        pretty_boolean_value(pp, unwrapped890)
                                                    else
                                                        fields888 = msg
                                                        write(pp, "missing")
                                                    end
                                                end
                                            end
                                        end
                                    end
                                end
                            end
                        end
                    end
                end
            end
        end
    end
    return nothing
end

function pretty_raw_date(pp::PrettyPrinter, msg::Proto.DateValue)
    flat919 = try_flat(pp, msg, pretty_raw_date)
    if !isnothing(flat919)
        write(pp, flat919)
        return nothing
    else
        _dollar_dollar = msg
        fields914 = (Int64(_dollar_dollar.year), Int64(_dollar_dollar.month), Int64(_dollar_dollar.day),)
        unwrapped_fields915 = fields914
        write(pp, "(date")
        indent_sexp!(pp)
        newline(pp)
        field916 = unwrapped_fields915[1]
        write(pp, string(field916))
        newline(pp)
        field917 = unwrapped_fields915[2]
        write(pp, string(field917))
        newline(pp)
        field918 = unwrapped_fields915[3]
        write(pp, string(field918))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_raw_datetime(pp::PrettyPrinter, msg::Proto.DateTimeValue)
    flat930 = try_flat(pp, msg, pretty_raw_datetime)
    if !isnothing(flat930)
        write(pp, flat930)
        return nothing
    else
        _dollar_dollar = msg
        fields920 = (Int64(_dollar_dollar.year), Int64(_dollar_dollar.month), Int64(_dollar_dollar.day), Int64(_dollar_dollar.hour), Int64(_dollar_dollar.minute), Int64(_dollar_dollar.second), Int64(_dollar_dollar.microsecond),)
        unwrapped_fields921 = fields920
        write(pp, "(datetime")
        indent_sexp!(pp)
        newline(pp)
        field922 = unwrapped_fields921[1]
        write(pp, string(field922))
        newline(pp)
        field923 = unwrapped_fields921[2]
        write(pp, string(field923))
        newline(pp)
        field924 = unwrapped_fields921[3]
        write(pp, string(field924))
        newline(pp)
        field925 = unwrapped_fields921[4]
        write(pp, string(field925))
        newline(pp)
        field926 = unwrapped_fields921[5]
        write(pp, string(field926))
        newline(pp)
        field927 = unwrapped_fields921[6]
        write(pp, string(field927))
        field928 = unwrapped_fields921[7]
        if !isnothing(field928)
            newline(pp)
            opt_val929 = field928
            write(pp, string(opt_val929))
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_boolean_value(pp::PrettyPrinter, msg::Bool)
    _dollar_dollar = msg
    if _dollar_dollar
        _t1749 = ()
    else
        _t1749 = nothing
    end
    deconstruct_result933 = _t1749
    if !isnothing(deconstruct_result933)
        unwrapped934 = deconstruct_result933
        write(pp, "true")
    else
        _dollar_dollar = msg
        if !_dollar_dollar
            _t1750 = ()
        else
            _t1750 = nothing
        end
        deconstruct_result931 = _t1750
        if !isnothing(deconstruct_result931)
            unwrapped932 = deconstruct_result931
            write(pp, "false")
        else
            throw(ParseError("No matching rule for boolean_value"))
        end
    end
    return nothing
end

function pretty_sync(pp::PrettyPrinter, msg::Proto.Sync)
    flat939 = try_flat(pp, msg, pretty_sync)
    if !isnothing(flat939)
        write(pp, flat939)
        return nothing
    else
        _dollar_dollar = msg
        fields935 = _dollar_dollar.fragments
        unwrapped_fields936 = fields935
        write(pp, "(sync")
        indent_sexp!(pp)
        if !isempty(unwrapped_fields936)
            newline(pp)
            for (i1751, elem937) in enumerate(unwrapped_fields936)
                i938 = i1751 - 1
                if (i938 > 0)
                    newline(pp)
                end
                pretty_fragment_id(pp, elem937)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_fragment_id(pp::PrettyPrinter, msg::Proto.FragmentId)
    flat942 = try_flat(pp, msg, pretty_fragment_id)
    if !isnothing(flat942)
        write(pp, flat942)
        return nothing
    else
        _dollar_dollar = msg
        fields940 = fragment_id_to_string(pp, _dollar_dollar)
        unwrapped_fields941 = fields940
        write(pp, ":")
        write(pp, unwrapped_fields941)
    end
    return nothing
end

function pretty_epoch(pp::PrettyPrinter, msg::Proto.Epoch)
    flat949 = try_flat(pp, msg, pretty_epoch)
    if !isnothing(flat949)
        write(pp, flat949)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.writes)
            _t1752 = _dollar_dollar.writes
        else
            _t1752 = nothing
        end
        if !isempty(_dollar_dollar.reads)
            _t1753 = _dollar_dollar.reads
        else
            _t1753 = nothing
        end
        fields943 = (_t1752, _t1753,)
        unwrapped_fields944 = fields943
        write(pp, "(epoch")
        indent_sexp!(pp)
        field945 = unwrapped_fields944[1]
        if !isnothing(field945)
            newline(pp)
            opt_val946 = field945
            pretty_epoch_writes(pp, opt_val946)
        end
        field947 = unwrapped_fields944[2]
        if !isnothing(field947)
            newline(pp)
            opt_val948 = field947
            pretty_epoch_reads(pp, opt_val948)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_epoch_writes(pp::PrettyPrinter, msg::Vector{Proto.Write})
    flat953 = try_flat(pp, msg, pretty_epoch_writes)
    if !isnothing(flat953)
        write(pp, flat953)
        return nothing
    else
        fields950 = msg
        write(pp, "(writes")
        indent_sexp!(pp)
        if !isempty(fields950)
            newline(pp)
            for (i1754, elem951) in enumerate(fields950)
                i952 = i1754 - 1
                if (i952 > 0)
                    newline(pp)
                end
                pretty_write(pp, elem951)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_write(pp::PrettyPrinter, msg::Proto.Write)
    flat962 = try_flat(pp, msg, pretty_write)
    if !isnothing(flat962)
        write(pp, flat962)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("define"))
            _t1755 = _get_oneof_field(_dollar_dollar, :define)
        else
            _t1755 = nothing
        end
        deconstruct_result960 = _t1755
        if !isnothing(deconstruct_result960)
            unwrapped961 = deconstruct_result960
            pretty_define(pp, unwrapped961)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("undefine"))
                _t1756 = _get_oneof_field(_dollar_dollar, :undefine)
            else
                _t1756 = nothing
            end
            deconstruct_result958 = _t1756
            if !isnothing(deconstruct_result958)
                unwrapped959 = deconstruct_result958
                pretty_undefine(pp, unwrapped959)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("context"))
                    _t1757 = _get_oneof_field(_dollar_dollar, :context)
                else
                    _t1757 = nothing
                end
                deconstruct_result956 = _t1757
                if !isnothing(deconstruct_result956)
                    unwrapped957 = deconstruct_result956
                    pretty_context(pp, unwrapped957)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("snapshot"))
                        _t1758 = _get_oneof_field(_dollar_dollar, :snapshot)
                    else
                        _t1758 = nothing
                    end
                    deconstruct_result954 = _t1758
                    if !isnothing(deconstruct_result954)
                        unwrapped955 = deconstruct_result954
                        pretty_snapshot(pp, unwrapped955)
                    else
                        throw(ParseError("No matching rule for write"))
                    end
                end
            end
        end
    end
    return nothing
end

function pretty_define(pp::PrettyPrinter, msg::Proto.Define)
    flat965 = try_flat(pp, msg, pretty_define)
    if !isnothing(flat965)
        write(pp, flat965)
        return nothing
    else
        _dollar_dollar = msg
        fields963 = _dollar_dollar.fragment
        unwrapped_fields964 = fields963
        write(pp, "(define")
        indent_sexp!(pp)
        newline(pp)
        pretty_fragment(pp, unwrapped_fields964)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_fragment(pp::PrettyPrinter, msg::Proto.Fragment)
    flat972 = try_flat(pp, msg, pretty_fragment)
    if !isnothing(flat972)
        write(pp, flat972)
        return nothing
    else
        _dollar_dollar = msg
        start_pretty_fragment(pp, _dollar_dollar)
        fields966 = (_dollar_dollar.id, _dollar_dollar.declarations,)
        unwrapped_fields967 = fields966
        write(pp, "(fragment")
        indent_sexp!(pp)
        newline(pp)
        field968 = unwrapped_fields967[1]
        pretty_new_fragment_id(pp, field968)
        field969 = unwrapped_fields967[2]
        if !isempty(field969)
            newline(pp)
            for (i1759, elem970) in enumerate(field969)
                i971 = i1759 - 1
                if (i971 > 0)
                    newline(pp)
                end
                pretty_declaration(pp, elem970)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_new_fragment_id(pp::PrettyPrinter, msg::Proto.FragmentId)
    flat974 = try_flat(pp, msg, pretty_new_fragment_id)
    if !isnothing(flat974)
        write(pp, flat974)
        return nothing
    else
        fields973 = msg
        pretty_fragment_id(pp, fields973)
    end
    return nothing
end

function pretty_declaration(pp::PrettyPrinter, msg::Proto.Declaration)
    flat983 = try_flat(pp, msg, pretty_declaration)
    if !isnothing(flat983)
        write(pp, flat983)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("def"))
            _t1760 = _get_oneof_field(_dollar_dollar, :def)
        else
            _t1760 = nothing
        end
        deconstruct_result981 = _t1760
        if !isnothing(deconstruct_result981)
            unwrapped982 = deconstruct_result981
            pretty_def(pp, unwrapped982)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("algorithm"))
                _t1761 = _get_oneof_field(_dollar_dollar, :algorithm)
            else
                _t1761 = nothing
            end
            deconstruct_result979 = _t1761
            if !isnothing(deconstruct_result979)
                unwrapped980 = deconstruct_result979
                pretty_algorithm(pp, unwrapped980)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("constraint"))
                    _t1762 = _get_oneof_field(_dollar_dollar, :constraint)
                else
                    _t1762 = nothing
                end
                deconstruct_result977 = _t1762
                if !isnothing(deconstruct_result977)
                    unwrapped978 = deconstruct_result977
                    pretty_constraint(pp, unwrapped978)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("data"))
                        _t1763 = _get_oneof_field(_dollar_dollar, :data)
                    else
                        _t1763 = nothing
                    end
                    deconstruct_result975 = _t1763
                    if !isnothing(deconstruct_result975)
                        unwrapped976 = deconstruct_result975
                        pretty_data(pp, unwrapped976)
                    else
                        throw(ParseError("No matching rule for declaration"))
                    end
                end
            end
        end
    end
    return nothing
end

function pretty_def(pp::PrettyPrinter, msg::Proto.Def)
    flat990 = try_flat(pp, msg, pretty_def)
    if !isnothing(flat990)
        write(pp, flat990)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1764 = _dollar_dollar.attrs
        else
            _t1764 = nothing
        end
        fields984 = (_dollar_dollar.name, _dollar_dollar.body, _t1764,)
        unwrapped_fields985 = fields984
        write(pp, "(def")
        indent_sexp!(pp)
        newline(pp)
        field986 = unwrapped_fields985[1]
        pretty_relation_id(pp, field986)
        newline(pp)
        field987 = unwrapped_fields985[2]
        pretty_abstraction(pp, field987)
        field988 = unwrapped_fields985[3]
        if !isnothing(field988)
            newline(pp)
            opt_val989 = field988
            pretty_attrs(pp, opt_val989)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_relation_id(pp::PrettyPrinter, msg::Proto.RelationId)
    flat995 = try_flat(pp, msg, pretty_relation_id)
    if !isnothing(flat995)
        write(pp, flat995)
        return nothing
    else
        _dollar_dollar = msg
        if !isnothing(relation_id_to_string(pp, _dollar_dollar))
            _t1766 = deconstruct_relation_id_string(pp, _dollar_dollar)
            _t1765 = _t1766
        else
            _t1765 = nothing
        end
        deconstruct_result993 = _t1765
        if !isnothing(deconstruct_result993)
            unwrapped994 = deconstruct_result993
            write(pp, ":")
            write(pp, unwrapped994)
        else
            _dollar_dollar = msg
            _t1767 = deconstruct_relation_id_uint128(pp, _dollar_dollar)
            deconstruct_result991 = _t1767
            if !isnothing(deconstruct_result991)
                unwrapped992 = deconstruct_result991
                write(pp, format_uint128(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped992))
            else
                throw(ParseError("No matching rule for relation_id"))
            end
        end
    end
    return nothing
end

function pretty_abstraction(pp::PrettyPrinter, msg::Proto.Abstraction)
    flat1000 = try_flat(pp, msg, pretty_abstraction)
    if !isnothing(flat1000)
        write(pp, flat1000)
        return nothing
    else
        _dollar_dollar = msg
        _t1768 = deconstruct_bindings(pp, _dollar_dollar)
        fields996 = (_t1768, _dollar_dollar.value,)
        unwrapped_fields997 = fields996
        write(pp, "(")
        indent!(pp)
        field998 = unwrapped_fields997[1]
        pretty_bindings(pp, field998)
        newline(pp)
        field999 = unwrapped_fields997[2]
        pretty_formula(pp, field999)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_bindings(pp::PrettyPrinter, msg::Tuple{Vector{Proto.Binding}, Vector{Proto.Binding}})
    flat1008 = try_flat(pp, msg, pretty_bindings)
    if !isnothing(flat1008)
        write(pp, flat1008)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar[2])
            _t1769 = _dollar_dollar[2]
        else
            _t1769 = nothing
        end
        fields1001 = (_dollar_dollar[1], _t1769,)
        unwrapped_fields1002 = fields1001
        write(pp, "[")
        indent!(pp)
        field1003 = unwrapped_fields1002[1]
        for (i1770, elem1004) in enumerate(field1003)
            i1005 = i1770 - 1
            if (i1005 > 0)
                newline(pp)
            end
            pretty_binding(pp, elem1004)
        end
        field1006 = unwrapped_fields1002[2]
        if !isnothing(field1006)
            newline(pp)
            opt_val1007 = field1006
            pretty_value_bindings(pp, opt_val1007)
        end
        dedent!(pp)
        write(pp, "]")
    end
    return nothing
end

function pretty_binding(pp::PrettyPrinter, msg::Proto.Binding)
    flat1013 = try_flat(pp, msg, pretty_binding)
    if !isnothing(flat1013)
        write(pp, flat1013)
        return nothing
    else
        _dollar_dollar = msg
        fields1009 = (_dollar_dollar.var.name, _dollar_dollar.var"#type",)
        unwrapped_fields1010 = fields1009
        field1011 = unwrapped_fields1010[1]
        write(pp, field1011)
        write(pp, "::")
        field1012 = unwrapped_fields1010[2]
        pretty_type(pp, field1012)
    end
    return nothing
end

function pretty_type(pp::PrettyPrinter, msg::Proto.var"#Type")
    flat1044 = try_flat(pp, msg, pretty_type)
    if !isnothing(flat1044)
        write(pp, flat1044)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("unspecified_type"))
            _t1771 = _get_oneof_field(_dollar_dollar, :unspecified_type)
        else
            _t1771 = nothing
        end
        deconstruct_result1042 = _t1771
        if !isnothing(deconstruct_result1042)
            unwrapped1043 = deconstruct_result1042
            pretty_unspecified_type(pp, unwrapped1043)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("string_type"))
                _t1772 = _get_oneof_field(_dollar_dollar, :string_type)
            else
                _t1772 = nothing
            end
            deconstruct_result1040 = _t1772
            if !isnothing(deconstruct_result1040)
                unwrapped1041 = deconstruct_result1040
                pretty_string_type(pp, unwrapped1041)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("int_type"))
                    _t1773 = _get_oneof_field(_dollar_dollar, :int_type)
                else
                    _t1773 = nothing
                end
                deconstruct_result1038 = _t1773
                if !isnothing(deconstruct_result1038)
                    unwrapped1039 = deconstruct_result1038
                    pretty_int_type(pp, unwrapped1039)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("float_type"))
                        _t1774 = _get_oneof_field(_dollar_dollar, :float_type)
                    else
                        _t1774 = nothing
                    end
                    deconstruct_result1036 = _t1774
                    if !isnothing(deconstruct_result1036)
                        unwrapped1037 = deconstruct_result1036
                        pretty_float_type(pp, unwrapped1037)
                    else
                        _dollar_dollar = msg
                        if _has_proto_field(_dollar_dollar, Symbol("uint128_type"))
                            _t1775 = _get_oneof_field(_dollar_dollar, :uint128_type)
                        else
                            _t1775 = nothing
                        end
                        deconstruct_result1034 = _t1775
                        if !isnothing(deconstruct_result1034)
                            unwrapped1035 = deconstruct_result1034
                            pretty_uint128_type(pp, unwrapped1035)
                        else
                            _dollar_dollar = msg
                            if _has_proto_field(_dollar_dollar, Symbol("int128_type"))
                                _t1776 = _get_oneof_field(_dollar_dollar, :int128_type)
                            else
                                _t1776 = nothing
                            end
                            deconstruct_result1032 = _t1776
                            if !isnothing(deconstruct_result1032)
                                unwrapped1033 = deconstruct_result1032
                                pretty_int128_type(pp, unwrapped1033)
                            else
                                _dollar_dollar = msg
                                if _has_proto_field(_dollar_dollar, Symbol("date_type"))
                                    _t1777 = _get_oneof_field(_dollar_dollar, :date_type)
                                else
                                    _t1777 = nothing
                                end
                                deconstruct_result1030 = _t1777
                                if !isnothing(deconstruct_result1030)
                                    unwrapped1031 = deconstruct_result1030
                                    pretty_date_type(pp, unwrapped1031)
                                else
                                    _dollar_dollar = msg
                                    if _has_proto_field(_dollar_dollar, Symbol("datetime_type"))
                                        _t1778 = _get_oneof_field(_dollar_dollar, :datetime_type)
                                    else
                                        _t1778 = nothing
                                    end
                                    deconstruct_result1028 = _t1778
                                    if !isnothing(deconstruct_result1028)
                                        unwrapped1029 = deconstruct_result1028
                                        pretty_datetime_type(pp, unwrapped1029)
                                    else
                                        _dollar_dollar = msg
                                        if _has_proto_field(_dollar_dollar, Symbol("missing_type"))
                                            _t1779 = _get_oneof_field(_dollar_dollar, :missing_type)
                                        else
                                            _t1779 = nothing
                                        end
                                        deconstruct_result1026 = _t1779
                                        if !isnothing(deconstruct_result1026)
                                            unwrapped1027 = deconstruct_result1026
                                            pretty_missing_type(pp, unwrapped1027)
                                        else
                                            _dollar_dollar = msg
                                            if _has_proto_field(_dollar_dollar, Symbol("decimal_type"))
                                                _t1780 = _get_oneof_field(_dollar_dollar, :decimal_type)
                                            else
                                                _t1780 = nothing
                                            end
                                            deconstruct_result1024 = _t1780
                                            if !isnothing(deconstruct_result1024)
                                                unwrapped1025 = deconstruct_result1024
                                                pretty_decimal_type(pp, unwrapped1025)
                                            else
                                                _dollar_dollar = msg
                                                if _has_proto_field(_dollar_dollar, Symbol("boolean_type"))
                                                    _t1781 = _get_oneof_field(_dollar_dollar, :boolean_type)
                                                else
                                                    _t1781 = nothing
                                                end
                                                deconstruct_result1022 = _t1781
                                                if !isnothing(deconstruct_result1022)
                                                    unwrapped1023 = deconstruct_result1022
                                                    pretty_boolean_type(pp, unwrapped1023)
                                                else
                                                    _dollar_dollar = msg
                                                    if _has_proto_field(_dollar_dollar, Symbol("int32_type"))
                                                        _t1782 = _get_oneof_field(_dollar_dollar, :int32_type)
                                                    else
                                                        _t1782 = nothing
                                                    end
                                                    deconstruct_result1020 = _t1782
                                                    if !isnothing(deconstruct_result1020)
                                                        unwrapped1021 = deconstruct_result1020
                                                        pretty_int32_type(pp, unwrapped1021)
                                                    else
                                                        _dollar_dollar = msg
                                                        if _has_proto_field(_dollar_dollar, Symbol("float32_type"))
                                                            _t1783 = _get_oneof_field(_dollar_dollar, :float32_type)
                                                        else
                                                            _t1783 = nothing
                                                        end
                                                        deconstruct_result1018 = _t1783
                                                        if !isnothing(deconstruct_result1018)
                                                            unwrapped1019 = deconstruct_result1018
                                                            pretty_float32_type(pp, unwrapped1019)
                                                        else
                                                            _dollar_dollar = msg
                                                            if _has_proto_field(_dollar_dollar, Symbol("uint32_type"))
                                                                _t1784 = _get_oneof_field(_dollar_dollar, :uint32_type)
                                                            else
                                                                _t1784 = nothing
                                                            end
                                                            deconstruct_result1016 = _t1784
                                                            if !isnothing(deconstruct_result1016)
                                                                unwrapped1017 = deconstruct_result1016
                                                                pretty_uint32_type(pp, unwrapped1017)
                                                            else
                                                                _dollar_dollar = msg
                                                                if _has_proto_field(_dollar_dollar, Symbol("fixed_type"))
                                                                    _t1785 = _get_oneof_field(_dollar_dollar, :fixed_type)
                                                                else
                                                                    _t1785 = nothing
                                                                end
                                                                deconstruct_result1014 = _t1785
                                                                if !isnothing(deconstruct_result1014)
                                                                    unwrapped1015 = deconstruct_result1014
                                                                    pretty_fixed_type(pp, unwrapped1015)
                                                                else
                                                                    throw(ParseError("No matching rule for type"))
                                                                end
                                                            end
                                                        end
                                                    end
                                                end
                                            end
                                        end
                                    end
                                end
                            end
                        end
                    end
                end
            end
        end
    end
    return nothing
end

function pretty_unspecified_type(pp::PrettyPrinter, msg::Proto.UnspecifiedType)
    fields1045 = msg
    write(pp, "UNKNOWN")
    return nothing
end

function pretty_string_type(pp::PrettyPrinter, msg::Proto.StringType)
    fields1046 = msg
    write(pp, "STRING")
    return nothing
end

function pretty_int_type(pp::PrettyPrinter, msg::Proto.IntType)
    fields1047 = msg
    write(pp, "INT")
    return nothing
end

function pretty_float_type(pp::PrettyPrinter, msg::Proto.FloatType)
    fields1048 = msg
    write(pp, "FLOAT")
    return nothing
end

function pretty_uint128_type(pp::PrettyPrinter, msg::Proto.UInt128Type)
    fields1049 = msg
    write(pp, "UINT128")
    return nothing
end

function pretty_int128_type(pp::PrettyPrinter, msg::Proto.Int128Type)
    fields1050 = msg
    write(pp, "INT128")
    return nothing
end

function pretty_date_type(pp::PrettyPrinter, msg::Proto.DateType)
    fields1051 = msg
    write(pp, "DATE")
    return nothing
end

function pretty_datetime_type(pp::PrettyPrinter, msg::Proto.DateTimeType)
    fields1052 = msg
    write(pp, "DATETIME")
    return nothing
end

function pretty_missing_type(pp::PrettyPrinter, msg::Proto.MissingType)
    fields1053 = msg
    write(pp, "MISSING")
    return nothing
end

function pretty_decimal_type(pp::PrettyPrinter, msg::Proto.DecimalType)
    flat1058 = try_flat(pp, msg, pretty_decimal_type)
    if !isnothing(flat1058)
        write(pp, flat1058)
        return nothing
    else
        _dollar_dollar = msg
        fields1054 = (Int64(_dollar_dollar.precision), Int64(_dollar_dollar.scale),)
        unwrapped_fields1055 = fields1054
        write(pp, "(DECIMAL")
        indent_sexp!(pp)
        newline(pp)
        field1056 = unwrapped_fields1055[1]
        write(pp, string(field1056))
        newline(pp)
        field1057 = unwrapped_fields1055[2]
        write(pp, string(field1057))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_boolean_type(pp::PrettyPrinter, msg::Proto.BooleanType)
    fields1059 = msg
    write(pp, "BOOLEAN")
    return nothing
end

function pretty_int32_type(pp::PrettyPrinter, msg::Proto.Int32Type)
    fields1060 = msg
    write(pp, "INT32")
    return nothing
end

function pretty_float32_type(pp::PrettyPrinter, msg::Proto.Float32Type)
    fields1061 = msg
    write(pp, "FLOAT32")
    return nothing
end

function pretty_uint32_type(pp::PrettyPrinter, msg::Proto.UInt32Type)
    fields1062 = msg
    write(pp, "UINT32")
    return nothing
end

function pretty_fixed_type(pp::PrettyPrinter, msg::Proto.FixedType)
    flat1065 = try_flat(pp, msg, pretty_fixed_type)
    if !isnothing(flat1065)
        write(pp, flat1065)
        return nothing
    else
        _dollar_dollar = msg
        fields1063 = Int64(_dollar_dollar.length)
        unwrapped_fields1064 = fields1063
        write(pp, "(FIXED")
        indent_sexp!(pp)
        newline(pp)
        write(pp, string(unwrapped_fields1064))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_value_bindings(pp::PrettyPrinter, msg::Vector{Proto.Binding})
    flat1069 = try_flat(pp, msg, pretty_value_bindings)
    if !isnothing(flat1069)
        write(pp, flat1069)
        return nothing
    else
        fields1066 = msg
        write(pp, "|")
        if !isempty(fields1066)
            write(pp, " ")
            for (i1786, elem1067) in enumerate(fields1066)
                i1068 = i1786 - 1
                if (i1068 > 0)
                    newline(pp)
                end
                pretty_binding(pp, elem1067)
            end
        end
    end
    return nothing
end

function pretty_formula(pp::PrettyPrinter, msg::Proto.Formula)
    flat1096 = try_flat(pp, msg, pretty_formula)
    if !isnothing(flat1096)
        write(pp, flat1096)
        return nothing
    else
        _dollar_dollar = msg
        if (_has_proto_field(_dollar_dollar, Symbol("conjunction")) && isempty(_get_oneof_field(_dollar_dollar, :conjunction).args))
            _t1787 = _get_oneof_field(_dollar_dollar, :conjunction)
        else
            _t1787 = nothing
        end
        deconstruct_result1094 = _t1787
        if !isnothing(deconstruct_result1094)
            unwrapped1095 = deconstruct_result1094
            pretty_true(pp, unwrapped1095)
        else
            _dollar_dollar = msg
            if (_has_proto_field(_dollar_dollar, Symbol("disjunction")) && isempty(_get_oneof_field(_dollar_dollar, :disjunction).args))
                _t1788 = _get_oneof_field(_dollar_dollar, :disjunction)
            else
                _t1788 = nothing
            end
            deconstruct_result1092 = _t1788
            if !isnothing(deconstruct_result1092)
                unwrapped1093 = deconstruct_result1092
                pretty_false(pp, unwrapped1093)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("exists"))
                    _t1789 = _get_oneof_field(_dollar_dollar, :exists)
                else
                    _t1789 = nothing
                end
                deconstruct_result1090 = _t1789
                if !isnothing(deconstruct_result1090)
                    unwrapped1091 = deconstruct_result1090
                    pretty_exists(pp, unwrapped1091)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("reduce"))
                        _t1790 = _get_oneof_field(_dollar_dollar, :reduce)
                    else
                        _t1790 = nothing
                    end
                    deconstruct_result1088 = _t1790
                    if !isnothing(deconstruct_result1088)
                        unwrapped1089 = deconstruct_result1088
                        pretty_reduce(pp, unwrapped1089)
                    else
                        _dollar_dollar = msg
                        if (_has_proto_field(_dollar_dollar, Symbol("conjunction")) && !isempty(_get_oneof_field(_dollar_dollar, :conjunction).args))
                            _t1791 = _get_oneof_field(_dollar_dollar, :conjunction)
                        else
                            _t1791 = nothing
                        end
                        deconstruct_result1086 = _t1791
                        if !isnothing(deconstruct_result1086)
                            unwrapped1087 = deconstruct_result1086
                            pretty_conjunction(pp, unwrapped1087)
                        else
                            _dollar_dollar = msg
                            if (_has_proto_field(_dollar_dollar, Symbol("disjunction")) && !isempty(_get_oneof_field(_dollar_dollar, :disjunction).args))
                                _t1792 = _get_oneof_field(_dollar_dollar, :disjunction)
                            else
                                _t1792 = nothing
                            end
                            deconstruct_result1084 = _t1792
                            if !isnothing(deconstruct_result1084)
                                unwrapped1085 = deconstruct_result1084
                                pretty_disjunction(pp, unwrapped1085)
                            else
                                _dollar_dollar = msg
                                if _has_proto_field(_dollar_dollar, Symbol("not"))
                                    _t1793 = _get_oneof_field(_dollar_dollar, :not)
                                else
                                    _t1793 = nothing
                                end
                                deconstruct_result1082 = _t1793
                                if !isnothing(deconstruct_result1082)
                                    unwrapped1083 = deconstruct_result1082
                                    pretty_not(pp, unwrapped1083)
                                else
                                    _dollar_dollar = msg
                                    if _has_proto_field(_dollar_dollar, Symbol("ffi"))
                                        _t1794 = _get_oneof_field(_dollar_dollar, :ffi)
                                    else
                                        _t1794 = nothing
                                    end
                                    deconstruct_result1080 = _t1794
                                    if !isnothing(deconstruct_result1080)
                                        unwrapped1081 = deconstruct_result1080
                                        pretty_ffi(pp, unwrapped1081)
                                    else
                                        _dollar_dollar = msg
                                        if _has_proto_field(_dollar_dollar, Symbol("atom"))
                                            _t1795 = _get_oneof_field(_dollar_dollar, :atom)
                                        else
                                            _t1795 = nothing
                                        end
                                        deconstruct_result1078 = _t1795
                                        if !isnothing(deconstruct_result1078)
                                            unwrapped1079 = deconstruct_result1078
                                            pretty_atom(pp, unwrapped1079)
                                        else
                                            _dollar_dollar = msg
                                            if _has_proto_field(_dollar_dollar, Symbol("pragma"))
                                                _t1796 = _get_oneof_field(_dollar_dollar, :pragma)
                                            else
                                                _t1796 = nothing
                                            end
                                            deconstruct_result1076 = _t1796
                                            if !isnothing(deconstruct_result1076)
                                                unwrapped1077 = deconstruct_result1076
                                                pretty_pragma(pp, unwrapped1077)
                                            else
                                                _dollar_dollar = msg
                                                if _has_proto_field(_dollar_dollar, Symbol("primitive"))
                                                    _t1797 = _get_oneof_field(_dollar_dollar, :primitive)
                                                else
                                                    _t1797 = nothing
                                                end
                                                deconstruct_result1074 = _t1797
                                                if !isnothing(deconstruct_result1074)
                                                    unwrapped1075 = deconstruct_result1074
                                                    pretty_primitive(pp, unwrapped1075)
                                                else
                                                    _dollar_dollar = msg
                                                    if _has_proto_field(_dollar_dollar, Symbol("rel_atom"))
                                                        _t1798 = _get_oneof_field(_dollar_dollar, :rel_atom)
                                                    else
                                                        _t1798 = nothing
                                                    end
                                                    deconstruct_result1072 = _t1798
                                                    if !isnothing(deconstruct_result1072)
                                                        unwrapped1073 = deconstruct_result1072
                                                        pretty_rel_atom(pp, unwrapped1073)
                                                    else
                                                        _dollar_dollar = msg
                                                        if _has_proto_field(_dollar_dollar, Symbol("cast"))
                                                            _t1799 = _get_oneof_field(_dollar_dollar, :cast)
                                                        else
                                                            _t1799 = nothing
                                                        end
                                                        deconstruct_result1070 = _t1799
                                                        if !isnothing(deconstruct_result1070)
                                                            unwrapped1071 = deconstruct_result1070
                                                            pretty_cast(pp, unwrapped1071)
                                                        else
                                                            throw(ParseError("No matching rule for formula"))
                                                        end
                                                    end
                                                end
                                            end
                                        end
                                    end
                                end
                            end
                        end
                    end
                end
            end
        end
    end
    return nothing
end

function pretty_true(pp::PrettyPrinter, msg::Proto.Conjunction)
    fields1097 = msg
    write(pp, "(true)")
    return nothing
end

function pretty_false(pp::PrettyPrinter, msg::Proto.Disjunction)
    fields1098 = msg
    write(pp, "(false)")
    return nothing
end

function pretty_exists(pp::PrettyPrinter, msg::Proto.Exists)
    flat1103 = try_flat(pp, msg, pretty_exists)
    if !isnothing(flat1103)
        write(pp, flat1103)
        return nothing
    else
        _dollar_dollar = msg
        _t1800 = deconstruct_bindings(pp, _dollar_dollar.body)
        fields1099 = (_t1800, _dollar_dollar.body.value,)
        unwrapped_fields1100 = fields1099
        write(pp, "(exists")
        indent_sexp!(pp)
        newline(pp)
        field1101 = unwrapped_fields1100[1]
        pretty_bindings(pp, field1101)
        newline(pp)
        field1102 = unwrapped_fields1100[2]
        pretty_formula(pp, field1102)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_reduce(pp::PrettyPrinter, msg::Proto.Reduce)
    flat1109 = try_flat(pp, msg, pretty_reduce)
    if !isnothing(flat1109)
        write(pp, flat1109)
        return nothing
    else
        _dollar_dollar = msg
        fields1104 = (_dollar_dollar.op, _dollar_dollar.body, _dollar_dollar.terms,)
        unwrapped_fields1105 = fields1104
        write(pp, "(reduce")
        indent_sexp!(pp)
        newline(pp)
        field1106 = unwrapped_fields1105[1]
        pretty_abstraction(pp, field1106)
        newline(pp)
        field1107 = unwrapped_fields1105[2]
        pretty_abstraction(pp, field1107)
        newline(pp)
        field1108 = unwrapped_fields1105[3]
        pretty_terms(pp, field1108)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_terms(pp::PrettyPrinter, msg::Vector{Proto.Term})
    flat1113 = try_flat(pp, msg, pretty_terms)
    if !isnothing(flat1113)
        write(pp, flat1113)
        return nothing
    else
        fields1110 = msg
        write(pp, "(terms")
        indent_sexp!(pp)
        if !isempty(fields1110)
            newline(pp)
            for (i1801, elem1111) in enumerate(fields1110)
                i1112 = i1801 - 1
                if (i1112 > 0)
                    newline(pp)
                end
                pretty_term(pp, elem1111)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_term(pp::PrettyPrinter, msg::Proto.Term)
    flat1118 = try_flat(pp, msg, pretty_term)
    if !isnothing(flat1118)
        write(pp, flat1118)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("var"))
            _t1802 = _get_oneof_field(_dollar_dollar, :var)
        else
            _t1802 = nothing
        end
        deconstruct_result1116 = _t1802
        if !isnothing(deconstruct_result1116)
            unwrapped1117 = deconstruct_result1116
            pretty_var(pp, unwrapped1117)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("constant"))
                _t1803 = _get_oneof_field(_dollar_dollar, :constant)
            else
                _t1803 = nothing
            end
            deconstruct_result1114 = _t1803
            if !isnothing(deconstruct_result1114)
                unwrapped1115 = deconstruct_result1114
                pretty_value(pp, unwrapped1115)
            else
                throw(ParseError("No matching rule for term"))
            end
        end
    end
    return nothing
end

function pretty_var(pp::PrettyPrinter, msg::Proto.Var)
    flat1121 = try_flat(pp, msg, pretty_var)
    if !isnothing(flat1121)
        write(pp, flat1121)
        return nothing
    else
        _dollar_dollar = msg
        fields1119 = _dollar_dollar.name
        unwrapped_fields1120 = fields1119
        write(pp, unwrapped_fields1120)
    end
    return nothing
end

function pretty_value(pp::PrettyPrinter, msg::Proto.Value)
    flat1147 = try_flat(pp, msg, pretty_value)
    if !isnothing(flat1147)
        write(pp, flat1147)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("date_value"))
            _t1804 = _get_oneof_field(_dollar_dollar, :date_value)
        else
            _t1804 = nothing
        end
        deconstruct_result1145 = _t1804
        if !isnothing(deconstruct_result1145)
            unwrapped1146 = deconstruct_result1145
            pretty_date(pp, unwrapped1146)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("datetime_value"))
                _t1805 = _get_oneof_field(_dollar_dollar, :datetime_value)
            else
                _t1805 = nothing
            end
            deconstruct_result1143 = _t1805
            if !isnothing(deconstruct_result1143)
                unwrapped1144 = deconstruct_result1143
                pretty_datetime(pp, unwrapped1144)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("string_value"))
                    _t1806 = _get_oneof_field(_dollar_dollar, :string_value)
                else
                    _t1806 = nothing
                end
                deconstruct_result1141 = _t1806
                if !isnothing(deconstruct_result1141)
                    unwrapped1142 = deconstruct_result1141
                    write(pp, format_string(pp, unwrapped1142))
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("int32_value"))
                        _t1807 = _get_oneof_field(_dollar_dollar, :int32_value)
                    else
                        _t1807 = nothing
                    end
                    deconstruct_result1139 = _t1807
                    if !isnothing(deconstruct_result1139)
                        unwrapped1140 = deconstruct_result1139
                        write(pp, format_int32(pp, unwrapped1140))
                    else
                        _dollar_dollar = msg
                        if _has_proto_field(_dollar_dollar, Symbol("int_value"))
                            _t1808 = _get_oneof_field(_dollar_dollar, :int_value)
                        else
                            _t1808 = nothing
                        end
                        deconstruct_result1137 = _t1808
                        if !isnothing(deconstruct_result1137)
                            unwrapped1138 = deconstruct_result1137
                            write(pp, format_int(pp, unwrapped1138))
                        else
                            _dollar_dollar = msg
                            if _has_proto_field(_dollar_dollar, Symbol("float32_value"))
                                _t1809 = _get_oneof_field(_dollar_dollar, :float32_value)
                            else
                                _t1809 = nothing
                            end
                            deconstruct_result1135 = _t1809
                            if !isnothing(deconstruct_result1135)
                                unwrapped1136 = deconstruct_result1135
                                write(pp, format_float32(pp, unwrapped1136))
                            else
                                _dollar_dollar = msg
                                if _has_proto_field(_dollar_dollar, Symbol("float_value"))
                                    _t1810 = _get_oneof_field(_dollar_dollar, :float_value)
                                else
                                    _t1810 = nothing
                                end
                                deconstruct_result1133 = _t1810
                                if !isnothing(deconstruct_result1133)
                                    unwrapped1134 = deconstruct_result1133
                                    write(pp, format_float(pp, unwrapped1134))
                                else
                                    _dollar_dollar = msg
                                    if _has_proto_field(_dollar_dollar, Symbol("uint32_value"))
                                        _t1811 = _get_oneof_field(_dollar_dollar, :uint32_value)
                                    else
                                        _t1811 = nothing
                                    end
                                    deconstruct_result1131 = _t1811
                                    if !isnothing(deconstruct_result1131)
                                        unwrapped1132 = deconstruct_result1131
                                        write(pp, format_uint32(pp, unwrapped1132))
                                    else
                                        _dollar_dollar = msg
                                        if _has_proto_field(_dollar_dollar, Symbol("uint128_value"))
                                            _t1812 = _get_oneof_field(_dollar_dollar, :uint128_value)
                                        else
                                            _t1812 = nothing
                                        end
                                        deconstruct_result1129 = _t1812
                                        if !isnothing(deconstruct_result1129)
                                            unwrapped1130 = deconstruct_result1129
                                            write(pp, format_uint128(pp, unwrapped1130))
                                        else
                                            _dollar_dollar = msg
                                            if _has_proto_field(_dollar_dollar, Symbol("int128_value"))
                                                _t1813 = _get_oneof_field(_dollar_dollar, :int128_value)
                                            else
                                                _t1813 = nothing
                                            end
                                            deconstruct_result1127 = _t1813
                                            if !isnothing(deconstruct_result1127)
                                                unwrapped1128 = deconstruct_result1127
                                                write(pp, format_int128(pp, unwrapped1128))
                                            else
                                                _dollar_dollar = msg
                                                if _has_proto_field(_dollar_dollar, Symbol("decimal_value"))
                                                    _t1814 = _get_oneof_field(_dollar_dollar, :decimal_value)
                                                else
                                                    _t1814 = nothing
                                                end
                                                deconstruct_result1125 = _t1814
                                                if !isnothing(deconstruct_result1125)
                                                    unwrapped1126 = deconstruct_result1125
                                                    write(pp, format_decimal(pp, unwrapped1126))
                                                else
                                                    _dollar_dollar = msg
                                                    if _has_proto_field(_dollar_dollar, Symbol("boolean_value"))
                                                        _t1815 = _get_oneof_field(_dollar_dollar, :boolean_value)
                                                    else
                                                        _t1815 = nothing
                                                    end
                                                    deconstruct_result1123 = _t1815
                                                    if !isnothing(deconstruct_result1123)
                                                        unwrapped1124 = deconstruct_result1123
                                                        pretty_boolean_value(pp, unwrapped1124)
                                                    else
                                                        fields1122 = msg
                                                        write(pp, "missing")
                                                    end
                                                end
                                            end
                                        end
                                    end
                                end
                            end
                        end
                    end
                end
            end
        end
    end
    return nothing
end

function pretty_date(pp::PrettyPrinter, msg::Proto.DateValue)
    flat1153 = try_flat(pp, msg, pretty_date)
    if !isnothing(flat1153)
        write(pp, flat1153)
        return nothing
    else
        _dollar_dollar = msg
        fields1148 = (Int64(_dollar_dollar.year), Int64(_dollar_dollar.month), Int64(_dollar_dollar.day),)
        unwrapped_fields1149 = fields1148
        write(pp, "(date")
        indent_sexp!(pp)
        newline(pp)
        field1150 = unwrapped_fields1149[1]
        write(pp, format_int(pp, field1150))
        newline(pp)
        field1151 = unwrapped_fields1149[2]
        write(pp, format_int(pp, field1151))
        newline(pp)
        field1152 = unwrapped_fields1149[3]
        write(pp, format_int(pp, field1152))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_datetime(pp::PrettyPrinter, msg::Proto.DateTimeValue)
    flat1164 = try_flat(pp, msg, pretty_datetime)
    if !isnothing(flat1164)
        write(pp, flat1164)
        return nothing
    else
        _dollar_dollar = msg
        fields1154 = (Int64(_dollar_dollar.year), Int64(_dollar_dollar.month), Int64(_dollar_dollar.day), Int64(_dollar_dollar.hour), Int64(_dollar_dollar.minute), Int64(_dollar_dollar.second), Int64(_dollar_dollar.microsecond),)
        unwrapped_fields1155 = fields1154
        write(pp, "(datetime")
        indent_sexp!(pp)
        newline(pp)
        field1156 = unwrapped_fields1155[1]
        write(pp, format_int(pp, field1156))
        newline(pp)
        field1157 = unwrapped_fields1155[2]
        write(pp, format_int(pp, field1157))
        newline(pp)
        field1158 = unwrapped_fields1155[3]
        write(pp, format_int(pp, field1158))
        newline(pp)
        field1159 = unwrapped_fields1155[4]
        write(pp, format_int(pp, field1159))
        newline(pp)
        field1160 = unwrapped_fields1155[5]
        write(pp, format_int(pp, field1160))
        newline(pp)
        field1161 = unwrapped_fields1155[6]
        write(pp, format_int(pp, field1161))
        field1162 = unwrapped_fields1155[7]
        if !isnothing(field1162)
            newline(pp)
            opt_val1163 = field1162
            write(pp, format_int(pp, opt_val1163))
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_conjunction(pp::PrettyPrinter, msg::Proto.Conjunction)
    flat1169 = try_flat(pp, msg, pretty_conjunction)
    if !isnothing(flat1169)
        write(pp, flat1169)
        return nothing
    else
        _dollar_dollar = msg
        fields1165 = _dollar_dollar.args
        unwrapped_fields1166 = fields1165
        write(pp, "(and")
        indent_sexp!(pp)
        if !isempty(unwrapped_fields1166)
            newline(pp)
            for (i1816, elem1167) in enumerate(unwrapped_fields1166)
                i1168 = i1816 - 1
                if (i1168 > 0)
                    newline(pp)
                end
                pretty_formula(pp, elem1167)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_disjunction(pp::PrettyPrinter, msg::Proto.Disjunction)
    flat1174 = try_flat(pp, msg, pretty_disjunction)
    if !isnothing(flat1174)
        write(pp, flat1174)
        return nothing
    else
        _dollar_dollar = msg
        fields1170 = _dollar_dollar.args
        unwrapped_fields1171 = fields1170
        write(pp, "(or")
        indent_sexp!(pp)
        if !isempty(unwrapped_fields1171)
            newline(pp)
            for (i1817, elem1172) in enumerate(unwrapped_fields1171)
                i1173 = i1817 - 1
                if (i1173 > 0)
                    newline(pp)
                end
                pretty_formula(pp, elem1172)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_not(pp::PrettyPrinter, msg::Proto.Not)
    flat1177 = try_flat(pp, msg, pretty_not)
    if !isnothing(flat1177)
        write(pp, flat1177)
        return nothing
    else
        _dollar_dollar = msg
        fields1175 = _dollar_dollar.arg
        unwrapped_fields1176 = fields1175
        write(pp, "(not")
        indent_sexp!(pp)
        newline(pp)
        pretty_formula(pp, unwrapped_fields1176)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_ffi(pp::PrettyPrinter, msg::Proto.FFI)
    flat1183 = try_flat(pp, msg, pretty_ffi)
    if !isnothing(flat1183)
        write(pp, flat1183)
        return nothing
    else
        _dollar_dollar = msg
        fields1178 = (_dollar_dollar.name, _dollar_dollar.args, _dollar_dollar.terms,)
        unwrapped_fields1179 = fields1178
        write(pp, "(ffi")
        indent_sexp!(pp)
        newline(pp)
        field1180 = unwrapped_fields1179[1]
        pretty_name(pp, field1180)
        newline(pp)
        field1181 = unwrapped_fields1179[2]
        pretty_ffi_args(pp, field1181)
        newline(pp)
        field1182 = unwrapped_fields1179[3]
        pretty_terms(pp, field1182)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_name(pp::PrettyPrinter, msg::String)
    flat1185 = try_flat(pp, msg, pretty_name)
    if !isnothing(flat1185)
        write(pp, flat1185)
        return nothing
    else
        fields1184 = msg
        write(pp, ":")
        write(pp, fields1184)
    end
    return nothing
end

function pretty_ffi_args(pp::PrettyPrinter, msg::Vector{Proto.Abstraction})
    flat1189 = try_flat(pp, msg, pretty_ffi_args)
    if !isnothing(flat1189)
        write(pp, flat1189)
        return nothing
    else
        fields1186 = msg
        write(pp, "(args")
        indent_sexp!(pp)
        if !isempty(fields1186)
            newline(pp)
            for (i1818, elem1187) in enumerate(fields1186)
                i1188 = i1818 - 1
                if (i1188 > 0)
                    newline(pp)
                end
                pretty_abstraction(pp, elem1187)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_atom(pp::PrettyPrinter, msg::Proto.Atom)
    flat1196 = try_flat(pp, msg, pretty_atom)
    if !isnothing(flat1196)
        write(pp, flat1196)
        return nothing
    else
        _dollar_dollar = msg
        fields1190 = (_dollar_dollar.name, _dollar_dollar.terms,)
        unwrapped_fields1191 = fields1190
        write(pp, "(atom")
        indent_sexp!(pp)
        newline(pp)
        field1192 = unwrapped_fields1191[1]
        pretty_relation_id(pp, field1192)
        field1193 = unwrapped_fields1191[2]
        if !isempty(field1193)
            newline(pp)
            for (i1819, elem1194) in enumerate(field1193)
                i1195 = i1819 - 1
                if (i1195 > 0)
                    newline(pp)
                end
                pretty_term(pp, elem1194)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_pragma(pp::PrettyPrinter, msg::Proto.Pragma)
    flat1203 = try_flat(pp, msg, pretty_pragma)
    if !isnothing(flat1203)
        write(pp, flat1203)
        return nothing
    else
        _dollar_dollar = msg
        fields1197 = (_dollar_dollar.name, _dollar_dollar.terms,)
        unwrapped_fields1198 = fields1197
        write(pp, "(pragma")
        indent_sexp!(pp)
        newline(pp)
        field1199 = unwrapped_fields1198[1]
        pretty_name(pp, field1199)
        field1200 = unwrapped_fields1198[2]
        if !isempty(field1200)
            newline(pp)
            for (i1820, elem1201) in enumerate(field1200)
                i1202 = i1820 - 1
                if (i1202 > 0)
                    newline(pp)
                end
                pretty_term(pp, elem1201)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_primitive(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1219 = try_flat(pp, msg, pretty_primitive)
    if !isnothing(flat1219)
        write(pp, flat1219)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_eq"
            _t1821 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
        else
            _t1821 = nothing
        end
        guard_result1218 = _t1821
        if !isnothing(guard_result1218)
            pretty_eq(pp, msg)
        else
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_lt_monotype"
                _t1822 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
            else
                _t1822 = nothing
            end
            guard_result1217 = _t1822
            if !isnothing(guard_result1217)
                pretty_lt(pp, msg)
            else
                _dollar_dollar = msg
                if _dollar_dollar.name == "rel_primitive_lt_eq_monotype"
                    _t1823 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
                else
                    _t1823 = nothing
                end
                guard_result1216 = _t1823
                if !isnothing(guard_result1216)
                    pretty_lt_eq(pp, msg)
                else
                    _dollar_dollar = msg
                    if _dollar_dollar.name == "rel_primitive_gt_monotype"
                        _t1824 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
                    else
                        _t1824 = nothing
                    end
                    guard_result1215 = _t1824
                    if !isnothing(guard_result1215)
                        pretty_gt(pp, msg)
                    else
                        _dollar_dollar = msg
                        if _dollar_dollar.name == "rel_primitive_gt_eq_monotype"
                            _t1825 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
                        else
                            _t1825 = nothing
                        end
                        guard_result1214 = _t1825
                        if !isnothing(guard_result1214)
                            pretty_gt_eq(pp, msg)
                        else
                            _dollar_dollar = msg
                            if _dollar_dollar.name == "rel_primitive_add_monotype"
                                _t1826 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
                            else
                                _t1826 = nothing
                            end
                            guard_result1213 = _t1826
                            if !isnothing(guard_result1213)
                                pretty_add(pp, msg)
                            else
                                _dollar_dollar = msg
                                if _dollar_dollar.name == "rel_primitive_subtract_monotype"
                                    _t1827 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
                                else
                                    _t1827 = nothing
                                end
                                guard_result1212 = _t1827
                                if !isnothing(guard_result1212)
                                    pretty_minus(pp, msg)
                                else
                                    _dollar_dollar = msg
                                    if _dollar_dollar.name == "rel_primitive_multiply_monotype"
                                        _t1828 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
                                    else
                                        _t1828 = nothing
                                    end
                                    guard_result1211 = _t1828
                                    if !isnothing(guard_result1211)
                                        pretty_multiply(pp, msg)
                                    else
                                        _dollar_dollar = msg
                                        if _dollar_dollar.name == "rel_primitive_divide_monotype"
                                            _t1829 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
                                        else
                                            _t1829 = nothing
                                        end
                                        guard_result1210 = _t1829
                                        if !isnothing(guard_result1210)
                                            pretty_divide(pp, msg)
                                        else
                                            _dollar_dollar = msg
                                            fields1204 = (_dollar_dollar.name, _dollar_dollar.terms,)
                                            unwrapped_fields1205 = fields1204
                                            write(pp, "(primitive")
                                            indent_sexp!(pp)
                                            newline(pp)
                                            field1206 = unwrapped_fields1205[1]
                                            pretty_name(pp, field1206)
                                            field1207 = unwrapped_fields1205[2]
                                            if !isempty(field1207)
                                                newline(pp)
                                                for (i1830, elem1208) in enumerate(field1207)
                                                    i1209 = i1830 - 1
                                                    if (i1209 > 0)
                                                        newline(pp)
                                                    end
                                                    pretty_rel_term(pp, elem1208)
                                                end
                                            end
                                            dedent!(pp)
                                            write(pp, ")")
                                        end
                                    end
                                end
                            end
                        end
                    end
                end
            end
        end
    end
    return nothing
end

function pretty_eq(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1224 = try_flat(pp, msg, pretty_eq)
    if !isnothing(flat1224)
        write(pp, flat1224)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_eq"
            _t1831 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
        else
            _t1831 = nothing
        end
        fields1220 = _t1831
        unwrapped_fields1221 = fields1220
        write(pp, "(=")
        indent_sexp!(pp)
        newline(pp)
        field1222 = unwrapped_fields1221[1]
        pretty_term(pp, field1222)
        newline(pp)
        field1223 = unwrapped_fields1221[2]
        pretty_term(pp, field1223)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_lt(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1229 = try_flat(pp, msg, pretty_lt)
    if !isnothing(flat1229)
        write(pp, flat1229)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_lt_monotype"
            _t1832 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
        else
            _t1832 = nothing
        end
        fields1225 = _t1832
        unwrapped_fields1226 = fields1225
        write(pp, "(<")
        indent_sexp!(pp)
        newline(pp)
        field1227 = unwrapped_fields1226[1]
        pretty_term(pp, field1227)
        newline(pp)
        field1228 = unwrapped_fields1226[2]
        pretty_term(pp, field1228)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_lt_eq(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1234 = try_flat(pp, msg, pretty_lt_eq)
    if !isnothing(flat1234)
        write(pp, flat1234)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_lt_eq_monotype"
            _t1833 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
        else
            _t1833 = nothing
        end
        fields1230 = _t1833
        unwrapped_fields1231 = fields1230
        write(pp, "(<=")
        indent_sexp!(pp)
        newline(pp)
        field1232 = unwrapped_fields1231[1]
        pretty_term(pp, field1232)
        newline(pp)
        field1233 = unwrapped_fields1231[2]
        pretty_term(pp, field1233)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_gt(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1239 = try_flat(pp, msg, pretty_gt)
    if !isnothing(flat1239)
        write(pp, flat1239)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_gt_monotype"
            _t1834 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
        else
            _t1834 = nothing
        end
        fields1235 = _t1834
        unwrapped_fields1236 = fields1235
        write(pp, "(>")
        indent_sexp!(pp)
        newline(pp)
        field1237 = unwrapped_fields1236[1]
        pretty_term(pp, field1237)
        newline(pp)
        field1238 = unwrapped_fields1236[2]
        pretty_term(pp, field1238)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_gt_eq(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1244 = try_flat(pp, msg, pretty_gt_eq)
    if !isnothing(flat1244)
        write(pp, flat1244)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_gt_eq_monotype"
            _t1835 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
        else
            _t1835 = nothing
        end
        fields1240 = _t1835
        unwrapped_fields1241 = fields1240
        write(pp, "(>=")
        indent_sexp!(pp)
        newline(pp)
        field1242 = unwrapped_fields1241[1]
        pretty_term(pp, field1242)
        newline(pp)
        field1243 = unwrapped_fields1241[2]
        pretty_term(pp, field1243)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_add(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1250 = try_flat(pp, msg, pretty_add)
    if !isnothing(flat1250)
        write(pp, flat1250)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_add_monotype"
            _t1836 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
        else
            _t1836 = nothing
        end
        fields1245 = _t1836
        unwrapped_fields1246 = fields1245
        write(pp, "(+")
        indent_sexp!(pp)
        newline(pp)
        field1247 = unwrapped_fields1246[1]
        pretty_term(pp, field1247)
        newline(pp)
        field1248 = unwrapped_fields1246[2]
        pretty_term(pp, field1248)
        newline(pp)
        field1249 = unwrapped_fields1246[3]
        pretty_term(pp, field1249)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_minus(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1256 = try_flat(pp, msg, pretty_minus)
    if !isnothing(flat1256)
        write(pp, flat1256)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_subtract_monotype"
            _t1837 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
        else
            _t1837 = nothing
        end
        fields1251 = _t1837
        unwrapped_fields1252 = fields1251
        write(pp, "(-")
        indent_sexp!(pp)
        newline(pp)
        field1253 = unwrapped_fields1252[1]
        pretty_term(pp, field1253)
        newline(pp)
        field1254 = unwrapped_fields1252[2]
        pretty_term(pp, field1254)
        newline(pp)
        field1255 = unwrapped_fields1252[3]
        pretty_term(pp, field1255)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_multiply(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1262 = try_flat(pp, msg, pretty_multiply)
    if !isnothing(flat1262)
        write(pp, flat1262)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_multiply_monotype"
            _t1838 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
        else
            _t1838 = nothing
        end
        fields1257 = _t1838
        unwrapped_fields1258 = fields1257
        write(pp, "(*")
        indent_sexp!(pp)
        newline(pp)
        field1259 = unwrapped_fields1258[1]
        pretty_term(pp, field1259)
        newline(pp)
        field1260 = unwrapped_fields1258[2]
        pretty_term(pp, field1260)
        newline(pp)
        field1261 = unwrapped_fields1258[3]
        pretty_term(pp, field1261)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_divide(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1268 = try_flat(pp, msg, pretty_divide)
    if !isnothing(flat1268)
        write(pp, flat1268)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_divide_monotype"
            _t1839 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
        else
            _t1839 = nothing
        end
        fields1263 = _t1839
        unwrapped_fields1264 = fields1263
        write(pp, "(/")
        indent_sexp!(pp)
        newline(pp)
        field1265 = unwrapped_fields1264[1]
        pretty_term(pp, field1265)
        newline(pp)
        field1266 = unwrapped_fields1264[2]
        pretty_term(pp, field1266)
        newline(pp)
        field1267 = unwrapped_fields1264[3]
        pretty_term(pp, field1267)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_rel_term(pp::PrettyPrinter, msg::Proto.RelTerm)
    flat1273 = try_flat(pp, msg, pretty_rel_term)
    if !isnothing(flat1273)
        write(pp, flat1273)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("specialized_value"))
            _t1840 = _get_oneof_field(_dollar_dollar, :specialized_value)
        else
            _t1840 = nothing
        end
        deconstruct_result1271 = _t1840
        if !isnothing(deconstruct_result1271)
            unwrapped1272 = deconstruct_result1271
            pretty_specialized_value(pp, unwrapped1272)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("term"))
                _t1841 = _get_oneof_field(_dollar_dollar, :term)
            else
                _t1841 = nothing
            end
            deconstruct_result1269 = _t1841
            if !isnothing(deconstruct_result1269)
                unwrapped1270 = deconstruct_result1269
                pretty_term(pp, unwrapped1270)
            else
                throw(ParseError("No matching rule for rel_term"))
            end
        end
    end
    return nothing
end

function pretty_specialized_value(pp::PrettyPrinter, msg::Proto.Value)
    flat1275 = try_flat(pp, msg, pretty_specialized_value)
    if !isnothing(flat1275)
        write(pp, flat1275)
        return nothing
    else
        fields1274 = msg
        write(pp, "#")
        pretty_raw_value(pp, fields1274)
    end
    return nothing
end

function pretty_rel_atom(pp::PrettyPrinter, msg::Proto.RelAtom)
    flat1282 = try_flat(pp, msg, pretty_rel_atom)
    if !isnothing(flat1282)
        write(pp, flat1282)
        return nothing
    else
        _dollar_dollar = msg
        fields1276 = (_dollar_dollar.name, _dollar_dollar.terms,)
        unwrapped_fields1277 = fields1276
        write(pp, "(relatom")
        indent_sexp!(pp)
        newline(pp)
        field1278 = unwrapped_fields1277[1]
        pretty_name(pp, field1278)
        field1279 = unwrapped_fields1277[2]
        if !isempty(field1279)
            newline(pp)
            for (i1842, elem1280) in enumerate(field1279)
                i1281 = i1842 - 1
                if (i1281 > 0)
                    newline(pp)
                end
                pretty_rel_term(pp, elem1280)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_cast(pp::PrettyPrinter, msg::Proto.Cast)
    flat1287 = try_flat(pp, msg, pretty_cast)
    if !isnothing(flat1287)
        write(pp, flat1287)
        return nothing
    else
        _dollar_dollar = msg
        fields1283 = (_dollar_dollar.input, _dollar_dollar.result,)
        unwrapped_fields1284 = fields1283
        write(pp, "(cast")
        indent_sexp!(pp)
        newline(pp)
        field1285 = unwrapped_fields1284[1]
        pretty_term(pp, field1285)
        newline(pp)
        field1286 = unwrapped_fields1284[2]
        pretty_term(pp, field1286)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_attrs(pp::PrettyPrinter, msg::Vector{Proto.Attribute})
    flat1291 = try_flat(pp, msg, pretty_attrs)
    if !isnothing(flat1291)
        write(pp, flat1291)
        return nothing
    else
        fields1288 = msg
        write(pp, "(attrs")
        indent_sexp!(pp)
        if !isempty(fields1288)
            newline(pp)
            for (i1843, elem1289) in enumerate(fields1288)
                i1290 = i1843 - 1
                if (i1290 > 0)
                    newline(pp)
                end
                pretty_attribute(pp, elem1289)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_attribute(pp::PrettyPrinter, msg::Proto.Attribute)
    flat1298 = try_flat(pp, msg, pretty_attribute)
    if !isnothing(flat1298)
        write(pp, flat1298)
        return nothing
    else
        _dollar_dollar = msg
        fields1292 = (_dollar_dollar.name, _dollar_dollar.args,)
        unwrapped_fields1293 = fields1292
        write(pp, "(attribute")
        indent_sexp!(pp)
        newline(pp)
        field1294 = unwrapped_fields1293[1]
        pretty_name(pp, field1294)
        field1295 = unwrapped_fields1293[2]
        if !isempty(field1295)
            newline(pp)
            for (i1844, elem1296) in enumerate(field1295)
                i1297 = i1844 - 1
                if (i1297 > 0)
                    newline(pp)
                end
                pretty_raw_value(pp, elem1296)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_algorithm(pp::PrettyPrinter, msg::Proto.Algorithm)
    flat1307 = try_flat(pp, msg, pretty_algorithm)
    if !isnothing(flat1307)
        write(pp, flat1307)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1845 = _dollar_dollar.attrs
        else
            _t1845 = nothing
        end
        fields1299 = (_dollar_dollar.var"#global", _dollar_dollar.body, _t1845,)
        unwrapped_fields1300 = fields1299
        write(pp, "(algorithm")
        indent_sexp!(pp)
        field1301 = unwrapped_fields1300[1]
        if !isempty(field1301)
            newline(pp)
            for (i1846, elem1302) in enumerate(field1301)
                i1303 = i1846 - 1
                if (i1303 > 0)
                    newline(pp)
                end
                pretty_relation_id(pp, elem1302)
            end
        end
        newline(pp)
        field1304 = unwrapped_fields1300[2]
        pretty_script(pp, field1304)
        field1305 = unwrapped_fields1300[3]
        if !isnothing(field1305)
            newline(pp)
            opt_val1306 = field1305
            pretty_attrs(pp, opt_val1306)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_script(pp::PrettyPrinter, msg::Proto.Script)
    flat1312 = try_flat(pp, msg, pretty_script)
    if !isnothing(flat1312)
        write(pp, flat1312)
        return nothing
    else
        _dollar_dollar = msg
        fields1308 = _dollar_dollar.constructs
        unwrapped_fields1309 = fields1308
        write(pp, "(script")
        indent_sexp!(pp)
        if !isempty(unwrapped_fields1309)
            newline(pp)
            for (i1847, elem1310) in enumerate(unwrapped_fields1309)
                i1311 = i1847 - 1
                if (i1311 > 0)
                    newline(pp)
                end
                pretty_construct(pp, elem1310)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_construct(pp::PrettyPrinter, msg::Proto.Construct)
    flat1317 = try_flat(pp, msg, pretty_construct)
    if !isnothing(flat1317)
        write(pp, flat1317)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("loop"))
            _t1848 = _get_oneof_field(_dollar_dollar, :loop)
        else
            _t1848 = nothing
        end
        deconstruct_result1315 = _t1848
        if !isnothing(deconstruct_result1315)
            unwrapped1316 = deconstruct_result1315
            pretty_loop(pp, unwrapped1316)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("instruction"))
                _t1849 = _get_oneof_field(_dollar_dollar, :instruction)
            else
                _t1849 = nothing
            end
            deconstruct_result1313 = _t1849
            if !isnothing(deconstruct_result1313)
                unwrapped1314 = deconstruct_result1313
                pretty_instruction(pp, unwrapped1314)
            else
                throw(ParseError("No matching rule for construct"))
            end
        end
    end
    return nothing
end

function pretty_loop(pp::PrettyPrinter, msg::Proto.Loop)
    flat1324 = try_flat(pp, msg, pretty_loop)
    if !isnothing(flat1324)
        write(pp, flat1324)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1850 = _dollar_dollar.attrs
        else
            _t1850 = nothing
        end
        fields1318 = (_dollar_dollar.init, _dollar_dollar.body, _t1850,)
        unwrapped_fields1319 = fields1318
        write(pp, "(loop")
        indent_sexp!(pp)
        newline(pp)
        field1320 = unwrapped_fields1319[1]
        pretty_init(pp, field1320)
        newline(pp)
        field1321 = unwrapped_fields1319[2]
        pretty_script(pp, field1321)
        field1322 = unwrapped_fields1319[3]
        if !isnothing(field1322)
            newline(pp)
            opt_val1323 = field1322
            pretty_attrs(pp, opt_val1323)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_init(pp::PrettyPrinter, msg::Vector{Proto.Instruction})
    flat1328 = try_flat(pp, msg, pretty_init)
    if !isnothing(flat1328)
        write(pp, flat1328)
        return nothing
    else
        fields1325 = msg
        write(pp, "(init")
        indent_sexp!(pp)
        if !isempty(fields1325)
            newline(pp)
            for (i1851, elem1326) in enumerate(fields1325)
                i1327 = i1851 - 1
                if (i1327 > 0)
                    newline(pp)
                end
                pretty_instruction(pp, elem1326)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_instruction(pp::PrettyPrinter, msg::Proto.Instruction)
    flat1339 = try_flat(pp, msg, pretty_instruction)
    if !isnothing(flat1339)
        write(pp, flat1339)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("assign"))
            _t1852 = _get_oneof_field(_dollar_dollar, :assign)
        else
            _t1852 = nothing
        end
        deconstruct_result1337 = _t1852
        if !isnothing(deconstruct_result1337)
            unwrapped1338 = deconstruct_result1337
            pretty_assign(pp, unwrapped1338)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("upsert"))
                _t1853 = _get_oneof_field(_dollar_dollar, :upsert)
            else
                _t1853 = nothing
            end
            deconstruct_result1335 = _t1853
            if !isnothing(deconstruct_result1335)
                unwrapped1336 = deconstruct_result1335
                pretty_upsert(pp, unwrapped1336)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("#break"))
                    _t1854 = _get_oneof_field(_dollar_dollar, :var"#break")
                else
                    _t1854 = nothing
                end
                deconstruct_result1333 = _t1854
                if !isnothing(deconstruct_result1333)
                    unwrapped1334 = deconstruct_result1333
                    pretty_break(pp, unwrapped1334)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("monoid_def"))
                        _t1855 = _get_oneof_field(_dollar_dollar, :monoid_def)
                    else
                        _t1855 = nothing
                    end
                    deconstruct_result1331 = _t1855
                    if !isnothing(deconstruct_result1331)
                        unwrapped1332 = deconstruct_result1331
                        pretty_monoid_def(pp, unwrapped1332)
                    else
                        _dollar_dollar = msg
                        if _has_proto_field(_dollar_dollar, Symbol("monus_def"))
                            _t1856 = _get_oneof_field(_dollar_dollar, :monus_def)
                        else
                            _t1856 = nothing
                        end
                        deconstruct_result1329 = _t1856
                        if !isnothing(deconstruct_result1329)
                            unwrapped1330 = deconstruct_result1329
                            pretty_monus_def(pp, unwrapped1330)
                        else
                            throw(ParseError("No matching rule for instruction"))
                        end
                    end
                end
            end
        end
    end
    return nothing
end

function pretty_assign(pp::PrettyPrinter, msg::Proto.Assign)
    flat1346 = try_flat(pp, msg, pretty_assign)
    if !isnothing(flat1346)
        write(pp, flat1346)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1857 = _dollar_dollar.attrs
        else
            _t1857 = nothing
        end
        fields1340 = (_dollar_dollar.name, _dollar_dollar.body, _t1857,)
        unwrapped_fields1341 = fields1340
        write(pp, "(assign")
        indent_sexp!(pp)
        newline(pp)
        field1342 = unwrapped_fields1341[1]
        pretty_relation_id(pp, field1342)
        newline(pp)
        field1343 = unwrapped_fields1341[2]
        pretty_abstraction(pp, field1343)
        field1344 = unwrapped_fields1341[3]
        if !isnothing(field1344)
            newline(pp)
            opt_val1345 = field1344
            pretty_attrs(pp, opt_val1345)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_upsert(pp::PrettyPrinter, msg::Proto.Upsert)
    flat1353 = try_flat(pp, msg, pretty_upsert)
    if !isnothing(flat1353)
        write(pp, flat1353)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1858 = _dollar_dollar.attrs
        else
            _t1858 = nothing
        end
        fields1347 = (_dollar_dollar.name, (_dollar_dollar.body, _dollar_dollar.value_arity,), _t1858,)
        unwrapped_fields1348 = fields1347
        write(pp, "(upsert")
        indent_sexp!(pp)
        newline(pp)
        field1349 = unwrapped_fields1348[1]
        pretty_relation_id(pp, field1349)
        newline(pp)
        field1350 = unwrapped_fields1348[2]
        pretty_abstraction_with_arity(pp, field1350)
        field1351 = unwrapped_fields1348[3]
        if !isnothing(field1351)
            newline(pp)
            opt_val1352 = field1351
            pretty_attrs(pp, opt_val1352)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_abstraction_with_arity(pp::PrettyPrinter, msg::Tuple{Proto.Abstraction, Int64})
    flat1358 = try_flat(pp, msg, pretty_abstraction_with_arity)
    if !isnothing(flat1358)
        write(pp, flat1358)
        return nothing
    else
        _dollar_dollar = msg
        _t1859 = deconstruct_bindings_with_arity(pp, _dollar_dollar[1], _dollar_dollar[2])
        fields1354 = (_t1859, _dollar_dollar[1].value,)
        unwrapped_fields1355 = fields1354
        write(pp, "(")
        indent!(pp)
        field1356 = unwrapped_fields1355[1]
        pretty_bindings(pp, field1356)
        newline(pp)
        field1357 = unwrapped_fields1355[2]
        pretty_formula(pp, field1357)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_break(pp::PrettyPrinter, msg::Proto.Break)
    flat1365 = try_flat(pp, msg, pretty_break)
    if !isnothing(flat1365)
        write(pp, flat1365)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1860 = _dollar_dollar.attrs
        else
            _t1860 = nothing
        end
        fields1359 = (_dollar_dollar.name, _dollar_dollar.body, _t1860,)
        unwrapped_fields1360 = fields1359
        write(pp, "(break")
        indent_sexp!(pp)
        newline(pp)
        field1361 = unwrapped_fields1360[1]
        pretty_relation_id(pp, field1361)
        newline(pp)
        field1362 = unwrapped_fields1360[2]
        pretty_abstraction(pp, field1362)
        field1363 = unwrapped_fields1360[3]
        if !isnothing(field1363)
            newline(pp)
            opt_val1364 = field1363
            pretty_attrs(pp, opt_val1364)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_monoid_def(pp::PrettyPrinter, msg::Proto.MonoidDef)
    flat1373 = try_flat(pp, msg, pretty_monoid_def)
    if !isnothing(flat1373)
        write(pp, flat1373)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1861 = _dollar_dollar.attrs
        else
            _t1861 = nothing
        end
        fields1366 = (_dollar_dollar.monoid, _dollar_dollar.name, (_dollar_dollar.body, _dollar_dollar.value_arity,), _t1861,)
        unwrapped_fields1367 = fields1366
        write(pp, "(monoid")
        indent_sexp!(pp)
        newline(pp)
        field1368 = unwrapped_fields1367[1]
        pretty_monoid(pp, field1368)
        newline(pp)
        field1369 = unwrapped_fields1367[2]
        pretty_relation_id(pp, field1369)
        newline(pp)
        field1370 = unwrapped_fields1367[3]
        pretty_abstraction_with_arity(pp, field1370)
        field1371 = unwrapped_fields1367[4]
        if !isnothing(field1371)
            newline(pp)
            opt_val1372 = field1371
            pretty_attrs(pp, opt_val1372)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_monoid(pp::PrettyPrinter, msg::Proto.Monoid)
    flat1382 = try_flat(pp, msg, pretty_monoid)
    if !isnothing(flat1382)
        write(pp, flat1382)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("or_monoid"))
            _t1862 = _get_oneof_field(_dollar_dollar, :or_monoid)
        else
            _t1862 = nothing
        end
        deconstruct_result1380 = _t1862
        if !isnothing(deconstruct_result1380)
            unwrapped1381 = deconstruct_result1380
            pretty_or_monoid(pp, unwrapped1381)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("min_monoid"))
                _t1863 = _get_oneof_field(_dollar_dollar, :min_monoid)
            else
                _t1863 = nothing
            end
            deconstruct_result1378 = _t1863
            if !isnothing(deconstruct_result1378)
                unwrapped1379 = deconstruct_result1378
                pretty_min_monoid(pp, unwrapped1379)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("max_monoid"))
                    _t1864 = _get_oneof_field(_dollar_dollar, :max_monoid)
                else
                    _t1864 = nothing
                end
                deconstruct_result1376 = _t1864
                if !isnothing(deconstruct_result1376)
                    unwrapped1377 = deconstruct_result1376
                    pretty_max_monoid(pp, unwrapped1377)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("sum_monoid"))
                        _t1865 = _get_oneof_field(_dollar_dollar, :sum_monoid)
                    else
                        _t1865 = nothing
                    end
                    deconstruct_result1374 = _t1865
                    if !isnothing(deconstruct_result1374)
                        unwrapped1375 = deconstruct_result1374
                        pretty_sum_monoid(pp, unwrapped1375)
                    else
                        throw(ParseError("No matching rule for monoid"))
                    end
                end
            end
        end
    end
    return nothing
end

function pretty_or_monoid(pp::PrettyPrinter, msg::Proto.OrMonoid)
    fields1383 = msg
    write(pp, "(or)")
    return nothing
end

function pretty_min_monoid(pp::PrettyPrinter, msg::Proto.MinMonoid)
    flat1386 = try_flat(pp, msg, pretty_min_monoid)
    if !isnothing(flat1386)
        write(pp, flat1386)
        return nothing
    else
        _dollar_dollar = msg
        fields1384 = _dollar_dollar.var"#type"
        unwrapped_fields1385 = fields1384
        write(pp, "(min")
        indent_sexp!(pp)
        newline(pp)
        pretty_type(pp, unwrapped_fields1385)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_max_monoid(pp::PrettyPrinter, msg::Proto.MaxMonoid)
    flat1389 = try_flat(pp, msg, pretty_max_monoid)
    if !isnothing(flat1389)
        write(pp, flat1389)
        return nothing
    else
        _dollar_dollar = msg
        fields1387 = _dollar_dollar.var"#type"
        unwrapped_fields1388 = fields1387
        write(pp, "(max")
        indent_sexp!(pp)
        newline(pp)
        pretty_type(pp, unwrapped_fields1388)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_sum_monoid(pp::PrettyPrinter, msg::Proto.SumMonoid)
    flat1392 = try_flat(pp, msg, pretty_sum_monoid)
    if !isnothing(flat1392)
        write(pp, flat1392)
        return nothing
    else
        _dollar_dollar = msg
        fields1390 = _dollar_dollar.var"#type"
        unwrapped_fields1391 = fields1390
        write(pp, "(sum")
        indent_sexp!(pp)
        newline(pp)
        pretty_type(pp, unwrapped_fields1391)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_monus_def(pp::PrettyPrinter, msg::Proto.MonusDef)
    flat1400 = try_flat(pp, msg, pretty_monus_def)
    if !isnothing(flat1400)
        write(pp, flat1400)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1866 = _dollar_dollar.attrs
        else
            _t1866 = nothing
        end
        fields1393 = (_dollar_dollar.monoid, _dollar_dollar.name, (_dollar_dollar.body, _dollar_dollar.value_arity,), _t1866,)
        unwrapped_fields1394 = fields1393
        write(pp, "(monus")
        indent_sexp!(pp)
        newline(pp)
        field1395 = unwrapped_fields1394[1]
        pretty_monoid(pp, field1395)
        newline(pp)
        field1396 = unwrapped_fields1394[2]
        pretty_relation_id(pp, field1396)
        newline(pp)
        field1397 = unwrapped_fields1394[3]
        pretty_abstraction_with_arity(pp, field1397)
        field1398 = unwrapped_fields1394[4]
        if !isnothing(field1398)
            newline(pp)
            opt_val1399 = field1398
            pretty_attrs(pp, opt_val1399)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_constraint(pp::PrettyPrinter, msg::Proto.Constraint)
    flat1407 = try_flat(pp, msg, pretty_constraint)
    if !isnothing(flat1407)
        write(pp, flat1407)
        return nothing
    else
        _dollar_dollar = msg
        fields1401 = (_dollar_dollar.name, _get_oneof_field(_dollar_dollar, :functional_dependency).guard, _get_oneof_field(_dollar_dollar, :functional_dependency).keys, _get_oneof_field(_dollar_dollar, :functional_dependency).values,)
        unwrapped_fields1402 = fields1401
        write(pp, "(functional_dependency")
        indent_sexp!(pp)
        newline(pp)
        field1403 = unwrapped_fields1402[1]
        pretty_relation_id(pp, field1403)
        newline(pp)
        field1404 = unwrapped_fields1402[2]
        pretty_abstraction(pp, field1404)
        newline(pp)
        field1405 = unwrapped_fields1402[3]
        pretty_functional_dependency_keys(pp, field1405)
        newline(pp)
        field1406 = unwrapped_fields1402[4]
        pretty_functional_dependency_values(pp, field1406)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_functional_dependency_keys(pp::PrettyPrinter, msg::Vector{Proto.Var})
    flat1411 = try_flat(pp, msg, pretty_functional_dependency_keys)
    if !isnothing(flat1411)
        write(pp, flat1411)
        return nothing
    else
        fields1408 = msg
        write(pp, "(keys")
        indent_sexp!(pp)
        if !isempty(fields1408)
            newline(pp)
            for (i1867, elem1409) in enumerate(fields1408)
                i1410 = i1867 - 1
                if (i1410 > 0)
                    newline(pp)
                end
                pretty_var(pp, elem1409)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_functional_dependency_values(pp::PrettyPrinter, msg::Vector{Proto.Var})
    flat1415 = try_flat(pp, msg, pretty_functional_dependency_values)
    if !isnothing(flat1415)
        write(pp, flat1415)
        return nothing
    else
        fields1412 = msg
        write(pp, "(values")
        indent_sexp!(pp)
        if !isempty(fields1412)
            newline(pp)
            for (i1868, elem1413) in enumerate(fields1412)
                i1414 = i1868 - 1
                if (i1414 > 0)
                    newline(pp)
                end
                pretty_var(pp, elem1413)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_data(pp::PrettyPrinter, msg::Proto.Data)
    flat1424 = try_flat(pp, msg, pretty_data)
    if !isnothing(flat1424)
        write(pp, flat1424)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("edb"))
            _t1869 = _get_oneof_field(_dollar_dollar, :edb)
        else
            _t1869 = nothing
        end
        deconstruct_result1422 = _t1869
        if !isnothing(deconstruct_result1422)
            unwrapped1423 = deconstruct_result1422
            pretty_edb(pp, unwrapped1423)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("betree_relation"))
                _t1870 = _get_oneof_field(_dollar_dollar, :betree_relation)
            else
                _t1870 = nothing
            end
            deconstruct_result1420 = _t1870
            if !isnothing(deconstruct_result1420)
                unwrapped1421 = deconstruct_result1420
                pretty_betree_relation(pp, unwrapped1421)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("csv_data"))
                    _t1871 = _get_oneof_field(_dollar_dollar, :csv_data)
                else
                    _t1871 = nothing
                end
                deconstruct_result1418 = _t1871
                if !isnothing(deconstruct_result1418)
                    unwrapped1419 = deconstruct_result1418
                    pretty_csv_data(pp, unwrapped1419)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("iceberg_data"))
                        _t1872 = _get_oneof_field(_dollar_dollar, :iceberg_data)
                    else
                        _t1872 = nothing
                    end
                    deconstruct_result1416 = _t1872
                    if !isnothing(deconstruct_result1416)
                        unwrapped1417 = deconstruct_result1416
                        pretty_iceberg_data(pp, unwrapped1417)
                    else
                        throw(ParseError("No matching rule for data"))
                    end
                end
            end
        end
    end
    return nothing
end

function pretty_edb(pp::PrettyPrinter, msg::Proto.EDB)
    flat1430 = try_flat(pp, msg, pretty_edb)
    if !isnothing(flat1430)
        write(pp, flat1430)
        return nothing
    else
        _dollar_dollar = msg
        fields1425 = (_dollar_dollar.target_id, _dollar_dollar.path, _dollar_dollar.types,)
        unwrapped_fields1426 = fields1425
        write(pp, "(edb")
        indent_sexp!(pp)
        newline(pp)
        field1427 = unwrapped_fields1426[1]
        pretty_relation_id(pp, field1427)
        newline(pp)
        field1428 = unwrapped_fields1426[2]
        pretty_edb_path(pp, field1428)
        newline(pp)
        field1429 = unwrapped_fields1426[3]
        pretty_edb_types(pp, field1429)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_edb_path(pp::PrettyPrinter, msg::Vector{String})
    flat1434 = try_flat(pp, msg, pretty_edb_path)
    if !isnothing(flat1434)
        write(pp, flat1434)
        return nothing
    else
        fields1431 = msg
        write(pp, "[")
        indent!(pp)
        for (i1873, elem1432) in enumerate(fields1431)
            i1433 = i1873 - 1
            if (i1433 > 0)
                newline(pp)
            end
            write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, elem1432))
        end
        dedent!(pp)
        write(pp, "]")
    end
    return nothing
end

function pretty_edb_types(pp::PrettyPrinter, msg::Vector{Proto.var"#Type"})
    flat1438 = try_flat(pp, msg, pretty_edb_types)
    if !isnothing(flat1438)
        write(pp, flat1438)
        return nothing
    else
        fields1435 = msg
        write(pp, "[")
        indent!(pp)
        for (i1874, elem1436) in enumerate(fields1435)
            i1437 = i1874 - 1
            if (i1437 > 0)
                newline(pp)
            end
            pretty_type(pp, elem1436)
        end
        dedent!(pp)
        write(pp, "]")
    end
    return nothing
end

function pretty_betree_relation(pp::PrettyPrinter, msg::Proto.BeTreeRelation)
    flat1443 = try_flat(pp, msg, pretty_betree_relation)
    if !isnothing(flat1443)
        write(pp, flat1443)
        return nothing
    else
        _dollar_dollar = msg
        fields1439 = (_dollar_dollar.name, _dollar_dollar.relation_info,)
        unwrapped_fields1440 = fields1439
        write(pp, "(betree_relation")
        indent_sexp!(pp)
        newline(pp)
        field1441 = unwrapped_fields1440[1]
        pretty_relation_id(pp, field1441)
        newline(pp)
        field1442 = unwrapped_fields1440[2]
        pretty_betree_info(pp, field1442)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_betree_info(pp::PrettyPrinter, msg::Proto.BeTreeInfo)
    flat1449 = try_flat(pp, msg, pretty_betree_info)
    if !isnothing(flat1449)
        write(pp, flat1449)
        return nothing
    else
        _dollar_dollar = msg
        _t1875 = deconstruct_betree_info_config(pp, _dollar_dollar)
        fields1444 = (_dollar_dollar.key_types, _dollar_dollar.value_types, _t1875,)
        unwrapped_fields1445 = fields1444
        write(pp, "(betree_info")
        indent_sexp!(pp)
        newline(pp)
        field1446 = unwrapped_fields1445[1]
        pretty_betree_info_key_types(pp, field1446)
        newline(pp)
        field1447 = unwrapped_fields1445[2]
        pretty_betree_info_value_types(pp, field1447)
        newline(pp)
        field1448 = unwrapped_fields1445[3]
        pretty_config_dict(pp, field1448)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_betree_info_key_types(pp::PrettyPrinter, msg::Vector{Proto.var"#Type"})
    flat1453 = try_flat(pp, msg, pretty_betree_info_key_types)
    if !isnothing(flat1453)
        write(pp, flat1453)
        return nothing
    else
        fields1450 = msg
        write(pp, "(key_types")
        indent_sexp!(pp)
        if !isempty(fields1450)
            newline(pp)
            for (i1876, elem1451) in enumerate(fields1450)
                i1452 = i1876 - 1
                if (i1452 > 0)
                    newline(pp)
                end
                pretty_type(pp, elem1451)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_betree_info_value_types(pp::PrettyPrinter, msg::Vector{Proto.var"#Type"})
    flat1457 = try_flat(pp, msg, pretty_betree_info_value_types)
    if !isnothing(flat1457)
        write(pp, flat1457)
        return nothing
    else
        fields1454 = msg
        write(pp, "(value_types")
        indent_sexp!(pp)
        if !isempty(fields1454)
            newline(pp)
            for (i1877, elem1455) in enumerate(fields1454)
                i1456 = i1877 - 1
                if (i1456 > 0)
                    newline(pp)
                end
                pretty_type(pp, elem1455)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csv_data(pp::PrettyPrinter, msg::Proto.CSVData)
    flat1467 = try_flat(pp, msg, pretty_csv_data)
    if !isnothing(flat1467)
        write(pp, flat1467)
        return nothing
    else
        _dollar_dollar = msg
        _t1878 = deconstruct_csv_data_columns_optional(pp, _dollar_dollar)
        _t1879 = deconstruct_csv_data_relations_optional(pp, _dollar_dollar)
        fields1458 = (_dollar_dollar.locator, _dollar_dollar.config, _t1878, _t1879, _dollar_dollar.asof,)
        unwrapped_fields1459 = fields1458
        write(pp, "(csv_data")
        indent_sexp!(pp)
        newline(pp)
        field1460 = unwrapped_fields1459[1]
        pretty_csvlocator(pp, field1460)
        newline(pp)
        field1461 = unwrapped_fields1459[2]
        pretty_csv_config(pp, field1461)
        field1462 = unwrapped_fields1459[3]
        if !isnothing(field1462)
            newline(pp)
            opt_val1463 = field1462
            pretty_gnf_columns(pp, opt_val1463)
        end
        field1464 = unwrapped_fields1459[4]
        if !isnothing(field1464)
            newline(pp)
            opt_val1465 = field1464
            pretty_target_relations(pp, opt_val1465)
        end
        newline(pp)
        field1466 = unwrapped_fields1459[5]
        pretty_csv_asof(pp, field1466)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csvlocator(pp::PrettyPrinter, msg::Proto.CSVLocator)
    flat1476 = try_flat(pp, msg, pretty_csvlocator)
    if !isnothing(flat1476)
        write(pp, flat1476)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.paths)
            _t1880 = _dollar_dollar.paths
        else
            _t1880 = nothing
        end
        if String(copy(_dollar_dollar.inline_data)) != ""
            _t1881 = String(copy(_dollar_dollar.inline_data))
        else
            _t1881 = nothing
        end
        if _dollar_dollar.skip_missing_files
            _t1882 = true
        else
            _t1882 = nothing
        end
        fields1468 = (_t1880, _t1881, _t1882,)
        unwrapped_fields1469 = fields1468
        write(pp, "(csv_locator")
        indent_sexp!(pp)
        field1470 = unwrapped_fields1469[1]
        if !isnothing(field1470)
            newline(pp)
            opt_val1471 = field1470
            pretty_csv_locator_paths(pp, opt_val1471)
        end
        field1472 = unwrapped_fields1469[2]
        if !isnothing(field1472)
            newline(pp)
            opt_val1473 = field1472
            pretty_csv_locator_inline_data(pp, opt_val1473)
        end
        field1474 = unwrapped_fields1469[3]
        if !isnothing(field1474)
            newline(pp)
            opt_val1475 = field1474
            pretty_csv_locator_skip_missing_files(pp, opt_val1475)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csv_locator_paths(pp::PrettyPrinter, msg::Vector{String})
    flat1480 = try_flat(pp, msg, pretty_csv_locator_paths)
    if !isnothing(flat1480)
        write(pp, flat1480)
        return nothing
    else
        fields1477 = msg
        write(pp, "(paths")
        indent_sexp!(pp)
        if !isempty(fields1477)
            newline(pp)
            for (i1883, elem1478) in enumerate(fields1477)
                i1479 = i1883 - 1
                if (i1479 > 0)
                    newline(pp)
                end
                write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, elem1478))
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csv_locator_inline_data(pp::PrettyPrinter, msg::String)
    flat1482 = try_flat(pp, msg, pretty_csv_locator_inline_data)
    if !isnothing(flat1482)
        write(pp, flat1482)
        return nothing
    else
        fields1481 = msg
        write(pp, "(inline_data")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(pp, fields1481))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csv_locator_skip_missing_files(pp::PrettyPrinter, msg::Bool)
    flat1484 = try_flat(pp, msg, pretty_csv_locator_skip_missing_files)
    if !isnothing(flat1484)
        write(pp, flat1484)
        return nothing
    else
        fields1483 = msg
        write(pp, "(skip_missing_files")
        indent_sexp!(pp)
        newline(pp)
        pretty_boolean_value(pp, fields1483)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csv_config(pp::PrettyPrinter, msg::Proto.CSVConfig)
    flat1490 = try_flat(pp, msg, pretty_csv_config)
    if !isnothing(flat1490)
        write(pp, flat1490)
        return nothing
    else
        _dollar_dollar = msg
        _t1884 = deconstruct_csv_config(pp, _dollar_dollar)
        _t1885 = deconstruct_csv_storage_integration_optional(pp, _dollar_dollar)
        fields1485 = (_t1884, _t1885,)
        unwrapped_fields1486 = fields1485
        write(pp, "(csv_config")
        indent_sexp!(pp)
        newline(pp)
        field1487 = unwrapped_fields1486[1]
        pretty_config_dict(pp, field1487)
        field1488 = unwrapped_fields1486[2]
        if !isnothing(field1488)
            newline(pp)
            opt_val1489 = field1488
            pretty__storage_integration(pp, opt_val1489)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty__storage_integration(pp::PrettyPrinter, msg::Vector{Tuple{String, Proto.Value}})
    flat1492 = try_flat(pp, msg, pretty__storage_integration)
    if !isnothing(flat1492)
        write(pp, flat1492)
        return nothing
    else
        fields1491 = msg
        write(pp, "(storage_integration")
        indent_sexp!(pp)
        newline(pp)
        pretty_config_dict(pp, fields1491)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_gnf_columns(pp::PrettyPrinter, msg::Vector{Proto.GNFColumn})
    flat1496 = try_flat(pp, msg, pretty_gnf_columns)
    if !isnothing(flat1496)
        write(pp, flat1496)
        return nothing
    else
        fields1493 = msg
        write(pp, "(columns")
        indent_sexp!(pp)
        if !isempty(fields1493)
            newline(pp)
            for (i1886, elem1494) in enumerate(fields1493)
                i1495 = i1886 - 1
                if (i1495 > 0)
                    newline(pp)
                end
                pretty_gnf_column(pp, elem1494)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_gnf_column(pp::PrettyPrinter, msg::Proto.GNFColumn)
    flat1505 = try_flat(pp, msg, pretty_gnf_column)
    if !isnothing(flat1505)
        write(pp, flat1505)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("target_id"))
            _t1887 = _dollar_dollar.target_id
        else
            _t1887 = nothing
        end
        fields1497 = (_dollar_dollar.column_path, _t1887, _dollar_dollar.types,)
        unwrapped_fields1498 = fields1497
        write(pp, "(column")
        indent_sexp!(pp)
        newline(pp)
        field1499 = unwrapped_fields1498[1]
        pretty_gnf_column_path(pp, field1499)
        field1500 = unwrapped_fields1498[2]
        if !isnothing(field1500)
            newline(pp)
            opt_val1501 = field1500
            pretty_relation_id(pp, opt_val1501)
        end
        newline(pp)
        write(pp, "[")
        field1502 = unwrapped_fields1498[3]
        for (i1888, elem1503) in enumerate(field1502)
            i1504 = i1888 - 1
            if (i1504 > 0)
                newline(pp)
            end
            pretty_type(pp, elem1503)
        end
        write(pp, "]")
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_gnf_column_path(pp::PrettyPrinter, msg::Vector{String})
    flat1512 = try_flat(pp, msg, pretty_gnf_column_path)
    if !isnothing(flat1512)
        write(pp, flat1512)
        return nothing
    else
        _dollar_dollar = msg
        if length(_dollar_dollar) == 1
            _t1889 = _dollar_dollar[1]
        else
            _t1889 = nothing
        end
        deconstruct_result1510 = _t1889
        if !isnothing(deconstruct_result1510)
            unwrapped1511 = deconstruct_result1510
            write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped1511))
        else
            _dollar_dollar = msg
            if length(_dollar_dollar) != 1
                _t1890 = _dollar_dollar
            else
                _t1890 = nothing
            end
            deconstruct_result1506 = _t1890
            if !isnothing(deconstruct_result1506)
                unwrapped1507 = deconstruct_result1506
                write(pp, "[")
                indent!(pp)
                for (i1891, elem1508) in enumerate(unwrapped1507)
                    i1509 = i1891 - 1
                    if (i1509 > 0)
                        newline(pp)
                    end
                    write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, elem1508))
                end
                dedent!(pp)
                write(pp, "]")
            else
                throw(ParseError("No matching rule for gnf_column_path"))
            end
        end
    end
    return nothing
end

function pretty_target_relations(pp::PrettyPrinter, msg::Proto.TargetRelations)
    flat1519 = try_flat(pp, msg, pretty_target_relations)
    if !isnothing(flat1519)
        write(pp, flat1519)
        return nothing
    else
        _dollar_dollar = msg
        _t1892 = deconstruct_relation_keys(pp, _dollar_dollar)
        _t1893 = deconstruct_load_errors_optional(pp, _dollar_dollar)
        fields1513 = (_t1892, _dollar_dollar, _t1893,)
        unwrapped_fields1514 = fields1513
        write(pp, "(relations")
        indent_sexp!(pp)
        newline(pp)
        field1515 = unwrapped_fields1514[1]
        pretty_relation_keys(pp, field1515)
        newline(pp)
        field1516 = unwrapped_fields1514[2]
        pretty_relation_body(pp, field1516)
        field1517 = unwrapped_fields1514[3]
        if !isnothing(field1517)
            newline(pp)
            opt_val1518 = field1517
            pretty_load_errors(pp, opt_val1518)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_relation_keys(pp::PrettyPrinter, msg::Tuple{Vector{Proto.NamedColumn}, Bool})
    flat1526 = try_flat(pp, msg, pretty_relation_keys)
    if !isnothing(flat1526)
        write(pp, flat1526)
        return nothing
    else
        _dollar_dollar = msg
        if !_dollar_dollar[2]
            _t1894 = _dollar_dollar[1]
        else
            _t1894 = nothing
        end
        deconstruct_result1522 = _t1894
        if !isnothing(deconstruct_result1522)
            unwrapped1523 = deconstruct_result1522
            write(pp, "(keys")
            indent_sexp!(pp)
            if !isempty(unwrapped1523)
                newline(pp)
                for (i1895, elem1524) in enumerate(unwrapped1523)
                    i1525 = i1895 - 1
                    if (i1525 > 0)
                        newline(pp)
                    end
                    pretty_named_column(pp, elem1524)
                end
            end
            dedent!(pp)
            write(pp, ")")
        else
            _dollar_dollar = msg
            if _dollar_dollar[2]
                _t1896 = ()
            else
                _t1896 = nothing
            end
            deconstruct_result1520 = _t1896
            if !isnothing(deconstruct_result1520)
                unwrapped1521 = deconstruct_result1520
                write(pp, "(keys")
                newline(pp)
                write(pp, "synthetic)")
            else
                throw(ParseError("No matching rule for relation_keys"))
            end
        end
    end
    return nothing
end

function pretty_named_column(pp::PrettyPrinter, msg::Proto.NamedColumn)
    flat1531 = try_flat(pp, msg, pretty_named_column)
    if !isnothing(flat1531)
        write(pp, flat1531)
        return nothing
    else
        _dollar_dollar = msg
        fields1527 = (_dollar_dollar.name, _dollar_dollar.var"#type",)
        unwrapped_fields1528 = fields1527
        write(pp, "(column")
        indent_sexp!(pp)
        newline(pp)
        field1529 = unwrapped_fields1528[1]
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, field1529))
        newline(pp)
        field1530 = unwrapped_fields1528[2]
        pretty_type(pp, field1530)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_relation_body(pp::PrettyPrinter, msg::Proto.TargetRelations)
    flat1538 = try_flat(pp, msg, pretty_relation_body)
    if !isnothing(flat1538)
        write(pp, flat1538)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("plain"))
            _t1897 = _get_oneof_field(_dollar_dollar, :plain).targets
        else
            _t1897 = nothing
        end
        deconstruct_result1536 = _t1897
        if !isnothing(deconstruct_result1536)
            unwrapped1537 = deconstruct_result1536
            pretty_non_cdc_relations(pp, unwrapped1537)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("cdc"))
                _t1898 = (_get_oneof_field(_dollar_dollar, :cdc).inserts, _get_oneof_field(_dollar_dollar, :cdc).deletes,)
            else
                _t1898 = nothing
            end
            deconstruct_result1532 = _t1898
            if !isnothing(deconstruct_result1532)
                unwrapped1533 = deconstruct_result1532
                field1534 = unwrapped1533[1]
                pretty_cdc_inserts(pp, field1534)
                write(pp, " ")
                field1535 = unwrapped1533[2]
                pretty_cdc_deletes(pp, field1535)
            else
                throw(ParseError("No matching rule for relation_body"))
            end
        end
    end
    return nothing
end

function pretty_non_cdc_relations(pp::PrettyPrinter, msg::Vector{Proto.TargetRelation})
    flat1542 = try_flat(pp, msg, pretty_non_cdc_relations)
    if !isnothing(flat1542)
        write(pp, flat1542)
        return nothing
    else
        fields1539 = msg
        for (i1899, elem1540) in enumerate(fields1539)
            i1541 = i1899 - 1
            if (i1541 > 0)
                newline(pp)
            end
            pretty_target_relation(pp, elem1540)
        end
    end
    return nothing
end

function pretty_target_relation(pp::PrettyPrinter, msg::Proto.TargetRelation)
    flat1549 = try_flat(pp, msg, pretty_target_relation)
    if !isnothing(flat1549)
        write(pp, flat1549)
        return nothing
    else
        _dollar_dollar = msg
        fields1543 = (_dollar_dollar.target_id, _dollar_dollar.values,)
        unwrapped_fields1544 = fields1543
        write(pp, "(relation")
        indent_sexp!(pp)
        newline(pp)
        field1545 = unwrapped_fields1544[1]
        pretty_relation_id(pp, field1545)
        field1546 = unwrapped_fields1544[2]
        if !isempty(field1546)
            newline(pp)
            for (i1900, elem1547) in enumerate(field1546)
                i1548 = i1900 - 1
                if (i1548 > 0)
                    newline(pp)
                end
                pretty_named_column(pp, elem1547)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_cdc_inserts(pp::PrettyPrinter, msg::Vector{Proto.TargetRelation})
    flat1553 = try_flat(pp, msg, pretty_cdc_inserts)
    if !isnothing(flat1553)
        write(pp, flat1553)
        return nothing
    else
        fields1550 = msg
        write(pp, "(inserts")
        indent_sexp!(pp)
        if !isempty(fields1550)
            newline(pp)
            for (i1901, elem1551) in enumerate(fields1550)
                i1552 = i1901 - 1
                if (i1552 > 0)
                    newline(pp)
                end
                pretty_target_relation(pp, elem1551)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_cdc_deletes(pp::PrettyPrinter, msg::Vector{Proto.TargetRelation})
    flat1557 = try_flat(pp, msg, pretty_cdc_deletes)
    if !isnothing(flat1557)
        write(pp, flat1557)
        return nothing
    else
        fields1554 = msg
        write(pp, "(deletes")
        indent_sexp!(pp)
        if !isempty(fields1554)
            newline(pp)
            for (i1902, elem1555) in enumerate(fields1554)
                i1556 = i1902 - 1
                if (i1556 > 0)
                    newline(pp)
                end
                pretty_target_relation(pp, elem1555)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_load_errors(pp::PrettyPrinter, msg::Proto.RelationId)
    flat1559 = try_flat(pp, msg, pretty_load_errors)
    if !isnothing(flat1559)
        write(pp, flat1559)
        return nothing
    else
        fields1558 = msg
        write(pp, "(load_errors")
        indent_sexp!(pp)
        newline(pp)
        pretty_relation_id(pp, fields1558)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csv_asof(pp::PrettyPrinter, msg::String)
    flat1561 = try_flat(pp, msg, pretty_csv_asof)
    if !isnothing(flat1561)
        write(pp, flat1561)
        return nothing
    else
        fields1560 = msg
        write(pp, "(asof")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1560))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_data(pp::PrettyPrinter, msg::Proto.IcebergData)
    flat1575 = try_flat(pp, msg, pretty_iceberg_data)
    if !isnothing(flat1575)
        write(pp, flat1575)
        return nothing
    else
        _dollar_dollar = msg
        _t1903 = deconstruct_iceberg_data_columns_optional(pp, _dollar_dollar)
        _t1904 = deconstruct_iceberg_data_relations_optional(pp, _dollar_dollar)
        _t1905 = deconstruct_iceberg_data_from_snapshot_optional(pp, _dollar_dollar)
        _t1906 = deconstruct_iceberg_data_to_snapshot_optional(pp, _dollar_dollar)
        fields1562 = (_dollar_dollar.locator, _dollar_dollar.config, _t1903, _t1904, _t1905, _t1906, _dollar_dollar.returns_delta,)
        unwrapped_fields1563 = fields1562
        write(pp, "(iceberg_data")
        indent_sexp!(pp)
        newline(pp)
        field1564 = unwrapped_fields1563[1]
        pretty_iceberg_locator(pp, field1564)
        newline(pp)
        field1565 = unwrapped_fields1563[2]
        pretty_iceberg_catalog_config(pp, field1565)
        field1566 = unwrapped_fields1563[3]
        if !isnothing(field1566)
            newline(pp)
            opt_val1567 = field1566
            pretty_gnf_columns(pp, opt_val1567)
        end
        field1568 = unwrapped_fields1563[4]
        if !isnothing(field1568)
            newline(pp)
            opt_val1569 = field1568
            pretty_target_relations(pp, opt_val1569)
        end
        field1570 = unwrapped_fields1563[5]
        if !isnothing(field1570)
            newline(pp)
            opt_val1571 = field1570
            pretty_iceberg_from_snapshot(pp, opt_val1571)
        end
        field1572 = unwrapped_fields1563[6]
        if !isnothing(field1572)
            newline(pp)
            opt_val1573 = field1572
            pretty_iceberg_to_snapshot(pp, opt_val1573)
        end
        newline(pp)
        field1574 = unwrapped_fields1563[7]
        pretty_boolean_value(pp, field1574)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_locator(pp::PrettyPrinter, msg::Proto.IcebergLocator)
    flat1581 = try_flat(pp, msg, pretty_iceberg_locator)
    if !isnothing(flat1581)
        write(pp, flat1581)
        return nothing
    else
        _dollar_dollar = msg
        fields1576 = (_dollar_dollar.table_name, _dollar_dollar.namespace, _dollar_dollar.warehouse,)
        unwrapped_fields1577 = fields1576
        write(pp, "(iceberg_locator")
        indent_sexp!(pp)
        newline(pp)
        field1578 = unwrapped_fields1577[1]
        pretty_iceberg_locator_table_name(pp, field1578)
        newline(pp)
        field1579 = unwrapped_fields1577[2]
        pretty_iceberg_locator_namespace(pp, field1579)
        newline(pp)
        field1580 = unwrapped_fields1577[3]
        pretty_iceberg_locator_warehouse(pp, field1580)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_locator_table_name(pp::PrettyPrinter, msg::String)
    flat1583 = try_flat(pp, msg, pretty_iceberg_locator_table_name)
    if !isnothing(flat1583)
        write(pp, flat1583)
        return nothing
    else
        fields1582 = msg
        write(pp, "(table_name")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1582))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_locator_namespace(pp::PrettyPrinter, msg::Vector{String})
    flat1587 = try_flat(pp, msg, pretty_iceberg_locator_namespace)
    if !isnothing(flat1587)
        write(pp, flat1587)
        return nothing
    else
        fields1584 = msg
        write(pp, "(namespace")
        indent_sexp!(pp)
        if !isempty(fields1584)
            newline(pp)
            for (i1907, elem1585) in enumerate(fields1584)
                i1586 = i1907 - 1
                if (i1586 > 0)
                    newline(pp)
                end
                write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, elem1585))
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_locator_warehouse(pp::PrettyPrinter, msg::String)
    flat1589 = try_flat(pp, msg, pretty_iceberg_locator_warehouse)
    if !isnothing(flat1589)
        write(pp, flat1589)
        return nothing
    else
        fields1588 = msg
        write(pp, "(warehouse")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1588))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_catalog_config(pp::PrettyPrinter, msg::Proto.IcebergCatalogConfig)
    flat1597 = try_flat(pp, msg, pretty_iceberg_catalog_config)
    if !isnothing(flat1597)
        write(pp, flat1597)
        return nothing
    else
        _dollar_dollar = msg
        _t1908 = deconstruct_iceberg_catalog_config_scope_optional(pp, _dollar_dollar)
        fields1590 = (_dollar_dollar.catalog_uri, _t1908, sort([(k, v) for (k, v) in _dollar_dollar.properties]), sort([(k, v) for (k, v) in _dollar_dollar.auth_properties]),)
        unwrapped_fields1591 = fields1590
        write(pp, "(iceberg_catalog_config")
        indent_sexp!(pp)
        newline(pp)
        field1592 = unwrapped_fields1591[1]
        pretty_iceberg_catalog_uri(pp, field1592)
        field1593 = unwrapped_fields1591[2]
        if !isnothing(field1593)
            newline(pp)
            opt_val1594 = field1593
            pretty_iceberg_catalog_config_scope(pp, opt_val1594)
        end
        newline(pp)
        field1595 = unwrapped_fields1591[3]
        pretty_iceberg_properties(pp, field1595)
        newline(pp)
        field1596 = unwrapped_fields1591[4]
        pretty_iceberg_auth_properties(pp, field1596)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_catalog_uri(pp::PrettyPrinter, msg::String)
    flat1599 = try_flat(pp, msg, pretty_iceberg_catalog_uri)
    if !isnothing(flat1599)
        write(pp, flat1599)
        return nothing
    else
        fields1598 = msg
        write(pp, "(catalog_uri")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1598))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_catalog_config_scope(pp::PrettyPrinter, msg::String)
    flat1601 = try_flat(pp, msg, pretty_iceberg_catalog_config_scope)
    if !isnothing(flat1601)
        write(pp, flat1601)
        return nothing
    else
        fields1600 = msg
        write(pp, "(scope")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1600))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_properties(pp::PrettyPrinter, msg::Vector{Tuple{String, String}})
    flat1605 = try_flat(pp, msg, pretty_iceberg_properties)
    if !isnothing(flat1605)
        write(pp, flat1605)
        return nothing
    else
        fields1602 = msg
        write(pp, "(properties")
        indent_sexp!(pp)
        if !isempty(fields1602)
            newline(pp)
            for (i1909, elem1603) in enumerate(fields1602)
                i1604 = i1909 - 1
                if (i1604 > 0)
                    newline(pp)
                end
                pretty_iceberg_property_entry(pp, elem1603)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_property_entry(pp::PrettyPrinter, msg::Tuple{String, String})
    flat1610 = try_flat(pp, msg, pretty_iceberg_property_entry)
    if !isnothing(flat1610)
        write(pp, flat1610)
        return nothing
    else
        _dollar_dollar = msg
        fields1606 = (_dollar_dollar[1], _dollar_dollar[2],)
        unwrapped_fields1607 = fields1606
        write(pp, "(prop")
        indent_sexp!(pp)
        newline(pp)
        field1608 = unwrapped_fields1607[1]
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, field1608))
        newline(pp)
        field1609 = unwrapped_fields1607[2]
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, field1609))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_auth_properties(pp::PrettyPrinter, msg::Vector{Tuple{String, String}})
    flat1614 = try_flat(pp, msg, pretty_iceberg_auth_properties)
    if !isnothing(flat1614)
        write(pp, flat1614)
        return nothing
    else
        fields1611 = msg
        write(pp, "(auth_properties")
        indent_sexp!(pp)
        if !isempty(fields1611)
            newline(pp)
            for (i1910, elem1612) in enumerate(fields1611)
                i1613 = i1910 - 1
                if (i1613 > 0)
                    newline(pp)
                end
                pretty_iceberg_masked_property_entry(pp, elem1612)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_masked_property_entry(pp::PrettyPrinter, msg::Tuple{String, String})
    flat1619 = try_flat(pp, msg, pretty_iceberg_masked_property_entry)
    if !isnothing(flat1619)
        write(pp, flat1619)
        return nothing
    else
        _dollar_dollar = msg
        _t1911 = mask_secret_value(pp, _dollar_dollar)
        fields1615 = (_dollar_dollar[1], _t1911,)
        unwrapped_fields1616 = fields1615
        write(pp, "(prop")
        indent_sexp!(pp)
        newline(pp)
        field1617 = unwrapped_fields1616[1]
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, field1617))
        newline(pp)
        field1618 = unwrapped_fields1616[2]
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, field1618))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_from_snapshot(pp::PrettyPrinter, msg::String)
    flat1621 = try_flat(pp, msg, pretty_iceberg_from_snapshot)
    if !isnothing(flat1621)
        write(pp, flat1621)
        return nothing
    else
        fields1620 = msg
        write(pp, "(from_snapshot")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1620))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_to_snapshot(pp::PrettyPrinter, msg::String)
    flat1623 = try_flat(pp, msg, pretty_iceberg_to_snapshot)
    if !isnothing(flat1623)
        write(pp, flat1623)
        return nothing
    else
        fields1622 = msg
        write(pp, "(to_snapshot")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1622))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_undefine(pp::PrettyPrinter, msg::Proto.Undefine)
    flat1626 = try_flat(pp, msg, pretty_undefine)
    if !isnothing(flat1626)
        write(pp, flat1626)
        return nothing
    else
        _dollar_dollar = msg
        fields1624 = _dollar_dollar.fragment_id
        unwrapped_fields1625 = fields1624
        write(pp, "(undefine")
        indent_sexp!(pp)
        newline(pp)
        pretty_fragment_id(pp, unwrapped_fields1625)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_context(pp::PrettyPrinter, msg::Proto.Context)
    flat1631 = try_flat(pp, msg, pretty_context)
    if !isnothing(flat1631)
        write(pp, flat1631)
        return nothing
    else
        _dollar_dollar = msg
        fields1627 = _dollar_dollar.relations
        unwrapped_fields1628 = fields1627
        write(pp, "(context")
        indent_sexp!(pp)
        if !isempty(unwrapped_fields1628)
            newline(pp)
            for (i1912, elem1629) in enumerate(unwrapped_fields1628)
                i1630 = i1912 - 1
                if (i1630 > 0)
                    newline(pp)
                end
                pretty_relation_id(pp, elem1629)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_snapshot(pp::PrettyPrinter, msg::Proto.Snapshot)
    flat1638 = try_flat(pp, msg, pretty_snapshot)
    if !isnothing(flat1638)
        write(pp, flat1638)
        return nothing
    else
        _dollar_dollar = msg
        fields1632 = (_dollar_dollar.prefix, _dollar_dollar.mappings,)
        unwrapped_fields1633 = fields1632
        write(pp, "(snapshot")
        indent_sexp!(pp)
        newline(pp)
        field1634 = unwrapped_fields1633[1]
        pretty_edb_path(pp, field1634)
        field1635 = unwrapped_fields1633[2]
        if !isempty(field1635)
            newline(pp)
            for (i1913, elem1636) in enumerate(field1635)
                i1637 = i1913 - 1
                if (i1637 > 0)
                    newline(pp)
                end
                pretty_snapshot_mapping(pp, elem1636)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_snapshot_mapping(pp::PrettyPrinter, msg::Proto.SnapshotMapping)
    flat1643 = try_flat(pp, msg, pretty_snapshot_mapping)
    if !isnothing(flat1643)
        write(pp, flat1643)
        return nothing
    else
        _dollar_dollar = msg
        fields1639 = (_dollar_dollar.destination_path, _dollar_dollar.source_relation,)
        unwrapped_fields1640 = fields1639
        field1641 = unwrapped_fields1640[1]
        pretty_edb_path(pp, field1641)
        write(pp, " ")
        field1642 = unwrapped_fields1640[2]
        pretty_relation_id(pp, field1642)
    end
    return nothing
end

function pretty_epoch_reads(pp::PrettyPrinter, msg::Vector{Proto.Read})
    flat1647 = try_flat(pp, msg, pretty_epoch_reads)
    if !isnothing(flat1647)
        write(pp, flat1647)
        return nothing
    else
        fields1644 = msg
        write(pp, "(reads")
        indent_sexp!(pp)
        if !isempty(fields1644)
            newline(pp)
            for (i1914, elem1645) in enumerate(fields1644)
                i1646 = i1914 - 1
                if (i1646 > 0)
                    newline(pp)
                end
                pretty_read(pp, elem1645)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_read(pp::PrettyPrinter, msg::Proto.Read)
    flat1658 = try_flat(pp, msg, pretty_read)
    if !isnothing(flat1658)
        write(pp, flat1658)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("demand"))
            _t1915 = _get_oneof_field(_dollar_dollar, :demand)
        else
            _t1915 = nothing
        end
        deconstruct_result1656 = _t1915
        if !isnothing(deconstruct_result1656)
            unwrapped1657 = deconstruct_result1656
            pretty_demand(pp, unwrapped1657)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("output"))
                _t1916 = _get_oneof_field(_dollar_dollar, :output)
            else
                _t1916 = nothing
            end
            deconstruct_result1654 = _t1916
            if !isnothing(deconstruct_result1654)
                unwrapped1655 = deconstruct_result1654
                pretty_output(pp, unwrapped1655)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("what_if"))
                    _t1917 = _get_oneof_field(_dollar_dollar, :what_if)
                else
                    _t1917 = nothing
                end
                deconstruct_result1652 = _t1917
                if !isnothing(deconstruct_result1652)
                    unwrapped1653 = deconstruct_result1652
                    pretty_what_if(pp, unwrapped1653)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("abort"))
                        _t1918 = _get_oneof_field(_dollar_dollar, :abort)
                    else
                        _t1918 = nothing
                    end
                    deconstruct_result1650 = _t1918
                    if !isnothing(deconstruct_result1650)
                        unwrapped1651 = deconstruct_result1650
                        pretty_abort(pp, unwrapped1651)
                    else
                        _dollar_dollar = msg
                        if _has_proto_field(_dollar_dollar, Symbol("#export"))
                            _t1919 = _get_oneof_field(_dollar_dollar, :var"#export")
                        else
                            _t1919 = nothing
                        end
                        deconstruct_result1648 = _t1919
                        if !isnothing(deconstruct_result1648)
                            unwrapped1649 = deconstruct_result1648
                            pretty_export(pp, unwrapped1649)
                        else
                            throw(ParseError("No matching rule for read"))
                        end
                    end
                end
            end
        end
    end
    return nothing
end

function pretty_demand(pp::PrettyPrinter, msg::Proto.Demand)
    flat1661 = try_flat(pp, msg, pretty_demand)
    if !isnothing(flat1661)
        write(pp, flat1661)
        return nothing
    else
        _dollar_dollar = msg
        fields1659 = _dollar_dollar.relation_id
        unwrapped_fields1660 = fields1659
        write(pp, "(demand")
        indent_sexp!(pp)
        newline(pp)
        pretty_relation_id(pp, unwrapped_fields1660)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_output(pp::PrettyPrinter, msg::Proto.Output)
    flat1666 = try_flat(pp, msg, pretty_output)
    if !isnothing(flat1666)
        write(pp, flat1666)
        return nothing
    else
        _dollar_dollar = msg
        fields1662 = (_dollar_dollar.name, _dollar_dollar.relation_id,)
        unwrapped_fields1663 = fields1662
        write(pp, "(output")
        indent_sexp!(pp)
        newline(pp)
        field1664 = unwrapped_fields1663[1]
        pretty_name(pp, field1664)
        newline(pp)
        field1665 = unwrapped_fields1663[2]
        pretty_relation_id(pp, field1665)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_what_if(pp::PrettyPrinter, msg::Proto.WhatIf)
    flat1671 = try_flat(pp, msg, pretty_what_if)
    if !isnothing(flat1671)
        write(pp, flat1671)
        return nothing
    else
        _dollar_dollar = msg
        fields1667 = (_dollar_dollar.branch, _dollar_dollar.epoch,)
        unwrapped_fields1668 = fields1667
        write(pp, "(what_if")
        indent_sexp!(pp)
        newline(pp)
        field1669 = unwrapped_fields1668[1]
        pretty_name(pp, field1669)
        newline(pp)
        field1670 = unwrapped_fields1668[2]
        pretty_epoch(pp, field1670)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_abort(pp::PrettyPrinter, msg::Proto.Abort)
    flat1677 = try_flat(pp, msg, pretty_abort)
    if !isnothing(flat1677)
        write(pp, flat1677)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name != "abort"
            _t1920 = _dollar_dollar.name
        else
            _t1920 = nothing
        end
        fields1672 = (_t1920, _dollar_dollar.relation_id,)
        unwrapped_fields1673 = fields1672
        write(pp, "(abort")
        indent_sexp!(pp)
        field1674 = unwrapped_fields1673[1]
        if !isnothing(field1674)
            newline(pp)
            opt_val1675 = field1674
            pretty_name(pp, opt_val1675)
        end
        newline(pp)
        field1676 = unwrapped_fields1673[2]
        pretty_relation_id(pp, field1676)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_export(pp::PrettyPrinter, msg::Proto.Export)
    flat1682 = try_flat(pp, msg, pretty_export)
    if !isnothing(flat1682)
        write(pp, flat1682)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("csv_config"))
            _t1921 = _get_oneof_field(_dollar_dollar, :csv_config)
        else
            _t1921 = nothing
        end
        deconstruct_result1680 = _t1921
        if !isnothing(deconstruct_result1680)
            unwrapped1681 = deconstruct_result1680
            write(pp, "(export")
            indent_sexp!(pp)
            newline(pp)
            pretty_export_csv_config(pp, unwrapped1681)
            dedent!(pp)
            write(pp, ")")
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("iceberg_config"))
                _t1922 = _get_oneof_field(_dollar_dollar, :iceberg_config)
            else
                _t1922 = nothing
            end
            deconstruct_result1678 = _t1922
            if !isnothing(deconstruct_result1678)
                unwrapped1679 = deconstruct_result1678
                write(pp, "(export_iceberg")
                indent_sexp!(pp)
                newline(pp)
                pretty_export_iceberg_config(pp, unwrapped1679)
                dedent!(pp)
                write(pp, ")")
            else
                throw(ParseError("No matching rule for export"))
            end
        end
    end
    return nothing
end

function pretty_export_csv_config(pp::PrettyPrinter, msg::Proto.ExportCSVConfig)
    flat1693 = try_flat(pp, msg, pretty_export_csv_config)
    if !isnothing(flat1693)
        write(pp, flat1693)
        return nothing
    else
        _dollar_dollar = msg
        if length(_dollar_dollar.data_columns) == 0
            _t1924 = deconstruct_export_csv_output_location(pp, _dollar_dollar)
            _t1923 = (_t1924, _dollar_dollar.csv_source, _dollar_dollar.csv_config,)
        else
            _t1923 = nothing
        end
        deconstruct_result1688 = _t1923
        if !isnothing(deconstruct_result1688)
            unwrapped1689 = deconstruct_result1688
            write(pp, "(export_csv_config_v2")
            indent_sexp!(pp)
            newline(pp)
            field1690 = unwrapped1689[1]
            pretty_export_csv_output_location(pp, field1690)
            newline(pp)
            field1691 = unwrapped1689[2]
            pretty_export_csv_source(pp, field1691)
            newline(pp)
            field1692 = unwrapped1689[3]
            pretty_csv_config(pp, field1692)
            dedent!(pp)
            write(pp, ")")
        else
            _dollar_dollar = msg
            if length(_dollar_dollar.data_columns) != 0
                _t1926 = deconstruct_export_csv_config(pp, _dollar_dollar)
                _t1925 = (_dollar_dollar.path, _dollar_dollar.data_columns, _t1926,)
            else
                _t1925 = nothing
            end
            deconstruct_result1683 = _t1925
            if !isnothing(deconstruct_result1683)
                unwrapped1684 = deconstruct_result1683
                write(pp, "(export_csv_config")
                indent_sexp!(pp)
                newline(pp)
                field1685 = unwrapped1684[1]
                pretty_export_csv_path(pp, field1685)
                newline(pp)
                field1686 = unwrapped1684[2]
                pretty_export_csv_columns_list(pp, field1686)
                newline(pp)
                field1687 = unwrapped1684[3]
                pretty_config_dict(pp, field1687)
                dedent!(pp)
                write(pp, ")")
            else
                throw(ParseError("No matching rule for export_csv_config"))
            end
        end
    end
    return nothing
end

function pretty_export_csv_output_location(pp::PrettyPrinter, msg::Tuple{String, String})
    flat1698 = try_flat(pp, msg, pretty_export_csv_output_location)
    if !isnothing(flat1698)
        write(pp, flat1698)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar[1] != ""
            _t1927 = _dollar_dollar[1]
        else
            _t1927 = nothing
        end
        deconstruct_result1696 = _t1927
        if !isnothing(deconstruct_result1696)
            unwrapped1697 = deconstruct_result1696
            write(pp, "(path")
            indent_sexp!(pp)
            newline(pp)
            write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped1697))
            dedent!(pp)
            write(pp, ")")
        else
            _dollar_dollar = msg
            if _dollar_dollar[2] != ""
                _t1928 = _dollar_dollar[2]
            else
                _t1928 = nothing
            end
            deconstruct_result1694 = _t1928
            if !isnothing(deconstruct_result1694)
                unwrapped1695 = deconstruct_result1694
                write(pp, "(transaction_output_name")
                indent_sexp!(pp)
                newline(pp)
                pretty_name(pp, unwrapped1695)
                dedent!(pp)
                write(pp, ")")
            else
                throw(ParseError("No matching rule for export_csv_output_location"))
            end
        end
    end
    return nothing
end

function pretty_export_csv_source(pp::PrettyPrinter, msg::Proto.ExportCSVSource)
    flat1705 = try_flat(pp, msg, pretty_export_csv_source)
    if !isnothing(flat1705)
        write(pp, flat1705)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("gnf_columns"))
            _t1929 = _get_oneof_field(_dollar_dollar, :gnf_columns).columns
        else
            _t1929 = nothing
        end
        deconstruct_result1701 = _t1929
        if !isnothing(deconstruct_result1701)
            unwrapped1702 = deconstruct_result1701
            write(pp, "(gnf_columns")
            indent_sexp!(pp)
            if !isempty(unwrapped1702)
                newline(pp)
                for (i1930, elem1703) in enumerate(unwrapped1702)
                    i1704 = i1930 - 1
                    if (i1704 > 0)
                        newline(pp)
                    end
                    pretty_export_csv_column(pp, elem1703)
                end
            end
            dedent!(pp)
            write(pp, ")")
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("table_def"))
                _t1931 = _get_oneof_field(_dollar_dollar, :table_def)
            else
                _t1931 = nothing
            end
            deconstruct_result1699 = _t1931
            if !isnothing(deconstruct_result1699)
                unwrapped1700 = deconstruct_result1699
                write(pp, "(table_def")
                indent_sexp!(pp)
                newline(pp)
                pretty_relation_id(pp, unwrapped1700)
                dedent!(pp)
                write(pp, ")")
            else
                throw(ParseError("No matching rule for export_csv_source"))
            end
        end
    end
    return nothing
end

function pretty_export_csv_column(pp::PrettyPrinter, msg::Proto.ExportCSVColumn)
    flat1710 = try_flat(pp, msg, pretty_export_csv_column)
    if !isnothing(flat1710)
        write(pp, flat1710)
        return nothing
    else
        _dollar_dollar = msg
        fields1706 = (_dollar_dollar.column_name, _dollar_dollar.column_data,)
        unwrapped_fields1707 = fields1706
        write(pp, "(column")
        indent_sexp!(pp)
        newline(pp)
        field1708 = unwrapped_fields1707[1]
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, field1708))
        newline(pp)
        field1709 = unwrapped_fields1707[2]
        pretty_relation_id(pp, field1709)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_export_csv_path(pp::PrettyPrinter, msg::String)
    flat1712 = try_flat(pp, msg, pretty_export_csv_path)
    if !isnothing(flat1712)
        write(pp, flat1712)
        return nothing
    else
        fields1711 = msg
        write(pp, "(path")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1711))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_export_csv_columns_list(pp::PrettyPrinter, msg::Vector{Proto.ExportCSVColumn})
    flat1716 = try_flat(pp, msg, pretty_export_csv_columns_list)
    if !isnothing(flat1716)
        write(pp, flat1716)
        return nothing
    else
        fields1713 = msg
        write(pp, "(columns")
        indent_sexp!(pp)
        if !isempty(fields1713)
            newline(pp)
            for (i1932, elem1714) in enumerate(fields1713)
                i1715 = i1932 - 1
                if (i1715 > 0)
                    newline(pp)
                end
                pretty_export_csv_column(pp, elem1714)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_export_iceberg_config(pp::PrettyPrinter, msg::Proto.ExportIcebergConfig)
    flat1725 = try_flat(pp, msg, pretty_export_iceberg_config)
    if !isnothing(flat1725)
        write(pp, flat1725)
        return nothing
    else
        _dollar_dollar = msg
        _t1933 = deconstruct_export_iceberg_config_optional(pp, _dollar_dollar)
        fields1717 = (_dollar_dollar.locator, _dollar_dollar.config, _dollar_dollar.table_def, sort([(k, v) for (k, v) in _dollar_dollar.table_properties]), _t1933,)
        unwrapped_fields1718 = fields1717
        write(pp, "(export_iceberg_config")
        indent_sexp!(pp)
        newline(pp)
        field1719 = unwrapped_fields1718[1]
        pretty_iceberg_locator(pp, field1719)
        newline(pp)
        field1720 = unwrapped_fields1718[2]
        pretty_iceberg_catalog_config(pp, field1720)
        newline(pp)
        field1721 = unwrapped_fields1718[3]
        pretty_export_iceberg_table_def(pp, field1721)
        newline(pp)
        field1722 = unwrapped_fields1718[4]
        pretty_iceberg_table_properties(pp, field1722)
        field1723 = unwrapped_fields1718[5]
        if !isnothing(field1723)
            newline(pp)
            opt_val1724 = field1723
            pretty_config_dict(pp, opt_val1724)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_export_iceberg_table_def(pp::PrettyPrinter, msg::Proto.RelationId)
    flat1727 = try_flat(pp, msg, pretty_export_iceberg_table_def)
    if !isnothing(flat1727)
        write(pp, flat1727)
        return nothing
    else
        fields1726 = msg
        write(pp, "(table_def")
        indent_sexp!(pp)
        newline(pp)
        pretty_relation_id(pp, fields1726)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_table_properties(pp::PrettyPrinter, msg::Vector{Tuple{String, String}})
    flat1731 = try_flat(pp, msg, pretty_iceberg_table_properties)
    if !isnothing(flat1731)
        write(pp, flat1731)
        return nothing
    else
        fields1728 = msg
        write(pp, "(table_properties")
        indent_sexp!(pp)
        if !isempty(fields1728)
            newline(pp)
            for (i1934, elem1729) in enumerate(fields1728)
                i1730 = i1934 - 1
                if (i1730 > 0)
                    newline(pp)
                end
                pretty_iceberg_property_entry(pp, elem1729)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end


# --- Auto-generated printers for uncovered proto types ---

function pretty_debug_info(pp::PrettyPrinter, msg::Proto.DebugInfo)
    write(pp, "(debug_info")
    indent_sexp!(pp)
    for (i1991, _rid) in enumerate(msg.ids)
        _idx = i1991 - 1
        newline(pp)
        write(pp, "(")
        _t1992 = Proto.UInt128Value(low=_rid.id_low, high=_rid.id_high)
        _pprint_dispatch(pp, _t1992)
        write(pp, " ")
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, msg.orig_names[_idx + 1]))
        write(pp, ")")
    end
    write(pp, ")")
    dedent!(pp)
    return nothing
end

function pretty_be_tree_config(pp::PrettyPrinter, msg::Proto.BeTreeConfig)
    write(pp, "(be_tree_config")
    indent_sexp!(pp)
    newline(pp)
    write(pp, ":epsilon ")
    write(pp, lowercase(string(msg.epsilon)))
    newline(pp)
    write(pp, ":max_pivots ")
    write(pp, string(msg.max_pivots))
    newline(pp)
    write(pp, ":max_deltas ")
    write(pp, string(msg.max_deltas))
    newline(pp)
    write(pp, ":max_leaf ")
    write(pp, string(msg.max_leaf))
    write(pp, ")")
    dedent!(pp)
    return nothing
end

function pretty_be_tree_locator(pp::PrettyPrinter, msg::Proto.BeTreeLocator)
    write(pp, "(be_tree_locator")
    indent_sexp!(pp)
    newline(pp)
    write(pp, ":element_count ")
    write(pp, string(msg.element_count))
    newline(pp)
    write(pp, ":tree_height ")
    write(pp, string(msg.tree_height))
    newline(pp)
    write(pp, ":location ")
    if _has_proto_field(msg, Symbol("root_pageid"))
        write(pp, "(:root_pageid ")
        _pprint_dispatch(pp, _get_oneof_field(msg, :root_pageid))
        write(pp, ")")
    else
        if _has_proto_field(msg, Symbol("inline_data"))
            write(pp, "(:inline_data ")
            write(pp, "0x" * bytes2hex(_get_oneof_field(msg, :inline_data)))
            write(pp, ")")
        else
            write(pp, "nothing")
        end
    end
    write(pp, ")")
    dedent!(pp)
    return nothing
end

function pretty_cdc_targets(pp::PrettyPrinter, msg::Proto.CDCTargets)
    write(pp, "(cdc_targets")
    indent_sexp!(pp)
    newline(pp)
    write(pp, ":inserts (")
    for (i1993, _elem) in enumerate(msg.inserts)
        _idx = i1993 - 1
        if (_idx > 0)
            write(pp, " ")
        end
        _pprint_dispatch(pp, _elem)
    end
    write(pp, ")")
    newline(pp)
    write(pp, ":deletes (")
    for (i1994, _elem) in enumerate(msg.deletes)
        _idx = i1994 - 1
        if (_idx > 0)
            write(pp, " ")
        end
        _pprint_dispatch(pp, _elem)
    end
    write(pp, "))")
    dedent!(pp)
    return nothing
end

function pretty_decimal_value(pp::PrettyPrinter, msg::Proto.DecimalValue)
    write(pp, format_decimal(pp, msg))
    return nothing
end

function pretty_functional_dependency(pp::PrettyPrinter, msg::Proto.FunctionalDependency)
    write(pp, "(functional_dependency")
    indent_sexp!(pp)
    newline(pp)
    write(pp, ":guard ")
    _pprint_dispatch(pp, msg.guard)
    newline(pp)
    write(pp, ":keys (")
    for (i1995, _elem) in enumerate(msg.keys)
        _idx = i1995 - 1
        if (_idx > 0)
            write(pp, " ")
        end
        _pprint_dispatch(pp, _elem)
    end
    write(pp, ")")
    newline(pp)
    write(pp, ":values (")
    for (i1996, _elem) in enumerate(msg.values)
        _idx = i1996 - 1
        if (_idx > 0)
            write(pp, " ")
        end
        _pprint_dispatch(pp, _elem)
    end
    write(pp, "))")
    dedent!(pp)
    return nothing
end

function pretty_int128_value(pp::PrettyPrinter, msg::Proto.Int128Value)
    write(pp, format_int128(pp, msg))
    return nothing
end

function pretty_missing_value(pp::PrettyPrinter, msg::Proto.MissingValue)
    write(pp, "missing")
    return nothing
end

function pretty_plain_targets(pp::PrettyPrinter, msg::Proto.PlainTargets)
    write(pp, "(plain_targets")
    indent_sexp!(pp)
    newline(pp)
    write(pp, ":targets (")
    for (i1997, _elem) in enumerate(msg.targets)
        _idx = i1997 - 1
        if (_idx > 0)
            write(pp, " ")
        end
        _pprint_dispatch(pp, _elem)
    end
    write(pp, "))")
    dedent!(pp)
    return nothing
end

function pretty_storage_integration(pp::PrettyPrinter, msg::Proto.StorageIntegration)
    write(pp, "(storage_integration")
    indent_sexp!(pp)
    newline(pp)
    write(pp, ":provider ")
    write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, msg.provider))
    newline(pp)
    write(pp, ":azure_sas_token ")
    write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, msg.azure_sas_token))
    newline(pp)
    write(pp, ":s3_region ")
    write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, msg.s3_region))
    newline(pp)
    write(pp, ":s3_access_key_id ")
    write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, msg.s3_access_key_id))
    newline(pp)
    write(pp, ":s3_secret_access_key ")
    write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, msg.s3_secret_access_key))
    write(pp, ")")
    dedent!(pp)
    return nothing
end

function pretty_u_int128_value(pp::PrettyPrinter, msg::Proto.UInt128Value)
    write(pp, format_uint128(pp, msg))
    return nothing
end

function pretty_export_csv_columns(pp::PrettyPrinter, msg::Proto.ExportCSVColumns)
    write(pp, "(export_csv_columns")
    indent_sexp!(pp)
    newline(pp)
    write(pp, ":columns (")
    for (i1998, _elem) in enumerate(msg.columns)
        _idx = i1998 - 1
        if (_idx > 0)
            write(pp, " ")
        end
        _pprint_dispatch(pp, _elem)
    end
    write(pp, "))")
    dedent!(pp)
    return nothing
end

function pretty_ivm_config(pp::PrettyPrinter, msg::Proto.IVMConfig)
    write(pp, "(ivm_config")
    indent_sexp!(pp)
    newline(pp)
    write(pp, ":level ")
    _pprint_dispatch(pp, msg.level)
    write(pp, ")")
    dedent!(pp)
    return nothing
end

function pretty_maintenance_level(pp::PrettyPrinter, x::Proto.MaintenanceLevel.T)
    if x == Proto.MaintenanceLevel.MAINTENANCE_LEVEL_UNSPECIFIED
        write(pp, "unspecified")
    else
        if x == Proto.MaintenanceLevel.MAINTENANCE_LEVEL_OFF
            write(pp, "off")
        else
            if x == Proto.MaintenanceLevel.MAINTENANCE_LEVEL_AUTO
                write(pp, "auto")
            else
                if x == Proto.MaintenanceLevel.MAINTENANCE_LEVEL_ALL
                    write(pp, "all")
                end
            end
        end
    end
    return nothing
end

# --- pprint dispatch (generated) ---
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Transaction) = pretty_transaction(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Configure) = pretty_configure(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Tuple{String, Proto.Value}}) = pretty_config_dict(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Tuple{String, Proto.Value}) = pretty_config_key_value(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Value) = pretty_value(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.DateValue) = pretty_raw_date(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.DateTimeValue) = pretty_raw_datetime(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Bool) = pretty_boolean_value(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Sync) = pretty_sync(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.FragmentId) = pretty_fragment_id(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Epoch) = pretty_epoch(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Proto.Write}) = pretty_epoch_writes(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Write) = pretty_write(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Define) = pretty_define(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Fragment) = pretty_fragment(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Declaration) = pretty_declaration(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Def) = pretty_def(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.RelationId) = pretty_relation_id(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Abstraction) = pretty_abstraction(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Tuple{Vector{Proto.Binding}, Vector{Proto.Binding}}) = pretty_bindings(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Binding) = pretty_binding(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.var"#Type") = pretty_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.UnspecifiedType) = pretty_unspecified_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.StringType) = pretty_string_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.IntType) = pretty_int_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.FloatType) = pretty_float_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.UInt128Type) = pretty_uint128_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Int128Type) = pretty_int128_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.DateType) = pretty_date_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.DateTimeType) = pretty_datetime_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.MissingType) = pretty_missing_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.DecimalType) = pretty_decimal_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.BooleanType) = pretty_boolean_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Int32Type) = pretty_int32_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Float32Type) = pretty_float32_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.UInt32Type) = pretty_uint32_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.FixedType) = pretty_fixed_type(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Proto.Binding}) = pretty_value_bindings(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Formula) = pretty_formula(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Conjunction) = pretty_conjunction(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Disjunction) = pretty_disjunction(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Exists) = pretty_exists(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Reduce) = pretty_reduce(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Proto.Term}) = pretty_terms(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Term) = pretty_term(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Var) = pretty_var(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Not) = pretty_not(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.FFI) = pretty_ffi(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::String) = pretty_name(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Proto.Abstraction}) = pretty_ffi_args(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Atom) = pretty_atom(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Pragma) = pretty_pragma(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Primitive) = pretty_primitive(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.RelTerm) = pretty_rel_term(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.RelAtom) = pretty_rel_atom(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Cast) = pretty_cast(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Proto.Attribute}) = pretty_attrs(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Attribute) = pretty_attribute(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Algorithm) = pretty_algorithm(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Script) = pretty_script(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Construct) = pretty_construct(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Loop) = pretty_loop(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Proto.Instruction}) = pretty_init(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Instruction) = pretty_instruction(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Assign) = pretty_assign(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Upsert) = pretty_upsert(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Tuple{Proto.Abstraction, Int64}) = pretty_abstraction_with_arity(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Break) = pretty_break(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.MonoidDef) = pretty_monoid_def(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Monoid) = pretty_monoid(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.OrMonoid) = pretty_or_monoid(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.MinMonoid) = pretty_min_monoid(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.MaxMonoid) = pretty_max_monoid(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.SumMonoid) = pretty_sum_monoid(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.MonusDef) = pretty_monus_def(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Constraint) = pretty_constraint(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Proto.Var}) = pretty_functional_dependency_keys(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Data) = pretty_data(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.EDB) = pretty_edb(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{String}) = pretty_edb_path(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Proto.var"#Type"}) = pretty_edb_types(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.BeTreeRelation) = pretty_betree_relation(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.BeTreeInfo) = pretty_betree_info(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.CSVData) = pretty_csv_data(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.CSVLocator) = pretty_csvlocator(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.CSVConfig) = pretty_csv_config(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Proto.GNFColumn}) = pretty_gnf_columns(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.GNFColumn) = pretty_gnf_column(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.TargetRelations) = pretty_target_relations(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Tuple{Vector{Proto.NamedColumn}, Bool}) = pretty_relation_keys(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.NamedColumn) = pretty_named_column(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Proto.TargetRelation}) = pretty_non_cdc_relations(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.TargetRelation) = pretty_target_relation(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.IcebergData) = pretty_iceberg_data(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.IcebergLocator) = pretty_iceberg_locator(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.IcebergCatalogConfig) = pretty_iceberg_catalog_config(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Tuple{String, String}}) = pretty_iceberg_properties(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Tuple{String, String}) = pretty_iceberg_property_entry(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Undefine) = pretty_undefine(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Context) = pretty_context(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Snapshot) = pretty_snapshot(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.SnapshotMapping) = pretty_snapshot_mapping(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Proto.Read}) = pretty_epoch_reads(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Read) = pretty_read(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Demand) = pretty_demand(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Output) = pretty_output(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.WhatIf) = pretty_what_if(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Abort) = pretty_abort(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Export) = pretty_export(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.ExportCSVConfig) = pretty_export_csv_config(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.ExportCSVSource) = pretty_export_csv_source(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.ExportCSVColumn) = pretty_export_csv_column(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Vector{Proto.ExportCSVColumn}) = pretty_export_csv_columns_list(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.ExportIcebergConfig) = pretty_export_iceberg_config(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.DebugInfo) = pretty_debug_info(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.BeTreeConfig) = pretty_be_tree_config(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.BeTreeLocator) = pretty_be_tree_locator(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.CDCTargets) = pretty_cdc_targets(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.DecimalValue) = pretty_decimal_value(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.FunctionalDependency) = pretty_functional_dependency(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.Int128Value) = pretty_int128_value(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.MissingValue) = pretty_missing_value(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.PlainTargets) = pretty_plain_targets(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.StorageIntegration) = pretty_storage_integration(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.UInt128Value) = pretty_u_int128_value(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.ExportCSVColumns) = pretty_export_csv_columns(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.IVMConfig) = pretty_ivm_config(pp, x)
_pprint_dispatch(pp::PrettyPrinter, x::Proto.MaintenanceLevel.T) = pretty_maintenance_level(pp, x)

# --- pprint API ---

struct LQPSyntaxWithDebug{T<:LQPSyntax}
    syntax::T
    debug_info::Proto.DebugInfo
end

function pprint(io::IO, x::LQPSyntax; max_width::Int=92, constant_formatter::ConstantFormatter=DEFAULT_CONSTANT_FORMATTER)
    pp = PrettyPrinter(max_width=max_width, constant_formatter=constant_formatter)
    _pprint_dispatch(pp, x)
    newline(pp)
    print(io, get_output(pp))
    return nothing
end

function pprint(io::IO, x::LQPSyntaxWithDebug; max_width::Int=92, constant_formatter::ConstantFormatter=DEFAULT_CONSTANT_FORMATTER)
    pp = PrettyPrinter(max_width=max_width, print_symbolic_relation_ids=false, constant_formatter=constant_formatter)
    di = x.debug_info
    for (rid, name) in zip(di.ids, di.orig_names)
        pp.debug_info[(rid.id_low, rid.id_high)] = name
    end
    _pprint_dispatch(pp, x.syntax)
    newline(pp)
    write_debug_info(pp)
    print(io, get_output(pp))
    return nothing
end

function pprint(io::IO, x::LQPFragmentId)
    print(io, String(copy(x.id)))
    return nothing
end

pprint(x; max_width::Int=92, constant_formatter::ConstantFormatter=DEFAULT_CONSTANT_FORMATTER) = pprint(stdout, x; max_width=max_width, constant_formatter=constant_formatter)

function pretty(msg::Proto.Transaction; max_width::Int=92, constant_formatter::ConstantFormatter=DEFAULT_CONSTANT_FORMATTER)::String
    pp = PrettyPrinter(max_width=max_width, constant_formatter=constant_formatter)
    pretty_transaction(pp, msg)
    newline(pp)
    return get_output(pp)
end

function pretty_debug(msg::Proto.Transaction; max_width::Int=92, constant_formatter::ConstantFormatter=DEFAULT_CONSTANT_FORMATTER)::String
    pp = PrettyPrinter(max_width=max_width, print_symbolic_relation_ids=false, constant_formatter=constant_formatter)
    pretty_transaction(pp, msg)
    newline(pp)
    write_debug_info(pp)
    return get_output(pp)
end

# Export ConstantFormatter types for user customization
export ConstantFormatter, DefaultConstantFormatter, DEFAULT_CONSTANT_FORMATTER
# Export format functions for users to extend
export format_decimal, format_int128, format_uint128, format_int, format_float, format_string, format_bool, format_int32, format_uint32, format_float32
# Export legacy format functions for backward compatibility
export format_float64, format_string_value
# Export pretty printing API
export pprint, pretty, pretty_debug
export PrettyPrinter
# Export internal helpers for testing
export indent_level, indent!, try_flat

end # module Pretty
