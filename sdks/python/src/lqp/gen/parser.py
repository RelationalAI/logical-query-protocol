"""
Auto-generated LL(k) recursive-descent parser.

Generated from protobuf specifications.
Do not modify this file! If you need to modify the parser, edit the generator code
in `meta/` or edit the protobuf specification in `proto/v1`.


Command: python -m meta.cli ../proto/relationalai/lqp/v1/fragments.proto ../proto/relationalai/lqp/v1/logic.proto ../proto/relationalai/lqp/v1/transactions.proto --grammar src/meta/grammar.y --parser python
"""

import ast
import bisect
import hashlib
import re
from collections.abc import Sequence
from typing import Any

from lqp.proto.v1 import logic_pb2, fragments_pb2, transactions_pb2


class ParseError(Exception):
    """Parse error exception."""

    pass


class Location:
    """Source location (1-based line and column, 0-based byte offset)."""

    __slots__ = ("line", "column", "offset")

    def __init__(self, line: int, column: int, offset: int):
        self.line = line
        self.column = column
        self.offset = offset

    def __repr__(self) -> str:
        return f"Location({self.line}, {self.column}, {self.offset})"

    def __eq__(self, other) -> bool:
        if not isinstance(other, Location):
            return NotImplemented
        return self.line == other.line and self.column == other.column and self.offset == other.offset

    def __hash__(self) -> int:
        return hash((self.line, self.column, self.offset))


class Span:
    """Source span from start to stop location."""

    __slots__ = ("start", "stop", "type_name")

    def __init__(self, start: Location, stop: Location, type_name: str = ""):
        self.start = start
        self.stop = stop
        self.type_name = type_name

    def __repr__(self) -> str:
        return f"Span({self.start}, {self.stop})"

    def __eq__(self, other) -> bool:
        if not isinstance(other, Span):
            return NotImplemented
        return self.start == other.start and self.stop == other.stop

    def __hash__(self) -> int:
        return hash((self.start, self.stop))


class Token:
    """Token representation."""

    def __init__(self, type: str, value: str, start_pos: int, end_pos: int):
        self.type = type
        self.value = value
        self.start_pos = start_pos
        self.end_pos = end_pos

    @property
    def pos(self) -> int:
        return self.start_pos

    def __repr__(self) -> str:
        return f"Token({self.type}, {self.value!r}, {self.start_pos})"


_WHITESPACE_RE = re.compile(r"\s+")
_COMMENT_RE = re.compile(r";;.*")
_TOKEN_SPECS = [
    ("LITERAL", re.compile(r"::"), lambda x: x),
    ("LITERAL", re.compile(r"<="), lambda x: x),
    ("LITERAL", re.compile(r">="), lambda x: x),
    ("LITERAL", re.compile(r"\#"), lambda x: x),
    ("LITERAL", re.compile(r"\("), lambda x: x),
    ("LITERAL", re.compile(r"\)"), lambda x: x),
    ("LITERAL", re.compile(r"\*"), lambda x: x),
    ("LITERAL", re.compile(r"\+"), lambda x: x),
    ("LITERAL", re.compile(r"\-"), lambda x: x),
    ("LITERAL", re.compile(r"/"), lambda x: x),
    ("LITERAL", re.compile(r":"), lambda x: x),
    ("LITERAL", re.compile(r"<"), lambda x: x),
    ("LITERAL", re.compile(r"="), lambda x: x),
    ("LITERAL", re.compile(r">"), lambda x: x),
    ("LITERAL", re.compile(r"\["), lambda x: x),
    ("LITERAL", re.compile(r"\]"), lambda x: x),
    ("LITERAL", re.compile(r"\{"), lambda x: x),
    ("LITERAL", re.compile(r"\|"), lambda x: x),
    ("LITERAL", re.compile(r"\}"), lambda x: x),
    ("DECIMAL", re.compile(r"[-]?\d+\.\d+d\d+"), lambda x: Lexer.scan_decimal(x)),
    (
        "FLOAT32",
        re.compile(r"([-]?\d+\.\d+f32|inf32|nan32)"),
        lambda x: Lexer.scan_float32(x),
    ),
    ("FLOAT", re.compile(r"([-]?\d+\.\d+|inf|nan)"), lambda x: Lexer.scan_float(x)),
    ("INT32", re.compile(r"[-]?\d+i32"), lambda x: Lexer.scan_int32(x)),
    ("INT", re.compile(r"[-]?\d+"), lambda x: Lexer.scan_int(x)),
    ("UINT32", re.compile(r"\d+u32"), lambda x: Lexer.scan_uint32(x)),
    ("INT128", re.compile(r"[-]?\d+i128"), lambda x: Lexer.scan_int128(x)),
    ("STRING", re.compile(r'"(?:[^"\\]|\\.)*"'), lambda x: Lexer.scan_string(x)),
    (
        "SYMBOL",
        re.compile(r"[a-zA-Z_][a-zA-Z0-9_.#/-]*"),
        lambda x: Lexer.scan_symbol(x),
    ),
    ("UINT128", re.compile(r"0x[0-9a-fA-F]+"), lambda x: Lexer.scan_uint128(x)),
]


class Lexer:
    """Tokenizer for the input."""

    def __init__(self, input_str: str):
        self.input = input_str
        self.pos = 0
        self.tokens: list[Token] = []
        self._tokenize()

    def _tokenize(self) -> None:
        """Tokenize the input string."""
        while self.pos < len(self.input):
            match = _WHITESPACE_RE.match(self.input, self.pos)
            if match:
                self.pos = match.end()
                continue

            match = _COMMENT_RE.match(self.input, self.pos)
            if match:
                self.pos = match.end()
                continue

            # Collect all matching tokens
            candidates = []

            for token_type, regex, action in _TOKEN_SPECS:
                match = regex.match(self.input, self.pos)
                if match:
                    value = match.group(0)
                    candidates.append((token_type, value, action, match.end()))

            if not candidates:
                raise ParseError(
                    f"Unexpected character at position {self.pos}: {self.input[self.pos]!r}"
                )

            # Pick the longest match
            token_type, value, action, end_pos = max(candidates, key=lambda x: x[3])
            self.tokens.append(Token(token_type, action(value), self.pos, end_pos))
            self.pos = end_pos

        self.tokens.append(Token("$", "", self.pos, self.pos))

    @staticmethod
    def scan_symbol(s: str) -> str:
        """Parse SYMBOL token."""
        return s

    @staticmethod
    def scan_string(s: str) -> str:
        """Parse STRING token."""
        return ast.literal_eval(s)

    @staticmethod
    def scan_int(n: str) -> int:
        """Parse INT token."""
        val = int(n)
        if val < -(1 << 63) or val >= (1 << 63):
            raise ParseError(f"Integer literal out of 64-bit range: {n}")
        return val

    @staticmethod
    def scan_int32(n: str) -> int:
        """Parse INT32 token."""
        n = n[:-3]  # Remove "i32" suffix
        val = int(n)
        if val < -(1 << 31) or val >= (1 << 31):
            raise ParseError(f"Int32 literal out of range: {n}")
        return val

    @staticmethod
    def scan_uint32(n: str) -> int:
        """Parse UINT32 token."""
        n = n[:-3]  # Remove "u32" suffix
        val = int(n)
        if val < 0 or val >= (1 << 32):
            raise ParseError(f"UInt32 literal out of range: {n}")
        return val

    @staticmethod
    def scan_float32(f: str) -> float:
        """Parse FLOAT32 token."""
        if f == "inf32":
            return float("inf")
        elif f == "nan32":
            return float("nan")
        f = f[:-3]  # Remove "f32" suffix
        return float(f)

    @staticmethod
    def scan_float(f: str) -> float:
        """Parse FLOAT token."""
        if f == "inf":
            return float("inf")
        elif f == "nan":
            return float("nan")
        return float(f)

    @staticmethod
    def scan_uint128(u: str) -> Any:
        """Parse UINT128 token."""
        uint128_val = int(u, 16)
        if uint128_val < 0 or uint128_val >= (1 << 128):
            raise ParseError(f"UInt128 literal out of range: {u}")
        low = uint128_val & 0xFFFFFFFFFFFFFFFF
        high = (uint128_val >> 64) & 0xFFFFFFFFFFFFFFFF
        return logic_pb2.UInt128Value(low=low, high=high)

    @staticmethod
    def scan_int128(u: str) -> Any:
        """Parse INT128 token."""
        u = u[:-4]  # Remove the "i128" suffix
        int128_val = int(u)
        if int128_val < -(1 << 127) or int128_val >= (1 << 127):
            raise ParseError(f"Int128 literal out of range: {u}")
        low = int128_val & 0xFFFFFFFFFFFFFFFF
        high = (int128_val >> 64) & 0xFFFFFFFFFFFFFFFF
        return logic_pb2.Int128Value(low=low, high=high)

    @staticmethod
    def scan_decimal(d: str) -> Any:
        """Parse DECIMAL token."""
        # Decimal is a string like "123.456d12" where the last part after `d` is the
        # precision, and the scale is the number of digits between the decimal point and `d`
        parts = d.split("d")
        if len(parts) != 2:
            raise ValueError(f"Invalid decimal format: {d}")
        scale = len(parts[0].split(".")[1])
        precision = int(parts[1])
        # Parse the integer value directly without calling scan_int128 which strips "i128" suffix
        int_str = parts[0].replace(".", "")
        int128_val = int(int_str)
        low = int128_val & 0xFFFFFFFFFFFFFFFF
        high = (int128_val >> 64) & 0xFFFFFFFFFFFFFFFF
        value = logic_pb2.Int128Value(low=low, high=high)
        return logic_pb2.DecimalValue(precision=precision, scale=scale, value=value)


def _compute_line_starts(text: str) -> list[int]:
    """Compute byte offsets where each line starts (0-based)."""
    starts = [0]
    for i, ch in enumerate(text):
        if ch == '\n':
            starts.append(i + 1)
    return starts


