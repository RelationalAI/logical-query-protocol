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
        _t1944 = nothing
    end
    return nothing
end

function deconstruct_csv_data_columns_optional(pp::PrettyPrinter, msg::Proto.CSVData)::Union{Nothing, Vector{Proto.GNFColumn}}
    if _has_proto_field(msg, Symbol("relations"))
        return nothing
    else
        _t1945 = nothing
    end
    return msg.columns
end

function deconstruct_csv_data_relations_optional(pp::PrettyPrinter, msg::Proto.CSVData)::Union{Nothing, Proto.TargetRelations}
    if _has_proto_field(msg, Symbol("relations"))
        return msg.relations
    else
        _t1946 = nothing
    end
    return nothing
end

function deconstruct_export_csv_output_location(pp::PrettyPrinter, msg::Proto.ExportCSVConfig)::Tuple{String, String}
    return (msg.path, msg.transaction_output_name,)
end

function _make_value_int32(pp::PrettyPrinter, v::Int32)::Proto.Value
    _t1947 = Proto.Value(value=OneOf(:int32_value, v))
    return _t1947
end

function _make_value_int64(pp::PrettyPrinter, v::Int64)::Proto.Value
    _t1948 = Proto.Value(value=OneOf(:int_value, v))
    return _t1948
end

function _make_value_float64(pp::PrettyPrinter, v::Float64)::Proto.Value
    _t1949 = Proto.Value(value=OneOf(:float_value, v))
    return _t1949
end

function _make_value_string(pp::PrettyPrinter, v::String)::Proto.Value
    _t1950 = Proto.Value(value=OneOf(:string_value, v))
    return _t1950
end

function _make_value_boolean(pp::PrettyPrinter, v::Bool)::Proto.Value
    _t1951 = Proto.Value(value=OneOf(:boolean_value, v))
    return _t1951
end

function _make_value_uint128(pp::PrettyPrinter, v::Proto.UInt128Value)::Proto.Value
    _t1952 = Proto.Value(value=OneOf(:uint128_value, v))
    return _t1952
end

function deconstruct_configure(pp::PrettyPrinter, msg::Proto.Configure)::Vector{Tuple{String, Proto.Value}}
    result = Tuple{String, Proto.Value}[]
    if msg.ivm_config.level == Proto.MaintenanceLevel.MAINTENANCE_LEVEL_AUTO
        _t1953 = _make_value_string(pp, "auto")
        push!(result, ("ivm.maintenance_level", _t1953,))
    else
        if msg.ivm_config.level == Proto.MaintenanceLevel.MAINTENANCE_LEVEL_ALL
            _t1954 = _make_value_string(pp, "all")
            push!(result, ("ivm.maintenance_level", _t1954,))
        else
            if msg.ivm_config.level == Proto.MaintenanceLevel.MAINTENANCE_LEVEL_OFF
                _t1955 = _make_value_string(pp, "off")
                push!(result, ("ivm.maintenance_level", _t1955,))
            end
        end
    end
    _t1956 = _make_value_int64(pp, msg.semantics_version)
    push!(result, ("semantics_version", _t1956,))
    for pair in sort([(k, v) for (k, v) in msg.configuration_values])
        push!(result, pair)
    end
    return sort(result)
end

function deconstruct_csv_config(pp::PrettyPrinter, msg::Proto.CSVConfig)::Vector{Tuple{String, Proto.Value}}
    result = Tuple{String, Proto.Value}[]
    _t1957 = _make_value_int32(pp, msg.header_row)
    push!(result, ("csv_header_row", _t1957,))
    _t1958 = _make_value_int64(pp, msg.skip)
    push!(result, ("csv_skip", _t1958,))
    if msg.new_line != ""
        _t1959 = _make_value_string(pp, msg.new_line)
        push!(result, ("csv_new_line", _t1959,))
    end
    _t1960 = _make_value_string(pp, msg.delimiter)
    push!(result, ("csv_delimiter", _t1960,))
    _t1961 = _make_value_string(pp, msg.quotechar)
    push!(result, ("csv_quotechar", _t1961,))
    _t1962 = _make_value_string(pp, msg.escapechar)
    push!(result, ("csv_escapechar", _t1962,))
    if msg.comment != ""
        _t1963 = _make_value_string(pp, msg.comment)
        push!(result, ("csv_comment", _t1963,))
    end
    for missing_string in msg.missing_strings
        _t1964 = _make_value_string(pp, missing_string)
        push!(result, ("csv_missing_strings", _t1964,))
    end
    _t1965 = _make_value_string(pp, msg.decimal_separator)
    push!(result, ("csv_decimal_separator", _t1965,))
    _t1966 = _make_value_string(pp, msg.encoding)
    push!(result, ("csv_encoding", _t1966,))
    _t1967 = _make_value_string(pp, msg.compression)
    push!(result, ("csv_compression", _t1967,))
    if msg.partition_size_mb != 0
        _t1968 = _make_value_int64(pp, msg.partition_size_mb)
        push!(result, ("csv_partition_size_mb", _t1968,))
    end
    return sort(result)
end

function deconstruct_csv_storage_integration_optional(pp::PrettyPrinter, msg::Proto.CSVConfig)::Union{Nothing, Vector{Tuple{String, Proto.Value}}}
    if !_has_proto_field(msg, Symbol("storage_integration"))
        return nothing
    else
        _t1969 = nothing
    end
    si = msg.storage_integration
    result = Tuple{String, Proto.Value}[]
    if si.provider != ""
        _t1970 = _make_value_string(pp, si.provider)
        push!(result, ("provider", _t1970,))
    end
    if si.azure_sas_token != ""
        _t1971 = _make_value_string(pp, "***")
        push!(result, ("azure_sas_token", _t1971,))
    end
    if si.s3_region != ""
        _t1972 = _make_value_string(pp, si.s3_region)
        push!(result, ("s3_region", _t1972,))
    end
    if si.s3_access_key_id != ""
        _t1973 = _make_value_string(pp, "***")
        push!(result, ("s3_access_key_id", _t1973,))
    end
    if si.s3_secret_access_key != ""
        _t1974 = _make_value_string(pp, "***")
        push!(result, ("s3_secret_access_key", _t1974,))
    end
    return sort(result)
end

function deconstruct_betree_info_config(pp::PrettyPrinter, msg::Proto.BeTreeInfo)::Vector{Tuple{String, Proto.Value}}
    result = Tuple{String, Proto.Value}[]
    _t1975 = _make_value_float64(pp, msg.storage_config.epsilon)
    push!(result, ("betree_config_epsilon", _t1975,))
    _t1976 = _make_value_int64(pp, msg.storage_config.max_pivots)
    push!(result, ("betree_config_max_pivots", _t1976,))
    _t1977 = _make_value_int64(pp, msg.storage_config.max_deltas)
    push!(result, ("betree_config_max_deltas", _t1977,))
    _t1978 = _make_value_int64(pp, msg.storage_config.max_leaf)
    push!(result, ("betree_config_max_leaf", _t1978,))
    if _has_proto_field(msg.relation_locator, Symbol("root_pageid"))
        if !isnothing(_get_oneof_field(msg.relation_locator, :root_pageid))
            _t1979 = _make_value_uint128(pp, _get_oneof_field(msg.relation_locator, :root_pageid))
            push!(result, ("betree_locator_root_pageid", _t1979,))
        end
    end
    if _has_proto_field(msg.relation_locator, Symbol("inline_data"))
        if !isnothing(_get_oneof_field(msg.relation_locator, :inline_data))
            _t1980 = _make_value_string(pp, String(copy(_get_oneof_field(msg.relation_locator, :inline_data))))
            push!(result, ("betree_locator_inline_data", _t1980,))
        end
    end
    _t1981 = _make_value_int64(pp, msg.relation_locator.element_count)
    push!(result, ("betree_locator_element_count", _t1981,))
    _t1982 = _make_value_int64(pp, msg.relation_locator.tree_height)
    push!(result, ("betree_locator_tree_height", _t1982,))
    return sort(result)
end

function deconstruct_export_csv_config(pp::PrettyPrinter, msg::Proto.ExportCSVConfig)::Vector{Tuple{String, Proto.Value}}
    result = Tuple{String, Proto.Value}[]
    if !isnothing(msg.partition_size)
        _t1983 = _make_value_int64(pp, msg.partition_size)
        push!(result, ("partition_size", _t1983,))
    end
    if !isnothing(msg.compression)
        _t1984 = _make_value_string(pp, msg.compression)
        push!(result, ("compression", _t1984,))
    end
    if !isnothing(msg.syntax_header_row)
        _t1985 = _make_value_boolean(pp, msg.syntax_header_row)
        push!(result, ("syntax_header_row", _t1985,))
    end
    if !isnothing(msg.syntax_missing_string)
        _t1986 = _make_value_string(pp, msg.syntax_missing_string)
        push!(result, ("syntax_missing_string", _t1986,))
    end
    if !isnothing(msg.syntax_delim)
        _t1987 = _make_value_string(pp, msg.syntax_delim)
        push!(result, ("syntax_delim", _t1987,))
    end
    if !isnothing(msg.syntax_quotechar)
        _t1988 = _make_value_string(pp, msg.syntax_quotechar)
        push!(result, ("syntax_quotechar", _t1988,))
    end
    if !isnothing(msg.syntax_escapechar)
        _t1989 = _make_value_string(pp, msg.syntax_escapechar)
        push!(result, ("syntax_escapechar", _t1989,))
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
        _t1990 = nothing
    end
    return nothing
end

function deconstruct_iceberg_data_columns_optional(pp::PrettyPrinter, msg::Proto.IcebergData)::Union{Nothing, Vector{Proto.GNFColumn}}
    if _has_proto_field(msg, Symbol("relations"))
        return nothing
    else
        _t1991 = nothing
    end
    return msg.columns
end

function deconstruct_iceberg_data_relations_optional(pp::PrettyPrinter, msg::Proto.IcebergData)::Union{Nothing, Proto.TargetRelations}
    if _has_proto_field(msg, Symbol("relations"))
        return msg.relations
    else
        _t1992 = nothing
    end
    return nothing
end

function deconstruct_iceberg_data_from_snapshot_optional(pp::PrettyPrinter, msg::Proto.IcebergData)::Union{Nothing, String}
    if msg.from_snapshot != ""
        return msg.from_snapshot
    else
        _t1993 = nothing
    end
    return nothing
end

function deconstruct_iceberg_data_to_snapshot_optional(pp::PrettyPrinter, msg::Proto.IcebergData)::Union{Nothing, String}
    if msg.to_snapshot != ""
        return msg.to_snapshot
    else
        _t1994 = nothing
    end
    return nothing
end

function deconstruct_export_iceberg_config_optional(pp::PrettyPrinter, msg::Proto.ExportIcebergConfig)::Union{Nothing, Vector{Tuple{String, Proto.Value}}}
    result = Tuple{String, Proto.Value}[]
    if msg.prefix != ""
        _t1995 = _make_value_string(pp, msg.prefix)
        push!(result, ("prefix", _t1995,))
    end
    if msg.target_file_size_bytes != 0
        _t1996 = _make_value_int64(pp, msg.target_file_size_bytes)
        push!(result, ("target_file_size_bytes", _t1996,))
    end
    if msg.compression != ""
        _t1997 = _make_value_string(pp, msg.compression)
        push!(result, ("compression", _t1997,))
    end
    if length(result) == 0
        return nothing
    else
        _t1998 = nothing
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
        _t1999 = nothing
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
    flat879 = try_flat(pp, msg, pretty_transaction)
    if !isnothing(flat879)
        write(pp, flat879)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("configure"))
            _t1740 = _dollar_dollar.configure
        else
            _t1740 = nothing
        end
        if _has_proto_field(_dollar_dollar, Symbol("sync"))
            _t1741 = _dollar_dollar.sync
        else
            _t1741 = nothing
        end
        fields870 = (_t1740, _t1741, _dollar_dollar.epochs,)
        unwrapped_fields871 = fields870
        write(pp, "(transaction")
        indent_sexp!(pp)
        field872 = unwrapped_fields871[1]
        if !isnothing(field872)
            newline(pp)
            opt_val873 = field872
            pretty_configure(pp, opt_val873)
        end
        field874 = unwrapped_fields871[2]
        if !isnothing(field874)
            newline(pp)
            opt_val875 = field874
            pretty_sync(pp, opt_val875)
        end
        field876 = unwrapped_fields871[3]
        if !isempty(field876)
            newline(pp)
            for (i1742, elem877) in enumerate(field876)
                i878 = i1742 - 1
                if (i878 > 0)
                    newline(pp)
                end
                pretty_epoch(pp, elem877)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_configure(pp::PrettyPrinter, msg::Proto.Configure)
    flat882 = try_flat(pp, msg, pretty_configure)
    if !isnothing(flat882)
        write(pp, flat882)
        return nothing
    else
        _dollar_dollar = msg
        _t1743 = deconstruct_configure(pp, _dollar_dollar)
        fields880 = _t1743
        unwrapped_fields881 = fields880
        write(pp, "(configure")
        indent_sexp!(pp)
        newline(pp)
        pretty_config_dict(pp, unwrapped_fields881)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_config_dict(pp::PrettyPrinter, msg::Vector{Tuple{String, Proto.Value}})
    flat886 = try_flat(pp, msg, pretty_config_dict)
    if !isnothing(flat886)
        write(pp, flat886)
        return nothing
    else
        fields883 = msg
        write(pp, "{")
        indent!(pp)
        if !isempty(fields883)
            newline(pp)
            for (i1744, elem884) in enumerate(fields883)
                i885 = i1744 - 1
                if (i885 > 0)
                    newline(pp)
                end
                pretty_config_key_value(pp, elem884)
            end
        end
        dedent!(pp)
        write(pp, "}")
    end
    return nothing
end

function pretty_config_key_value(pp::PrettyPrinter, msg::Tuple{String, Proto.Value})
    flat891 = try_flat(pp, msg, pretty_config_key_value)
    if !isnothing(flat891)
        write(pp, flat891)
        return nothing
    else
        _dollar_dollar = msg
        fields887 = (_dollar_dollar[1], _dollar_dollar[2],)
        unwrapped_fields888 = fields887
        write(pp, ":")
        field889 = unwrapped_fields888[1]
        write(pp, field889)
        write(pp, " ")
        field890 = unwrapped_fields888[2]
        pretty_raw_value(pp, field890)
    end
    return nothing
end

function pretty_raw_value(pp::PrettyPrinter, msg::Proto.Value)
    flat917 = try_flat(pp, msg, pretty_raw_value)
    if !isnothing(flat917)
        write(pp, flat917)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("date_value"))
            _t1745 = _get_oneof_field(_dollar_dollar, :date_value)
        else
            _t1745 = nothing
        end
        deconstruct_result915 = _t1745
        if !isnothing(deconstruct_result915)
            unwrapped916 = deconstruct_result915
            pretty_raw_date(pp, unwrapped916)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("datetime_value"))
                _t1746 = _get_oneof_field(_dollar_dollar, :datetime_value)
            else
                _t1746 = nothing
            end
            deconstruct_result913 = _t1746
            if !isnothing(deconstruct_result913)
                unwrapped914 = deconstruct_result913
                pretty_raw_datetime(pp, unwrapped914)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("string_value"))
                    _t1747 = _get_oneof_field(_dollar_dollar, :string_value)
                else
                    _t1747 = nothing
                end
                deconstruct_result911 = _t1747
                if !isnothing(deconstruct_result911)
                    unwrapped912 = deconstruct_result911
                    write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped912))
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("int32_value"))
                        _t1748 = _get_oneof_field(_dollar_dollar, :int32_value)
                    else
                        _t1748 = nothing
                    end
                    deconstruct_result909 = _t1748
                    if !isnothing(deconstruct_result909)
                        unwrapped910 = deconstruct_result909
                        write(pp, (string(Int64(unwrapped910)) * "i32"))
                    else
                        _dollar_dollar = msg
                        if _has_proto_field(_dollar_dollar, Symbol("int_value"))
                            _t1749 = _get_oneof_field(_dollar_dollar, :int_value)
                        else
                            _t1749 = nothing
                        end
                        deconstruct_result907 = _t1749
                        if !isnothing(deconstruct_result907)
                            unwrapped908 = deconstruct_result907
                            write(pp, string(unwrapped908))
                        else
                            _dollar_dollar = msg
                            if _has_proto_field(_dollar_dollar, Symbol("float32_value"))
                                _t1750 = _get_oneof_field(_dollar_dollar, :float32_value)
                            else
                                _t1750 = nothing
                            end
                            deconstruct_result905 = _t1750
                            if !isnothing(deconstruct_result905)
                                unwrapped906 = deconstruct_result905
                                write(pp, format_float32_literal(unwrapped906))
                            else
                                _dollar_dollar = msg
                                if _has_proto_field(_dollar_dollar, Symbol("float_value"))
                                    _t1751 = _get_oneof_field(_dollar_dollar, :float_value)
                                else
                                    _t1751 = nothing
                                end
                                deconstruct_result903 = _t1751
                                if !isnothing(deconstruct_result903)
                                    unwrapped904 = deconstruct_result903
                                    write(pp, lowercase(string(unwrapped904)))
                                else
                                    _dollar_dollar = msg
                                    if _has_proto_field(_dollar_dollar, Symbol("uint32_value"))
                                        _t1752 = _get_oneof_field(_dollar_dollar, :uint32_value)
                                    else
                                        _t1752 = nothing
                                    end
                                    deconstruct_result901 = _t1752
                                    if !isnothing(deconstruct_result901)
                                        unwrapped902 = deconstruct_result901
                                        write(pp, (string(Int64(unwrapped902)) * "u32"))
                                    else
                                        _dollar_dollar = msg
                                        if _has_proto_field(_dollar_dollar, Symbol("uint128_value"))
                                            _t1753 = _get_oneof_field(_dollar_dollar, :uint128_value)
                                        else
                                            _t1753 = nothing
                                        end
                                        deconstruct_result899 = _t1753
                                        if !isnothing(deconstruct_result899)
                                            unwrapped900 = deconstruct_result899
                                            write(pp, format_uint128(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped900))
                                        else
                                            _dollar_dollar = msg
                                            if _has_proto_field(_dollar_dollar, Symbol("int128_value"))
                                                _t1754 = _get_oneof_field(_dollar_dollar, :int128_value)
                                            else
                                                _t1754 = nothing
                                            end
                                            deconstruct_result897 = _t1754
                                            if !isnothing(deconstruct_result897)
                                                unwrapped898 = deconstruct_result897
                                                write(pp, format_int128(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped898))
                                            else
                                                _dollar_dollar = msg
                                                if _has_proto_field(_dollar_dollar, Symbol("decimal_value"))
                                                    _t1755 = _get_oneof_field(_dollar_dollar, :decimal_value)
                                                else
                                                    _t1755 = nothing
                                                end
                                                deconstruct_result895 = _t1755
                                                if !isnothing(deconstruct_result895)
                                                    unwrapped896 = deconstruct_result895
                                                    write(pp, format_decimal(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped896))
                                                else
                                                    _dollar_dollar = msg
                                                    if _has_proto_field(_dollar_dollar, Symbol("boolean_value"))
                                                        _t1756 = _get_oneof_field(_dollar_dollar, :boolean_value)
                                                    else
                                                        _t1756 = nothing
                                                    end
                                                    deconstruct_result893 = _t1756
                                                    if !isnothing(deconstruct_result893)
                                                        unwrapped894 = deconstruct_result893
                                                        pretty_boolean_value(pp, unwrapped894)
                                                    else
                                                        fields892 = msg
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
    flat923 = try_flat(pp, msg, pretty_raw_date)
    if !isnothing(flat923)
        write(pp, flat923)
        return nothing
    else
        _dollar_dollar = msg
        fields918 = (Int64(_dollar_dollar.year), Int64(_dollar_dollar.month), Int64(_dollar_dollar.day),)
        unwrapped_fields919 = fields918
        write(pp, "(date")
        indent_sexp!(pp)
        newline(pp)
        field920 = unwrapped_fields919[1]
        write(pp, string(field920))
        newline(pp)
        field921 = unwrapped_fields919[2]
        write(pp, string(field921))
        newline(pp)
        field922 = unwrapped_fields919[3]
        write(pp, string(field922))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_raw_datetime(pp::PrettyPrinter, msg::Proto.DateTimeValue)
    flat934 = try_flat(pp, msg, pretty_raw_datetime)
    if !isnothing(flat934)
        write(pp, flat934)
        return nothing
    else
        _dollar_dollar = msg
        fields924 = (Int64(_dollar_dollar.year), Int64(_dollar_dollar.month), Int64(_dollar_dollar.day), Int64(_dollar_dollar.hour), Int64(_dollar_dollar.minute), Int64(_dollar_dollar.second), Int64(_dollar_dollar.microsecond),)
        unwrapped_fields925 = fields924
        write(pp, "(datetime")
        indent_sexp!(pp)
        newline(pp)
        field926 = unwrapped_fields925[1]
        write(pp, string(field926))
        newline(pp)
        field927 = unwrapped_fields925[2]
        write(pp, string(field927))
        newline(pp)
        field928 = unwrapped_fields925[3]
        write(pp, string(field928))
        newline(pp)
        field929 = unwrapped_fields925[4]
        write(pp, string(field929))
        newline(pp)
        field930 = unwrapped_fields925[5]
        write(pp, string(field930))
        newline(pp)
        field931 = unwrapped_fields925[6]
        write(pp, string(field931))
        field932 = unwrapped_fields925[7]
        if !isnothing(field932)
            newline(pp)
            opt_val933 = field932
            write(pp, string(opt_val933))
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_boolean_value(pp::PrettyPrinter, msg::Bool)
    _dollar_dollar = msg
    if _dollar_dollar
        _t1757 = ()
    else
        _t1757 = nothing
    end
    deconstruct_result937 = _t1757
    if !isnothing(deconstruct_result937)
        unwrapped938 = deconstruct_result937
        write(pp, "true")
    else
        _dollar_dollar = msg
        if !_dollar_dollar
            _t1758 = ()
        else
            _t1758 = nothing
        end
        deconstruct_result935 = _t1758
        if !isnothing(deconstruct_result935)
            unwrapped936 = deconstruct_result935
            write(pp, "false")
        else
            throw(ParseError("No matching rule for boolean_value"))
        end
    end
    return nothing
