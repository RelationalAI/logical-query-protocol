@testitem "Parser - basic" setup=[ParserSetup] begin

    input = """
    (transaction
      (epoch
        (writes)
        (reads)))
    """
    result, _provenance = Parser.parse(input)
    @test !isnothing(result)
    @test result isa Proto.Transaction
    @test length(result.epochs) == 1
end

@testitem "Parser - error on empty input" setup=[ParserSetup] begin
    @test_throws ParseError Parser.parse("")
    @test_throws ParseError Parser.parse("   ")
    @test_throws ParseError Parser.parse("\n\n")
end

@testitem "Parser - error on unclosed paren" setup=[ParserSetup] begin
    @test_throws ParseError Parser.parse("(transaction")
    @test_throws ParseError Parser.parse("(transaction (epoch (writes) (reads))")
end

@testitem "Parser - error on missing transaction wrapper" setup=[ParserSetup] begin
    @test_throws ParseError Parser.parse("(epoch (writes) (reads))")
end

@testitem "Parser - error on bad token" setup=[ParserSetup] begin
    @test_throws ParseError Parser.parse("(transaction @@@)")
end

@testitem "Parser - error on trailing garbage" setup=[ParserSetup] begin
    @test_throws ParseError Parser.parse("(transaction (epoch (writes) (reads))) extra")
end

@testitem "Parser - error on unterminated string" setup=[ParserSetup] begin
    @test_throws ParseError Parser.parse("(transaction \"hello")
end

@testitem "Parser - scan_string" setup=[ParserSetup] begin
    @test scan_string("\"hello\"") == "hello"
    @test scan_string("\"\"") == ""
    @test scan_string("\"a\\nb\"") == "a\nb"
    @test scan_string("\"a\\tb\"") == "a\tb"
    @test scan_string("\"a\\rb\"") == "a\rb"
    @test scan_string("\"a\\\\b\"") == "a\\b"
    @test scan_string("\"a\\\"b\"") == "a\"b"
    # \\n should become literal backslash followed by n
    @test scan_string("\"a\\\\nb\"") == "a\\nb"
end

@testitem "Parser - scan_int" setup=[ParserSetup] begin
    @test scan_int("0") == 0
    @test scan_int("42") == 42
    @test scan_int("-1") == -1
    @test scan_int(string(typemax(Int64))) == typemax(Int64)
    @test scan_int(string(typemin(Int64))) == typemin(Int64)
end

@testitem "Parser - scan_float" setup=[ParserSetup] begin
    @test scan_float("3.14") == 3.14
    @test scan_float("-1.5") == -1.5
    @test scan_float("inf") == Inf
    @test scan_float("nan") === NaN  # NaN !== NaN, but === checks bitwise
    @test isnan(scan_float("nan"))
end

@testitem "Parser - scan_float32" setup=[ParserSetup] begin
    @test scan_float32("3.14f32") == Float32(3.14)
    @test scan_float32("-1.5f32") == Float32(-1.5)
    @test scan_float32("0.0f32") == Float32(0.0)
    @test scan_float32("inf32") == Float32(Inf)
    @test isinf(scan_float32("inf32"))
    @test scan_float32("nan32") === Float32(NaN)
    @test isnan(scan_float32("nan32"))
end

@testitem "Parser - scan_int128" setup=[ParserSetup] begin
    r = scan_int128("0i128")
    @test r isa Proto.Int128Value
    @test r.low == 0
    @test r.high == 0

    r = scan_int128("1i128")
    @test r.low == 1
    @test r.high == 0

    r = scan_int128("-1i128")
    @test r.low == typemax(UInt64)
    @test r.high == typemax(UInt64)
end

@testitem "Parser - scan_uint128" setup=[ParserSetup] begin
    r = scan_uint128("0x0")
    @test r isa Proto.UInt128Value
    @test r.low == 0
    @test r.high == 0

    r = scan_uint128("0xffffffffffffffffffffffffffffffff")
    @test r.low == typemax(UInt64)
    @test r.high == typemax(UInt64)

    r = scan_uint128("0x10000000000000000")
    @test r.low == 0
    @test r.high == 1
end

@testitem "Parser - scan_decimal" setup=[ParserSetup] begin
    r = scan_decimal("123.456d6")
    @test r isa Proto.DecimalValue
    @test r.precision == 6
    @test r.scale == 3

    r = scan_decimal("0.0d1")
    @test r.precision == 1
    @test r.scale == 1

    r = scan_decimal("-1.5d4")
    @test r.precision == 4
    @test r.scale == 1
end

@testitem "Parser - relation_id_from_string" setup=[ParserSetup] begin
    using LogicalQueryProtocol.Parser: ParserState, Token, relation_id_from_string

    # All SDKs must produce the same id for the same string.
    parser = ParserState(Token[], "")
    rid = relation_id_from_string(parser, "my_relation")
    @test rid.id_low == 0xf2fc83ec57cf8fbc
    @test rid.id_high == 0x503f7dc862f367b7
end

@testitem "parse_transaction entry point" setup=[ParserSetup] begin
    input = "(transaction (epoch (writes) (reads)))"
    result = Parser.parse_transaction(input)
    @test result isa Proto.Transaction
    @test length(result.epochs) == 1
end

