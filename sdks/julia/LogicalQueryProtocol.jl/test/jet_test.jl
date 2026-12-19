@testitem "JET error analysis LogicalQueryProtocol package" begin
    using JET: JET
    using LogicalQueryProtocol: LogicalQueryProtocol

    result = JET.report_package(
        LogicalQueryProtocol;
        toplevel_logger=nothing,
        mode=:typo,
        # Only report problems whose innermost frame is in this package. JET 0.11 deprecated
        # `target_defined_modules` for this, and JET 0.13 removed it; omitting both reports
        # problems in every module.
        target_modules=(LogicalQueryProtocol,),
    )
    reports = JET.get_reports(result)

    # Julia 1.13 quotes the field name in `FieldError` messages ("has no field `x`").
    has_no_field(msg, fields...) =
        any(f -> occursin(Regex("has no field `?$(f)`?(\\W|\$)"), msg), fields)

    # Filter known false positives from protobuf OneOf dynamic dispatch.
    # `_get_oneof_field` returns an untyped value extracted from a OneOf wrapper.
    # JET sees that the returned value could be any variant in the union and
    # flags field accesses (`.args`, `.scale`) that only exist on some variants.
    # At runtime, the preceding `_has_proto_field` guard ensures correctness.
    # `precision` (`value_to_type` in protobuf-helpers.jl, guarded by the value's tag) and
    # `targets`/`inserts` (`pretty_relation_body`, guarded by `_has_proto_field`) are the same
    # pattern; JET 0.13 reports them.
    function is_oneof_field_false_positive(report)
        msg = sprint(show, report)
        return has_no_field(msg, "args", "scale", "data_columns", "precision", "targets", "inserts")
    end

    # Filter BoundsError false positives from array internals in generated code.
    # The generated parser uses `vcat` with mixed vector types, which causes JET
    # to flag a potential BoundsError on axes tuples deep in Base array code.
    function is_bounds_error_false_positive(report)
        msg = sprint(show, report)
        return occursin("BoundsError", msg) && occursin("OneTo", msg)
    end

    # Filter false positives from generated code accessing nullable protobuf
    # message fields (e.g., DecimalValue.value::Union{Nothing,Int128Value}).
    # The generated pretty printer accesses .high/.low without null checks.
    function is_generated_null_field_false_positive(report)
        msg = sprint(show, report)
        return has_no_field(msg, "high", "low")
    end

    function is_known_false_positive(report)
        return is_oneof_field_false_positive(report) ||
               is_bounds_error_false_positive(report) ||
               is_generated_null_field_false_positive(report)
    end

    reports = filter(!is_known_false_positive, reports)

    if !isempty(reports)
        for report in reports
            println(report)
        end
    end
    @test isempty(reports)
end