end

function pretty_sync(pp::PrettyPrinter, msg::Proto.Sync)
    flat943 = try_flat(pp, msg, pretty_sync)
    if !isnothing(flat943)
        write(pp, flat943)
        return nothing
    else
        _dollar_dollar = msg
        fields939 = _dollar_dollar.fragments
        unwrapped_fields940 = fields939
        write(pp, "(sync")
        indent_sexp!(pp)
        if !isempty(unwrapped_fields940)
            newline(pp)
            for (i1759, elem941) in enumerate(unwrapped_fields940)
                i942 = i1759 - 1
                if (i942 > 0)
                    newline(pp)
                end
                pretty_fragment_id(pp, elem941)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_fragment_id(pp::PrettyPrinter, msg::Proto.FragmentId)
    flat946 = try_flat(pp, msg, pretty_fragment_id)
    if !isnothing(flat946)
        write(pp, flat946)
        return nothing
    else
        _dollar_dollar = msg
        fields944 = fragment_id_to_string(pp, _dollar_dollar)
        unwrapped_fields945 = fields944
        write(pp, ":")
        write(pp, unwrapped_fields945)
    end
    return nothing
end

function pretty_epoch(pp::PrettyPrinter, msg::Proto.Epoch)
    flat953 = try_flat(pp, msg, pretty_epoch)
    if !isnothing(flat953)
        write(pp, flat953)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.writes)
            _t1760 = _dollar_dollar.writes
        else
            _t1760 = nothing
        end
        if !isempty(_dollar_dollar.reads)
            _t1761 = _dollar_dollar.reads
        else
            _t1761 = nothing
        end
        fields947 = (_t1760, _t1761,)
        unwrapped_fields948 = fields947
        write(pp, "(epoch")
        indent_sexp!(pp)
        field949 = unwrapped_fields948[1]
        if !isnothing(field949)
            newline(pp)
            opt_val950 = field949
            pretty_epoch_writes(pp, opt_val950)
        end
        field951 = unwrapped_fields948[2]
        if !isnothing(field951)
            newline(pp)
            opt_val952 = field951
            pretty_epoch_reads(pp, opt_val952)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_epoch_writes(pp::PrettyPrinter, msg::Vector{Proto.Write})
    flat957 = try_flat(pp, msg, pretty_epoch_writes)
    if !isnothing(flat957)
        write(pp, flat957)
        return nothing
    else
        fields954 = msg
        write(pp, "(writes")
        indent_sexp!(pp)
        if !isempty(fields954)
            newline(pp)
            for (i1762, elem955) in enumerate(fields954)
                i956 = i1762 - 1
                if (i956 > 0)
                    newline(pp)
                end
                pretty_write(pp, elem955)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_write(pp::PrettyPrinter, msg::Proto.Write)
    flat966 = try_flat(pp, msg, pretty_write)
    if !isnothing(flat966)
        write(pp, flat966)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("define"))
            _t1763 = _get_oneof_field(_dollar_dollar, :define)
        else
            _t1763 = nothing
        end
        deconstruct_result964 = _t1763
        if !isnothing(deconstruct_result964)
            unwrapped965 = deconstruct_result964
            pretty_define(pp, unwrapped965)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("undefine"))
                _t1764 = _get_oneof_field(_dollar_dollar, :undefine)
            else
                _t1764 = nothing
            end
            deconstruct_result962 = _t1764
            if !isnothing(deconstruct_result962)
                unwrapped963 = deconstruct_result962
                pretty_undefine(pp, unwrapped963)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("context"))
                    _t1765 = _get_oneof_field(_dollar_dollar, :context)
                else
                    _t1765 = nothing
                end
                deconstruct_result960 = _t1765
                if !isnothing(deconstruct_result960)
                    unwrapped961 = deconstruct_result960
                    pretty_context(pp, unwrapped961)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("snapshot"))
                        _t1766 = _get_oneof_field(_dollar_dollar, :snapshot)
                    else
                        _t1766 = nothing
                    end
                    deconstruct_result958 = _t1766
                    if !isnothing(deconstruct_result958)
                        unwrapped959 = deconstruct_result958
                        pretty_snapshot(pp, unwrapped959)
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
    flat969 = try_flat(pp, msg, pretty_define)
    if !isnothing(flat969)
        write(pp, flat969)
        return nothing
    else
        _dollar_dollar = msg
        fields967 = _dollar_dollar.fragment
        unwrapped_fields968 = fields967
        write(pp, "(define")
        indent_sexp!(pp)
        newline(pp)
        pretty_fragment(pp, unwrapped_fields968)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_fragment(pp::PrettyPrinter, msg::Proto.Fragment)
    flat976 = try_flat(pp, msg, pretty_fragment)
    if !isnothing(flat976)
        write(pp, flat976)
        return nothing
    else
        _dollar_dollar = msg
        start_pretty_fragment(pp, _dollar_dollar)
        fields970 = (_dollar_dollar.id, _dollar_dollar.declarations,)
        unwrapped_fields971 = fields970
        write(pp, "(fragment")
        indent_sexp!(pp)
        newline(pp)
        field972 = unwrapped_fields971[1]
        pretty_new_fragment_id(pp, field972)
        field973 = unwrapped_fields971[2]
        if !isempty(field973)
            newline(pp)
            for (i1767, elem974) in enumerate(field973)
                i975 = i1767 - 1
                if (i975 > 0)
                    newline(pp)
                end
                pretty_declaration(pp, elem974)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_new_fragment_id(pp::PrettyPrinter, msg::Proto.FragmentId)
    flat978 = try_flat(pp, msg, pretty_new_fragment_id)
    if !isnothing(flat978)
        write(pp, flat978)
        return nothing
    else
        fields977 = msg
        pretty_fragment_id(pp, fields977)
    end
    return nothing
end

function pretty_declaration(pp::PrettyPrinter, msg::Proto.Declaration)
    flat987 = try_flat(pp, msg, pretty_declaration)
    if !isnothing(flat987)
        write(pp, flat987)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("def"))
            _t1768 = _get_oneof_field(_dollar_dollar, :def)
        else
            _t1768 = nothing
        end
        deconstruct_result985 = _t1768
        if !isnothing(deconstruct_result985)
            unwrapped986 = deconstruct_result985
            pretty_def(pp, unwrapped986)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("algorithm"))
                _t1769 = _get_oneof_field(_dollar_dollar, :algorithm)
            else
                _t1769 = nothing
            end
            deconstruct_result983 = _t1769
            if !isnothing(deconstruct_result983)
                unwrapped984 = deconstruct_result983
                pretty_algorithm(pp, unwrapped984)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("constraint"))
                    _t1770 = _get_oneof_field(_dollar_dollar, :constraint)
                else
                    _t1770 = nothing
                end
                deconstruct_result981 = _t1770
                if !isnothing(deconstruct_result981)
                    unwrapped982 = deconstruct_result981
                    pretty_constraint(pp, unwrapped982)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("data"))
                        _t1771 = _get_oneof_field(_dollar_dollar, :data)
                    else
                        _t1771 = nothing
                    end
                    deconstruct_result979 = _t1771
                    if !isnothing(deconstruct_result979)
                        unwrapped980 = deconstruct_result979
                        pretty_data(pp, unwrapped980)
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
    flat994 = try_flat(pp, msg, pretty_def)
    if !isnothing(flat994)
        write(pp, flat994)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1772 = _dollar_dollar.attrs
        else
            _t1772 = nothing
        end
        fields988 = (_dollar_dollar.name, _dollar_dollar.body, _t1772,)
        unwrapped_fields989 = fields988
        write(pp, "(def")
        indent_sexp!(pp)
        newline(pp)
        field990 = unwrapped_fields989[1]
        pretty_relation_id(pp, field990)
        newline(pp)
        field991 = unwrapped_fields989[2]
        pretty_abstraction(pp, field991)
        field992 = unwrapped_fields989[3]
        if !isnothing(field992)
            newline(pp)
            opt_val993 = field992
            pretty_attrs(pp, opt_val993)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_relation_id(pp::PrettyPrinter, msg::Proto.RelationId)
    flat999 = try_flat(pp, msg, pretty_relation_id)
    if !isnothing(flat999)
        write(pp, flat999)
        return nothing
    else
        _dollar_dollar = msg
        if !isnothing(relation_id_to_string(pp, _dollar_dollar))
            _t1774 = deconstruct_relation_id_string(pp, _dollar_dollar)
            _t1773 = _t1774
        else
            _t1773 = nothing
        end
        deconstruct_result997 = _t1773
        if !isnothing(deconstruct_result997)
            unwrapped998 = deconstruct_result997
            write(pp, ":")
            write(pp, unwrapped998)
        else
            _dollar_dollar = msg
            _t1775 = deconstruct_relation_id_uint128(pp, _dollar_dollar)
            deconstruct_result995 = _t1775
            if !isnothing(deconstruct_result995)
                unwrapped996 = deconstruct_result995
                write(pp, format_uint128(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped996))
            else
                throw(ParseError("No matching rule for relation_id"))
            end
        end
    end
    return nothing
end

function pretty_abstraction(pp::PrettyPrinter, msg::Proto.Abstraction)
    flat1004 = try_flat(pp, msg, pretty_abstraction)
    if !isnothing(flat1004)
        write(pp, flat1004)
        return nothing
    else
        _dollar_dollar = msg
        _t1776 = deconstruct_bindings(pp, _dollar_dollar)
        fields1000 = (_t1776, _dollar_dollar.value,)
        unwrapped_fields1001 = fields1000
        write(pp, "(")
        indent!(pp)
        field1002 = unwrapped_fields1001[1]
        pretty_bindings(pp, field1002)
        newline(pp)
        field1003 = unwrapped_fields1001[2]
        pretty_formula(pp, field1003)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_bindings(pp::PrettyPrinter, msg::Tuple{Vector{Proto.Binding}, Vector{Proto.Binding}})
    flat1012 = try_flat(pp, msg, pretty_bindings)
    if !isnothing(flat1012)
        write(pp, flat1012)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar[2])
            _t1777 = _dollar_dollar[2]
        else
            _t1777 = nothing
        end
        fields1005 = (_dollar_dollar[1], _t1777,)
        unwrapped_fields1006 = fields1005
        write(pp, "[")
        indent!(pp)
        field1007 = unwrapped_fields1006[1]
        for (i1778, elem1008) in enumerate(field1007)
            i1009 = i1778 - 1
            if (i1009 > 0)
                newline(pp)
            end
            pretty_binding(pp, elem1008)
        end
        field1010 = unwrapped_fields1006[2]
        if !isnothing(field1010)
            newline(pp)
            opt_val1011 = field1010
            pretty_value_bindings(pp, opt_val1011)
        end
        dedent!(pp)
        write(pp, "]")
    end
    return nothing
end

function pretty_binding(pp::PrettyPrinter, msg::Proto.Binding)
    flat1017 = try_flat(pp, msg, pretty_binding)
    if !isnothing(flat1017)
        write(pp, flat1017)
        return nothing
    else
        _dollar_dollar = msg
        fields1013 = (_dollar_dollar.var.name, _dollar_dollar.var"#type",)
        unwrapped_fields1014 = fields1013
        field1015 = unwrapped_fields1014[1]
        write(pp, field1015)
        write(pp, "::")
        field1016 = unwrapped_fields1014[2]
        pretty_type(pp, field1016)
    end
    return nothing
end