@testitem "parse_fragment entry point" setup=[ParserSetup] begin
    input = "(fragment :test_frag (def :my_rel ([x::INT] (relatom :my_rel x))))"
    result = Parser.parse_fragment(input)
    @test result isa Proto.Fragment
end

@testitem "parse delegates to parse_transaction" setup=[ParserSetup] begin
    input = "(transaction (epoch (writes) (reads)))"
    result, _ = Parser.parse(input)
    @test result == Parser.parse_transaction(input)
end

@testitem "parse_fragment rejects transaction" setup=[ParserSetup] begin
    @test_throws ParseError Parser.parse_fragment("(transaction (epoch (writes) (reads)))")
end

@testitem "parse_transaction rejects fragment" setup=[ParserSetup] begin
    @test_throws ParseError Parser.parse_transaction(
        "(fragment :f (def :r ([x::INT] (relatom :r x))))"
    )
end

@testitem "int32 config field requires i32 suffix" setup=[ParserSetup] begin
    # Wrap a `csv_config` (whose `:csv_header_row` is an int32 field) in a
    # minimal fragment so we can exercise int32 config extraction end-to-end.
    csv_fragment(header_row) =
        "(fragment :f (csv_data (csv_locator (paths \"x.csv\")) " *
        "(csv_config { :csv_header_row " * header_row * " }) " *
        "(columns (column \"c\" :c [INT])) (asof \"2025-01-01T00:00:00Z\")))"

    header_row_of(fragment) =
        Parser.parse_fragment(fragment).declarations[1].declaration_type.value.data_type.value.config.header_row

    # A properly-typed int32 value parses.
    @test header_row_of(csv_fragment("2i32")) == 2

    # A bare int on an int32 config field errors loudly rather than silently
    # falling back to the default.
    @test_throws ParseError Parser.parse_fragment(csv_fragment("2"))

    # Omitting the field entirely still yields the default (1).
    empty_fragment =
        "(fragment :f (csv_data (csv_locator (paths \"x.csv\")) (csv_config {}) " *
        "(columns (column \"c\" :c [INT])) (asof \"2025-01-01T00:00:00Z\")))"
    @test header_row_of(empty_fragment) == 1
end

@testitem "Parser - SYMBOL lexer regex" setup=[ParserSetup] begin
    # Hyphen must be a literal character, not part of a range
    lexer = Lexer("my-relation")
    @test lexer.tokens[1].type == "SYMBOL"
    @test lexer.tokens[1].value == "my-relation"

    lexer = Lexer("base/#output")
    @test lexer.tokens[1].type == "SYMBOL"
    @test lexer.tokens[1].value == "base/#output"

    # '$' is not a valid SYMBOL character — the lexer should fail on it
    @test_throws ParseError Lexer("foo\$bar")
end

@testitem "Parser - Lexer tokenization" setup=[ParserSetup] begin
    lexer = Lexer("(transaction (epoch (writes) (reads)))")
    # Tokens: ( transaction ( epoch ( writes ) ( reads ) ) ) $
    @test length(lexer.tokens) == 13  # 12 meaningful + EOF
    @test lexer.tokens[1].type == "LITERAL"
    @test lexer.tokens[1].value == "("
    @test lexer.tokens[2].type == "SYMBOL"
    @test lexer.tokens[2].value == "transaction"
    @test lexer.tokens[end].type == "\$"
end

@testitem "Parser - Lexer regexes are anchored" setup=[ParserSetup] begin
    # Each lexer regex must match only at the lexer's position, without searching the rest of
    # the input, or tokenizing becomes quadratic in the size of the input.
    anchored(regex) = regex.compile_options & Base.PCRE.ANCHORED != 0 &&
        regex.compile_options & Base.PCRE.NO_START_OPTIMIZE != 0
    @test anchored(Parser._WHITESPACE_RE)
    @test anchored(Parser._COMMENT_RE)
    @test all(anchored(regex) for (_, regex, _) in Parser._TOKEN_SPECS)

    # A token after a long stretch of input with no string still lexes, at its position.
    lexer = Lexer("(" * repeat("a ", 10_000) * "\"s\")")
    @test lexer.tokens[end-2].type == "STRING"
    @test lexer.tokens[end-2].value == "s"
end

@testitem "Parser - round trip" setup=[ParserSetup] begin
    using ProtoBuf: ProtoBuf

    test_files_dir = joinpath(@__DIR__, "lqp")
    bin_files_dir = joinpath(@__DIR__, "bin")
    @test isdir(test_files_dir)

    lqp_files = sort(filter(f -> endswith(f, ".lqp"), readdir(test_files_dir)))
    @test !isempty(lqp_files)

    for lqp_file in lqp_files
        lqp_path = joinpath(test_files_dir, lqp_file)
        bin_path = joinpath(bin_files_dir, replace(lqp_file, ".lqp" => ".bin"))

        content = read(lqp_path, String)
        result, _ = Parser.parse(content)
        @test !isnothing(result)
        @test result isa Proto.Transaction

        io = IOBuffer()
        ProtoBuf.encode(ProtoBuf.ProtoEncoder(io), result)
        generated_binary = take!(io)

        if isfile(bin_path)
            expected_binary = read(bin_path)
            if generated_binary != expected_binary
                expected_parsed = ProtoBuf.decode(
                    ProtoBuf.ProtoDecoder(IOBuffer(expected_binary)),
                    Proto.Transaction,
                )
                @test result == expected_parsed
            end
        end
    end
end