class Parser:
    """LL(k) recursive-descent parser with backtracking."""

    def __init__(self, tokens: list[Token], input_str: str):
        self.tokens = tokens
        self.pos = 0
        self.id_to_debuginfo = {}
        self._current_fragment_id: bytes | None = None
        self._relation_id_to_name = {}
        self.provenance: dict[int, Span] = {}
        self._line_starts = _compute_line_starts(input_str)

    def _make_location(self, offset: int) -> Location:
        """Convert byte offset to Location with 1-based line/column."""
        line_idx = bisect.bisect_right(self._line_starts, offset) - 1
        col = offset - self._line_starts[line_idx]
        return Location(line_idx + 1, col + 1, offset)

    def span_start(self) -> int:
        """Return the start offset of the current token."""
        return self.lookahead(0).start_pos

    def record_span(self, start_offset: int, type_name: str = "") -> None:
        """Record a span from start_offset to the previous token's end.

        Uses first-wins semantics: the innermost parse function records first,
        and outer wrappers that share the same offset do not overwrite.
        """
        if start_offset in self.provenance:
            return
        if self.pos > 0:
            end_offset = self.tokens[self.pos - 1].end_pos
        else:
            end_offset = start_offset
        span = Span(self._make_location(start_offset), self._make_location(end_offset), type_name)
        self.provenance[start_offset] = span

    def lookahead(self, k: int = 0) -> Token:
        """Get lookahead token at offset k."""
        idx = self.pos + k
        return self.tokens[idx] if idx < len(self.tokens) else Token("$", "", -1, -1)

    def consume_literal(self, expected: str) -> None:
        """Consume a literal token."""
        if not self.match_lookahead_literal(expected, 0):
            token = self.lookahead(0)
            raise ParseError(
                f"Expected literal {expected!r} but got {token.type}=`{token.value!r}` at position {token.pos}"
            )
        self.pos += 1

    def consume_terminal(self, expected: str) -> Any:
        """Consume a terminal token and return parsed value."""
        if not self.match_lookahead_terminal(expected, 0):
            token = self.lookahead(0)
            raise ParseError(
                f"Expected terminal {expected} but got {token.type}=`{token.value!r}` at position {token.pos}"
            )
        token = self.lookahead(0)
        self.pos += 1
        return token.value

    def match_lookahead_literal(self, literal: str, k: int) -> bool:
        """Check if lookahead token at position k matches literal.

        Supports soft keywords: alphanumeric literals are lexed as SYMBOL tokens,
        so we check both LITERAL and SYMBOL token types.
        """
        token = self.lookahead(k)
        if token.type == "LITERAL" and token.value == literal:
            return True
        if token.type == "SYMBOL" and token.value == literal:
            return True
        return False

    def match_lookahead_terminal(self, terminal: str, k: int) -> bool:
        """Check if lookahead token at position k matches terminal."""
        token = self.lookahead(k)
        return token.type == terminal

    def start_fragment(
        self, fragment_id: fragments_pb2.FragmentId
    ) -> fragments_pb2.FragmentId:
        """Set current fragment ID for debug info tracking."""
        self._current_fragment_id = fragment_id.id
        return fragment_id

    def relation_id_from_string(self, name: str) -> Any:
        """Create RelationId from string and track mapping for debug info."""
        hash_bytes = hashlib.sha256(name.encode()).digest()
        # Use big-endian and the lower 128 bits of the hash, consistent with pyrel.
        id_high = int.from_bytes(hash_bytes[16:24], byteorder='big')
        id_low = int.from_bytes(hash_bytes[24:32], byteorder='big')
        relation_id = logic_pb2.RelationId(id_low=id_low, id_high=id_high)

        # Store the mapping for the current fragment if we're inside one
        if self._current_fragment_id is not None:
            if self._current_fragment_id not in self.id_to_debuginfo:
                self.id_to_debuginfo[self._current_fragment_id] = {}
            key = (relation_id.id_low, relation_id.id_high)
            self.id_to_debuginfo[self._current_fragment_id][key] = name

        return relation_id

    def construct_fragment(
        self,
        fragment_id: fragments_pb2.FragmentId,
        declarations: list[logic_pb2.Declaration],
    ) -> fragments_pb2.Fragment:
        """Construct Fragment from fragment_id, declarations, and debug info from parser state."""
        # Get the debug info for this fragment
        debug_info_dict = self.id_to_debuginfo.get(fragment_id.id, {})

        # Convert to DebugInfo protobuf
        ids = []
        orig_names = []
        for (id_low, id_high), name in debug_info_dict.items():
            ids.append(logic_pb2.RelationId(id_low=id_low, id_high=id_high))
            orig_names.append(name)

        # Create DebugInfo
        debug_info = fragments_pb2.DebugInfo(ids=ids, orig_names=orig_names)

        # Clear _current_fragment_id before the return
        self._current_fragment_id = None

        # Create and return Fragment
        return fragments_pb2.Fragment(
            id=fragment_id, declarations=declarations, debug_info=debug_info
        )

    def relation_id_to_string(self, msg) -> str:
        """Stub: only used in pretty printer."""
        raise NotImplementedError(
            "relation_id_to_string is only available in PrettyPrinter"
        )

    def relation_id_to_uint128(self, msg):
        """Stub: only used in pretty printer."""
        raise NotImplementedError(
            "relation_id_to_uint128 is only available in PrettyPrinter"
        )

    # --- Helper functions ---

    def _extract_value_int32(self, value: logic_pb2.Value | None, default: int) -> int:
        if value is None:
            return int(default)
        else:
            _t2252 = None
        assert value is not None
        if value.HasField("int32_value"):
            assert value is not None
            return value.int32_value
        else:
            _t2253 = None
        raise ParseError("expected an int32 value (e.g. `1i32`) for this config field")

    def _extract_value_int64(self, value: logic_pb2.Value | None, default: int) -> int:
        if value is not None:
            assert value is not None
            _t2254 = value.HasField("int_value")
        else:
            _t2254 = False
        if _t2254:
            assert value is not None
            return value.int_value
        else:
            _t2255 = None
        return default

    def _extract_value_string(self, value: logic_pb2.Value | None, default: str) -> str:
        if value is not None:
            assert value is not None
            _t2256 = value.HasField("string_value")
        else:
            _t2256 = False
        if _t2256:
            assert value is not None
            return value.string_value
        else:
            _t2257 = None
        return default

    def _extract_value_boolean(self, value: logic_pb2.Value | None, default: bool) -> bool:
        if value is not None:
            assert value is not None
            _t2258 = value.HasField("boolean_value")
        else:
            _t2258 = False
        if _t2258:
            assert value is not None
            return value.boolean_value
        else:
            _t2259 = None
        return default

    def _extract_value_string_list(self, value: logic_pb2.Value | None, default: Sequence[str]) -> Sequence[str]:
        if value is not None:
            assert value is not None
            _t2260 = value.HasField("string_value")
        else:
            _t2260 = False
        if _t2260:
            assert value is not None
            return [value.string_value]
        else:
            _t2261 = None
        return default

    def _try_extract_value_int64(self, value: logic_pb2.Value | None) -> int | None:
        if value is not None:
            assert value is not None
            _t2262 = value.HasField("int_value")
        else:
            _t2262 = False
        if _t2262:
            assert value is not None
            return value.int_value
        else:
            _t2263 = None
        return None

    def _try_extract_value_float64(self, value: logic_pb2.Value | None) -> float | None:
        if value is not None:
            assert value is not None
            _t2264 = value.HasField("float_value")
        else:
            _t2264 = False
        if _t2264:
            assert value is not None
            return value.float_value
        else:
            _t2265 = None
        return None

    def _try_extract_value_bytes(self, value: logic_pb2.Value | None) -> bytes | None:
        if value is not None:
            assert value is not None
            _t2266 = value.HasField("string_value")
        else:
            _t2266 = False
        if _t2266:
            assert value is not None
            return value.string_value.encode()
        else:
            _t2267 = None
        return None

    def _try_extract_value_uint128(self, value: logic_pb2.Value | None) -> logic_pb2.UInt128Value | None:
        if value is not None:
            assert value is not None
            _t2268 = value.HasField("uint128_value")
        else:
            _t2268 = False
        if _t2268:
            assert value is not None
            return value.uint128_value
        else:
            _t2269 = None
        return None

    def construct_non_cdc_relations(self, targets: Sequence[logic_pb2.TargetRelation]) -> logic_pb2.TargetRelations:
        _t2270 = logic_pb2.PlainTargets(targets=targets)
        _t2271 = logic_pb2.TargetRelations(keys=[], plain=_t2270)
        return _t2271

    def construct_cdc_relations(self, inserts: Sequence[logic_pb2.TargetRelation], deletes: Sequence[logic_pb2.TargetRelation]) -> logic_pb2.TargetRelations:
        _t2272 = logic_pb2.CDCTargets(inserts=inserts, deletes=deletes)
        _t2273 = logic_pb2.TargetRelations(keys=[], cdc=_t2272)
        return _t2273

    def construct_relations(self, keys: tuple[Sequence[logic_pb2.NamedColumn], bool], body: logic_pb2.TargetRelations, load_errors_opt: logic_pb2.RelationId | None) -> logic_pb2.TargetRelations:
        if body.HasField("plain"):
            _t2275 = logic_pb2.TargetRelations(keys=keys[0], synthetic_key=keys[1], plain=body.plain, load_errors=load_errors_opt)
            return _t2275
        else:
            _t2274 = None
        _t2276 = logic_pb2.TargetRelations(keys=keys[0], synthetic_key=keys[1], cdc=body.cdc, load_errors=load_errors_opt)
        return _t2276

    def construct_csv_data(self, locator: logic_pb2.CSVLocator, config: logic_pb2.CSVConfig, columns_opt: Sequence[logic_pb2.GNFColumn] | None, relations_opt: logic_pb2.TargetRelations | None, asof: str) -> logic_pb2.CSVData:
        if (columns_opt is not None and relations_opt is not None):
            raise ParseError("csv_data takes either `(columns ...)` or `(relations ...)`, not both")
        else:
            _t2277 = None
        _t2278 = logic_pb2.CSVData(locator=locator, config=config, columns=(columns_opt if columns_opt is not None else []), asof=asof, relations=relations_opt)
        return _t2278

    def construct_csv_config(self, config_dict: Sequence[tuple[str, logic_pb2.Value]], storage_integration_opt: Sequence[tuple[str, logic_pb2.Value]] | None) -> logic_pb2.CSVConfig:
        config = dict(config_dict)
        _t2279 = self._extract_value_int32(config.get("csv_header_row"), 1)
        header_row = _t2279
        _t2280 = self._extract_value_int64(config.get("csv_skip"), 0)
        skip = _t2280
        _t2281 = self._extract_value_string(config.get("csv_new_line"), "")
        new_line = _t2281
        _t2282 = self._extract_value_string(config.get("csv_delimiter"), ",")
        delimiter = _t2282
        _t2283 = self._extract_value_string(config.get("csv_quotechar"), '"')
        quotechar = _t2283
        _t2284 = self._extract_value_string(config.get("csv_escapechar"), '"')
        escapechar = _t2284
        _t2285 = self._extract_value_string(config.get("csv_comment"), "")
        comment = _t2285
        _t2286 = self._extract_value_string_list(config.get("csv_missing_strings"), [])
        missing_strings = _t2286
        _t2287 = self._extract_value_string(config.get("csv_decimal_separator"), ".")
        decimal_separator = _t2287
        _t2288 = self._extract_value_string(config.get("csv_encoding"), "utf-8")
        encoding = _t2288
        _t2289 = self._extract_value_string(config.get("csv_compression"), "")
        compression = _t2289
        _t2290 = self._extract_value_int64(config.get("csv_partition_size_mb"), 0)
        partition_size_mb = _t2290
        _t2291 = self.construct_csv_storage_integration(storage_integration_opt)
        storage_integration = _t2291
        _t2292 = logic_pb2.CSVConfig(header_row=header_row, skip=skip, new_line=new_line, delimiter=delimiter, quotechar=quotechar, escapechar=escapechar, comment=comment, missing_strings=missing_strings, decimal_separator=decimal_separator, encoding=encoding, compression=compression, partition_size_mb=partition_size_mb, storage_integration=storage_integration)
        return _t2292

    def construct_csv_storage_integration(self, storage_integration_opt: Sequence[tuple[str, logic_pb2.Value]] | None) -> logic_pb2.StorageIntegration | None:
        if storage_integration_opt is None:
            return None
        else:
            _t2293 = None
        assert storage_integration_opt is not None
        config = dict(storage_integration_opt)
        _t2294 = self._extract_value_string(config.get("provider"), "")
        _t2295 = self._extract_value_string(config.get("azure_sas_token"), "")
        _t2296 = self._extract_value_string(config.get("s3_region"), "")
        _t2297 = self._extract_value_string(config.get("s3_access_key_id"), "")
        _t2298 = self._extract_value_string(config.get("s3_secret_access_key"), "")
        _t2299 = logic_pb2.StorageIntegration(provider=_t2294, azure_sas_token=_t2295, s3_region=_t2296, s3_access_key_id=_t2297, s3_secret_access_key=_t2298)
        return _t2299

    def construct_betree_info(self, key_types: Sequence[logic_pb2.Type], value_types: Sequence[logic_pb2.Type], config_dict: Sequence[tuple[str, logic_pb2.Value]]) -> logic_pb2.BeTreeInfo:
        config = dict(config_dict)
        _t2300 = self._try_extract_value_float64(config.get("betree_config_epsilon"))
        epsilon = _t2300
        _t2301 = self._try_extract_value_int64(config.get("betree_config_max_pivots"))
        max_pivots = _t2301
        _t2302 = self._try_extract_value_int64(config.get("betree_config_max_deltas"))
        max_deltas = _t2302
        _t2303 = self._try_extract_value_int64(config.get("betree_config_max_leaf"))
        max_leaf = _t2303
        _t2304 = logic_pb2.BeTreeConfig(epsilon=epsilon, max_pivots=max_pivots, max_deltas=max_deltas, max_leaf=max_leaf)
        storage_config = _t2304
        _t2305 = self._try_extract_value_uint128(config.get("betree_locator_root_pageid"))
        root_pageid = _t2305
        _t2306 = self._try_extract_value_bytes(config.get("betree_locator_inline_data"))
        inline_data = _t2306
        _t2307 = self._try_extract_value_int64(config.get("betree_locator_element_count"))
        element_count = _t2307
        _t2308 = self._try_extract_value_int64(config.get("betree_locator_tree_height"))
        tree_height = _t2308
        _t2309 = logic_pb2.BeTreeLocator(root_pageid=root_pageid, inline_data=inline_data, element_count=element_count, tree_height=tree_height)
        relation_locator = _t2309
        _t2310 = logic_pb2.BeTreeInfo(key_types=key_types, value_types=value_types, storage_config=storage_config, relation_locator=relation_locator)
        return _t2310

    def default_configure(self) -> transactions_pb2.Configure:
        _t2311 = transactions_pb2.IVMConfig(level=transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_OFF)
        ivm_config = _t2311
        _t2312 = transactions_pb2.Configure(semantics_version=0, ivm_config=ivm_config)
        return _t2312

    def construct_configure(self, config_dict: Sequence[tuple[str, logic_pb2.Value]]) -> transactions_pb2.Configure:
        config = dict(config_dict)
        maintenance_level_val = config.get("ivm.maintenance_level")
        maintenance_level = transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_OFF
        if (maintenance_level_val is not None and maintenance_level_val.HasField("string_value")):
            if maintenance_level_val.string_value == "off":
                maintenance_level = transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_OFF
            else:
                if maintenance_level_val.string_value == "auto":
                    maintenance_level = transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_AUTO
                else:
                    if maintenance_level_val.string_value == "all":
                        maintenance_level = transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_ALL
                    else:
                        maintenance_level = transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_OFF
        _t2313 = transactions_pb2.IVMConfig(level=maintenance_level)
        ivm_config = _t2313
        _t2314 = self._extract_value_int64(config.get("semantics_version"), 0)
        semantics_version = _t2314
        config_values_pairs = []
        for pair in config_dict:
            if (pair[0] != "semantics_version" and pair[0] != "ivm.maintenance_level"):
                config_values_pairs.append(pair)
        configuration_values = dict(config_values_pairs)
        _t2315 = transactions_pb2.Configure(semantics_version=semantics_version, ivm_config=ivm_config, configuration_values=configuration_values)
        return _t2315

    def construct_export_csv_config(self, path: str, columns: Sequence[transactions_pb2.ExportCSVColumn], config_dict: Sequence[tuple[str, logic_pb2.Value]]) -> transactions_pb2.ExportCSVConfig:
        config = dict(config_dict)
        _t2316 = self._extract_value_int64(config.get("partition_size"), 0)
        partition_size = _t2316
        _t2317 = self._extract_value_string(config.get("compression"), "")
        compression = _t2317
        _t2318 = self._extract_value_boolean(config.get("syntax_header_row"), True)
        syntax_header_row = _t2318
        _t2319 = self._extract_value_string(config.get("syntax_missing_string"), "")
        syntax_missing_string = _t2319
        _t2320 = self._extract_value_string(config.get("syntax_delim"), ",")
        syntax_delim = _t2320
        _t2321 = self._extract_value_string(config.get("syntax_quotechar"), '"')
        syntax_quotechar = _t2321
        _t2322 = self._extract_value_string(config.get("syntax_escapechar"), "\\")
        syntax_escapechar = _t2322
        _t2323 = transactions_pb2.ExportCSVConfig(path=path, data_columns=columns, partition_size=partition_size, compression=compression, syntax_header_row=syntax_header_row, syntax_missing_string=syntax_missing_string, syntax_delim=syntax_delim, syntax_quotechar=syntax_quotechar, syntax_escapechar=syntax_escapechar)
        return _t2323

    def construct_export_csv_config_with_location(self, location: tuple[str, str], exact_path: bool, csv_source: transactions_pb2.ExportCSVSource, csv_config: logic_pb2.CSVConfig) -> transactions_pb2.ExportCSVConfig:
        _t2324 = transactions_pb2.ExportCSVConfig(path=location[0], transaction_output_name=location[1], exact_path=exact_path, csv_source=csv_source, csv_config=csv_config)
        return _t2324

    def construct_iceberg_catalog_config(self, catalog_uri: str, scope_opt: str | None, property_pairs: Sequence[tuple[str, str]], auth_property_pairs: Sequence[tuple[str, str]]) -> logic_pb2.IcebergCatalogConfig:
        props = dict(property_pairs)
        auth_props = dict(auth_property_pairs)
        _t2325 = logic_pb2.IcebergCatalogConfig(catalog_uri=catalog_uri, scope=(scope_opt if scope_opt is not None else ""), properties=props, auth_properties=auth_props)
        return _t2325

    def construct_iceberg_data(self, locator: logic_pb2.IcebergLocator, config: logic_pb2.IcebergCatalogConfig, columns_opt: Sequence[logic_pb2.GNFColumn] | None, relations_opt: logic_pb2.TargetRelations | None, from_snapshot_opt: str | None, to_snapshot_opt: str | None, returns_delta: bool) -> logic_pb2.IcebergData:
        if (columns_opt is not None and relations_opt is not None):
            raise ParseError("iceberg_data takes either `(columns ...)` or `(relations ...)`, not both")
        else:
            _t2326 = None
        _t2327 = logic_pb2.IcebergData(locator=locator, config=config, columns=(columns_opt if columns_opt is not None else []), from_snapshot=(from_snapshot_opt if from_snapshot_opt is not None else ""), to_snapshot=(to_snapshot_opt if to_snapshot_opt is not None else ""), returns_delta=returns_delta, relations=relations_opt)
        return _t2327

    def construct_export_iceberg_config_full(self, locator: logic_pb2.IcebergLocator, config: logic_pb2.IcebergCatalogConfig, table_def: logic_pb2.RelationId, table_property_pairs: Sequence[tuple[str, str]], config_dict: Sequence[tuple[str, logic_pb2.Value]] | None) -> transactions_pb2.ExportIcebergConfig:
        cfg = dict((config_dict if config_dict is not None else []))
        _t2328 = self._extract_value_string(cfg.get("prefix"), "")
        prefix = _t2328
        _t2329 = self._extract_value_int64(cfg.get("target_file_size_bytes"), 0)
        target_file_size_bytes = _t2329
        _t2330 = self._extract_value_string(cfg.get("compression"), "")
        compression = _t2330
        table_props = dict(table_property_pairs)
        _t2331 = transactions_pb2.ExportIcebergConfig(locator=locator, config=config, table_def=table_def, prefix=prefix, target_file_size_bytes=target_file_size_bytes, compression=compression, table_properties=table_props)
        return _t2331

    # --- Parse methods ---

    def parse_transaction(self) -> transactions_pb2.Transaction:
        span_start727 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("transaction")
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("configure", 1)):
            _t1443 = self.parse_configure()
            _t1442 = _t1443
        else:
            _t1442 = None
        configure721 = _t1442
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("sync", 1)):
            _t1445 = self.parse_sync()
            _t1444 = _t1445
        else:
            _t1444 = None
        sync722 = _t1444
        xs723 = []
        cond724 = self.match_lookahead_literal("(", 0)
        while cond724:
            _t1446 = self.parse_epoch()
            item725 = _t1446
            xs723.append(item725)
            cond724 = self.match_lookahead_literal("(", 0)
        epochs726 = xs723
        self.consume_literal(")")
        _t1447 = self.default_configure()
        _t1448 = transactions_pb2.Transaction(epochs=epochs726, configure=(configure721 if configure721 is not None else _t1447), sync=sync722)
        result728 = _t1448
        self.record_span(span_start727, "Transaction")
        return result728

    def parse_configure(self) -> transactions_pb2.Configure:
        span_start730 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("configure")
        _t1449 = self.parse_config_dict()
        config_dict729 = _t1449
        self.consume_literal(")")
        _t1450 = self.construct_configure(config_dict729)
        result731 = _t1450
        self.record_span(span_start730, "Configure")
        return result731

    def parse_config_dict(self) -> Sequence[tuple[str, logic_pb2.Value]]:
        self.consume_literal("{")
        xs732 = []
        cond733 = self.match_lookahead_literal(":", 0)
        while cond733:
            _t1451 = self.parse_config_key_value()
            item734 = _t1451
            xs732.append(item734)
            cond733 = self.match_lookahead_literal(":", 0)
        config_key_values735 = xs732
        self.consume_literal("}")
        return config_key_values735

    def parse_config_key_value(self) -> tuple[str, logic_pb2.Value]:
        self.consume_literal(":")
        symbol736 = self.consume_terminal("SYMBOL")
        _t1452 = self.parse_raw_value()
        raw_value737 = _t1452
        return (symbol736, raw_value737,)

    def parse_raw_value(self) -> logic_pb2.Value:
        span_start751 = self.span_start()
        if self.match_lookahead_literal("true", 0):
            _t1453 = 12
        else:
            if self.match_lookahead_literal("missing", 0):
                _t1454 = 11
            else:
                if self.match_lookahead_literal("false", 0):
                    _t1455 = 12
                else:
                    if self.match_lookahead_literal("(", 0):
                        if self.match_lookahead_literal("datetime", 1):
                            _t1457 = 1
                        else:
                            if self.match_lookahead_literal("date", 1):
                                _t1458 = 0
                            else:
                                _t1458 = -1
                            _t1457 = _t1458
                        _t1456 = _t1457
                    else:
                        if self.match_lookahead_terminal("UINT32", 0):
                            _t1459 = 7
                        else:
                            if self.match_lookahead_terminal("UINT128", 0):
                                _t1460 = 8
                            else:
                                if self.match_lookahead_terminal("STRING", 0):
                                    _t1461 = 2
                                else:
                                    if self.match_lookahead_terminal("INT32", 0):
                                        _t1462 = 3
                                    else:
                                        if self.match_lookahead_terminal("INT128", 0):
                                            _t1463 = 9
                                        else:
                                            if self.match_lookahead_terminal("INT", 0):
                                                _t1464 = 4
                                            else:
                                                if self.match_lookahead_terminal("FLOAT32", 0):
                                                    _t1465 = 5
                                                else:
                                                    if self.match_lookahead_terminal("FLOAT", 0):
                                                        _t1466 = 6
                                                    else:
                                                        if self.match_lookahead_terminal("DECIMAL", 0):
                                                            _t1467 = 10
                                                        else:
                                                            _t1467 = -1
                                                        _t1466 = _t1467
                                                    _t1465 = _t1466
                                                _t1464 = _t1465
                                            _t1463 = _t1464
                                        _t1462 = _t1463
                                    _t1461 = _t1462
                                _t1460 = _t1461
                            _t1459 = _t1460
                        _t1456 = _t1459
                    _t1455 = _t1456
                _t1454 = _t1455
            _t1453 = _t1454
        prediction738 = _t1453
        if prediction738 == 12:
            _t1469 = self.parse_boolean_value()
            boolean_value750 = _t1469
            _t1470 = logic_pb2.Value(boolean_value=boolean_value750)
            _t1468 = _t1470
        else:
            if prediction738 == 11:
                self.consume_literal("missing")
                _t1472 = logic_pb2.MissingValue()
                _t1473 = logic_pb2.Value(missing_value=_t1472)
                _t1471 = _t1473
            else:
                if prediction738 == 10:
                    decimal749 = self.consume_terminal("DECIMAL")
                    _t1475 = logic_pb2.Value(decimal_value=decimal749)
                    _t1474 = _t1475
                else:
                    if prediction738 == 9:
                        int128748 = self.consume_terminal("INT128")
                        _t1477 = logic_pb2.Value(int128_value=int128748)
                        _t1476 = _t1477
                    else:
                        if prediction738 == 8:
                            uint128747 = self.consume_terminal("UINT128")
                            _t1479 = logic_pb2.Value(uint128_value=uint128747)
                            _t1478 = _t1479
                        else:
                            if prediction738 == 7:
                                uint32746 = self.consume_terminal("UINT32")
                                _t1481 = logic_pb2.Value(uint32_value=uint32746)
                                _t1480 = _t1481
                            else:
                                if prediction738 == 6:
                                    float745 = self.consume_terminal("FLOAT")
                                    _t1483 = logic_pb2.Value(float_value=float745)
                                    _t1482 = _t1483
                                else:
                                    if prediction738 == 5:
                                        float32744 = self.consume_terminal("FLOAT32")
                                        _t1485 = logic_pb2.Value(float32_value=float32744)
                                        _t1484 = _t1485
                                    else:
                                        if prediction738 == 4:
                                            int743 = self.consume_terminal("INT")
                                            _t1487 = logic_pb2.Value(int_value=int743)
                                            _t1486 = _t1487
                                        else:
                                            if prediction738 == 3:
                                                int32742 = self.consume_terminal("INT32")
                                                _t1489 = logic_pb2.Value(int32_value=int32742)
                                                _t1488 = _t1489
                                            else:
                                                if prediction738 == 2:
                                                    string741 = self.consume_terminal("STRING")
                                                    _t1491 = logic_pb2.Value(string_value=string741)
                                                    _t1490 = _t1491
                                                else:
                                                    if prediction738 == 1:
                                                        _t1493 = self.parse_raw_datetime()
                                                        raw_datetime740 = _t1493
                                                        _t1494 = logic_pb2.Value(datetime_value=raw_datetime740)
                                                        _t1492 = _t1494
                                                    else:
                                                        if prediction738 == 0:
                                                            _t1496 = self.parse_raw_date()
                                                            raw_date739 = _t1496
                                                            _t1497 = logic_pb2.Value(date_value=raw_date739)
                                                            _t1495 = _t1497
                                                        else:
                                                            raise ParseError("Unexpected token in raw_value" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                                                        _t1492 = _t1495
                                                    _t1490 = _t1492
                                                _t1488 = _t1490
                                            _t1486 = _t1488
                                        _t1484 = _t1486
                                    _t1482 = _t1484
                                _t1480 = _t1482
                            _t1478 = _t1480
                        _t1476 = _t1478
                    _t1474 = _t1476
                _t1471 = _t1474
            _t1468 = _t1471
        result752 = _t1468
        self.record_span(span_start751, "Value")
        return result752

    def parse_raw_date(self) -> logic_pb2.DateValue:
        span_start756 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("date")
        int753 = self.consume_terminal("INT")
        int_3754 = self.consume_terminal("INT")
        int_4755 = self.consume_terminal("INT")
        self.consume_literal(")")
        _t1498 = logic_pb2.DateValue(year=int(int753), month=int(int_3754), day=int(int_4755))
        result757 = _t1498
        self.record_span(span_start756, "DateValue")
        return result757

    def parse_raw_datetime(self) -> logic_pb2.DateTimeValue:
        span_start765 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("datetime")
        int758 = self.consume_terminal("INT")
        int_3759 = self.consume_terminal("INT")
        int_4760 = self.consume_terminal("INT")
        int_5761 = self.consume_terminal("INT")
        int_6762 = self.consume_terminal("INT")
        int_7763 = self.consume_terminal("INT")
        if self.match_lookahead_terminal("INT", 0):
            _t1499 = self.consume_terminal("INT")
        else:
            _t1499 = None
        int_8764 = _t1499
        self.consume_literal(")")
        _t1500 = logic_pb2.DateTimeValue(year=int(int758), month=int(int_3759), day=int(int_4760), hour=int(int_5761), minute=int(int_6762), second=int(int_7763), microsecond=int((int_8764 if int_8764 is not None else 0)))
        result766 = _t1500
        self.record_span(span_start765, "DateTimeValue")
        return result766

    def parse_boolean_value(self) -> bool:
        if self.match_lookahead_literal("true", 0):
            _t1501 = 0
        else:
            if self.match_lookahead_literal("false", 0):
                _t1502 = 1
            else:
                _t1502 = -1
            _t1501 = _t1502
        prediction767 = _t1501
        if prediction767 == 1:
            self.consume_literal("false")
            _t1503 = False
        else:
            if prediction767 == 0:
                self.consume_literal("true")
                _t1504 = True
            else:
                raise ParseError("Unexpected token in boolean_value" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t1503 = _t1504
        return _t1503

    def parse_sync(self) -> transactions_pb2.Sync:
        span_start772 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("sync")
        xs768 = []
        cond769 = self.match_lookahead_literal(":", 0)
        while cond769:
            _t1505 = self.parse_fragment_id()
            item770 = _t1505
            xs768.append(item770)
            cond769 = self.match_lookahead_literal(":", 0)
        fragment_ids771 = xs768
        self.consume_literal(")")
        _t1506 = transactions_pb2.Sync(fragments=fragment_ids771)
        result773 = _t1506
        self.record_span(span_start772, "Sync")
        return result773

    def parse_fragment_id(self) -> fragments_pb2.FragmentId:
        span_start775 = self.span_start()
        self.consume_literal(":")
        symbol774 = self.consume_terminal("SYMBOL")
        result776 = fragments_pb2.FragmentId(id=symbol774.encode())
        self.record_span(span_start775, "FragmentId")
        return result776

    def parse_epoch(self) -> transactions_pb2.Epoch:
        span_start779 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("epoch")
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("writes", 1)):
            _t1508 = self.parse_epoch_writes()
            _t1507 = _t1508
        else:
            _t1507 = None
        epoch_writes777 = _t1507
        if self.match_lookahead_literal("(", 0):
            _t1510 = self.parse_epoch_reads()
            _t1509 = _t1510
        else:
            _t1509 = None
        epoch_reads778 = _t1509
        self.consume_literal(")")
        _t1511 = transactions_pb2.Epoch(writes=(epoch_writes777 if epoch_writes777 is not None else []), reads=(epoch_reads778 if epoch_reads778 is not None else []))
        result780 = _t1511
        self.record_span(span_start779, "Epoch")
        return result780

    def parse_epoch_writes(self) -> Sequence[transactions_pb2.Write]:
        self.consume_literal("(")
        self.consume_literal("writes")
        xs781 = []
        cond782 = self.match_lookahead_literal("(", 0)
        while cond782:
            _t1512 = self.parse_write()
            item783 = _t1512
            xs781.append(item783)
            cond782 = self.match_lookahead_literal("(", 0)
        writes784 = xs781
        self.consume_literal(")")
        return writes784

    def parse_write(self) -> transactions_pb2.Write:
        span_start790 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("undefine", 1):
                _t1514 = 1
            else:
                if self.match_lookahead_literal("snapshot", 1):
                    _t1515 = 3
                else:
                    if self.match_lookahead_literal("define", 1):
                        _t1516 = 0
                    else:
                        if self.match_lookahead_literal("context", 1):
                            _t1517 = 2
                        else:
                            _t1517 = -1
                        _t1516 = _t1517
                    _t1515 = _t1516
                _t1514 = _t1515
            _t1513 = _t1514
        else:
            _t1513 = -1
        prediction785 = _t1513
        if prediction785 == 3:
            _t1519 = self.parse_snapshot()
            snapshot789 = _t1519
            _t1520 = transactions_pb2.Write(snapshot=snapshot789)
            _t1518 = _t1520
        else:
            if prediction785 == 2:
                _t1522 = self.parse_context()
                context788 = _t1522
                _t1523 = transactions_pb2.Write(context=context788)
                _t1521 = _t1523
            else:
                if prediction785 == 1:
                    _t1525 = self.parse_undefine()
                    undefine787 = _t1525
                    _t1526 = transactions_pb2.Write(undefine=undefine787)
                    _t1524 = _t1526
                else:
                    if prediction785 == 0:
                        _t1528 = self.parse_define()
                        define786 = _t1528
                        _t1529 = transactions_pb2.Write(define=define786)
                        _t1527 = _t1529
                    else:
                        raise ParseError("Unexpected token in write" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                    _t1524 = _t1527
                _t1521 = _t1524
            _t1518 = _t1521
        result791 = _t1518
        self.record_span(span_start790, "Write")
        return result791

    def parse_define(self) -> transactions_pb2.Define:
        span_start793 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("define")
        _t1530 = self.parse_fragment()
        fragment792 = _t1530
        self.consume_literal(")")
        _t1531 = transactions_pb2.Define(fragment=fragment792)
        result794 = _t1531
        self.record_span(span_start793, "Define")
        return result794

    def parse_fragment(self) -> fragments_pb2.Fragment:
        span_start800 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("fragment")
        _t1532 = self.parse_new_fragment_id()
        new_fragment_id795 = _t1532
        xs796 = []
        cond797 = self.match_lookahead_literal("(", 0)
        while cond797:
            _t1533 = self.parse_declaration()
            item798 = _t1533
            xs796.append(item798)
            cond797 = self.match_lookahead_literal("(", 0)
        declarations799 = xs796
        self.consume_literal(")")
        result801 = self.construct_fragment(new_fragment_id795, declarations799)
        self.record_span(span_start800, "Fragment")
        return result801

    def parse_new_fragment_id(self) -> fragments_pb2.FragmentId:
        span_start803 = self.span_start()
        _t1534 = self.parse_fragment_id()
        fragment_id802 = _t1534
        self.start_fragment(fragment_id802)
        result804 = fragment_id802
        self.record_span(span_start803, "FragmentId")
        return result804

    def parse_declaration(self) -> logic_pb2.Declaration:
        span_start810 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("iceberg_data", 1):
                _t1536 = 3
            else:
                if self.match_lookahead_literal("functional_dependency", 1):
                    _t1537 = 2
                else:
                    if self.match_lookahead_literal("edb", 1):
                        _t1538 = 3
                    else:
                        if self.match_lookahead_literal("def", 1):
                            _t1539 = 0
                        else:
                            if self.match_lookahead_literal("csv_data", 1):
                                _t1540 = 3
                            else:
                                if self.match_lookahead_literal("betree_relation", 1):
                                    _t1541 = 3
                                else:
                                    if self.match_lookahead_literal("algorithm", 1):
                                        _t1542 = 1
                                    else:
                                        _t1542 = -1
                                    _t1541 = _t1542
                                _t1540 = _t1541
                            _t1539 = _t1540
                        _t1538 = _t1539
                    _t1537 = _t1538
                _t1536 = _t1537
            _t1535 = _t1536
        else:
            _t1535 = -1
        prediction805 = _t1535
        if prediction805 == 3:
            _t1544 = self.parse_data()
            data809 = _t1544
            _t1545 = logic_pb2.Declaration(data=data809)
            _t1543 = _t1545
        else:
            if prediction805 == 2:
                _t1547 = self.parse_constraint()
                constraint808 = _t1547
                _t1548 = logic_pb2.Declaration(constraint=constraint808)
                _t1546 = _t1548
            else:
                if prediction805 == 1:
                    _t1550 = self.parse_algorithm()
                    algorithm807 = _t1550
                    _t1551 = logic_pb2.Declaration(algorithm=algorithm807)
                    _t1549 = _t1551
                else:
                    if prediction805 == 0:
                        _t1553 = self.parse_def()
                        def806 = _t1553
                        _t1554 = logic_pb2.Declaration()
                        getattr(_t1554, 'def').CopyFrom(def806)
                        _t1552 = _t1554
                    else:
                        raise ParseError("Unexpected token in declaration" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                    _t1549 = _t1552
                _t1546 = _t1549
            _t1543 = _t1546
        result811 = _t1543
        self.record_span(span_start810, "Declaration")
        return result811

    def parse_def(self) -> logic_pb2.Def:
        span_start815 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("def")
        _t1555 = self.parse_relation_id()
        relation_id812 = _t1555
        _t1556 = self.parse_abstraction()
        abstraction813 = _t1556
        if self.match_lookahead_literal("(", 0):
            _t1558 = self.parse_attrs()
            _t1557 = _t1558
        else:
            _t1557 = None
        attrs814 = _t1557
        self.consume_literal(")")
        _t1559 = logic_pb2.Def(name=relation_id812, body=abstraction813, attrs=(attrs814 if attrs814 is not None else []))
        result816 = _t1559
        self.record_span(span_start815, "Def")
        return result816

    def parse_relation_id(self) -> logic_pb2.RelationId:
        span_start820 = self.span_start()
        if self.match_lookahead_literal(":", 0):
            _t1560 = 0
        else:
            if self.match_lookahead_terminal("UINT128", 0):
                _t1561 = 1
            else:
                _t1561 = -1
            _t1560 = _t1561
        prediction817 = _t1560
        if prediction817 == 1:
            uint128819 = self.consume_terminal("UINT128")
            _t1562 = logic_pb2.RelationId(id_low=uint128819.low, id_high=uint128819.high)
        else:
            if prediction817 == 0:
                self.consume_literal(":")
                symbol818 = self.consume_terminal("SYMBOL")
                _t1563 = self.relation_id_from_string(symbol818)
            else:
                raise ParseError("Unexpected token in relation_id" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t1562 = _t1563
        result821 = _t1562
        self.record_span(span_start820, "RelationId")
        return result821

    def parse_abstraction(self) -> logic_pb2.Abstraction:
        span_start824 = self.span_start()
        self.consume_literal("(")
        _t1564 = self.parse_bindings()
        bindings822 = _t1564
        _t1565 = self.parse_formula()
        formula823 = _t1565
        self.consume_literal(")")
        _t1566 = logic_pb2.Abstraction(vars=(list(bindings822[0]) + list(bindings822[1] if bindings822[1] is not None else [])), value=formula823)
        result825 = _t1566
        self.record_span(span_start824, "Abstraction")
        return result825

    def parse_bindings(self) -> tuple[Sequence[logic_pb2.Binding], Sequence[logic_pb2.Binding]]:
        self.consume_literal("[")
        xs826 = []
        cond827 = self.match_lookahead_terminal("SYMBOL", 0)
        while cond827:
            _t1567 = self.parse_binding()
            item828 = _t1567
            xs826.append(item828)
            cond827 = self.match_lookahead_terminal("SYMBOL", 0)
        bindings829 = xs826
        if self.match_lookahead_literal("|", 0):
            _t1569 = self.parse_value_bindings()
            _t1568 = _t1569
        else:
            _t1568 = None
        value_bindings830 = _t1568
        self.consume_literal("]")
        return (bindings829, (value_bindings830 if value_bindings830 is not None else []),)

    def parse_binding(self) -> logic_pb2.Binding:
        span_start833 = self.span_start()
        symbol831 = self.consume_terminal("SYMBOL")
        self.consume_literal("::")
        _t1570 = self.parse_type()
        type832 = _t1570
        _t1571 = logic_pb2.Var(name=symbol831)
        _t1572 = logic_pb2.Binding(var=_t1571, type=type832)
        result834 = _t1572
        self.record_span(span_start833, "Binding")
        return result834

    def parse_type(self) -> logic_pb2.Type:
        span_start851 = self.span_start()
        if self.match_lookahead_literal("UNKNOWN", 0):
            _t1573 = 0
        else:
            if self.match_lookahead_literal("UINT32", 0):
                _t1574 = 13
            else:
                if self.match_lookahead_literal("UINT128", 0):
                    _t1575 = 4
                else:
                    if self.match_lookahead_literal("STRING", 0):
                        _t1576 = 1
                    else:
                        if self.match_lookahead_literal("MISSING", 0):
                            _t1577 = 8
                        else:
                            if self.match_lookahead_literal("INT32", 0):
                                _t1578 = 11
                            else:
                                if self.match_lookahead_literal("INT128", 0):
                                    _t1579 = 5
                                else:
                                    if self.match_lookahead_literal("INT", 0):
                                        _t1580 = 2
                                    else:
                                        if self.match_lookahead_literal("FLOAT32", 0):
                                            _t1581 = 12
                                        else:
                                            if self.match_lookahead_literal("FLOAT", 0):
                                                _t1582 = 3
                                            else:
                                                if self.match_lookahead_literal("DATETIME", 0):
                                                    _t1583 = 7
                                                else:
                                                    if self.match_lookahead_literal("DATE", 0):
                                                        _t1584 = 6
                                                    else:
                                                        if self.match_lookahead_literal("BOOLEAN", 0):
                                                            _t1585 = 10
                                                        else:
                                                            if self.match_lookahead_literal("(", 0):
                                                                if self.match_lookahead_literal("FIXED", 1):
                                                                    _t1587 = 14
                                                                else:
                                                                    if self.match_lookahead_literal("DECIMAL", 1):
                                                                        _t1588 = 9
                                                                    else:
                                                                        _t1588 = -1
                                                                    _t1587 = _t1588
                                                                _t1586 = _t1587
                                                            else:
                                                                _t1586 = -1
                                                            _t1585 = _t1586
                                                        _t1584 = _t1585
                                                    _t1583 = _t1584
                                                _t1582 = _t1583
                                            _t1581 = _t1582
                                        _t1580 = _t1581
                                    _t1579 = _t1580
                                _t1578 = _t1579
                            _t1577 = _t1578
                        _t1576 = _t1577
                    _t1575 = _t1576
                _t1574 = _t1575
            _t1573 = _t1574
        prediction835 = _t1573
        if prediction835 == 14:
            _t1590 = self.parse_fixed_type()
            fixed_type850 = _t1590
            _t1591 = logic_pb2.Type(fixed_type=fixed_type850)
            _t1589 = _t1591
        else:
            if prediction835 == 13:
                _t1593 = self.parse_uint32_type()
                uint32_type849 = _t1593
                _t1594 = logic_pb2.Type(uint32_type=uint32_type849)
                _t1592 = _t1594
            else:
                if prediction835 == 12:
                    _t1596 = self.parse_float32_type()
                    float32_type848 = _t1596
                    _t1597 = logic_pb2.Type(float32_type=float32_type848)
                    _t1595 = _t1597
                else:
                    if prediction835 == 11:
                        _t1599 = self.parse_int32_type()
                        int32_type847 = _t1599
                        _t1600 = logic_pb2.Type(int32_type=int32_type847)
                        _t1598 = _t1600
                    else:
                        if prediction835 == 10:
                            _t1602 = self.parse_boolean_type()
                            boolean_type846 = _t1602
                            _t1603 = logic_pb2.Type(boolean_type=boolean_type846)
                            _t1601 = _t1603
                        else:
                            if prediction835 == 9:
                                _t1605 = self.parse_decimal_type()
                                decimal_type845 = _t1605
                                _t1606 = logic_pb2.Type(decimal_type=decimal_type845)
                                _t1604 = _t1606
                            else:
                                if prediction835 == 8:
                                    _t1608 = self.parse_missing_type()
                                    missing_type844 = _t1608
                                    _t1609 = logic_pb2.Type(missing_type=missing_type844)
                                    _t1607 = _t1609
                                else:
                                    if prediction835 == 7:
                                        _t1611 = self.parse_datetime_type()
                                        datetime_type843 = _t1611
                                        _t1612 = logic_pb2.Type(datetime_type=datetime_type843)
                                        _t1610 = _t1612
                                    else:
                                        if prediction835 == 6:
                                            _t1614 = self.parse_date_type()
                                            date_type842 = _t1614
                                            _t1615 = logic_pb2.Type(date_type=date_type842)
                                            _t1613 = _t1615
                                        else:
                                            if prediction835 == 5:
                                                _t1617 = self.parse_int128_type()
                                                int128_type841 = _t1617
                                                _t1618 = logic_pb2.Type(int128_type=int128_type841)
                                                _t1616 = _t1618
                                            else:
                                                if prediction835 == 4:
                                                    _t1620 = self.parse_uint128_type()
                                                    uint128_type840 = _t1620
                                                    _t1621 = logic_pb2.Type(uint128_type=uint128_type840)
                                                    _t1619 = _t1621
                                                else:
                                                    if prediction835 == 3:
                                                        _t1623 = self.parse_float_type()
                                                        float_type839 = _t1623
                                                        _t1624 = logic_pb2.Type(float_type=float_type839)
                                                        _t1622 = _t1624
                                                    else:
                                                        if prediction835 == 2:
                                                            _t1626 = self.parse_int_type()
                                                            int_type838 = _t1626
                                                            _t1627 = logic_pb2.Type(int_type=int_type838)
                                                            _t1625 = _t1627
                                                        else:
                                                            if prediction835 == 1:
                                                                _t1629 = self.parse_string_type()
                                                                string_type837 = _t1629
                                                                _t1630 = logic_pb2.Type(string_type=string_type837)
                                                                _t1628 = _t1630
                                                            else:
                                                                if prediction835 == 0:
                                                                    _t1632 = self.parse_unspecified_type()
                                                                    unspecified_type836 = _t1632
                                                                    _t1633 = logic_pb2.Type(unspecified_type=unspecified_type836)
                                                                    _t1631 = _t1633
                                                                else:
                                                                    raise ParseError("Unexpected token in type" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                                                                _t1628 = _t1631
                                                            _t1625 = _t1628
                                                        _t1622 = _t1625
                                                    _t1619 = _t1622
                                                _t1616 = _t1619
                                            _t1613 = _t1616
                                        _t1610 = _t1613
                                    _t1607 = _t1610
                                _t1604 = _t1607
                            _t1601 = _t1604
                        _t1598 = _t1601
                    _t1595 = _t1598
                _t1592 = _t1595
            _t1589 = _t1592
        result852 = _t1589
        self.record_span(span_start851, "Type")
        return result852

    def parse_unspecified_type(self) -> logic_pb2.UnspecifiedType:
        span_start853 = self.span_start()
        self.consume_literal("UNKNOWN")
        _t1634 = logic_pb2.UnspecifiedType()
        result854 = _t1634
        self.record_span(span_start853, "UnspecifiedType")
        return result854

    def parse_string_type(self) -> logic_pb2.StringType:
        span_start855 = self.span_start()
        self.consume_literal("STRING")
        _t1635 = logic_pb2.StringType()
        result856 = _t1635
        self.record_span(span_start855, "StringType")
        return result856

    def parse_int_type(self) -> logic_pb2.IntType:
        span_start857 = self.span_start()
        self.consume_literal("INT")
        _t1636 = logic_pb2.IntType()
        result858 = _t1636
        self.record_span(span_start857, "IntType")
        return result858

    def parse_float_type(self) -> logic_pb2.FloatType:
        span_start859 = self.span_start()
        self.consume_literal("FLOAT")
        _t1637 = logic_pb2.FloatType()
        result860 = _t1637
        self.record_span(span_start859, "FloatType")
        return result860

    def parse_uint128_type(self) -> logic_pb2.UInt128Type:
        span_start861 = self.span_start()
        self.consume_literal("UINT128")
        _t1638 = logic_pb2.UInt128Type()
        result862 = _t1638
        self.record_span(span_start861, "UInt128Type")
        return result862

    def parse_int128_type(self) -> logic_pb2.Int128Type:
        span_start863 = self.span_start()
        self.consume_literal("INT128")
        _t1639 = logic_pb2.Int128Type()
        result864 = _t1639
        self.record_span(span_start863, "Int128Type")
        return result864

    def parse_date_type(self) -> logic_pb2.DateType:
        span_start865 = self.span_start()
        self.consume_literal("DATE")
        _t1640 = logic_pb2.DateType()
        result866 = _t1640
        self.record_span(span_start865, "DateType")
        return result866

    def parse_datetime_type(self) -> logic_pb2.DateTimeType:
        span_start867 = self.span_start()
        self.consume_literal("DATETIME")
        _t1641 = logic_pb2.DateTimeType()
        result868 = _t1641
        self.record_span(span_start867, "DateTimeType")
        return result868

    def parse_missing_type(self) -> logic_pb2.MissingType:
        span_start869 = self.span_start()
        self.consume_literal("MISSING")
        _t1642 = logic_pb2.MissingType()
        result870 = _t1642
        self.record_span(span_start869, "MissingType")
        return result870

    def parse_decimal_type(self) -> logic_pb2.DecimalType:
        span_start873 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("DECIMAL")
        int871 = self.consume_terminal("INT")
        int_3872 = self.consume_terminal("INT")
        self.consume_literal(")")
        _t1643 = logic_pb2.DecimalType(precision=int(int871), scale=int(int_3872))
        result874 = _t1643
        self.record_span(span_start873, "DecimalType")
        return result874

    def parse_boolean_type(self) -> logic_pb2.BooleanType:
        span_start875 = self.span_start()
        self.consume_literal("BOOLEAN")
        _t1644 = logic_pb2.BooleanType()
        result876 = _t1644
        self.record_span(span_start875, "BooleanType")
        return result876

    def parse_int32_type(self) -> logic_pb2.Int32Type:
        span_start877 = self.span_start()
        self.consume_literal("INT32")
        _t1645 = logic_pb2.Int32Type()
        result878 = _t1645
        self.record_span(span_start877, "Int32Type")
        return result878

    def parse_float32_type(self) -> logic_pb2.Float32Type:
        span_start879 = self.span_start()
        self.consume_literal("FLOAT32")
        _t1646 = logic_pb2.Float32Type()
        result880 = _t1646
        self.record_span(span_start879, "Float32Type")
        return result880

    def parse_uint32_type(self) -> logic_pb2.UInt32Type:
        span_start881 = self.span_start()
        self.consume_literal("UINT32")
        _t1647 = logic_pb2.UInt32Type()
        result882 = _t1647
        self.record_span(span_start881, "UInt32Type")
        return result882

    def parse_fixed_type(self) -> logic_pb2.FixedType:
        span_start884 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("FIXED")
        int883 = self.consume_terminal("INT")
        self.consume_literal(")")
        _t1648 = logic_pb2.FixedType(length=int(int883))
        result885 = _t1648
        self.record_span(span_start884, "FixedType")
        return result885

    def parse_value_bindings(self) -> Sequence[logic_pb2.Binding]:
        self.consume_literal("|")
        xs886 = []
        cond887 = self.match_lookahead_terminal("SYMBOL", 0)
        while cond887:
            _t1649 = self.parse_binding()
            item888 = _t1649
            xs886.append(item888)
            cond887 = self.match_lookahead_terminal("SYMBOL", 0)
        bindings889 = xs886
        return bindings889

    def parse_formula(self) -> logic_pb2.Formula:
        span_start904 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("true", 1):
                _t1651 = 0
            else:
                if self.match_lookahead_literal("relatom", 1):
                    _t1652 = 11
                else:
                    if self.match_lookahead_literal("reduce", 1):
                        _t1653 = 3
                    else:
                        if self.match_lookahead_literal("primitive", 1):
                            _t1654 = 10
                        else:
                            if self.match_lookahead_literal("pragma", 1):
                                _t1655 = 9
                            else:
                                if self.match_lookahead_literal("or", 1):
                                    _t1656 = 5
                                else:
                                    if self.match_lookahead_literal("not", 1):
                                        _t1657 = 6
                                    else:
                                        if self.match_lookahead_literal("ffi", 1):
                                            _t1658 = 7
                                        else:
                                            if self.match_lookahead_literal("false", 1):
                                                _t1659 = 1
                                            else:
                                                if self.match_lookahead_literal("exists", 1):
                                                    _t1660 = 2
                                                else:
                                                    if self.match_lookahead_literal("cast", 1):
                                                        _t1661 = 12
                                                    else:
                                                        if self.match_lookahead_literal("atom", 1):
                                                            _t1662 = 8
                                                        else:
                                                            if self.match_lookahead_literal("and", 1):
                                                                _t1663 = 4
                                                            else:
                                                                if self.match_lookahead_literal(">=", 1):
                                                                    _t1664 = 10
                                                                else:
                                                                    if self.match_lookahead_literal(">", 1):
                                                                        _t1665 = 10
                                                                    else:
                                                                        if self.match_lookahead_literal("=", 1):
                                                                            _t1666 = 10
                                                                        else:
                                                                            if self.match_lookahead_literal("<=", 1):
                                                                                _t1667 = 10
                                                                            else:
                                                                                if self.match_lookahead_literal("<", 1):
                                                                                    _t1668 = 10
                                                                                else:
                                                                                    if self.match_lookahead_literal("/", 1):
                                                                                        _t1669 = 10
                                                                                    else:
                                                                                        if self.match_lookahead_literal("-", 1):
                                                                                            _t1670 = 10
                                                                                        else:
                                                                                            if self.match_lookahead_literal("+", 1):
                                                                                                _t1671 = 10
                                                                                            else:
                                                                                                if self.match_lookahead_literal("*", 1):
                                                                                                    _t1672 = 10
                                                                                                else:
                                                                                                    _t1672 = -1
                                                                                                _t1671 = _t1672
                                                                                            _t1670 = _t1671
                                                                                        _t1669 = _t1670
                                                                                    _t1668 = _t1669
                                                                                _t1667 = _t1668
                                                                            _t1666 = _t1667
                                                                        _t1665 = _t1666
                                                                    _t1664 = _t1665
                                                                _t1663 = _t1664
                                                            _t1662 = _t1663
                                                        _t1661 = _t1662
                                                    _t1660 = _t1661
                                                _t1659 = _t1660
                                            _t1658 = _t1659
                                        _t1657 = _t1658
                                    _t1656 = _t1657
                                _t1655 = _t1656
                            _t1654 = _t1655
                        _t1653 = _t1654
                    _t1652 = _t1653
                _t1651 = _t1652
            _t1650 = _t1651
        else:
            _t1650 = -1
        prediction890 = _t1650
        if prediction890 == 12:
            _t1674 = self.parse_cast()
            cast903 = _t1674
            _t1675 = logic_pb2.Formula(cast=cast903)
            _t1673 = _t1675
        else:
            if prediction890 == 11:
                _t1677 = self.parse_rel_atom()
                rel_atom902 = _t1677
                _t1678 = logic_pb2.Formula(rel_atom=rel_atom902)
                _t1676 = _t1678
            else:
                if prediction890 == 10:
                    _t1680 = self.parse_primitive()
                    primitive901 = _t1680
                    _t1681 = logic_pb2.Formula(primitive=primitive901)
                    _t1679 = _t1681
                else:
                    if prediction890 == 9:
                        _t1683 = self.parse_pragma()
                        pragma900 = _t1683
                        _t1684 = logic_pb2.Formula(pragma=pragma900)
                        _t1682 = _t1684
                    else:
                        if prediction890 == 8:
                            _t1686 = self.parse_atom()
                            atom899 = _t1686
                            _t1687 = logic_pb2.Formula(atom=atom899)
                            _t1685 = _t1687
                        else:
                            if prediction890 == 7:
                                _t1689 = self.parse_ffi()
                                ffi898 = _t1689
                                _t1690 = logic_pb2.Formula(ffi=ffi898)
                                _t1688 = _t1690
                            else:
                                if prediction890 == 6:
                                    _t1692 = self.parse_not()
                                    not897 = _t1692
                                    _t1693 = logic_pb2.Formula()
                                    getattr(_t1693, 'not').CopyFrom(not897)
                                    _t1691 = _t1693
                                else:
                                    if prediction890 == 5:
                                        _t1695 = self.parse_disjunction()
                                        disjunction896 = _t1695
                                        _t1696 = logic_pb2.Formula(disjunction=disjunction896)
                                        _t1694 = _t1696
                                    else:
                                        if prediction890 == 4:
                                            _t1698 = self.parse_conjunction()
                                            conjunction895 = _t1698
                                            _t1699 = logic_pb2.Formula(conjunction=conjunction895)
                                            _t1697 = _t1699
                                        else:
                                            if prediction890 == 3:
                                                _t1701 = self.parse_reduce()
                                                reduce894 = _t1701
                                                _t1702 = logic_pb2.Formula(reduce=reduce894)
                                                _t1700 = _t1702
                                            else:
                                                if prediction890 == 2:
                                                    _t1704 = self.parse_exists()
                                                    exists893 = _t1704
                                                    _t1705 = logic_pb2.Formula(exists=exists893)
                                                    _t1703 = _t1705
                                                else:
                                                    if prediction890 == 1:
                                                        _t1707 = self.parse_false()
                                                        false892 = _t1707
                                                        _t1708 = logic_pb2.Formula(disjunction=false892)
                                                        _t1706 = _t1708
                                                    else:
                                                        if prediction890 == 0:
                                                            _t1710 = self.parse_true()
                                                            true891 = _t1710
                                                            _t1711 = logic_pb2.Formula(conjunction=true891)
                                                            _t1709 = _t1711
                                                        else:
                                                            raise ParseError("Unexpected token in formula" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                                                        _t1706 = _t1709
                                                    _t1703 = _t1706
                                                _t1700 = _t1703
                                            _t1697 = _t1700
                                        _t1694 = _t1697
                                    _t1691 = _t1694
                                _t1688 = _t1691
                            _t1685 = _t1688
                        _t1682 = _t1685
                    _t1679 = _t1682
                _t1676 = _t1679
            _t1673 = _t1676
        result905 = _t1673
        self.record_span(span_start904, "Formula")
        return result905

    def parse_true(self) -> logic_pb2.Conjunction:
        span_start906 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("true")
        self.consume_literal(")")
        _t1712 = logic_pb2.Conjunction(args=[])
        result907 = _t1712
        self.record_span(span_start906, "Conjunction")
        return result907

    def parse_false(self) -> logic_pb2.Disjunction:
        span_start908 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("false")
        self.consume_literal(")")
        _t1713 = logic_pb2.Disjunction(args=[])
        result909 = _t1713
        self.record_span(span_start908, "Disjunction")
        return result909

    def parse_exists(self) -> logic_pb2.Exists:
        span_start912 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("exists")
        _t1714 = self.parse_bindings()
        bindings910 = _t1714
        _t1715 = self.parse_formula()
        formula911 = _t1715
        self.consume_literal(")")
        _t1716 = logic_pb2.Abstraction(vars=(list(bindings910[0]) + list(bindings910[1] if bindings910[1] is not None else [])), value=formula911)
        _t1717 = logic_pb2.Exists(body=_t1716)
        result913 = _t1717
        self.record_span(span_start912, "Exists")
        return result913

    def parse_reduce(self) -> logic_pb2.Reduce:
        span_start917 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("reduce")
        _t1718 = self.parse_abstraction()
        abstraction914 = _t1718
        _t1719 = self.parse_abstraction()
        abstraction_3915 = _t1719
        _t1720 = self.parse_terms()
        terms916 = _t1720
        self.consume_literal(")")
        _t1721 = logic_pb2.Reduce(op=abstraction914, body=abstraction_3915, terms=terms916)
        result918 = _t1721
        self.record_span(span_start917, "Reduce")
        return result918

    def parse_terms(self) -> Sequence[logic_pb2.Term]:
        self.consume_literal("(")
        self.consume_literal("terms")
        xs919 = []
        cond920 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        while cond920:
            _t1722 = self.parse_term()
            item921 = _t1722
            xs919.append(item921)
            cond920 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        terms922 = xs919
        self.consume_literal(")")
        return terms922

    def parse_term(self) -> logic_pb2.Term:
        span_start926 = self.span_start()
        if self.match_lookahead_literal("true", 0):
            _t1723 = 1
        else:
            if self.match_lookahead_literal("missing", 0):
                _t1724 = 1
            else:
                if self.match_lookahead_literal("false", 0):
                    _t1725 = 1
                else:
                    if self.match_lookahead_literal("(", 0):
                        _t1726 = 1
                    else:
                        if self.match_lookahead_terminal("SYMBOL", 0):
                            _t1727 = 0
                        else:
                            if self.match_lookahead_terminal("UINT32", 0):
                                _t1728 = 1
                            else:
                                if self.match_lookahead_terminal("UINT128", 0):
                                    _t1729 = 1
                                else:
                                    if self.match_lookahead_terminal("STRING", 0):
                                        _t1730 = 1
                                    else:
                                        if self.match_lookahead_terminal("INT32", 0):
                                            _t1731 = 1
                                        else:
                                            if self.match_lookahead_terminal("INT128", 0):
                                                _t1732 = 1
                                            else:
                                                if self.match_lookahead_terminal("INT", 0):
                                                    _t1733 = 1
                                                else:
                                                    if self.match_lookahead_terminal("FLOAT32", 0):
                                                        _t1734 = 1
                                                    else:
                                                        if self.match_lookahead_terminal("FLOAT", 0):
                                                            _t1735 = 1
                                                        else:
                                                            if self.match_lookahead_terminal("DECIMAL", 0):
                                                                _t1736 = 1
                                                            else:
                                                                _t1736 = -1
                                                            _t1735 = _t1736
                                                        _t1734 = _t1735
                                                    _t1733 = _t1734
                                                _t1732 = _t1733
                                            _t1731 = _t1732
                                        _t1730 = _t1731
                                    _t1729 = _t1730
                                _t1728 = _t1729
                            _t1727 = _t1728
                        _t1726 = _t1727
                    _t1725 = _t1726
                _t1724 = _t1725
            _t1723 = _t1724
        prediction923 = _t1723
        if prediction923 == 1:
            _t1738 = self.parse_value()
            value925 = _t1738
            _t1739 = logic_pb2.Term(constant=value925)
            _t1737 = _t1739
        else:
            if prediction923 == 0:
                _t1741 = self.parse_var()
                var924 = _t1741
                _t1742 = logic_pb2.Term(var=var924)
                _t1740 = _t1742
            else:
                raise ParseError("Unexpected token in term" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t1737 = _t1740
        result927 = _t1737
        self.record_span(span_start926, "Term")
        return result927

    def parse_var(self) -> logic_pb2.Var:
        span_start929 = self.span_start()
        symbol928 = self.consume_terminal("SYMBOL")
        _t1743 = logic_pb2.Var(name=symbol928)
        result930 = _t1743
        self.record_span(span_start929, "Var")
        return result930

    def parse_value(self) -> logic_pb2.Value:
        span_start944 = self.span_start()
        if self.match_lookahead_literal("true", 0):
            _t1744 = 12
        else:
            if self.match_lookahead_literal("missing", 0):
                _t1745 = 11
            else:
                if self.match_lookahead_literal("false", 0):
                    _t1746 = 12
                else:
                    if self.match_lookahead_literal("(", 0):
                        if self.match_lookahead_literal("datetime", 1):
                            _t1748 = 1
                        else:
                            if self.match_lookahead_literal("date", 1):
                                _t1749 = 0
                            else:
                                _t1749 = -1
                            _t1748 = _t1749
                        _t1747 = _t1748
                    else:
                        if self.match_lookahead_terminal("UINT32", 0):
                            _t1750 = 7
                        else:
                            if self.match_lookahead_terminal("UINT128", 0):
                                _t1751 = 8
                            else:
                                if self.match_lookahead_terminal("STRING", 0):
                                    _t1752 = 2
                                else:
                                    if self.match_lookahead_terminal("INT32", 0):
                                        _t1753 = 3
                                    else:
                                        if self.match_lookahead_terminal("INT128", 0):
                                            _t1754 = 9
                                        else:
                                            if self.match_lookahead_terminal("INT", 0):
                                                _t1755 = 4
                                            else:
                                                if self.match_lookahead_terminal("FLOAT32", 0):
                                                    _t1756 = 5
                                                else:
                                                    if self.match_lookahead_terminal("FLOAT", 0):
                                                        _t1757 = 6
                                                    else:
                                                        if self.match_lookahead_terminal("DECIMAL", 0):
                                                            _t1758 = 10
                                                        else:
                                                            _t1758 = -1
                                                        _t1757 = _t1758
                                                    _t1756 = _t1757
                                                _t1755 = _t1756
                                            _t1754 = _t1755
                                        _t1753 = _t1754
                                    _t1752 = _t1753
                                _t1751 = _t1752
                            _t1750 = _t1751
                        _t1747 = _t1750
                    _t1746 = _t1747
                _t1745 = _t1746
            _t1744 = _t1745
        prediction931 = _t1744
        if prediction931 == 12:
            _t1760 = self.parse_boolean_value()
            boolean_value943 = _t1760
            _t1761 = logic_pb2.Value(boolean_value=boolean_value943)
            _t1759 = _t1761
        else:
            if prediction931 == 11:
                self.consume_literal("missing")
                _t1763 = logic_pb2.MissingValue()
                _t1764 = logic_pb2.Value(missing_value=_t1763)
                _t1762 = _t1764
            else:
                if prediction931 == 10:
                    formatted_decimal942 = self.consume_terminal("DECIMAL")
                    _t1766 = logic_pb2.Value(decimal_value=formatted_decimal942)
                    _t1765 = _t1766
                else:
                    if prediction931 == 9:
                        formatted_int128941 = self.consume_terminal("INT128")
                        _t1768 = logic_pb2.Value(int128_value=formatted_int128941)
                        _t1767 = _t1768
                    else:
                        if prediction931 == 8:
                            formatted_uint128940 = self.consume_terminal("UINT128")
                            _t1770 = logic_pb2.Value(uint128_value=formatted_uint128940)
                            _t1769 = _t1770
                        else:
                            if prediction931 == 7:
                                formatted_uint32939 = self.consume_terminal("UINT32")
                                _t1772 = logic_pb2.Value(uint32_value=formatted_uint32939)
                                _t1771 = _t1772
                            else:
                                if prediction931 == 6:
                                    formatted_float938 = self.consume_terminal("FLOAT")
                                    _t1774 = logic_pb2.Value(float_value=formatted_float938)
                                    _t1773 = _t1774
                                else:
                                    if prediction931 == 5:
                                        formatted_float32937 = self.consume_terminal("FLOAT32")
                                        _t1776 = logic_pb2.Value(float32_value=formatted_float32937)
                                        _t1775 = _t1776
                                    else:
                                        if prediction931 == 4:
                                            formatted_int936 = self.consume_terminal("INT")
                                            _t1778 = logic_pb2.Value(int_value=formatted_int936)
                                            _t1777 = _t1778
                                        else:
                                            if prediction931 == 3:
                                                formatted_int32935 = self.consume_terminal("INT32")
                                                _t1780 = logic_pb2.Value(int32_value=formatted_int32935)
                                                _t1779 = _t1780
                                            else:
                                                if prediction931 == 2:
                                                    formatted_string934 = self.consume_terminal("STRING")
                                                    _t1782 = logic_pb2.Value(string_value=formatted_string934)
                                                    _t1781 = _t1782
                                                else:
                                                    if prediction931 == 1:
                                                        _t1784 = self.parse_datetime()
                                                        datetime933 = _t1784
                                                        _t1785 = logic_pb2.Value(datetime_value=datetime933)
                                                        _t1783 = _t1785
                                                    else:
                                                        if prediction931 == 0:
                                                            _t1787 = self.parse_date()
                                                            date932 = _t1787
                                                            _t1788 = logic_pb2.Value(date_value=date932)
                                                            _t1786 = _t1788
                                                        else:
                                                            raise ParseError("Unexpected token in value" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                                                        _t1783 = _t1786
                                                    _t1781 = _t1783
                                                _t1779 = _t1781
                                            _t1777 = _t1779
                                        _t1775 = _t1777
                                    _t1773 = _t1775
                                _t1771 = _t1773
                            _t1769 = _t1771
                        _t1767 = _t1769
                    _t1765 = _t1767
                _t1762 = _t1765
            _t1759 = _t1762
        result945 = _t1759
        self.record_span(span_start944, "Value")
        return result945

    def parse_date(self) -> logic_pb2.DateValue:
        span_start949 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("date")
        formatted_int946 = self.consume_terminal("INT")
        formatted_int_3947 = self.consume_terminal("INT")
        formatted_int_4948 = self.consume_terminal("INT")
        self.consume_literal(")")
        _t1789 = logic_pb2.DateValue(year=int(formatted_int946), month=int(formatted_int_3947), day=int(formatted_int_4948))
        result950 = _t1789
        self.record_span(span_start949, "DateValue")
        return result950

    def parse_datetime(self) -> logic_pb2.DateTimeValue:
        span_start958 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("datetime")
        formatted_int951 = self.consume_terminal("INT")
        formatted_int_3952 = self.consume_terminal("INT")
        formatted_int_4953 = self.consume_terminal("INT")
        formatted_int_5954 = self.consume_terminal("INT")
        formatted_int_6955 = self.consume_terminal("INT")
        formatted_int_7956 = self.consume_terminal("INT")
        if self.match_lookahead_terminal("INT", 0):
            _t1790 = self.consume_terminal("INT")
        else:
            _t1790 = None
        formatted_int_8957 = _t1790
        self.consume_literal(")")
        _t1791 = logic_pb2.DateTimeValue(year=int(formatted_int951), month=int(formatted_int_3952), day=int(formatted_int_4953), hour=int(formatted_int_5954), minute=int(formatted_int_6955), second=int(formatted_int_7956), microsecond=int((formatted_int_8957 if formatted_int_8957 is not None else 0)))
        result959 = _t1791
        self.record_span(span_start958, "DateTimeValue")
        return result959

    def parse_conjunction(self) -> logic_pb2.Conjunction:
        span_start964 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("and")
        xs960 = []
        cond961 = self.match_lookahead_literal("(", 0)
        while cond961:
            _t1792 = self.parse_formula()
            item962 = _t1792
            xs960.append(item962)
            cond961 = self.match_lookahead_literal("(", 0)
        formulas963 = xs960
        self.consume_literal(")")
        _t1793 = logic_pb2.Conjunction(args=formulas963)
        result965 = _t1793
        self.record_span(span_start964, "Conjunction")
        return result965

    def parse_disjunction(self) -> logic_pb2.Disjunction:
        span_start970 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("or")
        xs966 = []
        cond967 = self.match_lookahead_literal("(", 0)
        while cond967:
            _t1794 = self.parse_formula()
            item968 = _t1794
            xs966.append(item968)
            cond967 = self.match_lookahead_literal("(", 0)
        formulas969 = xs966
        self.consume_literal(")")
        _t1795 = logic_pb2.Disjunction(args=formulas969)
        result971 = _t1795
        self.record_span(span_start970, "Disjunction")
        return result971

    def parse_not(self) -> logic_pb2.Not:
        span_start973 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("not")
        _t1796 = self.parse_formula()
        formula972 = _t1796
        self.consume_literal(")")
        _t1797 = logic_pb2.Not(arg=formula972)
        result974 = _t1797
        self.record_span(span_start973, "Not")
        return result974

    def parse_ffi(self) -> logic_pb2.FFI:
        span_start978 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("ffi")
        _t1798 = self.parse_name()
        name975 = _t1798
        _t1799 = self.parse_ffi_args()
        ffi_args976 = _t1799
        _t1800 = self.parse_terms()
        terms977 = _t1800
        self.consume_literal(")")
        _t1801 = logic_pb2.FFI(name=name975, args=ffi_args976, terms=terms977)
        result979 = _t1801
        self.record_span(span_start978, "FFI")
        return result979

    def parse_name(self) -> str:
        self.consume_literal(":")
        symbol980 = self.consume_terminal("SYMBOL")
        return symbol980

    def parse_ffi_args(self) -> Sequence[logic_pb2.Abstraction]:
        self.consume_literal("(")
        self.consume_literal("args")
        xs981 = []
        cond982 = self.match_lookahead_literal("(", 0)
        while cond982:
            _t1802 = self.parse_abstraction()
            item983 = _t1802
            xs981.append(item983)
            cond982 = self.match_lookahead_literal("(", 0)
        abstractions984 = xs981
        self.consume_literal(")")
        return abstractions984

    def parse_atom(self) -> logic_pb2.Atom:
        span_start990 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("atom")
        _t1803 = self.parse_relation_id()
        relation_id985 = _t1803
        xs986 = []
        cond987 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        while cond987:
            _t1804 = self.parse_term()
            item988 = _t1804
            xs986.append(item988)
            cond987 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        terms989 = xs986
        self.consume_literal(")")
        _t1805 = logic_pb2.Atom(name=relation_id985, terms=terms989)
        result991 = _t1805
        self.record_span(span_start990, "Atom")
        return result991

    def parse_pragma(self) -> logic_pb2.Pragma:
        span_start997 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("pragma")
        _t1806 = self.parse_name()
        name992 = _t1806
        xs993 = []
        cond994 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        while cond994:
            _t1807 = self.parse_term()
            item995 = _t1807
            xs993.append(item995)
            cond994 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        terms996 = xs993
        self.consume_literal(")")
        _t1808 = logic_pb2.Pragma(name=name992, terms=terms996)
        result998 = _t1808
        self.record_span(span_start997, "Pragma")
        return result998

    def parse_primitive(self) -> logic_pb2.Primitive:
        span_start1014 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("primitive", 1):
                _t1810 = 9
            else:
                if self.match_lookahead_literal(">=", 1):
                    _t1811 = 4
                else:
                    if self.match_lookahead_literal(">", 1):
                        _t1812 = 3
                    else:
                        if self.match_lookahead_literal("=", 1):
                            _t1813 = 0
                        else:
                            if self.match_lookahead_literal("<=", 1):
                                _t1814 = 2
                            else:
                                if self.match_lookahead_literal("<", 1):
                                    _t1815 = 1
                                else:
                                    if self.match_lookahead_literal("/", 1):
                                        _t1816 = 8
                                    else:
                                        if self.match_lookahead_literal("-", 1):
                                            _t1817 = 6
                                        else:
                                            if self.match_lookahead_literal("+", 1):
                                                _t1818 = 5
                                            else:
                                                if self.match_lookahead_literal("*", 1):
                                                    _t1819 = 7
                                                else:
                                                    _t1819 = -1
                                                _t1818 = _t1819
                                            _t1817 = _t1818
                                        _t1816 = _t1817
                                    _t1815 = _t1816
                                _t1814 = _t1815
                            _t1813 = _t1814
                        _t1812 = _t1813
                    _t1811 = _t1812
                _t1810 = _t1811
            _t1809 = _t1810
        else:
            _t1809 = -1
        prediction999 = _t1809
        if prediction999 == 9:
            self.consume_literal("(")
            self.consume_literal("primitive")
            _t1821 = self.parse_name()
            name1009 = _t1821
            xs1010 = []
            cond1011 = ((((((((((((((self.match_lookahead_literal("#", 0) or self.match_lookahead_literal("(", 0)) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
            while cond1011:
                _t1822 = self.parse_rel_term()
                item1012 = _t1822
                xs1010.append(item1012)
                cond1011 = ((((((((((((((self.match_lookahead_literal("#", 0) or self.match_lookahead_literal("(", 0)) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
            rel_terms1013 = xs1010
            self.consume_literal(")")
            _t1823 = logic_pb2.Primitive(name=name1009, terms=rel_terms1013)
            _t1820 = _t1823
        else:
            if prediction999 == 8:
                _t1825 = self.parse_divide()
                divide1008 = _t1825
                _t1824 = divide1008
            else:
                if prediction999 == 7:
                    _t1827 = self.parse_multiply()
                    multiply1007 = _t1827
                    _t1826 = multiply1007
                else:
                    if prediction999 == 6:
                        _t1829 = self.parse_minus()
                        minus1006 = _t1829
                        _t1828 = minus1006
                    else:
                        if prediction999 == 5:
                            _t1831 = self.parse_add()
                            add1005 = _t1831
                            _t1830 = add1005
                        else:
                            if prediction999 == 4:
                                _t1833 = self.parse_gt_eq()
                                gt_eq1004 = _t1833
                                _t1832 = gt_eq1004
                            else:
                                if prediction999 == 3:
                                    _t1835 = self.parse_gt()
                                    gt1003 = _t1835
                                    _t1834 = gt1003
                                else:
                                    if prediction999 == 2:
                                        _t1837 = self.parse_lt_eq()
                                        lt_eq1002 = _t1837
                                        _t1836 = lt_eq1002
                                    else:
                                        if prediction999 == 1:
                                            _t1839 = self.parse_lt()
                                            lt1001 = _t1839
                                            _t1838 = lt1001
                                        else:
                                            if prediction999 == 0:
                                                _t1841 = self.parse_eq()
                                                eq1000 = _t1841
                                                _t1840 = eq1000
                                            else:
                                                raise ParseError("Unexpected token in primitive" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                                            _t1838 = _t1840
                                        _t1836 = _t1838
                                    _t1834 = _t1836
                                _t1832 = _t1834
                            _t1830 = _t1832
                        _t1828 = _t1830
                    _t1826 = _t1828
                _t1824 = _t1826
            _t1820 = _t1824
        result1015 = _t1820
        self.record_span(span_start1014, "Primitive")
        return result1015

    def parse_eq(self) -> logic_pb2.Primitive:
        span_start1018 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("=")
        _t1842 = self.parse_term()
        term1016 = _t1842
        _t1843 = self.parse_term()
        term_31017 = _t1843
        self.consume_literal(")")
        _t1844 = logic_pb2.RelTerm(term=term1016)
        _t1845 = logic_pb2.RelTerm(term=term_31017)
        _t1846 = logic_pb2.Primitive(name="rel_primitive_eq", terms=[_t1844, _t1845])
        result1019 = _t1846
        self.record_span(span_start1018, "Primitive")
        return result1019

    def parse_lt(self) -> logic_pb2.Primitive:
        span_start1022 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("<")
        _t1847 = self.parse_term()
        term1020 = _t1847
        _t1848 = self.parse_term()
        term_31021 = _t1848
        self.consume_literal(")")
        _t1849 = logic_pb2.RelTerm(term=term1020)
        _t1850 = logic_pb2.RelTerm(term=term_31021)
        _t1851 = logic_pb2.Primitive(name="rel_primitive_lt_monotype", terms=[_t1849, _t1850])
        result1023 = _t1851
        self.record_span(span_start1022, "Primitive")
        return result1023

    def parse_lt_eq(self) -> logic_pb2.Primitive:
        span_start1026 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("<=")
        _t1852 = self.parse_term()
        term1024 = _t1852
        _t1853 = self.parse_term()
        term_31025 = _t1853
        self.consume_literal(")")
        _t1854 = logic_pb2.RelTerm(term=term1024)
        _t1855 = logic_pb2.RelTerm(term=term_31025)
        _t1856 = logic_pb2.Primitive(name="rel_primitive_lt_eq_monotype", terms=[_t1854, _t1855])
        result1027 = _t1856
        self.record_span(span_start1026, "Primitive")
        return result1027

    def parse_gt(self) -> logic_pb2.Primitive:
        span_start1030 = self.span_start()
        self.consume_literal("(")
        self.consume_literal(">")
        _t1857 = self.parse_term()
        term1028 = _t1857
        _t1858 = self.parse_term()
        term_31029 = _t1858
        self.consume_literal(")")
        _t1859 = logic_pb2.RelTerm(term=term1028)
        _t1860 = logic_pb2.RelTerm(term=term_31029)
        _t1861 = logic_pb2.Primitive(name="rel_primitive_gt_monotype", terms=[_t1859, _t1860])
        result1031 = _t1861
        self.record_span(span_start1030, "Primitive")
        return result1031

    def parse_gt_eq(self) -> logic_pb2.Primitive:
        span_start1034 = self.span_start()
        self.consume_literal("(")
        self.consume_literal(">=")
        _t1862 = self.parse_term()
        term1032 = _t1862
        _t1863 = self.parse_term()
        term_31033 = _t1863
        self.consume_literal(")")
        _t1864 = logic_pb2.RelTerm(term=term1032)
        _t1865 = logic_pb2.RelTerm(term=term_31033)
        _t1866 = logic_pb2.Primitive(name="rel_primitive_gt_eq_monotype", terms=[_t1864, _t1865])
        result1035 = _t1866
        self.record_span(span_start1034, "Primitive")
        return result1035

    def parse_add(self) -> logic_pb2.Primitive:
        span_start1039 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("+")
        _t1867 = self.parse_term()
        term1036 = _t1867
        _t1868 = self.parse_term()
        term_31037 = _t1868
        _t1869 = self.parse_term()
        term_41038 = _t1869
        self.consume_literal(")")
        _t1870 = logic_pb2.RelTerm(term=term1036)
        _t1871 = logic_pb2.RelTerm(term=term_31037)
        _t1872 = logic_pb2.RelTerm(term=term_41038)
        _t1873 = logic_pb2.Primitive(name="rel_primitive_add_monotype", terms=[_t1870, _t1871, _t1872])
        result1040 = _t1873
        self.record_span(span_start1039, "Primitive")
        return result1040

    def parse_minus(self) -> logic_pb2.Primitive:
        span_start1044 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("-")
        _t1874 = self.parse_term()
        term1041 = _t1874
        _t1875 = self.parse_term()
        term_31042 = _t1875
        _t1876 = self.parse_term()
        term_41043 = _t1876
        self.consume_literal(")")
        _t1877 = logic_pb2.RelTerm(term=term1041)
        _t1878 = logic_pb2.RelTerm(term=term_31042)
        _t1879 = logic_pb2.RelTerm(term=term_41043)
        _t1880 = logic_pb2.Primitive(name="rel_primitive_subtract_monotype", terms=[_t1877, _t1878, _t1879])
        result1045 = _t1880
        self.record_span(span_start1044, "Primitive")
        return result1045

    def parse_multiply(self) -> logic_pb2.Primitive:
        span_start1049 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("*")
        _t1881 = self.parse_term()
        term1046 = _t1881
        _t1882 = self.parse_term()
        term_31047 = _t1882
        _t1883 = self.parse_term()
        term_41048 = _t1883
        self.consume_literal(")")
        _t1884 = logic_pb2.RelTerm(term=term1046)
        _t1885 = logic_pb2.RelTerm(term=term_31047)
        _t1886 = logic_pb2.RelTerm(term=term_41048)
        _t1887 = logic_pb2.Primitive(name="rel_primitive_multiply_monotype", terms=[_t1884, _t1885, _t1886])
        result1050 = _t1887
        self.record_span(span_start1049, "Primitive")
        return result1050

    def parse_divide(self) -> logic_pb2.Primitive:
        span_start1054 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("/")
        _t1888 = self.parse_term()
        term1051 = _t1888
        _t1889 = self.parse_term()
        term_31052 = _t1889
        _t1890 = self.parse_term()
        term_41053 = _t1890
        self.consume_literal(")")
        _t1891 = logic_pb2.RelTerm(term=term1051)
        _t1892 = logic_pb2.RelTerm(term=term_31052)
        _t1893 = logic_pb2.RelTerm(term=term_41053)
        _t1894 = logic_pb2.Primitive(name="rel_primitive_divide_monotype", terms=[_t1891, _t1892, _t1893])
        result1055 = _t1894
        self.record_span(span_start1054, "Primitive")
        return result1055

    def parse_rel_term(self) -> logic_pb2.RelTerm:
        span_start1059 = self.span_start()
        if self.match_lookahead_literal("true", 0):
            _t1895 = 1
        else:
            if self.match_lookahead_literal("missing", 0):
                _t1896 = 1
            else:
                if self.match_lookahead_literal("false", 0):
                    _t1897 = 1
                else:
                    if self.match_lookahead_literal("(", 0):
                        _t1898 = 1
                    else:
                        if self.match_lookahead_literal("#", 0):
                            _t1899 = 0
                        else:
                            if self.match_lookahead_terminal("SYMBOL", 0):
                                _t1900 = 1
                            else:
                                if self.match_lookahead_terminal("UINT32", 0):
                                    _t1901 = 1
                                else:
                                    if self.match_lookahead_terminal("UINT128", 0):
                                        _t1902 = 1
                                    else:
                                        if self.match_lookahead_terminal("STRING", 0):
                                            _t1903 = 1
                                        else:
                                            if self.match_lookahead_terminal("INT32", 0):
                                                _t1904 = 1
                                            else:
                                                if self.match_lookahead_terminal("INT128", 0):
                                                    _t1905 = 1
                                                else:
                                                    if self.match_lookahead_terminal("INT", 0):
                                                        _t1906 = 1
                                                    else:
                                                        if self.match_lookahead_terminal("FLOAT32", 0):
                                                            _t1907 = 1
                                                        else:
                                                            if self.match_lookahead_terminal("FLOAT", 0):
                                                                _t1908 = 1
                                                            else:
                                                                if self.match_lookahead_terminal("DECIMAL", 0):
                                                                    _t1909 = 1
                                                                else:
                                                                    _t1909 = -1
                                                                _t1908 = _t1909
                                                            _t1907 = _t1908
                                                        _t1906 = _t1907
                                                    _t1905 = _t1906
                                                _t1904 = _t1905
                                            _t1903 = _t1904
                                        _t1902 = _t1903
                                    _t1901 = _t1902
                                _t1900 = _t1901
                            _t1899 = _t1900
                        _t1898 = _t1899
                    _t1897 = _t1898
                _t1896 = _t1897
            _t1895 = _t1896
        prediction1056 = _t1895
        if prediction1056 == 1:
            _t1911 = self.parse_term()
            term1058 = _t1911
            _t1912 = logic_pb2.RelTerm(term=term1058)
            _t1910 = _t1912
        else:
            if prediction1056 == 0:
                _t1914 = self.parse_specialized_value()
                specialized_value1057 = _t1914
                _t1915 = logic_pb2.RelTerm(specialized_value=specialized_value1057)
                _t1913 = _t1915
            else:
                raise ParseError("Unexpected token in rel_term" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t1910 = _t1913
        result1060 = _t1910
        self.record_span(span_start1059, "RelTerm")
        return result1060

    def parse_specialized_value(self) -> logic_pb2.Value:
        span_start1062 = self.span_start()
        self.consume_literal("#")
        _t1916 = self.parse_raw_value()
        raw_value1061 = _t1916
        result1063 = raw_value1061
        self.record_span(span_start1062, "Value")
        return result1063

    def parse_rel_atom(self) -> logic_pb2.RelAtom:
        span_start1069 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("relatom")
        _t1917 = self.parse_name()
        name1064 = _t1917
        xs1065 = []
        cond1066 = ((((((((((((((self.match_lookahead_literal("#", 0) or self.match_lookahead_literal("(", 0)) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        while cond1066:
            _t1918 = self.parse_rel_term()
            item1067 = _t1918
            xs1065.append(item1067)
            cond1066 = ((((((((((((((self.match_lookahead_literal("#", 0) or self.match_lookahead_literal("(", 0)) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        rel_terms1068 = xs1065
        self.consume_literal(")")
        _t1919 = logic_pb2.RelAtom(name=name1064, terms=rel_terms1068)
        result1070 = _t1919
        self.record_span(span_start1069, "RelAtom")
        return result1070

    def parse_cast(self) -> logic_pb2.Cast:
        span_start1073 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("cast")
        _t1920 = self.parse_term()
        term1071 = _t1920
        _t1921 = self.parse_term()
        term_31072 = _t1921
        self.consume_literal(")")
        _t1922 = logic_pb2.Cast(input=term1071, result=term_31072)
        result1074 = _t1922
        self.record_span(span_start1073, "Cast")
        return result1074

    def parse_attrs(self) -> Sequence[logic_pb2.Attribute]:
        self.consume_literal("(")
        self.consume_literal("attrs")
        xs1075 = []
        cond1076 = self.match_lookahead_literal("(", 0)
        while cond1076:
            _t1923 = self.parse_attribute()
            item1077 = _t1923
            xs1075.append(item1077)
            cond1076 = self.match_lookahead_literal("(", 0)
        attributes1078 = xs1075
        self.consume_literal(")")
        return attributes1078

    def parse_attribute(self) -> logic_pb2.Attribute:
        span_start1084 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("attribute")
        _t1924 = self.parse_name()
        name1079 = _t1924
        xs1080 = []
        cond1081 = ((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0))
        while cond1081:
            _t1925 = self.parse_raw_value()
            item1082 = _t1925
            xs1080.append(item1082)
            cond1081 = ((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0))
        raw_values1083 = xs1080
        self.consume_literal(")")
        _t1926 = logic_pb2.Attribute(name=name1079, args=raw_values1083)
        result1085 = _t1926
        self.record_span(span_start1084, "Attribute")
        return result1085

    def parse_algorithm(self) -> logic_pb2.Algorithm:
        span_start1092 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("algorithm")
        xs1086 = []
        cond1087 = (self.match_lookahead_literal(":", 0) or self.match_lookahead_terminal("UINT128", 0))
        while cond1087:
            _t1927 = self.parse_relation_id()
            item1088 = _t1927
            xs1086.append(item1088)
            cond1087 = (self.match_lookahead_literal(":", 0) or self.match_lookahead_terminal("UINT128", 0))
        relation_ids1089 = xs1086
        _t1928 = self.parse_script()
        script1090 = _t1928
        if self.match_lookahead_literal("(", 0):
            _t1930 = self.parse_attrs()
            _t1929 = _t1930
        else:
            _t1929 = None
        attrs1091 = _t1929
        self.consume_literal(")")
        _t1931 = logic_pb2.Algorithm(body=script1090, attrs=(attrs1091 if attrs1091 is not None else []))
        getattr(_t1931, 'global').extend(relation_ids1089)
        result1093 = _t1931
        self.record_span(span_start1092, "Algorithm")
        return result1093

    def parse_script(self) -> logic_pb2.Script:
        span_start1098 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("script")
        xs1094 = []
        cond1095 = self.match_lookahead_literal("(", 0)
        while cond1095:
            _t1932 = self.parse_construct()
            item1096 = _t1932
            xs1094.append(item1096)
            cond1095 = self.match_lookahead_literal("(", 0)
        constructs1097 = xs1094
        self.consume_literal(")")
        _t1933 = logic_pb2.Script(constructs=constructs1097)
        result1099 = _t1933
        self.record_span(span_start1098, "Script")
        return result1099

    def parse_construct(self) -> logic_pb2.Construct:
        span_start1103 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("upsert", 1):
                _t1935 = 1
            else:
                if self.match_lookahead_literal("monus", 1):
                    _t1936 = 1
                else:
                    if self.match_lookahead_literal("monoid", 1):
                        _t1937 = 1
                    else:
                        if self.match_lookahead_literal("loop", 1):
                            _t1938 = 0
                        else:
                            if self.match_lookahead_literal("break", 1):
                                _t1939 = 1
                            else:
                                if self.match_lookahead_literal("assign", 1):
                                    _t1940 = 1
                                else:
                                    _t1940 = -1
                                _t1939 = _t1940
                            _t1938 = _t1939
                        _t1937 = _t1938
                    _t1936 = _t1937
                _t1935 = _t1936
            _t1934 = _t1935
        else:
            _t1934 = -1
        prediction1100 = _t1934
        if prediction1100 == 1:
            _t1942 = self.parse_instruction()
            instruction1102 = _t1942
            _t1943 = logic_pb2.Construct(instruction=instruction1102)
            _t1941 = _t1943
        else:
            if prediction1100 == 0:
                _t1945 = self.parse_loop()
                loop1101 = _t1945
                _t1946 = logic_pb2.Construct(loop=loop1101)
                _t1944 = _t1946
            else:
                raise ParseError("Unexpected token in construct" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t1941 = _t1944
        result1104 = _t1941
        self.record_span(span_start1103, "Construct")
        return result1104

    def parse_loop(self) -> logic_pb2.Loop:
        span_start1108 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("loop")
        _t1947 = self.parse_init()
        init1105 = _t1947
        _t1948 = self.parse_script()
        script1106 = _t1948
        if self.match_lookahead_literal("(", 0):
            _t1950 = self.parse_attrs()
            _t1949 = _t1950
        else:
            _t1949 = None
        attrs1107 = _t1949
        self.consume_literal(")")
        _t1951 = logic_pb2.Loop(init=init1105, body=script1106, attrs=(attrs1107 if attrs1107 is not None else []))
        result1109 = _t1951
        self.record_span(span_start1108, "Loop")
        return result1109

    def parse_init(self) -> Sequence[logic_pb2.Instruction]:
        self.consume_literal("(")
        self.consume_literal("init")
        xs1110 = []
        cond1111 = self.match_lookahead_literal("(", 0)
        while cond1111:
            _t1952 = self.parse_instruction()
            item1112 = _t1952
            xs1110.append(item1112)
            cond1111 = self.match_lookahead_literal("(", 0)
        instructions1113 = xs1110
        self.consume_literal(")")
        return instructions1113

    def parse_instruction(self) -> logic_pb2.Instruction:
        span_start1120 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("upsert", 1):
                _t1954 = 1
            else:
                if self.match_lookahead_literal("monus", 1):
                    _t1955 = 4
                else:
                    if self.match_lookahead_literal("monoid", 1):
                        _t1956 = 3
                    else:
                        if self.match_lookahead_literal("break", 1):
                            _t1957 = 2
                        else:
                            if self.match_lookahead_literal("assign", 1):
                                _t1958 = 0
                            else:
                                _t1958 = -1
                            _t1957 = _t1958
                        _t1956 = _t1957
                    _t1955 = _t1956
                _t1954 = _t1955
            _t1953 = _t1954
        else:
            _t1953 = -1
        prediction1114 = _t1953
        if prediction1114 == 4:
            _t1960 = self.parse_monus_def()
            monus_def1119 = _t1960
            _t1961 = logic_pb2.Instruction(monus_def=monus_def1119)
            _t1959 = _t1961
        else:
            if prediction1114 == 3:
                _t1963 = self.parse_monoid_def()
                monoid_def1118 = _t1963
                _t1964 = logic_pb2.Instruction(monoid_def=monoid_def1118)
                _t1962 = _t1964
            else:
                if prediction1114 == 2:
                    _t1966 = self.parse_break()
                    break1117 = _t1966
                    _t1967 = logic_pb2.Instruction()
                    getattr(_t1967, 'break').CopyFrom(break1117)
                    _t1965 = _t1967
                else:
                    if prediction1114 == 1:
                        _t1969 = self.parse_upsert()
                        upsert1116 = _t1969
                        _t1970 = logic_pb2.Instruction(upsert=upsert1116)
                        _t1968 = _t1970
                    else:
                        if prediction1114 == 0:
                            _t1972 = self.parse_assign()
                            assign1115 = _t1972
                            _t1973 = logic_pb2.Instruction(assign=assign1115)
                            _t1971 = _t1973
                        else:
                            raise ParseError("Unexpected token in instruction" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                        _t1968 = _t1971
                    _t1965 = _t1968
                _t1962 = _t1965
            _t1959 = _t1962
        result1121 = _t1959
        self.record_span(span_start1120, "Instruction")
        return result1121

    def parse_assign(self) -> logic_pb2.Assign:
        span_start1125 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("assign")
        _t1974 = self.parse_relation_id()
        relation_id1122 = _t1974
        _t1975 = self.parse_abstraction()
        abstraction1123 = _t1975
        if self.match_lookahead_literal("(", 0):
            _t1977 = self.parse_attrs()
            _t1976 = _t1977
        else:
            _t1976 = None
        attrs1124 = _t1976
        self.consume_literal(")")
        _t1978 = logic_pb2.Assign(name=relation_id1122, body=abstraction1123, attrs=(attrs1124 if attrs1124 is not None else []))
        result1126 = _t1978
        self.record_span(span_start1125, "Assign")
        return result1126

    def parse_upsert(self) -> logic_pb2.Upsert:
        span_start1130 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("upsert")
        _t1979 = self.parse_relation_id()
        relation_id1127 = _t1979
        _t1980 = self.parse_abstraction_with_arity()
        abstraction_with_arity1128 = _t1980
        if self.match_lookahead_literal("(", 0):
            _t1982 = self.parse_attrs()
            _t1981 = _t1982
        else:
            _t1981 = None
        attrs1129 = _t1981
        self.consume_literal(")")
        _t1983 = logic_pb2.Upsert(name=relation_id1127, body=abstraction_with_arity1128[0], attrs=(attrs1129 if attrs1129 is not None else []), value_arity=abstraction_with_arity1128[1])
        result1131 = _t1983
        self.record_span(span_start1130, "Upsert")
        return result1131

    def parse_abstraction_with_arity(self) -> tuple[logic_pb2.Abstraction, int]:
        self.consume_literal("(")
        _t1984 = self.parse_bindings()
        bindings1132 = _t1984
        _t1985 = self.parse_formula()
        formula1133 = _t1985
        self.consume_literal(")")
        _t1986 = logic_pb2.Abstraction(vars=(list(bindings1132[0]) + list(bindings1132[1] if bindings1132[1] is not None else [])), value=formula1133)
        return (_t1986, len(bindings1132[1]),)

    def parse_break(self) -> logic_pb2.Break:
        span_start1137 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("break")
        _t1987 = self.parse_relation_id()
        relation_id1134 = _t1987
        _t1988 = self.parse_abstraction()
        abstraction1135 = _t1988
        if self.match_lookahead_literal("(", 0):
            _t1990 = self.parse_attrs()
            _t1989 = _t1990
        else:
            _t1989 = None
        attrs1136 = _t1989
        self.consume_literal(")")
        _t1991 = logic_pb2.Break(name=relation_id1134, body=abstraction1135, attrs=(attrs1136 if attrs1136 is not None else []))
        result1138 = _t1991
        self.record_span(span_start1137, "Break")
        return result1138

    def parse_monoid_def(self) -> logic_pb2.MonoidDef:
        span_start1143 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("monoid")
        _t1992 = self.parse_monoid()
        monoid1139 = _t1992
        _t1993 = self.parse_relation_id()
        relation_id1140 = _t1993
        _t1994 = self.parse_abstraction_with_arity()
        abstraction_with_arity1141 = _t1994
        if self.match_lookahead_literal("(", 0):
            _t1996 = self.parse_attrs()
            _t1995 = _t1996
        else:
            _t1995 = None
        attrs1142 = _t1995
        self.consume_literal(")")
        _t1997 = logic_pb2.MonoidDef(monoid=monoid1139, name=relation_id1140, body=abstraction_with_arity1141[0], attrs=(attrs1142 if attrs1142 is not None else []), value_arity=abstraction_with_arity1141[1])
        result1144 = _t1997
        self.record_span(span_start1143, "MonoidDef")
        return result1144

    def parse_monoid(self) -> logic_pb2.Monoid:
        span_start1150 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("sum", 1):
                _t1999 = 3
            else:
                if self.match_lookahead_literal("or", 1):
                    _t2000 = 0
                else:
                    if self.match_lookahead_literal("min", 1):
                        _t2001 = 1
                    else:
                        if self.match_lookahead_literal("max", 1):
                            _t2002 = 2
                        else:
                            _t2002 = -1
                        _t2001 = _t2002
                    _t2000 = _t2001
                _t1999 = _t2000
            _t1998 = _t1999
        else:
            _t1998 = -1
        prediction1145 = _t1998
        if prediction1145 == 3:
            _t2004 = self.parse_sum_monoid()
            sum_monoid1149 = _t2004
            _t2005 = logic_pb2.Monoid(sum_monoid=sum_monoid1149)
            _t2003 = _t2005
        else:
            if prediction1145 == 2:
                _t2007 = self.parse_max_monoid()
                max_monoid1148 = _t2007
                _t2008 = logic_pb2.Monoid(max_monoid=max_monoid1148)
                _t2006 = _t2008
            else:
                if prediction1145 == 1:
                    _t2010 = self.parse_min_monoid()
                    min_monoid1147 = _t2010
                    _t2011 = logic_pb2.Monoid(min_monoid=min_monoid1147)
                    _t2009 = _t2011
                else:
                    if prediction1145 == 0:
                        _t2013 = self.parse_or_monoid()
                        or_monoid1146 = _t2013
                        _t2014 = logic_pb2.Monoid(or_monoid=or_monoid1146)
                        _t2012 = _t2014
                    else:
                        raise ParseError("Unexpected token in monoid" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                    _t2009 = _t2012
                _t2006 = _t2009
            _t2003 = _t2006
        result1151 = _t2003
        self.record_span(span_start1150, "Monoid")
        return result1151

    def parse_or_monoid(self) -> logic_pb2.OrMonoid:
        span_start1152 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("or")
        self.consume_literal(")")
        _t2015 = logic_pb2.OrMonoid()
        result1153 = _t2015
        self.record_span(span_start1152, "OrMonoid")
        return result1153

    def parse_min_monoid(self) -> logic_pb2.MinMonoid:
        span_start1155 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("min")
        _t2016 = self.parse_type()
        type1154 = _t2016
        self.consume_literal(")")
        _t2017 = logic_pb2.MinMonoid(type=type1154)
        result1156 = _t2017
        self.record_span(span_start1155, "MinMonoid")
        return result1156

    def parse_max_monoid(self) -> logic_pb2.MaxMonoid:
        span_start1158 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("max")
        _t2018 = self.parse_type()
        type1157 = _t2018
        self.consume_literal(")")
        _t2019 = logic_pb2.MaxMonoid(type=type1157)
        result1159 = _t2019
        self.record_span(span_start1158, "MaxMonoid")
        return result1159

    def parse_sum_monoid(self) -> logic_pb2.SumMonoid:
        span_start1161 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("sum")
        _t2020 = self.parse_type()
        type1160 = _t2020
        self.consume_literal(")")
        _t2021 = logic_pb2.SumMonoid(type=type1160)
        result1162 = _t2021
        self.record_span(span_start1161, "SumMonoid")
        return result1162

    def parse_monus_def(self) -> logic_pb2.MonusDef:
        span_start1167 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("monus")
        _t2022 = self.parse_monoid()
        monoid1163 = _t2022
        _t2023 = self.parse_relation_id()
        relation_id1164 = _t2023
        _t2024 = self.parse_abstraction_with_arity()
        abstraction_with_arity1165 = _t2024
        if self.match_lookahead_literal("(", 0):
            _t2026 = self.parse_attrs()
            _t2025 = _t2026
        else:
            _t2025 = None
        attrs1166 = _t2025
        self.consume_literal(")")
        _t2027 = logic_pb2.MonusDef(monoid=monoid1163, name=relation_id1164, body=abstraction_with_arity1165[0], attrs=(attrs1166 if attrs1166 is not None else []), value_arity=abstraction_with_arity1165[1])
        result1168 = _t2027
        self.record_span(span_start1167, "MonusDef")
        return result1168

    def parse_constraint(self) -> logic_pb2.Constraint:
        span_start1173 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("functional_dependency")
        _t2028 = self.parse_relation_id()
        relation_id1169 = _t2028
        _t2029 = self.parse_abstraction()
        abstraction1170 = _t2029
        _t2030 = self.parse_functional_dependency_keys()
        functional_dependency_keys1171 = _t2030
        _t2031 = self.parse_functional_dependency_values()
        functional_dependency_values1172 = _t2031
        self.consume_literal(")")
        _t2032 = logic_pb2.FunctionalDependency(guard=abstraction1170, keys=functional_dependency_keys1171, values=functional_dependency_values1172)
        _t2033 = logic_pb2.Constraint(name=relation_id1169, functional_dependency=_t2032)
        result1174 = _t2033
        self.record_span(span_start1173, "Constraint")
        return result1174

    def parse_functional_dependency_keys(self) -> Sequence[logic_pb2.Var]:
        self.consume_literal("(")
        self.consume_literal("keys")
        xs1175 = []
        cond1176 = self.match_lookahead_terminal("SYMBOL", 0)
        while cond1176:
            _t2034 = self.parse_var()
            item1177 = _t2034
            xs1175.append(item1177)
            cond1176 = self.match_lookahead_terminal("SYMBOL", 0)
        vars1178 = xs1175
        self.consume_literal(")")
        return vars1178

    def parse_functional_dependency_values(self) -> Sequence[logic_pb2.Var]:
        self.consume_literal("(")
        self.consume_literal("values")
        xs1179 = []
        cond1180 = self.match_lookahead_terminal("SYMBOL", 0)
        while cond1180:
            _t2035 = self.parse_var()
            item1181 = _t2035
            xs1179.append(item1181)
            cond1180 = self.match_lookahead_terminal("SYMBOL", 0)
        vars1182 = xs1179
        self.consume_literal(")")
        return vars1182

    def parse_data(self) -> logic_pb2.Data:
        span_start1188 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("iceberg_data", 1):
                _t2037 = 3
            else:
                if self.match_lookahead_literal("edb", 1):
                    _t2038 = 0
                else:
                    if self.match_lookahead_literal("csv_data", 1):
                        _t2039 = 2
                    else:
                        if self.match_lookahead_literal("betree_relation", 1):
                            _t2040 = 1
                        else:
                            _t2040 = -1
                        _t2039 = _t2040
                    _t2038 = _t2039
                _t2037 = _t2038
            _t2036 = _t2037
        else:
            _t2036 = -1
        prediction1183 = _t2036
        if prediction1183 == 3:
            _t2042 = self.parse_iceberg_data()
            iceberg_data1187 = _t2042
            _t2043 = logic_pb2.Data(iceberg_data=iceberg_data1187)
            _t2041 = _t2043
        else:
            if prediction1183 == 2:
                _t2045 = self.parse_csv_data()
                csv_data1186 = _t2045
                _t2046 = logic_pb2.Data(csv_data=csv_data1186)
                _t2044 = _t2046
            else:
                if prediction1183 == 1:
                    _t2048 = self.parse_betree_relation()
                    betree_relation1185 = _t2048
                    _t2049 = logic_pb2.Data(betree_relation=betree_relation1185)
                    _t2047 = _t2049
                else:
                    if prediction1183 == 0:
                        _t2051 = self.parse_edb()
                        edb1184 = _t2051
                        _t2052 = logic_pb2.Data(edb=edb1184)
                        _t2050 = _t2052
                    else:
                        raise ParseError("Unexpected token in data" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                    _t2047 = _t2050
                _t2044 = _t2047
            _t2041 = _t2044
        result1189 = _t2041
        self.record_span(span_start1188, "Data")
        return result1189

    def parse_edb(self) -> logic_pb2.EDB:
        span_start1193 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("edb")
        _t2053 = self.parse_relation_id()
        relation_id1190 = _t2053
        _t2054 = self.parse_edb_path()
        edb_path1191 = _t2054
        _t2055 = self.parse_edb_types()
        edb_types1192 = _t2055
        self.consume_literal(")")
        _t2056 = logic_pb2.EDB(target_id=relation_id1190, path=edb_path1191, types=edb_types1192)
        result1194 = _t2056
        self.record_span(span_start1193, "EDB")
        return result1194

    def parse_edb_path(self) -> Sequence[str]:
        self.consume_literal("[")
        xs1195 = []
        cond1196 = self.match_lookahead_terminal("STRING", 0)
        while cond1196:
            item1197 = self.consume_terminal("STRING")
            xs1195.append(item1197)
            cond1196 = self.match_lookahead_terminal("STRING", 0)
        strings1198 = xs1195
        self.consume_literal("]")
        return strings1198

    def parse_edb_types(self) -> Sequence[logic_pb2.Type]:
        self.consume_literal("[")
        xs1199 = []
        cond1200 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        while cond1200:
            _t2057 = self.parse_type()
            item1201 = _t2057
            xs1199.append(item1201)
            cond1200 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        types1202 = xs1199
        self.consume_literal("]")
        return types1202

    def parse_betree_relation(self) -> logic_pb2.BeTreeRelation:
        span_start1205 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("betree_relation")
        _t2058 = self.parse_relation_id()
        relation_id1203 = _t2058
        _t2059 = self.parse_betree_info()
        betree_info1204 = _t2059
        self.consume_literal(")")
        _t2060 = logic_pb2.BeTreeRelation(name=relation_id1203, relation_info=betree_info1204)
        result1206 = _t2060
        self.record_span(span_start1205, "BeTreeRelation")
        return result1206

    def parse_betree_info(self) -> logic_pb2.BeTreeInfo:
        span_start1210 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("betree_info")
        _t2061 = self.parse_betree_info_key_types()
        betree_info_key_types1207 = _t2061
        _t2062 = self.parse_betree_info_value_types()
        betree_info_value_types1208 = _t2062
        _t2063 = self.parse_config_dict()
        config_dict1209 = _t2063
        self.consume_literal(")")
        _t2064 = self.construct_betree_info(betree_info_key_types1207, betree_info_value_types1208, config_dict1209)
        result1211 = _t2064
        self.record_span(span_start1210, "BeTreeInfo")
        return result1211

    def parse_betree_info_key_types(self) -> Sequence[logic_pb2.Type]:
        self.consume_literal("(")
        self.consume_literal("key_types")
        xs1212 = []
        cond1213 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        while cond1213:
            _t2065 = self.parse_type()
            item1214 = _t2065
            xs1212.append(item1214)
            cond1213 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        types1215 = xs1212
        self.consume_literal(")")
        return types1215

    def parse_betree_info_value_types(self) -> Sequence[logic_pb2.Type]:
        self.consume_literal("(")
        self.consume_literal("value_types")
        xs1216 = []
        cond1217 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        while cond1217:
            _t2066 = self.parse_type()
            item1218 = _t2066
            xs1216.append(item1218)
            cond1217 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        types1219 = xs1216
        self.consume_literal(")")
        return types1219

    def parse_csv_data(self) -> logic_pb2.CSVData:
        span_start1225 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("csv_data")
        _t2067 = self.parse_csvlocator()
        csvlocator1220 = _t2067
        _t2068 = self.parse_csv_config()
        csv_config1221 = _t2068
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("columns", 1)):
            _t2070 = self.parse_gnf_columns()
            _t2069 = _t2070
        else:
            _t2069 = None
        gnf_columns1222 = _t2069
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("relations", 1)):
            _t2072 = self.parse_target_relations()
            _t2071 = _t2072
        else:
            _t2071 = None
        target_relations1223 = _t2071
        _t2073 = self.parse_csv_asof()
        csv_asof1224 = _t2073
        self.consume_literal(")")
        _t2074 = self.construct_csv_data(csvlocator1220, csv_config1221, gnf_columns1222, target_relations1223, csv_asof1224)
        result1226 = _t2074
        self.record_span(span_start1225, "CSVData")
        return result1226

    def parse_csvlocator(self) -> logic_pb2.CSVLocator:
        span_start1230 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("csv_locator")
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("paths", 1)):
            _t2076 = self.parse_csv_locator_paths()
            _t2075 = _t2076
        else:
            _t2075 = None
        csv_locator_paths1227 = _t2075
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("inline_data", 1)):
            _t2078 = self.parse_csv_locator_inline_data()
            _t2077 = _t2078
        else:
            _t2077 = None
        csv_locator_inline_data1228 = _t2077
        if self.match_lookahead_literal("(", 0):
            _t2080 = self.parse_csv_locator_skip_missing_files()
            _t2079 = _t2080
        else:
            _t2079 = None
        csv_locator_skip_missing_files1229 = _t2079
        self.consume_literal(")")
        _t2081 = logic_pb2.CSVLocator(paths=(csv_locator_paths1227 if csv_locator_paths1227 is not None else []), inline_data=(csv_locator_inline_data1228 if csv_locator_inline_data1228 is not None else "").encode(), skip_missing_files=(csv_locator_skip_missing_files1229 if csv_locator_skip_missing_files1229 is not None else False))
        result1231 = _t2081
        self.record_span(span_start1230, "CSVLocator")
        return result1231

    def parse_csv_locator_paths(self) -> Sequence[str]:
        self.consume_literal("(")
        self.consume_literal("paths")
        xs1232 = []
        cond1233 = self.match_lookahead_terminal("STRING", 0)
        while cond1233:
            item1234 = self.consume_terminal("STRING")
            xs1232.append(item1234)
            cond1233 = self.match_lookahead_terminal("STRING", 0)
        strings1235 = xs1232
        self.consume_literal(")")
        return strings1235

    def parse_csv_locator_inline_data(self) -> str:
        self.consume_literal("(")
        self.consume_literal("inline_data")
        formatted_string1236 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return formatted_string1236

    def parse_csv_locator_skip_missing_files(self) -> bool:
        self.consume_literal("(")
        self.consume_literal("skip_missing_files")
        _t2082 = self.parse_boolean_value()
        boolean_value1237 = _t2082
        self.consume_literal(")")
        return boolean_value1237

    def parse_csv_config(self) -> logic_pb2.CSVConfig:
        span_start1240 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("csv_config")
        _t2083 = self.parse_config_dict()
        config_dict1238 = _t2083
        if self.match_lookahead_literal("(", 0):
            _t2085 = self.parse__storage_integration()
            _t2084 = _t2085
        else:
            _t2084 = None
        _storage_integration1239 = _t2084
        self.consume_literal(")")
        _t2086 = self.construct_csv_config(config_dict1238, _storage_integration1239)
        result1241 = _t2086
        self.record_span(span_start1240, "CSVConfig")
        return result1241

    def parse__storage_integration(self) -> Sequence[tuple[str, logic_pb2.Value]]:
        self.consume_literal("(")
        self.consume_literal("storage_integration")
        _t2087 = self.parse_config_dict()
        config_dict1242 = _t2087
        self.consume_literal(")")
        return config_dict1242

    def parse_gnf_columns(self) -> Sequence[logic_pb2.GNFColumn]:
        self.consume_literal("(")
        self.consume_literal("columns")
        xs1243 = []
        cond1244 = self.match_lookahead_literal("(", 0)
        while cond1244:
            _t2088 = self.parse_gnf_column()
            item1245 = _t2088
            xs1243.append(item1245)
            cond1244 = self.match_lookahead_literal("(", 0)
        gnf_columns1246 = xs1243
        self.consume_literal(")")
        return gnf_columns1246

    def parse_gnf_column(self) -> logic_pb2.GNFColumn:
        span_start1253 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("column")
        _t2089 = self.parse_gnf_column_path()
        gnf_column_path1247 = _t2089
        if (self.match_lookahead_literal(":", 0) or self.match_lookahead_terminal("UINT128", 0)):
            _t2091 = self.parse_relation_id()
            _t2090 = _t2091
        else:
            _t2090 = None
        relation_id1248 = _t2090
        self.consume_literal("[")
        xs1249 = []
        cond1250 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        while cond1250:
            _t2092 = self.parse_type()
            item1251 = _t2092
            xs1249.append(item1251)
            cond1250 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        types1252 = xs1249
        self.consume_literal("]")
        self.consume_literal(")")
        _t2093 = logic_pb2.GNFColumn(column_path=gnf_column_path1247, target_id=relation_id1248, types=types1252)
        result1254 = _t2093
        self.record_span(span_start1253, "GNFColumn")
        return result1254

    def parse_gnf_column_path(self) -> Sequence[str]:
        if self.match_lookahead_literal("[", 0):
            _t2094 = 1
        else:
            if self.match_lookahead_terminal("STRING", 0):
                _t2095 = 0
            else:
                _t2095 = -1
            _t2094 = _t2095
        prediction1255 = _t2094
        if prediction1255 == 1:
            self.consume_literal("[")
            xs1257 = []
            cond1258 = self.match_lookahead_terminal("STRING", 0)
            while cond1258:
                item1259 = self.consume_terminal("STRING")
                xs1257.append(item1259)
                cond1258 = self.match_lookahead_terminal("STRING", 0)
            strings1260 = xs1257
            self.consume_literal("]")
            _t2096 = strings1260
        else:
            if prediction1255 == 0:
                string1256 = self.consume_terminal("STRING")
                _t2097 = [string1256]
            else:
                raise ParseError("Unexpected token in gnf_column_path" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2096 = _t2097
        return _t2096

    def parse_target_relations(self) -> logic_pb2.TargetRelations:
        span_start1264 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("relations")
        _t2098 = self.parse_relation_keys()
        relation_keys1261 = _t2098
        _t2099 = self.parse_relation_body()
        relation_body1262 = _t2099
        if self.match_lookahead_literal("(", 0):
            _t2101 = self.parse_load_errors()
            _t2100 = _t2101
        else:
            _t2100 = None
        load_errors1263 = _t2100
        self.consume_literal(")")
        _t2102 = self.construct_relations(relation_keys1261, relation_body1262, load_errors1263)
        result1265 = _t2102
        self.record_span(span_start1264, "TargetRelations")
        return result1265

    def parse_relation_keys(self) -> tuple[Sequence[logic_pb2.NamedColumn], bool]:
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("keys", 1):
                if self.match_lookahead_literal("synthetic", 2):
                    _t2105 = 1
                else:
                    if self.match_lookahead_literal(")", 2):
                        _t2106 = 0
                    else:
                        if self.match_lookahead_literal("(", 2):
                            _t2107 = 0
                        else:
                            _t2107 = -1
                        _t2106 = _t2107
                    _t2105 = _t2106
                _t2104 = _t2105
            else:
                _t2104 = -1
            _t2103 = _t2104
        else:
            _t2103 = -1
        prediction1266 = _t2103
        if prediction1266 == 1:
            self.consume_literal("(")
            self.consume_literal("keys")
            self.consume_literal("synthetic")
            self.consume_literal(")")
            _t2108 = ([], True,)
        else:
            if prediction1266 == 0:
                self.consume_literal("(")
                self.consume_literal("keys")
                xs1267 = []
                cond1268 = self.match_lookahead_literal("(", 0)
                while cond1268:
                    _t2110 = self.parse_named_column()
                    item1269 = _t2110
                    xs1267.append(item1269)
                    cond1268 = self.match_lookahead_literal("(", 0)
                named_columns1270 = xs1267
                self.consume_literal(")")
                _t2109 = (named_columns1270, False,)
            else:
                raise ParseError("Unexpected token in relation_keys" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2108 = _t2109
        return _t2108

    def parse_named_column(self) -> logic_pb2.NamedColumn:
        span_start1273 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("column")
        string1271 = self.consume_terminal("STRING")
        _t2111 = self.parse_type()
        type1272 = _t2111
        self.consume_literal(")")
        _t2112 = logic_pb2.NamedColumn(name=string1271, type=type1272)
        result1274 = _t2112
        self.record_span(span_start1273, "NamedColumn")
        return result1274

    def parse_relation_body(self) -> logic_pb2.TargetRelations:
        span_start1279 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("relation", 1):
                _t2114 = 0
            else:
                if self.match_lookahead_literal("inserts", 1):
                    _t2115 = 1
                else:
                    _t2115 = 0
                _t2114 = _t2115
            _t2113 = _t2114
        else:
            _t2113 = 0
        prediction1275 = _t2113
        if prediction1275 == 1:
            _t2117 = self.parse_cdc_inserts()
            cdc_inserts1277 = _t2117
            _t2118 = self.parse_cdc_deletes()
            cdc_deletes1278 = _t2118
            _t2119 = self.construct_cdc_relations(cdc_inserts1277, cdc_deletes1278)
            _t2116 = _t2119
        else:
            if prediction1275 == 0:
                _t2121 = self.parse_non_cdc_relations()
                non_cdc_relations1276 = _t2121
                _t2122 = self.construct_non_cdc_relations(non_cdc_relations1276)
                _t2120 = _t2122
            else:
                raise ParseError("Unexpected token in relation_body" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2116 = _t2120
        result1280 = _t2116
        self.record_span(span_start1279, "TargetRelations")
        return result1280

    def parse_non_cdc_relations(self) -> Sequence[logic_pb2.TargetRelation]:
        xs1281 = []
        cond1282 = (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("relation", 1))
        while cond1282:
            _t2123 = self.parse_target_relation()
            item1283 = _t2123
            xs1281.append(item1283)
            cond1282 = (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("relation", 1))
        return xs1281

    def parse_target_relation(self) -> logic_pb2.TargetRelation:
        span_start1289 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("relation")
        _t2124 = self.parse_relation_id()
        relation_id1284 = _t2124
        xs1285 = []
        cond1286 = self.match_lookahead_literal("(", 0)
        while cond1286:
            _t2125 = self.parse_named_column()
            item1287 = _t2125
            xs1285.append(item1287)
            cond1286 = self.match_lookahead_literal("(", 0)
        named_columns1288 = xs1285
        self.consume_literal(")")
        _t2126 = logic_pb2.TargetRelation(target_id=relation_id1284, values=named_columns1288)
        result1290 = _t2126
        self.record_span(span_start1289, "TargetRelation")
        return result1290

    def parse_cdc_inserts(self) -> Sequence[logic_pb2.TargetRelation]:
        self.consume_literal("(")
        self.consume_literal("inserts")
        xs1291 = []
        cond1292 = self.match_lookahead_literal("(", 0)
        while cond1292:
            _t2127 = self.parse_target_relation()
            item1293 = _t2127
            xs1291.append(item1293)
            cond1292 = self.match_lookahead_literal("(", 0)
        target_relations1294 = xs1291
        self.consume_literal(")")
        return target_relations1294

    def parse_cdc_deletes(self) -> Sequence[logic_pb2.TargetRelation]:
        self.consume_literal("(")
        self.consume_literal("deletes")
        xs1295 = []
        cond1296 = self.match_lookahead_literal("(", 0)
        while cond1296:
            _t2128 = self.parse_target_relation()
            item1297 = _t2128
            xs1295.append(item1297)
            cond1296 = self.match_lookahead_literal("(", 0)
        target_relations1298 = xs1295
        self.consume_literal(")")
        return target_relations1298

    def parse_load_errors(self) -> logic_pb2.RelationId:
        span_start1300 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("load_errors")
        _t2129 = self.parse_relation_id()
        relation_id1299 = _t2129
        self.consume_literal(")")
        result1301 = relation_id1299
        self.record_span(span_start1300, "RelationId")
        return result1301

    def parse_csv_asof(self) -> str:
        self.consume_literal("(")
        self.consume_literal("asof")
        string1302 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1302

    def parse_iceberg_data(self) -> logic_pb2.IcebergData:
        span_start1310 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("iceberg_data")
        _t2130 = self.parse_iceberg_locator()
        iceberg_locator1303 = _t2130
        _t2131 = self.parse_iceberg_catalog_config()
        iceberg_catalog_config1304 = _t2131
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("columns", 1)):
            _t2133 = self.parse_gnf_columns()
            _t2132 = _t2133
        else:
            _t2132 = None
        gnf_columns1305 = _t2132
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("relations", 1)):
            _t2135 = self.parse_target_relations()
            _t2134 = _t2135
        else:
            _t2134 = None
        target_relations1306 = _t2134
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("from_snapshot", 1)):
            _t2137 = self.parse_iceberg_from_snapshot()
            _t2136 = _t2137
        else:
            _t2136 = None
        iceberg_from_snapshot1307 = _t2136
        if self.match_lookahead_literal("(", 0):
            _t2139 = self.parse_iceberg_to_snapshot()
            _t2138 = _t2139
        else:
            _t2138 = None
        iceberg_to_snapshot1308 = _t2138
        _t2140 = self.parse_boolean_value()
        boolean_value1309 = _t2140
        self.consume_literal(")")
        _t2141 = self.construct_iceberg_data(iceberg_locator1303, iceberg_catalog_config1304, gnf_columns1305, target_relations1306, iceberg_from_snapshot1307, iceberg_to_snapshot1308, boolean_value1309)
        result1311 = _t2141
        self.record_span(span_start1310, "IcebergData")
        return result1311

    def parse_iceberg_locator(self) -> logic_pb2.IcebergLocator:
        span_start1315 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("iceberg_locator")
        _t2142 = self.parse_iceberg_locator_table_name()
        iceberg_locator_table_name1312 = _t2142
        _t2143 = self.parse_iceberg_locator_namespace()
        iceberg_locator_namespace1313 = _t2143
        _t2144 = self.parse_iceberg_locator_warehouse()
        iceberg_locator_warehouse1314 = _t2144
        self.consume_literal(")")
        _t2145 = logic_pb2.IcebergLocator(table_name=iceberg_locator_table_name1312, namespace=iceberg_locator_namespace1313, warehouse=iceberg_locator_warehouse1314)
        result1316 = _t2145
        self.record_span(span_start1315, "IcebergLocator")
        return result1316

    def parse_iceberg_locator_table_name(self) -> str:
        self.consume_literal("(")
        self.consume_literal("table_name")
        string1317 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1317

    def parse_iceberg_locator_namespace(self) -> Sequence[str]:
        self.consume_literal("(")
        self.consume_literal("namespace")
        xs1318 = []
        cond1319 = self.match_lookahead_terminal("STRING", 0)
        while cond1319:
            item1320 = self.consume_terminal("STRING")
            xs1318.append(item1320)
            cond1319 = self.match_lookahead_terminal("STRING", 0)
        strings1321 = xs1318
        self.consume_literal(")")
        return strings1321

    def parse_iceberg_locator_warehouse(self) -> str:
        self.consume_literal("(")
        self.consume_literal("warehouse")
        string1322 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1322

    def parse_iceberg_catalog_config(self) -> logic_pb2.IcebergCatalogConfig:
        span_start1327 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("iceberg_catalog_config")
        _t2146 = self.parse_iceberg_catalog_uri()
        iceberg_catalog_uri1323 = _t2146
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("scope", 1)):
            _t2148 = self.parse_iceberg_catalog_config_scope()
            _t2147 = _t2148
        else:
            _t2147 = None
        iceberg_catalog_config_scope1324 = _t2147
        _t2149 = self.parse_iceberg_properties()
        iceberg_properties1325 = _t2149
        _t2150 = self.parse_iceberg_auth_properties()
        iceberg_auth_properties1326 = _t2150
        self.consume_literal(")")
        _t2151 = self.construct_iceberg_catalog_config(iceberg_catalog_uri1323, iceberg_catalog_config_scope1324, iceberg_properties1325, iceberg_auth_properties1326)
        result1328 = _t2151
        self.record_span(span_start1327, "IcebergCatalogConfig")
        return result1328

    def parse_iceberg_catalog_uri(self) -> str:
        self.consume_literal("(")
        self.consume_literal("catalog_uri")
        string1329 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1329

    def parse_iceberg_catalog_config_scope(self) -> str:
        self.consume_literal("(")
        self.consume_literal("scope")
        string1330 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1330

    def parse_iceberg_properties(self) -> Sequence[tuple[str, str]]:
        self.consume_literal("(")
        self.consume_literal("properties")
        xs1331 = []
        cond1332 = self.match_lookahead_literal("(", 0)
        while cond1332:
            _t2152 = self.parse_iceberg_property_entry()
            item1333 = _t2152
            xs1331.append(item1333)
            cond1332 = self.match_lookahead_literal("(", 0)
        iceberg_property_entrys1334 = xs1331
        self.consume_literal(")")
        return iceberg_property_entrys1334

    def parse_iceberg_property_entry(self) -> tuple[str, str]:
        self.consume_literal("(")
        self.consume_literal("prop")
        string1335 = self.consume_terminal("STRING")
        string_31336 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return (string1335, string_31336,)

    def parse_iceberg_auth_properties(self) -> Sequence[tuple[str, str]]:
        self.consume_literal("(")
        self.consume_literal("auth_properties")
        xs1337 = []
        cond1338 = self.match_lookahead_literal("(", 0)
        while cond1338:
            _t2153 = self.parse_iceberg_masked_property_entry()
            item1339 = _t2153
            xs1337.append(item1339)
            cond1338 = self.match_lookahead_literal("(", 0)
        iceberg_masked_property_entrys1340 = xs1337
        self.consume_literal(")")
        return iceberg_masked_property_entrys1340

    def parse_iceberg_masked_property_entry(self) -> tuple[str, str]:
        self.consume_literal("(")
        self.consume_literal("prop")
        string1341 = self.consume_terminal("STRING")
        string_31342 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return (string1341, string_31342,)

    def parse_iceberg_from_snapshot(self) -> str:
        self.consume_literal("(")
        self.consume_literal("from_snapshot")
        string1343 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1343

    def parse_iceberg_to_snapshot(self) -> str:
        self.consume_literal("(")
        self.consume_literal("to_snapshot")
        string1344 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1344

    def parse_undefine(self) -> transactions_pb2.Undefine:
        span_start1346 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("undefine")
        _t2154 = self.parse_fragment_id()
        fragment_id1345 = _t2154
        self.consume_literal(")")
        _t2155 = transactions_pb2.Undefine(fragment_id=fragment_id1345)
        result1347 = _t2155
        self.record_span(span_start1346, "Undefine")
        return result1347

    def parse_context(self) -> transactions_pb2.Context:
        span_start1352 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("context")
        xs1348 = []
        cond1349 = (self.match_lookahead_literal(":", 0) or self.match_lookahead_terminal("UINT128", 0))
        while cond1349:
            _t2156 = self.parse_relation_id()
            item1350 = _t2156
            xs1348.append(item1350)
            cond1349 = (self.match_lookahead_literal(":", 0) or self.match_lookahead_terminal("UINT128", 0))
        relation_ids1351 = xs1348
        self.consume_literal(")")
        _t2157 = transactions_pb2.Context(relations=relation_ids1351)
        result1353 = _t2157
        self.record_span(span_start1352, "Context")
        return result1353

    def parse_snapshot(self) -> transactions_pb2.Snapshot:
        span_start1359 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("snapshot")
        _t2158 = self.parse_edb_path()
        edb_path1354 = _t2158
        xs1355 = []
        cond1356 = self.match_lookahead_literal("[", 0)
        while cond1356:
            _t2159 = self.parse_snapshot_mapping()
            item1357 = _t2159
            xs1355.append(item1357)
            cond1356 = self.match_lookahead_literal("[", 0)
        snapshot_mappings1358 = xs1355
        self.consume_literal(")")
        _t2160 = transactions_pb2.Snapshot(prefix=edb_path1354, mappings=snapshot_mappings1358)
        result1360 = _t2160
        self.record_span(span_start1359, "Snapshot")
        return result1360

    def parse_snapshot_mapping(self) -> transactions_pb2.SnapshotMapping:
        span_start1363 = self.span_start()
        _t2161 = self.parse_edb_path()
        edb_path1361 = _t2161
        _t2162 = self.parse_relation_id()
        relation_id1362 = _t2162
        _t2163 = transactions_pb2.SnapshotMapping(destination_path=edb_path1361, source_relation=relation_id1362)
        result1364 = _t2163
        self.record_span(span_start1363, "SnapshotMapping")
        return result1364

    def parse_epoch_reads(self) -> Sequence[transactions_pb2.Read]:
        self.consume_literal("(")
        self.consume_literal("reads")
        xs1365 = []
        cond1366 = self.match_lookahead_literal("(", 0)
        while cond1366:
            _t2164 = self.parse_read()
            item1367 = _t2164
            xs1365.append(item1367)
            cond1366 = self.match_lookahead_literal("(", 0)
        reads1368 = xs1365
        self.consume_literal(")")
        return reads1368

    def parse_read(self) -> transactions_pb2.Read:
        span_start1375 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("what_if", 1):
                _t2166 = 2
            else:
                if self.match_lookahead_literal("output", 1):
                    _t2167 = 1
                else:
                    if self.match_lookahead_literal("export_iceberg", 1):
                        _t2168 = 4
                    else:
                        if self.match_lookahead_literal("export", 1):
                            _t2169 = 4
                        else:
                            if self.match_lookahead_literal("demand", 1):
                                _t2170 = 0
                            else:
                                if self.match_lookahead_literal("abort", 1):
                                    _t2171 = 3
                                else:
                                    _t2171 = -1
                                _t2170 = _t2171
                            _t2169 = _t2170
                        _t2168 = _t2169
                    _t2167 = _t2168
                _t2166 = _t2167
            _t2165 = _t2166
        else:
            _t2165 = -1
        prediction1369 = _t2165
        if prediction1369 == 4:
            _t2173 = self.parse_export()
            export1374 = _t2173
            _t2174 = transactions_pb2.Read(export=export1374)
            _t2172 = _t2174
        else:
            if prediction1369 == 3:
                _t2176 = self.parse_abort()
                abort1373 = _t2176
                _t2177 = transactions_pb2.Read(abort=abort1373)
                _t2175 = _t2177
            else:
                if prediction1369 == 2:
                    _t2179 = self.parse_what_if()
                    what_if1372 = _t2179
                    _t2180 = transactions_pb2.Read(what_if=what_if1372)
                    _t2178 = _t2180
                else:
                    if prediction1369 == 1:
                        _t2182 = self.parse_output()
                        output1371 = _t2182
                        _t2183 = transactions_pb2.Read(output=output1371)
                        _t2181 = _t2183
                    else:
                        if prediction1369 == 0:
                            _t2185 = self.parse_demand()
                            demand1370 = _t2185
                            _t2186 = transactions_pb2.Read(demand=demand1370)
                            _t2184 = _t2186
                        else:
                            raise ParseError("Unexpected token in read" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                        _t2181 = _t2184
                    _t2178 = _t2181
                _t2175 = _t2178
            _t2172 = _t2175
        result1376 = _t2172
        self.record_span(span_start1375, "Read")
        return result1376

    def parse_demand(self) -> transactions_pb2.Demand:
        span_start1378 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("demand")
        _t2187 = self.parse_relation_id()
        relation_id1377 = _t2187
        self.consume_literal(")")
        _t2188 = transactions_pb2.Demand(relation_id=relation_id1377)
        result1379 = _t2188
        self.record_span(span_start1378, "Demand")
        return result1379

    def parse_output(self) -> transactions_pb2.Output:
        span_start1382 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("output")
        _t2189 = self.parse_name()
        name1380 = _t2189
        _t2190 = self.parse_relation_id()
        relation_id1381 = _t2190
        self.consume_literal(")")
        _t2191 = transactions_pb2.Output(name=name1380, relation_id=relation_id1381)
        result1383 = _t2191
        self.record_span(span_start1382, "Output")
        return result1383

    def parse_what_if(self) -> transactions_pb2.WhatIf:
        span_start1386 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("what_if")
        _t2192 = self.parse_name()
        name1384 = _t2192
        _t2193 = self.parse_epoch()
        epoch1385 = _t2193
        self.consume_literal(")")
        _t2194 = transactions_pb2.WhatIf(branch=name1384, epoch=epoch1385)
        result1387 = _t2194
        self.record_span(span_start1386, "WhatIf")
        return result1387

    def parse_abort(self) -> transactions_pb2.Abort:
        span_start1390 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("abort")
        if (self.match_lookahead_literal(":", 0) and self.match_lookahead_terminal("SYMBOL", 1)):
            _t2196 = self.parse_name()
            _t2195 = _t2196
        else:
            _t2195 = None
        name1388 = _t2195
        _t2197 = self.parse_relation_id()
        relation_id1389 = _t2197
        self.consume_literal(")")
        _t2198 = transactions_pb2.Abort(name=(name1388 if name1388 is not None else "abort"), relation_id=relation_id1389)
        result1391 = _t2198
        self.record_span(span_start1390, "Abort")
        return result1391

    def parse_export(self) -> transactions_pb2.Export:
        span_start1395 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("export_iceberg", 1):
                _t2200 = 1
            else:
                if self.match_lookahead_literal("export", 1):
                    _t2201 = 0
                else:
                    _t2201 = -1
                _t2200 = _t2201
            _t2199 = _t2200
        else:
            _t2199 = -1
        prediction1392 = _t2199
        if prediction1392 == 1:
            self.consume_literal("(")
            self.consume_literal("export_iceberg")
            _t2203 = self.parse_export_iceberg_config()
            export_iceberg_config1394 = _t2203
            self.consume_literal(")")
            _t2204 = transactions_pb2.Export(iceberg_config=export_iceberg_config1394)
            _t2202 = _t2204
        else:
            if prediction1392 == 0:
                self.consume_literal("(")
                self.consume_literal("export")
                _t2206 = self.parse_export_csv_config()
                export_csv_config1393 = _t2206
                self.consume_literal(")")
                _t2207 = transactions_pb2.Export(csv_config=export_csv_config1393)
                _t2205 = _t2207
            else:
                raise ParseError("Unexpected token in export" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2202 = _t2205
        result1396 = _t2202
        self.record_span(span_start1395, "Export")
        return result1396

    def parse_export_csv_config(self) -> transactions_pb2.ExportCSVConfig:
        span_start1405 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("export_csv_config_v2", 1):
                _t2209 = 0
            else:
                if self.match_lookahead_literal("export_csv_config", 1):
                    _t2210 = 1
                else:
                    _t2210 = -1
                _t2209 = _t2210
            _t2208 = _t2209
        else:
            _t2208 = -1
        prediction1397 = _t2208
        if prediction1397 == 1:
            self.consume_literal("(")
            self.consume_literal("export_csv_config")
            _t2212 = self.parse_export_csv_path()
            export_csv_path1402 = _t2212
            _t2213 = self.parse_export_csv_columns_list()
            export_csv_columns_list1403 = _t2213
            _t2214 = self.parse_config_dict()
            config_dict1404 = _t2214
            self.consume_literal(")")
            _t2215 = self.construct_export_csv_config(export_csv_path1402, export_csv_columns_list1403, config_dict1404)
            _t2211 = _t2215
        else:
            if prediction1397 == 0:
                self.consume_literal("(")
                self.consume_literal("export_csv_config_v2")
                _t2217 = self.parse_export_csv_output_location()
                export_csv_output_location1398 = _t2217
                if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("exact_path", 1)):
                    _t2219 = self.parse_export_csv_exact_path()
                    _t2218 = _t2219
                else:
                    _t2218 = None
                export_csv_exact_path1399 = _t2218
                _t2220 = self.parse_export_csv_source()
                export_csv_source1400 = _t2220
                _t2221 = self.parse_csv_config()
                csv_config1401 = _t2221
                self.consume_literal(")")
                _t2222 = self.construct_export_csv_config_with_location(export_csv_output_location1398, (export_csv_exact_path1399 if export_csv_exact_path1399 is not None else False), export_csv_source1400, csv_config1401)
                _t2216 = _t2222
            else:
                raise ParseError("Unexpected token in export_csv_config" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2211 = _t2216
        result1406 = _t2211
        self.record_span(span_start1405, "ExportCSVConfig")
        return result1406

    def parse_export_csv_output_location(self) -> tuple[str, str]:
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("transaction_output_name", 1):
                _t2224 = 1
            else:
                if self.match_lookahead_literal("path", 1):
                    _t2225 = 0
                else:
                    _t2225 = -1
                _t2224 = _t2225
            _t2223 = _t2224
        else:
            _t2223 = -1
        prediction1407 = _t2223
        if prediction1407 == 1:
            self.consume_literal("(")
            self.consume_literal("transaction_output_name")
            _t2227 = self.parse_name()
            name1409 = _t2227
            self.consume_literal(")")
            _t2226 = ("", name1409,)
        else:
            if prediction1407 == 0:
                self.consume_literal("(")
                self.consume_literal("path")
                string1408 = self.consume_terminal("STRING")
                self.consume_literal(")")
                _t2228 = (string1408, "",)
            else:
                raise ParseError("Unexpected token in export_csv_output_location" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2226 = _t2228
        return _t2226

    def parse_export_csv_exact_path(self) -> bool:
        self.consume_literal("(")
        self.consume_literal("exact_path")
        _t2229 = self.parse_boolean_value()
        boolean_value1410 = _t2229
        self.consume_literal(")")
        return boolean_value1410

    def parse_export_csv_source(self) -> transactions_pb2.ExportCSVSource:
        span_start1417 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("table_def", 1):
                _t2231 = 1
            else:
                if self.match_lookahead_literal("gnf_columns", 1):
                    _t2232 = 0
                else:
                    _t2232 = -1
                _t2231 = _t2232
            _t2230 = _t2231
        else:
            _t2230 = -1
        prediction1411 = _t2230
        if prediction1411 == 1:
            self.consume_literal("(")
            self.consume_literal("table_def")
            _t2234 = self.parse_relation_id()
            relation_id1416 = _t2234
            self.consume_literal(")")
            _t2235 = transactions_pb2.ExportCSVSource(table_def=relation_id1416)
            _t2233 = _t2235
        else:
            if prediction1411 == 0:
                self.consume_literal("(")
                self.consume_literal("gnf_columns")
                xs1412 = []
                cond1413 = self.match_lookahead_literal("(", 0)
                while cond1413:
                    _t2237 = self.parse_export_csv_column()
                    item1414 = _t2237
                    xs1412.append(item1414)
                    cond1413 = self.match_lookahead_literal("(", 0)
                export_csv_columns1415 = xs1412
                self.consume_literal(")")
                _t2238 = transactions_pb2.ExportCSVColumns(columns=export_csv_columns1415)
                _t2239 = transactions_pb2.ExportCSVSource(gnf_columns=_t2238)
                _t2236 = _t2239
            else:
                raise ParseError("Unexpected token in export_csv_source" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2233 = _t2236
        result1418 = _t2233
        self.record_span(span_start1417, "ExportCSVSource")
        return result1418

    def parse_export_csv_column(self) -> transactions_pb2.ExportCSVColumn:
        span_start1421 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("column")
        string1419 = self.consume_terminal("STRING")
        _t2240 = self.parse_relation_id()
        relation_id1420 = _t2240
        self.consume_literal(")")
        _t2241 = transactions_pb2.ExportCSVColumn(column_name=string1419, column_data=relation_id1420)
        result1422 = _t2241
        self.record_span(span_start1421, "ExportCSVColumn")
        return result1422

    def parse_export_csv_path(self) -> str:
        self.consume_literal("(")
        self.consume_literal("path")
        string1423 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1423

    def parse_export_csv_columns_list(self) -> Sequence[transactions_pb2.ExportCSVColumn]:
        self.consume_literal("(")
        self.consume_literal("columns")
        xs1424 = []
        cond1425 = self.match_lookahead_literal("(", 0)
        while cond1425:
            _t2242 = self.parse_export_csv_column()
            item1426 = _t2242
            xs1424.append(item1426)
            cond1425 = self.match_lookahead_literal("(", 0)
        export_csv_columns1427 = xs1424
        self.consume_literal(")")
        return export_csv_columns1427

    def parse_export_iceberg_config(self) -> transactions_pb2.ExportIcebergConfig:
        span_start1433 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("export_iceberg_config")
        _t2243 = self.parse_iceberg_locator()
        iceberg_locator1428 = _t2243
        _t2244 = self.parse_iceberg_catalog_config()
        iceberg_catalog_config1429 = _t2244
        _t2245 = self.parse_export_iceberg_table_def()
        export_iceberg_table_def1430 = _t2245
        _t2246 = self.parse_iceberg_table_properties()
        iceberg_table_properties1431 = _t2246
        if self.match_lookahead_literal("{", 0):
            _t2248 = self.parse_config_dict()
            _t2247 = _t2248
        else:
            _t2247 = None
        config_dict1432 = _t2247
        self.consume_literal(")")
        _t2249 = self.construct_export_iceberg_config_full(iceberg_locator1428, iceberg_catalog_config1429, export_iceberg_table_def1430, iceberg_table_properties1431, config_dict1432)
        result1434 = _t2249
        self.record_span(span_start1433, "ExportIcebergConfig")
        return result1434

    def parse_export_iceberg_table_def(self) -> logic_pb2.RelationId:
        span_start1436 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("table_def")
        _t2250 = self.parse_relation_id()
        relation_id1435 = _t2250
        self.consume_literal(")")
        result1437 = relation_id1435
        self.record_span(span_start1436, "RelationId")
        return result1437

    def parse_iceberg_table_properties(self) -> Sequence[tuple[str, str]]:
        self.consume_literal("(")
        self.consume_literal("table_properties")
        xs1438 = []
        cond1439 = self.match_lookahead_literal("(", 0)
        while cond1439:
            _t2251 = self.parse_iceberg_property_entry()
            item1440 = _t2251
            xs1438.append(item1440)
            cond1439 = self.match_lookahead_literal("(", 0)
        iceberg_property_entrys1441 = xs1438
        self.consume_literal(")")
        return iceberg_property_entrys1441


def parse_transaction(input_str: str) -> tuple[Any, dict[int, Span]]:
    """Parse input string and return (result, provenance) tuple."""
    lexer = Lexer(input_str)
    parser = Parser(lexer.tokens, input_str)
    result = parser.parse_transaction()
    # Check for unconsumed tokens (except EOF)
    if parser.pos < len(parser.tokens):
        remaining_token = parser.lookahead(0)
        if remaining_token.type != "$":
            raise ParseError(f"Unexpected token at end of input: {remaining_token}")
    return result, parser.provenance


def parse_fragment(input_str: str) -> tuple[Any, dict[int, Span]]:
    """Parse input string and return (result, provenance) tuple."""
    lexer = Lexer(input_str)
    parser = Parser(lexer.tokens, input_str)
    result = parser.parse_fragment()
    # Check for unconsumed tokens (except EOF)
    if parser.pos < len(parser.tokens):
        remaining_token = parser.lookahead(0)
        if remaining_token.type != "$":
            raise ParseError(f"Unexpected token at end of input: {remaining_token}")
    return result, parser.provenance


def parse(input_str: str) -> tuple[Any, dict[int, Span]]:
    """Parse input string and return (result, provenance) tuple."""
    return parse_transaction(input_str)