function pretty_type(pp::PrettyPrinter, msg::Proto.var"#Type")
    flat1048 = try_flat(pp, msg, pretty_type)
    if !isnothing(flat1048)
        write(pp, flat1048)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("unspecified_type"))
            _t1779 = _get_oneof_field(_dollar_dollar, :unspecified_type)
        else
            _t1779 = nothing
        end
        deconstruct_result1046 = _t1779
        if !isnothing(deconstruct_result1046)
            unwrapped1047 = deconstruct_result1046
            pretty_unspecified_type(pp, unwrapped1047)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("string_type"))
                _t1780 = _get_oneof_field(_dollar_dollar, :string_type)
            else
                _t1780 = nothing
            end
            deconstruct_result1044 = _t1780
            if !isnothing(deconstruct_result1044)
                unwrapped1045 = deconstruct_result1044
                pretty_string_type(pp, unwrapped1045)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("int_type"))
                    _t1781 = _get_oneof_field(_dollar_dollar, :int_type)
                else
                    _t1781 = nothing
                end
                deconstruct_result1042 = _t1781
                if !isnothing(deconstruct_result1042)
                    unwrapped1043 = deconstruct_result1042
                    pretty_int_type(pp, unwrapped1043)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("float_type"))
                        _t1782 = _get_oneof_field(_dollar_dollar, :float_type)
                    else
                        _t1782 = nothing
                    end
                    deconstruct_result1040 = _t1782
                    if !isnothing(deconstruct_result1040)
                        unwrapped1041 = deconstruct_result1040
                        pretty_float_type(pp, unwrapped1041)
                    else
                        _dollar_dollar = msg
                        if _has_proto_field(_dollar_dollar, Symbol("uint128_type"))
                            _t1783 = _get_oneof_field(_dollar_dollar, :uint128_type)
                        else
                            _t1783 = nothing
                        end
                        deconstruct_result1038 = _t1783
                        if !isnothing(deconstruct_result1038)
                            unwrapped1039 = deconstruct_result1038
                            pretty_uint128_type(pp, unwrapped1039)
                        else
                            _dollar_dollar = msg
                            if _has_proto_field(_dollar_dollar, Symbol("int128_type"))
                                _t1784 = _get_oneof_field(_dollar_dollar, :int128_type)
                            else
                                _t1784 = nothing
                            end
                            deconstruct_result1036 = _t1784
                            if !isnothing(deconstruct_result1036)
                                unwrapped1037 = deconstruct_result1036
                                pretty_int128_type(pp, unwrapped1037)
                            else
                                _dollar_dollar = msg
                                if _has_proto_field(_dollar_dollar, Symbol("date_type"))
                                    _t1785 = _get_oneof_field(_dollar_dollar, :date_type)
                                else
                                    _t1785 = nothing
                                end
                                deconstruct_result1034 = _t1785
                                if !isnothing(deconstruct_result1034)
                                    unwrapped1035 = deconstruct_result1034
                                    pretty_date_type(pp, unwrapped1035)
                                else
                                    _dollar_dollar = msg
                                    if _has_proto_field(_dollar_dollar, Symbol("datetime_type"))
                                        _t1786 = _get_oneof_field(_dollar_dollar, :datetime_type)
                                    else
                                        _t1786 = nothing
                                    end
                                    deconstruct_result1032 = _t1786
                                    if !isnothing(deconstruct_result1032)
                                        unwrapped1033 = deconstruct_result1032
                                        pretty_datetime_type(pp, unwrapped1033)
                                    else
                                        _dollar_dollar = msg
                                        if _has_proto_field(_dollar_dollar, Symbol("missing_type"))
                                            _t1787 = _get_oneof_field(_dollar_dollar, :missing_type)
                                        else
                                            _t1787 = nothing
                                        end
                                        deconstruct_result1030 = _t1787
                                        if !isnothing(deconstruct_result1030)
                                            unwrapped1031 = deconstruct_result1030
                                            pretty_missing_type(pp, unwrapped1031)
                                        else
                                            _dollar_dollar = msg
                                            if _has_proto_field(_dollar_dollar, Symbol("decimal_type"))
                                                _t1788 = _get_oneof_field(_dollar_dollar, :decimal_type)
                                            else
                                                _t1788 = nothing
                                            end
                                            deconstruct_result1028 = _t1788
                                            if !isnothing(deconstruct_result1028)
                                                unwrapped1029 = deconstruct_result1028
                                                pretty_decimal_type(pp, unwrapped1029)
                                            else
                                                _dollar_dollar = msg
                                                if _has_proto_field(_dollar_dollar, Symbol("boolean_type"))
                                                    _t1789 = _get_oneof_field(_dollar_dollar, :boolean_type)
                                                else
                                                    _t1789 = nothing
                                                end
                                                deconstruct_result1026 = _t1789
                                                if !isnothing(deconstruct_result1026)
                                                    unwrapped1027 = deconstruct_result1026
                                                    pretty_boolean_type(pp, unwrapped1027)
                                                else
                                                    _dollar_dollar = msg
                                                    if _has_proto_field(_dollar_dollar, Symbol("int32_type"))
                                                        _t1790 = _get_oneof_field(_dollar_dollar, :int32_type)
                                                    else
                                                        _t1790 = nothing
                                                    end
                                                    deconstruct_result1024 = _t1790
                                                    if !isnothing(deconstruct_result1024)
                                                        unwrapped1025 = deconstruct_result1024
                                                        pretty_int32_type(pp, unwrapped1025)
                                                    else
                                                        _dollar_dollar = msg
                                                        if _has_proto_field(_dollar_dollar, Symbol("float32_type"))
                                                            _t1791 = _get_oneof_field(_dollar_dollar, :float32_type)
                                                        else
                                                            _t1791 = nothing
                                                        end
                                                        deconstruct_result1022 = _t1791
                                                        if !isnothing(deconstruct_result1022)
                                                            unwrapped1023 = deconstruct_result1022
                                                            pretty_float32_type(pp, unwrapped1023)
                                                        else
                                                            _dollar_dollar = msg
                                                            if _has_proto_field(_dollar_dollar, Symbol("uint32_type"))
                                                                _t1792 = _get_oneof_field(_dollar_dollar, :uint32_type)
                                                            else
                                                                _t1792 = nothing
                                                            end
                                                            deconstruct_result1020 = _t1792
                                                            if !isnothing(deconstruct_result1020)
                                                                unwrapped1021 = deconstruct_result1020
                                                                pretty_uint32_type(pp, unwrapped1021)
                                                            else
                                                                _dollar_dollar = msg
                                                                if _has_proto_field(_dollar_dollar, Symbol("fixed_type"))
                                                                    _t1793 = _get_oneof_field(_dollar_dollar, :fixed_type)
                                                                else
                                                                    _t1793 = nothing
                                                                end
                                                                deconstruct_result1018 = _t1793
                                                                if !isnothing(deconstruct_result1018)
                                                                    unwrapped1019 = deconstruct_result1018
                                                                    pretty_fixed_type(pp, unwrapped1019)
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
    fields1049 = msg
    write(pp, "UNKNOWN")
    return nothing
end

function pretty_string_type(pp::PrettyPrinter, msg::Proto.StringType)
    fields1050 = msg
    write(pp, "STRING")
    return nothing
end

function pretty_int_type(pp::PrettyPrinter, msg::Proto.IntType)
    fields1051 = msg
    write(pp, "INT")
    return nothing
end

function pretty_float_type(pp::PrettyPrinter, msg::Proto.FloatType)
    fields1052 = msg
    write(pp, "FLOAT")
    return nothing
end

function pretty_uint128_type(pp::PrettyPrinter, msg::Proto.UInt128Type)
    fields1053 = msg
    write(pp, "UINT128")
    return nothing
end

function pretty_int128_type(pp::PrettyPrinter, msg::Proto.Int128Type)
    fields1054 = msg
    write(pp, "INT128")
    return nothing
end

function pretty_date_type(pp::PrettyPrinter, msg::Proto.DateType)
    fields1055 = msg
    write(pp, "DATE")
    return nothing
end

function pretty_datetime_type(pp::PrettyPrinter, msg::Proto.DateTimeType)
    fields1056 = msg
    write(pp, "DATETIME")
    return nothing
end

function pretty_missing_type(pp::PrettyPrinter, msg::Proto.MissingType)
    fields1057 = msg
    write(pp, "MISSING")
    return nothing
end

function pretty_decimal_type(pp::PrettyPrinter, msg::Proto.DecimalType)
    flat1062 = try_flat(pp, msg, pretty_decimal_type)
    if !isnothing(flat1062)
        write(pp, flat1062)
        return nothing
    else
        _dollar_dollar = msg
        fields1058 = (Int64(_dollar_dollar.precision), Int64(_dollar_dollar.scale),)
        unwrapped_fields1059 = fields1058
        write(pp, "(DECIMAL")
        indent_sexp!(pp)
        newline(pp)
        field1060 = unwrapped_fields1059[1]
        write(pp, string(field1060))
        newline(pp)
        field1061 = unwrapped_fields1059[2]
        write(pp, string(field1061))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_boolean_type(pp::PrettyPrinter, msg::Proto.BooleanType)
    fields1063 = msg
    write(pp, "BOOLEAN")
    return nothing
end

function pretty_int32_type(pp::PrettyPrinter, msg::Proto.Int32Type)
    fields1064 = msg
    write(pp, "INT32")
    return nothing
end

function pretty_float32_type(pp::PrettyPrinter, msg::Proto.Float32Type)
    fields1065 = msg
    write(pp, "FLOAT32")
    return nothing
end

function pretty_uint32_type(pp::PrettyPrinter, msg::Proto.UInt32Type)
    fields1066 = msg
    write(pp, "UINT32")
    return nothing
end

function pretty_fixed_type(pp::PrettyPrinter, msg::Proto.FixedType)
    flat1069 = try_flat(pp, msg, pretty_fixed_type)
    if !isnothing(flat1069)
        write(pp, flat1069)
        return nothing
    else
        _dollar_dollar = msg
        fields1067 = Int64(_dollar_dollar.length)
        unwrapped_fields1068 = fields1067
        write(pp, "(FIXED")
        indent_sexp!(pp)
        newline(pp)
        write(pp, string(unwrapped_fields1068))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_value_bindings(pp::PrettyPrinter, msg::Vector{Proto.Binding})
    flat1073 = try_flat(pp, msg, pretty_value_bindings)
    if !isnothing(flat1073)
        write(pp, flat1073)
        return nothing
    else
        fields1070 = msg
        write(pp, "|")
        if !isempty(fields1070)
            write(pp, " ")
            for (i1794, elem1071) in enumerate(fields1070)
                i1072 = i1794 - 1
                if (i1072 > 0)
                    newline(pp)
                end
                pretty_binding(pp, elem1071)
            end
        end
    end
    return nothing
end

function pretty_formula(pp::PrettyPrinter, msg::Proto.Formula)
    flat1100 = try_flat(pp, msg, pretty_formula)
    if !isnothing(flat1100)
        write(pp, flat1100)
        return nothing
    else
        _dollar_dollar = msg
        if (_has_proto_field(_dollar_dollar, Symbol("conjunction")) && isempty(_get_oneof_field(_dollar_dollar, :conjunction).args))
            _t1795 = _get_oneof_field(_dollar_dollar, :conjunction)
        else
            _t1795 = nothing
        end
        deconstruct_result1098 = _t1795
        if !isnothing(deconstruct_result1098)
            unwrapped1099 = deconstruct_result1098
            pretty_true(pp, unwrapped1099)
        else
            _dollar_dollar = msg
            if (_has_proto_field(_dollar_dollar, Symbol("disjunction")) && isempty(_get_oneof_field(_dollar_dollar, :disjunction).args))
                _t1796 = _get_oneof_field(_dollar_dollar, :disjunction)
            else
                _t1796 = nothing
            end
            deconstruct_result1096 = _t1796
            if !isnothing(deconstruct_result1096)
                unwrapped1097 = deconstruct_result1096
                pretty_false(pp, unwrapped1097)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("exists"))
                    _t1797 = _get_oneof_field(_dollar_dollar, :exists)
                else
                    _t1797 = nothing
                end
                deconstruct_result1094 = _t1797
                if !isnothing(deconstruct_result1094)
                    unwrapped1095 = deconstruct_result1094
                    pretty_exists(pp, unwrapped1095)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("reduce"))
                        _t1798 = _get_oneof_field(_dollar_dollar, :reduce)
                    else
                        _t1798 = nothing
                    end
                    deconstruct_result1092 = _t1798
                    if !isnothing(deconstruct_result1092)
                        unwrapped1093 = deconstruct_result1092
                        pretty_reduce(pp, unwrapped1093)
                    else
                        _dollar_dollar = msg
                        if (_has_proto_field(_dollar_dollar, Symbol("conjunction")) && !isempty(_get_oneof_field(_dollar_dollar, :conjunction).args))
                            _t1799 = _get_oneof_field(_dollar_dollar, :conjunction)
                        else
                            _t1799 = nothing
                        end
                        deconstruct_result1090 = _t1799
                        if !isnothing(deconstruct_result1090)
                            unwrapped1091 = deconstruct_result1090
                            pretty_conjunction(pp, unwrapped1091)
                        else
                            _dollar_dollar = msg
                            if (_has_proto_field(_dollar_dollar, Symbol("disjunction")) && !isempty(_get_oneof_field(_dollar_dollar, :disjunction).args))
                                _t1800 = _get_oneof_field(_dollar_dollar, :disjunction)
                            else
                                _t1800 = nothing
                            end
                            deconstruct_result1088 = _t1800
                            if !isnothing(deconstruct_result1088)
                                unwrapped1089 = deconstruct_result1088
                                pretty_disjunction(pp, unwrapped1089)
                            else
                                _dollar_dollar = msg
                                if _has_proto_field(_dollar_dollar, Symbol("not"))
                                    _t1801 = _get_oneof_field(_dollar_dollar, :not)
                                else
                                    _t1801 = nothing
                                end
                                deconstruct_result1086 = _t1801
                                if !isnothing(deconstruct_result1086)
                                    unwrapped1087 = deconstruct_result1086
                                    pretty_not(pp, unwrapped1087)
                                else
                                    _dollar_dollar = msg
                                    if _has_proto_field(_dollar_dollar, Symbol("ffi"))
                                        _t1802 = _get_oneof_field(_dollar_dollar, :ffi)
                                    else
                                        _t1802 = nothing
                                    end
                                    deconstruct_result1084 = _t1802
                                    if !isnothing(deconstruct_result1084)
                                        unwrapped1085 = deconstruct_result1084
                                        pretty_ffi(pp, unwrapped1085)
                                    else
                                        _dollar_dollar = msg
                                        if _has_proto_field(_dollar_dollar, Symbol("atom"))
                                            _t1803 = _get_oneof_field(_dollar_dollar, :atom)
                                        else
                                            _t1803 = nothing
                                        end
                                        deconstruct_result1082 = _t1803
                                        if !isnothing(deconstruct_result1082)
                                            unwrapped1083 = deconstruct_result1082
                                            pretty_atom(pp, unwrapped1083)
                                        else
                                            _dollar_dollar = msg
                                            if _has_proto_field(_dollar_dollar, Symbol("pragma"))
                                                _t1804 = _get_oneof_field(_dollar_dollar, :pragma)
                                            else
                                                _t1804 = nothing
                                            end
                                            deconstruct_result1080 = _t1804
                                            if !isnothing(deconstruct_result1080)
                                                unwrapped1081 = deconstruct_result1080
                                                pretty_pragma(pp, unwrapped1081)
                                            else
                                                _dollar_dollar = msg
                                                if _has_proto_field(_dollar_dollar, Symbol("primitive"))
                                                    _t1805 = _get_oneof_field(_dollar_dollar, :primitive)
                                                else
                                                    _t1805 = nothing
                                                end
                                                deconstruct_result1078 = _t1805
                                                if !isnothing(deconstruct_result1078)
                                                    unwrapped1079 = deconstruct_result1078
                                                    pretty_primitive(pp, unwrapped1079)
                                                else
                                                    _dollar_dollar = msg
                                                    if _has_proto_field(_dollar_dollar, Symbol("rel_atom"))
                                                        _t1806 = _get_oneof_field(_dollar_dollar, :rel_atom)
                                                    else
                                                        _t1806 = nothing
                                                    end
                                                    deconstruct_result1076 = _t1806
                                                    if !isnothing(deconstruct_result1076)
                                                        unwrapped1077 = deconstruct_result1076
                                                        pretty_rel_atom(pp, unwrapped1077)
                                                    else
                                                        _dollar_dollar = msg
                                                        if _has_proto_field(_dollar_dollar, Symbol("cast"))
                                                            _t1807 = _get_oneof_field(_dollar_dollar, :cast)
                                                        else
                                                            _t1807 = nothing
                                                        end
                                                        deconstruct_result1074 = _t1807
                                                        if !isnothing(deconstruct_result1074)
                                                            unwrapped1075 = deconstruct_result1074
                                                            pretty_cast(pp, unwrapped1075)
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
    fields1101 = msg
    write(pp, "(true)")
    return nothing
end

function pretty_false(pp::PrettyPrinter, msg::Proto.Disjunction)
    fields1102 = msg
    write(pp, "(false)")
    return nothing
end

function pretty_exists(pp::PrettyPrinter, msg::Proto.Exists)
    flat1107 = try_flat(pp, msg, pretty_exists)
    if !isnothing(flat1107)
        write(pp, flat1107)
        return nothing
    else
        _dollar_dollar = msg
        _t1808 = deconstruct_bindings(pp, _dollar_dollar.body)
        fields1103 = (_t1808, _dollar_dollar.body.value,)
        unwrapped_fields1104 = fields1103
        write(pp, "(exists")
        indent_sexp!(pp)
        newline(pp)
        field1105 = unwrapped_fields1104[1]
        pretty_bindings(pp, field1105)
        newline(pp)
        field1106 = unwrapped_fields1104[2]
        pretty_formula(pp, field1106)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_reduce(pp::PrettyPrinter, msg::Proto.Reduce)
    flat1113 = try_flat(pp, msg, pretty_reduce)
    if !isnothing(flat1113)
        write(pp, flat1113)
        return nothing
    else
        _dollar_dollar = msg
        fields1108 = (_dollar_dollar.op, _dollar_dollar.body, _dollar_dollar.terms,)
        unwrapped_fields1109 = fields1108
        write(pp, "(reduce")
        indent_sexp!(pp)
        newline(pp)
        field1110 = unwrapped_fields1109[1]
        pretty_abstraction(pp, field1110)
        newline(pp)
        field1111 = unwrapped_fields1109[2]
        pretty_abstraction(pp, field1111)
        newline(pp)
        field1112 = unwrapped_fields1109[3]
        pretty_terms(pp, field1112)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_terms(pp::PrettyPrinter, msg::Vector{Proto.Term})
    flat1117 = try_flat(pp, msg, pretty_terms)
    if !isnothing(flat1117)
        write(pp, flat1117)
        return nothing
    else
        fields1114 = msg
        write(pp, "(terms")
        indent_sexp!(pp)
        if !isempty(fields1114)
            newline(pp)
            for (i1809, elem1115) in enumerate(fields1114)
                i1116 = i1809 - 1
                if (i1116 > 0)
                    newline(pp)
                end
                pretty_term(pp, elem1115)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_term(pp::PrettyPrinter, msg::Proto.Term)
    flat1122 = try_flat(pp, msg, pretty_term)
    if !isnothing(flat1122)
        write(pp, flat1122)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("var"))
            _t1810 = _get_oneof_field(_dollar_dollar, :var)
        else
            _t1810 = nothing
        end
        deconstruct_result1120 = _t1810
        if !isnothing(deconstruct_result1120)
            unwrapped1121 = deconstruct_result1120
            pretty_var(pp, unwrapped1121)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("constant"))
                _t1811 = _get_oneof_field(_dollar_dollar, :constant)
            else
                _t1811 = nothing
            end
            deconstruct_result1118 = _t1811
            if !isnothing(deconstruct_result1118)
                unwrapped1119 = deconstruct_result1118
                pretty_value(pp, unwrapped1119)
            else
                throw(ParseError("No matching rule for term"))
            end
        end
    end
    return nothing
end

function pretty_var(pp::PrettyPrinter, msg::Proto.Var)
    flat1125 = try_flat(pp, msg, pretty_var)
    if !isnothing(flat1125)
        write(pp, flat1125)
        return nothing
    else
        _dollar_dollar = msg
        fields1123 = _dollar_dollar.name
        unwrapped_fields1124 = fields1123
        write(pp, unwrapped_fields1124)
    end
    return nothing
end

