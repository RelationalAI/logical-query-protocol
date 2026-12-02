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
            _t2245 = None
        assert value is not None
        if value.HasField("int32_value"):
            assert value is not None
            return value.int32_value
        else:
            _t2246 = None
        raise ParseError("expected an int32 value (e.g. `1i32`) for this config field")

    def _extract_value_int64(self, value: logic_pb2.Value | None, default: int) -> int:
        if value is not None:
            assert value is not None
            _t2247 = value.HasField("int_value")
        else:
            _t2247 = False
        if _t2247:
            assert value is not None
            return value.int_value
        else:
            _t2248 = None
        return default

    def _extract_value_string(self, value: logic_pb2.Value | None, default: str) -> str:
        if value is not None:
            assert value is not None
            _t2249 = value.HasField("string_value")
        else:
            _t2249 = False
        if _t2249:
            assert value is not None
            return value.string_value
        else:
            _t2250 = None
        return default

    def _extract_value_boolean(self, value: logic_pb2.Value | None, default: bool) -> bool:
        if value is not None:
            assert value is not None
            _t2251 = value.HasField("boolean_value")
        else:
            _t2251 = False
        if _t2251:
            assert value is not None
            return value.boolean_value
        else:
            _t2252 = None
        return default

    def _extract_value_string_list(self, value: logic_pb2.Value | None, default: Sequence[str]) -> Sequence[str]:
        if value is not None:
            assert value is not None
            _t2253 = value.HasField("string_value")
        else:
            _t2253 = False
        if _t2253:
            assert value is not None
            return [value.string_value]
        else:
            _t2254 = None
        return default

    def _try_extract_value_int64(self, value: logic_pb2.Value | None) -> int | None:
        if value is not None:
            assert value is not None
            _t2255 = value.HasField("int_value")
        else:
            _t2255 = False
        if _t2255:
            assert value is not None
            return value.int_value
        else:
            _t2256 = None
        return None

    def _try_extract_value_float64(self, value: logic_pb2.Value | None) -> float | None:
        if value is not None:
            assert value is not None
            _t2257 = value.HasField("float_value")
        else:
            _t2257 = False
        if _t2257:
            assert value is not None
            return value.float_value
        else:
            _t2258 = None
        return None

    def _try_extract_value_bytes(self, value: logic_pb2.Value | None) -> bytes | None:
        if value is not None:
            assert value is not None
            _t2259 = value.HasField("string_value")
        else:
            _t2259 = False
        if _t2259:
            assert value is not None
            return value.string_value.encode()
        else:
            _t2260 = None
        return None

    def _try_extract_value_uint128(self, value: logic_pb2.Value | None) -> logic_pb2.UInt128Value | None:
        if value is not None:
            assert value is not None
            _t2261 = value.HasField("uint128_value")
        else:
            _t2261 = False
        if _t2261:
            assert value is not None
            return value.uint128_value
        else:
            _t2262 = None
        return None

    def construct_non_cdc_relations(self, targets: Sequence[logic_pb2.TargetRelation]) -> logic_pb2.TargetRelations:
        _t2263 = logic_pb2.PlainTargets(targets=targets)
        _t2264 = logic_pb2.TargetRelations(keys=[], plain=_t2263)
        return _t2264

    def construct_cdc_relations(self, inserts: Sequence[logic_pb2.TargetRelation], deletes: Sequence[logic_pb2.TargetRelation]) -> logic_pb2.TargetRelations:
        _t2265 = logic_pb2.CDCTargets(inserts=inserts, deletes=deletes)
        _t2266 = logic_pb2.TargetRelations(keys=[], cdc=_t2265)
        return _t2266

    def construct_relations(self, keys: tuple[Sequence[logic_pb2.NamedColumn], bool], body: logic_pb2.TargetRelations, load_errors_opt: logic_pb2.RelationId | None) -> logic_pb2.TargetRelations:
        if body.HasField("plain"):
            _t2268 = logic_pb2.TargetRelations(keys=keys[0], synthetic_key=keys[1], plain=body.plain, load_errors=load_errors_opt)
            return _t2268
        else:
            _t2267 = None
        _t2269 = logic_pb2.TargetRelations(keys=keys[0], synthetic_key=keys[1], cdc=body.cdc, load_errors=load_errors_opt)
        return _t2269

    def construct_csv_data(self, locator: logic_pb2.CSVLocator, config: logic_pb2.CSVConfig, columns_opt: Sequence[logic_pb2.GNFColumn] | None, relations_opt: logic_pb2.TargetRelations | None, asof: str) -> logic_pb2.CSVData:
        if (columns_opt is not None and relations_opt is not None):
            raise ParseError("csv_data takes either `(columns ...)` or `(relations ...)`, not both")
        else:
            _t2270 = None
        _t2271 = logic_pb2.CSVData(locator=locator, config=config, columns=(columns_opt if columns_opt is not None else []), asof=asof, relations=relations_opt)
        return _t2271

    def construct_csv_config(self, config_dict: Sequence[tuple[str, logic_pb2.Value]], storage_integration_opt: Sequence[tuple[str, logic_pb2.Value]] | None) -> logic_pb2.CSVConfig:
        config = dict(config_dict)
        _t2272 = self._extract_value_int32(config.get("csv_header_row"), 1)
        header_row = _t2272
        _t2273 = self._extract_value_int64(config.get("csv_skip"), 0)
        skip = _t2273
        _t2274 = self._extract_value_string(config.get("csv_new_line"), "")
        new_line = _t2274
        _t2275 = self._extract_value_string(config.get("csv_delimiter"), ",")
        delimiter = _t2275
        _t2276 = self._extract_value_string(config.get("csv_quotechar"), '"')
        quotechar = _t2276
        _t2277 = self._extract_value_string(config.get("csv_escapechar"), '"')
        escapechar = _t2277
        _t2278 = self._extract_value_string(config.get("csv_comment"), "")
        comment = _t2278
        _t2279 = self._extract_value_string_list(config.get("csv_missing_strings"), [])
        missing_strings = _t2279
        _t2280 = self._extract_value_string(config.get("csv_decimal_separator"), ".")
        decimal_separator = _t2280
        _t2281 = self._extract_value_string(config.get("csv_encoding"), "utf-8")
        encoding = _t2281
        _t2282 = self._extract_value_string(config.get("csv_compression"), "")
        compression = _t2282
        _t2283 = self._extract_value_int64(config.get("csv_partition_size_mb"), 0)
        partition_size_mb = _t2283
        _t2284 = self.construct_csv_storage_integration(storage_integration_opt)
        storage_integration = _t2284
        _t2285 = logic_pb2.CSVConfig(header_row=header_row, skip=skip, new_line=new_line, delimiter=delimiter, quotechar=quotechar, escapechar=escapechar, comment=comment, missing_strings=missing_strings, decimal_separator=decimal_separator, encoding=encoding, compression=compression, partition_size_mb=partition_size_mb, storage_integration=storage_integration)
        return _t2285

    def construct_csv_storage_integration(self, storage_integration_opt: Sequence[tuple[str, logic_pb2.Value]] | None) -> logic_pb2.StorageIntegration | None:
        if storage_integration_opt is None:
            return None
        else:
            _t2286 = None
        assert storage_integration_opt is not None
        config = dict(storage_integration_opt)
        _t2287 = self._extract_value_string(config.get("provider"), "")
        _t2288 = self._extract_value_string(config.get("azure_sas_token"), "")
        _t2289 = self._extract_value_string(config.get("s3_region"), "")
        _t2290 = self._extract_value_string(config.get("s3_access_key_id"), "")
        _t2291 = self._extract_value_string(config.get("s3_secret_access_key"), "")
        _t2292 = logic_pb2.StorageIntegration(provider=_t2287, azure_sas_token=_t2288, s3_region=_t2289, s3_access_key_id=_t2290, s3_secret_access_key=_t2291)
        return _t2292

    def construct_betree_info(self, key_types: Sequence[logic_pb2.Type], value_types: Sequence[logic_pb2.Type], config_dict: Sequence[tuple[str, logic_pb2.Value]]) -> logic_pb2.BeTreeInfo:
        config = dict(config_dict)
        _t2293 = self._try_extract_value_float64(config.get("betree_config_epsilon"))
        epsilon = _t2293
        _t2294 = self._try_extract_value_int64(config.get("betree_config_max_pivots"))
        max_pivots = _t2294
        _t2295 = self._try_extract_value_int64(config.get("betree_config_max_deltas"))
        max_deltas = _t2295
        _t2296 = self._try_extract_value_int64(config.get("betree_config_max_leaf"))
        max_leaf = _t2296
        _t2297 = logic_pb2.BeTreeConfig(epsilon=epsilon, max_pivots=max_pivots, max_deltas=max_deltas, max_leaf=max_leaf)
        storage_config = _t2297
        _t2298 = self._try_extract_value_uint128(config.get("betree_locator_root_pageid"))
        root_pageid = _t2298
        _t2299 = self._try_extract_value_bytes(config.get("betree_locator_inline_data"))
        inline_data = _t2299
        _t2300 = self._try_extract_value_int64(config.get("betree_locator_element_count"))
        element_count = _t2300
        _t2301 = self._try_extract_value_int64(config.get("betree_locator_tree_height"))
        tree_height = _t2301
        _t2302 = logic_pb2.BeTreeLocator(root_pageid=root_pageid, inline_data=inline_data, element_count=element_count, tree_height=tree_height)
        relation_locator = _t2302
        _t2303 = logic_pb2.BeTreeInfo(key_types=key_types, value_types=value_types, storage_config=storage_config, relation_locator=relation_locator)
        return _t2303

    def default_configure(self) -> transactions_pb2.Configure:
        _t2304 = transactions_pb2.IVMConfig(level=transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_OFF)
        ivm_config = _t2304
        _t2305 = transactions_pb2.Configure(semantics_version=0, ivm_config=ivm_config)
        return _t2305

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
        _t2306 = transactions_pb2.IVMConfig(level=maintenance_level)
        ivm_config = _t2306
        _t2307 = self._extract_value_int64(config.get("semantics_version"), 0)
        semantics_version = _t2307
        config_values_pairs = []
        for pair in config_dict:
            if (pair[0] != "semantics_version" and pair[0] != "ivm.maintenance_level"):
                config_values_pairs.append(pair)
        configuration_values = dict(config_values_pairs)
        _t2308 = transactions_pb2.Configure(semantics_version=semantics_version, ivm_config=ivm_config, configuration_values=configuration_values)
        return _t2308

    def construct_export_csv_config(self, path: str, columns: Sequence[transactions_pb2.ExportCSVColumn], config_dict: Sequence[tuple[str, logic_pb2.Value]]) -> transactions_pb2.ExportCSVConfig:
        config = dict(config_dict)
        _t2309 = self._extract_value_int64(config.get("partition_size"), 0)
        partition_size = _t2309
        _t2310 = self._extract_value_string(config.get("compression"), "")
        compression = _t2310
        _t2311 = self._extract_value_boolean(config.get("syntax_header_row"), True)
        syntax_header_row = _t2311
        _t2312 = self._extract_value_string(config.get("syntax_missing_string"), "")
        syntax_missing_string = _t2312
        _t2313 = self._extract_value_string(config.get("syntax_delim"), ",")
        syntax_delim = _t2313
        _t2314 = self._extract_value_string(config.get("syntax_quotechar"), '"')
        syntax_quotechar = _t2314
        _t2315 = self._extract_value_string(config.get("syntax_escapechar"), "\\")
        syntax_escapechar = _t2315
        _t2316 = transactions_pb2.ExportCSVConfig(path=path, data_columns=columns, partition_size=partition_size, compression=compression, syntax_header_row=syntax_header_row, syntax_missing_string=syntax_missing_string, syntax_delim=syntax_delim, syntax_quotechar=syntax_quotechar, syntax_escapechar=syntax_escapechar)
        return _t2316

    def construct_export_csv_config_with_location(self, location: tuple[str, str], csv_source: transactions_pb2.ExportCSVSource, csv_config: logic_pb2.CSVConfig) -> transactions_pb2.ExportCSVConfig:
        _t2317 = transactions_pb2.ExportCSVConfig(path=location[0], transaction_output_name=location[1], csv_source=csv_source, csv_config=csv_config)
        return _t2317

    def construct_iceberg_catalog_config(self, catalog_uri: str, scope_opt: str | None, property_pairs: Sequence[tuple[str, str]], auth_property_pairs: Sequence[tuple[str, str]]) -> logic_pb2.IcebergCatalogConfig:
        props = dict(property_pairs)
        auth_props = dict(auth_property_pairs)
        _t2318 = logic_pb2.IcebergCatalogConfig(catalog_uri=catalog_uri, scope=(scope_opt if scope_opt is not None else ""), properties=props, auth_properties=auth_props)
        return _t2318

    def construct_iceberg_data(self, locator: logic_pb2.IcebergLocator, config: logic_pb2.IcebergCatalogConfig, columns_opt: Sequence[logic_pb2.GNFColumn] | None, relations_opt: logic_pb2.TargetRelations | None, from_snapshot_opt: str | None, to_snapshot_opt: str | None, returns_delta: bool) -> logic_pb2.IcebergData:
        if (columns_opt is not None and relations_opt is not None):
            raise ParseError("iceberg_data takes either `(columns ...)` or `(relations ...)`, not both")
        else:
            _t2319 = None
        _t2320 = logic_pb2.IcebergData(locator=locator, config=config, columns=(columns_opt if columns_opt is not None else []), from_snapshot=(from_snapshot_opt if from_snapshot_opt is not None else ""), to_snapshot=(to_snapshot_opt if to_snapshot_opt is not None else ""), returns_delta=returns_delta, relations=relations_opt)
        return _t2320

    def construct_export_iceberg_config_full(self, locator: logic_pb2.IcebergLocator, config: logic_pb2.IcebergCatalogConfig, table_def: logic_pb2.RelationId, table_property_pairs: Sequence[tuple[str, str]], config_dict: Sequence[tuple[str, logic_pb2.Value]] | None) -> transactions_pb2.ExportIcebergConfig:
        cfg = dict((config_dict if config_dict is not None else []))
        _t2321 = self._extract_value_string(cfg.get("prefix"), "")
        prefix = _t2321
        _t2322 = self._extract_value_int64(cfg.get("target_file_size_bytes"), 0)
        target_file_size_bytes = _t2322
        _t2323 = self._extract_value_string(cfg.get("compression"), "")
        compression = _t2323
        table_props = dict(table_property_pairs)
        _t2324 = transactions_pb2.ExportIcebergConfig(locator=locator, config=config, table_def=table_def, prefix=prefix, target_file_size_bytes=target_file_size_bytes, compression=compression, table_properties=table_props)
        return _t2324

    # --- Parse methods ---

    def parse_transaction(self) -> transactions_pb2.Transaction:
        span_start725 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("transaction")
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("configure", 1)):
            _t1439 = self.parse_configure()
            _t1438 = _t1439
        else:
            _t1438 = None
        configure719 = _t1438
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("sync", 1)):
            _t1441 = self.parse_sync()
            _t1440 = _t1441
        else:
            _t1440 = None
        sync720 = _t1440
        xs721 = []
        cond722 = self.match_lookahead_literal("(", 0)
        while cond722:
            _t1442 = self.parse_epoch()
            item723 = _t1442
            xs721.append(item723)
            cond722 = self.match_lookahead_literal("(", 0)
        epochs724 = xs721
        self.consume_literal(")")
        _t1443 = self.default_configure()
        _t1444 = transactions_pb2.Transaction(epochs=epochs724, configure=(configure719 if configure719 is not None else _t1443), sync=sync720)
        result726 = _t1444
        self.record_span(span_start725, "Transaction")
        return result726

    def parse_configure(self) -> transactions_pb2.Configure:
        span_start728 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("configure")
        _t1445 = self.parse_config_dict()
        config_dict727 = _t1445
        self.consume_literal(")")
        _t1446 = self.construct_configure(config_dict727)
        result729 = _t1446
        self.record_span(span_start728, "Configure")
        return result729

    def parse_config_dict(self) -> Sequence[tuple[str, logic_pb2.Value]]:
        self.consume_literal("{")
        xs730 = []
        cond731 = self.match_lookahead_literal(":", 0)
        while cond731:
            _t1447 = self.parse_config_key_value()
            item732 = _t1447
            xs730.append(item732)
            cond731 = self.match_lookahead_literal(":", 0)
        config_key_values733 = xs730
        self.consume_literal("}")
        return config_key_values733

    def parse_config_key_value(self) -> tuple[str, logic_pb2.Value]:
        self.consume_literal(":")
        symbol734 = self.consume_terminal("SYMBOL")
        _t1448 = self.parse_raw_value()
        raw_value735 = _t1448
        return (symbol734, raw_value735,)

    def parse_raw_value(self) -> logic_pb2.Value:
        span_start749 = self.span_start()
        if self.match_lookahead_literal("true", 0):
            _t1449 = 12
        else:
            if self.match_lookahead_literal("missing", 0):
                _t1450 = 11
            else:
                if self.match_lookahead_literal("false", 0):
                    _t1451 = 12
                else:
                    if self.match_lookahead_literal("(", 0):
                        if self.match_lookahead_literal("datetime", 1):
                            _t1453 = 1
                        else:
                            if self.match_lookahead_literal("date", 1):
                                _t1454 = 0
                            else:
                                _t1454 = -1
                            _t1453 = _t1454
                        _t1452 = _t1453
                    else:
                        if self.match_lookahead_terminal("UINT32", 0):
                            _t1455 = 7
                        else:
                            if self.match_lookahead_terminal("UINT128", 0):
                                _t1456 = 8
                            else:
                                if self.match_lookahead_terminal("STRING", 0):
                                    _t1457 = 2
                                else:
                                    if self.match_lookahead_terminal("INT32", 0):
                                        _t1458 = 3
                                    else:
                                        if self.match_lookahead_terminal("INT128", 0):
                                            _t1459 = 9
                                        else:
                                            if self.match_lookahead_terminal("INT", 0):
                                                _t1460 = 4
                                            else:
                                                if self.match_lookahead_terminal("FLOAT32", 0):
                                                    _t1461 = 5
                                                else:
                                                    if self.match_lookahead_terminal("FLOAT", 0):
                                                        _t1462 = 6
                                                    else:
                                                        if self.match_lookahead_terminal("DECIMAL", 0):
                                                            _t1463 = 10
                                                        else:
                                                            _t1463 = -1
                                                        _t1462 = _t1463
                                                    _t1461 = _t1462
                                                _t1460 = _t1461
                                            _t1459 = _t1460
                                        _t1458 = _t1459
                                    _t1457 = _t1458
                                _t1456 = _t1457
                            _t1455 = _t1456
                        _t1452 = _t1455
                    _t1451 = _t1452
                _t1450 = _t1451
            _t1449 = _t1450
        prediction736 = _t1449
        if prediction736 == 12:
            _t1465 = self.parse_boolean_value()
            boolean_value748 = _t1465
            _t1466 = logic_pb2.Value(boolean_value=boolean_value748)
            _t1464 = _t1466
        else:
            if prediction736 == 11:
                self.consume_literal("missing")
                _t1468 = logic_pb2.MissingValue()
                _t1469 = logic_pb2.Value(missing_value=_t1468)
                _t1467 = _t1469
            else:
                if prediction736 == 10:
                    decimal747 = self.consume_terminal("DECIMAL")
                    _t1471 = logic_pb2.Value(decimal_value=decimal747)
                    _t1470 = _t1471
                else:
                    if prediction736 == 9:
                        int128746 = self.consume_terminal("INT128")
                        _t1473 = logic_pb2.Value(int128_value=int128746)
                        _t1472 = _t1473
                    else:
                        if prediction736 == 8:
                            uint128745 = self.consume_terminal("UINT128")
                            _t1475 = logic_pb2.Value(uint128_value=uint128745)
                            _t1474 = _t1475
                        else:
                            if prediction736 == 7:
                                uint32744 = self.consume_terminal("UINT32")
                                _t1477 = logic_pb2.Value(uint32_value=uint32744)
                                _t1476 = _t1477
                            else:
                                if prediction736 == 6:
                                    float743 = self.consume_terminal("FLOAT")
                                    _t1479 = logic_pb2.Value(float_value=float743)
                                    _t1478 = _t1479
                                else:
                                    if prediction736 == 5:
                                        float32742 = self.consume_terminal("FLOAT32")
                                        _t1481 = logic_pb2.Value(float32_value=float32742)
                                        _t1480 = _t1481
                                    else:
                                        if prediction736 == 4:
                                            int741 = self.consume_terminal("INT")
                                            _t1483 = logic_pb2.Value(int_value=int741)
                                            _t1482 = _t1483
                                        else:
                                            if prediction736 == 3:
                                                int32740 = self.consume_terminal("INT32")
                                                _t1485 = logic_pb2.Value(int32_value=int32740)
                                                _t1484 = _t1485
                                            else:
                                                if prediction736 == 2:
                                                    string739 = self.consume_terminal("STRING")
                                                    _t1487 = logic_pb2.Value(string_value=string739)
                                                    _t1486 = _t1487
                                                else:
                                                    if prediction736 == 1:
                                                        _t1489 = self.parse_raw_datetime()
                                                        raw_datetime738 = _t1489
                                                        _t1490 = logic_pb2.Value(datetime_value=raw_datetime738)
                                                        _t1488 = _t1490
                                                    else:
                                                        if prediction736 == 0:
                                                            _t1492 = self.parse_raw_date()
                                                            raw_date737 = _t1492
                                                            _t1493 = logic_pb2.Value(date_value=raw_date737)
                                                            _t1491 = _t1493
                                                        else:
                                                            raise ParseError("Unexpected token in raw_value" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                                                        _t1488 = _t1491
                                                    _t1486 = _t1488
                                                _t1484 = _t1486
                                            _t1482 = _t1484
                                        _t1480 = _t1482
                                    _t1478 = _t1480
                                _t1476 = _t1478
                            _t1474 = _t1476
                        _t1472 = _t1474
                    _t1470 = _t1472
                _t1467 = _t1470
            _t1464 = _t1467
        result750 = _t1464
        self.record_span(span_start749, "Value")
        return result750

    def parse_raw_date(self) -> logic_pb2.DateValue:
        span_start754 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("date")
        int751 = self.consume_terminal("INT")
        int_3752 = self.consume_terminal("INT")
        int_4753 = self.consume_terminal("INT")
        self.consume_literal(")")
        _t1494 = logic_pb2.DateValue(year=int(int751), month=int(int_3752), day=int(int_4753))
        result755 = _t1494
        self.record_span(span_start754, "DateValue")
        return result755

    def parse_raw_datetime(self) -> logic_pb2.DateTimeValue:
        span_start763 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("datetime")
        int756 = self.consume_terminal("INT")
        int_3757 = self.consume_terminal("INT")
        int_4758 = self.consume_terminal("INT")
        int_5759 = self.consume_terminal("INT")
        int_6760 = self.consume_terminal("INT")
        int_7761 = self.consume_terminal("INT")
        if self.match_lookahead_terminal("INT", 0):
            _t1495 = self.consume_terminal("INT")
        else:
            _t1495 = None
        int_8762 = _t1495
        self.consume_literal(")")
        _t1496 = logic_pb2.DateTimeValue(year=int(int756), month=int(int_3757), day=int(int_4758), hour=int(int_5759), minute=int(int_6760), second=int(int_7761), microsecond=int((int_8762 if int_8762 is not None else 0)))
        result764 = _t1496
        self.record_span(span_start763, "DateTimeValue")
        return result764

    def parse_boolean_value(self) -> bool:
        if self.match_lookahead_literal("true", 0):
            _t1497 = 0
        else:
            if self.match_lookahead_literal("false", 0):
                _t1498 = 1
            else:
                _t1498 = -1
            _t1497 = _t1498
        prediction765 = _t1497
        if prediction765 == 1:
            self.consume_literal("false")
            _t1499 = False
        else:
            if prediction765 == 0:
                self.consume_literal("true")
                _t1500 = True
            else:
                raise ParseError("Unexpected token in boolean_value" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t1499 = _t1500
        return _t1499

    def parse_sync(self) -> transactions_pb2.Sync:
        span_start770 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("sync")
        xs766 = []
        cond767 = self.match_lookahead_literal(":", 0)
        while cond767:
            _t1501 = self.parse_fragment_id()
            item768 = _t1501
            xs766.append(item768)
            cond767 = self.match_lookahead_literal(":", 0)
        fragment_ids769 = xs766
        self.consume_literal(")")
        _t1502 = transactions_pb2.Sync(fragments=fragment_ids769)
        result771 = _t1502
        self.record_span(span_start770, "Sync")
        return result771

    def parse_fragment_id(self) -> fragments_pb2.FragmentId:
        span_start773 = self.span_start()
        self.consume_literal(":")
        symbol772 = self.consume_terminal("SYMBOL")
        result774 = fragments_pb2.FragmentId(id=symbol772.encode())
        self.record_span(span_start773, "FragmentId")
        return result774

    def parse_epoch(self) -> transactions_pb2.Epoch:
        span_start777 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("epoch")
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("writes", 1)):
            _t1504 = self.parse_epoch_writes()
            _t1503 = _t1504
        else:
            _t1503 = None
        epoch_writes775 = _t1503
        if self.match_lookahead_literal("(", 0):
            _t1506 = self.parse_epoch_reads()
            _t1505 = _t1506
        else:
            _t1505 = None
        epoch_reads776 = _t1505
        self.consume_literal(")")
        _t1507 = transactions_pb2.Epoch(writes=(epoch_writes775 if epoch_writes775 is not None else []), reads=(epoch_reads776 if epoch_reads776 is not None else []))
        result778 = _t1507
        self.record_span(span_start777, "Epoch")
        return result778

    def parse_epoch_writes(self) -> Sequence[transactions_pb2.Write]:
        self.consume_literal("(")
        self.consume_literal("writes")
        xs779 = []
        cond780 = self.match_lookahead_literal("(", 0)
        while cond780:
            _t1508 = self.parse_write()
            item781 = _t1508
            xs779.append(item781)
            cond780 = self.match_lookahead_literal("(", 0)
        writes782 = xs779
        self.consume_literal(")")
        return writes782

    def parse_write(self) -> transactions_pb2.Write:
        span_start788 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("undefine", 1):
                _t1510 = 1
            else:
                if self.match_lookahead_literal("snapshot", 1):
                    _t1511 = 3
                else:
                    if self.match_lookahead_literal("define", 1):
                        _t1512 = 0
                    else:
                        if self.match_lookahead_literal("context", 1):
                            _t1513 = 2
                        else:
                            _t1513 = -1
                        _t1512 = _t1513
                    _t1511 = _t1512
                _t1510 = _t1511
            _t1509 = _t1510
        else:
            _t1509 = -1
        prediction783 = _t1509
        if prediction783 == 3:
            _t1515 = self.parse_snapshot()
            snapshot787 = _t1515
            _t1516 = transactions_pb2.Write(snapshot=snapshot787)
            _t1514 = _t1516
        else:
            if prediction783 == 2:
                _t1518 = self.parse_context()
                context786 = _t1518
                _t1519 = transactions_pb2.Write(context=context786)
                _t1517 = _t1519
            else:
                if prediction783 == 1:
                    _t1521 = self.parse_undefine()
                    undefine785 = _t1521
                    _t1522 = transactions_pb2.Write(undefine=undefine785)
                    _t1520 = _t1522
                else:
                    if prediction783 == 0:
                        _t1524 = self.parse_define()
                        define784 = _t1524
                        _t1525 = transactions_pb2.Write(define=define784)
                        _t1523 = _t1525
                    else:
                        raise ParseError("Unexpected token in write" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                    _t1520 = _t1523
                _t1517 = _t1520
            _t1514 = _t1517
        result789 = _t1514
        self.record_span(span_start788, "Write")
        return result789

    def parse_define(self) -> transactions_pb2.Define:
        span_start791 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("define")
        _t1526 = self.parse_fragment()
        fragment790 = _t1526
        self.consume_literal(")")
        _t1527 = transactions_pb2.Define(fragment=fragment790)
        result792 = _t1527
        self.record_span(span_start791, "Define")
        return result792

    def parse_fragment(self) -> fragments_pb2.Fragment:
        span_start798 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("fragment")
        _t1528 = self.parse_new_fragment_id()
        new_fragment_id793 = _t1528
        xs794 = []
        cond795 = self.match_lookahead_literal("(", 0)
        while cond795:
            _t1529 = self.parse_declaration()
            item796 = _t1529
            xs794.append(item796)
            cond795 = self.match_lookahead_literal("(", 0)
        declarations797 = xs794
        self.consume_literal(")")
        result799 = self.construct_fragment(new_fragment_id793, declarations797)
        self.record_span(span_start798, "Fragment")
        return result799

    def parse_new_fragment_id(self) -> fragments_pb2.FragmentId:
        span_start801 = self.span_start()
        _t1530 = self.parse_fragment_id()
        fragment_id800 = _t1530
        self.start_fragment(fragment_id800)
        result802 = fragment_id800
        self.record_span(span_start801, "FragmentId")
        return result802

    def parse_declaration(self) -> logic_pb2.Declaration:
        span_start808 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("iceberg_data", 1):
                _t1532 = 3
            else:
                if self.match_lookahead_literal("functional_dependency", 1):
                    _t1533 = 2
                else:
                    if self.match_lookahead_literal("edb", 1):
                        _t1534 = 3
                    else:
                        if self.match_lookahead_literal("def", 1):
                            _t1535 = 0
                        else:
                            if self.match_lookahead_literal("csv_data", 1):
                                _t1536 = 3
                            else:
                                if self.match_lookahead_literal("betree_relation", 1):
                                    _t1537 = 3
                                else:
                                    if self.match_lookahead_literal("algorithm", 1):
                                        _t1538 = 1
                                    else:
                                        _t1538 = -1
                                    _t1537 = _t1538
                                _t1536 = _t1537
                            _t1535 = _t1536
                        _t1534 = _t1535
                    _t1533 = _t1534
                _t1532 = _t1533
            _t1531 = _t1532
        else:
            _t1531 = -1
        prediction803 = _t1531
        if prediction803 == 3:
            _t1540 = self.parse_data()
            data807 = _t1540
            _t1541 = logic_pb2.Declaration(data=data807)
            _t1539 = _t1541
        else:
            if prediction803 == 2:
                _t1543 = self.parse_constraint()
                constraint806 = _t1543
                _t1544 = logic_pb2.Declaration(constraint=constraint806)
                _t1542 = _t1544
            else:
                if prediction803 == 1:
                    _t1546 = self.parse_algorithm()
                    algorithm805 = _t1546
                    _t1547 = logic_pb2.Declaration(algorithm=algorithm805)
                    _t1545 = _t1547
                else:
                    if prediction803 == 0:
                        _t1549 = self.parse_def()
                        def804 = _t1549
                        _t1550 = logic_pb2.Declaration()
                        getattr(_t1550, 'def').CopyFrom(def804)
                        _t1548 = _t1550
                    else:
                        raise ParseError("Unexpected token in declaration" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                    _t1545 = _t1548
                _t1542 = _t1545
            _t1539 = _t1542
        result809 = _t1539
        self.record_span(span_start808, "Declaration")
        return result809

    def parse_def(self) -> logic_pb2.Def:
        span_start813 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("def")
        _t1551 = self.parse_relation_id()
        relation_id810 = _t1551
        _t1552 = self.parse_abstraction()
        abstraction811 = _t1552
        if self.match_lookahead_literal("(", 0):
            _t1554 = self.parse_attrs()
            _t1553 = _t1554
        else:
            _t1553 = None
        attrs812 = _t1553
        self.consume_literal(")")
        _t1555 = logic_pb2.Def(name=relation_id810, body=abstraction811, attrs=(attrs812 if attrs812 is not None else []))
        result814 = _t1555
        self.record_span(span_start813, "Def")
        return result814

    def parse_relation_id(self) -> logic_pb2.RelationId:
        span_start818 = self.span_start()
        if self.match_lookahead_literal(":", 0):
            _t1556 = 0
        else:
            if self.match_lookahead_terminal("UINT128", 0):
                _t1557 = 1
            else:
                _t1557 = -1
            _t1556 = _t1557
        prediction815 = _t1556
        if prediction815 == 1:
            uint128817 = self.consume_terminal("UINT128")
            _t1558 = logic_pb2.RelationId(id_low=uint128817.low, id_high=uint128817.high)
        else:
            if prediction815 == 0:
                self.consume_literal(":")
                symbol816 = self.consume_terminal("SYMBOL")
                _t1559 = self.relation_id_from_string(symbol816)
            else:
                raise ParseError("Unexpected token in relation_id" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t1558 = _t1559
        result819 = _t1558
        self.record_span(span_start818, "RelationId")
        return result819

    def parse_abstraction(self) -> logic_pb2.Abstraction:
        span_start822 = self.span_start()
        self.consume_literal("(")
        _t1560 = self.parse_bindings()
        bindings820 = _t1560
        _t1561 = self.parse_formula()
        formula821 = _t1561
        self.consume_literal(")")
        _t1562 = logic_pb2.Abstraction(vars=(list(bindings820[0]) + list(bindings820[1] if bindings820[1] is not None else [])), value=formula821)
        result823 = _t1562
        self.record_span(span_start822, "Abstraction")
        return result823

    def parse_bindings(self) -> tuple[Sequence[logic_pb2.Binding], Sequence[logic_pb2.Binding]]:
        self.consume_literal("[")
        xs824 = []
        cond825 = self.match_lookahead_terminal("SYMBOL", 0)
        while cond825:
            _t1563 = self.parse_binding()
            item826 = _t1563
            xs824.append(item826)
            cond825 = self.match_lookahead_terminal("SYMBOL", 0)
        bindings827 = xs824
        if self.match_lookahead_literal("|", 0):
            _t1565 = self.parse_value_bindings()
            _t1564 = _t1565
        else:
            _t1564 = None
        value_bindings828 = _t1564
        self.consume_literal("]")
        return (bindings827, (value_bindings828 if value_bindings828 is not None else []),)

    def parse_binding(self) -> logic_pb2.Binding:
        span_start831 = self.span_start()
        symbol829 = self.consume_terminal("SYMBOL")
        self.consume_literal("::")
        _t1566 = self.parse_type()
        type830 = _t1566
        _t1567 = logic_pb2.Var(name=symbol829)
        _t1568 = logic_pb2.Binding(var=_t1567, type=type830)
        result832 = _t1568
        self.record_span(span_start831, "Binding")
        return result832

    def parse_type(self) -> logic_pb2.Type:
        span_start849 = self.span_start()
        if self.match_lookahead_literal("UNKNOWN", 0):
            _t1569 = 0
        else:
            if self.match_lookahead_literal("UINT32", 0):
                _t1570 = 13
            else:
                if self.match_lookahead_literal("UINT128", 0):
                    _t1571 = 4
                else:
                    if self.match_lookahead_literal("STRING", 0):
                        _t1572 = 1
                    else:
                        if self.match_lookahead_literal("MISSING", 0):
                            _t1573 = 8
                        else:
                            if self.match_lookahead_literal("INT32", 0):
                                _t1574 = 11
                            else:
                                if self.match_lookahead_literal("INT128", 0):
                                    _t1575 = 5
                                else:
                                    if self.match_lookahead_literal("INT", 0):
                                        _t1576 = 2
                                    else:
                                        if self.match_lookahead_literal("FLOAT32", 0):
                                            _t1577 = 12
                                        else:
                                            if self.match_lookahead_literal("FLOAT", 0):
                                                _t1578 = 3
                                            else:
                                                if self.match_lookahead_literal("DATETIME", 0):
                                                    _t1579 = 7
                                                else:
                                                    if self.match_lookahead_literal("DATE", 0):
                                                        _t1580 = 6
                                                    else:
                                                        if self.match_lookahead_literal("BOOLEAN", 0):
                                                            _t1581 = 10
                                                        else:
                                                            if self.match_lookahead_literal("(", 0):
                                                                if self.match_lookahead_literal("FIXED", 1):
                                                                    _t1583 = 14
                                                                else:
                                                                    if self.match_lookahead_literal("DECIMAL", 1):
                                                                        _t1584 = 9
                                                                    else:
                                                                        _t1584 = -1
                                                                    _t1583 = _t1584
                                                                _t1582 = _t1583
                                                            else:
                                                                _t1582 = -1
                                                            _t1581 = _t1582
                                                        _t1580 = _t1581
                                                    _t1579 = _t1580
                                                _t1578 = _t1579
                                            _t1577 = _t1578
                                        _t1576 = _t1577
                                    _t1575 = _t1576
                                _t1574 = _t1575
                            _t1573 = _t1574
                        _t1572 = _t1573
                    _t1571 = _t1572
                _t1570 = _t1571
            _t1569 = _t1570
        prediction833 = _t1569
        if prediction833 == 14:
            _t1586 = self.parse_fixed_type()
            fixed_type848 = _t1586
            _t1587 = logic_pb2.Type(fixed_type=fixed_type848)
            _t1585 = _t1587
        else:
            if prediction833 == 13:
                _t1589 = self.parse_uint32_type()
                uint32_type847 = _t1589
                _t1590 = logic_pb2.Type(uint32_type=uint32_type847)
                _t1588 = _t1590
            else:
                if prediction833 == 12:
                    _t1592 = self.parse_float32_type()
                    float32_type846 = _t1592
                    _t1593 = logic_pb2.Type(float32_type=float32_type846)
                    _t1591 = _t1593
                else:
                    if prediction833 == 11:
                        _t1595 = self.parse_int32_type()
                        int32_type845 = _t1595
                        _t1596 = logic_pb2.Type(int32_type=int32_type845)
                        _t1594 = _t1596
                    else:
                        if prediction833 == 10:
                            _t1598 = self.parse_boolean_type()
                            boolean_type844 = _t1598
                            _t1599 = logic_pb2.Type(boolean_type=boolean_type844)
                            _t1597 = _t1599
                        else:
                            if prediction833 == 9:
                                _t1601 = self.parse_decimal_type()
                                decimal_type843 = _t1601
                                _t1602 = logic_pb2.Type(decimal_type=decimal_type843)
                                _t1600 = _t1602
                            else:
                                if prediction833 == 8:
                                    _t1604 = self.parse_missing_type()
                                    missing_type842 = _t1604
                                    _t1605 = logic_pb2.Type(missing_type=missing_type842)
                                    _t1603 = _t1605
                                else:
                                    if prediction833 == 7:
                                        _t1607 = self.parse_datetime_type()
                                        datetime_type841 = _t1607
                                        _t1608 = logic_pb2.Type(datetime_type=datetime_type841)
                                        _t1606 = _t1608
                                    else:
                                        if prediction833 == 6:
                                            _t1610 = self.parse_date_type()
                                            date_type840 = _t1610
                                            _t1611 = logic_pb2.Type(date_type=date_type840)
                                            _t1609 = _t1611
                                        else:
                                            if prediction833 == 5:
                                                _t1613 = self.parse_int128_type()
                                                int128_type839 = _t1613
                                                _t1614 = logic_pb2.Type(int128_type=int128_type839)
                                                _t1612 = _t1614
                                            else:
                                                if prediction833 == 4:
                                                    _t1616 = self.parse_uint128_type()
                                                    uint128_type838 = _t1616
                                                    _t1617 = logic_pb2.Type(uint128_type=uint128_type838)
                                                    _t1615 = _t1617
                                                else:
                                                    if prediction833 == 3:
                                                        _t1619 = self.parse_float_type()
                                                        float_type837 = _t1619
                                                        _t1620 = logic_pb2.Type(float_type=float_type837)
                                                        _t1618 = _t1620
                                                    else:
                                                        if prediction833 == 2:
                                                            _t1622 = self.parse_int_type()
                                                            int_type836 = _t1622
                                                            _t1623 = logic_pb2.Type(int_type=int_type836)
                                                            _t1621 = _t1623
                                                        else:
                                                            if prediction833 == 1:
                                                                _t1625 = self.parse_string_type()
                                                                string_type835 = _t1625
                                                                _t1626 = logic_pb2.Type(string_type=string_type835)
                                                                _t1624 = _t1626
                                                            else:
                                                                if prediction833 == 0:
                                                                    _t1628 = self.parse_unspecified_type()
                                                                    unspecified_type834 = _t1628
                                                                    _t1629 = logic_pb2.Type(unspecified_type=unspecified_type834)
                                                                    _t1627 = _t1629
                                                                else:
                                                                    raise ParseError("Unexpected token in type" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                                                                _t1624 = _t1627
                                                            _t1621 = _t1624
                                                        _t1618 = _t1621
                                                    _t1615 = _t1618
                                                _t1612 = _t1615
                                            _t1609 = _t1612
                                        _t1606 = _t1609
                                    _t1603 = _t1606
                                _t1600 = _t1603
                            _t1597 = _t1600
                        _t1594 = _t1597
                    _t1591 = _t1594
                _t1588 = _t1591
            _t1585 = _t1588
        result850 = _t1585
        self.record_span(span_start849, "Type")
        return result850

    def parse_unspecified_type(self) -> logic_pb2.UnspecifiedType:
        span_start851 = self.span_start()
        self.consume_literal("UNKNOWN")
        _t1630 = logic_pb2.UnspecifiedType()
        result852 = _t1630
        self.record_span(span_start851, "UnspecifiedType")
        return result852

    def parse_string_type(self) -> logic_pb2.StringType:
        span_start853 = self.span_start()
        self.consume_literal("STRING")
        _t1631 = logic_pb2.StringType()
        result854 = _t1631
        self.record_span(span_start853, "StringType")
        return result854

    def parse_int_type(self) -> logic_pb2.IntType:
        span_start855 = self.span_start()
        self.consume_literal("INT")
        _t1632 = logic_pb2.IntType()
        result856 = _t1632
        self.record_span(span_start855, "IntType")
        return result856

    def parse_float_type(self) -> logic_pb2.FloatType:
        span_start857 = self.span_start()
        self.consume_literal("FLOAT")
        _t1633 = logic_pb2.FloatType()
        result858 = _t1633
        self.record_span(span_start857, "FloatType")
        return result858

    def parse_uint128_type(self) -> logic_pb2.UInt128Type:
        span_start859 = self.span_start()
        self.consume_literal("UINT128")
        _t1634 = logic_pb2.UInt128Type()
        result860 = _t1634
        self.record_span(span_start859, "UInt128Type")
        return result860

    def parse_int128_type(self) -> logic_pb2.Int128Type:
        span_start861 = self.span_start()
        self.consume_literal("INT128")
        _t1635 = logic_pb2.Int128Type()
        result862 = _t1635
        self.record_span(span_start861, "Int128Type")
        return result862

    def parse_date_type(self) -> logic_pb2.DateType:
        span_start863 = self.span_start()
        self.consume_literal("DATE")
        _t1636 = logic_pb2.DateType()
        result864 = _t1636
        self.record_span(span_start863, "DateType")
        return result864

    def parse_datetime_type(self) -> logic_pb2.DateTimeType:
        span_start865 = self.span_start()
        self.consume_literal("DATETIME")
        _t1637 = logic_pb2.DateTimeType()
        result866 = _t1637
        self.record_span(span_start865, "DateTimeType")
        return result866

    def parse_missing_type(self) -> logic_pb2.MissingType:
        span_start867 = self.span_start()
        self.consume_literal("MISSING")
        _t1638 = logic_pb2.MissingType()
        result868 = _t1638
        self.record_span(span_start867, "MissingType")
        return result868

    def parse_decimal_type(self) -> logic_pb2.DecimalType:
        span_start871 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("DECIMAL")
        int869 = self.consume_terminal("INT")
        int_3870 = self.consume_terminal("INT")
        self.consume_literal(")")
        _t1639 = logic_pb2.DecimalType(precision=int(int869), scale=int(int_3870))
        result872 = _t1639
        self.record_span(span_start871, "DecimalType")
        return result872

    def parse_boolean_type(self) -> logic_pb2.BooleanType:
        span_start873 = self.span_start()
        self.consume_literal("BOOLEAN")
        _t1640 = logic_pb2.BooleanType()
        result874 = _t1640
        self.record_span(span_start873, "BooleanType")
        return result874

    def parse_int32_type(self) -> logic_pb2.Int32Type:
        span_start875 = self.span_start()
        self.consume_literal("INT32")
        _t1641 = logic_pb2.Int32Type()
        result876 = _t1641
        self.record_span(span_start875, "Int32Type")
        return result876

    def parse_float32_type(self) -> logic_pb2.Float32Type:
        span_start877 = self.span_start()
        self.consume_literal("FLOAT32")
        _t1642 = logic_pb2.Float32Type()
        result878 = _t1642
        self.record_span(span_start877, "Float32Type")
        return result878

    def parse_uint32_type(self) -> logic_pb2.UInt32Type:
        span_start879 = self.span_start()
        self.consume_literal("UINT32")
        _t1643 = logic_pb2.UInt32Type()
        result880 = _t1643
        self.record_span(span_start879, "UInt32Type")
        return result880

    def parse_fixed_type(self) -> logic_pb2.FixedType:
        span_start882 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("FIXED")
        int881 = self.consume_terminal("INT")
        self.consume_literal(")")
        _t1644 = logic_pb2.FixedType(length=int(int881))
        result883 = _t1644
        self.record_span(span_start882, "FixedType")
        return result883

    def parse_value_bindings(self) -> Sequence[logic_pb2.Binding]:
        self.consume_literal("|")
        xs884 = []
        cond885 = self.match_lookahead_terminal("SYMBOL", 0)
        while cond885:
            _t1645 = self.parse_binding()
            item886 = _t1645
            xs884.append(item886)
            cond885 = self.match_lookahead_terminal("SYMBOL", 0)
        bindings887 = xs884
        return bindings887

    def parse_formula(self) -> logic_pb2.Formula:
        span_start902 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("true", 1):
                _t1647 = 0
            else:
                if self.match_lookahead_literal("relatom", 1):
                    _t1648 = 11
                else:
                    if self.match_lookahead_literal("reduce", 1):
                        _t1649 = 3
                    else:
                        if self.match_lookahead_literal("primitive", 1):
                            _t1650 = 10
                        else:
                            if self.match_lookahead_literal("pragma", 1):
                                _t1651 = 9
                            else:
                                if self.match_lookahead_literal("or", 1):
                                    _t1652 = 5
                                else:
                                    if self.match_lookahead_literal("not", 1):
                                        _t1653 = 6
                                    else:
                                        if self.match_lookahead_literal("ffi", 1):
                                            _t1654 = 7
                                        else:
                                            if self.match_lookahead_literal("false", 1):
                                                _t1655 = 1
                                            else:
                                                if self.match_lookahead_literal("exists", 1):
                                                    _t1656 = 2
                                                else:
                                                    if self.match_lookahead_literal("cast", 1):
                                                        _t1657 = 12
                                                    else:
                                                        if self.match_lookahead_literal("atom", 1):
                                                            _t1658 = 8
                                                        else:
                                                            if self.match_lookahead_literal("and", 1):
                                                                _t1659 = 4
                                                            else:
                                                                if self.match_lookahead_literal(">=", 1):
                                                                    _t1660 = 10
                                                                else:
                                                                    if self.match_lookahead_literal(">", 1):
                                                                        _t1661 = 10
                                                                    else:
                                                                        if self.match_lookahead_literal("=", 1):
                                                                            _t1662 = 10
                                                                        else:
                                                                            if self.match_lookahead_literal("<=", 1):
                                                                                _t1663 = 10
                                                                            else:
                                                                                if self.match_lookahead_literal("<", 1):
                                                                                    _t1664 = 10
                                                                                else:
                                                                                    if self.match_lookahead_literal("/", 1):
                                                                                        _t1665 = 10
                                                                                    else:
                                                                                        if self.match_lookahead_literal("-", 1):
                                                                                            _t1666 = 10
                                                                                        else:
                                                                                            if self.match_lookahead_literal("+", 1):
                                                                                                _t1667 = 10
                                                                                            else:
                                                                                                if self.match_lookahead_literal("*", 1):
                                                                                                    _t1668 = 10
                                                                                                else:
                                                                                                    _t1668 = -1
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
                        _t1649 = _t1650
                    _t1648 = _t1649
                _t1647 = _t1648
            _t1646 = _t1647
        else:
            _t1646 = -1
        prediction888 = _t1646
        if prediction888 == 12:
            _t1670 = self.parse_cast()
            cast901 = _t1670
            _t1671 = logic_pb2.Formula(cast=cast901)
            _t1669 = _t1671
        else:
            if prediction888 == 11:
                _t1673 = self.parse_rel_atom()
                rel_atom900 = _t1673
                _t1674 = logic_pb2.Formula(rel_atom=rel_atom900)
                _t1672 = _t1674
            else:
                if prediction888 == 10:
                    _t1676 = self.parse_primitive()
                    primitive899 = _t1676
                    _t1677 = logic_pb2.Formula(primitive=primitive899)
                    _t1675 = _t1677
                else:
                    if prediction888 == 9:
                        _t1679 = self.parse_pragma()
                        pragma898 = _t1679
                        _t1680 = logic_pb2.Formula(pragma=pragma898)
                        _t1678 = _t1680
                    else:
                        if prediction888 == 8:
                            _t1682 = self.parse_atom()
                            atom897 = _t1682
                            _t1683 = logic_pb2.Formula(atom=atom897)
                            _t1681 = _t1683
                        else:
                            if prediction888 == 7:
                                _t1685 = self.parse_ffi()
                                ffi896 = _t1685
                                _t1686 = logic_pb2.Formula(ffi=ffi896)
                                _t1684 = _t1686
                            else:
                                if prediction888 == 6:
                                    _t1688 = self.parse_not()
                                    not895 = _t1688
                                    _t1689 = logic_pb2.Formula()
                                    getattr(_t1689, 'not').CopyFrom(not895)
                                    _t1687 = _t1689
                                else:
                                    if prediction888 == 5:
                                        _t1691 = self.parse_disjunction()
                                        disjunction894 = _t1691
                                        _t1692 = logic_pb2.Formula(disjunction=disjunction894)
                                        _t1690 = _t1692
                                    else:
                                        if prediction888 == 4:
                                            _t1694 = self.parse_conjunction()
                                            conjunction893 = _t1694
                                            _t1695 = logic_pb2.Formula(conjunction=conjunction893)
                                            _t1693 = _t1695
                                        else:
                                            if prediction888 == 3:
                                                _t1697 = self.parse_reduce()
                                                reduce892 = _t1697
                                                _t1698 = logic_pb2.Formula(reduce=reduce892)
                                                _t1696 = _t1698
                                            else:
                                                if prediction888 == 2:
                                                    _t1700 = self.parse_exists()
                                                    exists891 = _t1700
                                                    _t1701 = logic_pb2.Formula(exists=exists891)
                                                    _t1699 = _t1701
                                                else:
                                                    if prediction888 == 1:
                                                        _t1703 = self.parse_false()
                                                        false890 = _t1703
                                                        _t1704 = logic_pb2.Formula(disjunction=false890)
                                                        _t1702 = _t1704
                                                    else:
                                                        if prediction888 == 0:
                                                            _t1706 = self.parse_true()
                                                            true889 = _t1706
                                                            _t1707 = logic_pb2.Formula(conjunction=true889)
                                                            _t1705 = _t1707
                                                        else:
                                                            raise ParseError("Unexpected token in formula" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                                                        _t1702 = _t1705
                                                    _t1699 = _t1702
                                                _t1696 = _t1699
                                            _t1693 = _t1696
                                        _t1690 = _t1693
                                    _t1687 = _t1690
                                _t1684 = _t1687
                            _t1681 = _t1684
                        _t1678 = _t1681
                    _t1675 = _t1678
                _t1672 = _t1675
            _t1669 = _t1672
        result903 = _t1669
        self.record_span(span_start902, "Formula")
        return result903

    def parse_true(self) -> logic_pb2.Conjunction:
        span_start904 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("true")
        self.consume_literal(")")
        _t1708 = logic_pb2.Conjunction(args=[])
        result905 = _t1708
        self.record_span(span_start904, "Conjunction")
        return result905

    def parse_false(self) -> logic_pb2.Disjunction:
        span_start906 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("false")
        self.consume_literal(")")
        _t1709 = logic_pb2.Disjunction(args=[])
        result907 = _t1709
        self.record_span(span_start906, "Disjunction")
        return result907

    def parse_exists(self) -> logic_pb2.Exists:
        span_start910 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("exists")
        _t1710 = self.parse_bindings()
        bindings908 = _t1710
        _t1711 = self.parse_formula()
        formula909 = _t1711
        self.consume_literal(")")
        _t1712 = logic_pb2.Abstraction(vars=(list(bindings908[0]) + list(bindings908[1] if bindings908[1] is not None else [])), value=formula909)
        _t1713 = logic_pb2.Exists(body=_t1712)
        result911 = _t1713
        self.record_span(span_start910, "Exists")
        return result911

    def parse_reduce(self) -> logic_pb2.Reduce:
        span_start915 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("reduce")
        _t1714 = self.parse_abstraction()
        abstraction912 = _t1714
        _t1715 = self.parse_abstraction()
        abstraction_3913 = _t1715
        _t1716 = self.parse_terms()
        terms914 = _t1716
        self.consume_literal(")")
        _t1717 = logic_pb2.Reduce(op=abstraction912, body=abstraction_3913, terms=terms914)
        result916 = _t1717
        self.record_span(span_start915, "Reduce")
        return result916

    def parse_terms(self) -> Sequence[logic_pb2.Term]:
        self.consume_literal("(")
        self.consume_literal("terms")
        xs917 = []
        cond918 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        while cond918:
            _t1718 = self.parse_term()
            item919 = _t1718
            xs917.append(item919)
            cond918 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        terms920 = xs917
        self.consume_literal(")")
        return terms920

    def parse_term(self) -> logic_pb2.Term:
        span_start924 = self.span_start()
        if self.match_lookahead_literal("true", 0):
            _t1719 = 1
        else:
            if self.match_lookahead_literal("missing", 0):
                _t1720 = 1
            else:
                if self.match_lookahead_literal("false", 0):
                    _t1721 = 1
                else:
                    if self.match_lookahead_literal("(", 0):
                        _t1722 = 1
                    else:
                        if self.match_lookahead_terminal("SYMBOL", 0):
                            _t1723 = 0
                        else:
                            if self.match_lookahead_terminal("UINT32", 0):
                                _t1724 = 1
                            else:
                                if self.match_lookahead_terminal("UINT128", 0):
                                    _t1725 = 1
                                else:
                                    if self.match_lookahead_terminal("STRING", 0):
                                        _t1726 = 1
                                    else:
                                        if self.match_lookahead_terminal("INT32", 0):
                                            _t1727 = 1
                                        else:
                                            if self.match_lookahead_terminal("INT128", 0):
                                                _t1728 = 1
                                            else:
                                                if self.match_lookahead_terminal("INT", 0):
                                                    _t1729 = 1
                                                else:
                                                    if self.match_lookahead_terminal("FLOAT32", 0):
                                                        _t1730 = 1
                                                    else:
                                                        if self.match_lookahead_terminal("FLOAT", 0):
                                                            _t1731 = 1
                                                        else:
                                                            if self.match_lookahead_terminal("DECIMAL", 0):
                                                                _t1732 = 1
                                                            else:
                                                                _t1732 = -1
                                                            _t1731 = _t1732
                                                        _t1730 = _t1731
                                                    _t1729 = _t1730
                                                _t1728 = _t1729
                                            _t1727 = _t1728
                                        _t1726 = _t1727
                                    _t1725 = _t1726
                                _t1724 = _t1725
                            _t1723 = _t1724
                        _t1722 = _t1723
                    _t1721 = _t1722
                _t1720 = _t1721
            _t1719 = _t1720
        prediction921 = _t1719
        if prediction921 == 1:
            _t1734 = self.parse_value()
            value923 = _t1734
            _t1735 = logic_pb2.Term(constant=value923)
            _t1733 = _t1735
        else:
            if prediction921 == 0:
                _t1737 = self.parse_var()
                var922 = _t1737
                _t1738 = logic_pb2.Term(var=var922)
                _t1736 = _t1738
            else:
                raise ParseError("Unexpected token in term" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t1733 = _t1736
        result925 = _t1733
        self.record_span(span_start924, "Term")
        return result925

    def parse_var(self) -> logic_pb2.Var:
        span_start927 = self.span_start()
        symbol926 = self.consume_terminal("SYMBOL")
        _t1739 = logic_pb2.Var(name=symbol926)
        result928 = _t1739
        self.record_span(span_start927, "Var")
        return result928

    def parse_value(self) -> logic_pb2.Value:
        span_start942 = self.span_start()
        if self.match_lookahead_literal("true", 0):
            _t1740 = 12
        else:
            if self.match_lookahead_literal("missing", 0):
                _t1741 = 11
            else:
                if self.match_lookahead_literal("false", 0):
                    _t1742 = 12
                else:
                    if self.match_lookahead_literal("(", 0):
                        if self.match_lookahead_literal("datetime", 1):
                            _t1744 = 1
                        else:
                            if self.match_lookahead_literal("date", 1):
                                _t1745 = 0
                            else:
                                _t1745 = -1
                            _t1744 = _t1745
                        _t1743 = _t1744
                    else:
                        if self.match_lookahead_terminal("UINT32", 0):
                            _t1746 = 7
                        else:
                            if self.match_lookahead_terminal("UINT128", 0):
                                _t1747 = 8
                            else:
                                if self.match_lookahead_terminal("STRING", 0):
                                    _t1748 = 2
                                else:
                                    if self.match_lookahead_terminal("INT32", 0):
                                        _t1749 = 3
                                    else:
                                        if self.match_lookahead_terminal("INT128", 0):
                                            _t1750 = 9
                                        else:
                                            if self.match_lookahead_terminal("INT", 0):
                                                _t1751 = 4
                                            else:
                                                if self.match_lookahead_terminal("FLOAT32", 0):
                                                    _t1752 = 5
                                                else:
                                                    if self.match_lookahead_terminal("FLOAT", 0):
                                                        _t1753 = 6
                                                    else:
                                                        if self.match_lookahead_terminal("DECIMAL", 0):
                                                            _t1754 = 10
                                                        else:
                                                            _t1754 = -1
                                                        _t1753 = _t1754
                                                    _t1752 = _t1753
                                                _t1751 = _t1752
                                            _t1750 = _t1751
                                        _t1749 = _t1750
                                    _t1748 = _t1749
                                _t1747 = _t1748
                            _t1746 = _t1747
                        _t1743 = _t1746
                    _t1742 = _t1743
                _t1741 = _t1742
            _t1740 = _t1741
        prediction929 = _t1740
        if prediction929 == 12:
            _t1756 = self.parse_boolean_value()
            boolean_value941 = _t1756
            _t1757 = logic_pb2.Value(boolean_value=boolean_value941)
            _t1755 = _t1757
        else:
            if prediction929 == 11:
                self.consume_literal("missing")
                _t1759 = logic_pb2.MissingValue()
                _t1760 = logic_pb2.Value(missing_value=_t1759)
                _t1758 = _t1760
            else:
                if prediction929 == 10:
                    formatted_decimal940 = self.consume_terminal("DECIMAL")
                    _t1762 = logic_pb2.Value(decimal_value=formatted_decimal940)
                    _t1761 = _t1762
                else:
                    if prediction929 == 9:
                        formatted_int128939 = self.consume_terminal("INT128")
                        _t1764 = logic_pb2.Value(int128_value=formatted_int128939)
                        _t1763 = _t1764
                    else:
                        if prediction929 == 8:
                            formatted_uint128938 = self.consume_terminal("UINT128")
                            _t1766 = logic_pb2.Value(uint128_value=formatted_uint128938)
                            _t1765 = _t1766
                        else:
                            if prediction929 == 7:
                                formatted_uint32937 = self.consume_terminal("UINT32")
                                _t1768 = logic_pb2.Value(uint32_value=formatted_uint32937)
                                _t1767 = _t1768
                            else:
                                if prediction929 == 6:
                                    formatted_float936 = self.consume_terminal("FLOAT")
                                    _t1770 = logic_pb2.Value(float_value=formatted_float936)
                                    _t1769 = _t1770
                                else:
                                    if prediction929 == 5:
                                        formatted_float32935 = self.consume_terminal("FLOAT32")
                                        _t1772 = logic_pb2.Value(float32_value=formatted_float32935)
                                        _t1771 = _t1772
                                    else:
                                        if prediction929 == 4:
                                            formatted_int934 = self.consume_terminal("INT")
                                            _t1774 = logic_pb2.Value(int_value=formatted_int934)
                                            _t1773 = _t1774
                                        else:
                                            if prediction929 == 3:
                                                formatted_int32933 = self.consume_terminal("INT32")
                                                _t1776 = logic_pb2.Value(int32_value=formatted_int32933)
                                                _t1775 = _t1776
                                            else:
                                                if prediction929 == 2:
                                                    formatted_string932 = self.consume_terminal("STRING")
                                                    _t1778 = logic_pb2.Value(string_value=formatted_string932)
                                                    _t1777 = _t1778
                                                else:
                                                    if prediction929 == 1:
                                                        _t1780 = self.parse_datetime()
                                                        datetime931 = _t1780
                                                        _t1781 = logic_pb2.Value(datetime_value=datetime931)
                                                        _t1779 = _t1781
                                                    else:
                                                        if prediction929 == 0:
                                                            _t1783 = self.parse_date()
                                                            date930 = _t1783
                                                            _t1784 = logic_pb2.Value(date_value=date930)
                                                            _t1782 = _t1784
                                                        else:
                                                            raise ParseError("Unexpected token in value" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                                                        _t1779 = _t1782
                                                    _t1777 = _t1779
                                                _t1775 = _t1777
                                            _t1773 = _t1775
                                        _t1771 = _t1773
                                    _t1769 = _t1771
                                _t1767 = _t1769
                            _t1765 = _t1767
                        _t1763 = _t1765
                    _t1761 = _t1763
                _t1758 = _t1761
            _t1755 = _t1758
        result943 = _t1755
        self.record_span(span_start942, "Value")
        return result943

    def parse_date(self) -> logic_pb2.DateValue:
        span_start947 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("date")
        formatted_int944 = self.consume_terminal("INT")
        formatted_int_3945 = self.consume_terminal("INT")
        formatted_int_4946 = self.consume_terminal("INT")
        self.consume_literal(")")
        _t1785 = logic_pb2.DateValue(year=int(formatted_int944), month=int(formatted_int_3945), day=int(formatted_int_4946))
        result948 = _t1785
        self.record_span(span_start947, "DateValue")
        return result948

    def parse_datetime(self) -> logic_pb2.DateTimeValue:
        span_start956 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("datetime")
        formatted_int949 = self.consume_terminal("INT")
        formatted_int_3950 = self.consume_terminal("INT")
        formatted_int_4951 = self.consume_terminal("INT")
        formatted_int_5952 = self.consume_terminal("INT")
        formatted_int_6953 = self.consume_terminal("INT")
        formatted_int_7954 = self.consume_terminal("INT")
        if self.match_lookahead_terminal("INT", 0):
            _t1786 = self.consume_terminal("INT")
        else:
            _t1786 = None
        formatted_int_8955 = _t1786
        self.consume_literal(")")
        _t1787 = logic_pb2.DateTimeValue(year=int(formatted_int949), month=int(formatted_int_3950), day=int(formatted_int_4951), hour=int(formatted_int_5952), minute=int(formatted_int_6953), second=int(formatted_int_7954), microsecond=int((formatted_int_8955 if formatted_int_8955 is not None else 0)))
        result957 = _t1787
        self.record_span(span_start956, "DateTimeValue")
        return result957

    def parse_conjunction(self) -> logic_pb2.Conjunction:
        span_start962 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("and")
        xs958 = []
        cond959 = self.match_lookahead_literal("(", 0)
        while cond959:
            _t1788 = self.parse_formula()
            item960 = _t1788
            xs958.append(item960)
            cond959 = self.match_lookahead_literal("(", 0)
        formulas961 = xs958
        self.consume_literal(")")
        _t1789 = logic_pb2.Conjunction(args=formulas961)
        result963 = _t1789
        self.record_span(span_start962, "Conjunction")
        return result963

    def parse_disjunction(self) -> logic_pb2.Disjunction:
        span_start968 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("or")
        xs964 = []
        cond965 = self.match_lookahead_literal("(", 0)
        while cond965:
            _t1790 = self.parse_formula()
            item966 = _t1790
            xs964.append(item966)
            cond965 = self.match_lookahead_literal("(", 0)
        formulas967 = xs964
        self.consume_literal(")")
        _t1791 = logic_pb2.Disjunction(args=formulas967)
        result969 = _t1791
        self.record_span(span_start968, "Disjunction")
        return result969

    def parse_not(self) -> logic_pb2.Not:
        span_start971 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("not")
        _t1792 = self.parse_formula()
        formula970 = _t1792
        self.consume_literal(")")
        _t1793 = logic_pb2.Not(arg=formula970)
        result972 = _t1793
        self.record_span(span_start971, "Not")
        return result972

    def parse_ffi(self) -> logic_pb2.FFI:
        span_start976 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("ffi")
        _t1794 = self.parse_name()
        name973 = _t1794
        _t1795 = self.parse_ffi_args()
        ffi_args974 = _t1795
        _t1796 = self.parse_terms()
        terms975 = _t1796
        self.consume_literal(")")
        _t1797 = logic_pb2.FFI(name=name973, args=ffi_args974, terms=terms975)
        result977 = _t1797
        self.record_span(span_start976, "FFI")
        return result977

    def parse_name(self) -> str:
        self.consume_literal(":")
        symbol978 = self.consume_terminal("SYMBOL")
        return symbol978

    def parse_ffi_args(self) -> Sequence[logic_pb2.Abstraction]:
        self.consume_literal("(")
        self.consume_literal("args")
        xs979 = []
        cond980 = self.match_lookahead_literal("(", 0)
        while cond980:
            _t1798 = self.parse_abstraction()
            item981 = _t1798
            xs979.append(item981)
            cond980 = self.match_lookahead_literal("(", 0)
        abstractions982 = xs979
        self.consume_literal(")")
        return abstractions982

    def parse_atom(self) -> logic_pb2.Atom:
        span_start988 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("atom")
        _t1799 = self.parse_relation_id()
        relation_id983 = _t1799
        xs984 = []
        cond985 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        while cond985:
            _t1800 = self.parse_term()
            item986 = _t1800
            xs984.append(item986)
            cond985 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        terms987 = xs984
        self.consume_literal(")")
        _t1801 = logic_pb2.Atom(name=relation_id983, terms=terms987)
        result989 = _t1801
        self.record_span(span_start988, "Atom")
        return result989

    def parse_pragma(self) -> logic_pb2.Pragma:
        span_start995 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("pragma")
        _t1802 = self.parse_name()
        name990 = _t1802
        xs991 = []
        cond992 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        while cond992:
            _t1803 = self.parse_term()
            item993 = _t1803
            xs991.append(item993)
            cond992 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        terms994 = xs991
        self.consume_literal(")")
        _t1804 = logic_pb2.Pragma(name=name990, terms=terms994)
        result996 = _t1804
        self.record_span(span_start995, "Pragma")
        return result996

    def parse_primitive(self) -> logic_pb2.Primitive:
        span_start1012 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("primitive", 1):
                _t1806 = 9
            else:
                if self.match_lookahead_literal(">=", 1):
                    _t1807 = 4
                else:
                    if self.match_lookahead_literal(">", 1):
                        _t1808 = 3
                    else:
                        if self.match_lookahead_literal("=", 1):
                            _t1809 = 0
                        else:
                            if self.match_lookahead_literal("<=", 1):
                                _t1810 = 2
                            else:
                                if self.match_lookahead_literal("<", 1):
                                    _t1811 = 1
                                else:
                                    if self.match_lookahead_literal("/", 1):
                                        _t1812 = 8
                                    else:
                                        if self.match_lookahead_literal("-", 1):
                                            _t1813 = 6
                                        else:
                                            if self.match_lookahead_literal("+", 1):
                                                _t1814 = 5
                                            else:
                                                if self.match_lookahead_literal("*", 1):
                                                    _t1815 = 7
                                                else:
                                                    _t1815 = -1
                                                _t1814 = _t1815
                                            _t1813 = _t1814
                                        _t1812 = _t1813
                                    _t1811 = _t1812
                                _t1810 = _t1811
                            _t1809 = _t1810
                        _t1808 = _t1809
                    _t1807 = _t1808
                _t1806 = _t1807
            _t1805 = _t1806
        else:
            _t1805 = -1
        prediction997 = _t1805
        if prediction997 == 9:
            self.consume_literal("(")
            self.consume_literal("primitive")
            _t1817 = self.parse_name()
            name1007 = _t1817
            xs1008 = []
            cond1009 = ((((((((((((((self.match_lookahead_literal("#", 0) or self.match_lookahead_literal("(", 0)) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
            while cond1009:
                _t1818 = self.parse_rel_term()
                item1010 = _t1818
                xs1008.append(item1010)
                cond1009 = ((((((((((((((self.match_lookahead_literal("#", 0) or self.match_lookahead_literal("(", 0)) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
            rel_terms1011 = xs1008
            self.consume_literal(")")
            _t1819 = logic_pb2.Primitive(name=name1007, terms=rel_terms1011)
            _t1816 = _t1819
        else:
            if prediction997 == 8:
                _t1821 = self.parse_divide()
                divide1006 = _t1821
                _t1820 = divide1006
            else:
                if prediction997 == 7:
                    _t1823 = self.parse_multiply()
                    multiply1005 = _t1823
                    _t1822 = multiply1005
                else:
                    if prediction997 == 6:
                        _t1825 = self.parse_minus()
                        minus1004 = _t1825
                        _t1824 = minus1004
                    else:
                        if prediction997 == 5:
                            _t1827 = self.parse_add()
                            add1003 = _t1827
                            _t1826 = add1003
                        else:
                            if prediction997 == 4:
                                _t1829 = self.parse_gt_eq()
                                gt_eq1002 = _t1829
                                _t1828 = gt_eq1002
                            else:
                                if prediction997 == 3:
                                    _t1831 = self.parse_gt()
                                    gt1001 = _t1831
                                    _t1830 = gt1001
                                else:
                                    if prediction997 == 2:
                                        _t1833 = self.parse_lt_eq()
                                        lt_eq1000 = _t1833
                                        _t1832 = lt_eq1000
                                    else:
                                        if prediction997 == 1:
                                            _t1835 = self.parse_lt()
                                            lt999 = _t1835
                                            _t1834 = lt999
                                        else:
                                            if prediction997 == 0:
                                                _t1837 = self.parse_eq()
                                                eq998 = _t1837
                                                _t1836 = eq998
                                            else:
                                                raise ParseError("Unexpected token in primitive" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                                            _t1834 = _t1836
                                        _t1832 = _t1834
                                    _t1830 = _t1832
                                _t1828 = _t1830
                            _t1826 = _t1828
                        _t1824 = _t1826
                    _t1822 = _t1824
                _t1820 = _t1822
            _t1816 = _t1820
        result1013 = _t1816
        self.record_span(span_start1012, "Primitive")
        return result1013

    def parse_eq(self) -> logic_pb2.Primitive:
        span_start1016 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("=")
        _t1838 = self.parse_term()
        term1014 = _t1838
        _t1839 = self.parse_term()
        term_31015 = _t1839
        self.consume_literal(")")
        _t1840 = logic_pb2.RelTerm(term=term1014)
        _t1841 = logic_pb2.RelTerm(term=term_31015)
        _t1842 = logic_pb2.Primitive(name="rel_primitive_eq", terms=[_t1840, _t1841])
        result1017 = _t1842
        self.record_span(span_start1016, "Primitive")
        return result1017

    def parse_lt(self) -> logic_pb2.Primitive:
        span_start1020 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("<")
        _t1843 = self.parse_term()
        term1018 = _t1843
        _t1844 = self.parse_term()
        term_31019 = _t1844
        self.consume_literal(")")
        _t1845 = logic_pb2.RelTerm(term=term1018)
        _t1846 = logic_pb2.RelTerm(term=term_31019)
        _t1847 = logic_pb2.Primitive(name="rel_primitive_lt_monotype", terms=[_t1845, _t1846])
        result1021 = _t1847
        self.record_span(span_start1020, "Primitive")
        return result1021

    def parse_lt_eq(self) -> logic_pb2.Primitive:
        span_start1024 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("<=")
        _t1848 = self.parse_term()
        term1022 = _t1848
        _t1849 = self.parse_term()
        term_31023 = _t1849
        self.consume_literal(")")
        _t1850 = logic_pb2.RelTerm(term=term1022)
        _t1851 = logic_pb2.RelTerm(term=term_31023)
        _t1852 = logic_pb2.Primitive(name="rel_primitive_lt_eq_monotype", terms=[_t1850, _t1851])
        result1025 = _t1852
        self.record_span(span_start1024, "Primitive")
        return result1025

    def parse_gt(self) -> logic_pb2.Primitive:
        span_start1028 = self.span_start()
        self.consume_literal("(")
        self.consume_literal(">")
        _t1853 = self.parse_term()
        term1026 = _t1853
        _t1854 = self.parse_term()
        term_31027 = _t1854
        self.consume_literal(")")
        _t1855 = logic_pb2.RelTerm(term=term1026)
        _t1856 = logic_pb2.RelTerm(term=term_31027)
        _t1857 = logic_pb2.Primitive(name="rel_primitive_gt_monotype", terms=[_t1855, _t1856])
        result1029 = _t1857
        self.record_span(span_start1028, "Primitive")
        return result1029

    def parse_gt_eq(self) -> logic_pb2.Primitive:
        span_start1032 = self.span_start()
        self.consume_literal("(")
        self.consume_literal(">=")
        _t1858 = self.parse_term()
        term1030 = _t1858
        _t1859 = self.parse_term()
        term_31031 = _t1859
        self.consume_literal(")")
        _t1860 = logic_pb2.RelTerm(term=term1030)
        _t1861 = logic_pb2.RelTerm(term=term_31031)
        _t1862 = logic_pb2.Primitive(name="rel_primitive_gt_eq_monotype", terms=[_t1860, _t1861])
        result1033 = _t1862
        self.record_span(span_start1032, "Primitive")
        return result1033

    def parse_add(self) -> logic_pb2.Primitive:
        span_start1037 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("+")
        _t1863 = self.parse_term()
        term1034 = _t1863
        _t1864 = self.parse_term()
        term_31035 = _t1864
        _t1865 = self.parse_term()
        term_41036 = _t1865
        self.consume_literal(")")
        _t1866 = logic_pb2.RelTerm(term=term1034)
        _t1867 = logic_pb2.RelTerm(term=term_31035)
        _t1868 = logic_pb2.RelTerm(term=term_41036)
        _t1869 = logic_pb2.Primitive(name="rel_primitive_add_monotype", terms=[_t1866, _t1867, _t1868])
        result1038 = _t1869
        self.record_span(span_start1037, "Primitive")
        return result1038

    def parse_minus(self) -> logic_pb2.Primitive:
        span_start1042 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("-")
        _t1870 = self.parse_term()
        term1039 = _t1870
        _t1871 = self.parse_term()
        term_31040 = _t1871
        _t1872 = self.parse_term()
        term_41041 = _t1872
        self.consume_literal(")")
        _t1873 = logic_pb2.RelTerm(term=term1039)
        _t1874 = logic_pb2.RelTerm(term=term_31040)
        _t1875 = logic_pb2.RelTerm(term=term_41041)
        _t1876 = logic_pb2.Primitive(name="rel_primitive_subtract_monotype", terms=[_t1873, _t1874, _t1875])
        result1043 = _t1876
        self.record_span(span_start1042, "Primitive")
        return result1043

    def parse_multiply(self) -> logic_pb2.Primitive:
        span_start1047 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("*")
        _t1877 = self.parse_term()
        term1044 = _t1877
        _t1878 = self.parse_term()
        term_31045 = _t1878
        _t1879 = self.parse_term()
        term_41046 = _t1879
        self.consume_literal(")")
        _t1880 = logic_pb2.RelTerm(term=term1044)
        _t1881 = logic_pb2.RelTerm(term=term_31045)
        _t1882 = logic_pb2.RelTerm(term=term_41046)
        _t1883 = logic_pb2.Primitive(name="rel_primitive_multiply_monotype", terms=[_t1880, _t1881, _t1882])
        result1048 = _t1883
        self.record_span(span_start1047, "Primitive")
        return result1048

    def parse_divide(self) -> logic_pb2.Primitive:
        span_start1052 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("/")
        _t1884 = self.parse_term()
        term1049 = _t1884
        _t1885 = self.parse_term()
        term_31050 = _t1885
        _t1886 = self.parse_term()
        term_41051 = _t1886
        self.consume_literal(")")
        _t1887 = logic_pb2.RelTerm(term=term1049)
        _t1888 = logic_pb2.RelTerm(term=term_31050)
        _t1889 = logic_pb2.RelTerm(term=term_41051)
        _t1890 = logic_pb2.Primitive(name="rel_primitive_divide_monotype", terms=[_t1887, _t1888, _t1889])
        result1053 = _t1890
        self.record_span(span_start1052, "Primitive")
        return result1053

    def parse_rel_term(self) -> logic_pb2.RelTerm:
        span_start1057 = self.span_start()
        if self.match_lookahead_literal("true", 0):
            _t1891 = 1
        else:
            if self.match_lookahead_literal("missing", 0):
                _t1892 = 1
            else:
                if self.match_lookahead_literal("false", 0):
                    _t1893 = 1
                else:
                    if self.match_lookahead_literal("(", 0):
                        _t1894 = 1
                    else:
                        if self.match_lookahead_literal("#", 0):
                            _t1895 = 0
                        else:
                            if self.match_lookahead_terminal("SYMBOL", 0):
                                _t1896 = 1
                            else:
                                if self.match_lookahead_terminal("UINT32", 0):
                                    _t1897 = 1
                                else:
                                    if self.match_lookahead_terminal("UINT128", 0):
                                        _t1898 = 1
                                    else:
                                        if self.match_lookahead_terminal("STRING", 0):
                                            _t1899 = 1
                                        else:
                                            if self.match_lookahead_terminal("INT32", 0):
                                                _t1900 = 1
                                            else:
                                                if self.match_lookahead_terminal("INT128", 0):
                                                    _t1901 = 1
                                                else:
                                                    if self.match_lookahead_terminal("INT", 0):
                                                        _t1902 = 1
                                                    else:
                                                        if self.match_lookahead_terminal("FLOAT32", 0):
                                                            _t1903 = 1
                                                        else:
                                                            if self.match_lookahead_terminal("FLOAT", 0):
                                                                _t1904 = 1
                                                            else:
                                                                if self.match_lookahead_terminal("DECIMAL", 0):
                                                                    _t1905 = 1
                                                                else:
                                                                    _t1905 = -1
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
                        _t1894 = _t1895
                    _t1893 = _t1894
                _t1892 = _t1893
            _t1891 = _t1892
        prediction1054 = _t1891
        if prediction1054 == 1:
            _t1907 = self.parse_term()
            term1056 = _t1907
            _t1908 = logic_pb2.RelTerm(term=term1056)
            _t1906 = _t1908
        else:
            if prediction1054 == 0:
                _t1910 = self.parse_specialized_value()
                specialized_value1055 = _t1910
                _t1911 = logic_pb2.RelTerm(specialized_value=specialized_value1055)
                _t1909 = _t1911
            else:
                raise ParseError("Unexpected token in rel_term" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t1906 = _t1909
        result1058 = _t1906
        self.record_span(span_start1057, "RelTerm")
        return result1058

    def parse_specialized_value(self) -> logic_pb2.Value:
        span_start1060 = self.span_start()
        self.consume_literal("#")
        _t1912 = self.parse_raw_value()
        raw_value1059 = _t1912
        result1061 = raw_value1059
        self.record_span(span_start1060, "Value")
        return result1061

    def parse_rel_atom(self) -> logic_pb2.RelAtom:
        span_start1067 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("relatom")
        _t1913 = self.parse_name()
        name1062 = _t1913
        xs1063 = []
        cond1064 = ((((((((((((((self.match_lookahead_literal("#", 0) or self.match_lookahead_literal("(", 0)) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        while cond1064:
            _t1914 = self.parse_rel_term()
            item1065 = _t1914
            xs1063.append(item1065)
            cond1064 = ((((((((((((((self.match_lookahead_literal("#", 0) or self.match_lookahead_literal("(", 0)) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0)) or self.match_lookahead_terminal("SYMBOL", 0))
        rel_terms1066 = xs1063
        self.consume_literal(")")
        _t1915 = logic_pb2.RelAtom(name=name1062, terms=rel_terms1066)
        result1068 = _t1915
        self.record_span(span_start1067, "RelAtom")
        return result1068

    def parse_cast(self) -> logic_pb2.Cast:
        span_start1071 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("cast")
        _t1916 = self.parse_term()
        term1069 = _t1916
        _t1917 = self.parse_term()
        term_31070 = _t1917
        self.consume_literal(")")
        _t1918 = logic_pb2.Cast(input=term1069, result=term_31070)
        result1072 = _t1918
        self.record_span(span_start1071, "Cast")
        return result1072

    def parse_attrs(self) -> Sequence[logic_pb2.Attribute]:
        self.consume_literal("(")
        self.consume_literal("attrs")
        xs1073 = []
        cond1074 = self.match_lookahead_literal("(", 0)
        while cond1074:
            _t1919 = self.parse_attribute()
            item1075 = _t1919
            xs1073.append(item1075)
            cond1074 = self.match_lookahead_literal("(", 0)
        attributes1076 = xs1073
        self.consume_literal(")")
        return attributes1076

    def parse_attribute(self) -> logic_pb2.Attribute:
        span_start1082 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("attribute")
        _t1920 = self.parse_name()
        name1077 = _t1920
        xs1078 = []
        cond1079 = ((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0))
        while cond1079:
            _t1921 = self.parse_raw_value()
            item1080 = _t1921
            xs1078.append(item1080)
            cond1079 = ((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("false", 0)) or self.match_lookahead_literal("missing", 0)) or self.match_lookahead_literal("true", 0)) or self.match_lookahead_terminal("DECIMAL", 0)) or self.match_lookahead_terminal("FLOAT", 0)) or self.match_lookahead_terminal("FLOAT32", 0)) or self.match_lookahead_terminal("INT", 0)) or self.match_lookahead_terminal("INT128", 0)) or self.match_lookahead_terminal("INT32", 0)) or self.match_lookahead_terminal("STRING", 0)) or self.match_lookahead_terminal("UINT128", 0)) or self.match_lookahead_terminal("UINT32", 0))
        raw_values1081 = xs1078
        self.consume_literal(")")
        _t1922 = logic_pb2.Attribute(name=name1077, args=raw_values1081)
        result1083 = _t1922
        self.record_span(span_start1082, "Attribute")
        return result1083

    def parse_algorithm(self) -> logic_pb2.Algorithm:
        span_start1090 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("algorithm")
        xs1084 = []
        cond1085 = (self.match_lookahead_literal(":", 0) or self.match_lookahead_terminal("UINT128", 0))
        while cond1085:
            _t1923 = self.parse_relation_id()
            item1086 = _t1923
            xs1084.append(item1086)
            cond1085 = (self.match_lookahead_literal(":", 0) or self.match_lookahead_terminal("UINT128", 0))
        relation_ids1087 = xs1084
        _t1924 = self.parse_script()
        script1088 = _t1924
        if self.match_lookahead_literal("(", 0):
            _t1926 = self.parse_attrs()
            _t1925 = _t1926
        else:
            _t1925 = None
        attrs1089 = _t1925
        self.consume_literal(")")
        _t1927 = logic_pb2.Algorithm(body=script1088, attrs=(attrs1089 if attrs1089 is not None else []))
        getattr(_t1927, 'global').extend(relation_ids1087)
        result1091 = _t1927
        self.record_span(span_start1090, "Algorithm")
        return result1091

    def parse_script(self) -> logic_pb2.Script:
        span_start1096 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("script")
        xs1092 = []
        cond1093 = self.match_lookahead_literal("(", 0)
        while cond1093:
            _t1928 = self.parse_construct()
            item1094 = _t1928
            xs1092.append(item1094)
            cond1093 = self.match_lookahead_literal("(", 0)
        constructs1095 = xs1092
        self.consume_literal(")")
        _t1929 = logic_pb2.Script(constructs=constructs1095)
        result1097 = _t1929
        self.record_span(span_start1096, "Script")
        return result1097

    def parse_construct(self) -> logic_pb2.Construct:
        span_start1101 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("upsert", 1):
                _t1931 = 1
            else:
                if self.match_lookahead_literal("monus", 1):
                    _t1932 = 1
                else:
                    if self.match_lookahead_literal("monoid", 1):
                        _t1933 = 1
                    else:
                        if self.match_lookahead_literal("loop", 1):
                            _t1934 = 0
                        else:
                            if self.match_lookahead_literal("break", 1):
                                _t1935 = 1
                            else:
                                if self.match_lookahead_literal("assign", 1):
                                    _t1936 = 1
                                else:
                                    _t1936 = -1
                                _t1935 = _t1936
                            _t1934 = _t1935
                        _t1933 = _t1934
                    _t1932 = _t1933
                _t1931 = _t1932
            _t1930 = _t1931
        else:
            _t1930 = -1
        prediction1098 = _t1930
        if prediction1098 == 1:
            _t1938 = self.parse_instruction()
            instruction1100 = _t1938
            _t1939 = logic_pb2.Construct(instruction=instruction1100)
            _t1937 = _t1939
        else:
            if prediction1098 == 0:
                _t1941 = self.parse_loop()
                loop1099 = _t1941
                _t1942 = logic_pb2.Construct(loop=loop1099)
                _t1940 = _t1942
            else:
                raise ParseError("Unexpected token in construct" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t1937 = _t1940
        result1102 = _t1937
        self.record_span(span_start1101, "Construct")
        return result1102

    def parse_loop(self) -> logic_pb2.Loop:
        span_start1106 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("loop")
        _t1943 = self.parse_init()
        init1103 = _t1943
        _t1944 = self.parse_script()
        script1104 = _t1944
        if self.match_lookahead_literal("(", 0):
            _t1946 = self.parse_attrs()
            _t1945 = _t1946
        else:
            _t1945 = None
        attrs1105 = _t1945
        self.consume_literal(")")
        _t1947 = logic_pb2.Loop(init=init1103, body=script1104, attrs=(attrs1105 if attrs1105 is not None else []))
        result1107 = _t1947
        self.record_span(span_start1106, "Loop")
        return result1107

    def parse_init(self) -> Sequence[logic_pb2.Instruction]:
        self.consume_literal("(")
        self.consume_literal("init")
        xs1108 = []
        cond1109 = self.match_lookahead_literal("(", 0)
        while cond1109:
            _t1948 = self.parse_instruction()
            item1110 = _t1948
            xs1108.append(item1110)
            cond1109 = self.match_lookahead_literal("(", 0)
        instructions1111 = xs1108
        self.consume_literal(")")
        return instructions1111

    def parse_instruction(self) -> logic_pb2.Instruction:
        span_start1118 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("upsert", 1):
                _t1950 = 1
            else:
                if self.match_lookahead_literal("monus", 1):
                    _t1951 = 4
                else:
                    if self.match_lookahead_literal("monoid", 1):
                        _t1952 = 3
                    else:
                        if self.match_lookahead_literal("break", 1):
                            _t1953 = 2
                        else:
                            if self.match_lookahead_literal("assign", 1):
                                _t1954 = 0
                            else:
                                _t1954 = -1
                            _t1953 = _t1954
                        _t1952 = _t1953
                    _t1951 = _t1952
                _t1950 = _t1951
            _t1949 = _t1950
        else:
            _t1949 = -1
        prediction1112 = _t1949
        if prediction1112 == 4:
            _t1956 = self.parse_monus_def()
            monus_def1117 = _t1956
            _t1957 = logic_pb2.Instruction(monus_def=monus_def1117)
            _t1955 = _t1957
        else:
            if prediction1112 == 3:
                _t1959 = self.parse_monoid_def()
                monoid_def1116 = _t1959
                _t1960 = logic_pb2.Instruction(monoid_def=monoid_def1116)
                _t1958 = _t1960
            else:
                if prediction1112 == 2:
                    _t1962 = self.parse_break()
                    break1115 = _t1962
                    _t1963 = logic_pb2.Instruction()
                    getattr(_t1963, 'break').CopyFrom(break1115)
                    _t1961 = _t1963
                else:
                    if prediction1112 == 1:
                        _t1965 = self.parse_upsert()
                        upsert1114 = _t1965
                        _t1966 = logic_pb2.Instruction(upsert=upsert1114)
                        _t1964 = _t1966
                    else:
                        if prediction1112 == 0:
                            _t1968 = self.parse_assign()
                            assign1113 = _t1968
                            _t1969 = logic_pb2.Instruction(assign=assign1113)
                            _t1967 = _t1969
                        else:
                            raise ParseError("Unexpected token in instruction" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                        _t1964 = _t1967
                    _t1961 = _t1964
                _t1958 = _t1961
            _t1955 = _t1958
        result1119 = _t1955
        self.record_span(span_start1118, "Instruction")
        return result1119

    def parse_assign(self) -> logic_pb2.Assign:
        span_start1123 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("assign")
        _t1970 = self.parse_relation_id()
        relation_id1120 = _t1970
        _t1971 = self.parse_abstraction()
        abstraction1121 = _t1971
        if self.match_lookahead_literal("(", 0):
            _t1973 = self.parse_attrs()
            _t1972 = _t1973
        else:
            _t1972 = None
        attrs1122 = _t1972
        self.consume_literal(")")
        _t1974 = logic_pb2.Assign(name=relation_id1120, body=abstraction1121, attrs=(attrs1122 if attrs1122 is not None else []))
        result1124 = _t1974
        self.record_span(span_start1123, "Assign")
        return result1124

    def parse_upsert(self) -> logic_pb2.Upsert:
        span_start1128 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("upsert")
        _t1975 = self.parse_relation_id()
        relation_id1125 = _t1975
        _t1976 = self.parse_abstraction_with_arity()
        abstraction_with_arity1126 = _t1976
        if self.match_lookahead_literal("(", 0):
            _t1978 = self.parse_attrs()
            _t1977 = _t1978
        else:
            _t1977 = None
        attrs1127 = _t1977
        self.consume_literal(")")
        _t1979 = logic_pb2.Upsert(name=relation_id1125, body=abstraction_with_arity1126[0], attrs=(attrs1127 if attrs1127 is not None else []), value_arity=abstraction_with_arity1126[1])
        result1129 = _t1979
        self.record_span(span_start1128, "Upsert")
        return result1129

    def parse_abstraction_with_arity(self) -> tuple[logic_pb2.Abstraction, int]:
        self.consume_literal("(")
        _t1980 = self.parse_bindings()
        bindings1130 = _t1980
        _t1981 = self.parse_formula()
        formula1131 = _t1981
        self.consume_literal(")")
        _t1982 = logic_pb2.Abstraction(vars=(list(bindings1130[0]) + list(bindings1130[1] if bindings1130[1] is not None else [])), value=formula1131)
        return (_t1982, len(bindings1130[1]),)

    def parse_break(self) -> logic_pb2.Break:
        span_start1135 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("break")
        _t1983 = self.parse_relation_id()
        relation_id1132 = _t1983
        _t1984 = self.parse_abstraction()
        abstraction1133 = _t1984
        if self.match_lookahead_literal("(", 0):
            _t1986 = self.parse_attrs()
            _t1985 = _t1986
        else:
            _t1985 = None
        attrs1134 = _t1985
        self.consume_literal(")")
        _t1987 = logic_pb2.Break(name=relation_id1132, body=abstraction1133, attrs=(attrs1134 if attrs1134 is not None else []))
        result1136 = _t1987
        self.record_span(span_start1135, "Break")
        return result1136

    def parse_monoid_def(self) -> logic_pb2.MonoidDef:
        span_start1141 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("monoid")
        _t1988 = self.parse_monoid()
        monoid1137 = _t1988
        _t1989 = self.parse_relation_id()
        relation_id1138 = _t1989
        _t1990 = self.parse_abstraction_with_arity()
        abstraction_with_arity1139 = _t1990
        if self.match_lookahead_literal("(", 0):
            _t1992 = self.parse_attrs()
            _t1991 = _t1992
        else:
            _t1991 = None
        attrs1140 = _t1991
        self.consume_literal(")")
        _t1993 = logic_pb2.MonoidDef(monoid=monoid1137, name=relation_id1138, body=abstraction_with_arity1139[0], attrs=(attrs1140 if attrs1140 is not None else []), value_arity=abstraction_with_arity1139[1])
        result1142 = _t1993
        self.record_span(span_start1141, "MonoidDef")
        return result1142

    def parse_monoid(self) -> logic_pb2.Monoid:
        span_start1148 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("sum", 1):
                _t1995 = 3
            else:
                if self.match_lookahead_literal("or", 1):
                    _t1996 = 0
                else:
                    if self.match_lookahead_literal("min", 1):
                        _t1997 = 1
                    else:
                        if self.match_lookahead_literal("max", 1):
                            _t1998 = 2
                        else:
                            _t1998 = -1
                        _t1997 = _t1998
                    _t1996 = _t1997
                _t1995 = _t1996
            _t1994 = _t1995
        else:
            _t1994 = -1
        prediction1143 = _t1994
        if prediction1143 == 3:
            _t2000 = self.parse_sum_monoid()
            sum_monoid1147 = _t2000
            _t2001 = logic_pb2.Monoid(sum_monoid=sum_monoid1147)
            _t1999 = _t2001
        else:
            if prediction1143 == 2:
                _t2003 = self.parse_max_monoid()
                max_monoid1146 = _t2003
                _t2004 = logic_pb2.Monoid(max_monoid=max_monoid1146)
                _t2002 = _t2004
            else:
                if prediction1143 == 1:
                    _t2006 = self.parse_min_monoid()
                    min_monoid1145 = _t2006
                    _t2007 = logic_pb2.Monoid(min_monoid=min_monoid1145)
                    _t2005 = _t2007
                else:
                    if prediction1143 == 0:
                        _t2009 = self.parse_or_monoid()
                        or_monoid1144 = _t2009
                        _t2010 = logic_pb2.Monoid(or_monoid=or_monoid1144)
                        _t2008 = _t2010
                    else:
                        raise ParseError("Unexpected token in monoid" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                    _t2005 = _t2008
                _t2002 = _t2005
            _t1999 = _t2002
        result1149 = _t1999
        self.record_span(span_start1148, "Monoid")
        return result1149

    def parse_or_monoid(self) -> logic_pb2.OrMonoid:
        span_start1150 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("or")
        self.consume_literal(")")
        _t2011 = logic_pb2.OrMonoid()
        result1151 = _t2011
        self.record_span(span_start1150, "OrMonoid")
        return result1151

    def parse_min_monoid(self) -> logic_pb2.MinMonoid:
        span_start1153 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("min")
        _t2012 = self.parse_type()
        type1152 = _t2012
        self.consume_literal(")")
        _t2013 = logic_pb2.MinMonoid(type=type1152)
        result1154 = _t2013
        self.record_span(span_start1153, "MinMonoid")
        return result1154

    def parse_max_monoid(self) -> logic_pb2.MaxMonoid:
        span_start1156 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("max")
        _t2014 = self.parse_type()
        type1155 = _t2014
        self.consume_literal(")")
        _t2015 = logic_pb2.MaxMonoid(type=type1155)
        result1157 = _t2015
        self.record_span(span_start1156, "MaxMonoid")
        return result1157

    def parse_sum_monoid(self) -> logic_pb2.SumMonoid:
        span_start1159 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("sum")
        _t2016 = self.parse_type()
        type1158 = _t2016
        self.consume_literal(")")
        _t2017 = logic_pb2.SumMonoid(type=type1158)
        result1160 = _t2017
        self.record_span(span_start1159, "SumMonoid")
        return result1160

    def parse_monus_def(self) -> logic_pb2.MonusDef:
        span_start1165 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("monus")
        _t2018 = self.parse_monoid()
        monoid1161 = _t2018
        _t2019 = self.parse_relation_id()
        relation_id1162 = _t2019
        _t2020 = self.parse_abstraction_with_arity()
        abstraction_with_arity1163 = _t2020
        if self.match_lookahead_literal("(", 0):
            _t2022 = self.parse_attrs()
            _t2021 = _t2022
        else:
            _t2021 = None
        attrs1164 = _t2021
        self.consume_literal(")")
        _t2023 = logic_pb2.MonusDef(monoid=monoid1161, name=relation_id1162, body=abstraction_with_arity1163[0], attrs=(attrs1164 if attrs1164 is not None else []), value_arity=abstraction_with_arity1163[1])
        result1166 = _t2023
        self.record_span(span_start1165, "MonusDef")
        return result1166

    def parse_constraint(self) -> logic_pb2.Constraint:
        span_start1171 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("functional_dependency")
        _t2024 = self.parse_relation_id()
        relation_id1167 = _t2024
        _t2025 = self.parse_abstraction()
        abstraction1168 = _t2025
        _t2026 = self.parse_functional_dependency_keys()
        functional_dependency_keys1169 = _t2026
        _t2027 = self.parse_functional_dependency_values()
        functional_dependency_values1170 = _t2027
        self.consume_literal(")")
        _t2028 = logic_pb2.FunctionalDependency(guard=abstraction1168, keys=functional_dependency_keys1169, values=functional_dependency_values1170)
        _t2029 = logic_pb2.Constraint(name=relation_id1167, functional_dependency=_t2028)
        result1172 = _t2029
        self.record_span(span_start1171, "Constraint")
        return result1172

    def parse_functional_dependency_keys(self) -> Sequence[logic_pb2.Var]:
        self.consume_literal("(")
        self.consume_literal("keys")
        xs1173 = []
        cond1174 = self.match_lookahead_terminal("SYMBOL", 0)
        while cond1174:
            _t2030 = self.parse_var()
            item1175 = _t2030
            xs1173.append(item1175)
            cond1174 = self.match_lookahead_terminal("SYMBOL", 0)
        vars1176 = xs1173
        self.consume_literal(")")
        return vars1176

    def parse_functional_dependency_values(self) -> Sequence[logic_pb2.Var]:
        self.consume_literal("(")
        self.consume_literal("values")
        xs1177 = []
        cond1178 = self.match_lookahead_terminal("SYMBOL", 0)
        while cond1178:
            _t2031 = self.parse_var()
            item1179 = _t2031
            xs1177.append(item1179)
            cond1178 = self.match_lookahead_terminal("SYMBOL", 0)
        vars1180 = xs1177
        self.consume_literal(")")
        return vars1180

    def parse_data(self) -> logic_pb2.Data:
        span_start1186 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("iceberg_data", 1):
                _t2033 = 3
            else:
                if self.match_lookahead_literal("edb", 1):
                    _t2034 = 0
                else:
                    if self.match_lookahead_literal("csv_data", 1):
                        _t2035 = 2
                    else:
                        if self.match_lookahead_literal("betree_relation", 1):
                            _t2036 = 1
                        else:
                            _t2036 = -1
                        _t2035 = _t2036
                    _t2034 = _t2035
                _t2033 = _t2034
            _t2032 = _t2033
        else:
            _t2032 = -1
        prediction1181 = _t2032
        if prediction1181 == 3:
            _t2038 = self.parse_iceberg_data()
            iceberg_data1185 = _t2038
            _t2039 = logic_pb2.Data(iceberg_data=iceberg_data1185)
            _t2037 = _t2039
        else:
            if prediction1181 == 2:
                _t2041 = self.parse_csv_data()
                csv_data1184 = _t2041
                _t2042 = logic_pb2.Data(csv_data=csv_data1184)
                _t2040 = _t2042
            else:
                if prediction1181 == 1:
                    _t2044 = self.parse_betree_relation()
                    betree_relation1183 = _t2044
                    _t2045 = logic_pb2.Data(betree_relation=betree_relation1183)
                    _t2043 = _t2045
                else:
                    if prediction1181 == 0:
                        _t2047 = self.parse_edb()
                        edb1182 = _t2047
                        _t2048 = logic_pb2.Data(edb=edb1182)
                        _t2046 = _t2048
                    else:
                        raise ParseError("Unexpected token in data" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                    _t2043 = _t2046
                _t2040 = _t2043
            _t2037 = _t2040
        result1187 = _t2037
        self.record_span(span_start1186, "Data")
        return result1187

    def parse_edb(self) -> logic_pb2.EDB:
        span_start1191 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("edb")
        _t2049 = self.parse_relation_id()
        relation_id1188 = _t2049
        _t2050 = self.parse_edb_path()
        edb_path1189 = _t2050
        _t2051 = self.parse_edb_types()
        edb_types1190 = _t2051
        self.consume_literal(")")
        _t2052 = logic_pb2.EDB(target_id=relation_id1188, path=edb_path1189, types=edb_types1190)
        result1192 = _t2052
        self.record_span(span_start1191, "EDB")
        return result1192

    def parse_edb_path(self) -> Sequence[str]:
        self.consume_literal("[")
        xs1193 = []
        cond1194 = self.match_lookahead_terminal("STRING", 0)
        while cond1194:
            item1195 = self.consume_terminal("STRING")
            xs1193.append(item1195)
            cond1194 = self.match_lookahead_terminal("STRING", 0)
        strings1196 = xs1193
        self.consume_literal("]")
        return strings1196

    def parse_edb_types(self) -> Sequence[logic_pb2.Type]:
        self.consume_literal("[")
        xs1197 = []
        cond1198 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        while cond1198:
            _t2053 = self.parse_type()
            item1199 = _t2053
            xs1197.append(item1199)
            cond1198 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        types1200 = xs1197
        self.consume_literal("]")
        return types1200

    def parse_betree_relation(self) -> logic_pb2.BeTreeRelation:
        span_start1203 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("betree_relation")
        _t2054 = self.parse_relation_id()
        relation_id1201 = _t2054
        _t2055 = self.parse_betree_info()
        betree_info1202 = _t2055
        self.consume_literal(")")
        _t2056 = logic_pb2.BeTreeRelation(name=relation_id1201, relation_info=betree_info1202)
        result1204 = _t2056
        self.record_span(span_start1203, "BeTreeRelation")
        return result1204

    def parse_betree_info(self) -> logic_pb2.BeTreeInfo:
        span_start1208 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("betree_info")
        _t2057 = self.parse_betree_info_key_types()
        betree_info_key_types1205 = _t2057
        _t2058 = self.parse_betree_info_value_types()
        betree_info_value_types1206 = _t2058
        _t2059 = self.parse_config_dict()
        config_dict1207 = _t2059
        self.consume_literal(")")
        _t2060 = self.construct_betree_info(betree_info_key_types1205, betree_info_value_types1206, config_dict1207)
        result1209 = _t2060
        self.record_span(span_start1208, "BeTreeInfo")
        return result1209

    def parse_betree_info_key_types(self) -> Sequence[logic_pb2.Type]:
        self.consume_literal("(")
        self.consume_literal("key_types")
        xs1210 = []
        cond1211 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        while cond1211:
            _t2061 = self.parse_type()
            item1212 = _t2061
            xs1210.append(item1212)
            cond1211 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        types1213 = xs1210
        self.consume_literal(")")
        return types1213

    def parse_betree_info_value_types(self) -> Sequence[logic_pb2.Type]:
        self.consume_literal("(")
        self.consume_literal("value_types")
        xs1214 = []
        cond1215 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        while cond1215:
            _t2062 = self.parse_type()
            item1216 = _t2062
            xs1214.append(item1216)
            cond1215 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        types1217 = xs1214
        self.consume_literal(")")
        return types1217

    def parse_csv_data(self) -> logic_pb2.CSVData:
        span_start1223 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("csv_data")
        _t2063 = self.parse_csvlocator()
        csvlocator1218 = _t2063
        _t2064 = self.parse_csv_config()
        csv_config1219 = _t2064
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("columns", 1)):
            _t2066 = self.parse_gnf_columns()
            _t2065 = _t2066
        else:
            _t2065 = None
        gnf_columns1220 = _t2065
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("relations", 1)):
            _t2068 = self.parse_target_relations()
            _t2067 = _t2068
        else:
            _t2067 = None
        target_relations1221 = _t2067
        _t2069 = self.parse_csv_asof()
        csv_asof1222 = _t2069
        self.consume_literal(")")
        _t2070 = self.construct_csv_data(csvlocator1218, csv_config1219, gnf_columns1220, target_relations1221, csv_asof1222)
        result1224 = _t2070
        self.record_span(span_start1223, "CSVData")
        return result1224

    def parse_csvlocator(self) -> logic_pb2.CSVLocator:
        span_start1228 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("csv_locator")
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("paths", 1)):
            _t2072 = self.parse_csv_locator_paths()
            _t2071 = _t2072
        else:
            _t2071 = None
        csv_locator_paths1225 = _t2071
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("inline_data", 1)):
            _t2074 = self.parse_csv_locator_inline_data()
            _t2073 = _t2074
        else:
            _t2073 = None
        csv_locator_inline_data1226 = _t2073
        if self.match_lookahead_literal("(", 0):
            _t2076 = self.parse_csv_locator_skip_missing_files()
            _t2075 = _t2076
        else:
            _t2075 = None
        csv_locator_skip_missing_files1227 = _t2075
        self.consume_literal(")")
        _t2077 = logic_pb2.CSVLocator(paths=(csv_locator_paths1225 if csv_locator_paths1225 is not None else []), inline_data=(csv_locator_inline_data1226 if csv_locator_inline_data1226 is not None else "").encode(), skip_missing_files=(csv_locator_skip_missing_files1227 if csv_locator_skip_missing_files1227 is not None else False))
        result1229 = _t2077
        self.record_span(span_start1228, "CSVLocator")
        return result1229

    def parse_csv_locator_paths(self) -> Sequence[str]:
        self.consume_literal("(")
        self.consume_literal("paths")
        xs1230 = []
        cond1231 = self.match_lookahead_terminal("STRING", 0)
        while cond1231:
            item1232 = self.consume_terminal("STRING")
            xs1230.append(item1232)
            cond1231 = self.match_lookahead_terminal("STRING", 0)
        strings1233 = xs1230
        self.consume_literal(")")
        return strings1233

    def parse_csv_locator_inline_data(self) -> str:
        self.consume_literal("(")
        self.consume_literal("inline_data")
        formatted_string1234 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return formatted_string1234

    def parse_csv_locator_skip_missing_files(self) -> bool:
        self.consume_literal("(")
        self.consume_literal("skip_missing_files")
        _t2078 = self.parse_boolean_value()
        boolean_value1235 = _t2078
        self.consume_literal(")")
        return boolean_value1235

    def parse_csv_config(self) -> logic_pb2.CSVConfig:
        span_start1238 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("csv_config")
        _t2079 = self.parse_config_dict()
        config_dict1236 = _t2079
        if self.match_lookahead_literal("(", 0):
            _t2081 = self.parse__storage_integration()
            _t2080 = _t2081
        else:
            _t2080 = None
        _storage_integration1237 = _t2080
        self.consume_literal(")")
        _t2082 = self.construct_csv_config(config_dict1236, _storage_integration1237)
        result1239 = _t2082
        self.record_span(span_start1238, "CSVConfig")
        return result1239

    def parse__storage_integration(self) -> Sequence[tuple[str, logic_pb2.Value]]:
        self.consume_literal("(")
        self.consume_literal("storage_integration")
        _t2083 = self.parse_config_dict()
        config_dict1240 = _t2083
        self.consume_literal(")")
        return config_dict1240

    def parse_gnf_columns(self) -> Sequence[logic_pb2.GNFColumn]:
        self.consume_literal("(")
        self.consume_literal("columns")
        xs1241 = []
        cond1242 = self.match_lookahead_literal("(", 0)
        while cond1242:
            _t2084 = self.parse_gnf_column()
            item1243 = _t2084
            xs1241.append(item1243)
            cond1242 = self.match_lookahead_literal("(", 0)
        gnf_columns1244 = xs1241
        self.consume_literal(")")
        return gnf_columns1244

    def parse_gnf_column(self) -> logic_pb2.GNFColumn:
        span_start1251 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("column")
        _t2085 = self.parse_gnf_column_path()
        gnf_column_path1245 = _t2085
        if (self.match_lookahead_literal(":", 0) or self.match_lookahead_terminal("UINT128", 0)):
            _t2087 = self.parse_relation_id()
            _t2086 = _t2087
        else:
            _t2086 = None
        relation_id1246 = _t2086
        self.consume_literal("[")
        xs1247 = []
        cond1248 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        while cond1248:
            _t2088 = self.parse_type()
            item1249 = _t2088
            xs1247.append(item1249)
            cond1248 = (((((((((((((self.match_lookahead_literal("(", 0) or self.match_lookahead_literal("BOOLEAN", 0)) or self.match_lookahead_literal("DATE", 0)) or self.match_lookahead_literal("DATETIME", 0)) or self.match_lookahead_literal("FLOAT", 0)) or self.match_lookahead_literal("FLOAT32", 0)) or self.match_lookahead_literal("INT", 0)) or self.match_lookahead_literal("INT128", 0)) or self.match_lookahead_literal("INT32", 0)) or self.match_lookahead_literal("MISSING", 0)) or self.match_lookahead_literal("STRING", 0)) or self.match_lookahead_literal("UINT128", 0)) or self.match_lookahead_literal("UINT32", 0)) or self.match_lookahead_literal("UNKNOWN", 0))
        types1250 = xs1247
        self.consume_literal("]")
        self.consume_literal(")")
        _t2089 = logic_pb2.GNFColumn(column_path=gnf_column_path1245, target_id=relation_id1246, types=types1250)
        result1252 = _t2089
        self.record_span(span_start1251, "GNFColumn")
        return result1252

    def parse_gnf_column_path(self) -> Sequence[str]:
        if self.match_lookahead_literal("[", 0):
            _t2090 = 1
        else:
            if self.match_lookahead_terminal("STRING", 0):
                _t2091 = 0
            else:
                _t2091 = -1
            _t2090 = _t2091
        prediction1253 = _t2090
        if prediction1253 == 1:
            self.consume_literal("[")
            xs1255 = []
            cond1256 = self.match_lookahead_terminal("STRING", 0)
            while cond1256:
                item1257 = self.consume_terminal("STRING")
                xs1255.append(item1257)
                cond1256 = self.match_lookahead_terminal("STRING", 0)
            strings1258 = xs1255
            self.consume_literal("]")
            _t2092 = strings1258
        else:
            if prediction1253 == 0:
                string1254 = self.consume_terminal("STRING")
                _t2093 = [string1254]
            else:
                raise ParseError("Unexpected token in gnf_column_path" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2092 = _t2093
        return _t2092

    def parse_target_relations(self) -> logic_pb2.TargetRelations:
        span_start1262 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("relations")
        _t2094 = self.parse_relation_keys()
        relation_keys1259 = _t2094
        _t2095 = self.parse_relation_body()
        relation_body1260 = _t2095
        if self.match_lookahead_literal("(", 0):
            _t2097 = self.parse_load_errors()
            _t2096 = _t2097
        else:
            _t2096 = None
        load_errors1261 = _t2096
        self.consume_literal(")")
        _t2098 = self.construct_relations(relation_keys1259, relation_body1260, load_errors1261)
        result1263 = _t2098
        self.record_span(span_start1262, "TargetRelations")
        return result1263

    def parse_relation_keys(self) -> tuple[Sequence[logic_pb2.NamedColumn], bool]:
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("keys", 1):
                if self.match_lookahead_literal("synthetic", 2):
                    _t2101 = 1
                else:
                    if self.match_lookahead_literal(")", 2):
                        _t2102 = 0
                    else:
                        if self.match_lookahead_literal("(", 2):
                            _t2103 = 0
                        else:
                            _t2103 = -1
                        _t2102 = _t2103
                    _t2101 = _t2102
                _t2100 = _t2101
            else:
                _t2100 = -1
            _t2099 = _t2100
        else:
            _t2099 = -1
        prediction1264 = _t2099
        if prediction1264 == 1:
            self.consume_literal("(")
            self.consume_literal("keys")
            self.consume_literal("synthetic")
            self.consume_literal(")")
            _t2104 = ([], True,)
        else:
            if prediction1264 == 0:
                self.consume_literal("(")
                self.consume_literal("keys")
                xs1265 = []
                cond1266 = self.match_lookahead_literal("(", 0)
                while cond1266:
                    _t2106 = self.parse_named_column()
                    item1267 = _t2106
                    xs1265.append(item1267)
                    cond1266 = self.match_lookahead_literal("(", 0)
                named_columns1268 = xs1265
                self.consume_literal(")")
                _t2105 = (named_columns1268, False,)
            else:
                raise ParseError("Unexpected token in relation_keys" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2104 = _t2105
        return _t2104

    def parse_named_column(self) -> logic_pb2.NamedColumn:
        span_start1271 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("column")
        string1269 = self.consume_terminal("STRING")
        _t2107 = self.parse_type()
        type1270 = _t2107
        self.consume_literal(")")
        _t2108 = logic_pb2.NamedColumn(name=string1269, type=type1270)
        result1272 = _t2108
        self.record_span(span_start1271, "NamedColumn")
        return result1272

    def parse_relation_body(self) -> logic_pb2.TargetRelations:
        span_start1277 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("relation", 1):
                _t2110 = 0
            else:
                if self.match_lookahead_literal("inserts", 1):
                    _t2111 = 1
                else:
                    _t2111 = 0
                _t2110 = _t2111
            _t2109 = _t2110
        else:
            _t2109 = 0
        prediction1273 = _t2109
        if prediction1273 == 1:
            _t2113 = self.parse_cdc_inserts()
            cdc_inserts1275 = _t2113
            _t2114 = self.parse_cdc_deletes()
            cdc_deletes1276 = _t2114
            _t2115 = self.construct_cdc_relations(cdc_inserts1275, cdc_deletes1276)
            _t2112 = _t2115
        else:
            if prediction1273 == 0:
                _t2117 = self.parse_non_cdc_relations()
                non_cdc_relations1274 = _t2117
                _t2118 = self.construct_non_cdc_relations(non_cdc_relations1274)
                _t2116 = _t2118
            else:
                raise ParseError("Unexpected token in relation_body" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2112 = _t2116
        result1278 = _t2112
        self.record_span(span_start1277, "TargetRelations")
        return result1278

    def parse_non_cdc_relations(self) -> Sequence[logic_pb2.TargetRelation]:
        xs1279 = []
        cond1280 = (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("relation", 1))
        while cond1280:
            _t2119 = self.parse_target_relation()
            item1281 = _t2119
            xs1279.append(item1281)
            cond1280 = (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("relation", 1))
        return xs1279

    def parse_target_relation(self) -> logic_pb2.TargetRelation:
        span_start1287 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("relation")
        _t2120 = self.parse_relation_id()
        relation_id1282 = _t2120
        xs1283 = []
        cond1284 = self.match_lookahead_literal("(", 0)
        while cond1284:
            _t2121 = self.parse_named_column()
            item1285 = _t2121
            xs1283.append(item1285)
            cond1284 = self.match_lookahead_literal("(", 0)
        named_columns1286 = xs1283
        self.consume_literal(")")
        _t2122 = logic_pb2.TargetRelation(target_id=relation_id1282, values=named_columns1286)
        result1288 = _t2122
        self.record_span(span_start1287, "TargetRelation")
        return result1288

    def parse_cdc_inserts(self) -> Sequence[logic_pb2.TargetRelation]:
        self.consume_literal("(")
        self.consume_literal("inserts")
        xs1289 = []
        cond1290 = self.match_lookahead_literal("(", 0)
        while cond1290:
            _t2123 = self.parse_target_relation()
            item1291 = _t2123
            xs1289.append(item1291)
            cond1290 = self.match_lookahead_literal("(", 0)
        target_relations1292 = xs1289
        self.consume_literal(")")
        return target_relations1292

    def parse_cdc_deletes(self) -> Sequence[logic_pb2.TargetRelation]:
        self.consume_literal("(")
        self.consume_literal("deletes")
        xs1293 = []
        cond1294 = self.match_lookahead_literal("(", 0)
        while cond1294:
            _t2124 = self.parse_target_relation()
            item1295 = _t2124
            xs1293.append(item1295)
            cond1294 = self.match_lookahead_literal("(", 0)
        target_relations1296 = xs1293
        self.consume_literal(")")
        return target_relations1296

    def parse_load_errors(self) -> logic_pb2.RelationId:
        span_start1298 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("load_errors")
        _t2125 = self.parse_relation_id()
        relation_id1297 = _t2125
        self.consume_literal(")")
        result1299 = relation_id1297
        self.record_span(span_start1298, "RelationId")
        return result1299

    def parse_csv_asof(self) -> str:
        self.consume_literal("(")
        self.consume_literal("asof")
        string1300 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1300

    def parse_iceberg_data(self) -> logic_pb2.IcebergData:
        span_start1308 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("iceberg_data")
        _t2126 = self.parse_iceberg_locator()
        iceberg_locator1301 = _t2126
        _t2127 = self.parse_iceberg_catalog_config()
        iceberg_catalog_config1302 = _t2127
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("columns", 1)):
            _t2129 = self.parse_gnf_columns()
            _t2128 = _t2129
        else:
            _t2128 = None
        gnf_columns1303 = _t2128
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("relations", 1)):
            _t2131 = self.parse_target_relations()
            _t2130 = _t2131
        else:
            _t2130 = None
        target_relations1304 = _t2130
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("from_snapshot", 1)):
            _t2133 = self.parse_iceberg_from_snapshot()
            _t2132 = _t2133
        else:
            _t2132 = None
        iceberg_from_snapshot1305 = _t2132
        if self.match_lookahead_literal("(", 0):
            _t2135 = self.parse_iceberg_to_snapshot()
            _t2134 = _t2135
        else:
            _t2134 = None
        iceberg_to_snapshot1306 = _t2134
        _t2136 = self.parse_boolean_value()
        boolean_value1307 = _t2136
        self.consume_literal(")")
        _t2137 = self.construct_iceberg_data(iceberg_locator1301, iceberg_catalog_config1302, gnf_columns1303, target_relations1304, iceberg_from_snapshot1305, iceberg_to_snapshot1306, boolean_value1307)
        result1309 = _t2137
        self.record_span(span_start1308, "IcebergData")
        return result1309

    def parse_iceberg_locator(self) -> logic_pb2.IcebergLocator:
        span_start1313 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("iceberg_locator")
        _t2138 = self.parse_iceberg_locator_table_name()
        iceberg_locator_table_name1310 = _t2138
        _t2139 = self.parse_iceberg_locator_namespace()
        iceberg_locator_namespace1311 = _t2139
        _t2140 = self.parse_iceberg_locator_warehouse()
        iceberg_locator_warehouse1312 = _t2140
        self.consume_literal(")")
        _t2141 = logic_pb2.IcebergLocator(table_name=iceberg_locator_table_name1310, namespace=iceberg_locator_namespace1311, warehouse=iceberg_locator_warehouse1312)
        result1314 = _t2141
        self.record_span(span_start1313, "IcebergLocator")
        return result1314

    def parse_iceberg_locator_table_name(self) -> str:
        self.consume_literal("(")
        self.consume_literal("table_name")
        string1315 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1315

    def parse_iceberg_locator_namespace(self) -> Sequence[str]:
        self.consume_literal("(")
        self.consume_literal("namespace")
        xs1316 = []
        cond1317 = self.match_lookahead_terminal("STRING", 0)
        while cond1317:
            item1318 = self.consume_terminal("STRING")
            xs1316.append(item1318)
            cond1317 = self.match_lookahead_terminal("STRING", 0)
        strings1319 = xs1316
        self.consume_literal(")")
        return strings1319

    def parse_iceberg_locator_warehouse(self) -> str:
        self.consume_literal("(")
        self.consume_literal("warehouse")
        string1320 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1320

    def parse_iceberg_catalog_config(self) -> logic_pb2.IcebergCatalogConfig:
        span_start1325 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("iceberg_catalog_config")
        _t2142 = self.parse_iceberg_catalog_uri()
        iceberg_catalog_uri1321 = _t2142
        if (self.match_lookahead_literal("(", 0) and self.match_lookahead_literal("scope", 1)):
            _t2144 = self.parse_iceberg_catalog_config_scope()
            _t2143 = _t2144
        else:
            _t2143 = None
        iceberg_catalog_config_scope1322 = _t2143
        _t2145 = self.parse_iceberg_properties()
        iceberg_properties1323 = _t2145
        _t2146 = self.parse_iceberg_auth_properties()
        iceberg_auth_properties1324 = _t2146
        self.consume_literal(")")
        _t2147 = self.construct_iceberg_catalog_config(iceberg_catalog_uri1321, iceberg_catalog_config_scope1322, iceberg_properties1323, iceberg_auth_properties1324)
        result1326 = _t2147
        self.record_span(span_start1325, "IcebergCatalogConfig")
        return result1326

    def parse_iceberg_catalog_uri(self) -> str:
        self.consume_literal("(")
        self.consume_literal("catalog_uri")
        string1327 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1327

    def parse_iceberg_catalog_config_scope(self) -> str:
        self.consume_literal("(")
        self.consume_literal("scope")
        string1328 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1328

    def parse_iceberg_properties(self) -> Sequence[tuple[str, str]]:
        self.consume_literal("(")
        self.consume_literal("properties")
        xs1329 = []
        cond1330 = self.match_lookahead_literal("(", 0)
        while cond1330:
            _t2148 = self.parse_iceberg_property_entry()
            item1331 = _t2148
            xs1329.append(item1331)
            cond1330 = self.match_lookahead_literal("(", 0)
        iceberg_property_entrys1332 = xs1329
        self.consume_literal(")")
        return iceberg_property_entrys1332

    def parse_iceberg_property_entry(self) -> tuple[str, str]:
        self.consume_literal("(")
        self.consume_literal("prop")
        string1333 = self.consume_terminal("STRING")
        string_31334 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return (string1333, string_31334,)

    def parse_iceberg_auth_properties(self) -> Sequence[tuple[str, str]]:
        self.consume_literal("(")
        self.consume_literal("auth_properties")
        xs1335 = []
        cond1336 = self.match_lookahead_literal("(", 0)
        while cond1336:
            _t2149 = self.parse_iceberg_masked_property_entry()
            item1337 = _t2149
            xs1335.append(item1337)
            cond1336 = self.match_lookahead_literal("(", 0)
        iceberg_masked_property_entrys1338 = xs1335
        self.consume_literal(")")
        return iceberg_masked_property_entrys1338

    def parse_iceberg_masked_property_entry(self) -> tuple[str, str]:
        self.consume_literal("(")
        self.consume_literal("prop")
        string1339 = self.consume_terminal("STRING")
        string_31340 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return (string1339, string_31340,)

    def parse_iceberg_from_snapshot(self) -> str:
        self.consume_literal("(")
        self.consume_literal("from_snapshot")
        string1341 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1341

    def parse_iceberg_to_snapshot(self) -> str:
        self.consume_literal("(")
        self.consume_literal("to_snapshot")
        string1342 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1342

    def parse_undefine(self) -> transactions_pb2.Undefine:
        span_start1344 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("undefine")
        _t2150 = self.parse_fragment_id()
        fragment_id1343 = _t2150
        self.consume_literal(")")
        _t2151 = transactions_pb2.Undefine(fragment_id=fragment_id1343)
        result1345 = _t2151
        self.record_span(span_start1344, "Undefine")
        return result1345

    def parse_context(self) -> transactions_pb2.Context:
        span_start1350 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("context")
        xs1346 = []
        cond1347 = (self.match_lookahead_literal(":", 0) or self.match_lookahead_terminal("UINT128", 0))
        while cond1347:
            _t2152 = self.parse_relation_id()
            item1348 = _t2152
            xs1346.append(item1348)
            cond1347 = (self.match_lookahead_literal(":", 0) or self.match_lookahead_terminal("UINT128", 0))
        relation_ids1349 = xs1346
        self.consume_literal(")")
        _t2153 = transactions_pb2.Context(relations=relation_ids1349)
        result1351 = _t2153
        self.record_span(span_start1350, "Context")
        return result1351

    def parse_snapshot(self) -> transactions_pb2.Snapshot:
        span_start1357 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("snapshot")
        _t2154 = self.parse_edb_path()
        edb_path1352 = _t2154
        xs1353 = []
        cond1354 = self.match_lookahead_literal("[", 0)
        while cond1354:
            _t2155 = self.parse_snapshot_mapping()
            item1355 = _t2155
            xs1353.append(item1355)
            cond1354 = self.match_lookahead_literal("[", 0)
        snapshot_mappings1356 = xs1353
        self.consume_literal(")")
        _t2156 = transactions_pb2.Snapshot(prefix=edb_path1352, mappings=snapshot_mappings1356)
        result1358 = _t2156
        self.record_span(span_start1357, "Snapshot")
        return result1358

    def parse_snapshot_mapping(self) -> transactions_pb2.SnapshotMapping:
        span_start1361 = self.span_start()
        _t2157 = self.parse_edb_path()
        edb_path1359 = _t2157
        _t2158 = self.parse_relation_id()
        relation_id1360 = _t2158
        _t2159 = transactions_pb2.SnapshotMapping(destination_path=edb_path1359, source_relation=relation_id1360)
        result1362 = _t2159
        self.record_span(span_start1361, "SnapshotMapping")
        return result1362

    def parse_epoch_reads(self) -> Sequence[transactions_pb2.Read]:
        self.consume_literal("(")
        self.consume_literal("reads")
        xs1363 = []
        cond1364 = self.match_lookahead_literal("(", 0)
        while cond1364:
            _t2160 = self.parse_read()
            item1365 = _t2160
            xs1363.append(item1365)
            cond1364 = self.match_lookahead_literal("(", 0)
        reads1366 = xs1363
        self.consume_literal(")")
        return reads1366

    def parse_read(self) -> transactions_pb2.Read:
        span_start1373 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("what_if", 1):
                _t2162 = 2
            else:
                if self.match_lookahead_literal("output", 1):
                    _t2163 = 1
                else:
                    if self.match_lookahead_literal("export_iceberg", 1):
                        _t2164 = 4
                    else:
                        if self.match_lookahead_literal("export", 1):
                            _t2165 = 4
                        else:
                            if self.match_lookahead_literal("demand", 1):
                                _t2166 = 0
                            else:
                                if self.match_lookahead_literal("abort", 1):
                                    _t2167 = 3
                                else:
                                    _t2167 = -1
                                _t2166 = _t2167
                            _t2165 = _t2166
                        _t2164 = _t2165
                    _t2163 = _t2164
                _t2162 = _t2163
            _t2161 = _t2162
        else:
            _t2161 = -1
        prediction1367 = _t2161
        if prediction1367 == 4:
            _t2169 = self.parse_export()
            export1372 = _t2169
            _t2170 = transactions_pb2.Read(export=export1372)
            _t2168 = _t2170
        else:
            if prediction1367 == 3:
                _t2172 = self.parse_abort()
                abort1371 = _t2172
                _t2173 = transactions_pb2.Read(abort=abort1371)
                _t2171 = _t2173
            else:
                if prediction1367 == 2:
                    _t2175 = self.parse_what_if()
                    what_if1370 = _t2175
                    _t2176 = transactions_pb2.Read(what_if=what_if1370)
                    _t2174 = _t2176
                else:
                    if prediction1367 == 1:
                        _t2178 = self.parse_output()
                        output1369 = _t2178
                        _t2179 = transactions_pb2.Read(output=output1369)
                        _t2177 = _t2179
                    else:
                        if prediction1367 == 0:
                            _t2181 = self.parse_demand()
                            demand1368 = _t2181
                            _t2182 = transactions_pb2.Read(demand=demand1368)
                            _t2180 = _t2182
                        else:
                            raise ParseError("Unexpected token in read" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
                        _t2177 = _t2180
                    _t2174 = _t2177
                _t2171 = _t2174
            _t2168 = _t2171
        result1374 = _t2168
        self.record_span(span_start1373, "Read")
        return result1374

    def parse_demand(self) -> transactions_pb2.Demand:
        span_start1376 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("demand")
        _t2183 = self.parse_relation_id()
        relation_id1375 = _t2183
        self.consume_literal(")")
        _t2184 = transactions_pb2.Demand(relation_id=relation_id1375)
        result1377 = _t2184
        self.record_span(span_start1376, "Demand")
        return result1377

    def parse_output(self) -> transactions_pb2.Output:
        span_start1380 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("output")
        _t2185 = self.parse_name()
        name1378 = _t2185
        _t2186 = self.parse_relation_id()
        relation_id1379 = _t2186
        self.consume_literal(")")
        _t2187 = transactions_pb2.Output(name=name1378, relation_id=relation_id1379)
        result1381 = _t2187
        self.record_span(span_start1380, "Output")
        return result1381

    def parse_what_if(self) -> transactions_pb2.WhatIf:
        span_start1384 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("what_if")
        _t2188 = self.parse_name()
        name1382 = _t2188
        _t2189 = self.parse_epoch()
        epoch1383 = _t2189
        self.consume_literal(")")
        _t2190 = transactions_pb2.WhatIf(branch=name1382, epoch=epoch1383)
        result1385 = _t2190
        self.record_span(span_start1384, "WhatIf")
        return result1385

    def parse_abort(self) -> transactions_pb2.Abort:
        span_start1388 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("abort")
        if (self.match_lookahead_literal(":", 0) and self.match_lookahead_terminal("SYMBOL", 1)):
            _t2192 = self.parse_name()
            _t2191 = _t2192
        else:
            _t2191 = None
        name1386 = _t2191
        _t2193 = self.parse_relation_id()
        relation_id1387 = _t2193
        self.consume_literal(")")
        _t2194 = transactions_pb2.Abort(name=(name1386 if name1386 is not None else "abort"), relation_id=relation_id1387)
        result1389 = _t2194
        self.record_span(span_start1388, "Abort")
        return result1389

    def parse_export(self) -> transactions_pb2.Export:
        span_start1393 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("export_iceberg", 1):
                _t2196 = 1
            else:
                if self.match_lookahead_literal("export", 1):
                    _t2197 = 0
                else:
                    _t2197 = -1
                _t2196 = _t2197
            _t2195 = _t2196
        else:
            _t2195 = -1
        prediction1390 = _t2195
        if prediction1390 == 1:
            self.consume_literal("(")
            self.consume_literal("export_iceberg")
            _t2199 = self.parse_export_iceberg_config()
            export_iceberg_config1392 = _t2199
            self.consume_literal(")")
            _t2200 = transactions_pb2.Export(iceberg_config=export_iceberg_config1392)
            _t2198 = _t2200
        else:
            if prediction1390 == 0:
                self.consume_literal("(")
                self.consume_literal("export")
                _t2202 = self.parse_export_csv_config()
                export_csv_config1391 = _t2202
                self.consume_literal(")")
                _t2203 = transactions_pb2.Export(csv_config=export_csv_config1391)
                _t2201 = _t2203
            else:
                raise ParseError("Unexpected token in export" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2198 = _t2201
        result1394 = _t2198
        self.record_span(span_start1393, "Export")
        return result1394

    def parse_export_csv_config(self) -> transactions_pb2.ExportCSVConfig:
        span_start1402 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("export_csv_config_v2", 1):
                _t2205 = 0
            else:
                if self.match_lookahead_literal("export_csv_config", 1):
                    _t2206 = 1
                else:
                    _t2206 = -1
                _t2205 = _t2206
            _t2204 = _t2205
        else:
            _t2204 = -1
        prediction1395 = _t2204
        if prediction1395 == 1:
            self.consume_literal("(")
            self.consume_literal("export_csv_config")
            _t2208 = self.parse_export_csv_path()
            export_csv_path1399 = _t2208
            _t2209 = self.parse_export_csv_columns_list()
            export_csv_columns_list1400 = _t2209
            _t2210 = self.parse_config_dict()
            config_dict1401 = _t2210
            self.consume_literal(")")
            _t2211 = self.construct_export_csv_config(export_csv_path1399, export_csv_columns_list1400, config_dict1401)
            _t2207 = _t2211
        else:
            if prediction1395 == 0:
                self.consume_literal("(")
                self.consume_literal("export_csv_config_v2")
                _t2213 = self.parse_export_csv_output_location()
                export_csv_output_location1396 = _t2213
                _t2214 = self.parse_export_csv_source()
                export_csv_source1397 = _t2214
                _t2215 = self.parse_csv_config()
                csv_config1398 = _t2215
                self.consume_literal(")")
                _t2216 = self.construct_export_csv_config_with_location(export_csv_output_location1396, export_csv_source1397, csv_config1398)
                _t2212 = _t2216
            else:
                raise ParseError("Unexpected token in export_csv_config" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2207 = _t2212
        result1403 = _t2207
        self.record_span(span_start1402, "ExportCSVConfig")
        return result1403

    def parse_export_csv_output_location(self) -> tuple[str, str]:
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("transaction_output_name", 1):
                _t2218 = 1
            else:
                if self.match_lookahead_literal("path", 1):
                    _t2219 = 0
                else:
                    _t2219 = -1
                _t2218 = _t2219
            _t2217 = _t2218
        else:
            _t2217 = -1
        prediction1404 = _t2217
        if prediction1404 == 1:
            self.consume_literal("(")
            self.consume_literal("transaction_output_name")
            _t2221 = self.parse_name()
            name1406 = _t2221
            self.consume_literal(")")
            _t2220 = ("", name1406,)
        else:
            if prediction1404 == 0:
                self.consume_literal("(")
                self.consume_literal("path")
                string1405 = self.consume_terminal("STRING")
                self.consume_literal(")")
                _t2222 = (string1405, "",)
            else:
                raise ParseError("Unexpected token in export_csv_output_location" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2220 = _t2222
        return _t2220

    def parse_export_csv_source(self) -> transactions_pb2.ExportCSVSource:
        span_start1413 = self.span_start()
        if self.match_lookahead_literal("(", 0):
            if self.match_lookahead_literal("table_def", 1):
                _t2224 = 1
            else:
                if self.match_lookahead_literal("gnf_columns", 1):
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
            self.consume_literal("table_def")
            _t2227 = self.parse_relation_id()
            relation_id1412 = _t2227
            self.consume_literal(")")
            _t2228 = transactions_pb2.ExportCSVSource(table_def=relation_id1412)
            _t2226 = _t2228
        else:
            if prediction1407 == 0:
                self.consume_literal("(")
                self.consume_literal("gnf_columns")
                xs1408 = []
                cond1409 = self.match_lookahead_literal("(", 0)
                while cond1409:
                    _t2230 = self.parse_export_csv_column()
                    item1410 = _t2230
                    xs1408.append(item1410)
                    cond1409 = self.match_lookahead_literal("(", 0)
                export_csv_columns1411 = xs1408
                self.consume_literal(")")
                _t2231 = transactions_pb2.ExportCSVColumns(columns=export_csv_columns1411)
                _t2232 = transactions_pb2.ExportCSVSource(gnf_columns=_t2231)
                _t2229 = _t2232
            else:
                raise ParseError("Unexpected token in export_csv_source" + f": {self.lookahead(0).type}=`{self.lookahead(0).value}`")
            _t2226 = _t2229
        result1414 = _t2226
        self.record_span(span_start1413, "ExportCSVSource")
        return result1414

    def parse_export_csv_column(self) -> transactions_pb2.ExportCSVColumn:
        span_start1417 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("column")
        string1415 = self.consume_terminal("STRING")
        _t2233 = self.parse_relation_id()
        relation_id1416 = _t2233
        self.consume_literal(")")
        _t2234 = transactions_pb2.ExportCSVColumn(column_name=string1415, column_data=relation_id1416)
        result1418 = _t2234
        self.record_span(span_start1417, "ExportCSVColumn")
        return result1418

    def parse_export_csv_path(self) -> str:
        self.consume_literal("(")
        self.consume_literal("path")
        string1419 = self.consume_terminal("STRING")
        self.consume_literal(")")
        return string1419

    def parse_export_csv_columns_list(self) -> Sequence[transactions_pb2.ExportCSVColumn]:
        self.consume_literal("(")
        self.consume_literal("columns")
        xs1420 = []
        cond1421 = self.match_lookahead_literal("(", 0)
        while cond1421:
            _t2235 = self.parse_export_csv_column()
            item1422 = _t2235
            xs1420.append(item1422)
            cond1421 = self.match_lookahead_literal("(", 0)
        export_csv_columns1423 = xs1420
        self.consume_literal(")")
        return export_csv_columns1423

    def parse_export_iceberg_config(self) -> transactions_pb2.ExportIcebergConfig:
        span_start1429 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("export_iceberg_config")
        _t2236 = self.parse_iceberg_locator()
        iceberg_locator1424 = _t2236
        _t2237 = self.parse_iceberg_catalog_config()
        iceberg_catalog_config1425 = _t2237
        _t2238 = self.parse_export_iceberg_table_def()
        export_iceberg_table_def1426 = _t2238
        _t2239 = self.parse_iceberg_table_properties()
        iceberg_table_properties1427 = _t2239
        if self.match_lookahead_literal("{", 0):
            _t2241 = self.parse_config_dict()
            _t2240 = _t2241
        else:
            _t2240 = None
        config_dict1428 = _t2240
        self.consume_literal(")")
        _t2242 = self.construct_export_iceberg_config_full(iceberg_locator1424, iceberg_catalog_config1425, export_iceberg_table_def1426, iceberg_table_properties1427, config_dict1428)
        result1430 = _t2242
        self.record_span(span_start1429, "ExportIcebergConfig")
        return result1430

    def parse_export_iceberg_table_def(self) -> logic_pb2.RelationId:
        span_start1432 = self.span_start()
        self.consume_literal("(")
        self.consume_literal("table_def")
        _t2243 = self.parse_relation_id()
        relation_id1431 = _t2243
        self.consume_literal(")")
        result1433 = relation_id1431
        self.record_span(span_start1432, "RelationId")
        return result1433

    def parse_iceberg_table_properties(self) -> Sequence[tuple[str, str]]:
        self.consume_literal("(")
        self.consume_literal("table_properties")
        xs1434 = []
        cond1435 = self.match_lookahead_literal("(", 0)
        while cond1435:
            _t2244 = self.parse_iceberg_property_entry()
            item1436 = _t2244
            xs1434.append(item1436)
            cond1435 = self.match_lookahead_literal("(", 0)
        iceberg_property_entrys1437 = xs1434
        self.consume_literal(")")
        return iceberg_property_entrys1437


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