function pretty_value(pp::PrettyPrinter, msg::Proto.Value)
    flat1151 = try_flat(pp, msg, pretty_value)
    if !isnothing(flat1151)
        write(pp, flat1151)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("date_value"))
            _t1812 = _get_oneof_field(_dollar_dollar, :date_value)
        else
            _t1812 = nothing
        end
        deconstruct_result1149 = _t1812
        if !isnothing(deconstruct_result1149)
            unwrapped1150 = deconstruct_result1149
            pretty_date(pp, unwrapped1150)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("datetime_value"))
                _t1813 = _get_oneof_field(_dollar_dollar, :datetime_value)
            else
                _t1813 = nothing
            end
            deconstruct_result1147 = _t1813
            if !isnothing(deconstruct_result1147)
                unwrapped1148 = deconstruct_result1147
                pretty_datetime(pp, unwrapped1148)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("string_value"))
                    _t1814 = _get_oneof_field(_dollar_dollar, :string_value)
                else
                    _t1814 = nothing
                end
                deconstruct_result1145 = _t1814
                if !isnothing(deconstruct_result1145)
                    unwrapped1146 = deconstruct_result1145
                    write(pp, format_string(pp, unwrapped1146))
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("int32_value"))
                        _t1815 = _get_oneof_field(_dollar_dollar, :int32_value)
                    else
                        _t1815 = nothing
                    end
                    deconstruct_result1143 = _t1815
                    if !isnothing(deconstruct_result1143)
                        unwrapped1144 = deconstruct_result1143
                        write(pp, format_int32(pp, unwrapped1144))
                    else
                        _dollar_dollar = msg
                        if _has_proto_field(_dollar_dollar, Symbol("int_value"))
                            _t1816 = _get_oneof_field(_dollar_dollar, :int_value)
                        else
                            _t1816 = nothing
                        end
                        deconstruct_result1141 = _t1816
                        if !isnothing(deconstruct_result1141)
                            unwrapped1142 = deconstruct_result1141
                            write(pp, format_int(pp, unwrapped1142))
                        else
                            _dollar_dollar = msg
                            if _has_proto_field(_dollar_dollar, Symbol("float32_value"))
                                _t1817 = _get_oneof_field(_dollar_dollar, :float32_value)
                            else
                                _t1817 = nothing
                            end
                            deconstruct_result1139 = _t1817
                            if !isnothing(deconstruct_result1139)
                                unwrapped1140 = deconstruct_result1139
                                write(pp, format_float32(pp, unwrapped1140))
                            else
                                _dollar_dollar = msg
                                if _has_proto_field(_dollar_dollar, Symbol("float_value"))
                                    _t1818 = _get_oneof_field(_dollar_dollar, :float_value)
                                else
                                    _t1818 = nothing
                                end
                                deconstruct_result1137 = _t1818
                                if !isnothing(deconstruct_result1137)
                                    unwrapped1138 = deconstruct_result1137
                                    write(pp, format_float(pp, unwrapped1138))
                                else
                                    _dollar_dollar = msg
                                    if _has_proto_field(_dollar_dollar, Symbol("uint32_value"))
                                        _t1819 = _get_oneof_field(_dollar_dollar, :uint32_value)
                                    else
                                        _t1819 = nothing
                                    end
                                    deconstruct_result1135 = _t1819
                                    if !isnothing(deconstruct_result1135)
                                        unwrapped1136 = deconstruct_result1135
                                        write(pp, format_uint32(pp, unwrapped1136))
                                    else
                                        _dollar_dollar = msg
                                        if _has_proto_field(_dollar_dollar, Symbol("uint128_value"))
                                            _t1820 = _get_oneof_field(_dollar_dollar, :uint128_value)
                                        else
                                            _t1820 = nothing
                                        end
                                        deconstruct_result1133 = _t1820
                                        if !isnothing(deconstruct_result1133)
                                            unwrapped1134 = deconstruct_result1133
                                            write(pp, format_uint128(pp, unwrapped1134))
                                        else
                                            _dollar_dollar = msg
                                            if _has_proto_field(_dollar_dollar, Symbol("int128_value"))
                                                _t1821 = _get_oneof_field(_dollar_dollar, :int128_value)
                                            else
                                                _t1821 = nothing
                                            end
                                            deconstruct_result1131 = _t1821
                                            if !isnothing(deconstruct_result1131)
                                                unwrapped1132 = deconstruct_result1131
                                                write(pp, format_int128(pp, unwrapped1132))
                                            else
                                                _dollar_dollar = msg
                                                if _has_proto_field(_dollar_dollar, Symbol("decimal_value"))
                                                    _t1822 = _get_oneof_field(_dollar_dollar, :decimal_value)
                                                else
                                                    _t1822 = nothing
                                                end
                                                deconstruct_result1129 = _t1822
                                                if !isnothing(deconstruct_result1129)
                                                    unwrapped1130 = deconstruct_result1129
                                                    write(pp, format_decimal(pp, unwrapped1130))
                                                else
                                                    _dollar_dollar = msg
                                                    if _has_proto_field(_dollar_dollar, Symbol("boolean_value"))
                                                        _t1823 = _get_oneof_field(_dollar_dollar, :boolean_value)
                                                    else
                                                        _t1823 = nothing
                                                    end
                                                    deconstruct_result1127 = _t1823
                                                    if !isnothing(deconstruct_result1127)
                                                        unwrapped1128 = deconstruct_result1127
                                                        pretty_boolean_value(pp, unwrapped1128)
                                                    else
                                                        fields1126 = msg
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
    flat1157 = try_flat(pp, msg, pretty_date)
    if !isnothing(flat1157)
        write(pp, flat1157)
        return nothing
    else
        _dollar_dollar = msg
        fields1152 = (Int64(_dollar_dollar.year), Int64(_dollar_dollar.month), Int64(_dollar_dollar.day),)
        unwrapped_fields1153 = fields1152
        write(pp, "(date")
        indent_sexp!(pp)
        newline(pp)
        field1154 = unwrapped_fields1153[1]
        write(pp, format_int(pp, field1154))
        newline(pp)
        field1155 = unwrapped_fields1153[2]
        write(pp, format_int(pp, field1155))
        newline(pp)
        field1156 = unwrapped_fields1153[3]
        write(pp, format_int(pp, field1156))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_datetime(pp::PrettyPrinter, msg::Proto.DateTimeValue)
    flat1168 = try_flat(pp, msg, pretty_datetime)
    if !isnothing(flat1168)
        write(pp, flat1168)
        return nothing
    else
        _dollar_dollar = msg
        fields1158 = (Int64(_dollar_dollar.year), Int64(_dollar_dollar.month), Int64(_dollar_dollar.day), Int64(_dollar_dollar.hour), Int64(_dollar_dollar.minute), Int64(_dollar_dollar.second), Int64(_dollar_dollar.microsecond),)
        unwrapped_fields1159 = fields1158
        write(pp, "(datetime")
        indent_sexp!(pp)
        newline(pp)
        field1160 = unwrapped_fields1159[1]
        write(pp, format_int(pp, field1160))
        newline(pp)
        field1161 = unwrapped_fields1159[2]
        write(pp, format_int(pp, field1161))
        newline(pp)
        field1162 = unwrapped_fields1159[3]
        write(pp, format_int(pp, field1162))
        newline(pp)
        field1163 = unwrapped_fields1159[4]
        write(pp, format_int(pp, field1163))
        newline(pp)
        field1164 = unwrapped_fields1159[5]
        write(pp, format_int(pp, field1164))
        newline(pp)
        field1165 = unwrapped_fields1159[6]
        write(pp, format_int(pp, field1165))
        field1166 = unwrapped_fields1159[7]
        if !isnothing(field1166)
            newline(pp)
            opt_val1167 = field1166
            write(pp, format_int(pp, opt_val1167))
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_conjunction(pp::PrettyPrinter, msg::Proto.Conjunction)
    flat1173 = try_flat(pp, msg, pretty_conjunction)
    if !isnothing(flat1173)
        write(pp, flat1173)
        return nothing
    else
        _dollar_dollar = msg
        fields1169 = _dollar_dollar.args
        unwrapped_fields1170 = fields1169
        write(pp, "(and")
        indent_sexp!(pp)
        if !isempty(unwrapped_fields1170)
            newline(pp)
            for (i1824, elem1171) in enumerate(unwrapped_fields1170)
                i1172 = i1824 - 1
                if (i1172 > 0)
                    newline(pp)
                end
                pretty_formula(pp, elem1171)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_disjunction(pp::PrettyPrinter, msg::Proto.Disjunction)
    flat1178 = try_flat(pp, msg, pretty_disjunction)
    if !isnothing(flat1178)
        write(pp, flat1178)
        return nothing
    else
        _dollar_dollar = msg
        fields1174 = _dollar_dollar.args
        unwrapped_fields1175 = fields1174
        write(pp, "(or")
        indent_sexp!(pp)
        if !isempty(unwrapped_fields1175)
            newline(pp)
            for (i1825, elem1176) in enumerate(unwrapped_fields1175)
                i1177 = i1825 - 1
                if (i1177 > 0)
                    newline(pp)
                end
                pretty_formula(pp, elem1176)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_not(pp::PrettyPrinter, msg::Proto.Not)
    flat1181 = try_flat(pp, msg, pretty_not)
    if !isnothing(flat1181)
        write(pp, flat1181)
        return nothing
    else
        _dollar_dollar = msg
        fields1179 = _dollar_dollar.arg
        unwrapped_fields1180 = fields1179
        write(pp, "(not")
        indent_sexp!(pp)
        newline(pp)
        pretty_formula(pp, unwrapped_fields1180)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_ffi(pp::PrettyPrinter, msg::Proto.FFI)
    flat1187 = try_flat(pp, msg, pretty_ffi)
    if !isnothing(flat1187)
        write(pp, flat1187)
        return nothing
    else
        _dollar_dollar = msg
        fields1182 = (_dollar_dollar.name, _dollar_dollar.args, _dollar_dollar.terms,)
        unwrapped_fields1183 = fields1182
        write(pp, "(ffi")
        indent_sexp!(pp)
        newline(pp)
        field1184 = unwrapped_fields1183[1]
        pretty_name(pp, field1184)
        newline(pp)
        field1185 = unwrapped_fields1183[2]
        pretty_ffi_args(pp, field1185)
        newline(pp)
        field1186 = unwrapped_fields1183[3]
        pretty_terms(pp, field1186)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_name(pp::PrettyPrinter, msg::String)
    flat1189 = try_flat(pp, msg, pretty_name)
    if !isnothing(flat1189)
        write(pp, flat1189)
        return nothing
    else
        fields1188 = msg
        write(pp, ":")
        write(pp, fields1188)
    end
    return nothing
end

function pretty_ffi_args(pp::PrettyPrinter, msg::Vector{Proto.Abstraction})
    flat1193 = try_flat(pp, msg, pretty_ffi_args)
    if !isnothing(flat1193)
        write(pp, flat1193)
        return nothing
    else
        fields1190 = msg
        write(pp, "(args")
        indent_sexp!(pp)
        if !isempty(fields1190)
            newline(pp)
            for (i1826, elem1191) in enumerate(fields1190)
                i1192 = i1826 - 1
                if (i1192 > 0)
                    newline(pp)
                end
                pretty_abstraction(pp, elem1191)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_atom(pp::PrettyPrinter, msg::Proto.Atom)
    flat1200 = try_flat(pp, msg, pretty_atom)
    if !isnothing(flat1200)
        write(pp, flat1200)
        return nothing
    else
        _dollar_dollar = msg
        fields1194 = (_dollar_dollar.name, _dollar_dollar.terms,)
        unwrapped_fields1195 = fields1194
        write(pp, "(atom")
        indent_sexp!(pp)
        newline(pp)
        field1196 = unwrapped_fields1195[1]
        pretty_relation_id(pp, field1196)
        field1197 = unwrapped_fields1195[2]
        if !isempty(field1197)
            newline(pp)
            for (i1827, elem1198) in enumerate(field1197)
                i1199 = i1827 - 1
                if (i1199 > 0)
                    newline(pp)
                end
                pretty_term(pp, elem1198)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_pragma(pp::PrettyPrinter, msg::Proto.Pragma)
    flat1207 = try_flat(pp, msg, pretty_pragma)
    if !isnothing(flat1207)
        write(pp, flat1207)
        return nothing
    else
        _dollar_dollar = msg
        fields1201 = (_dollar_dollar.name, _dollar_dollar.terms,)
        unwrapped_fields1202 = fields1201
        write(pp, "(pragma")
        indent_sexp!(pp)
        newline(pp)
        field1203 = unwrapped_fields1202[1]
        pretty_name(pp, field1203)
        field1204 = unwrapped_fields1202[2]
        if !isempty(field1204)
            newline(pp)
            for (i1828, elem1205) in enumerate(field1204)
                i1206 = i1828 - 1
                if (i1206 > 0)
                    newline(pp)
                end
                pretty_term(pp, elem1205)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_primitive(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1223 = try_flat(pp, msg, pretty_primitive)
    if !isnothing(flat1223)
        write(pp, flat1223)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_eq"
            _t1829 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
        else
            _t1829 = nothing
        end
        guard_result1222 = _t1829
        if !isnothing(guard_result1222)
            pretty_eq(pp, msg)
        else
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_lt_monotype"
                _t1830 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
            else
                _t1830 = nothing
            end
            guard_result1221 = _t1830
            if !isnothing(guard_result1221)
                pretty_lt(pp, msg)
            else
                _dollar_dollar = msg
                if _dollar_dollar.name == "rel_primitive_lt_eq_monotype"
                    _t1831 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
                else
                    _t1831 = nothing
                end
                guard_result1220 = _t1831
                if !isnothing(guard_result1220)
                    pretty_lt_eq(pp, msg)
                else
                    _dollar_dollar = msg
                    if _dollar_dollar.name == "rel_primitive_gt_monotype"
                        _t1832 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
                    else
                        _t1832 = nothing
                    end
                    guard_result1219 = _t1832
                    if !isnothing(guard_result1219)
                        pretty_gt(pp, msg)
                    else
                        _dollar_dollar = msg
                        if _dollar_dollar.name == "rel_primitive_gt_eq_monotype"
                            _t1833 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
                        else
                            _t1833 = nothing
                        end
                        guard_result1218 = _t1833
                        if !isnothing(guard_result1218)
                            pretty_gt_eq(pp, msg)
                        else
                            _dollar_dollar = msg
                            if _dollar_dollar.name == "rel_primitive_add_monotype"
                                _t1834 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
                            else
                                _t1834 = nothing
                            end
                            guard_result1217 = _t1834
                            if !isnothing(guard_result1217)
                                pretty_add(pp, msg)
                            else
                                _dollar_dollar = msg
                                if _dollar_dollar.name == "rel_primitive_subtract_monotype"
                                    _t1835 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
                                else
                                    _t1835 = nothing
                                end
                                guard_result1216 = _t1835
                                if !isnothing(guard_result1216)
                                    pretty_minus(pp, msg)
                                else
                                    _dollar_dollar = msg
                                    if _dollar_dollar.name == "rel_primitive_multiply_monotype"
                                        _t1836 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
                                    else
                                        _t1836 = nothing
                                    end
                                    guard_result1215 = _t1836
                                    if !isnothing(guard_result1215)
                                        pretty_multiply(pp, msg)
                                    else
                                        _dollar_dollar = msg
                                        if _dollar_dollar.name == "rel_primitive_divide_monotype"
                                            _t1837 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
                                        else
                                            _t1837 = nothing
                                        end
                                        guard_result1214 = _t1837
                                        if !isnothing(guard_result1214)
                                            pretty_divide(pp, msg)
                                        else
                                            _dollar_dollar = msg
                                            fields1208 = (_dollar_dollar.name, _dollar_dollar.terms,)
                                            unwrapped_fields1209 = fields1208
                                            write(pp, "(primitive")
                                            indent_sexp!(pp)
                                            newline(pp)
                                            field1210 = unwrapped_fields1209[1]
                                            pretty_name(pp, field1210)
                                            field1211 = unwrapped_fields1209[2]
                                            if !isempty(field1211)
                                                newline(pp)
                                                for (i1838, elem1212) in enumerate(field1211)
                                                    i1213 = i1838 - 1
                                                    if (i1213 > 0)
                                                        newline(pp)
                                                    end
                                                    pretty_rel_term(pp, elem1212)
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
    flat1228 = try_flat(pp, msg, pretty_eq)
    if !isnothing(flat1228)
        write(pp, flat1228)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_eq"
            _t1839 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
        else
            _t1839 = nothing
        end
        fields1224 = _t1839
        unwrapped_fields1225 = fields1224
        write(pp, "(=")
        indent_sexp!(pp)
        newline(pp)
        field1226 = unwrapped_fields1225[1]
        pretty_term(pp, field1226)
        newline(pp)
        field1227 = unwrapped_fields1225[2]
        pretty_term(pp, field1227)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_lt(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1233 = try_flat(pp, msg, pretty_lt)
    if !isnothing(flat1233)
        write(pp, flat1233)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_lt_monotype"
            _t1840 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
        else
            _t1840 = nothing
        end
        fields1229 = _t1840
        unwrapped_fields1230 = fields1229
        write(pp, "(<")
        indent_sexp!(pp)
        newline(pp)
        field1231 = unwrapped_fields1230[1]
        pretty_term(pp, field1231)
        newline(pp)
        field1232 = unwrapped_fields1230[2]
        pretty_term(pp, field1232)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_lt_eq(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1238 = try_flat(pp, msg, pretty_lt_eq)
    if !isnothing(flat1238)
        write(pp, flat1238)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_lt_eq_monotype"
            _t1841 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
        else
            _t1841 = nothing
        end
        fields1234 = _t1841
        unwrapped_fields1235 = fields1234
        write(pp, "(<=")
        indent_sexp!(pp)
        newline(pp)
        field1236 = unwrapped_fields1235[1]
        pretty_term(pp, field1236)
        newline(pp)
        field1237 = unwrapped_fields1235[2]
        pretty_term(pp, field1237)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_gt(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1243 = try_flat(pp, msg, pretty_gt)
    if !isnothing(flat1243)
        write(pp, flat1243)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_gt_monotype"
            _t1842 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
        else
            _t1842 = nothing
        end
        fields1239 = _t1842
        unwrapped_fields1240 = fields1239
        write(pp, "(>")
        indent_sexp!(pp)
        newline(pp)
        field1241 = unwrapped_fields1240[1]
        pretty_term(pp, field1241)
        newline(pp)
        field1242 = unwrapped_fields1240[2]
        pretty_term(pp, field1242)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_gt_eq(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1248 = try_flat(pp, msg, pretty_gt_eq)
    if !isnothing(flat1248)
        write(pp, flat1248)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_gt_eq_monotype"
            _t1843 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term),)
        else
            _t1843 = nothing
        end
        fields1244 = _t1843
        unwrapped_fields1245 = fields1244
        write(pp, "(>=")
        indent_sexp!(pp)
        newline(pp)
        field1246 = unwrapped_fields1245[1]
        pretty_term(pp, field1246)
        newline(pp)
        field1247 = unwrapped_fields1245[2]
        pretty_term(pp, field1247)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_add(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1254 = try_flat(pp, msg, pretty_add)
    if !isnothing(flat1254)
        write(pp, flat1254)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_add_monotype"
            _t1844 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
        else
            _t1844 = nothing
        end
        fields1249 = _t1844
        unwrapped_fields1250 = fields1249
        write(pp, "(+")
        indent_sexp!(pp)
        newline(pp)
        field1251 = unwrapped_fields1250[1]
        pretty_term(pp, field1251)
        newline(pp)
        field1252 = unwrapped_fields1250[2]
        pretty_term(pp, field1252)
        newline(pp)
        field1253 = unwrapped_fields1250[3]
        pretty_term(pp, field1253)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_minus(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1260 = try_flat(pp, msg, pretty_minus)
    if !isnothing(flat1260)
        write(pp, flat1260)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_subtract_monotype"
            _t1845 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
        else
            _t1845 = nothing
        end
        fields1255 = _t1845
        unwrapped_fields1256 = fields1255
        write(pp, "(-")
        indent_sexp!(pp)
        newline(pp)
        field1257 = unwrapped_fields1256[1]
        pretty_term(pp, field1257)
        newline(pp)
        field1258 = unwrapped_fields1256[2]
        pretty_term(pp, field1258)
        newline(pp)
        field1259 = unwrapped_fields1256[3]
        pretty_term(pp, field1259)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_multiply(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1266 = try_flat(pp, msg, pretty_multiply)
    if !isnothing(flat1266)
        write(pp, flat1266)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_multiply_monotype"
            _t1846 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
        else
            _t1846 = nothing
        end
        fields1261 = _t1846
        unwrapped_fields1262 = fields1261
        write(pp, "(*")
        indent_sexp!(pp)
        newline(pp)
        field1263 = unwrapped_fields1262[1]
        pretty_term(pp, field1263)
        newline(pp)
        field1264 = unwrapped_fields1262[2]
        pretty_term(pp, field1264)
        newline(pp)
        field1265 = unwrapped_fields1262[3]
        pretty_term(pp, field1265)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_divide(pp::PrettyPrinter, msg::Proto.Primitive)
    flat1272 = try_flat(pp, msg, pretty_divide)
    if !isnothing(flat1272)
        write(pp, flat1272)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name == "rel_primitive_divide_monotype"
            _t1847 = (_get_oneof_field(_dollar_dollar.terms[1], :term), _get_oneof_field(_dollar_dollar.terms[2], :term), _get_oneof_field(_dollar_dollar.terms[3], :term),)
        else
            _t1847 = nothing
        end
        fields1267 = _t1847
        unwrapped_fields1268 = fields1267
        write(pp, "(/")
        indent_sexp!(pp)
        newline(pp)
        field1269 = unwrapped_fields1268[1]
        pretty_term(pp, field1269)
        newline(pp)
        field1270 = unwrapped_fields1268[2]
        pretty_term(pp, field1270)
        newline(pp)
        field1271 = unwrapped_fields1268[3]
        pretty_term(pp, field1271)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_rel_term(pp::PrettyPrinter, msg::Proto.RelTerm)
    flat1277 = try_flat(pp, msg, pretty_rel_term)
    if !isnothing(flat1277)
        write(pp, flat1277)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("specialized_value"))
            _t1848 = _get_oneof_field(_dollar_dollar, :specialized_value)
        else
            _t1848 = nothing
        end
        deconstruct_result1275 = _t1848
        if !isnothing(deconstruct_result1275)
            unwrapped1276 = deconstruct_result1275
            pretty_specialized_value(pp, unwrapped1276)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("term"))
                _t1849 = _get_oneof_field(_dollar_dollar, :term)
            else
                _t1849 = nothing
            end
            deconstruct_result1273 = _t1849
            if !isnothing(deconstruct_result1273)
                unwrapped1274 = deconstruct_result1273
                pretty_term(pp, unwrapped1274)
            else
                throw(ParseError("No matching rule for rel_term"))
            end
        end
    end
    return nothing
end

function pretty_specialized_value(pp::PrettyPrinter, msg::Proto.Value)
    flat1279 = try_flat(pp, msg, pretty_specialized_value)
    if !isnothing(flat1279)
        write(pp, flat1279)
        return nothing
    else
        fields1278 = msg
        write(pp, "#")
        pretty_raw_value(pp, fields1278)
    end
    return nothing
end

function pretty_rel_atom(pp::PrettyPrinter, msg::Proto.RelAtom)
    flat1286 = try_flat(pp, msg, pretty_rel_atom)
    if !isnothing(flat1286)
        write(pp, flat1286)
        return nothing
    else
        _dollar_dollar = msg
        fields1280 = (_dollar_dollar.name, _dollar_dollar.terms,)
        unwrapped_fields1281 = fields1280
        write(pp, "(relatom")
        indent_sexp!(pp)
        newline(pp)
        field1282 = unwrapped_fields1281[1]
        pretty_name(pp, field1282)
        field1283 = unwrapped_fields1281[2]
        if !isempty(field1283)
            newline(pp)
            for (i1850, elem1284) in enumerate(field1283)
                i1285 = i1850 - 1
                if (i1285 > 0)
                    newline(pp)
                end
                pretty_rel_term(pp, elem1284)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_cast(pp::PrettyPrinter, msg::Proto.Cast)
    flat1291 = try_flat(pp, msg, pretty_cast)
    if !isnothing(flat1291)
        write(pp, flat1291)
        return nothing
    else
        _dollar_dollar = msg
        fields1287 = (_dollar_dollar.input, _dollar_dollar.result,)
        unwrapped_fields1288 = fields1287
        write(pp, "(cast")
        indent_sexp!(pp)
        newline(pp)
        field1289 = unwrapped_fields1288[1]
        pretty_term(pp, field1289)
        newline(pp)
        field1290 = unwrapped_fields1288[2]
        pretty_term(pp, field1290)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_attrs(pp::PrettyPrinter, msg::Vector{Proto.Attribute})
    flat1295 = try_flat(pp, msg, pretty_attrs)
    if !isnothing(flat1295)
        write(pp, flat1295)
        return nothing
    else
        fields1292 = msg
        write(pp, "(attrs")
        indent_sexp!(pp)
        if !isempty(fields1292)
            newline(pp)
            for (i1851, elem1293) in enumerate(fields1292)
                i1294 = i1851 - 1
                if (i1294 > 0)
                    newline(pp)
                end
                pretty_attribute(pp, elem1293)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_attribute(pp::PrettyPrinter, msg::Proto.Attribute)
    flat1302 = try_flat(pp, msg, pretty_attribute)
    if !isnothing(flat1302)
        write(pp, flat1302)
        return nothing
    else
        _dollar_dollar = msg
        fields1296 = (_dollar_dollar.name, _dollar_dollar.args,)
        unwrapped_fields1297 = fields1296
        write(pp, "(attribute")
        indent_sexp!(pp)
        newline(pp)
        field1298 = unwrapped_fields1297[1]
        pretty_name(pp, field1298)
        field1299 = unwrapped_fields1297[2]
        if !isempty(field1299)
            newline(pp)
            for (i1852, elem1300) in enumerate(field1299)
                i1301 = i1852 - 1
                if (i1301 > 0)
                    newline(pp)
                end
                pretty_raw_value(pp, elem1300)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_algorithm(pp::PrettyPrinter, msg::Proto.Algorithm)
    flat1311 = try_flat(pp, msg, pretty_algorithm)
    if !isnothing(flat1311)
        write(pp, flat1311)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1853 = _dollar_dollar.attrs
        else
            _t1853 = nothing
        end
        fields1303 = (_dollar_dollar.var"#global", _dollar_dollar.body, _t1853,)
        unwrapped_fields1304 = fields1303
        write(pp, "(algorithm")
        indent_sexp!(pp)
        field1305 = unwrapped_fields1304[1]
        if !isempty(field1305)
            newline(pp)
            for (i1854, elem1306) in enumerate(field1305)
                i1307 = i1854 - 1
                if (i1307 > 0)
                    newline(pp)
                end
                pretty_relation_id(pp, elem1306)
            end
        end
        newline(pp)
        field1308 = unwrapped_fields1304[2]
        pretty_script(pp, field1308)
        field1309 = unwrapped_fields1304[3]
        if !isnothing(field1309)
            newline(pp)
            opt_val1310 = field1309
            pretty_attrs(pp, opt_val1310)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_script(pp::PrettyPrinter, msg::Proto.Script)
    flat1316 = try_flat(pp, msg, pretty_script)
    if !isnothing(flat1316)
        write(pp, flat1316)
        return nothing
    else
        _dollar_dollar = msg
        fields1312 = _dollar_dollar.constructs
        unwrapped_fields1313 = fields1312
        write(pp, "(script")
        indent_sexp!(pp)
        if !isempty(unwrapped_fields1313)
            newline(pp)
            for (i1855, elem1314) in enumerate(unwrapped_fields1313)
                i1315 = i1855 - 1
                if (i1315 > 0)
                    newline(pp)
                end
                pretty_construct(pp, elem1314)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_construct(pp::PrettyPrinter, msg::Proto.Construct)
    flat1321 = try_flat(pp, msg, pretty_construct)
    if !isnothing(flat1321)
        write(pp, flat1321)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("loop"))
            _t1856 = _get_oneof_field(_dollar_dollar, :loop)
        else
            _t1856 = nothing
        end
        deconstruct_result1319 = _t1856
        if !isnothing(deconstruct_result1319)
            unwrapped1320 = deconstruct_result1319
            pretty_loop(pp, unwrapped1320)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("instruction"))
                _t1857 = _get_oneof_field(_dollar_dollar, :instruction)
            else
                _t1857 = nothing
            end
            deconstruct_result1317 = _t1857
            if !isnothing(deconstruct_result1317)
                unwrapped1318 = deconstruct_result1317
                pretty_instruction(pp, unwrapped1318)
            else
                throw(ParseError("No matching rule for construct"))
            end
        end
    end
    return nothing
end

function pretty_loop(pp::PrettyPrinter, msg::Proto.Loop)
    flat1328 = try_flat(pp, msg, pretty_loop)
    if !isnothing(flat1328)
        write(pp, flat1328)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1858 = _dollar_dollar.attrs
        else
            _t1858 = nothing
        end
        fields1322 = (_dollar_dollar.init, _dollar_dollar.body, _t1858,)
        unwrapped_fields1323 = fields1322
        write(pp, "(loop")
        indent_sexp!(pp)
        newline(pp)
        field1324 = unwrapped_fields1323[1]
        pretty_init(pp, field1324)
        newline(pp)
        field1325 = unwrapped_fields1323[2]
        pretty_script(pp, field1325)
        field1326 = unwrapped_fields1323[3]
        if !isnothing(field1326)
            newline(pp)
            opt_val1327 = field1326
            pretty_attrs(pp, opt_val1327)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_init(pp::PrettyPrinter, msg::Vector{Proto.Instruction})
    flat1332 = try_flat(pp, msg, pretty_init)
    if !isnothing(flat1332)
        write(pp, flat1332)
        return nothing
    else
        fields1329 = msg
        write(pp, "(init")
        indent_sexp!(pp)
        if !isempty(fields1329)
            newline(pp)
            for (i1859, elem1330) in enumerate(fields1329)
                i1331 = i1859 - 1
                if (i1331 > 0)
                    newline(pp)
                end
                pretty_instruction(pp, elem1330)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_instruction(pp::PrettyPrinter, msg::Proto.Instruction)
    flat1343 = try_flat(pp, msg, pretty_instruction)
    if !isnothing(flat1343)
        write(pp, flat1343)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("assign"))
            _t1860 = _get_oneof_field(_dollar_dollar, :assign)
        else
            _t1860 = nothing
        end
        deconstruct_result1341 = _t1860
        if !isnothing(deconstruct_result1341)
            unwrapped1342 = deconstruct_result1341
            pretty_assign(pp, unwrapped1342)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("upsert"))
                _t1861 = _get_oneof_field(_dollar_dollar, :upsert)
            else
                _t1861 = nothing
            end
            deconstruct_result1339 = _t1861
            if !isnothing(deconstruct_result1339)
                unwrapped1340 = deconstruct_result1339
                pretty_upsert(pp, unwrapped1340)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("#break"))
                    _t1862 = _get_oneof_field(_dollar_dollar, :var"#break")
                else
                    _t1862 = nothing
                end
                deconstruct_result1337 = _t1862
                if !isnothing(deconstruct_result1337)
                    unwrapped1338 = deconstruct_result1337
                    pretty_break(pp, unwrapped1338)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("monoid_def"))
                        _t1863 = _get_oneof_field(_dollar_dollar, :monoid_def)
                    else
                        _t1863 = nothing
                    end
                    deconstruct_result1335 = _t1863
                    if !isnothing(deconstruct_result1335)
                        unwrapped1336 = deconstruct_result1335
                        pretty_monoid_def(pp, unwrapped1336)
                    else
                        _dollar_dollar = msg
                        if _has_proto_field(_dollar_dollar, Symbol("monus_def"))
                            _t1864 = _get_oneof_field(_dollar_dollar, :monus_def)
                        else
                            _t1864 = nothing
                        end
                        deconstruct_result1333 = _t1864
                        if !isnothing(deconstruct_result1333)
                            unwrapped1334 = deconstruct_result1333
                            pretty_monus_def(pp, unwrapped1334)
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
    flat1350 = try_flat(pp, msg, pretty_assign)
    if !isnothing(flat1350)
        write(pp, flat1350)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1865 = _dollar_dollar.attrs
        else
            _t1865 = nothing
        end
        fields1344 = (_dollar_dollar.name, _dollar_dollar.body, _t1865,)
        unwrapped_fields1345 = fields1344
        write(pp, "(assign")
        indent_sexp!(pp)
        newline(pp)
        field1346 = unwrapped_fields1345[1]
        pretty_relation_id(pp, field1346)
        newline(pp)
        field1347 = unwrapped_fields1345[2]
        pretty_abstraction(pp, field1347)
        field1348 = unwrapped_fields1345[3]
        if !isnothing(field1348)
            newline(pp)
            opt_val1349 = field1348
            pretty_attrs(pp, opt_val1349)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_upsert(pp::PrettyPrinter, msg::Proto.Upsert)
    flat1357 = try_flat(pp, msg, pretty_upsert)
    if !isnothing(flat1357)
        write(pp, flat1357)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1866 = _dollar_dollar.attrs
        else
            _t1866 = nothing
        end
        fields1351 = (_dollar_dollar.name, (_dollar_dollar.body, _dollar_dollar.value_arity,), _t1866,)
        unwrapped_fields1352 = fields1351
        write(pp, "(upsert")
        indent_sexp!(pp)
        newline(pp)
        field1353 = unwrapped_fields1352[1]
        pretty_relation_id(pp, field1353)
        newline(pp)
        field1354 = unwrapped_fields1352[2]
        pretty_abstraction_with_arity(pp, field1354)
        field1355 = unwrapped_fields1352[3]
        if !isnothing(field1355)
            newline(pp)
            opt_val1356 = field1355
            pretty_attrs(pp, opt_val1356)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_abstraction_with_arity(pp::PrettyPrinter, msg::Tuple{Proto.Abstraction, Int64})
    flat1362 = try_flat(pp, msg, pretty_abstraction_with_arity)
    if !isnothing(flat1362)
        write(pp, flat1362)
        return nothing
    else
        _dollar_dollar = msg
        _t1867 = deconstruct_bindings_with_arity(pp, _dollar_dollar[1], _dollar_dollar[2])
        fields1358 = (_t1867, _dollar_dollar[1].value,)
        unwrapped_fields1359 = fields1358
        write(pp, "(")
        indent!(pp)
        field1360 = unwrapped_fields1359[1]
        pretty_bindings(pp, field1360)
        newline(pp)
        field1361 = unwrapped_fields1359[2]
        pretty_formula(pp, field1361)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_break(pp::PrettyPrinter, msg::Proto.Break)
    flat1369 = try_flat(pp, msg, pretty_break)
    if !isnothing(flat1369)
        write(pp, flat1369)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1868 = _dollar_dollar.attrs
        else
            _t1868 = nothing
        end
        fields1363 = (_dollar_dollar.name, _dollar_dollar.body, _t1868,)
        unwrapped_fields1364 = fields1363
        write(pp, "(break")
        indent_sexp!(pp)
        newline(pp)
        field1365 = unwrapped_fields1364[1]
        pretty_relation_id(pp, field1365)
        newline(pp)
        field1366 = unwrapped_fields1364[2]
        pretty_abstraction(pp, field1366)
        field1367 = unwrapped_fields1364[3]
        if !isnothing(field1367)
            newline(pp)
            opt_val1368 = field1367
            pretty_attrs(pp, opt_val1368)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_monoid_def(pp::PrettyPrinter, msg::Proto.MonoidDef)
    flat1377 = try_flat(pp, msg, pretty_monoid_def)
    if !isnothing(flat1377)
        write(pp, flat1377)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1869 = _dollar_dollar.attrs
        else
            _t1869 = nothing
        end
        fields1370 = (_dollar_dollar.monoid, _dollar_dollar.name, (_dollar_dollar.body, _dollar_dollar.value_arity,), _t1869,)
        unwrapped_fields1371 = fields1370
        write(pp, "(monoid")
        indent_sexp!(pp)
        newline(pp)
        field1372 = unwrapped_fields1371[1]
        pretty_monoid(pp, field1372)
        newline(pp)
        field1373 = unwrapped_fields1371[2]
        pretty_relation_id(pp, field1373)
        newline(pp)
        field1374 = unwrapped_fields1371[3]
        pretty_abstraction_with_arity(pp, field1374)
        field1375 = unwrapped_fields1371[4]
        if !isnothing(field1375)
            newline(pp)
            opt_val1376 = field1375
            pretty_attrs(pp, opt_val1376)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_monoid(pp::PrettyPrinter, msg::Proto.Monoid)
    flat1386 = try_flat(pp, msg, pretty_monoid)
    if !isnothing(flat1386)
        write(pp, flat1386)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("or_monoid"))
            _t1870 = _get_oneof_field(_dollar_dollar, :or_monoid)
        else
            _t1870 = nothing
        end
        deconstruct_result1384 = _t1870
        if !isnothing(deconstruct_result1384)
            unwrapped1385 = deconstruct_result1384
            pretty_or_monoid(pp, unwrapped1385)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("min_monoid"))
                _t1871 = _get_oneof_field(_dollar_dollar, :min_monoid)
            else
                _t1871 = nothing
            end
            deconstruct_result1382 = _t1871
            if !isnothing(deconstruct_result1382)
                unwrapped1383 = deconstruct_result1382
                pretty_min_monoid(pp, unwrapped1383)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("max_monoid"))
                    _t1872 = _get_oneof_field(_dollar_dollar, :max_monoid)
                else
                    _t1872 = nothing
                end
                deconstruct_result1380 = _t1872
                if !isnothing(deconstruct_result1380)
                    unwrapped1381 = deconstruct_result1380
                    pretty_max_monoid(pp, unwrapped1381)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("sum_monoid"))
                        _t1873 = _get_oneof_field(_dollar_dollar, :sum_monoid)
                    else
                        _t1873 = nothing
                    end
                    deconstruct_result1378 = _t1873
                    if !isnothing(deconstruct_result1378)
                        unwrapped1379 = deconstruct_result1378
                        pretty_sum_monoid(pp, unwrapped1379)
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
    fields1387 = msg
    write(pp, "(or)")
    return nothing
end

function pretty_min_monoid(pp::PrettyPrinter, msg::Proto.MinMonoid)
    flat1390 = try_flat(pp, msg, pretty_min_monoid)
    if !isnothing(flat1390)
        write(pp, flat1390)
        return nothing
    else
        _dollar_dollar = msg
        fields1388 = _dollar_dollar.var"#type"
        unwrapped_fields1389 = fields1388
        write(pp, "(min")
        indent_sexp!(pp)
        newline(pp)
        pretty_type(pp, unwrapped_fields1389)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_max_monoid(pp::PrettyPrinter, msg::Proto.MaxMonoid)
    flat1393 = try_flat(pp, msg, pretty_max_monoid)
    if !isnothing(flat1393)
        write(pp, flat1393)
        return nothing
    else
        _dollar_dollar = msg
        fields1391 = _dollar_dollar.var"#type"
        unwrapped_fields1392 = fields1391
        write(pp, "(max")
        indent_sexp!(pp)
        newline(pp)
        pretty_type(pp, unwrapped_fields1392)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_sum_monoid(pp::PrettyPrinter, msg::Proto.SumMonoid)
    flat1396 = try_flat(pp, msg, pretty_sum_monoid)
    if !isnothing(flat1396)
        write(pp, flat1396)
        return nothing
    else
        _dollar_dollar = msg
        fields1394 = _dollar_dollar.var"#type"
        unwrapped_fields1395 = fields1394
        write(pp, "(sum")
        indent_sexp!(pp)
        newline(pp)
        pretty_type(pp, unwrapped_fields1395)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_monus_def(pp::PrettyPrinter, msg::Proto.MonusDef)
    flat1404 = try_flat(pp, msg, pretty_monus_def)
    if !isnothing(flat1404)
        write(pp, flat1404)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.attrs)
            _t1874 = _dollar_dollar.attrs
        else
            _t1874 = nothing
        end
        fields1397 = (_dollar_dollar.monoid, _dollar_dollar.name, (_dollar_dollar.body, _dollar_dollar.value_arity,), _t1874,)
        unwrapped_fields1398 = fields1397
        write(pp, "(monus")
        indent_sexp!(pp)
        newline(pp)
        field1399 = unwrapped_fields1398[1]
        pretty_monoid(pp, field1399)
        newline(pp)
        field1400 = unwrapped_fields1398[2]
        pretty_relation_id(pp, field1400)
        newline(pp)
        field1401 = unwrapped_fields1398[3]
        pretty_abstraction_with_arity(pp, field1401)
        field1402 = unwrapped_fields1398[4]
        if !isnothing(field1402)
            newline(pp)
            opt_val1403 = field1402
            pretty_attrs(pp, opt_val1403)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_constraint(pp::PrettyPrinter, msg::Proto.Constraint)
    flat1411 = try_flat(pp, msg, pretty_constraint)
    if !isnothing(flat1411)
        write(pp, flat1411)
        return nothing
    else
        _dollar_dollar = msg
        fields1405 = (_dollar_dollar.name, _get_oneof_field(_dollar_dollar, :functional_dependency).guard, _get_oneof_field(_dollar_dollar, :functional_dependency).keys, _get_oneof_field(_dollar_dollar, :functional_dependency).values,)
        unwrapped_fields1406 = fields1405
        write(pp, "(functional_dependency")
        indent_sexp!(pp)
        newline(pp)
        field1407 = unwrapped_fields1406[1]
        pretty_relation_id(pp, field1407)
        newline(pp)
        field1408 = unwrapped_fields1406[2]
        pretty_abstraction(pp, field1408)
        newline(pp)
        field1409 = unwrapped_fields1406[3]
        pretty_functional_dependency_keys(pp, field1409)
        newline(pp)
        field1410 = unwrapped_fields1406[4]
        pretty_functional_dependency_values(pp, field1410)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_functional_dependency_keys(pp::PrettyPrinter, msg::Vector{Proto.Var})
    flat1415 = try_flat(pp, msg, pretty_functional_dependency_keys)
    if !isnothing(flat1415)
        write(pp, flat1415)
        return nothing
    else
        fields1412 = msg
        write(pp, "(keys")
        indent_sexp!(pp)
        if !isempty(fields1412)
            newline(pp)
            for (i1875, elem1413) in enumerate(fields1412)
                i1414 = i1875 - 1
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

function pretty_functional_dependency_values(pp::PrettyPrinter, msg::Vector{Proto.Var})
    flat1419 = try_flat(pp, msg, pretty_functional_dependency_values)
    if !isnothing(flat1419)
        write(pp, flat1419)
        return nothing
    else
        fields1416 = msg
        write(pp, "(values")
        indent_sexp!(pp)
        if !isempty(fields1416)
            newline(pp)
            for (i1876, elem1417) in enumerate(fields1416)
                i1418 = i1876 - 1
                if (i1418 > 0)
                    newline(pp)
                end
                pretty_var(pp, elem1417)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_data(pp::PrettyPrinter, msg::Proto.Data)
    flat1428 = try_flat(pp, msg, pretty_data)
    if !isnothing(flat1428)
        write(pp, flat1428)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("edb"))
            _t1877 = _get_oneof_field(_dollar_dollar, :edb)
        else
            _t1877 = nothing
        end
        deconstruct_result1426 = _t1877
        if !isnothing(deconstruct_result1426)
            unwrapped1427 = deconstruct_result1426
            pretty_edb(pp, unwrapped1427)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("betree_relation"))
                _t1878 = _get_oneof_field(_dollar_dollar, :betree_relation)
            else
                _t1878 = nothing
            end
            deconstruct_result1424 = _t1878
            if !isnothing(deconstruct_result1424)
                unwrapped1425 = deconstruct_result1424
                pretty_betree_relation(pp, unwrapped1425)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("csv_data"))
                    _t1879 = _get_oneof_field(_dollar_dollar, :csv_data)
                else
                    _t1879 = nothing
                end
                deconstruct_result1422 = _t1879
                if !isnothing(deconstruct_result1422)
                    unwrapped1423 = deconstruct_result1422
                    pretty_csv_data(pp, unwrapped1423)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("iceberg_data"))
                        _t1880 = _get_oneof_field(_dollar_dollar, :iceberg_data)
                    else
                        _t1880 = nothing
                    end
                    deconstruct_result1420 = _t1880
                    if !isnothing(deconstruct_result1420)
                        unwrapped1421 = deconstruct_result1420
                        pretty_iceberg_data(pp, unwrapped1421)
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
    flat1434 = try_flat(pp, msg, pretty_edb)
    if !isnothing(flat1434)
        write(pp, flat1434)
        return nothing
    else
        _dollar_dollar = msg
        fields1429 = (_dollar_dollar.target_id, _dollar_dollar.path, _dollar_dollar.types,)
        unwrapped_fields1430 = fields1429
        write(pp, "(edb")
        indent_sexp!(pp)
        newline(pp)
        field1431 = unwrapped_fields1430[1]
        pretty_relation_id(pp, field1431)
        newline(pp)
        field1432 = unwrapped_fields1430[2]
        pretty_edb_path(pp, field1432)
        newline(pp)
        field1433 = unwrapped_fields1430[3]
        pretty_edb_types(pp, field1433)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_edb_path(pp::PrettyPrinter, msg::Vector{String})
    flat1438 = try_flat(pp, msg, pretty_edb_path)
    if !isnothing(flat1438)
        write(pp, flat1438)
        return nothing
    else
        fields1435 = msg
        write(pp, "[")
        indent!(pp)
        for (i1881, elem1436) in enumerate(fields1435)
            i1437 = i1881 - 1
            if (i1437 > 0)
                newline(pp)
            end
            write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, elem1436))
        end
        dedent!(pp)
        write(pp, "]")
    end
    return nothing
end

function pretty_edb_types(pp::PrettyPrinter, msg::Vector{Proto.var"#Type"})
    flat1442 = try_flat(pp, msg, pretty_edb_types)
    if !isnothing(flat1442)
        write(pp, flat1442)
        return nothing
    else
        fields1439 = msg
        write(pp, "[")
        indent!(pp)
        for (i1882, elem1440) in enumerate(fields1439)
            i1441 = i1882 - 1
            if (i1441 > 0)
                newline(pp)
            end
            pretty_type(pp, elem1440)
        end
        dedent!(pp)
        write(pp, "]")
    end
    return nothing
end

function pretty_betree_relation(pp::PrettyPrinter, msg::Proto.BeTreeRelation)
    flat1447 = try_flat(pp, msg, pretty_betree_relation)
    if !isnothing(flat1447)
        write(pp, flat1447)
        return nothing
    else
        _dollar_dollar = msg
        fields1443 = (_dollar_dollar.name, _dollar_dollar.relation_info,)
        unwrapped_fields1444 = fields1443
        write(pp, "(betree_relation")
        indent_sexp!(pp)
        newline(pp)
        field1445 = unwrapped_fields1444[1]
        pretty_relation_id(pp, field1445)
        newline(pp)
        field1446 = unwrapped_fields1444[2]
        pretty_betree_info(pp, field1446)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_betree_info(pp::PrettyPrinter, msg::Proto.BeTreeInfo)
    flat1453 = try_flat(pp, msg, pretty_betree_info)
    if !isnothing(flat1453)
        write(pp, flat1453)
        return nothing
    else
        _dollar_dollar = msg
        _t1883 = deconstruct_betree_info_config(pp, _dollar_dollar)
        fields1448 = (_dollar_dollar.key_types, _dollar_dollar.value_types, _t1883,)
        unwrapped_fields1449 = fields1448
        write(pp, "(betree_info")
        indent_sexp!(pp)
        newline(pp)
        field1450 = unwrapped_fields1449[1]
        pretty_betree_info_key_types(pp, field1450)
        newline(pp)
        field1451 = unwrapped_fields1449[2]
        pretty_betree_info_value_types(pp, field1451)
        newline(pp)
        field1452 = unwrapped_fields1449[3]
        pretty_config_dict(pp, field1452)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_betree_info_key_types(pp::PrettyPrinter, msg::Vector{Proto.var"#Type"})
    flat1457 = try_flat(pp, msg, pretty_betree_info_key_types)
    if !isnothing(flat1457)
        write(pp, flat1457)
        return nothing
    else
        fields1454 = msg
        write(pp, "(key_types")
        indent_sexp!(pp)
        if !isempty(fields1454)
            newline(pp)
            for (i1884, elem1455) in enumerate(fields1454)
                i1456 = i1884 - 1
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

function pretty_betree_info_value_types(pp::PrettyPrinter, msg::Vector{Proto.var"#Type"})
    flat1461 = try_flat(pp, msg, pretty_betree_info_value_types)
    if !isnothing(flat1461)
        write(pp, flat1461)
        return nothing
    else
        fields1458 = msg
        write(pp, "(value_types")
        indent_sexp!(pp)
        if !isempty(fields1458)
            newline(pp)
            for (i1885, elem1459) in enumerate(fields1458)
                i1460 = i1885 - 1
                if (i1460 > 0)
                    newline(pp)
                end
                pretty_type(pp, elem1459)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csv_data(pp::PrettyPrinter, msg::Proto.CSVData)
    flat1471 = try_flat(pp, msg, pretty_csv_data)
    if !isnothing(flat1471)
        write(pp, flat1471)
        return nothing
    else
        _dollar_dollar = msg
        _t1886 = deconstruct_csv_data_columns_optional(pp, _dollar_dollar)
        _t1887 = deconstruct_csv_data_relations_optional(pp, _dollar_dollar)
        fields1462 = (_dollar_dollar.locator, _dollar_dollar.config, _t1886, _t1887, _dollar_dollar.asof,)
        unwrapped_fields1463 = fields1462
        write(pp, "(csv_data")
        indent_sexp!(pp)
        newline(pp)
        field1464 = unwrapped_fields1463[1]
        pretty_csvlocator(pp, field1464)
        newline(pp)
        field1465 = unwrapped_fields1463[2]
        pretty_csv_config(pp, field1465)
        field1466 = unwrapped_fields1463[3]
        if !isnothing(field1466)
            newline(pp)
            opt_val1467 = field1466
            pretty_gnf_columns(pp, opt_val1467)
        end
        field1468 = unwrapped_fields1463[4]
        if !isnothing(field1468)
            newline(pp)
            opt_val1469 = field1468
            pretty_target_relations(pp, opt_val1469)
        end
        newline(pp)
        field1470 = unwrapped_fields1463[5]
        pretty_csv_asof(pp, field1470)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csvlocator(pp::PrettyPrinter, msg::Proto.CSVLocator)
    flat1480 = try_flat(pp, msg, pretty_csvlocator)
    if !isnothing(flat1480)
        write(pp, flat1480)
        return nothing
    else
        _dollar_dollar = msg
        if !isempty(_dollar_dollar.paths)
            _t1888 = _dollar_dollar.paths
        else
            _t1888 = nothing
        end
        if String(copy(_dollar_dollar.inline_data)) != ""
            _t1889 = String(copy(_dollar_dollar.inline_data))
        else
            _t1889 = nothing
        end
        if _dollar_dollar.skip_missing_files
            _t1890 = true
        else
            _t1890 = nothing
        end
        fields1472 = (_t1888, _t1889, _t1890,)
        unwrapped_fields1473 = fields1472
        write(pp, "(csv_locator")
        indent_sexp!(pp)
        field1474 = unwrapped_fields1473[1]
        if !isnothing(field1474)
            newline(pp)
            opt_val1475 = field1474
            pretty_csv_locator_paths(pp, opt_val1475)
        end
        field1476 = unwrapped_fields1473[2]
        if !isnothing(field1476)
            newline(pp)
            opt_val1477 = field1476
            pretty_csv_locator_inline_data(pp, opt_val1477)
        end
        field1478 = unwrapped_fields1473[3]
        if !isnothing(field1478)
            newline(pp)
            opt_val1479 = field1478
            pretty_csv_locator_skip_missing_files(pp, opt_val1479)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csv_locator_paths(pp::PrettyPrinter, msg::Vector{String})
    flat1484 = try_flat(pp, msg, pretty_csv_locator_paths)
    if !isnothing(flat1484)
        write(pp, flat1484)
        return nothing
    else
        fields1481 = msg
        write(pp, "(paths")
        indent_sexp!(pp)
        if !isempty(fields1481)
            newline(pp)
            for (i1891, elem1482) in enumerate(fields1481)
                i1483 = i1891 - 1
                if (i1483 > 0)
                    newline(pp)
                end
                write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, elem1482))
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csv_locator_inline_data(pp::PrettyPrinter, msg::String)
    flat1486 = try_flat(pp, msg, pretty_csv_locator_inline_data)
    if !isnothing(flat1486)
        write(pp, flat1486)
        return nothing
    else
        fields1485 = msg
        write(pp, "(inline_data")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(pp, fields1485))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csv_locator_skip_missing_files(pp::PrettyPrinter, msg::Bool)
    flat1488 = try_flat(pp, msg, pretty_csv_locator_skip_missing_files)
    if !isnothing(flat1488)
        write(pp, flat1488)
        return nothing
    else
        fields1487 = msg
        write(pp, "(skip_missing_files")
        indent_sexp!(pp)
        newline(pp)
        pretty_boolean_value(pp, fields1487)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csv_config(pp::PrettyPrinter, msg::Proto.CSVConfig)
    flat1494 = try_flat(pp, msg, pretty_csv_config)
    if !isnothing(flat1494)
        write(pp, flat1494)
        return nothing
    else
        _dollar_dollar = msg
        _t1892 = deconstruct_csv_config(pp, _dollar_dollar)
        _t1893 = deconstruct_csv_storage_integration_optional(pp, _dollar_dollar)
        fields1489 = (_t1892, _t1893,)
        unwrapped_fields1490 = fields1489
        write(pp, "(csv_config")
        indent_sexp!(pp)
        newline(pp)
        field1491 = unwrapped_fields1490[1]
        pretty_config_dict(pp, field1491)
        field1492 = unwrapped_fields1490[2]
        if !isnothing(field1492)
            newline(pp)
            opt_val1493 = field1492
            pretty__storage_integration(pp, opt_val1493)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty__storage_integration(pp::PrettyPrinter, msg::Vector{Tuple{String, Proto.Value}})
    flat1496 = try_flat(pp, msg, pretty__storage_integration)
    if !isnothing(flat1496)
        write(pp, flat1496)
        return nothing
    else
        fields1495 = msg
        write(pp, "(storage_integration")
        indent_sexp!(pp)
        newline(pp)
        pretty_config_dict(pp, fields1495)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_gnf_columns(pp::PrettyPrinter, msg::Vector{Proto.GNFColumn})
    flat1500 = try_flat(pp, msg, pretty_gnf_columns)
    if !isnothing(flat1500)
        write(pp, flat1500)
        return nothing
    else
        fields1497 = msg
        write(pp, "(columns")
        indent_sexp!(pp)
        if !isempty(fields1497)
            newline(pp)
            for (i1894, elem1498) in enumerate(fields1497)
                i1499 = i1894 - 1
                if (i1499 > 0)
                    newline(pp)
                end
                pretty_gnf_column(pp, elem1498)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_gnf_column(pp::PrettyPrinter, msg::Proto.GNFColumn)
    flat1509 = try_flat(pp, msg, pretty_gnf_column)
    if !isnothing(flat1509)
        write(pp, flat1509)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("target_id"))
            _t1895 = _dollar_dollar.target_id
        else
            _t1895 = nothing
        end
        fields1501 = (_dollar_dollar.column_path, _t1895, _dollar_dollar.types,)
        unwrapped_fields1502 = fields1501
        write(pp, "(column")
        indent_sexp!(pp)
        newline(pp)
        field1503 = unwrapped_fields1502[1]
        pretty_gnf_column_path(pp, field1503)
        field1504 = unwrapped_fields1502[2]
        if !isnothing(field1504)
            newline(pp)
            opt_val1505 = field1504
            pretty_relation_id(pp, opt_val1505)
        end
        newline(pp)
        write(pp, "[")
        field1506 = unwrapped_fields1502[3]
        for (i1896, elem1507) in enumerate(field1506)
            i1508 = i1896 - 1
            if (i1508 > 0)
                newline(pp)
            end
            pretty_type(pp, elem1507)
        end
        write(pp, "]")
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_gnf_column_path(pp::PrettyPrinter, msg::Vector{String})
    flat1516 = try_flat(pp, msg, pretty_gnf_column_path)
    if !isnothing(flat1516)
        write(pp, flat1516)
        return nothing
    else
        _dollar_dollar = msg
        if length(_dollar_dollar) == 1
            _t1897 = _dollar_dollar[1]
        else
            _t1897 = nothing
        end
        deconstruct_result1514 = _t1897
        if !isnothing(deconstruct_result1514)
            unwrapped1515 = deconstruct_result1514
            write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped1515))
        else
            _dollar_dollar = msg
            if length(_dollar_dollar) != 1
                _t1898 = _dollar_dollar
            else
                _t1898 = nothing
            end
            deconstruct_result1510 = _t1898
            if !isnothing(deconstruct_result1510)
                unwrapped1511 = deconstruct_result1510
                write(pp, "[")
                indent!(pp)
                for (i1899, elem1512) in enumerate(unwrapped1511)
                    i1513 = i1899 - 1
                    if (i1513 > 0)
                        newline(pp)
                    end
                    write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, elem1512))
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
    flat1523 = try_flat(pp, msg, pretty_target_relations)
    if !isnothing(flat1523)
        write(pp, flat1523)
        return nothing
    else
        _dollar_dollar = msg
        _t1900 = deconstruct_relation_keys(pp, _dollar_dollar)
        _t1901 = deconstruct_load_errors_optional(pp, _dollar_dollar)
        fields1517 = (_t1900, _dollar_dollar, _t1901,)
        unwrapped_fields1518 = fields1517
        write(pp, "(relations")
        indent_sexp!(pp)
        newline(pp)
        field1519 = unwrapped_fields1518[1]
        pretty_relation_keys(pp, field1519)
        newline(pp)
        field1520 = unwrapped_fields1518[2]
        pretty_relation_body(pp, field1520)
        field1521 = unwrapped_fields1518[3]
        if !isnothing(field1521)
            newline(pp)
            opt_val1522 = field1521
            pretty_load_errors(pp, opt_val1522)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_relation_keys(pp::PrettyPrinter, msg::Tuple{Vector{Proto.NamedColumn}, Bool})
    flat1530 = try_flat(pp, msg, pretty_relation_keys)
    if !isnothing(flat1530)
        write(pp, flat1530)
        return nothing
    else
        _dollar_dollar = msg
        if !_dollar_dollar[2]
            _t1902 = _dollar_dollar[1]
        else
            _t1902 = nothing
        end
        deconstruct_result1526 = _t1902
        if !isnothing(deconstruct_result1526)
            unwrapped1527 = deconstruct_result1526
            write(pp, "(keys")
            indent_sexp!(pp)
            if !isempty(unwrapped1527)
                newline(pp)
                for (i1903, elem1528) in enumerate(unwrapped1527)
                    i1529 = i1903 - 1
                    if (i1529 > 0)
                        newline(pp)
                    end
                    pretty_named_column(pp, elem1528)
                end
            end
            dedent!(pp)
            write(pp, ")")
        else
            _dollar_dollar = msg
            if _dollar_dollar[2]
                _t1904 = ()
            else
                _t1904 = nothing
            end
            deconstruct_result1524 = _t1904
            if !isnothing(deconstruct_result1524)
                unwrapped1525 = deconstruct_result1524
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
    flat1535 = try_flat(pp, msg, pretty_named_column)
    if !isnothing(flat1535)
        write(pp, flat1535)
        return nothing
    else
        _dollar_dollar = msg
        fields1531 = (_dollar_dollar.name, _dollar_dollar.var"#type",)
        unwrapped_fields1532 = fields1531
        write(pp, "(column")
        indent_sexp!(pp)
        newline(pp)
        field1533 = unwrapped_fields1532[1]
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, field1533))
        newline(pp)
        field1534 = unwrapped_fields1532[2]
        pretty_type(pp, field1534)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_relation_body(pp::PrettyPrinter, msg::Proto.TargetRelations)
    flat1542 = try_flat(pp, msg, pretty_relation_body)
    if !isnothing(flat1542)
        write(pp, flat1542)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("plain"))
            _t1905 = _get_oneof_field(_dollar_dollar, :plain).targets
        else
            _t1905 = nothing
        end
        deconstruct_result1540 = _t1905
        if !isnothing(deconstruct_result1540)
            unwrapped1541 = deconstruct_result1540
            pretty_non_cdc_relations(pp, unwrapped1541)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("cdc"))
                _t1906 = (_get_oneof_field(_dollar_dollar, :cdc).inserts, _get_oneof_field(_dollar_dollar, :cdc).deletes,)
            else
                _t1906 = nothing
            end
            deconstruct_result1536 = _t1906
            if !isnothing(deconstruct_result1536)
                unwrapped1537 = deconstruct_result1536
                field1538 = unwrapped1537[1]
                pretty_cdc_inserts(pp, field1538)
                write(pp, " ")
                field1539 = unwrapped1537[2]
                pretty_cdc_deletes(pp, field1539)
            else
                throw(ParseError("No matching rule for relation_body"))
            end
        end
    end
    return nothing
end

function pretty_non_cdc_relations(pp::PrettyPrinter, msg::Vector{Proto.TargetRelation})
    flat1546 = try_flat(pp, msg, pretty_non_cdc_relations)
    if !isnothing(flat1546)
        write(pp, flat1546)
        return nothing
    else
        fields1543 = msg
        for (i1907, elem1544) in enumerate(fields1543)
            i1545 = i1907 - 1
            if (i1545 > 0)
                newline(pp)
            end
            pretty_target_relation(pp, elem1544)
        end
    end
    return nothing
end

function pretty_target_relation(pp::PrettyPrinter, msg::Proto.TargetRelation)
    flat1553 = try_flat(pp, msg, pretty_target_relation)
    if !isnothing(flat1553)
        write(pp, flat1553)
        return nothing
    else
        _dollar_dollar = msg
        fields1547 = (_dollar_dollar.target_id, _dollar_dollar.values,)
        unwrapped_fields1548 = fields1547
        write(pp, "(relation")
        indent_sexp!(pp)
        newline(pp)
        field1549 = unwrapped_fields1548[1]
        pretty_relation_id(pp, field1549)
        field1550 = unwrapped_fields1548[2]
        if !isempty(field1550)
            newline(pp)
            for (i1908, elem1551) in enumerate(field1550)
                i1552 = i1908 - 1
                if (i1552 > 0)
                    newline(pp)
                end
                pretty_named_column(pp, elem1551)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_cdc_inserts(pp::PrettyPrinter, msg::Vector{Proto.TargetRelation})
    flat1557 = try_flat(pp, msg, pretty_cdc_inserts)
    if !isnothing(flat1557)
        write(pp, flat1557)
        return nothing
    else
        fields1554 = msg
        write(pp, "(inserts")
        indent_sexp!(pp)
        if !isempty(fields1554)
            newline(pp)
            for (i1909, elem1555) in enumerate(fields1554)
                i1556 = i1909 - 1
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

function pretty_cdc_deletes(pp::PrettyPrinter, msg::Vector{Proto.TargetRelation})
    flat1561 = try_flat(pp, msg, pretty_cdc_deletes)
    if !isnothing(flat1561)
        write(pp, flat1561)
        return nothing
    else
        fields1558 = msg
        write(pp, "(deletes")
        indent_sexp!(pp)
        if !isempty(fields1558)
            newline(pp)
            for (i1910, elem1559) in enumerate(fields1558)
                i1560 = i1910 - 1
                if (i1560 > 0)
                    newline(pp)
                end
                pretty_target_relation(pp, elem1559)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_load_errors(pp::PrettyPrinter, msg::Proto.RelationId)
    flat1563 = try_flat(pp, msg, pretty_load_errors)
    if !isnothing(flat1563)
        write(pp, flat1563)
        return nothing
    else
        fields1562 = msg
        write(pp, "(load_errors")
        indent_sexp!(pp)
        newline(pp)
        pretty_relation_id(pp, fields1562)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_csv_asof(pp::PrettyPrinter, msg::String)
    flat1565 = try_flat(pp, msg, pretty_csv_asof)
    if !isnothing(flat1565)
        write(pp, flat1565)
        return nothing
    else
        fields1564 = msg
        write(pp, "(asof")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1564))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_data(pp::PrettyPrinter, msg::Proto.IcebergData)
    flat1579 = try_flat(pp, msg, pretty_iceberg_data)
    if !isnothing(flat1579)
        write(pp, flat1579)
        return nothing
    else
        _dollar_dollar = msg
        _t1911 = deconstruct_iceberg_data_columns_optional(pp, _dollar_dollar)
        _t1912 = deconstruct_iceberg_data_relations_optional(pp, _dollar_dollar)
        _t1913 = deconstruct_iceberg_data_from_snapshot_optional(pp, _dollar_dollar)
        _t1914 = deconstruct_iceberg_data_to_snapshot_optional(pp, _dollar_dollar)
        fields1566 = (_dollar_dollar.locator, _dollar_dollar.config, _t1911, _t1912, _t1913, _t1914, _dollar_dollar.returns_delta,)
        unwrapped_fields1567 = fields1566
        write(pp, "(iceberg_data")
        indent_sexp!(pp)
        newline(pp)
        field1568 = unwrapped_fields1567[1]
        pretty_iceberg_locator(pp, field1568)
        newline(pp)
        field1569 = unwrapped_fields1567[2]
        pretty_iceberg_catalog_config(pp, field1569)
        field1570 = unwrapped_fields1567[3]
        if !isnothing(field1570)
            newline(pp)
            opt_val1571 = field1570
            pretty_gnf_columns(pp, opt_val1571)
        end
        field1572 = unwrapped_fields1567[4]
        if !isnothing(field1572)
            newline(pp)
            opt_val1573 = field1572
            pretty_target_relations(pp, opt_val1573)
        end
        field1574 = unwrapped_fields1567[5]
        if !isnothing(field1574)
            newline(pp)
            opt_val1575 = field1574
            pretty_iceberg_from_snapshot(pp, opt_val1575)
        end
        field1576 = unwrapped_fields1567[6]
        if !isnothing(field1576)
            newline(pp)
            opt_val1577 = field1576
            pretty_iceberg_to_snapshot(pp, opt_val1577)
        end
        newline(pp)
        field1578 = unwrapped_fields1567[7]
        pretty_boolean_value(pp, field1578)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_locator(pp::PrettyPrinter, msg::Proto.IcebergLocator)
    flat1585 = try_flat(pp, msg, pretty_iceberg_locator)
    if !isnothing(flat1585)
        write(pp, flat1585)
        return nothing
    else
        _dollar_dollar = msg
        fields1580 = (_dollar_dollar.table_name, _dollar_dollar.namespace, _dollar_dollar.warehouse,)
        unwrapped_fields1581 = fields1580
        write(pp, "(iceberg_locator")
        indent_sexp!(pp)
        newline(pp)
        field1582 = unwrapped_fields1581[1]
        pretty_iceberg_locator_table_name(pp, field1582)
        newline(pp)
        field1583 = unwrapped_fields1581[2]
        pretty_iceberg_locator_namespace(pp, field1583)
        newline(pp)
        field1584 = unwrapped_fields1581[3]
        pretty_iceberg_locator_warehouse(pp, field1584)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_locator_table_name(pp::PrettyPrinter, msg::String)
    flat1587 = try_flat(pp, msg, pretty_iceberg_locator_table_name)
    if !isnothing(flat1587)
        write(pp, flat1587)
        return nothing
    else
        fields1586 = msg
        write(pp, "(table_name")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1586))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_locator_namespace(pp::PrettyPrinter, msg::Vector{String})
    flat1591 = try_flat(pp, msg, pretty_iceberg_locator_namespace)
    if !isnothing(flat1591)
        write(pp, flat1591)
        return nothing
    else
        fields1588 = msg
        write(pp, "(namespace")
        indent_sexp!(pp)
        if !isempty(fields1588)
            newline(pp)
            for (i1915, elem1589) in enumerate(fields1588)
                i1590 = i1915 - 1
                if (i1590 > 0)
                    newline(pp)
                end
                write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, elem1589))
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_locator_warehouse(pp::PrettyPrinter, msg::String)
    flat1593 = try_flat(pp, msg, pretty_iceberg_locator_warehouse)
    if !isnothing(flat1593)
        write(pp, flat1593)
        return nothing
    else
        fields1592 = msg
        write(pp, "(warehouse")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1592))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_catalog_config(pp::PrettyPrinter, msg::Proto.IcebergCatalogConfig)
    flat1601 = try_flat(pp, msg, pretty_iceberg_catalog_config)
    if !isnothing(flat1601)
        write(pp, flat1601)
        return nothing
    else
        _dollar_dollar = msg
        _t1916 = deconstruct_iceberg_catalog_config_scope_optional(pp, _dollar_dollar)
        fields1594 = (_dollar_dollar.catalog_uri, _t1916, sort([(k, v) for (k, v) in _dollar_dollar.properties]), sort([(k, v) for (k, v) in _dollar_dollar.auth_properties]),)
        unwrapped_fields1595 = fields1594
        write(pp, "(iceberg_catalog_config")
        indent_sexp!(pp)
        newline(pp)
        field1596 = unwrapped_fields1595[1]
        pretty_iceberg_catalog_uri(pp, field1596)
        field1597 = unwrapped_fields1595[2]
        if !isnothing(field1597)
            newline(pp)
            opt_val1598 = field1597
            pretty_iceberg_catalog_config_scope(pp, opt_val1598)
        end
        newline(pp)
        field1599 = unwrapped_fields1595[3]
        pretty_iceberg_properties(pp, field1599)
        newline(pp)
        field1600 = unwrapped_fields1595[4]
        pretty_iceberg_auth_properties(pp, field1600)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_catalog_uri(pp::PrettyPrinter, msg::String)
    flat1603 = try_flat(pp, msg, pretty_iceberg_catalog_uri)
    if !isnothing(flat1603)
        write(pp, flat1603)
        return nothing
    else
        fields1602 = msg
        write(pp, "(catalog_uri")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1602))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_catalog_config_scope(pp::PrettyPrinter, msg::String)
    flat1605 = try_flat(pp, msg, pretty_iceberg_catalog_config_scope)
    if !isnothing(flat1605)
        write(pp, flat1605)
        return nothing
    else
        fields1604 = msg
        write(pp, "(scope")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1604))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_properties(pp::PrettyPrinter, msg::Vector{Tuple{String, String}})
    flat1609 = try_flat(pp, msg, pretty_iceberg_properties)
    if !isnothing(flat1609)
        write(pp, flat1609)
        return nothing
    else
        fields1606 = msg
        write(pp, "(properties")
        indent_sexp!(pp)
        if !isempty(fields1606)
            newline(pp)
            for (i1917, elem1607) in enumerate(fields1606)
                i1608 = i1917 - 1
                if (i1608 > 0)
                    newline(pp)
                end
                pretty_iceberg_property_entry(pp, elem1607)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_property_entry(pp::PrettyPrinter, msg::Tuple{String, String})
    flat1614 = try_flat(pp, msg, pretty_iceberg_property_entry)
    if !isnothing(flat1614)
        write(pp, flat1614)
        return nothing
    else
        _dollar_dollar = msg
        fields1610 = (_dollar_dollar[1], _dollar_dollar[2],)
        unwrapped_fields1611 = fields1610
        write(pp, "(prop")
        indent_sexp!(pp)
        newline(pp)
        field1612 = unwrapped_fields1611[1]
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, field1612))
        newline(pp)
        field1613 = unwrapped_fields1611[2]
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, field1613))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_auth_properties(pp::PrettyPrinter, msg::Vector{Tuple{String, String}})
    flat1618 = try_flat(pp, msg, pretty_iceberg_auth_properties)
    if !isnothing(flat1618)
        write(pp, flat1618)
        return nothing
    else
        fields1615 = msg
        write(pp, "(auth_properties")
        indent_sexp!(pp)
        if !isempty(fields1615)
            newline(pp)
            for (i1918, elem1616) in enumerate(fields1615)
                i1617 = i1918 - 1
                if (i1617 > 0)
                    newline(pp)
                end
                pretty_iceberg_masked_property_entry(pp, elem1616)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_masked_property_entry(pp::PrettyPrinter, msg::Tuple{String, String})
    flat1623 = try_flat(pp, msg, pretty_iceberg_masked_property_entry)
    if !isnothing(flat1623)
        write(pp, flat1623)
        return nothing
    else
        _dollar_dollar = msg
        _t1919 = mask_secret_value(pp, _dollar_dollar)
        fields1619 = (_dollar_dollar[1], _t1919,)
        unwrapped_fields1620 = fields1619
        write(pp, "(prop")
        indent_sexp!(pp)
        newline(pp)
        field1621 = unwrapped_fields1620[1]
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, field1621))
        newline(pp)
        field1622 = unwrapped_fields1620[2]
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, field1622))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_from_snapshot(pp::PrettyPrinter, msg::String)
    flat1625 = try_flat(pp, msg, pretty_iceberg_from_snapshot)
    if !isnothing(flat1625)
        write(pp, flat1625)
        return nothing
    else
        fields1624 = msg
        write(pp, "(from_snapshot")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1624))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_to_snapshot(pp::PrettyPrinter, msg::String)
    flat1627 = try_flat(pp, msg, pretty_iceberg_to_snapshot)
    if !isnothing(flat1627)
        write(pp, flat1627)
        return nothing
    else
        fields1626 = msg
        write(pp, "(to_snapshot")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1626))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_undefine(pp::PrettyPrinter, msg::Proto.Undefine)
    flat1630 = try_flat(pp, msg, pretty_undefine)
    if !isnothing(flat1630)
        write(pp, flat1630)
        return nothing
    else
        _dollar_dollar = msg
        fields1628 = _dollar_dollar.fragment_id
        unwrapped_fields1629 = fields1628
        write(pp, "(undefine")
        indent_sexp!(pp)
        newline(pp)
        pretty_fragment_id(pp, unwrapped_fields1629)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_context(pp::PrettyPrinter, msg::Proto.Context)
    flat1635 = try_flat(pp, msg, pretty_context)
    if !isnothing(flat1635)
        write(pp, flat1635)
        return nothing
    else
        _dollar_dollar = msg
        fields1631 = _dollar_dollar.relations
        unwrapped_fields1632 = fields1631
        write(pp, "(context")
        indent_sexp!(pp)
        if !isempty(unwrapped_fields1632)
            newline(pp)
            for (i1920, elem1633) in enumerate(unwrapped_fields1632)
                i1634 = i1920 - 1
                if (i1634 > 0)
                    newline(pp)
                end
                pretty_relation_id(pp, elem1633)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_snapshot(pp::PrettyPrinter, msg::Proto.Snapshot)
    flat1642 = try_flat(pp, msg, pretty_snapshot)
    if !isnothing(flat1642)
        write(pp, flat1642)
        return nothing
    else
        _dollar_dollar = msg
        fields1636 = (_dollar_dollar.prefix, _dollar_dollar.mappings,)
        unwrapped_fields1637 = fields1636
        write(pp, "(snapshot")
        indent_sexp!(pp)
        newline(pp)
        field1638 = unwrapped_fields1637[1]
        pretty_edb_path(pp, field1638)
        field1639 = unwrapped_fields1637[2]
        if !isempty(field1639)
            newline(pp)
            for (i1921, elem1640) in enumerate(field1639)
                i1641 = i1921 - 1
                if (i1641 > 0)
                    newline(pp)
                end
                pretty_snapshot_mapping(pp, elem1640)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_snapshot_mapping(pp::PrettyPrinter, msg::Proto.SnapshotMapping)
    flat1647 = try_flat(pp, msg, pretty_snapshot_mapping)
    if !isnothing(flat1647)
        write(pp, flat1647)
        return nothing
    else
        _dollar_dollar = msg
        fields1643 = (_dollar_dollar.destination_path, _dollar_dollar.source_relation,)
        unwrapped_fields1644 = fields1643
        field1645 = unwrapped_fields1644[1]
        pretty_edb_path(pp, field1645)
        write(pp, " ")
        field1646 = unwrapped_fields1644[2]
        pretty_relation_id(pp, field1646)
    end
    return nothing
end

function pretty_epoch_reads(pp::PrettyPrinter, msg::Vector{Proto.Read})
    flat1651 = try_flat(pp, msg, pretty_epoch_reads)
    if !isnothing(flat1651)
        write(pp, flat1651)
        return nothing
    else
        fields1648 = msg
        write(pp, "(reads")
        indent_sexp!(pp)
        if !isempty(fields1648)
            newline(pp)
            for (i1922, elem1649) in enumerate(fields1648)
                i1650 = i1922 - 1
                if (i1650 > 0)
                    newline(pp)
                end
                pretty_read(pp, elem1649)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_read(pp::PrettyPrinter, msg::Proto.Read)
    flat1662 = try_flat(pp, msg, pretty_read)
    if !isnothing(flat1662)
        write(pp, flat1662)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("demand"))
            _t1923 = _get_oneof_field(_dollar_dollar, :demand)
        else
            _t1923 = nothing
        end
        deconstruct_result1660 = _t1923
        if !isnothing(deconstruct_result1660)
            unwrapped1661 = deconstruct_result1660
            pretty_demand(pp, unwrapped1661)
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("output"))
                _t1924 = _get_oneof_field(_dollar_dollar, :output)
            else
                _t1924 = nothing
            end
            deconstruct_result1658 = _t1924
            if !isnothing(deconstruct_result1658)
                unwrapped1659 = deconstruct_result1658
                pretty_output(pp, unwrapped1659)
            else
                _dollar_dollar = msg
                if _has_proto_field(_dollar_dollar, Symbol("what_if"))
                    _t1925 = _get_oneof_field(_dollar_dollar, :what_if)
                else
                    _t1925 = nothing
                end
                deconstruct_result1656 = _t1925
                if !isnothing(deconstruct_result1656)
                    unwrapped1657 = deconstruct_result1656
                    pretty_what_if(pp, unwrapped1657)
                else
                    _dollar_dollar = msg
                    if _has_proto_field(_dollar_dollar, Symbol("abort"))
                        _t1926 = _get_oneof_field(_dollar_dollar, :abort)
                    else
                        _t1926 = nothing
                    end
                    deconstruct_result1654 = _t1926
                    if !isnothing(deconstruct_result1654)
                        unwrapped1655 = deconstruct_result1654
                        pretty_abort(pp, unwrapped1655)
                    else
                        _dollar_dollar = msg
                        if _has_proto_field(_dollar_dollar, Symbol("#export"))
                            _t1927 = _get_oneof_field(_dollar_dollar, :var"#export")
                        else
                            _t1927 = nothing
                        end
                        deconstruct_result1652 = _t1927
                        if !isnothing(deconstruct_result1652)
                            unwrapped1653 = deconstruct_result1652
                            pretty_export(pp, unwrapped1653)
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
    flat1665 = try_flat(pp, msg, pretty_demand)
    if !isnothing(flat1665)
        write(pp, flat1665)
        return nothing
    else
        _dollar_dollar = msg
        fields1663 = _dollar_dollar.relation_id
        unwrapped_fields1664 = fields1663
        write(pp, "(demand")
        indent_sexp!(pp)
        newline(pp)
        pretty_relation_id(pp, unwrapped_fields1664)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_output(pp::PrettyPrinter, msg::Proto.Output)
    flat1670 = try_flat(pp, msg, pretty_output)
    if !isnothing(flat1670)
        write(pp, flat1670)
        return nothing
    else
        _dollar_dollar = msg
        fields1666 = (_dollar_dollar.name, _dollar_dollar.relation_id,)
        unwrapped_fields1667 = fields1666
        write(pp, "(output")
        indent_sexp!(pp)
        newline(pp)
        field1668 = unwrapped_fields1667[1]
        pretty_name(pp, field1668)
        newline(pp)
        field1669 = unwrapped_fields1667[2]
        pretty_relation_id(pp, field1669)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_what_if(pp::PrettyPrinter, msg::Proto.WhatIf)
    flat1675 = try_flat(pp, msg, pretty_what_if)
    if !isnothing(flat1675)
        write(pp, flat1675)
        return nothing
    else
        _dollar_dollar = msg
        fields1671 = (_dollar_dollar.branch, _dollar_dollar.epoch,)
        unwrapped_fields1672 = fields1671
        write(pp, "(what_if")
        indent_sexp!(pp)
        newline(pp)
        field1673 = unwrapped_fields1672[1]
        pretty_name(pp, field1673)
        newline(pp)
        field1674 = unwrapped_fields1672[2]
        pretty_epoch(pp, field1674)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_abort(pp::PrettyPrinter, msg::Proto.Abort)
    flat1681 = try_flat(pp, msg, pretty_abort)
    if !isnothing(flat1681)
        write(pp, flat1681)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar.name != "abort"
            _t1928 = _dollar_dollar.name
        else
            _t1928 = nothing
        end
        fields1676 = (_t1928, _dollar_dollar.relation_id,)
        unwrapped_fields1677 = fields1676
        write(pp, "(abort")
        indent_sexp!(pp)
        field1678 = unwrapped_fields1677[1]
        if !isnothing(field1678)
            newline(pp)
            opt_val1679 = field1678
            pretty_name(pp, opt_val1679)
        end
        newline(pp)
        field1680 = unwrapped_fields1677[2]
        pretty_relation_id(pp, field1680)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_export(pp::PrettyPrinter, msg::Proto.Export)
    flat1686 = try_flat(pp, msg, pretty_export)
    if !isnothing(flat1686)
        write(pp, flat1686)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("csv_config"))
            _t1929 = _get_oneof_field(_dollar_dollar, :csv_config)
        else
            _t1929 = nothing
        end
        deconstruct_result1684 = _t1929
        if !isnothing(deconstruct_result1684)
            unwrapped1685 = deconstruct_result1684
            write(pp, "(export")
            indent_sexp!(pp)
            newline(pp)
            pretty_export_csv_config(pp, unwrapped1685)
            dedent!(pp)
            write(pp, ")")
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("iceberg_config"))
                _t1930 = _get_oneof_field(_dollar_dollar, :iceberg_config)
            else
                _t1930 = nothing
            end
            deconstruct_result1682 = _t1930
            if !isnothing(deconstruct_result1682)
                unwrapped1683 = deconstruct_result1682
                write(pp, "(export_iceberg")
                indent_sexp!(pp)
                newline(pp)
                pretty_export_iceberg_config(pp, unwrapped1683)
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
    flat1699 = try_flat(pp, msg, pretty_export_csv_config)
    if !isnothing(flat1699)
        write(pp, flat1699)
        return nothing
    else
        _dollar_dollar = msg
        if length(_dollar_dollar.data_columns) == 0
            _t1932 = deconstruct_export_csv_output_location(pp, _dollar_dollar)
            if _dollar_dollar.exact_path
                _t1933 = true
            else
                _t1933 = nothing
            end
            _t1931 = (_t1932, _t1933, _dollar_dollar.csv_source, _dollar_dollar.csv_config,)
        else
            _t1931 = nothing
        end
        deconstruct_result1692 = _t1931
        if !isnothing(deconstruct_result1692)
            unwrapped1693 = deconstruct_result1692
            write(pp, "(export_csv_config_v2")
            indent_sexp!(pp)
            newline(pp)
            field1694 = unwrapped1693[1]
            pretty_export_csv_output_location(pp, field1694)
            field1695 = unwrapped1693[2]
            if !isnothing(field1695)
                newline(pp)
                opt_val1696 = field1695
                pretty_export_csv_exact_path(pp, opt_val1696)
            end
            newline(pp)
            field1697 = unwrapped1693[3]
            pretty_export_csv_source(pp, field1697)
            newline(pp)
            field1698 = unwrapped1693[4]
            pretty_csv_config(pp, field1698)
            dedent!(pp)
            write(pp, ")")
        else
            _dollar_dollar = msg
            if length(_dollar_dollar.data_columns) != 0
                _t1935 = deconstruct_export_csv_config(pp, _dollar_dollar)
                _t1934 = (_dollar_dollar.path, _dollar_dollar.data_columns, _t1935,)
            else
                _t1934 = nothing
            end
            deconstruct_result1687 = _t1934
            if !isnothing(deconstruct_result1687)
                unwrapped1688 = deconstruct_result1687
                write(pp, "(export_csv_config")
                indent_sexp!(pp)
                newline(pp)
                field1689 = unwrapped1688[1]
                pretty_export_csv_path(pp, field1689)
                newline(pp)
                field1690 = unwrapped1688[2]
                pretty_export_csv_columns_list(pp, field1690)
                newline(pp)
                field1691 = unwrapped1688[3]
                pretty_config_dict(pp, field1691)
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
    flat1704 = try_flat(pp, msg, pretty_export_csv_output_location)
    if !isnothing(flat1704)
        write(pp, flat1704)
        return nothing
    else
        _dollar_dollar = msg
        if _dollar_dollar[1] != ""
            _t1936 = _dollar_dollar[1]
        else
            _t1936 = nothing
        end
        deconstruct_result1702 = _t1936
        if !isnothing(deconstruct_result1702)
            unwrapped1703 = deconstruct_result1702
            write(pp, "(path")
            indent_sexp!(pp)
            newline(pp)
            write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, unwrapped1703))
            dedent!(pp)
            write(pp, ")")
        else
            _dollar_dollar = msg
            if _dollar_dollar[2] != ""
                _t1937 = _dollar_dollar[2]
            else
                _t1937 = nothing
            end
            deconstruct_result1700 = _t1937
            if !isnothing(deconstruct_result1700)
                unwrapped1701 = deconstruct_result1700
                write(pp, "(transaction_output_name")
                indent_sexp!(pp)
                newline(pp)
                pretty_name(pp, unwrapped1701)
                dedent!(pp)
                write(pp, ")")
            else
                throw(ParseError("No matching rule for export_csv_output_location"))
            end
        end
    end
    return nothing
end

function pretty_export_csv_exact_path(pp::PrettyPrinter, msg::Bool)
    flat1706 = try_flat(pp, msg, pretty_export_csv_exact_path)
    if !isnothing(flat1706)
        write(pp, flat1706)
        return nothing
    else
        fields1705 = msg
        write(pp, "(exact_path")
        indent_sexp!(pp)
        newline(pp)
        pretty_boolean_value(pp, fields1705)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_export_csv_source(pp::PrettyPrinter, msg::Proto.ExportCSVSource)
    flat1713 = try_flat(pp, msg, pretty_export_csv_source)
    if !isnothing(flat1713)
        write(pp, flat1713)
        return nothing
    else
        _dollar_dollar = msg
        if _has_proto_field(_dollar_dollar, Symbol("gnf_columns"))
            _t1938 = _get_oneof_field(_dollar_dollar, :gnf_columns).columns
        else
            _t1938 = nothing
        end
        deconstruct_result1709 = _t1938
        if !isnothing(deconstruct_result1709)
            unwrapped1710 = deconstruct_result1709
            write(pp, "(gnf_columns")
            indent_sexp!(pp)
            if !isempty(unwrapped1710)
                newline(pp)
                for (i1939, elem1711) in enumerate(unwrapped1710)
                    i1712 = i1939 - 1
                    if (i1712 > 0)
                        newline(pp)
                    end
                    pretty_export_csv_column(pp, elem1711)
                end
            end
            dedent!(pp)
            write(pp, ")")
        else
            _dollar_dollar = msg
            if _has_proto_field(_dollar_dollar, Symbol("table_def"))
                _t1940 = _get_oneof_field(_dollar_dollar, :table_def)
            else
                _t1940 = nothing
            end
            deconstruct_result1707 = _t1940
            if !isnothing(deconstruct_result1707)
                unwrapped1708 = deconstruct_result1707
                write(pp, "(table_def")
                indent_sexp!(pp)
                newline(pp)
                pretty_relation_id(pp, unwrapped1708)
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
    flat1718 = try_flat(pp, msg, pretty_export_csv_column)
    if !isnothing(flat1718)
        write(pp, flat1718)
        return nothing
    else
        _dollar_dollar = msg
        fields1714 = (_dollar_dollar.column_name, _dollar_dollar.column_data,)
        unwrapped_fields1715 = fields1714
        write(pp, "(column")
        indent_sexp!(pp)
        newline(pp)
        field1716 = unwrapped_fields1715[1]
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, field1716))
        newline(pp)
        field1717 = unwrapped_fields1715[2]
        pretty_relation_id(pp, field1717)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_export_csv_path(pp::PrettyPrinter, msg::String)
    flat1720 = try_flat(pp, msg, pretty_export_csv_path)
    if !isnothing(flat1720)
        write(pp, flat1720)
        return nothing
    else
        fields1719 = msg
        write(pp, "(path")
        indent_sexp!(pp)
        newline(pp)
        write(pp, format_string(DEFAULT_CONSTANT_FORMATTER, pp, fields1719))
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_export_csv_columns_list(pp::PrettyPrinter, msg::Vector{Proto.ExportCSVColumn})
    flat1724 = try_flat(pp, msg, pretty_export_csv_columns_list)
    if !isnothing(flat1724)
        write(pp, flat1724)
        return nothing
    else
        fields1721 = msg
        write(pp, "(columns")
        indent_sexp!(pp)
        if !isempty(fields1721)
            newline(pp)
            for (i1941, elem1722) in enumerate(fields1721)
                i1723 = i1941 - 1
                if (i1723 > 0)
                    newline(pp)
                end
                pretty_export_csv_column(pp, elem1722)
            end
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_export_iceberg_config(pp::PrettyPrinter, msg::Proto.ExportIcebergConfig)
    flat1733 = try_flat(pp, msg, pretty_export_iceberg_config)
    if !isnothing(flat1733)
        write(pp, flat1733)
        return nothing
    else
        _dollar_dollar = msg
        _t1942 = deconstruct_export_iceberg_config_optional(pp, _dollar_dollar)
        fields1725 = (_dollar_dollar.locator, _dollar_dollar.config, _dollar_dollar.table_def, sort([(k, v) for (k, v) in _dollar_dollar.table_properties]), _t1942,)
        unwrapped_fields1726 = fields1725
        write(pp, "(export_iceberg_config")
        indent_sexp!(pp)
        newline(pp)
        field1727 = unwrapped_fields1726[1]
        pretty_iceberg_locator(pp, field1727)
        newline(pp)
        field1728 = unwrapped_fields1726[2]
        pretty_iceberg_catalog_config(pp, field1728)
        newline(pp)
        field1729 = unwrapped_fields1726[3]
        pretty_export_iceberg_table_def(pp, field1729)
        newline(pp)
        field1730 = unwrapped_fields1726[4]
        pretty_iceberg_table_properties(pp, field1730)
        field1731 = unwrapped_fields1726[5]
        if !isnothing(field1731)
            newline(pp)
            opt_val1732 = field1731
            pretty_config_dict(pp, opt_val1732)
        end
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_export_iceberg_table_def(pp::PrettyPrinter, msg::Proto.RelationId)
    flat1735 = try_flat(pp, msg, pretty_export_iceberg_table_def)
    if !isnothing(flat1735)
        write(pp, flat1735)
        return nothing
    else
        fields1734 = msg
        write(pp, "(table_def")
        indent_sexp!(pp)
        newline(pp)
        pretty_relation_id(pp, fields1734)
        dedent!(pp)
        write(pp, ")")
    end
    return nothing
end

function pretty_iceberg_table_properties(pp::PrettyPrinter, msg::Vector{Tuple{String, String}})
    flat1739 = try_flat(pp, msg, pretty_iceberg_table_properties)
    if !isnothing(flat1739)
        write(pp, flat1739)
        return nothing
    else
        fields1736 = msg
        write(pp, "(table_properties")
        indent_sexp!(pp)
        if !isempty(fields1736)
            newline(pp)
            for (i1943, elem1737) in enumerate(fields1736)
                i1738 = i1943 - 1
                if (i1738 > 0)
                    newline(pp)
                end
                pretty_iceberg_property_entry(pp, elem1737)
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
    for (i2000, _rid) in enumerate(msg.ids)
        _idx = i2000 - 1
        newline(pp)
        write(pp, "(")
        _t2001 = Proto.UInt128Value(low=_rid.id_low, high=_rid.id_high)
        _pprint_dispatch(pp, _t2001)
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
    for (i2002, _elem) in enumerate(msg.inserts)
        _idx = i2002 - 1
        if (_idx > 0)
            write(pp, " ")
        end
        _pprint_dispatch(pp, _elem)
    end
    write(pp, ")")
    newline(pp)
    write(pp, ":deletes (")
    for (i2003, _elem) in enumerate(msg.deletes)
        _idx = i2003 - 1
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
    for (i2004, _elem) in enumerate(msg.keys)
        _idx = i2004 - 1
        if (_idx > 0)
            write(pp, " ")
        end
        _pprint_dispatch(pp, _elem)
    end
    write(pp, ")")
    newline(pp)
    write(pp, ":values (")
    for (i2005, _elem) in enumerate(msg.values)
        _idx = i2005 - 1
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
    for (i2006, _elem) in enumerate(msg.targets)
        _idx = i2006 - 1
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
    for (i2007, _elem) in enumerate(msg.columns)
        _idx = i2007 - 1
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
