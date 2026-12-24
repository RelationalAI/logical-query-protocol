"""
Auto-generated pretty printer.

Generated from protobuf specifications.
Do not modify this file! If you need to modify the pretty printer, edit the generator code
in `meta/` or edit the protobuf specification in `proto/v1`.


Command: python -m meta.cli ../proto/relationalai/lqp/v1/fragments.proto ../proto/relationalai/lqp/v1/logic.proto ../proto/relationalai/lqp/v1/transactions.proto --grammar src/meta/grammar.y --printer python
"""

from io import StringIO
from collections.abc import Sequence
import sys

if sys.version_info >= (3, 11):
    from typing import Any, IO, Never
else:
    from typing import Any, IO, NoReturn as Never

from lqp.proto.v1 import logic_pb2, fragments_pb2, transactions_pb2


class ParseError(Exception):
    pass


class PrettyPrinter:
    """Pretty printer for protobuf messages."""

    def __init__(self, io: IO[str] | None = None, max_width: int = 92, print_symbolic_relation_ids: bool = True):
        self.io = io if io is not None else StringIO()
        self.indent_stack: list[int] = [0]
        self.column = 0
        self.at_line_start = True
        self.separator = '\n'
        self.max_width = max_width
        self._computing: set[int] = set()
        self._memo: dict[int, str] = {}
        self._memo_refs: list[Any] = []
        self.print_symbolic_relation_ids = print_symbolic_relation_ids
        self._debug_info: dict[tuple[int, int], str] = {}

    @property
    def indent_level(self) -> int:
        """Current indentation column."""
        return self.indent_stack[-1] if self.indent_stack else 0

    def write(self, s: str) -> None:
        """Write a string to the output, with indentation at line start."""
        if self.separator == '\n' and self.at_line_start and s.strip():
            spaces = self.indent_level
            self.io.write(' ' * spaces)
            self.column = spaces
            self.at_line_start = False
        self.io.write(s)
        if '\n' in s:
            self.column = len(s) - s.rfind('\n') - 1
        else:
            self.column += len(s)

    def newline(self) -> None:
        """Write separator (newline or space depending on mode)."""
        self.io.write(self.separator)
        if self.separator == '\n':
            self.at_line_start = True
            self.column = 0

    def indent(self) -> None:
        """Push current column as new indentation level (no-op in flat mode)."""
        if self.separator == '\n':
            self.indent_stack.append(self.column)

    def indent_sexp(self) -> None:
        """Push parent indent + 2 for sexp body indentation (no-op in flat mode)."""
        if self.separator == '\n':
            self.indent_stack.append(self.indent_level + 2)

    def dedent(self) -> None:
        """Pop indentation level (no-op in flat mode)."""
        if self.separator == '\n':
            if len(self.indent_stack) > 1:
                self.indent_stack.pop()

    def _try_flat(self, msg: Any, pretty_fn: Any) -> str | None:
        """Try to render msg flat (space-separated). Return flat string if it fits, else None."""
        msg_id = id(msg)
        if msg_id not in self._memo and msg_id not in self._computing:
            self._computing.add(msg_id)
            saved_io = self.io
            saved_sep = self.separator
            saved_indent = self.indent_stack
            saved_col = self.column
            saved_at_line_start = self.at_line_start
            try:
                self.io = StringIO()
                self.separator = ' '
                self.indent_stack = [0]
                self.column = 0
                self.at_line_start = False
                pretty_fn(msg)
                self._memo[msg_id] = self.io.getvalue()
                self._memo_refs.append(msg)
            finally:
                self.io = saved_io
                self.separator = saved_sep
                self.indent_stack = saved_indent
                self.column = saved_col
                self.at_line_start = saved_at_line_start
                self._computing.discard(msg_id)
        if msg_id in self._memo:
            flat = self._memo[msg_id]
            if self.separator != '\n':
                return flat
            effective_col = self.column if not self.at_line_start else self.indent_level
            if len(flat) + effective_col <= self.max_width:
                return flat
        return None

    def get_output(self) -> str:
        """Get the accumulated output as a string."""
        if isinstance(self.io, StringIO):
            return self.io.getvalue()
        return ""

    def format_decimal(self, msg: logic_pb2.DecimalValue) -> str:
        """Format a DecimalValue as '<digits>.<digits>d<precision>'."""
        int_val: int = (msg.value.high << 64) | msg.value.low
        if msg.value.high & (1 << 63):
            int_val -= (1 << 128)
        sign = ""
        if int_val < 0:
            sign = "-"
            int_val = -int_val
        digits = str(int_val)
        scale = msg.scale
        if scale <= 0:
            decimal_str = digits + "." + "0" * (-scale)
        elif scale >= len(digits):
            decimal_str = "0." + "0" * (scale - len(digits)) + digits
        else:
            decimal_str = digits[:-scale] + "." + digits[-scale:]
        return sign + decimal_str + "d" + str(msg.precision)

    def format_int128(self, msg: logic_pb2.Int128Value) -> str:
        """Format an Int128Value protobuf message as a string with i128 suffix."""
        value = (msg.high << 64) | msg.low
        if msg.high & (1 << 63):
            value -= (1 << 128)
        return str(value) + "i128"

    def format_uint128(self, msg: logic_pb2.UInt128Value) -> str:
        """Format a UInt128Value protobuf message as a hex string."""
        value = (msg.high << 64) | msg.low
        return f"0x{value:x}"

    def fragment_id_to_string(self, msg: fragments_pb2.FragmentId) -> str:
        """Convert FragmentId to string representation."""
        return msg.id.decode('utf-8') if msg.id else ""

    def start_pretty_fragment(self, msg: fragments_pb2.Fragment) -> None:
        """Extract debug info from Fragment for relation ID lookup."""
        debug_info = msg.debug_info
        for rid, name in zip(debug_info.ids, debug_info.orig_names):
            self._debug_info[(rid.id_low, rid.id_high)] = name

    def relation_id_to_string(self, msg: logic_pb2.RelationId) -> str | None:
        """Convert RelationId to string representation using debug info."""
        if not self.print_symbolic_relation_ids:
            return None
        return self._debug_info.get((msg.id_low, msg.id_high), None)

    def relation_id_to_uint128(self, msg: logic_pb2.RelationId) -> logic_pb2.UInt128Value:
        """Convert RelationId to UInt128Value representation."""
        return logic_pb2.UInt128Value(low=msg.id_low, high=msg.id_high)

    @staticmethod
    def format_float32_value(v: float) -> str:
        """Format a float32 value at 32-bit precision (without suffix)."""
        import struct
        # Round-trip through float32 to get the exact 32-bit value,
        # then format with enough precision to distinguish it.
        f32 = struct.unpack('f', struct.pack('f', v))[0]
        # Use repr-style formatting: shortest string that round-trips
        s = f"{f32:.8g}"
        # Ensure it looks like a float (has a decimal point)
        if '.' not in s and 'e' not in s and 'inf' not in s and 'nan' not in s:
            s += '.0'
        return s

    @staticmethod
    def format_float32_literal(v: float) -> str:
        """Format a float32 value as an LQP literal with the f32 suffix."""
        import math
        if math.isinf(v):
            return 'inf32'
        if math.isnan(v):
            return 'nan32'
        return PrettyPrinter.format_float32_value(v) + 'f32'

    def format_string_value(self, s: str) -> str:
        """Format a string value with double quotes for LQP output."""
        escaped = s.replace('\\', '\\\\').replace('"', '\\"').replace('\n', '\\n').replace('\r', '\\r').replace('\t', '\\t')
        return '"' + escaped + '"'

    def write_debug_info(self) -> None:
        """Write accumulated debug info as comments at the end of the output."""
        if not self._debug_info:
            return
        self.io.write('\n;; Debug information\n')
        self.io.write(';; -----------------------\n')
        self.io.write(';; Original names\n')
        for (id_low, id_high), name in sorted(self._debug_info.items(), key=lambda x: x[1]):
            value = (id_high << 64) | id_low
            self.io.write(f';; \t ID `0x{value:x}` -> `{name}`\n')

    # --- Helper functions ---

    def deconstruct_relation_keys(self, msg: logic_pb2.TargetRelations) -> tuple[Sequence[logic_pb2.NamedColumn], bool]:
        return (msg.keys, msg.synthetic_key,)

    def deconstruct_load_errors_optional(self, msg: logic_pb2.TargetRelations) -> logic_pb2.RelationId | None:
        if msg.HasField("load_errors"):
            assert msg.load_errors is not None
            return msg.load_errors
        else:
            _t1900 = None
        return None

    def deconstruct_csv_data_columns_optional(self, msg: logic_pb2.CSVData) -> Sequence[logic_pb2.GNFColumn] | None:
        if msg.HasField("relations"):
            return None
        else:
            _t1901 = None
        return msg.columns

    def deconstruct_csv_data_relations_optional(self, msg: logic_pb2.CSVData) -> logic_pb2.TargetRelations | None:
        if msg.HasField("relations"):
            assert msg.relations is not None
            return msg.relations
        else:
            _t1902 = None
        return None

    def deconstruct_export_csv_output_location(self, msg: transactions_pb2.ExportCSVConfig) -> tuple[str, str]:
        return (msg.path, msg.transaction_output_name,)

    def _make_value_int32(self, v: int) -> logic_pb2.Value:
        _t1903 = logic_pb2.Value(int32_value=v)
        return _t1903

    def _make_value_int64(self, v: int) -> logic_pb2.Value:
        _t1904 = logic_pb2.Value(int_value=v)
        return _t1904

    def _make_value_float64(self, v: float) -> logic_pb2.Value:
        _t1905 = logic_pb2.Value(float_value=v)
        return _t1905

    def _make_value_string(self, v: str) -> logic_pb2.Value:
        _t1906 = logic_pb2.Value(string_value=v)
        return _t1906

    def _make_value_boolean(self, v: bool) -> logic_pb2.Value:
        _t1907 = logic_pb2.Value(boolean_value=v)
        return _t1907

    def _make_value_uint128(self, v: logic_pb2.UInt128Value) -> logic_pb2.Value:
        _t1908 = logic_pb2.Value(uint128_value=v)
        return _t1908

    def deconstruct_configure(self, msg: transactions_pb2.Configure) -> list[tuple[str, logic_pb2.Value]]:
        result = []
        if msg.ivm_config.level == transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_AUTO:
            _t1909 = self._make_value_string("auto")
            result.append(("ivm.maintenance_level", _t1909,))
        else:
            if msg.ivm_config.level == transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_ALL:
                _t1910 = self._make_value_string("all")
                result.append(("ivm.maintenance_level", _t1910,))
            else:
                if msg.ivm_config.level == transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_OFF:
                    _t1911 = self._make_value_string("off")
                    result.append(("ivm.maintenance_level", _t1911,))
        _t1912 = self._make_value_int64(msg.semantics_version)
        result.append(("semantics_version", _t1912,))
        for pair in sorted(msg.configuration_values.items()):
            result.append(pair)
        return sorted(result)

    def deconstruct_csv_config(self, msg: logic_pb2.CSVConfig) -> list[tuple[str, logic_pb2.Value]]:
        result = []
        _t1913 = self._make_value_int32(msg.header_row)
        result.append(("csv_header_row", _t1913,))
        _t1914 = self._make_value_int64(msg.skip)
        result.append(("csv_skip", _t1914,))
        if msg.new_line != "":
            _t1915 = self._make_value_string(msg.new_line)
            result.append(("csv_new_line", _t1915,))
        _t1916 = self._make_value_string(msg.delimiter)
        result.append(("csv_delimiter", _t1916,))
        _t1917 = self._make_value_string(msg.quotechar)
        result.append(("csv_quotechar", _t1917,))
        _t1918 = self._make_value_string(msg.escapechar)
        result.append(("csv_escapechar", _t1918,))
        if msg.comment != "":
            _t1919 = self._make_value_string(msg.comment)
            result.append(("csv_comment", _t1919,))
        for missing_string in msg.missing_strings:
            _t1920 = self._make_value_string(missing_string)
            result.append(("csv_missing_strings", _t1920,))
        _t1921 = self._make_value_string(msg.decimal_separator)
        result.append(("csv_decimal_separator", _t1921,))
        _t1922 = self._make_value_string(msg.encoding)
        result.append(("csv_encoding", _t1922,))
        _t1923 = self._make_value_string(msg.compression)
        result.append(("csv_compression", _t1923,))
        if msg.partition_size_mb != 0:
            _t1924 = self._make_value_int64(msg.partition_size_mb)
            result.append(("csv_partition_size_mb", _t1924,))
        return sorted(result)

    def deconstruct_csv_storage_integration_optional(self, msg: logic_pb2.CSVConfig) -> Sequence[tuple[str, logic_pb2.Value]] | None:
        if not msg.HasField("storage_integration"):
            return None
        else:
            _t1925 = None
        assert msg.storage_integration is not None
        si = msg.storage_integration
        result = []
        if si.provider != "":
            _t1926 = self._make_value_string(si.provider)
            result.append(("provider", _t1926,))
        if si.azure_sas_token != "":
            _t1927 = self._make_value_string("***")
            result.append(("azure_sas_token", _t1927,))
        if si.s3_region != "":
            _t1928 = self._make_value_string(si.s3_region)
            result.append(("s3_region", _t1928,))
        if si.s3_access_key_id != "":
            _t1929 = self._make_value_string("***")
            result.append(("s3_access_key_id", _t1929,))
        if si.s3_secret_access_key != "":
            _t1930 = self._make_value_string("***")
            result.append(("s3_secret_access_key", _t1930,))
        return sorted(result)

    def deconstruct_betree_info_config(self, msg: logic_pb2.BeTreeInfo) -> list[tuple[str, logic_pb2.Value]]:
        result = []
        _t1931 = self._make_value_float64(msg.storage_config.epsilon)
        result.append(("betree_config_epsilon", _t1931,))
        _t1932 = self._make_value_int64(msg.storage_config.max_pivots)
        result.append(("betree_config_max_pivots", _t1932,))
        _t1933 = self._make_value_int64(msg.storage_config.max_deltas)
        result.append(("betree_config_max_deltas", _t1933,))
        _t1934 = self._make_value_int64(msg.storage_config.max_leaf)
        result.append(("betree_config_max_leaf", _t1934,))
        if msg.relation_locator.HasField("root_pageid"):
            if msg.relation_locator.root_pageid is not None:
                assert msg.relation_locator.root_pageid is not None
                _t1935 = self._make_value_uint128(msg.relation_locator.root_pageid)
                result.append(("betree_locator_root_pageid", _t1935,))
        if msg.relation_locator.HasField("inline_data"):
            if msg.relation_locator.inline_data is not None:
                assert msg.relation_locator.inline_data is not None
                _t1936 = self._make_value_string(msg.relation_locator.inline_data.decode('utf-8'))
                result.append(("betree_locator_inline_data", _t1936,))
        _t1937 = self._make_value_int64(msg.relation_locator.element_count)
        result.append(("betree_locator_element_count", _t1937,))
        _t1938 = self._make_value_int64(msg.relation_locator.tree_height)
        result.append(("betree_locator_tree_height", _t1938,))
        return sorted(result)

    def deconstruct_export_csv_config(self, msg: transactions_pb2.ExportCSVConfig) -> list[tuple[str, logic_pb2.Value]]:
        result = []
        if msg.partition_size is not None:
            assert msg.partition_size is not None
            _t1939 = self._make_value_int64(msg.partition_size)
            result.append(("partition_size", _t1939,))
        if msg.compression is not None:
            assert msg.compression is not None
            _t1940 = self._make_value_string(msg.compression)
            result.append(("compression", _t1940,))
        if msg.syntax_header_row is not None:
            assert msg.syntax_header_row is not None
            _t1941 = self._make_value_boolean(msg.syntax_header_row)
            result.append(("syntax_header_row", _t1941,))
        if msg.syntax_missing_string is not None:
            assert msg.syntax_missing_string is not None
            _t1942 = self._make_value_string(msg.syntax_missing_string)
            result.append(("syntax_missing_string", _t1942,))
        if msg.syntax_delim is not None:
            assert msg.syntax_delim is not None
            _t1943 = self._make_value_string(msg.syntax_delim)
            result.append(("syntax_delim", _t1943,))
        if msg.syntax_quotechar is not None:
            assert msg.syntax_quotechar is not None
            _t1944 = self._make_value_string(msg.syntax_quotechar)
            result.append(("syntax_quotechar", _t1944,))
        if msg.syntax_escapechar is not None:
            assert msg.syntax_escapechar is not None
            _t1945 = self._make_value_string(msg.syntax_escapechar)
            result.append(("syntax_escapechar", _t1945,))
        return sorted(result)

    def mask_secret_value(self, pair: tuple[str, str]) -> str:
        return "***"

    def deconstruct_iceberg_catalog_config_scope_optional(self, msg: logic_pb2.IcebergCatalogConfig) -> str | None:
        assert msg.scope is not None
        if msg.scope != "":
            assert msg.scope is not None
            return msg.scope
        else:
            _t1946 = None
        return None

    def deconstruct_iceberg_data_columns_optional(self, msg: logic_pb2.IcebergData) -> Sequence[logic_pb2.GNFColumn] | None:
        if msg.HasField("relations"):
            return None
        else:
            _t1947 = None
        return msg.columns

    def deconstruct_iceberg_data_relations_optional(self, msg: logic_pb2.IcebergData) -> logic_pb2.TargetRelations | None:
        if msg.HasField("relations"):
            assert msg.relations is not None
            return msg.relations
        else:
            _t1948 = None
        return None

    def deconstruct_iceberg_data_from_snapshot_optional(self, msg: logic_pb2.IcebergData) -> str | None:
        assert msg.from_snapshot is not None
        if msg.from_snapshot != "":
            assert msg.from_snapshot is not None
            return msg.from_snapshot
        else:
            _t1949 = None
        return None

    def deconstruct_iceberg_data_to_snapshot_optional(self, msg: logic_pb2.IcebergData) -> str | None:
        assert msg.to_snapshot is not None
        if msg.to_snapshot != "":
            assert msg.to_snapshot is not None
            return msg.to_snapshot
        else:
            _t1950 = None
        return None

    def deconstruct_export_iceberg_config_optional(self, msg: transactions_pb2.ExportIcebergConfig) -> Sequence[tuple[str, logic_pb2.Value]] | None:
        result = []
        assert msg.prefix is not None
        if msg.prefix != "":
            assert msg.prefix is not None
            _t1951 = self._make_value_string(msg.prefix)
            result.append(("prefix", _t1951,))
        assert msg.target_file_size_bytes is not None
        if msg.target_file_size_bytes != 0:
            assert msg.target_file_size_bytes is not None
            _t1952 = self._make_value_int64(msg.target_file_size_bytes)
            result.append(("target_file_size_bytes", _t1952,))
        if msg.compression != "":
            _t1953 = self._make_value_string(msg.compression)
            result.append(("compression", _t1953,))
        if len(result) == 0:
            return None
        else:
            _t1954 = None
        return sorted(result)

    def deconstruct_relation_id_string(self, msg: logic_pb2.RelationId) -> str:
        name = self.relation_id_to_string(msg)
        assert name is not None
        return name

    def deconstruct_relation_id_uint128(self, msg: logic_pb2.RelationId) -> logic_pb2.UInt128Value | None:
        name = self.relation_id_to_string(msg)
        if name is None:
            return self.relation_id_to_uint128(msg)
        else:
            _t1955 = None
        return None

    def deconstruct_bindings(self, abs: logic_pb2.Abstraction) -> tuple[Sequence[logic_pb2.Binding], Sequence[logic_pb2.Binding]]:
        n = len(abs.vars)
        return (abs.vars[0:n], [],)

    def deconstruct_bindings_with_arity(self, abs: logic_pb2.Abstraction, value_arity: int) -> tuple[Sequence[logic_pb2.Binding], Sequence[logic_pb2.Binding]]:
        n = len(abs.vars)
        key_end = (n - value_arity)
        return (abs.vars[0:key_end], abs.vars[key_end:n],)

    # --- Pretty-print methods ---

    def pretty_transaction(self, msg: transactions_pb2.Transaction):
        flat879 = self._try_flat(msg, self.pretty_transaction)
        if flat879 is not None:
            assert flat879 is not None
            self.write(flat879)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("configure"):
                _t1740 = _dollar_dollar.configure
            else:
                _t1740 = None
            if _dollar_dollar.HasField("sync"):
                _t1741 = _dollar_dollar.sync
            else:
                _t1741 = None
            fields870 = (_t1740, _t1741, _dollar_dollar.epochs,)
            assert fields870 is not None
            unwrapped_fields871 = fields870
            self.write("(transaction")
            self.indent_sexp()
            field872 = unwrapped_fields871[0]
            if field872 is not None:
                self.newline()
                assert field872 is not None
                opt_val873 = field872
                self.pretty_configure(opt_val873)
            field874 = unwrapped_fields871[1]
            if field874 is not None:
                self.newline()
                assert field874 is not None
                opt_val875 = field874
                self.pretty_sync(opt_val875)
            field876 = unwrapped_fields871[2]
            if not len(field876) == 0:
                self.newline()
                for i878, elem877 in enumerate(field876):
                    if (i878 > 0):
                        self.newline()
                    self.pretty_epoch(elem877)
            self.dedent()
            self.write(")")

    def pretty_configure(self, msg: transactions_pb2.Configure):
        flat882 = self._try_flat(msg, self.pretty_configure)
        if flat882 is not None:
            assert flat882 is not None
            self.write(flat882)
            return None
        else:
            _dollar_dollar = msg
            _t1742 = self.deconstruct_configure(_dollar_dollar)
            fields880 = _t1742
            assert fields880 is not None
            unwrapped_fields881 = fields880
            self.write("(configure")
            self.indent_sexp()
            self.newline()
            self.pretty_config_dict(unwrapped_fields881)
            self.dedent()
            self.write(")")

    def pretty_config_dict(self, msg: Sequence[tuple[str, logic_pb2.Value]]):
        flat886 = self._try_flat(msg, self.pretty_config_dict)
        if flat886 is not None:
            assert flat886 is not None
            self.write(flat886)
            return None
        else:
            fields883 = msg
            self.write("{")
            self.indent()
            if not len(fields883) == 0:
                self.newline()
                for i885, elem884 in enumerate(fields883):
                    if (i885 > 0):
                        self.newline()
                    self.pretty_config_key_value(elem884)
            self.dedent()
            self.write("}")

    def pretty_config_key_value(self, msg: tuple[str, logic_pb2.Value]):
        flat891 = self._try_flat(msg, self.pretty_config_key_value)
        if flat891 is not None:
            assert flat891 is not None
            self.write(flat891)
            return None
        else:
            _dollar_dollar = msg
            fields887 = (_dollar_dollar[0], _dollar_dollar[1],)
            assert fields887 is not None
            unwrapped_fields888 = fields887
            self.write(":")
            field889 = unwrapped_fields888[0]
            self.write(field889)
            self.write(" ")
            field890 = unwrapped_fields888[1]
            self.pretty_raw_value(field890)

    def pretty_raw_value(self, msg: logic_pb2.Value):
        flat917 = self._try_flat(msg, self.pretty_raw_value)
        if flat917 is not None:
            assert flat917 is not None
            self.write(flat917)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("date_value"):
                _t1743 = _dollar_dollar.date_value
            else:
                _t1743 = None
            deconstruct_result915 = _t1743
            if deconstruct_result915 is not None:
                assert deconstruct_result915 is not None
                unwrapped916 = deconstruct_result915
                self.pretty_raw_date(unwrapped916)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("datetime_value"):
                    _t1744 = _dollar_dollar.datetime_value
                else:
                    _t1744 = None
                deconstruct_result913 = _t1744
                if deconstruct_result913 is not None:
                    assert deconstruct_result913 is not None
                    unwrapped914 = deconstruct_result913
                    self.pretty_raw_datetime(unwrapped914)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("string_value"):
                        _t1745 = _dollar_dollar.string_value
                    else:
                        _t1745 = None
                    deconstruct_result911 = _t1745
                    if deconstruct_result911 is not None:
                        assert deconstruct_result911 is not None
                        unwrapped912 = deconstruct_result911
                        self.write(self.format_string_value(unwrapped912))
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("int32_value"):
                            _t1746 = _dollar_dollar.int32_value
                        else:
                            _t1746 = None
                        deconstruct_result909 = _t1746
                        if deconstruct_result909 is not None:
                            assert deconstruct_result909 is not None
                            unwrapped910 = deconstruct_result909
                            self.write((str(unwrapped910) + 'i32'))
                        else:
                            _dollar_dollar = msg
                            if _dollar_dollar.HasField("int_value"):
                                _t1747 = _dollar_dollar.int_value
                            else:
                                _t1747 = None
                            deconstruct_result907 = _t1747
                            if deconstruct_result907 is not None:
                                assert deconstruct_result907 is not None
                                unwrapped908 = deconstruct_result907
                                self.write(str(unwrapped908))
                            else:
                                _dollar_dollar = msg
                                if _dollar_dollar.HasField("float32_value"):
                                    _t1748 = _dollar_dollar.float32_value
                                else:
                                    _t1748 = None
                                deconstruct_result905 = _t1748
                                if deconstruct_result905 is not None:
                                    assert deconstruct_result905 is not None
                                    unwrapped906 = deconstruct_result905
                                    self.write(self.format_float32_literal(unwrapped906))
                                else:
                                    _dollar_dollar = msg
                                    if _dollar_dollar.HasField("float_value"):
                                        _t1749 = _dollar_dollar.float_value
                                    else:
                                        _t1749 = None
                                    deconstruct_result903 = _t1749
                                    if deconstruct_result903 is not None:
                                        assert deconstruct_result903 is not None
                                        unwrapped904 = deconstruct_result903
                                        self.write(str(unwrapped904))
                                    else:
                                        _dollar_dollar = msg
                                        if _dollar_dollar.HasField("uint32_value"):
                                            _t1750 = _dollar_dollar.uint32_value
                                        else:
                                            _t1750 = None
                                        deconstruct_result901 = _t1750
                                        if deconstruct_result901 is not None:
                                            assert deconstruct_result901 is not None
                                            unwrapped902 = deconstruct_result901
                                            self.write((str(unwrapped902) + 'u32'))
                                        else:
                                            _dollar_dollar = msg
                                            if _dollar_dollar.HasField("uint128_value"):
                                                _t1751 = _dollar_dollar.uint128_value
                                            else:
                                                _t1751 = None
                                            deconstruct_result899 = _t1751
                                            if deconstruct_result899 is not None:
                                                assert deconstruct_result899 is not None
                                                unwrapped900 = deconstruct_result899
                                                self.write(self.format_uint128(unwrapped900))
                                            else:
                                                _dollar_dollar = msg
                                                if _dollar_dollar.HasField("int128_value"):
                                                    _t1752 = _dollar_dollar.int128_value
                                                else:
                                                    _t1752 = None
                                                deconstruct_result897 = _t1752
                                                if deconstruct_result897 is not None:
                                                    assert deconstruct_result897 is not None
                                                    unwrapped898 = deconstruct_result897
                                                    self.write(self.format_int128(unwrapped898))
                                                else:
                                                    _dollar_dollar = msg
                                                    if _dollar_dollar.HasField("decimal_value"):
                                                        _t1753 = _dollar_dollar.decimal_value
                                                    else:
                                                        _t1753 = None
                                                    deconstruct_result895 = _t1753
                                                    if deconstruct_result895 is not None:
                                                        assert deconstruct_result895 is not None
                                                        unwrapped896 = deconstruct_result895
                                                        self.write(self.format_decimal(unwrapped896))
                                                    else:
                                                        _dollar_dollar = msg
                                                        if _dollar_dollar.HasField("boolean_value"):
                                                            _t1754 = _dollar_dollar.boolean_value
                                                        else:
                                                            _t1754 = None
                                                        deconstruct_result893 = _t1754
                                                        if deconstruct_result893 is not None:
                                                            assert deconstruct_result893 is not None
                                                            unwrapped894 = deconstruct_result893
                                                            self.pretty_boolean_value(unwrapped894)
                                                        else:
                                                            fields892 = msg
                                                            self.write("missing")

    def pretty_raw_date(self, msg: logic_pb2.DateValue):
        flat923 = self._try_flat(msg, self.pretty_raw_date)
        if flat923 is not None:
            assert flat923 is not None
            self.write(flat923)
            return None
        else:
            _dollar_dollar = msg
            fields918 = (int(_dollar_dollar.year), int(_dollar_dollar.month), int(_dollar_dollar.day),)
            assert fields918 is not None
            unwrapped_fields919 = fields918
            self.write("(date")
            self.indent_sexp()
            self.newline()
            field920 = unwrapped_fields919[0]
            self.write(str(field920))
            self.newline()
            field921 = unwrapped_fields919[1]
            self.write(str(field921))
            self.newline()
            field922 = unwrapped_fields919[2]
            self.write(str(field922))
            self.dedent()
            self.write(")")

    def pretty_raw_datetime(self, msg: logic_pb2.DateTimeValue):
        flat934 = self._try_flat(msg, self.pretty_raw_datetime)
        if flat934 is not None:
            assert flat934 is not None
            self.write(flat934)
            return None
        else:
            _dollar_dollar = msg
            fields924 = (int(_dollar_dollar.year), int(_dollar_dollar.month), int(_dollar_dollar.day), int(_dollar_dollar.hour), int(_dollar_dollar.minute), int(_dollar_dollar.second), int(_dollar_dollar.microsecond),)
            assert fields924 is not None
            unwrapped_fields925 = fields924
            self.write("(datetime")
            self.indent_sexp()
            self.newline()
            field926 = unwrapped_fields925[0]
            self.write(str(field926))
            self.newline()
            field927 = unwrapped_fields925[1]
            self.write(str(field927))
            self.newline()
            field928 = unwrapped_fields925[2]
            self.write(str(field928))
            self.newline()
            field929 = unwrapped_fields925[3]
            self.write(str(field929))
            self.newline()
            field930 = unwrapped_fields925[4]
            self.write(str(field930))
            self.newline()
            field931 = unwrapped_fields925[5]
            self.write(str(field931))
            field932 = unwrapped_fields925[6]
            if field932 is not None:
                self.newline()
                assert field932 is not None
                opt_val933 = field932
                self.write(str(opt_val933))
            self.dedent()
            self.write(")")

    def pretty_boolean_value(self, msg: bool):
        _dollar_dollar = msg
        if _dollar_dollar:
            _t1755 = ()
        else:
            _t1755 = None
        deconstruct_result937 = _t1755
        if deconstruct_result937 is not None:
            assert deconstruct_result937 is not None
            unwrapped938 = deconstruct_result937
            self.write("true")
        else:
            _dollar_dollar = msg
            if not _dollar_dollar:
                _t1756 = ()
            else:
                _t1756 = None
            deconstruct_result935 = _t1756
            if deconstruct_result935 is not None:
                assert deconstruct_result935 is not None
                unwrapped936 = deconstruct_result935
                self.write("false")
            else:
                raise ParseError("No matching rule for boolean_value")

    def pretty_sync(self, msg: transactions_pb2.Sync):
        flat943 = self._try_flat(msg, self.pretty_sync)
        if flat943 is not None:
            assert flat943 is not None
            self.write(flat943)
            return None
        else:
            _dollar_dollar = msg
            fields939 = _dollar_dollar.fragments
            assert fields939 is not None
            unwrapped_fields940 = fields939
            self.write("(sync")
            self.indent_sexp()
            if not len(unwrapped_fields940) == 0:
                self.newline()
                for i942, elem941 in enumerate(unwrapped_fields940):
                    if (i942 > 0):
                        self.newline()
                    self.pretty_fragment_id(elem941)
            self.dedent()
            self.write(")")

    def pretty_fragment_id(self, msg: fragments_pb2.FragmentId):
        flat946 = self._try_flat(msg, self.pretty_fragment_id)
        if flat946 is not None:
            assert flat946 is not None
            self.write(flat946)
            return None
        else:
            _dollar_dollar = msg
            fields944 = self.fragment_id_to_string(_dollar_dollar)
            assert fields944 is not None
            unwrapped_fields945 = fields944
            self.write(":")
            self.write(unwrapped_fields945)

    def pretty_epoch(self, msg: transactions_pb2.Epoch):
        flat953 = self._try_flat(msg, self.pretty_epoch)
        if flat953 is not None:
            assert flat953 is not None
            self.write(flat953)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.writes) == 0:
                _t1757 = _dollar_dollar.writes
            else:
                _t1757 = None
            if not len(_dollar_dollar.reads) == 0:
                _t1758 = _dollar_dollar.reads
            else:
                _t1758 = None
            fields947 = (_t1757, _t1758,)
            assert fields947 is not None
            unwrapped_fields948 = fields947
            self.write("(epoch")
            self.indent_sexp()
            field949 = unwrapped_fields948[0]
            if field949 is not None:
                self.newline()
                assert field949 is not None
                opt_val950 = field949
                self.pretty_epoch_writes(opt_val950)
            field951 = unwrapped_fields948[1]
            if field951 is not None:
                self.newline()
                assert field951 is not None
                opt_val952 = field951
                self.pretty_epoch_reads(opt_val952)
            self.dedent()
            self.write(")")

    def pretty_epoch_writes(self, msg: Sequence[transactions_pb2.Write]):
        flat957 = self._try_flat(msg, self.pretty_epoch_writes)
        if flat957 is not None:
            assert flat957 is not None
            self.write(flat957)
            return None
        else:
            fields954 = msg
            self.write("(writes")
            self.indent_sexp()
            if not len(fields954) == 0:
                self.newline()
                for i956, elem955 in enumerate(fields954):
                    if (i956 > 0):
                        self.newline()
                    self.pretty_write(elem955)
            self.dedent()
            self.write(")")

    def pretty_write(self, msg: transactions_pb2.Write):
        flat966 = self._try_flat(msg, self.pretty_write)
        if flat966 is not None:
            assert flat966 is not None
            self.write(flat966)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("define"):
                _t1759 = _dollar_dollar.define
            else:
                _t1759 = None
            deconstruct_result964 = _t1759
            if deconstruct_result964 is not None:
                assert deconstruct_result964 is not None
                unwrapped965 = deconstruct_result964
                self.pretty_define(unwrapped965)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("undefine"):
                    _t1760 = _dollar_dollar.undefine
                else:
                    _t1760 = None
                deconstruct_result962 = _t1760
                if deconstruct_result962 is not None:
                    assert deconstruct_result962 is not None
                    unwrapped963 = deconstruct_result962
                    self.pretty_undefine(unwrapped963)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("context"):
                        _t1761 = _dollar_dollar.context
                    else:
                        _t1761 = None
                    deconstruct_result960 = _t1761
                    if deconstruct_result960 is not None:
                        assert deconstruct_result960 is not None
                        unwrapped961 = deconstruct_result960
                        self.pretty_context(unwrapped961)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("snapshot"):
                            _t1762 = _dollar_dollar.snapshot
                        else:
                            _t1762 = None
                        deconstruct_result958 = _t1762
                        if deconstruct_result958 is not None:
                            assert deconstruct_result958 is not None
                            unwrapped959 = deconstruct_result958
                            self.pretty_snapshot(unwrapped959)
                        else:
                            raise ParseError("No matching rule for write")

    def pretty_define(self, msg: transactions_pb2.Define):
        flat969 = self._try_flat(msg, self.pretty_define)
        if flat969 is not None:
            assert flat969 is not None
            self.write(flat969)
            return None
        else:
            _dollar_dollar = msg
            fields967 = _dollar_dollar.fragment
            assert fields967 is not None
            unwrapped_fields968 = fields967
            self.write("(define")
            self.indent_sexp()
            self.newline()
            self.pretty_fragment(unwrapped_fields968)
            self.dedent()
            self.write(")")

    def pretty_fragment(self, msg: fragments_pb2.Fragment):
        flat976 = self._try_flat(msg, self.pretty_fragment)
        if flat976 is not None:
            assert flat976 is not None
            self.write(flat976)
            return None
        else:
            _dollar_dollar = msg
            self.start_pretty_fragment(_dollar_dollar)
            fields970 = (_dollar_dollar.id, _dollar_dollar.declarations,)
            assert fields970 is not None
            unwrapped_fields971 = fields970
            self.write("(fragment")
            self.indent_sexp()
            self.newline()
            field972 = unwrapped_fields971[0]
            self.pretty_new_fragment_id(field972)
            field973 = unwrapped_fields971[1]
            if not len(field973) == 0:
                self.newline()
                for i975, elem974 in enumerate(field973):
                    if (i975 > 0):
                        self.newline()
                    self.pretty_declaration(elem974)
            self.dedent()
            self.write(")")

    def pretty_new_fragment_id(self, msg: fragments_pb2.FragmentId):
        flat978 = self._try_flat(msg, self.pretty_new_fragment_id)
        if flat978 is not None:
            assert flat978 is not None
            self.write(flat978)
            return None
        else:
            fields977 = msg
            self.pretty_fragment_id(fields977)

    def pretty_declaration(self, msg: logic_pb2.Declaration):
        flat987 = self._try_flat(msg, self.pretty_declaration)
        if flat987 is not None:
            assert flat987 is not None
            self.write(flat987)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("def"):
                _t1763 = getattr(_dollar_dollar, 'def')
            else:
                _t1763 = None
            deconstruct_result985 = _t1763
            if deconstruct_result985 is not None:
                assert deconstruct_result985 is not None
                unwrapped986 = deconstruct_result985
                self.pretty_def(unwrapped986)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("algorithm"):
                    _t1764 = _dollar_dollar.algorithm
                else:
                    _t1764 = None
                deconstruct_result983 = _t1764
                if deconstruct_result983 is not None:
                    assert deconstruct_result983 is not None
                    unwrapped984 = deconstruct_result983
                    self.pretty_algorithm(unwrapped984)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("constraint"):
                        _t1765 = _dollar_dollar.constraint
                    else:
                        _t1765 = None
                    deconstruct_result981 = _t1765
                    if deconstruct_result981 is not None:
                        assert deconstruct_result981 is not None
                        unwrapped982 = deconstruct_result981
                        self.pretty_constraint(unwrapped982)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("data"):
                            _t1766 = _dollar_dollar.data
                        else:
                            _t1766 = None
                        deconstruct_result979 = _t1766
                        if deconstruct_result979 is not None:
                            assert deconstruct_result979 is not None
                            unwrapped980 = deconstruct_result979
                            self.pretty_data(unwrapped980)
                        else:
                            raise ParseError("No matching rule for declaration")

    def pretty_def(self, msg: logic_pb2.Def):
        flat994 = self._try_flat(msg, self.pretty_def)
        if flat994 is not None:
            assert flat994 is not None
            self.write(flat994)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1767 = _dollar_dollar.attrs
            else:
                _t1767 = None
            fields988 = (_dollar_dollar.name, _dollar_dollar.body, _t1767,)
            assert fields988 is not None
            unwrapped_fields989 = fields988
            self.write("(def")
            self.indent_sexp()
            self.newline()
            field990 = unwrapped_fields989[0]
            self.pretty_relation_id(field990)
            self.newline()
            field991 = unwrapped_fields989[1]
            self.pretty_abstraction(field991)
            field992 = unwrapped_fields989[2]
            if field992 is not None:
                self.newline()
                assert field992 is not None
                opt_val993 = field992
                self.pretty_attrs(opt_val993)
            self.dedent()
            self.write(")")

    def pretty_relation_id(self, msg: logic_pb2.RelationId):
        flat999 = self._try_flat(msg, self.pretty_relation_id)
        if flat999 is not None:
            assert flat999 is not None
            self.write(flat999)
            return None
        else:
            _dollar_dollar = msg
            if self.relation_id_to_string(_dollar_dollar) is not None:
                _t1769 = self.deconstruct_relation_id_string(_dollar_dollar)
                _t1768 = _t1769
            else:
                _t1768 = None
            deconstruct_result997 = _t1768
            if deconstruct_result997 is not None:
                assert deconstruct_result997 is not None
                unwrapped998 = deconstruct_result997
                self.write(":")
                self.write(unwrapped998)
            else:
                _dollar_dollar = msg
                _t1770 = self.deconstruct_relation_id_uint128(_dollar_dollar)
                deconstruct_result995 = _t1770
                if deconstruct_result995 is not None:
                    assert deconstruct_result995 is not None
                    unwrapped996 = deconstruct_result995
                    self.write(self.format_uint128(unwrapped996))
                else:
                    raise ParseError("No matching rule for relation_id")

    def pretty_abstraction(self, msg: logic_pb2.Abstraction):
        flat1004 = self._try_flat(msg, self.pretty_abstraction)
        if flat1004 is not None:
            assert flat1004 is not None
            self.write(flat1004)
            return None
        else:
            _dollar_dollar = msg
            _t1771 = self.deconstruct_bindings(_dollar_dollar)
            fields1000 = (_t1771, _dollar_dollar.value,)
            assert fields1000 is not None
            unwrapped_fields1001 = fields1000
            self.write("(")
            self.indent()
            field1002 = unwrapped_fields1001[0]
            self.pretty_bindings(field1002)
            self.newline()
            field1003 = unwrapped_fields1001[1]
            self.pretty_formula(field1003)
            self.dedent()
            self.write(")")

    def pretty_bindings(self, msg: tuple[Sequence[logic_pb2.Binding], Sequence[logic_pb2.Binding]]):
        flat1012 = self._try_flat(msg, self.pretty_bindings)
        if flat1012 is not None:
            assert flat1012 is not None
            self.write(flat1012)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar[1]) == 0:
                _t1772 = _dollar_dollar[1]
            else:
                _t1772 = None
            fields1005 = (_dollar_dollar[0], _t1772,)
            assert fields1005 is not None
            unwrapped_fields1006 = fields1005
            self.write("[")
            self.indent()
            field1007 = unwrapped_fields1006[0]
            for i1009, elem1008 in enumerate(field1007):
                if (i1009 > 0):
                    self.newline()
                self.pretty_binding(elem1008)
            field1010 = unwrapped_fields1006[1]
            if field1010 is not None:
                self.newline()
                assert field1010 is not None
                opt_val1011 = field1010
                self.pretty_value_bindings(opt_val1011)
            self.dedent()
            self.write("]")

    def pretty_binding(self, msg: logic_pb2.Binding):
        flat1017 = self._try_flat(msg, self.pretty_binding)
        if flat1017 is not None:
            assert flat1017 is not None
            self.write(flat1017)
            return None
        else:
            _dollar_dollar = msg
            fields1013 = (_dollar_dollar.var.name, _dollar_dollar.type,)
            assert fields1013 is not None
            unwrapped_fields1014 = fields1013
            field1015 = unwrapped_fields1014[0]
            self.write(field1015)
            self.write("::")
            field1016 = unwrapped_fields1014[1]
            self.pretty_type(field1016)

    def pretty_type(self, msg: logic_pb2.Type):
        flat1048 = self._try_flat(msg, self.pretty_type)
        if flat1048 is not None:
            assert flat1048 is not None
            self.write(flat1048)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("unspecified_type"):
                _t1773 = _dollar_dollar.unspecified_type
            else:
                _t1773 = None
            deconstruct_result1046 = _t1773
            if deconstruct_result1046 is not None:
                assert deconstruct_result1046 is not None
                unwrapped1047 = deconstruct_result1046
                self.pretty_unspecified_type(unwrapped1047)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("string_type"):
                    _t1774 = _dollar_dollar.string_type
                else:
                    _t1774 = None
                deconstruct_result1044 = _t1774
                if deconstruct_result1044 is not None:
                    assert deconstruct_result1044 is not None
                    unwrapped1045 = deconstruct_result1044
                    self.pretty_string_type(unwrapped1045)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("int_type"):
                        _t1775 = _dollar_dollar.int_type
                    else:
                        _t1775 = None
                    deconstruct_result1042 = _t1775
                    if deconstruct_result1042 is not None:
                        assert deconstruct_result1042 is not None
                        unwrapped1043 = deconstruct_result1042
                        self.pretty_int_type(unwrapped1043)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("float_type"):
                            _t1776 = _dollar_dollar.float_type
                        else:
                            _t1776 = None
                        deconstruct_result1040 = _t1776
                        if deconstruct_result1040 is not None:
                            assert deconstruct_result1040 is not None
                            unwrapped1041 = deconstruct_result1040
                            self.pretty_float_type(unwrapped1041)
                        else:
                            _dollar_dollar = msg
                            if _dollar_dollar.HasField("uint128_type"):
                                _t1777 = _dollar_dollar.uint128_type
                            else:
                                _t1777 = None
                            deconstruct_result1038 = _t1777
                            if deconstruct_result1038 is not None:
                                assert deconstruct_result1038 is not None
                                unwrapped1039 = deconstruct_result1038
                                self.pretty_uint128_type(unwrapped1039)
                            else:
                                _dollar_dollar = msg
                                if _dollar_dollar.HasField("int128_type"):
                                    _t1778 = _dollar_dollar.int128_type
                                else:
                                    _t1778 = None
                                deconstruct_result1036 = _t1778
                                if deconstruct_result1036 is not None:
                                    assert deconstruct_result1036 is not None
                                    unwrapped1037 = deconstruct_result1036
                                    self.pretty_int128_type(unwrapped1037)
                                else:
                                    _dollar_dollar = msg
                                    if _dollar_dollar.HasField("date_type"):
                                        _t1779 = _dollar_dollar.date_type
                                    else:
                                        _t1779 = None
                                    deconstruct_result1034 = _t1779
                                    if deconstruct_result1034 is not None:
                                        assert deconstruct_result1034 is not None
                                        unwrapped1035 = deconstruct_result1034
                                        self.pretty_date_type(unwrapped1035)
                                    else:
                                        _dollar_dollar = msg
                                        if _dollar_dollar.HasField("datetime_type"):
                                            _t1780 = _dollar_dollar.datetime_type
                                        else:
                                            _t1780 = None
                                        deconstruct_result1032 = _t1780
                                        if deconstruct_result1032 is not None:
                                            assert deconstruct_result1032 is not None
                                            unwrapped1033 = deconstruct_result1032
                                            self.pretty_datetime_type(unwrapped1033)
                                        else:
                                            _dollar_dollar = msg
                                            if _dollar_dollar.HasField("missing_type"):
                                                _t1781 = _dollar_dollar.missing_type
                                            else:
                                                _t1781 = None
                                            deconstruct_result1030 = _t1781
                                            if deconstruct_result1030 is not None:
                                                assert deconstruct_result1030 is not None
                                                unwrapped1031 = deconstruct_result1030
                                                self.pretty_missing_type(unwrapped1031)
                                            else:
                                                _dollar_dollar = msg
                                                if _dollar_dollar.HasField("decimal_type"):
                                                    _t1782 = _dollar_dollar.decimal_type
                                                else:
                                                    _t1782 = None
                                                deconstruct_result1028 = _t1782
                                                if deconstruct_result1028 is not None:
                                                    assert deconstruct_result1028 is not None
                                                    unwrapped1029 = deconstruct_result1028
                                                    self.pretty_decimal_type(unwrapped1029)
                                                else:
                                                    _dollar_dollar = msg
                                                    if _dollar_dollar.HasField("boolean_type"):
                                                        _t1783 = _dollar_dollar.boolean_type
                                                    else:
                                                        _t1783 = None
                                                    deconstruct_result1026 = _t1783
                                                    if deconstruct_result1026 is not None:
                                                        assert deconstruct_result1026 is not None
                                                        unwrapped1027 = deconstruct_result1026
                                                        self.pretty_boolean_type(unwrapped1027)
                                                    else:
                                                        _dollar_dollar = msg
                                                        if _dollar_dollar.HasField("int32_type"):
                                                            _t1784 = _dollar_dollar.int32_type
                                                        else:
                                                            _t1784 = None
                                                        deconstruct_result1024 = _t1784
                                                        if deconstruct_result1024 is not None:
                                                            assert deconstruct_result1024 is not None
                                                            unwrapped1025 = deconstruct_result1024
                                                            self.pretty_int32_type(unwrapped1025)
                                                        else:
                                                            _dollar_dollar = msg
                                                            if _dollar_dollar.HasField("float32_type"):
                                                                _t1785 = _dollar_dollar.float32_type
                                                            else:
                                                                _t1785 = None
                                                            deconstruct_result1022 = _t1785
                                                            if deconstruct_result1022 is not None:
                                                                assert deconstruct_result1022 is not None
                                                                unwrapped1023 = deconstruct_result1022
                                                                self.pretty_float32_type(unwrapped1023)
                                                            else:
                                                                _dollar_dollar = msg
                                                                if _dollar_dollar.HasField("uint32_type"):
                                                                    _t1786 = _dollar_dollar.uint32_type
                                                                else:
                                                                    _t1786 = None
                                                                deconstruct_result1020 = _t1786
                                                                if deconstruct_result1020 is not None:
                                                                    assert deconstruct_result1020 is not None
                                                                    unwrapped1021 = deconstruct_result1020
                                                                    self.pretty_uint32_type(unwrapped1021)
                                                                else:
                                                                    _dollar_dollar = msg
                                                                    if _dollar_dollar.HasField("fixed_type"):
                                                                        _t1787 = _dollar_dollar.fixed_type
                                                                    else:
                                                                        _t1787 = None
                                                                    deconstruct_result1018 = _t1787
                                                                    if deconstruct_result1018 is not None:
                                                                        assert deconstruct_result1018 is not None
                                                                        unwrapped1019 = deconstruct_result1018
                                                                        self.pretty_fixed_type(unwrapped1019)
                                                                    else:
                                                                        raise ParseError("No matching rule for type")

    def pretty_unspecified_type(self, msg: logic_pb2.UnspecifiedType):
        fields1049 = msg
        self.write("UNKNOWN")

    def pretty_string_type(self, msg: logic_pb2.StringType):
        fields1050 = msg
        self.write("STRING")

    def pretty_int_type(self, msg: logic_pb2.IntType):
        fields1051 = msg
        self.write("INT")

    def pretty_float_type(self, msg: logic_pb2.FloatType):
        fields1052 = msg
        self.write("FLOAT")

    def pretty_uint128_type(self, msg: logic_pb2.UInt128Type):
        fields1053 = msg
        self.write("UINT128")

    def pretty_int128_type(self, msg: logic_pb2.Int128Type):
        fields1054 = msg
        self.write("INT128")

    def pretty_date_type(self, msg: logic_pb2.DateType):
        fields1055 = msg
        self.write("DATE")

    def pretty_datetime_type(self, msg: logic_pb2.DateTimeType):
        fields1056 = msg
        self.write("DATETIME")

    def pretty_missing_type(self, msg: logic_pb2.MissingType):
        fields1057 = msg
        self.write("MISSING")

    def pretty_decimal_type(self, msg: logic_pb2.DecimalType):
        flat1062 = self._try_flat(msg, self.pretty_decimal_type)
        if flat1062 is not None:
            assert flat1062 is not None
            self.write(flat1062)
            return None
        else:
            _dollar_dollar = msg
            fields1058 = (int(_dollar_dollar.precision), int(_dollar_dollar.scale),)
            assert fields1058 is not None
            unwrapped_fields1059 = fields1058
            self.write("(DECIMAL")
            self.indent_sexp()
            self.newline()
            field1060 = unwrapped_fields1059[0]
            self.write(str(field1060))
            self.newline()
            field1061 = unwrapped_fields1059[1]
            self.write(str(field1061))
            self.dedent()
            self.write(")")

    def pretty_boolean_type(self, msg: logic_pb2.BooleanType):
        fields1063 = msg
        self.write("BOOLEAN")

    def pretty_int32_type(self, msg: logic_pb2.Int32Type):
        fields1064 = msg
        self.write("INT32")

    def pretty_float32_type(self, msg: logic_pb2.Float32Type):
        fields1065 = msg
        self.write("FLOAT32")

    def pretty_uint32_type(self, msg: logic_pb2.UInt32Type):
        fields1066 = msg
        self.write("UINT32")

    def pretty_fixed_type(self, msg: logic_pb2.FixedType):
        flat1069 = self._try_flat(msg, self.pretty_fixed_type)
        if flat1069 is not None:
            assert flat1069 is not None
            self.write(flat1069)
            return None
        else:
            _dollar_dollar = msg
            fields1067 = int(_dollar_dollar.length)
            assert fields1067 is not None
            unwrapped_fields1068 = fields1067
            self.write("(FIXED")
            self.indent_sexp()
            self.newline()
            self.write(str(unwrapped_fields1068))
            self.dedent()
            self.write(")")

    def pretty_value_bindings(self, msg: Sequence[logic_pb2.Binding]):
        flat1073 = self._try_flat(msg, self.pretty_value_bindings)
        if flat1073 is not None:
            assert flat1073 is not None
            self.write(flat1073)
            return None
        else:
            fields1070 = msg
            self.write("|")
            if not len(fields1070) == 0:
                self.write(" ")
                for i1072, elem1071 in enumerate(fields1070):
                    if (i1072 > 0):
                        self.newline()
                    self.pretty_binding(elem1071)

    def pretty_formula(self, msg: logic_pb2.Formula):
        flat1100 = self._try_flat(msg, self.pretty_formula)
        if flat1100 is not None:
            assert flat1100 is not None
            self.write(flat1100)
            return None
        else:
            _dollar_dollar = msg
            if (_dollar_dollar.HasField("conjunction") and len(_dollar_dollar.conjunction.args) == 0):
                _t1788 = _dollar_dollar.conjunction
            else:
                _t1788 = None
            deconstruct_result1098 = _t1788
            if deconstruct_result1098 is not None:
                assert deconstruct_result1098 is not None
                unwrapped1099 = deconstruct_result1098
                self.pretty_true(unwrapped1099)
            else:
                _dollar_dollar = msg
                if (_dollar_dollar.HasField("disjunction") and len(_dollar_dollar.disjunction.args) == 0):
                    _t1789 = _dollar_dollar.disjunction
                else:
                    _t1789 = None
                deconstruct_result1096 = _t1789
                if deconstruct_result1096 is not None:
                    assert deconstruct_result1096 is not None
                    unwrapped1097 = deconstruct_result1096
                    self.pretty_false(unwrapped1097)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("exists"):
                        _t1790 = _dollar_dollar.exists
                    else:
                        _t1790 = None
                    deconstruct_result1094 = _t1790
                    if deconstruct_result1094 is not None:
                        assert deconstruct_result1094 is not None
                        unwrapped1095 = deconstruct_result1094
                        self.pretty_exists(unwrapped1095)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("reduce"):
                            _t1791 = _dollar_dollar.reduce
                        else:
                            _t1791 = None
                        deconstruct_result1092 = _t1791
                        if deconstruct_result1092 is not None:
                            assert deconstruct_result1092 is not None
                            unwrapped1093 = deconstruct_result1092
                            self.pretty_reduce(unwrapped1093)
                        else:
                            _dollar_dollar = msg
                            if (_dollar_dollar.HasField("conjunction") and not len(_dollar_dollar.conjunction.args) == 0):
                                _t1792 = _dollar_dollar.conjunction
                            else:
                                _t1792 = None
                            deconstruct_result1090 = _t1792
                            if deconstruct_result1090 is not None:
                                assert deconstruct_result1090 is not None
                                unwrapped1091 = deconstruct_result1090
                                self.pretty_conjunction(unwrapped1091)
                            else:
                                _dollar_dollar = msg
                                if (_dollar_dollar.HasField("disjunction") and not len(_dollar_dollar.disjunction.args) == 0):
                                    _t1793 = _dollar_dollar.disjunction
                                else:
                                    _t1793 = None
                                deconstruct_result1088 = _t1793
                                if deconstruct_result1088 is not None:
                                    assert deconstruct_result1088 is not None
                                    unwrapped1089 = deconstruct_result1088
                                    self.pretty_disjunction(unwrapped1089)
                                else:
                                    _dollar_dollar = msg
                                    if _dollar_dollar.HasField("not"):
                                        _t1794 = getattr(_dollar_dollar, 'not')
                                    else:
                                        _t1794 = None
                                    deconstruct_result1086 = _t1794
                                    if deconstruct_result1086 is not None:
                                        assert deconstruct_result1086 is not None
                                        unwrapped1087 = deconstruct_result1086
                                        self.pretty_not(unwrapped1087)
                                    else:
                                        _dollar_dollar = msg
                                        if _dollar_dollar.HasField("ffi"):
                                            _t1795 = _dollar_dollar.ffi
                                        else:
                                            _t1795 = None
                                        deconstruct_result1084 = _t1795
                                        if deconstruct_result1084 is not None:
                                            assert deconstruct_result1084 is not None
                                            unwrapped1085 = deconstruct_result1084
                                            self.pretty_ffi(unwrapped1085)
                                        else:
                                            _dollar_dollar = msg
                                            if _dollar_dollar.HasField("atom"):
                                                _t1796 = _dollar_dollar.atom
                                            else:
                                                _t1796 = None
                                            deconstruct_result1082 = _t1796
                                            if deconstruct_result1082 is not None:
                                                assert deconstruct_result1082 is not None
                                                unwrapped1083 = deconstruct_result1082
                                                self.pretty_atom(unwrapped1083)
                                            else:
                                                _dollar_dollar = msg
                                                if _dollar_dollar.HasField("pragma"):
                                                    _t1797 = _dollar_dollar.pragma
                                                else:
                                                    _t1797 = None
                                                deconstruct_result1080 = _t1797
                                                if deconstruct_result1080 is not None:
                                                    assert deconstruct_result1080 is not None
                                                    unwrapped1081 = deconstruct_result1080
                                                    self.pretty_pragma(unwrapped1081)
                                                else:
                                                    _dollar_dollar = msg
                                                    if _dollar_dollar.HasField("primitive"):
                                                        _t1798 = _dollar_dollar.primitive
                                                    else:
                                                        _t1798 = None
                                                    deconstruct_result1078 = _t1798
                                                    if deconstruct_result1078 is not None:
                                                        assert deconstruct_result1078 is not None
                                                        unwrapped1079 = deconstruct_result1078
                                                        self.pretty_primitive(unwrapped1079)
                                                    else:
                                                        _dollar_dollar = msg
                                                        if _dollar_dollar.HasField("rel_atom"):
                                                            _t1799 = _dollar_dollar.rel_atom
                                                        else:
                                                            _t1799 = None
                                                        deconstruct_result1076 = _t1799
                                                        if deconstruct_result1076 is not None:
                                                            assert deconstruct_result1076 is not None
                                                            unwrapped1077 = deconstruct_result1076
                                                            self.pretty_rel_atom(unwrapped1077)
                                                        else:
                                                            _dollar_dollar = msg
                                                            if _dollar_dollar.HasField("cast"):
                                                                _t1800 = _dollar_dollar.cast
                                                            else:
                                                                _t1800 = None
                                                            deconstruct_result1074 = _t1800
                                                            if deconstruct_result1074 is not None:
                                                                assert deconstruct_result1074 is not None
                                                                unwrapped1075 = deconstruct_result1074
                                                                self.pretty_cast(unwrapped1075)
                                                            else:
                                                                raise ParseError("No matching rule for formula")

    def pretty_true(self, msg: logic_pb2.Conjunction):
        fields1101 = msg
        self.write("(true)")

    def pretty_false(self, msg: logic_pb2.Disjunction):
        fields1102 = msg
        self.write("(false)")

    def pretty_exists(self, msg: logic_pb2.Exists):
        flat1107 = self._try_flat(msg, self.pretty_exists)
        if flat1107 is not None:
            assert flat1107 is not None
            self.write(flat1107)
            return None
        else:
            _dollar_dollar = msg
            _t1801 = self.deconstruct_bindings(_dollar_dollar.body)
            fields1103 = (_t1801, _dollar_dollar.body.value,)
            assert fields1103 is not None
            unwrapped_fields1104 = fields1103
            self.write("(exists")
            self.indent_sexp()
            self.newline()
            field1105 = unwrapped_fields1104[0]
            self.pretty_bindings(field1105)
            self.newline()
            field1106 = unwrapped_fields1104[1]
            self.pretty_formula(field1106)
            self.dedent()
            self.write(")")

    def pretty_reduce(self, msg: logic_pb2.Reduce):
        flat1113 = self._try_flat(msg, self.pretty_reduce)
        if flat1113 is not None:
            assert flat1113 is not None
            self.write(flat1113)
            return None
        else:
            _dollar_dollar = msg
            fields1108 = (_dollar_dollar.op, _dollar_dollar.body, _dollar_dollar.terms,)
            assert fields1108 is not None
            unwrapped_fields1109 = fields1108
            self.write("(reduce")
            self.indent_sexp()
            self.newline()
            field1110 = unwrapped_fields1109[0]
            self.pretty_abstraction(field1110)
            self.newline()
            field1111 = unwrapped_fields1109[1]
            self.pretty_abstraction(field1111)
            self.newline()
            field1112 = unwrapped_fields1109[2]
            self.pretty_terms(field1112)
            self.dedent()
            self.write(")")

    def pretty_terms(self, msg: Sequence[logic_pb2.Term]):
        flat1117 = self._try_flat(msg, self.pretty_terms)
        if flat1117 is not None:
            assert flat1117 is not None
            self.write(flat1117)
            return None
        else:
            fields1114 = msg
            self.write("(terms")
            self.indent_sexp()
            if not len(fields1114) == 0:
                self.newline()
                for i1116, elem1115 in enumerate(fields1114):
                    if (i1116 > 0):
                        self.newline()
                    self.pretty_term(elem1115)
            self.dedent()
            self.write(")")

    def pretty_term(self, msg: logic_pb2.Term):
        flat1122 = self._try_flat(msg, self.pretty_term)
        if flat1122 is not None:
            assert flat1122 is not None
            self.write(flat1122)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("var"):
                _t1802 = _dollar_dollar.var
            else:
                _t1802 = None
            deconstruct_result1120 = _t1802
            if deconstruct_result1120 is not None:
                assert deconstruct_result1120 is not None
                unwrapped1121 = deconstruct_result1120
                self.pretty_var(unwrapped1121)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("constant"):
                    _t1803 = _dollar_dollar.constant
                else:
                    _t1803 = None
                deconstruct_result1118 = _t1803
                if deconstruct_result1118 is not None:
                    assert deconstruct_result1118 is not None
                    unwrapped1119 = deconstruct_result1118
                    self.pretty_value(unwrapped1119)
                else:
                    raise ParseError("No matching rule for term")

    def pretty_var(self, msg: logic_pb2.Var):
        flat1125 = self._try_flat(msg, self.pretty_var)
        if flat1125 is not None:
            assert flat1125 is not None
            self.write(flat1125)
            return None
        else:
            _dollar_dollar = msg
            fields1123 = _dollar_dollar.name
            assert fields1123 is not None
            unwrapped_fields1124 = fields1123
            self.write(unwrapped_fields1124)

    def pretty_value(self, msg: logic_pb2.Value):
        flat1151 = self._try_flat(msg, self.pretty_value)
        if flat1151 is not None:
            assert flat1151 is not None
            self.write(flat1151)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("date_value"):
                _t1804 = _dollar_dollar.date_value
            else:
                _t1804 = None
            deconstruct_result1149 = _t1804
            if deconstruct_result1149 is not None:
                assert deconstruct_result1149 is not None
                unwrapped1150 = deconstruct_result1149
                self.pretty_date(unwrapped1150)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("datetime_value"):
                    _t1805 = _dollar_dollar.datetime_value
                else:
                    _t1805 = None
                deconstruct_result1147 = _t1805
                if deconstruct_result1147 is not None:
                    assert deconstruct_result1147 is not None
                    unwrapped1148 = deconstruct_result1147
                    self.pretty_datetime(unwrapped1148)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("string_value"):
                        _t1806 = _dollar_dollar.string_value
                    else:
                        _t1806 = None
                    deconstruct_result1145 = _t1806
                    if deconstruct_result1145 is not None:
                        assert deconstruct_result1145 is not None
                        unwrapped1146 = deconstruct_result1145
                        self.write(self.format_string_value(unwrapped1146))
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("int32_value"):
                            _t1807 = _dollar_dollar.int32_value
                        else:
                            _t1807 = None
                        deconstruct_result1143 = _t1807
                        if deconstruct_result1143 is not None:
                            assert deconstruct_result1143 is not None
                            unwrapped1144 = deconstruct_result1143
                            self.write((str(unwrapped1144) + 'i32'))
                        else:
                            _dollar_dollar = msg
                            if _dollar_dollar.HasField("int_value"):
                                _t1808 = _dollar_dollar.int_value
                            else:
                                _t1808 = None
                            deconstruct_result1141 = _t1808
                            if deconstruct_result1141 is not None:
                                assert deconstruct_result1141 is not None
                                unwrapped1142 = deconstruct_result1141
                                self.write(str(unwrapped1142))
                            else:
                                _dollar_dollar = msg
                                if _dollar_dollar.HasField("float32_value"):
                                    _t1809 = _dollar_dollar.float32_value
                                else:
                                    _t1809 = None
                                deconstruct_result1139 = _t1809
                                if deconstruct_result1139 is not None:
                                    assert deconstruct_result1139 is not None
                                    unwrapped1140 = deconstruct_result1139
                                    self.write(self.format_float32_literal(unwrapped1140))
                                else:
                                    _dollar_dollar = msg
                                    if _dollar_dollar.HasField("float_value"):
                                        _t1810 = _dollar_dollar.float_value
                                    else:
                                        _t1810 = None
                                    deconstruct_result1137 = _t1810
                                    if deconstruct_result1137 is not None:
                                        assert deconstruct_result1137 is not None
                                        unwrapped1138 = deconstruct_result1137
                                        self.write(str(unwrapped1138))
                                    else:
                                        _dollar_dollar = msg
                                        if _dollar_dollar.HasField("uint32_value"):
                                            _t1811 = _dollar_dollar.uint32_value
                                        else:
                                            _t1811 = None
                                        deconstruct_result1135 = _t1811
                                        if deconstruct_result1135 is not None:
                                            assert deconstruct_result1135 is not None
                                            unwrapped1136 = deconstruct_result1135
                                            self.write((str(unwrapped1136) + 'u32'))
                                        else:
                                            _dollar_dollar = msg
                                            if _dollar_dollar.HasField("uint128_value"):
                                                _t1812 = _dollar_dollar.uint128_value
                                            else:
                                                _t1812 = None
                                            deconstruct_result1133 = _t1812
                                            if deconstruct_result1133 is not None:
                                                assert deconstruct_result1133 is not None
                                                unwrapped1134 = deconstruct_result1133
                                                self.write(self.format_uint128(unwrapped1134))
                                            else:
                                                _dollar_dollar = msg
                                                if _dollar_dollar.HasField("int128_value"):
                                                    _t1813 = _dollar_dollar.int128_value
                                                else:
                                                    _t1813 = None
                                                deconstruct_result1131 = _t1813
                                                if deconstruct_result1131 is not None:
                                                    assert deconstruct_result1131 is not None
                                                    unwrapped1132 = deconstruct_result1131
                                                    self.write(self.format_int128(unwrapped1132))
                                                else:
                                                    _dollar_dollar = msg
                                                    if _dollar_dollar.HasField("decimal_value"):
                                                        _t1814 = _dollar_dollar.decimal_value
                                                    else:
                                                        _t1814 = None
                                                    deconstruct_result1129 = _t1814
                                                    if deconstruct_result1129 is not None:
                                                        assert deconstruct_result1129 is not None
                                                        unwrapped1130 = deconstruct_result1129
                                                        self.write(self.format_decimal(unwrapped1130))
                                                    else:
                                                        _dollar_dollar = msg
                                                        if _dollar_dollar.HasField("boolean_value"):
                                                            _t1815 = _dollar_dollar.boolean_value
                                                        else:
                                                            _t1815 = None
                                                        deconstruct_result1127 = _t1815
                                                        if deconstruct_result1127 is not None:
                                                            assert deconstruct_result1127 is not None
                                                            unwrapped1128 = deconstruct_result1127
                                                            self.pretty_boolean_value(unwrapped1128)
                                                        else:
                                                            fields1126 = msg
                                                            self.write("missing")

    def pretty_date(self, msg: logic_pb2.DateValue):
        flat1157 = self._try_flat(msg, self.pretty_date)
        if flat1157 is not None:
            assert flat1157 is not None
            self.write(flat1157)
            return None
        else:
            _dollar_dollar = msg
            fields1152 = (int(_dollar_dollar.year), int(_dollar_dollar.month), int(_dollar_dollar.day),)
            assert fields1152 is not None
            unwrapped_fields1153 = fields1152
            self.write("(date")
            self.indent_sexp()
            self.newline()
            field1154 = unwrapped_fields1153[0]
            self.write(str(field1154))
            self.newline()
            field1155 = unwrapped_fields1153[1]
            self.write(str(field1155))
            self.newline()
            field1156 = unwrapped_fields1153[2]
            self.write(str(field1156))
            self.dedent()
            self.write(")")

    def pretty_datetime(self, msg: logic_pb2.DateTimeValue):
        flat1168 = self._try_flat(msg, self.pretty_datetime)
        if flat1168 is not None:
            assert flat1168 is not None
            self.write(flat1168)
            return None
        else:
            _dollar_dollar = msg
            fields1158 = (int(_dollar_dollar.year), int(_dollar_dollar.month), int(_dollar_dollar.day), int(_dollar_dollar.hour), int(_dollar_dollar.minute), int(_dollar_dollar.second), int(_dollar_dollar.microsecond),)
            assert fields1158 is not None
            unwrapped_fields1159 = fields1158
            self.write("(datetime")
            self.indent_sexp()
            self.newline()
            field1160 = unwrapped_fields1159[0]
            self.write(str(field1160))
            self.newline()
            field1161 = unwrapped_fields1159[1]
            self.write(str(field1161))
            self.newline()
            field1162 = unwrapped_fields1159[2]
            self.write(str(field1162))
            self.newline()
            field1163 = unwrapped_fields1159[3]
            self.write(str(field1163))
            self.newline()
            field1164 = unwrapped_fields1159[4]
            self.write(str(field1164))
            self.newline()
            field1165 = unwrapped_fields1159[5]
            self.write(str(field1165))
            field1166 = unwrapped_fields1159[6]
            if field1166 is not None:
                self.newline()
                assert field1166 is not None
                opt_val1167 = field1166
                self.write(str(opt_val1167))
            self.dedent()
            self.write(")")

    def pretty_conjunction(self, msg: logic_pb2.Conjunction):
        flat1173 = self._try_flat(msg, self.pretty_conjunction)
        if flat1173 is not None:
            assert flat1173 is not None
            self.write(flat1173)
            return None
        else:
            _dollar_dollar = msg
            fields1169 = _dollar_dollar.args
            assert fields1169 is not None
            unwrapped_fields1170 = fields1169
            self.write("(and")
            self.indent_sexp()
            if not len(unwrapped_fields1170) == 0:
                self.newline()
                for i1172, elem1171 in enumerate(unwrapped_fields1170):
                    if (i1172 > 0):
                        self.newline()
                    self.pretty_formula(elem1171)
            self.dedent()
            self.write(")")

    def pretty_disjunction(self, msg: logic_pb2.Disjunction):
        flat1178 = self._try_flat(msg, self.pretty_disjunction)
        if flat1178 is not None:
            assert flat1178 is not None
            self.write(flat1178)
            return None
        else:
            _dollar_dollar = msg
            fields1174 = _dollar_dollar.args
            assert fields1174 is not None
            unwrapped_fields1175 = fields1174
            self.write("(or")
            self.indent_sexp()
            if not len(unwrapped_fields1175) == 0:
                self.newline()
                for i1177, elem1176 in enumerate(unwrapped_fields1175):
                    if (i1177 > 0):
                        self.newline()
                    self.pretty_formula(elem1176)
            self.dedent()
            self.write(")")

    def pretty_not(self, msg: logic_pb2.Not):
        flat1181 = self._try_flat(msg, self.pretty_not)
        if flat1181 is not None:
            assert flat1181 is not None
            self.write(flat1181)
            return None
        else:
            _dollar_dollar = msg
            fields1179 = _dollar_dollar.arg
            assert fields1179 is not None
            unwrapped_fields1180 = fields1179
            self.write("(not")
            self.indent_sexp()
            self.newline()
            self.pretty_formula(unwrapped_fields1180)
            self.dedent()
            self.write(")")

    def pretty_ffi(self, msg: logic_pb2.FFI):
        flat1187 = self._try_flat(msg, self.pretty_ffi)
        if flat1187 is not None:
            assert flat1187 is not None
            self.write(flat1187)
            return None
        else:
            _dollar_dollar = msg
            fields1182 = (_dollar_dollar.name, _dollar_dollar.args, _dollar_dollar.terms,)
            assert fields1182 is not None
            unwrapped_fields1183 = fields1182
            self.write("(ffi")
            self.indent_sexp()
            self.newline()
            field1184 = unwrapped_fields1183[0]
            self.pretty_name(field1184)
            self.newline()
            field1185 = unwrapped_fields1183[1]
            self.pretty_ffi_args(field1185)
            self.newline()
            field1186 = unwrapped_fields1183[2]
            self.pretty_terms(field1186)
            self.dedent()
            self.write(")")

    def pretty_name(self, msg: str):
        flat1189 = self._try_flat(msg, self.pretty_name)
        if flat1189 is not None:
            assert flat1189 is not None
            self.write(flat1189)
            return None
        else:
            fields1188 = msg
            self.write(":")
            self.write(fields1188)

    def pretty_ffi_args(self, msg: Sequence[logic_pb2.Abstraction]):
        flat1193 = self._try_flat(msg, self.pretty_ffi_args)
        if flat1193 is not None:
            assert flat1193 is not None
            self.write(flat1193)
            return None
        else:
            fields1190 = msg
            self.write("(args")
            self.indent_sexp()
            if not len(fields1190) == 0:
                self.newline()
                for i1192, elem1191 in enumerate(fields1190):
                    if (i1192 > 0):
                        self.newline()
                    self.pretty_abstraction(elem1191)
            self.dedent()
            self.write(")")

    def pretty_atom(self, msg: logic_pb2.Atom):
        flat1200 = self._try_flat(msg, self.pretty_atom)
        if flat1200 is not None:
            assert flat1200 is not None
            self.write(flat1200)
            return None
        else:
            _dollar_dollar = msg
            fields1194 = (_dollar_dollar.name, _dollar_dollar.terms,)
            assert fields1194 is not None
            unwrapped_fields1195 = fields1194
            self.write("(atom")
            self.indent_sexp()
            self.newline()
            field1196 = unwrapped_fields1195[0]
            self.pretty_relation_id(field1196)
            field1197 = unwrapped_fields1195[1]
            if not len(field1197) == 0:
                self.newline()
                for i1199, elem1198 in enumerate(field1197):
                    if (i1199 > 0):
                        self.newline()
                    self.pretty_term(elem1198)
            self.dedent()
            self.write(")")

    def pretty_pragma(self, msg: logic_pb2.Pragma):
        flat1207 = self._try_flat(msg, self.pretty_pragma)
        if flat1207 is not None:
            assert flat1207 is not None
            self.write(flat1207)
            return None
        else:
            _dollar_dollar = msg
            fields1201 = (_dollar_dollar.name, _dollar_dollar.terms,)
            assert fields1201 is not None
            unwrapped_fields1202 = fields1201
            self.write("(pragma")
            self.indent_sexp()
            self.newline()
            field1203 = unwrapped_fields1202[0]
            self.pretty_name(field1203)
            field1204 = unwrapped_fields1202[1]
            if not len(field1204) == 0:
                self.newline()
                for i1206, elem1205 in enumerate(field1204):
                    if (i1206 > 0):
                        self.newline()
                    self.pretty_term(elem1205)
            self.dedent()
            self.write(")")

    def pretty_primitive(self, msg: logic_pb2.Primitive):
        flat1223 = self._try_flat(msg, self.pretty_primitive)
        if flat1223 is not None:
            assert flat1223 is not None
            self.write(flat1223)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_eq":
                _t1816 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
            else:
                _t1816 = None
            guard_result1222 = _t1816
            if guard_result1222 is not None:
                self.pretty_eq(msg)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.name == "rel_primitive_lt_monotype":
                    _t1817 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
                else:
                    _t1817 = None
                guard_result1221 = _t1817
                if guard_result1221 is not None:
                    self.pretty_lt(msg)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.name == "rel_primitive_lt_eq_monotype":
                        _t1818 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
                    else:
                        _t1818 = None
                    guard_result1220 = _t1818
                    if guard_result1220 is not None:
                        self.pretty_lt_eq(msg)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.name == "rel_primitive_gt_monotype":
                            _t1819 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
                        else:
                            _t1819 = None
                        guard_result1219 = _t1819
                        if guard_result1219 is not None:
                            self.pretty_gt(msg)
                        else:
                            _dollar_dollar = msg
                            if _dollar_dollar.name == "rel_primitive_gt_eq_monotype":
                                _t1820 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
                            else:
                                _t1820 = None
                            guard_result1218 = _t1820
                            if guard_result1218 is not None:
                                self.pretty_gt_eq(msg)
                            else:
                                _dollar_dollar = msg
                                if _dollar_dollar.name == "rel_primitive_add_monotype":
                                    _t1821 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
                                else:
                                    _t1821 = None
                                guard_result1217 = _t1821
                                if guard_result1217 is not None:
                                    self.pretty_add(msg)
                                else:
                                    _dollar_dollar = msg
                                    if _dollar_dollar.name == "rel_primitive_subtract_monotype":
                                        _t1822 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
                                    else:
                                        _t1822 = None
                                    guard_result1216 = _t1822
                                    if guard_result1216 is not None:
                                        self.pretty_minus(msg)
                                    else:
                                        _dollar_dollar = msg
                                        if _dollar_dollar.name == "rel_primitive_multiply_monotype":
                                            _t1823 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
                                        else:
                                            _t1823 = None
                                        guard_result1215 = _t1823
                                        if guard_result1215 is not None:
                                            self.pretty_multiply(msg)
                                        else:
                                            _dollar_dollar = msg
                                            if _dollar_dollar.name == "rel_primitive_divide_monotype":
                                                _t1824 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
                                            else:
                                                _t1824 = None
                                            guard_result1214 = _t1824
                                            if guard_result1214 is not None:
                                                self.pretty_divide(msg)
                                            else:
                                                _dollar_dollar = msg
                                                fields1208 = (_dollar_dollar.name, _dollar_dollar.terms,)
                                                assert fields1208 is not None
                                                unwrapped_fields1209 = fields1208
                                                self.write("(primitive")
                                                self.indent_sexp()
                                                self.newline()
                                                field1210 = unwrapped_fields1209[0]
                                                self.pretty_name(field1210)
                                                field1211 = unwrapped_fields1209[1]
                                                if not len(field1211) == 0:
                                                    self.newline()
                                                    for i1213, elem1212 in enumerate(field1211):
                                                        if (i1213 > 0):
                                                            self.newline()
                                                        self.pretty_rel_term(elem1212)
                                                self.dedent()
                                                self.write(")")

    def pretty_eq(self, msg: logic_pb2.Primitive):
        flat1228 = self._try_flat(msg, self.pretty_eq)
        if flat1228 is not None:
            assert flat1228 is not None
            self.write(flat1228)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_eq":
                _t1825 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
            else:
                _t1825 = None
            fields1224 = _t1825
            assert fields1224 is not None
            unwrapped_fields1225 = fields1224
            self.write("(=")
            self.indent_sexp()
            self.newline()
            field1226 = unwrapped_fields1225[0]
            self.pretty_term(field1226)
            self.newline()
            field1227 = unwrapped_fields1225[1]
            self.pretty_term(field1227)
            self.dedent()
            self.write(")")

    def pretty_lt(self, msg: logic_pb2.Primitive):
        flat1233 = self._try_flat(msg, self.pretty_lt)
        if flat1233 is not None:
            assert flat1233 is not None
            self.write(flat1233)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_lt_monotype":
                _t1826 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
            else:
                _t1826 = None
            fields1229 = _t1826
            assert fields1229 is not None
            unwrapped_fields1230 = fields1229
            self.write("(<")
            self.indent_sexp()
            self.newline()
            field1231 = unwrapped_fields1230[0]
            self.pretty_term(field1231)
            self.newline()
            field1232 = unwrapped_fields1230[1]
            self.pretty_term(field1232)
            self.dedent()
            self.write(")")

    def pretty_lt_eq(self, msg: logic_pb2.Primitive):
        flat1238 = self._try_flat(msg, self.pretty_lt_eq)
        if flat1238 is not None:
            assert flat1238 is not None
            self.write(flat1238)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_lt_eq_monotype":
                _t1827 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
            else:
                _t1827 = None
            fields1234 = _t1827
            assert fields1234 is not None
            unwrapped_fields1235 = fields1234
            self.write("(<=")
            self.indent_sexp()
            self.newline()
            field1236 = unwrapped_fields1235[0]
            self.pretty_term(field1236)
            self.newline()
            field1237 = unwrapped_fields1235[1]
            self.pretty_term(field1237)
            self.dedent()
            self.write(")")

    def pretty_gt(self, msg: logic_pb2.Primitive):
        flat1243 = self._try_flat(msg, self.pretty_gt)
        if flat1243 is not None:
            assert flat1243 is not None
            self.write(flat1243)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_gt_monotype":
                _t1828 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
            else:
                _t1828 = None
            fields1239 = _t1828
            assert fields1239 is not None
            unwrapped_fields1240 = fields1239
            self.write("(>")
            self.indent_sexp()
            self.newline()
            field1241 = unwrapped_fields1240[0]
            self.pretty_term(field1241)
            self.newline()
            field1242 = unwrapped_fields1240[1]
            self.pretty_term(field1242)
            self.dedent()
            self.write(")")

    def pretty_gt_eq(self, msg: logic_pb2.Primitive):
        flat1248 = self._try_flat(msg, self.pretty_gt_eq)
        if flat1248 is not None:
            assert flat1248 is not None
            self.write(flat1248)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_gt_eq_monotype":
                _t1829 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
            else:
                _t1829 = None
            fields1244 = _t1829
            assert fields1244 is not None
            unwrapped_fields1245 = fields1244
            self.write("(>=")
            self.indent_sexp()
            self.newline()
            field1246 = unwrapped_fields1245[0]
            self.pretty_term(field1246)
            self.newline()
            field1247 = unwrapped_fields1245[1]
            self.pretty_term(field1247)
            self.dedent()
            self.write(")")

    def pretty_add(self, msg: logic_pb2.Primitive):
        flat1254 = self._try_flat(msg, self.pretty_add)
        if flat1254 is not None:
            assert flat1254 is not None
            self.write(flat1254)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_add_monotype":
                _t1830 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
            else:
                _t1830 = None
            fields1249 = _t1830
            assert fields1249 is not None
            unwrapped_fields1250 = fields1249
            self.write("(+")
            self.indent_sexp()
            self.newline()
            field1251 = unwrapped_fields1250[0]
            self.pretty_term(field1251)
            self.newline()
            field1252 = unwrapped_fields1250[1]
            self.pretty_term(field1252)
            self.newline()
            field1253 = unwrapped_fields1250[2]
            self.pretty_term(field1253)
            self.dedent()
            self.write(")")

    def pretty_minus(self, msg: logic_pb2.Primitive):
        flat1260 = self._try_flat(msg, self.pretty_minus)
        if flat1260 is not None:
            assert flat1260 is not None
            self.write(flat1260)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_subtract_monotype":
                _t1831 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
            else:
                _t1831 = None
            fields1255 = _t1831
            assert fields1255 is not None
            unwrapped_fields1256 = fields1255
            self.write("(-")
            self.indent_sexp()
            self.newline()
            field1257 = unwrapped_fields1256[0]
            self.pretty_term(field1257)
            self.newline()
            field1258 = unwrapped_fields1256[1]
            self.pretty_term(field1258)
            self.newline()
            field1259 = unwrapped_fields1256[2]
            self.pretty_term(field1259)
            self.dedent()
            self.write(")")

    def pretty_multiply(self, msg: logic_pb2.Primitive):
        flat1266 = self._try_flat(msg, self.pretty_multiply)
        if flat1266 is not None:
            assert flat1266 is not None
            self.write(flat1266)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_multiply_monotype":
                _t1832 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
            else:
                _t1832 = None
            fields1261 = _t1832
            assert fields1261 is not None
            unwrapped_fields1262 = fields1261
            self.write("(*")
            self.indent_sexp()
            self.newline()
            field1263 = unwrapped_fields1262[0]
            self.pretty_term(field1263)
            self.newline()
            field1264 = unwrapped_fields1262[1]
            self.pretty_term(field1264)
            self.newline()
            field1265 = unwrapped_fields1262[2]
            self.pretty_term(field1265)
            self.dedent()
            self.write(")")

    def pretty_divide(self, msg: logic_pb2.Primitive):
        flat1272 = self._try_flat(msg, self.pretty_divide)
        if flat1272 is not None:
            assert flat1272 is not None
            self.write(flat1272)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_divide_monotype":
                _t1833 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
            else:
                _t1833 = None
            fields1267 = _t1833
            assert fields1267 is not None
            unwrapped_fields1268 = fields1267
            self.write("(/")
            self.indent_sexp()
            self.newline()
            field1269 = unwrapped_fields1268[0]
            self.pretty_term(field1269)
            self.newline()
            field1270 = unwrapped_fields1268[1]
            self.pretty_term(field1270)
            self.newline()
            field1271 = unwrapped_fields1268[2]
            self.pretty_term(field1271)
            self.dedent()
            self.write(")")

    def pretty_rel_term(self, msg: logic_pb2.RelTerm):
        flat1277 = self._try_flat(msg, self.pretty_rel_term)
        if flat1277 is not None:
            assert flat1277 is not None
            self.write(flat1277)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("specialized_value"):
                _t1834 = _dollar_dollar.specialized_value
            else:
                _t1834 = None
            deconstruct_result1275 = _t1834
            if deconstruct_result1275 is not None:
                assert deconstruct_result1275 is not None
                unwrapped1276 = deconstruct_result1275
                self.pretty_specialized_value(unwrapped1276)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("term"):
                    _t1835 = _dollar_dollar.term
                else:
                    _t1835 = None
                deconstruct_result1273 = _t1835
                if deconstruct_result1273 is not None:
                    assert deconstruct_result1273 is not None
                    unwrapped1274 = deconstruct_result1273
                    self.pretty_term(unwrapped1274)
                else:
                    raise ParseError("No matching rule for rel_term")

    def pretty_specialized_value(self, msg: logic_pb2.Value):
        flat1279 = self._try_flat(msg, self.pretty_specialized_value)
        if flat1279 is not None:
            assert flat1279 is not None
            self.write(flat1279)
            return None
        else:
            fields1278 = msg
            self.write("#")
            self.pretty_raw_value(fields1278)

    def pretty_rel_atom(self, msg: logic_pb2.RelAtom):
        flat1286 = self._try_flat(msg, self.pretty_rel_atom)
        if flat1286 is not None:
            assert flat1286 is not None
            self.write(flat1286)
            return None
        else:
            _dollar_dollar = msg
            fields1280 = (_dollar_dollar.name, _dollar_dollar.terms,)
            assert fields1280 is not None
            unwrapped_fields1281 = fields1280
            self.write("(relatom")
            self.indent_sexp()
            self.newline()
            field1282 = unwrapped_fields1281[0]
            self.pretty_name(field1282)
            field1283 = unwrapped_fields1281[1]
            if not len(field1283) == 0:
                self.newline()
                for i1285, elem1284 in enumerate(field1283):
                    if (i1285 > 0):
                        self.newline()
                    self.pretty_rel_term(elem1284)
            self.dedent()
            self.write(")")

    def pretty_cast(self, msg: logic_pb2.Cast):
        flat1291 = self._try_flat(msg, self.pretty_cast)
        if flat1291 is not None:
            assert flat1291 is not None
            self.write(flat1291)
            return None
        else:
            _dollar_dollar = msg
            fields1287 = (_dollar_dollar.input, _dollar_dollar.result,)
            assert fields1287 is not None
            unwrapped_fields1288 = fields1287
            self.write("(cast")
            self.indent_sexp()
            self.newline()
            field1289 = unwrapped_fields1288[0]
            self.pretty_term(field1289)
            self.newline()
            field1290 = unwrapped_fields1288[1]
            self.pretty_term(field1290)
            self.dedent()
            self.write(")")

    def pretty_attrs(self, msg: Sequence[logic_pb2.Attribute]):
        flat1295 = self._try_flat(msg, self.pretty_attrs)
        if flat1295 is not None:
            assert flat1295 is not None
            self.write(flat1295)
            return None
        else:
            fields1292 = msg
            self.write("(attrs")
            self.indent_sexp()
            if not len(fields1292) == 0:
                self.newline()
                for i1294, elem1293 in enumerate(fields1292):
                    if (i1294 > 0):
                        self.newline()
                    self.pretty_attribute(elem1293)
            self.dedent()
            self.write(")")

    def pretty_attribute(self, msg: logic_pb2.Attribute):
        flat1302 = self._try_flat(msg, self.pretty_attribute)
        if flat1302 is not None:
            assert flat1302 is not None
            self.write(flat1302)
            return None
        else:
            _dollar_dollar = msg
            fields1296 = (_dollar_dollar.name, _dollar_dollar.args,)
            assert fields1296 is not None
            unwrapped_fields1297 = fields1296
            self.write("(attribute")
            self.indent_sexp()
            self.newline()
            field1298 = unwrapped_fields1297[0]
            self.pretty_name(field1298)
            field1299 = unwrapped_fields1297[1]
            if not len(field1299) == 0:
                self.newline()
                for i1301, elem1300 in enumerate(field1299):
                    if (i1301 > 0):
                        self.newline()
                    self.pretty_raw_value(elem1300)
            self.dedent()
            self.write(")")

    def pretty_algorithm(self, msg: logic_pb2.Algorithm):
        flat1311 = self._try_flat(msg, self.pretty_algorithm)
        if flat1311 is not None:
            assert flat1311 is not None
            self.write(flat1311)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1836 = _dollar_dollar.attrs
            else:
                _t1836 = None
            fields1303 = (getattr(_dollar_dollar, 'global'), _dollar_dollar.body, _t1836,)
            assert fields1303 is not None
            unwrapped_fields1304 = fields1303
            self.write("(algorithm")
            self.indent_sexp()
            field1305 = unwrapped_fields1304[0]
            if not len(field1305) == 0:
                self.newline()
                for i1307, elem1306 in enumerate(field1305):
                    if (i1307 > 0):
                        self.newline()
                    self.pretty_relation_id(elem1306)
            self.newline()
            field1308 = unwrapped_fields1304[1]
            self.pretty_script(field1308)
            field1309 = unwrapped_fields1304[2]
            if field1309 is not None:
                self.newline()
                assert field1309 is not None
                opt_val1310 = field1309
                self.pretty_attrs(opt_val1310)
            self.dedent()
            self.write(")")

    def pretty_script(self, msg: logic_pb2.Script):
        flat1316 = self._try_flat(msg, self.pretty_script)
        if flat1316 is not None:
            assert flat1316 is not None
            self.write(flat1316)
            return None
        else:
            _dollar_dollar = msg
            fields1312 = _dollar_dollar.constructs
            assert fields1312 is not None
            unwrapped_fields1313 = fields1312
            self.write("(script")
            self.indent_sexp()
            if not len(unwrapped_fields1313) == 0:
                self.newline()
                for i1315, elem1314 in enumerate(unwrapped_fields1313):
                    if (i1315 > 0):
                        self.newline()
                    self.pretty_construct(elem1314)
            self.dedent()
            self.write(")")

    def pretty_construct(self, msg: logic_pb2.Construct):
        flat1321 = self._try_flat(msg, self.pretty_construct)
        if flat1321 is not None:
            assert flat1321 is not None
            self.write(flat1321)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("loop"):
                _t1837 = _dollar_dollar.loop
            else:
                _t1837 = None
            deconstruct_result1319 = _t1837
            if deconstruct_result1319 is not None:
                assert deconstruct_result1319 is not None
                unwrapped1320 = deconstruct_result1319
                self.pretty_loop(unwrapped1320)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("instruction"):
                    _t1838 = _dollar_dollar.instruction
                else:
                    _t1838 = None
                deconstruct_result1317 = _t1838
                if deconstruct_result1317 is not None:
                    assert deconstruct_result1317 is not None
                    unwrapped1318 = deconstruct_result1317
                    self.pretty_instruction(unwrapped1318)
                else:
                    raise ParseError("No matching rule for construct")

    def pretty_loop(self, msg: logic_pb2.Loop):
        flat1328 = self._try_flat(msg, self.pretty_loop)
        if flat1328 is not None:
            assert flat1328 is not None
            self.write(flat1328)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1839 = _dollar_dollar.attrs
            else:
                _t1839 = None
            fields1322 = (_dollar_dollar.init, _dollar_dollar.body, _t1839,)
            assert fields1322 is not None
            unwrapped_fields1323 = fields1322
            self.write("(loop")
            self.indent_sexp()
            self.newline()
            field1324 = unwrapped_fields1323[0]
            self.pretty_init(field1324)
            self.newline()
            field1325 = unwrapped_fields1323[1]
            self.pretty_script(field1325)
            field1326 = unwrapped_fields1323[2]
            if field1326 is not None:
                self.newline()
                assert field1326 is not None
                opt_val1327 = field1326
                self.pretty_attrs(opt_val1327)
            self.dedent()
            self.write(")")

    def pretty_init(self, msg: Sequence[logic_pb2.Instruction]):
        flat1332 = self._try_flat(msg, self.pretty_init)
        if flat1332 is not None:
            assert flat1332 is not None
            self.write(flat1332)
            return None
        else:
            fields1329 = msg
            self.write("(init")
            self.indent_sexp()
            if not len(fields1329) == 0:
                self.newline()
                for i1331, elem1330 in enumerate(fields1329):
                    if (i1331 > 0):
                        self.newline()
                    self.pretty_instruction(elem1330)
            self.dedent()
            self.write(")")

    def pretty_instruction(self, msg: logic_pb2.Instruction):
        flat1343 = self._try_flat(msg, self.pretty_instruction)
        if flat1343 is not None:
            assert flat1343 is not None
            self.write(flat1343)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("assign"):
                _t1840 = _dollar_dollar.assign
            else:
                _t1840 = None
            deconstruct_result1341 = _t1840
            if deconstruct_result1341 is not None:
                assert deconstruct_result1341 is not None
                unwrapped1342 = deconstruct_result1341
                self.pretty_assign(unwrapped1342)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("upsert"):
                    _t1841 = _dollar_dollar.upsert
                else:
                    _t1841 = None
                deconstruct_result1339 = _t1841
                if deconstruct_result1339 is not None:
                    assert deconstruct_result1339 is not None
                    unwrapped1340 = deconstruct_result1339
                    self.pretty_upsert(unwrapped1340)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("break"):
                        _t1842 = getattr(_dollar_dollar, 'break')
                    else:
                        _t1842 = None
                    deconstruct_result1337 = _t1842
                    if deconstruct_result1337 is not None:
                        assert deconstruct_result1337 is not None
                        unwrapped1338 = deconstruct_result1337
                        self.pretty_break(unwrapped1338)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("monoid_def"):
                            _t1843 = _dollar_dollar.monoid_def
                        else:
                            _t1843 = None
                        deconstruct_result1335 = _t1843
                        if deconstruct_result1335 is not None:
                            assert deconstruct_result1335 is not None
                            unwrapped1336 = deconstruct_result1335
                            self.pretty_monoid_def(unwrapped1336)
                        else:
                            _dollar_dollar = msg
                            if _dollar_dollar.HasField("monus_def"):
                                _t1844 = _dollar_dollar.monus_def
                            else:
                                _t1844 = None
                            deconstruct_result1333 = _t1844
                            if deconstruct_result1333 is not None:
                                assert deconstruct_result1333 is not None
                                unwrapped1334 = deconstruct_result1333
                                self.pretty_monus_def(unwrapped1334)
                            else:
                                raise ParseError("No matching rule for instruction")

    def pretty_assign(self, msg: logic_pb2.Assign):
        flat1350 = self._try_flat(msg, self.pretty_assign)
        if flat1350 is not None:
            assert flat1350 is not None
            self.write(flat1350)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1845 = _dollar_dollar.attrs
            else:
                _t1845 = None
            fields1344 = (_dollar_dollar.name, _dollar_dollar.body, _t1845,)
            assert fields1344 is not None
            unwrapped_fields1345 = fields1344
            self.write("(assign")
            self.indent_sexp()
            self.newline()
            field1346 = unwrapped_fields1345[0]
            self.pretty_relation_id(field1346)
            self.newline()
            field1347 = unwrapped_fields1345[1]
            self.pretty_abstraction(field1347)
            field1348 = unwrapped_fields1345[2]
            if field1348 is not None:
                self.newline()
                assert field1348 is not None
                opt_val1349 = field1348
                self.pretty_attrs(opt_val1349)
            self.dedent()
            self.write(")")

    def pretty_upsert(self, msg: logic_pb2.Upsert):
        flat1357 = self._try_flat(msg, self.pretty_upsert)
        if flat1357 is not None:
            assert flat1357 is not None
            self.write(flat1357)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1846 = _dollar_dollar.attrs
            else:
                _t1846 = None
            fields1351 = (_dollar_dollar.name, (_dollar_dollar.body, _dollar_dollar.value_arity,), _t1846,)
            assert fields1351 is not None
            unwrapped_fields1352 = fields1351
            self.write("(upsert")
            self.indent_sexp()
            self.newline()
            field1353 = unwrapped_fields1352[0]
            self.pretty_relation_id(field1353)
            self.newline()
            field1354 = unwrapped_fields1352[1]
            self.pretty_abstraction_with_arity(field1354)
            field1355 = unwrapped_fields1352[2]
            if field1355 is not None:
                self.newline()
                assert field1355 is not None
                opt_val1356 = field1355
                self.pretty_attrs(opt_val1356)
            self.dedent()
            self.write(")")

    def pretty_abstraction_with_arity(self, msg: tuple[logic_pb2.Abstraction, int]):
        flat1362 = self._try_flat(msg, self.pretty_abstraction_with_arity)
        if flat1362 is not None:
            assert flat1362 is not None
            self.write(flat1362)
            return None
        else:
            _dollar_dollar = msg
            _t1847 = self.deconstruct_bindings_with_arity(_dollar_dollar[0], _dollar_dollar[1])
            fields1358 = (_t1847, _dollar_dollar[0].value,)
            assert fields1358 is not None
            unwrapped_fields1359 = fields1358
            self.write("(")
            self.indent()
            field1360 = unwrapped_fields1359[0]
            self.pretty_bindings(field1360)
            self.newline()
            field1361 = unwrapped_fields1359[1]
            self.pretty_formula(field1361)
            self.dedent()
            self.write(")")

    def pretty_break(self, msg: logic_pb2.Break):
        flat1369 = self._try_flat(msg, self.pretty_break)
        if flat1369 is not None:
            assert flat1369 is not None
            self.write(flat1369)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1848 = _dollar_dollar.attrs
            else:
                _t1848 = None
            fields1363 = (_dollar_dollar.name, _dollar_dollar.body, _t1848,)
            assert fields1363 is not None
            unwrapped_fields1364 = fields1363
            self.write("(break")
            self.indent_sexp()
            self.newline()
            field1365 = unwrapped_fields1364[0]
            self.pretty_relation_id(field1365)
            self.newline()
            field1366 = unwrapped_fields1364[1]
            self.pretty_abstraction(field1366)
            field1367 = unwrapped_fields1364[2]
            if field1367 is not None:
                self.newline()
                assert field1367 is not None
                opt_val1368 = field1367
                self.pretty_attrs(opt_val1368)
            self.dedent()
            self.write(")")

    def pretty_monoid_def(self, msg: logic_pb2.MonoidDef):
        flat1377 = self._try_flat(msg, self.pretty_monoid_def)
        if flat1377 is not None:
            assert flat1377 is not None
            self.write(flat1377)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1849 = _dollar_dollar.attrs
            else:
                _t1849 = None
            fields1370 = (_dollar_dollar.monoid, _dollar_dollar.name, (_dollar_dollar.body, _dollar_dollar.value_arity,), _t1849,)
            assert fields1370 is not None
            unwrapped_fields1371 = fields1370
            self.write("(monoid")
            self.indent_sexp()
            self.newline()
            field1372 = unwrapped_fields1371[0]
            self.pretty_monoid(field1372)
            self.newline()
            field1373 = unwrapped_fields1371[1]
            self.pretty_relation_id(field1373)
            self.newline()
            field1374 = unwrapped_fields1371[2]
            self.pretty_abstraction_with_arity(field1374)
            field1375 = unwrapped_fields1371[3]
            if field1375 is not None:
                self.newline()
                assert field1375 is not None
                opt_val1376 = field1375
                self.pretty_attrs(opt_val1376)
            self.dedent()
            self.write(")")

    def pretty_monoid(self, msg: logic_pb2.Monoid):
        flat1386 = self._try_flat(msg, self.pretty_monoid)
        if flat1386 is not None:
            assert flat1386 is not None
            self.write(flat1386)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("or_monoid"):
                _t1850 = _dollar_dollar.or_monoid
            else:
                _t1850 = None
            deconstruct_result1384 = _t1850
            if deconstruct_result1384 is not None:
                assert deconstruct_result1384 is not None
                unwrapped1385 = deconstruct_result1384
                self.pretty_or_monoid(unwrapped1385)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("min_monoid"):
                    _t1851 = _dollar_dollar.min_monoid
                else:
                    _t1851 = None
                deconstruct_result1382 = _t1851
                if deconstruct_result1382 is not None:
                    assert deconstruct_result1382 is not None
                    unwrapped1383 = deconstruct_result1382
                    self.pretty_min_monoid(unwrapped1383)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("max_monoid"):
                        _t1852 = _dollar_dollar.max_monoid
                    else:
                        _t1852 = None
                    deconstruct_result1380 = _t1852
                    if deconstruct_result1380 is not None:
                        assert deconstruct_result1380 is not None
                        unwrapped1381 = deconstruct_result1380
                        self.pretty_max_monoid(unwrapped1381)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("sum_monoid"):
                            _t1853 = _dollar_dollar.sum_monoid
                        else:
                            _t1853 = None
                        deconstruct_result1378 = _t1853
                        if deconstruct_result1378 is not None:
                            assert deconstruct_result1378 is not None
                            unwrapped1379 = deconstruct_result1378
                            self.pretty_sum_monoid(unwrapped1379)
                        else:
                            raise ParseError("No matching rule for monoid")

    def pretty_or_monoid(self, msg: logic_pb2.OrMonoid):
        fields1387 = msg
        self.write("(or)")

    def pretty_min_monoid(self, msg: logic_pb2.MinMonoid):
        flat1390 = self._try_flat(msg, self.pretty_min_monoid)
        if flat1390 is not None:
            assert flat1390 is not None
            self.write(flat1390)
            return None
        else:
            _dollar_dollar = msg
            fields1388 = _dollar_dollar.type
            assert fields1388 is not None
            unwrapped_fields1389 = fields1388
            self.write("(min")
            self.indent_sexp()
            self.newline()
            self.pretty_type(unwrapped_fields1389)
            self.dedent()
            self.write(")")

    def pretty_max_monoid(self, msg: logic_pb2.MaxMonoid):
        flat1393 = self._try_flat(msg, self.pretty_max_monoid)
        if flat1393 is not None:
            assert flat1393 is not None
            self.write(flat1393)
            return None
        else:
            _dollar_dollar = msg
            fields1391 = _dollar_dollar.type
            assert fields1391 is not None
            unwrapped_fields1392 = fields1391
            self.write("(max")
            self.indent_sexp()
            self.newline()
            self.pretty_type(unwrapped_fields1392)
            self.dedent()
            self.write(")")

    def pretty_sum_monoid(self, msg: logic_pb2.SumMonoid):
        flat1396 = self._try_flat(msg, self.pretty_sum_monoid)
        if flat1396 is not None:
            assert flat1396 is not None
            self.write(flat1396)
            return None
        else:
            _dollar_dollar = msg
            fields1394 = _dollar_dollar.type
            assert fields1394 is not None
            unwrapped_fields1395 = fields1394
            self.write("(sum")
            self.indent_sexp()
            self.newline()
            self.pretty_type(unwrapped_fields1395)
            self.dedent()
            self.write(")")

    def pretty_monus_def(self, msg: logic_pb2.MonusDef):
        flat1404 = self._try_flat(msg, self.pretty_monus_def)
        if flat1404 is not None:
            assert flat1404 is not None
            self.write(flat1404)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1854 = _dollar_dollar.attrs
            else:
                _t1854 = None
            fields1397 = (_dollar_dollar.monoid, _dollar_dollar.name, (_dollar_dollar.body, _dollar_dollar.value_arity,), _t1854,)
            assert fields1397 is not None
            unwrapped_fields1398 = fields1397
            self.write("(monus")
            self.indent_sexp()
            self.newline()
            field1399 = unwrapped_fields1398[0]
            self.pretty_monoid(field1399)
            self.newline()
            field1400 = unwrapped_fields1398[1]
            self.pretty_relation_id(field1400)
            self.newline()
            field1401 = unwrapped_fields1398[2]
            self.pretty_abstraction_with_arity(field1401)
            field1402 = unwrapped_fields1398[3]
            if field1402 is not None:
                self.newline()
                assert field1402 is not None
                opt_val1403 = field1402
                self.pretty_attrs(opt_val1403)
            self.dedent()
            self.write(")")

    def pretty_constraint(self, msg: logic_pb2.Constraint):
        flat1411 = self._try_flat(msg, self.pretty_constraint)
        if flat1411 is not None:
            assert flat1411 is not None
            self.write(flat1411)
            return None
        else:
            _dollar_dollar = msg
            fields1405 = (_dollar_dollar.name, _dollar_dollar.functional_dependency.guard, _dollar_dollar.functional_dependency.keys, _dollar_dollar.functional_dependency.values,)
            assert fields1405 is not None
            unwrapped_fields1406 = fields1405
            self.write("(functional_dependency")
            self.indent_sexp()
            self.newline()
            field1407 = unwrapped_fields1406[0]
            self.pretty_relation_id(field1407)
            self.newline()
            field1408 = unwrapped_fields1406[1]
            self.pretty_abstraction(field1408)
            self.newline()
            field1409 = unwrapped_fields1406[2]
            self.pretty_functional_dependency_keys(field1409)
            self.newline()
            field1410 = unwrapped_fields1406[3]
            self.pretty_functional_dependency_values(field1410)
            self.dedent()
            self.write(")")

    def pretty_functional_dependency_keys(self, msg: Sequence[logic_pb2.Var]):
        flat1415 = self._try_flat(msg, self.pretty_functional_dependency_keys)
        if flat1415 is not None:
            assert flat1415 is not None
            self.write(flat1415)
            return None
        else:
            fields1412 = msg
            self.write("(keys")
            self.indent_sexp()
            if not len(fields1412) == 0:
                self.newline()
                for i1414, elem1413 in enumerate(fields1412):
                    if (i1414 > 0):
                        self.newline()
                    self.pretty_var(elem1413)
            self.dedent()
            self.write(")")

    def pretty_functional_dependency_values(self, msg: Sequence[logic_pb2.Var]):
        flat1419 = self._try_flat(msg, self.pretty_functional_dependency_values)
        if flat1419 is not None:
            assert flat1419 is not None
            self.write(flat1419)
            return None
        else:
            fields1416 = msg
            self.write("(values")
            self.indent_sexp()
            if not len(fields1416) == 0:
                self.newline()
                for i1418, elem1417 in enumerate(fields1416):
                    if (i1418 > 0):
                        self.newline()
                    self.pretty_var(elem1417)
            self.dedent()
            self.write(")")

    def pretty_data(self, msg: logic_pb2.Data):
        flat1428 = self._try_flat(msg, self.pretty_data)
        if flat1428 is not None:
            assert flat1428 is not None
            self.write(flat1428)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("edb"):
                _t1855 = _dollar_dollar.edb
            else:
                _t1855 = None
            deconstruct_result1426 = _t1855
            if deconstruct_result1426 is not None:
                assert deconstruct_result1426 is not None
                unwrapped1427 = deconstruct_result1426
                self.pretty_edb(unwrapped1427)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("betree_relation"):
                    _t1856 = _dollar_dollar.betree_relation
                else:
                    _t1856 = None
                deconstruct_result1424 = _t1856
                if deconstruct_result1424 is not None:
                    assert deconstruct_result1424 is not None
                    unwrapped1425 = deconstruct_result1424
                    self.pretty_betree_relation(unwrapped1425)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("csv_data"):
                        _t1857 = _dollar_dollar.csv_data
                    else:
                        _t1857 = None
                    deconstruct_result1422 = _t1857
                    if deconstruct_result1422 is not None:
                        assert deconstruct_result1422 is not None
                        unwrapped1423 = deconstruct_result1422
                        self.pretty_csv_data(unwrapped1423)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("iceberg_data"):
                            _t1858 = _dollar_dollar.iceberg_data
                        else:
                            _t1858 = None
                        deconstruct_result1420 = _t1858
                        if deconstruct_result1420 is not None:
                            assert deconstruct_result1420 is not None
                            unwrapped1421 = deconstruct_result1420
                            self.pretty_iceberg_data(unwrapped1421)
                        else:
                            raise ParseError("No matching rule for data")

    def pretty_edb(self, msg: logic_pb2.EDB):
        flat1434 = self._try_flat(msg, self.pretty_edb)
        if flat1434 is not None:
            assert flat1434 is not None
            self.write(flat1434)
            return None
        else:
            _dollar_dollar = msg
            fields1429 = (_dollar_dollar.target_id, _dollar_dollar.path, _dollar_dollar.types,)
            assert fields1429 is not None
            unwrapped_fields1430 = fields1429
            self.write("(edb")
            self.indent_sexp()
            self.newline()
            field1431 = unwrapped_fields1430[0]
            self.pretty_relation_id(field1431)
            self.newline()
            field1432 = unwrapped_fields1430[1]
            self.pretty_edb_path(field1432)
            self.newline()
            field1433 = unwrapped_fields1430[2]
            self.pretty_edb_types(field1433)
            self.dedent()
            self.write(")")

    def pretty_edb_path(self, msg: Sequence[str]):
        flat1438 = self._try_flat(msg, self.pretty_edb_path)
        if flat1438 is not None:
            assert flat1438 is not None
            self.write(flat1438)
            return None
        else:
            fields1435 = msg
            self.write("[")
            self.indent()
            for i1437, elem1436 in enumerate(fields1435):
                if (i1437 > 0):
                    self.newline()
                self.write(self.format_string_value(elem1436))
            self.dedent()
            self.write("]")

    def pretty_edb_types(self, msg: Sequence[logic_pb2.Type]):
        flat1442 = self._try_flat(msg, self.pretty_edb_types)
        if flat1442 is not None:
            assert flat1442 is not None
            self.write(flat1442)
            return None
        else:
            fields1439 = msg
            self.write("[")
            self.indent()
            for i1441, elem1440 in enumerate(fields1439):
                if (i1441 > 0):
                    self.newline()
                self.pretty_type(elem1440)
            self.dedent()
            self.write("]")

    def pretty_betree_relation(self, msg: logic_pb2.BeTreeRelation):
        flat1447 = self._try_flat(msg, self.pretty_betree_relation)
        if flat1447 is not None:
            assert flat1447 is not None
            self.write(flat1447)
            return None
        else:
            _dollar_dollar = msg
            fields1443 = (_dollar_dollar.name, _dollar_dollar.relation_info,)
            assert fields1443 is not None
            unwrapped_fields1444 = fields1443
            self.write("(betree_relation")
            self.indent_sexp()
            self.newline()
            field1445 = unwrapped_fields1444[0]
            self.pretty_relation_id(field1445)
            self.newline()
            field1446 = unwrapped_fields1444[1]
            self.pretty_betree_info(field1446)
            self.dedent()
            self.write(")")

    def pretty_betree_info(self, msg: logic_pb2.BeTreeInfo):
        flat1453 = self._try_flat(msg, self.pretty_betree_info)
        if flat1453 is not None:
            assert flat1453 is not None
            self.write(flat1453)
            return None
        else:
            _dollar_dollar = msg
            _t1859 = self.deconstruct_betree_info_config(_dollar_dollar)
            fields1448 = (_dollar_dollar.key_types, _dollar_dollar.value_types, _t1859,)
            assert fields1448 is not None
            unwrapped_fields1449 = fields1448
            self.write("(betree_info")
            self.indent_sexp()
            self.newline()
            field1450 = unwrapped_fields1449[0]
            self.pretty_betree_info_key_types(field1450)
            self.newline()
            field1451 = unwrapped_fields1449[1]
            self.pretty_betree_info_value_types(field1451)
            self.newline()
            field1452 = unwrapped_fields1449[2]
            self.pretty_config_dict(field1452)
            self.dedent()
            self.write(")")

    def pretty_betree_info_key_types(self, msg: Sequence[logic_pb2.Type]):
        flat1457 = self._try_flat(msg, self.pretty_betree_info_key_types)
        if flat1457 is not None:
            assert flat1457 is not None
            self.write(flat1457)
            return None
        else:
            fields1454 = msg
            self.write("(key_types")
            self.indent_sexp()
            if not len(fields1454) == 0:
                self.newline()
                for i1456, elem1455 in enumerate(fields1454):
                    if (i1456 > 0):
                        self.newline()
                    self.pretty_type(elem1455)
            self.dedent()
            self.write(")")

    def pretty_betree_info_value_types(self, msg: Sequence[logic_pb2.Type]):
        flat1461 = self._try_flat(msg, self.pretty_betree_info_value_types)
        if flat1461 is not None:
            assert flat1461 is not None
            self.write(flat1461)
            return None
        else:
            fields1458 = msg
            self.write("(value_types")
            self.indent_sexp()
            if not len(fields1458) == 0:
                self.newline()
                for i1460, elem1459 in enumerate(fields1458):
                    if (i1460 > 0):
                        self.newline()
                    self.pretty_type(elem1459)
            self.dedent()
            self.write(")")

    def pretty_csv_data(self, msg: logic_pb2.CSVData):
        flat1471 = self._try_flat(msg, self.pretty_csv_data)
        if flat1471 is not None:
            assert flat1471 is not None
            self.write(flat1471)
            return None
        else:
            _dollar_dollar = msg
            _t1860 = self.deconstruct_csv_data_columns_optional(_dollar_dollar)
            _t1861 = self.deconstruct_csv_data_relations_optional(_dollar_dollar)
            fields1462 = (_dollar_dollar.locator, _dollar_dollar.config, _t1860, _t1861, _dollar_dollar.asof,)
            assert fields1462 is not None
            unwrapped_fields1463 = fields1462
            self.write("(csv_data")
            self.indent_sexp()
            self.newline()
            field1464 = unwrapped_fields1463[0]
            self.pretty_csvlocator(field1464)
            self.newline()
            field1465 = unwrapped_fields1463[1]
            self.pretty_csv_config(field1465)
            field1466 = unwrapped_fields1463[2]
            if field1466 is not None:
                self.newline()
                assert field1466 is not None
                opt_val1467 = field1466
                self.pretty_gnf_columns(opt_val1467)
            field1468 = unwrapped_fields1463[3]
            if field1468 is not None:
                self.newline()
                assert field1468 is not None
                opt_val1469 = field1468
                self.pretty_target_relations(opt_val1469)
            self.newline()
            field1470 = unwrapped_fields1463[4]
            self.pretty_csv_asof(field1470)
            self.dedent()
            self.write(")")

    def pretty_csvlocator(self, msg: logic_pb2.CSVLocator):
        flat1480 = self._try_flat(msg, self.pretty_csvlocator)
        if flat1480 is not None:
            assert flat1480 is not None
            self.write(flat1480)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.paths) == 0:
                _t1862 = _dollar_dollar.paths
            else:
                _t1862 = None
            if _dollar_dollar.inline_data.decode('utf-8') != "":
                _t1863 = _dollar_dollar.inline_data.decode('utf-8')
            else:
                _t1863 = None
            if _dollar_dollar.skip_missing_files:
                _t1864 = True
            else:
                _t1864 = None
            fields1472 = (_t1862, _t1863, _t1864,)
            assert fields1472 is not None
            unwrapped_fields1473 = fields1472
            self.write("(csv_locator")
            self.indent_sexp()
            field1474 = unwrapped_fields1473[0]
            if field1474 is not None:
                self.newline()
                assert field1474 is not None
                opt_val1475 = field1474
                self.pretty_csv_locator_paths(opt_val1475)
            field1476 = unwrapped_fields1473[1]
            if field1476 is not None:
                self.newline()
                assert field1476 is not None
                opt_val1477 = field1476
                self.pretty_csv_locator_inline_data(opt_val1477)
            field1478 = unwrapped_fields1473[2]
            if field1478 is not None:
                self.newline()
                assert field1478 is not None
                opt_val1479 = field1478
                self.pretty_csv_locator_skip_missing_files(opt_val1479)
            self.dedent()
            self.write(")")

    def pretty_csv_locator_paths(self, msg: Sequence[str]):
        flat1484 = self._try_flat(msg, self.pretty_csv_locator_paths)
        if flat1484 is not None:
            assert flat1484 is not None
            self.write(flat1484)
            return None
        else:
            fields1481 = msg
            self.write("(paths")
            self.indent_sexp()
            if not len(fields1481) == 0:
                self.newline()
                for i1483, elem1482 in enumerate(fields1481):
                    if (i1483 > 0):
                        self.newline()
                    self.write(self.format_string_value(elem1482))
            self.dedent()
            self.write(")")

    def pretty_csv_locator_inline_data(self, msg: str):
        flat1486 = self._try_flat(msg, self.pretty_csv_locator_inline_data)
        if flat1486 is not None:
            assert flat1486 is not None
            self.write(flat1486)
            return None
        else:
            fields1485 = msg
            self.write("(inline_data")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1485))
            self.dedent()
            self.write(")")

    def pretty_csv_locator_skip_missing_files(self, msg: bool):
        flat1488 = self._try_flat(msg, self.pretty_csv_locator_skip_missing_files)
        if flat1488 is not None:
            assert flat1488 is not None
            self.write(flat1488)
            return None
        else:
            fields1487 = msg
            self.write("(skip_missing_files")
            self.indent_sexp()
            self.newline()
            self.pretty_boolean_value(fields1487)
            self.dedent()
            self.write(")")

    def pretty_csv_config(self, msg: logic_pb2.CSVConfig):
        flat1494 = self._try_flat(msg, self.pretty_csv_config)
        if flat1494 is not None:
            assert flat1494 is not None
            self.write(flat1494)
            return None
        else:
            _dollar_dollar = msg
            _t1865 = self.deconstruct_csv_config(_dollar_dollar)
            _t1866 = self.deconstruct_csv_storage_integration_optional(_dollar_dollar)
            fields1489 = (_t1865, _t1866,)
            assert fields1489 is not None
            unwrapped_fields1490 = fields1489
            self.write("(csv_config")
            self.indent_sexp()
            self.newline()
            field1491 = unwrapped_fields1490[0]
            self.pretty_config_dict(field1491)
            field1492 = unwrapped_fields1490[1]
            if field1492 is not None:
                self.newline()
                assert field1492 is not None
                opt_val1493 = field1492
                self.pretty__storage_integration(opt_val1493)
            self.dedent()
            self.write(")")

    def pretty__storage_integration(self, msg: Sequence[tuple[str, logic_pb2.Value]]):
        flat1496 = self._try_flat(msg, self.pretty__storage_integration)
        if flat1496 is not None:
            assert flat1496 is not None
            self.write(flat1496)
            return None
        else:
            fields1495 = msg
            self.write("(storage_integration")
            self.indent_sexp()
            self.newline()
            self.pretty_config_dict(fields1495)
            self.dedent()
            self.write(")")

    def pretty_gnf_columns(self, msg: Sequence[logic_pb2.GNFColumn]):
        flat1500 = self._try_flat(msg, self.pretty_gnf_columns)
        if flat1500 is not None:
            assert flat1500 is not None
            self.write(flat1500)
            return None
        else:
            fields1497 = msg
            self.write("(columns")
            self.indent_sexp()
            if not len(fields1497) == 0:
                self.newline()
                for i1499, elem1498 in enumerate(fields1497):
                    if (i1499 > 0):
                        self.newline()
                    self.pretty_gnf_column(elem1498)
            self.dedent()
            self.write(")")

    def pretty_gnf_column(self, msg: logic_pb2.GNFColumn):
        flat1509 = self._try_flat(msg, self.pretty_gnf_column)
        if flat1509 is not None:
            assert flat1509 is not None
            self.write(flat1509)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("target_id"):
                _t1867 = _dollar_dollar.target_id
            else:
                _t1867 = None
            fields1501 = (_dollar_dollar.column_path, _t1867, _dollar_dollar.types,)
            assert fields1501 is not None
            unwrapped_fields1502 = fields1501
            self.write("(column")
            self.indent_sexp()
            self.newline()
            field1503 = unwrapped_fields1502[0]
            self.pretty_gnf_column_path(field1503)
            field1504 = unwrapped_fields1502[1]
            if field1504 is not None:
                self.newline()
                assert field1504 is not None
                opt_val1505 = field1504
                self.pretty_relation_id(opt_val1505)
            self.newline()
            self.write("[")
            field1506 = unwrapped_fields1502[2]
            for i1508, elem1507 in enumerate(field1506):
                if (i1508 > 0):
                    self.newline()
                self.pretty_type(elem1507)
            self.write("]")
            self.dedent()
            self.write(")")

    def pretty_gnf_column_path(self, msg: Sequence[str]):
        flat1516 = self._try_flat(msg, self.pretty_gnf_column_path)
        if flat1516 is not None:
            assert flat1516 is not None
            self.write(flat1516)
            return None
        else:
            _dollar_dollar = msg
            if len(_dollar_dollar) == 1:
                _t1868 = _dollar_dollar[0]
            else:
                _t1868 = None
            deconstruct_result1514 = _t1868
            if deconstruct_result1514 is not None:
                assert deconstruct_result1514 is not None
                unwrapped1515 = deconstruct_result1514
                self.write(self.format_string_value(unwrapped1515))
            else:
                _dollar_dollar = msg
                if len(_dollar_dollar) != 1:
                    _t1869 = _dollar_dollar
                else:
                    _t1869 = None
                deconstruct_result1510 = _t1869
                if deconstruct_result1510 is not None:
                    assert deconstruct_result1510 is not None
                    unwrapped1511 = deconstruct_result1510
                    self.write("[")
                    self.indent()
                    for i1513, elem1512 in enumerate(unwrapped1511):
                        if (i1513 > 0):
                            self.newline()
                        self.write(self.format_string_value(elem1512))
                    self.dedent()
                    self.write("]")
                else:
                    raise ParseError("No matching rule for gnf_column_path")

    def pretty_target_relations(self, msg: logic_pb2.TargetRelations):
        flat1523 = self._try_flat(msg, self.pretty_target_relations)
        if flat1523 is not None:
            assert flat1523 is not None
            self.write(flat1523)
            return None
        else:
            _dollar_dollar = msg
            _t1870 = self.deconstruct_relation_keys(_dollar_dollar)
            _t1871 = self.deconstruct_load_errors_optional(_dollar_dollar)
            fields1517 = (_t1870, _dollar_dollar, _t1871,)
            assert fields1517 is not None
            unwrapped_fields1518 = fields1517
            self.write("(relations")
            self.indent_sexp()
            self.newline()
            field1519 = unwrapped_fields1518[0]
            self.pretty_relation_keys(field1519)
            self.newline()
            field1520 = unwrapped_fields1518[1]
            self.pretty_relation_body(field1520)
            field1521 = unwrapped_fields1518[2]
            if field1521 is not None:
                self.newline()
                assert field1521 is not None
                opt_val1522 = field1521
                self.pretty_load_errors(opt_val1522)
            self.dedent()
            self.write(")")

    def pretty_relation_keys(self, msg: tuple[Sequence[logic_pb2.NamedColumn], bool]):
        flat1530 = self._try_flat(msg, self.pretty_relation_keys)
        if flat1530 is not None:
            assert flat1530 is not None
            self.write(flat1530)
            return None
        else:
            _dollar_dollar = msg
            if not _dollar_dollar[1]:
                _t1872 = _dollar_dollar[0]
            else:
                _t1872 = None
            deconstruct_result1526 = _t1872
            if deconstruct_result1526 is not None:
                assert deconstruct_result1526 is not None
                unwrapped1527 = deconstruct_result1526
                self.write("(keys")
                self.indent_sexp()
                if not len(unwrapped1527) == 0:
                    self.newline()
                    for i1529, elem1528 in enumerate(unwrapped1527):
                        if (i1529 > 0):
                            self.newline()
                        self.pretty_named_column(elem1528)
                self.dedent()
                self.write(")")
            else:
                _dollar_dollar = msg
                if _dollar_dollar[1]:
                    _t1873 = ()
                else:
                    _t1873 = None
                deconstruct_result1524 = _t1873
                if deconstruct_result1524 is not None:
                    assert deconstruct_result1524 is not None
                    unwrapped1525 = deconstruct_result1524
                    self.write("(keys")
                    self.newline()
                    self.write("synthetic)")
                else:
                    raise ParseError("No matching rule for relation_keys")

    def pretty_named_column(self, msg: logic_pb2.NamedColumn):
        flat1535 = self._try_flat(msg, self.pretty_named_column)
        if flat1535 is not None:
            assert flat1535 is not None
            self.write(flat1535)
            return None
        else:
            _dollar_dollar = msg
            fields1531 = (_dollar_dollar.name, _dollar_dollar.type,)
            assert fields1531 is not None
            unwrapped_fields1532 = fields1531
            self.write("(column")
            self.indent_sexp()
            self.newline()
            field1533 = unwrapped_fields1532[0]
            self.write(self.format_string_value(field1533))
            self.newline()
            field1534 = unwrapped_fields1532[1]
            self.pretty_type(field1534)
            self.dedent()
            self.write(")")

    def pretty_relation_body(self, msg: logic_pb2.TargetRelations):
        flat1542 = self._try_flat(msg, self.pretty_relation_body)
        if flat1542 is not None:
            assert flat1542 is not None
            self.write(flat1542)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("plain"):
                _t1874 = _dollar_dollar.plain.targets
            else:
                _t1874 = None
            deconstruct_result1540 = _t1874
            if deconstruct_result1540 is not None:
                assert deconstruct_result1540 is not None
                unwrapped1541 = deconstruct_result1540
                self.pretty_non_cdc_relations(unwrapped1541)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("cdc"):
                    _t1875 = (_dollar_dollar.cdc.inserts, _dollar_dollar.cdc.deletes,)
                else:
                    _t1875 = None
                deconstruct_result1536 = _t1875
                if deconstruct_result1536 is not None:
                    assert deconstruct_result1536 is not None
                    unwrapped1537 = deconstruct_result1536
                    field1538 = unwrapped1537[0]
                    self.pretty_cdc_inserts(field1538)
                    self.write(" ")
                    field1539 = unwrapped1537[1]
                    self.pretty_cdc_deletes(field1539)
                else:
                    raise ParseError("No matching rule for relation_body")

    def pretty_non_cdc_relations(self, msg: Sequence[logic_pb2.TargetRelation]):
        flat1546 = self._try_flat(msg, self.pretty_non_cdc_relations)
        if flat1546 is not None:
            assert flat1546 is not None
            self.write(flat1546)
            return None
        else:
            fields1543 = msg
            for i1545, elem1544 in enumerate(fields1543):
                if (i1545 > 0):
                    self.newline()
                self.pretty_target_relation(elem1544)

    def pretty_target_relation(self, msg: logic_pb2.TargetRelation):
        flat1553 = self._try_flat(msg, self.pretty_target_relation)
        if flat1553 is not None:
            assert flat1553 is not None
            self.write(flat1553)
            return None
        else:
            _dollar_dollar = msg
            fields1547 = (_dollar_dollar.target_id, _dollar_dollar.values,)
            assert fields1547 is not None
            unwrapped_fields1548 = fields1547
            self.write("(relation")
            self.indent_sexp()
            self.newline()
            field1549 = unwrapped_fields1548[0]
            self.pretty_relation_id(field1549)
            field1550 = unwrapped_fields1548[1]
            if not len(field1550) == 0:
                self.newline()
                for i1552, elem1551 in enumerate(field1550):
                    if (i1552 > 0):
                        self.newline()
                    self.pretty_named_column(elem1551)
            self.dedent()
            self.write(")")

    def pretty_cdc_inserts(self, msg: Sequence[logic_pb2.TargetRelation]):
        flat1557 = self._try_flat(msg, self.pretty_cdc_inserts)
        if flat1557 is not None:
            assert flat1557 is not None
            self.write(flat1557)
            return None
        else:
            fields1554 = msg
            self.write("(inserts")
            self.indent_sexp()
            if not len(fields1554) == 0:
                self.newline()
                for i1556, elem1555 in enumerate(fields1554):
                    if (i1556 > 0):
                        self.newline()
                    self.pretty_target_relation(elem1555)
            self.dedent()
            self.write(")")

    def pretty_cdc_deletes(self, msg: Sequence[logic_pb2.TargetRelation]):
        flat1561 = self._try_flat(msg, self.pretty_cdc_deletes)
        if flat1561 is not None:
            assert flat1561 is not None
            self.write(flat1561)
            return None
        else:
            fields1558 = msg
            self.write("(deletes")
            self.indent_sexp()
            if not len(fields1558) == 0:
                self.newline()
                for i1560, elem1559 in enumerate(fields1558):
                    if (i1560 > 0):
                        self.newline()
                    self.pretty_target_relation(elem1559)
            self.dedent()
            self.write(")")

    def pretty_load_errors(self, msg: logic_pb2.RelationId):
        flat1563 = self._try_flat(msg, self.pretty_load_errors)
        if flat1563 is not None:
            assert flat1563 is not None
            self.write(flat1563)
            return None
        else:
            fields1562 = msg
            self.write("(load_errors")
            self.indent_sexp()
            self.newline()
            self.pretty_relation_id(fields1562)
            self.dedent()
            self.write(")")

    def pretty_csv_asof(self, msg: str):
        flat1565 = self._try_flat(msg, self.pretty_csv_asof)
        if flat1565 is not None:
            assert flat1565 is not None
            self.write(flat1565)
            return None
        else:
            fields1564 = msg
            self.write("(asof")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1564))
            self.dedent()
            self.write(")")

    def pretty_iceberg_data(self, msg: logic_pb2.IcebergData):
        flat1579 = self._try_flat(msg, self.pretty_iceberg_data)
        if flat1579 is not None:
            assert flat1579 is not None
            self.write(flat1579)
            return None
        else:
            _dollar_dollar = msg
            _t1876 = self.deconstruct_iceberg_data_columns_optional(_dollar_dollar)
            _t1877 = self.deconstruct_iceberg_data_relations_optional(_dollar_dollar)
            _t1878 = self.deconstruct_iceberg_data_from_snapshot_optional(_dollar_dollar)
            _t1879 = self.deconstruct_iceberg_data_to_snapshot_optional(_dollar_dollar)
            fields1566 = (_dollar_dollar.locator, _dollar_dollar.config, _t1876, _t1877, _t1878, _t1879, _dollar_dollar.returns_delta,)
            assert fields1566 is not None
            unwrapped_fields1567 = fields1566
            self.write("(iceberg_data")
            self.indent_sexp()
            self.newline()
            field1568 = unwrapped_fields1567[0]
            self.pretty_iceberg_locator(field1568)
            self.newline()
            field1569 = unwrapped_fields1567[1]
            self.pretty_iceberg_catalog_config(field1569)
            field1570 = unwrapped_fields1567[2]
            if field1570 is not None:
                self.newline()
                assert field1570 is not None
                opt_val1571 = field1570
                self.pretty_gnf_columns(opt_val1571)
            field1572 = unwrapped_fields1567[3]
            if field1572 is not None:
                self.newline()
                assert field1572 is not None
                opt_val1573 = field1572
                self.pretty_target_relations(opt_val1573)
            field1574 = unwrapped_fields1567[4]
            if field1574 is not None:
                self.newline()
                assert field1574 is not None
                opt_val1575 = field1574
                self.pretty_iceberg_from_snapshot(opt_val1575)
            field1576 = unwrapped_fields1567[5]
            if field1576 is not None:
                self.newline()
                assert field1576 is not None
                opt_val1577 = field1576
                self.pretty_iceberg_to_snapshot(opt_val1577)
            self.newline()
            field1578 = unwrapped_fields1567[6]
            self.pretty_boolean_value(field1578)
            self.dedent()
            self.write(")")

    def pretty_iceberg_locator(self, msg: logic_pb2.IcebergLocator):
        flat1585 = self._try_flat(msg, self.pretty_iceberg_locator)
        if flat1585 is not None:
            assert flat1585 is not None
            self.write(flat1585)
            return None
        else:
            _dollar_dollar = msg
            fields1580 = (_dollar_dollar.table_name, _dollar_dollar.namespace, _dollar_dollar.warehouse,)
            assert fields1580 is not None
            unwrapped_fields1581 = fields1580
            self.write("(iceberg_locator")
            self.indent_sexp()
            self.newline()
            field1582 = unwrapped_fields1581[0]
            self.pretty_iceberg_locator_table_name(field1582)
            self.newline()
            field1583 = unwrapped_fields1581[1]
            self.pretty_iceberg_locator_namespace(field1583)
            self.newline()
            field1584 = unwrapped_fields1581[2]
            self.pretty_iceberg_locator_warehouse(field1584)
            self.dedent()
            self.write(")")

    def pretty_iceberg_locator_table_name(self, msg: str):
        flat1587 = self._try_flat(msg, self.pretty_iceberg_locator_table_name)
        if flat1587 is not None:
            assert flat1587 is not None
            self.write(flat1587)
            return None
        else:
            fields1586 = msg
            self.write("(table_name")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1586))
            self.dedent()
            self.write(")")

    def pretty_iceberg_locator_namespace(self, msg: Sequence[str]):
        flat1591 = self._try_flat(msg, self.pretty_iceberg_locator_namespace)
        if flat1591 is not None:
            assert flat1591 is not None
            self.write(flat1591)
            return None
        else:
            fields1588 = msg
            self.write("(namespace")
            self.indent_sexp()
            if not len(fields1588) == 0:
                self.newline()
                for i1590, elem1589 in enumerate(fields1588):
                    if (i1590 > 0):
                        self.newline()
                    self.write(self.format_string_value(elem1589))
            self.dedent()
            self.write(")")

    def pretty_iceberg_locator_warehouse(self, msg: str):
        flat1593 = self._try_flat(msg, self.pretty_iceberg_locator_warehouse)
        if flat1593 is not None:
            assert flat1593 is not None
            self.write(flat1593)
            return None
        else:
            fields1592 = msg
            self.write("(warehouse")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1592))
            self.dedent()
            self.write(")")

    def pretty_iceberg_catalog_config(self, msg: logic_pb2.IcebergCatalogConfig):
        flat1601 = self._try_flat(msg, self.pretty_iceberg_catalog_config)
        if flat1601 is not None:
            assert flat1601 is not None
            self.write(flat1601)
            return None
        else:
            _dollar_dollar = msg
            _t1880 = self.deconstruct_iceberg_catalog_config_scope_optional(_dollar_dollar)
            fields1594 = (_dollar_dollar.catalog_uri, _t1880, sorted(_dollar_dollar.properties.items()), sorted(_dollar_dollar.auth_properties.items()),)
            assert fields1594 is not None
            unwrapped_fields1595 = fields1594
            self.write("(iceberg_catalog_config")
            self.indent_sexp()
            self.newline()
            field1596 = unwrapped_fields1595[0]
            self.pretty_iceberg_catalog_uri(field1596)
            field1597 = unwrapped_fields1595[1]
            if field1597 is not None:
                self.newline()
                assert field1597 is not None
                opt_val1598 = field1597
                self.pretty_iceberg_catalog_config_scope(opt_val1598)
            self.newline()
            field1599 = unwrapped_fields1595[2]
            self.pretty_iceberg_properties(field1599)
            self.newline()
            field1600 = unwrapped_fields1595[3]
            self.pretty_iceberg_auth_properties(field1600)
            self.dedent()
            self.write(")")

    def pretty_iceberg_catalog_uri(self, msg: str):
        flat1603 = self._try_flat(msg, self.pretty_iceberg_catalog_uri)
        if flat1603 is not None:
            assert flat1603 is not None
            self.write(flat1603)
            return None
        else:
            fields1602 = msg
            self.write("(catalog_uri")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1602))
            self.dedent()
            self.write(")")

    def pretty_iceberg_catalog_config_scope(self, msg: str):
        flat1605 = self._try_flat(msg, self.pretty_iceberg_catalog_config_scope)
        if flat1605 is not None:
            assert flat1605 is not None
            self.write(flat1605)
            return None
        else:
            fields1604 = msg
            self.write("(scope")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1604))
            self.dedent()
            self.write(")")

    def pretty_iceberg_properties(self, msg: Sequence[tuple[str, str]]):
        flat1609 = self._try_flat(msg, self.pretty_iceberg_properties)
        if flat1609 is not None:
            assert flat1609 is not None
            self.write(flat1609)
            return None
        else:
            fields1606 = msg
            self.write("(properties")
            self.indent_sexp()
            if not len(fields1606) == 0:
                self.newline()
                for i1608, elem1607 in enumerate(fields1606):
                    if (i1608 > 0):
                        self.newline()
                    self.pretty_iceberg_property_entry(elem1607)
            self.dedent()
            self.write(")")

    def pretty_iceberg_property_entry(self, msg: tuple[str, str]):
        flat1614 = self._try_flat(msg, self.pretty_iceberg_property_entry)
        if flat1614 is not None:
            assert flat1614 is not None
            self.write(flat1614)
            return None
        else:
            _dollar_dollar = msg
            fields1610 = (_dollar_dollar[0], _dollar_dollar[1],)
            assert fields1610 is not None
            unwrapped_fields1611 = fields1610
            self.write("(prop")
            self.indent_sexp()
            self.newline()
            field1612 = unwrapped_fields1611[0]
            self.write(self.format_string_value(field1612))
            self.newline()
            field1613 = unwrapped_fields1611[1]
            self.write(self.format_string_value(field1613))
            self.dedent()
            self.write(")")

    def pretty_iceberg_auth_properties(self, msg: Sequence[tuple[str, str]]):
        flat1618 = self._try_flat(msg, self.pretty_iceberg_auth_properties)
        if flat1618 is not None:
            assert flat1618 is not None
            self.write(flat1618)
            return None
        else:
            fields1615 = msg
            self.write("(auth_properties")
            self.indent_sexp()
            if not len(fields1615) == 0:
                self.newline()
                for i1617, elem1616 in enumerate(fields1615):
                    if (i1617 > 0):
                        self.newline()
                    self.pretty_iceberg_masked_property_entry(elem1616)
            self.dedent()
            self.write(")")

    def pretty_iceberg_masked_property_entry(self, msg: tuple[str, str]):
        flat1623 = self._try_flat(msg, self.pretty_iceberg_masked_property_entry)
        if flat1623 is not None:
            assert flat1623 is not None
            self.write(flat1623)
            return None
        else:
            _dollar_dollar = msg
            _t1881 = self.mask_secret_value(_dollar_dollar)
            fields1619 = (_dollar_dollar[0], _t1881,)
            assert fields1619 is not None
            unwrapped_fields1620 = fields1619
            self.write("(prop")
            self.indent_sexp()
            self.newline()
            field1621 = unwrapped_fields1620[0]
            self.write(self.format_string_value(field1621))
            self.newline()
            field1622 = unwrapped_fields1620[1]
            self.write(self.format_string_value(field1622))
            self.dedent()
            self.write(")")

    def pretty_iceberg_from_snapshot(self, msg: str):
        flat1625 = self._try_flat(msg, self.pretty_iceberg_from_snapshot)
        if flat1625 is not None:
            assert flat1625 is not None
            self.write(flat1625)
            return None
        else:
            fields1624 = msg
            self.write("(from_snapshot")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1624))
            self.dedent()
            self.write(")")

    def pretty_iceberg_to_snapshot(self, msg: str):
        flat1627 = self._try_flat(msg, self.pretty_iceberg_to_snapshot)
        if flat1627 is not None:
            assert flat1627 is not None
            self.write(flat1627)
            return None
        else:
            fields1626 = msg
            self.write("(to_snapshot")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1626))
            self.dedent()
            self.write(")")

    def pretty_undefine(self, msg: transactions_pb2.Undefine):
        flat1630 = self._try_flat(msg, self.pretty_undefine)
        if flat1630 is not None:
            assert flat1630 is not None
            self.write(flat1630)
            return None
        else:
            _dollar_dollar = msg
            fields1628 = _dollar_dollar.fragment_id
            assert fields1628 is not None
            unwrapped_fields1629 = fields1628
            self.write("(undefine")
            self.indent_sexp()
            self.newline()
            self.pretty_fragment_id(unwrapped_fields1629)
            self.dedent()
            self.write(")")

    def pretty_context(self, msg: transactions_pb2.Context):
        flat1635 = self._try_flat(msg, self.pretty_context)
        if flat1635 is not None:
            assert flat1635 is not None
            self.write(flat1635)
            return None
        else:
            _dollar_dollar = msg
            fields1631 = _dollar_dollar.relations
            assert fields1631 is not None
            unwrapped_fields1632 = fields1631
            self.write("(context")
            self.indent_sexp()
            if not len(unwrapped_fields1632) == 0:
                self.newline()
                for i1634, elem1633 in enumerate(unwrapped_fields1632):
                    if (i1634 > 0):
                        self.newline()
                    self.pretty_relation_id(elem1633)
            self.dedent()
            self.write(")")

    def pretty_snapshot(self, msg: transactions_pb2.Snapshot):
        flat1642 = self._try_flat(msg, self.pretty_snapshot)
        if flat1642 is not None:
            assert flat1642 is not None
            self.write(flat1642)
            return None
        else:
            _dollar_dollar = msg
            fields1636 = (_dollar_dollar.prefix, _dollar_dollar.mappings,)
            assert fields1636 is not None
            unwrapped_fields1637 = fields1636
            self.write("(snapshot")
            self.indent_sexp()
            self.newline()
            field1638 = unwrapped_fields1637[0]
            self.pretty_edb_path(field1638)
            field1639 = unwrapped_fields1637[1]
            if not len(field1639) == 0:
                self.newline()
                for i1641, elem1640 in enumerate(field1639):
                    if (i1641 > 0):
                        self.newline()
                    self.pretty_snapshot_mapping(elem1640)
            self.dedent()
            self.write(")")

    def pretty_snapshot_mapping(self, msg: transactions_pb2.SnapshotMapping):
        flat1647 = self._try_flat(msg, self.pretty_snapshot_mapping)
        if flat1647 is not None:
            assert flat1647 is not None
            self.write(flat1647)
            return None
        else:
            _dollar_dollar = msg
            fields1643 = (_dollar_dollar.destination_path, _dollar_dollar.source_relation,)
            assert fields1643 is not None
            unwrapped_fields1644 = fields1643
            field1645 = unwrapped_fields1644[0]
            self.pretty_edb_path(field1645)
            self.write(" ")
            field1646 = unwrapped_fields1644[1]
            self.pretty_relation_id(field1646)

    def pretty_epoch_reads(self, msg: Sequence[transactions_pb2.Read]):
        flat1651 = self._try_flat(msg, self.pretty_epoch_reads)
        if flat1651 is not None:
            assert flat1651 is not None
            self.write(flat1651)
            return None
        else:
            fields1648 = msg
            self.write("(reads")
            self.indent_sexp()
            if not len(fields1648) == 0:
                self.newline()
                for i1650, elem1649 in enumerate(fields1648):
                    if (i1650 > 0):
                        self.newline()
                    self.pretty_read(elem1649)
            self.dedent()
            self.write(")")

    def pretty_read(self, msg: transactions_pb2.Read):
        flat1662 = self._try_flat(msg, self.pretty_read)
        if flat1662 is not None:
            assert flat1662 is not None
            self.write(flat1662)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("demand"):
                _t1882 = _dollar_dollar.demand
            else:
                _t1882 = None
            deconstruct_result1660 = _t1882
            if deconstruct_result1660 is not None:
                assert deconstruct_result1660 is not None
                unwrapped1661 = deconstruct_result1660
                self.pretty_demand(unwrapped1661)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("output"):
                    _t1883 = _dollar_dollar.output
                else:
                    _t1883 = None
                deconstruct_result1658 = _t1883
                if deconstruct_result1658 is not None:
                    assert deconstruct_result1658 is not None
                    unwrapped1659 = deconstruct_result1658
                    self.pretty_output(unwrapped1659)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("what_if"):
                        _t1884 = _dollar_dollar.what_if
                    else:
                        _t1884 = None
                    deconstruct_result1656 = _t1884
                    if deconstruct_result1656 is not None:
                        assert deconstruct_result1656 is not None
                        unwrapped1657 = deconstruct_result1656
                        self.pretty_what_if(unwrapped1657)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("abort"):
                            _t1885 = _dollar_dollar.abort
                        else:
                            _t1885 = None
                        deconstruct_result1654 = _t1885
                        if deconstruct_result1654 is not None:
                            assert deconstruct_result1654 is not None
                            unwrapped1655 = deconstruct_result1654
                            self.pretty_abort(unwrapped1655)
                        else:
                            _dollar_dollar = msg
                            if _dollar_dollar.HasField("export"):
                                _t1886 = _dollar_dollar.export
                            else:
                                _t1886 = None
                            deconstruct_result1652 = _t1886
                            if deconstruct_result1652 is not None:
                                assert deconstruct_result1652 is not None
                                unwrapped1653 = deconstruct_result1652
                                self.pretty_export(unwrapped1653)
                            else:
                                raise ParseError("No matching rule for read")

    def pretty_demand(self, msg: transactions_pb2.Demand):
        flat1665 = self._try_flat(msg, self.pretty_demand)
        if flat1665 is not None:
            assert flat1665 is not None
            self.write(flat1665)
            return None
        else:
            _dollar_dollar = msg
            fields1663 = _dollar_dollar.relation_id
            assert fields1663 is not None
            unwrapped_fields1664 = fields1663
            self.write("(demand")
            self.indent_sexp()
            self.newline()
            self.pretty_relation_id(unwrapped_fields1664)
            self.dedent()
            self.write(")")

    def pretty_output(self, msg: transactions_pb2.Output):
        flat1670 = self._try_flat(msg, self.pretty_output)
        if flat1670 is not None:
            assert flat1670 is not None
            self.write(flat1670)
            return None
        else:
            _dollar_dollar = msg
            fields1666 = (_dollar_dollar.name, _dollar_dollar.relation_id,)
            assert fields1666 is not None
            unwrapped_fields1667 = fields1666
            self.write("(output")
            self.indent_sexp()
            self.newline()
            field1668 = unwrapped_fields1667[0]
            self.pretty_name(field1668)
            self.newline()
            field1669 = unwrapped_fields1667[1]
            self.pretty_relation_id(field1669)
            self.dedent()
            self.write(")")

    def pretty_what_if(self, msg: transactions_pb2.WhatIf):
        flat1675 = self._try_flat(msg, self.pretty_what_if)
        if flat1675 is not None:
            assert flat1675 is not None
            self.write(flat1675)
            return None
        else:
            _dollar_dollar = msg
            fields1671 = (_dollar_dollar.branch, _dollar_dollar.epoch,)
            assert fields1671 is not None
            unwrapped_fields1672 = fields1671
            self.write("(what_if")
            self.indent_sexp()
            self.newline()
            field1673 = unwrapped_fields1672[0]
            self.pretty_name(field1673)
            self.newline()
            field1674 = unwrapped_fields1672[1]
            self.pretty_epoch(field1674)
            self.dedent()
            self.write(")")

    def pretty_abort(self, msg: transactions_pb2.Abort):
        flat1681 = self._try_flat(msg, self.pretty_abort)
        if flat1681 is not None:
            assert flat1681 is not None
            self.write(flat1681)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name != "abort":
                _t1887 = _dollar_dollar.name
            else:
                _t1887 = None
            fields1676 = (_t1887, _dollar_dollar.relation_id,)
            assert fields1676 is not None
            unwrapped_fields1677 = fields1676
            self.write("(abort")
            self.indent_sexp()
            field1678 = unwrapped_fields1677[0]
            if field1678 is not None:
                self.newline()
                assert field1678 is not None
                opt_val1679 = field1678
                self.pretty_name(opt_val1679)
            self.newline()
            field1680 = unwrapped_fields1677[1]
            self.pretty_relation_id(field1680)
            self.dedent()
            self.write(")")

    def pretty_export(self, msg: transactions_pb2.Export):
        flat1686 = self._try_flat(msg, self.pretty_export)
        if flat1686 is not None:
            assert flat1686 is not None
            self.write(flat1686)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("csv_config"):
                _t1888 = _dollar_dollar.csv_config
            else:
                _t1888 = None
            deconstruct_result1684 = _t1888
            if deconstruct_result1684 is not None:
                assert deconstruct_result1684 is not None
                unwrapped1685 = deconstruct_result1684
                self.write("(export")
                self.indent_sexp()
                self.newline()
                self.pretty_export_csv_config(unwrapped1685)
                self.dedent()
                self.write(")")
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("iceberg_config"):
                    _t1889 = _dollar_dollar.iceberg_config
                else:
                    _t1889 = None
                deconstruct_result1682 = _t1889
                if deconstruct_result1682 is not None:
                    assert deconstruct_result1682 is not None
                    unwrapped1683 = deconstruct_result1682
                    self.write("(export_iceberg")
                    self.indent_sexp()
                    self.newline()
                    self.pretty_export_iceberg_config(unwrapped1683)
                    self.dedent()
                    self.write(")")
                else:
                    raise ParseError("No matching rule for export")

    def pretty_export_csv_config(self, msg: transactions_pb2.ExportCSVConfig):
        flat1699 = self._try_flat(msg, self.pretty_export_csv_config)
        if flat1699 is not None:
            assert flat1699 is not None
            self.write(flat1699)
            return None
        else:
            _dollar_dollar = msg
            if len(_dollar_dollar.data_columns) == 0:
                _t1891 = self.deconstruct_export_csv_output_location(_dollar_dollar)
                if _dollar_dollar.exact_path:
                    _t1892 = True
                else:
                    _t1892 = None
                _t1890 = (_t1891, _t1892, _dollar_dollar.csv_source, _dollar_dollar.csv_config,)
            else:
                _t1890 = None
            deconstruct_result1692 = _t1890
            if deconstruct_result1692 is not None:
                assert deconstruct_result1692 is not None
                unwrapped1693 = deconstruct_result1692
                self.write("(export_csv_config_v2")
                self.indent_sexp()
                self.newline()
                field1694 = unwrapped1693[0]
                self.pretty_export_csv_output_location(field1694)
                field1695 = unwrapped1693[1]
                if field1695 is not None:
                    self.newline()
                    assert field1695 is not None
                    opt_val1696 = field1695
                    self.pretty_export_csv_exact_path(opt_val1696)
                self.newline()
                field1697 = unwrapped1693[2]
                self.pretty_export_csv_source(field1697)
                self.newline()
                field1698 = unwrapped1693[3]
                self.pretty_csv_config(field1698)
                self.dedent()
                self.write(")")
            else:
                _dollar_dollar = msg
                if len(_dollar_dollar.data_columns) != 0:
                    _t1894 = self.deconstruct_export_csv_config(_dollar_dollar)
                    _t1893 = (_dollar_dollar.path, _dollar_dollar.data_columns, _t1894,)
                else:
                    _t1893 = None
                deconstruct_result1687 = _t1893
                if deconstruct_result1687 is not None:
                    assert deconstruct_result1687 is not None
                    unwrapped1688 = deconstruct_result1687
                    self.write("(export_csv_config")
                    self.indent_sexp()
                    self.newline()
                    field1689 = unwrapped1688[0]
                    self.pretty_export_csv_path(field1689)
                    self.newline()
                    field1690 = unwrapped1688[1]
                    self.pretty_export_csv_columns_list(field1690)
                    self.newline()
                    field1691 = unwrapped1688[2]
                    self.pretty_config_dict(field1691)
                    self.dedent()
                    self.write(")")
                else:
                    raise ParseError("No matching rule for export_csv_config")

    def pretty_export_csv_output_location(self, msg: tuple[str, str]):
        flat1704 = self._try_flat(msg, self.pretty_export_csv_output_location)
        if flat1704 is not None:
            assert flat1704 is not None
            self.write(flat1704)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar[0] != "":
                _t1895 = _dollar_dollar[0]
            else:
                _t1895 = None
            deconstruct_result1702 = _t1895
            if deconstruct_result1702 is not None:
                assert deconstruct_result1702 is not None
                unwrapped1703 = deconstruct_result1702
                self.write("(path")
                self.indent_sexp()
                self.newline()
                self.write(self.format_string_value(unwrapped1703))
                self.dedent()
                self.write(")")
            else:
                _dollar_dollar = msg
                if _dollar_dollar[1] != "":
                    _t1896 = _dollar_dollar[1]
                else:
                    _t1896 = None
                deconstruct_result1700 = _t1896
                if deconstruct_result1700 is not None:
                    assert deconstruct_result1700 is not None
                    unwrapped1701 = deconstruct_result1700
                    self.write("(transaction_output_name")
                    self.indent_sexp()
                    self.newline()
                    self.pretty_name(unwrapped1701)
                    self.dedent()
                    self.write(")")
                else:
                    raise ParseError("No matching rule for export_csv_output_location")

    def pretty_export_csv_exact_path(self, msg: bool):
        flat1706 = self._try_flat(msg, self.pretty_export_csv_exact_path)
        if flat1706 is not None:
            assert flat1706 is not None
            self.write(flat1706)
            return None
        else:
            fields1705 = msg
            self.write("(exact_path")
            self.indent_sexp()
            self.newline()
            self.pretty_boolean_value(fields1705)
            self.dedent()
            self.write(")")

    def pretty_export_csv_source(self, msg: transactions_pb2.ExportCSVSource):
        flat1713 = self._try_flat(msg, self.pretty_export_csv_source)
        if flat1713 is not None:
            assert flat1713 is not None
            self.write(flat1713)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("gnf_columns"):
                _t1897 = _dollar_dollar.gnf_columns.columns
            else:
                _t1897 = None
            deconstruct_result1709 = _t1897
            if deconstruct_result1709 is not None:
                assert deconstruct_result1709 is not None
                unwrapped1710 = deconstruct_result1709
                self.write("(gnf_columns")
                self.indent_sexp()
                if not len(unwrapped1710) == 0:
                    self.newline()
                    for i1712, elem1711 in enumerate(unwrapped1710):
                        if (i1712 > 0):
                            self.newline()
                        self.pretty_export_csv_column(elem1711)
                self.dedent()
                self.write(")")
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("table_def"):
                    _t1898 = _dollar_dollar.table_def
                else:
                    _t1898 = None
                deconstruct_result1707 = _t1898
                if deconstruct_result1707 is not None:
                    assert deconstruct_result1707 is not None
                    unwrapped1708 = deconstruct_result1707
                    self.write("(table_def")
                    self.indent_sexp()
                    self.newline()
                    self.pretty_relation_id(unwrapped1708)
                    self.dedent()
                    self.write(")")
                else:
                    raise ParseError("No matching rule for export_csv_source")

    def pretty_export_csv_column(self, msg: transactions_pb2.ExportCSVColumn):
        flat1718 = self._try_flat(msg, self.pretty_export_csv_column)
        if flat1718 is not None:
            assert flat1718 is not None
            self.write(flat1718)
            return None
        else:
            _dollar_dollar = msg
            fields1714 = (_dollar_dollar.column_name, _dollar_dollar.column_data,)
            assert fields1714 is not None
            unwrapped_fields1715 = fields1714
            self.write("(column")
            self.indent_sexp()
            self.newline()
            field1716 = unwrapped_fields1715[0]
            self.write(self.format_string_value(field1716))
            self.newline()
            field1717 = unwrapped_fields1715[1]
            self.pretty_relation_id(field1717)
            self.dedent()
            self.write(")")

    def pretty_export_csv_path(self, msg: str):
        flat1720 = self._try_flat(msg, self.pretty_export_csv_path)
        if flat1720 is not None:
            assert flat1720 is not None
            self.write(flat1720)
            return None
        else:
            fields1719 = msg
            self.write("(path")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1719))
            self.dedent()
            self.write(")")

    def pretty_export_csv_columns_list(self, msg: Sequence[transactions_pb2.ExportCSVColumn]):
        flat1724 = self._try_flat(msg, self.pretty_export_csv_columns_list)
        if flat1724 is not None:
            assert flat1724 is not None
            self.write(flat1724)
            return None
        else:
            fields1721 = msg
            self.write("(columns")
            self.indent_sexp()
            if not len(fields1721) == 0:
                self.newline()
                for i1723, elem1722 in enumerate(fields1721):
                    if (i1723 > 0):
                        self.newline()
                    self.pretty_export_csv_column(elem1722)
            self.dedent()
            self.write(")")

    def pretty_export_iceberg_config(self, msg: transactions_pb2.ExportIcebergConfig):
        flat1733 = self._try_flat(msg, self.pretty_export_iceberg_config)
        if flat1733 is not None:
            assert flat1733 is not None
            self.write(flat1733)
            return None
        else:
            _dollar_dollar = msg
            _t1899 = self.deconstruct_export_iceberg_config_optional(_dollar_dollar)
            fields1725 = (_dollar_dollar.locator, _dollar_dollar.config, _dollar_dollar.table_def, sorted(_dollar_dollar.table_properties.items()), _t1899,)
            assert fields1725 is not None
            unwrapped_fields1726 = fields1725
            self.write("(export_iceberg_config")
            self.indent_sexp()
            self.newline()
            field1727 = unwrapped_fields1726[0]
            self.pretty_iceberg_locator(field1727)
            self.newline()
            field1728 = unwrapped_fields1726[1]
            self.pretty_iceberg_catalog_config(field1728)
            self.newline()
            field1729 = unwrapped_fields1726[2]
            self.pretty_export_iceberg_table_def(field1729)
            self.newline()
            field1730 = unwrapped_fields1726[3]
            self.pretty_iceberg_table_properties(field1730)
            field1731 = unwrapped_fields1726[4]
            if field1731 is not None:
                self.newline()
                assert field1731 is not None
                opt_val1732 = field1731
                self.pretty_config_dict(opt_val1732)
            self.dedent()
            self.write(")")

    def pretty_export_iceberg_table_def(self, msg: logic_pb2.RelationId):
        flat1735 = self._try_flat(msg, self.pretty_export_iceberg_table_def)
        if flat1735 is not None:
            assert flat1735 is not None
            self.write(flat1735)
            return None
        else:
            fields1734 = msg
            self.write("(table_def")
            self.indent_sexp()
            self.newline()
            self.pretty_relation_id(fields1734)
            self.dedent()
            self.write(")")

    def pretty_iceberg_table_properties(self, msg: Sequence[tuple[str, str]]):
        flat1739 = self._try_flat(msg, self.pretty_iceberg_table_properties)
        if flat1739 is not None:
            assert flat1739 is not None
            self.write(flat1739)
            return None
        else:
            fields1736 = msg
            self.write("(table_properties")
            self.indent_sexp()
            if not len(fields1736) == 0:
                self.newline()
                for i1738, elem1737 in enumerate(fields1736):
                    if (i1738 > 0):
                        self.newline()
                    self.pretty_iceberg_property_entry(elem1737)
            self.dedent()
            self.write(")")


    # --- Auto-generated printers for uncovered proto types ---

    def pretty_debug_info(self, msg: fragments_pb2.DebugInfo):
        self.write("(debug_info")
        self.indent_sexp()
        for _idx, _rid in enumerate(msg.ids):
            self.newline()
            self.write("(")
            _t1956 = logic_pb2.UInt128Value(low=_rid.id_low, high=_rid.id_high)
            self.pprint_dispatch(_t1956)
            self.write(" ")
            self.write(self.format_string_value(msg.orig_names[_idx]))
            self.write(")")
        self.write(")")
        self.dedent()

    def pretty_be_tree_config(self, msg: logic_pb2.BeTreeConfig):
        self.write("(be_tree_config")
        self.indent_sexp()
        self.newline()
        self.write(":epsilon ")
        self.write(str(msg.epsilon))
        self.newline()
        self.write(":max_pivots ")
        self.write(str(msg.max_pivots))
        self.newline()
        self.write(":max_deltas ")
        self.write(str(msg.max_deltas))
        self.newline()
        self.write(":max_leaf ")
        self.write(str(msg.max_leaf))
        self.write(")")
        self.dedent()

    def pretty_be_tree_locator(self, msg: logic_pb2.BeTreeLocator):
        self.write("(be_tree_locator")
        self.indent_sexp()
        self.newline()
        self.write(":element_count ")
        self.write(str(msg.element_count))
        self.newline()
        self.write(":tree_height ")
        self.write(str(msg.tree_height))
        self.newline()
        self.write(":location ")
        if msg.HasField("root_pageid"):
            self.write("(:root_pageid ")
            self.pprint_dispatch(msg.root_pageid)
            self.write(")")
        else:
            if msg.HasField("inline_data"):
                self.write("(:inline_data ")
                self.write("0x" + msg.inline_data.hex())
                self.write(")")
            else:
                self.write("nothing")
        self.write(")")
        self.dedent()

    def pretty_cdc_targets(self, msg: logic_pb2.CDCTargets):
        self.write("(cdc_targets")
        self.indent_sexp()
        self.newline()
        self.write(":inserts (")
        for _idx, _elem in enumerate(msg.inserts):
            if (_idx > 0):
                self.write(" ")
            self.pprint_dispatch(_elem)
        self.write(")")
        self.newline()
        self.write(":deletes (")
        for _idx, _elem in enumerate(msg.deletes):
            if (_idx > 0):
                self.write(" ")
            self.pprint_dispatch(_elem)
        self.write("))")
        self.dedent()

    def pretty_decimal_value(self, msg: logic_pb2.DecimalValue):
        self.write(self.format_decimal(msg))

    def pretty_functional_dependency(self, msg: logic_pb2.FunctionalDependency):
        self.write("(functional_dependency")
        self.indent_sexp()
        self.newline()
        self.write(":guard ")
        self.pprint_dispatch(msg.guard)
        self.newline()
        self.write(":keys (")
        for _idx, _elem in enumerate(msg.keys):
            if (_idx > 0):
                self.write(" ")
            self.pprint_dispatch(_elem)
        self.write(")")
        self.newline()
        self.write(":values (")
        for _idx, _elem in enumerate(msg.values):
            if (_idx > 0):
                self.write(" ")
            self.pprint_dispatch(_elem)
        self.write("))")
        self.dedent()

    def pretty_int128_value(self, msg: logic_pb2.Int128Value):
        self.write(self.format_int128(msg))

    def pretty_missing_value(self, msg: logic_pb2.MissingValue):
        self.write("missing")

    def pretty_plain_targets(self, msg: logic_pb2.PlainTargets):
        self.write("(plain_targets")
        self.indent_sexp()
        self.newline()
        self.write(":targets (")
        for _idx, _elem in enumerate(msg.targets):
            if (_idx > 0):
                self.write(" ")
            self.pprint_dispatch(_elem)
        self.write("))")
        self.dedent()

    def pretty_storage_integration(self, msg: logic_pb2.StorageIntegration):
        self.write("(storage_integration")
        self.indent_sexp()
        self.newline()
        self.write(":provider ")
        self.write(self.format_string_value(msg.provider))
        self.newline()
        self.write(":azure_sas_token ")
        self.write(self.format_string_value(msg.azure_sas_token))
        self.newline()
        self.write(":s3_region ")
        self.write(self.format_string_value(msg.s3_region))
        self.newline()
        self.write(":s3_access_key_id ")
        self.write(self.format_string_value(msg.s3_access_key_id))
        self.newline()
        self.write(":s3_secret_access_key ")
        self.write(self.format_string_value(msg.s3_secret_access_key))
        self.write(")")
        self.dedent()

    def pretty_u_int128_value(self, msg: logic_pb2.UInt128Value):
        self.write(self.format_uint128(msg))

    def pretty_export_csv_columns(self, msg: transactions_pb2.ExportCSVColumns):
        self.write("(export_csv_columns")
        self.indent_sexp()
        self.newline()
        self.write(":columns (")
        for _idx, _elem in enumerate(msg.columns):
            if (_idx > 0):
                self.write(" ")
            self.pprint_dispatch(_elem)
        self.write("))")
        self.dedent()

    def pretty_ivm_config(self, msg: transactions_pb2.IVMConfig):
        self.write("(ivm_config")
        self.indent_sexp()
        self.newline()
        self.write(":level ")
        self.pprint_dispatch(msg.level)
        self.write(")")
        self.dedent()

    def pretty_maintenance_level(self, x: int):
        if x == transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_UNSPECIFIED:
            self.write("unspecified")
        else:
            if x == transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_OFF:
                self.write("off")
            else:
                if x == transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_AUTO:
                    self.write("auto")
                else:
                    if x == transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_ALL:
                        self.write("all")

    # --- Dispatch ---

    def pprint_dispatch(self, msg):
        if isinstance(msg, transactions_pb2.Transaction):
            self.pretty_transaction(msg)
        elif isinstance(msg, transactions_pb2.Configure):
            self.pretty_configure(msg)
        elif isinstance(msg, logic_pb2.Value):
            self.pretty_value(msg)
        elif isinstance(msg, logic_pb2.DateValue):
            self.pretty_raw_date(msg)
        elif isinstance(msg, logic_pb2.DateTimeValue):
            self.pretty_raw_datetime(msg)
        elif isinstance(msg, bool):
            self.pretty_boolean_value(msg)
        elif isinstance(msg, transactions_pb2.Sync):
            self.pretty_sync(msg)
        elif isinstance(msg, fragments_pb2.FragmentId):
            self.pretty_fragment_id(msg)
        elif isinstance(msg, transactions_pb2.Epoch):
            self.pretty_epoch(msg)
        elif isinstance(msg, transactions_pb2.Write):
            self.pretty_write(msg)
        elif isinstance(msg, transactions_pb2.Define):
            self.pretty_define(msg)
        elif isinstance(msg, fragments_pb2.Fragment):
            self.pretty_fragment(msg)
        elif isinstance(msg, logic_pb2.Declaration):
            self.pretty_declaration(msg)
        elif isinstance(msg, logic_pb2.Def):
            self.pretty_def(msg)
        elif isinstance(msg, logic_pb2.RelationId):
            self.pretty_relation_id(msg)
        elif isinstance(msg, logic_pb2.Abstraction):
            self.pretty_abstraction(msg)
        elif isinstance(msg, logic_pb2.Binding):
            self.pretty_binding(msg)
        elif isinstance(msg, logic_pb2.Type):
            self.pretty_type(msg)
        elif isinstance(msg, logic_pb2.UnspecifiedType):
            self.pretty_unspecified_type(msg)
        elif isinstance(msg, logic_pb2.StringType):
            self.pretty_string_type(msg)
        elif isinstance(msg, logic_pb2.IntType):
            self.pretty_int_type(msg)
        elif isinstance(msg, logic_pb2.FloatType):
            self.pretty_float_type(msg)
        elif isinstance(msg, logic_pb2.UInt128Type):
            self.pretty_uint128_type(msg)
        elif isinstance(msg, logic_pb2.Int128Type):
            self.pretty_int128_type(msg)
        elif isinstance(msg, logic_pb2.DateType):
            self.pretty_date_type(msg)
        elif isinstance(msg, logic_pb2.DateTimeType):
            self.pretty_datetime_type(msg)
        elif isinstance(msg, logic_pb2.MissingType):
            self.pretty_missing_type(msg)
        elif isinstance(msg, logic_pb2.DecimalType):
            self.pretty_decimal_type(msg)
        elif isinstance(msg, logic_pb2.BooleanType):
            self.pretty_boolean_type(msg)
        elif isinstance(msg, logic_pb2.Int32Type):
            self.pretty_int32_type(msg)
        elif isinstance(msg, logic_pb2.Float32Type):
            self.pretty_float32_type(msg)
        elif isinstance(msg, logic_pb2.UInt32Type):
            self.pretty_uint32_type(msg)
        elif isinstance(msg, logic_pb2.FixedType):
            self.pretty_fixed_type(msg)
        elif isinstance(msg, logic_pb2.Formula):
            self.pretty_formula(msg)
        elif isinstance(msg, logic_pb2.Conjunction):
            self.pretty_conjunction(msg)
        elif isinstance(msg, logic_pb2.Disjunction):
            self.pretty_disjunction(msg)
        elif isinstance(msg, logic_pb2.Exists):
            self.pretty_exists(msg)
        elif isinstance(msg, logic_pb2.Reduce):
            self.pretty_reduce(msg)
        elif isinstance(msg, logic_pb2.Term):
            self.pretty_term(msg)
        elif isinstance(msg, logic_pb2.Var):
            self.pretty_var(msg)
        elif isinstance(msg, logic_pb2.Not):
            self.pretty_not(msg)
        elif isinstance(msg, logic_pb2.FFI):
            self.pretty_ffi(msg)
        elif isinstance(msg, str):
            self.pretty_name(msg)
        elif isinstance(msg, logic_pb2.Atom):
            self.pretty_atom(msg)
        elif isinstance(msg, logic_pb2.Pragma):
            self.pretty_pragma(msg)
        elif isinstance(msg, logic_pb2.Primitive):
            self.pretty_primitive(msg)
        elif isinstance(msg, logic_pb2.RelTerm):
            self.pretty_rel_term(msg)
        elif isinstance(msg, logic_pb2.RelAtom):
            self.pretty_rel_atom(msg)
        elif isinstance(msg, logic_pb2.Cast):
            self.pretty_cast(msg)
        elif isinstance(msg, logic_pb2.Attribute):
            self.pretty_attribute(msg)
        elif isinstance(msg, logic_pb2.Algorithm):
            self.pretty_algorithm(msg)
        elif isinstance(msg, logic_pb2.Script):
            self.pretty_script(msg)
        elif isinstance(msg, logic_pb2.Construct):
            self.pretty_construct(msg)
        elif isinstance(msg, logic_pb2.Loop):
            self.pretty_loop(msg)
        elif isinstance(msg, logic_pb2.Instruction):
            self.pretty_instruction(msg)
        elif isinstance(msg, logic_pb2.Assign):
            self.pretty_assign(msg)
        elif isinstance(msg, logic_pb2.Upsert):
            self.pretty_upsert(msg)
        elif isinstance(msg, logic_pb2.Break):
            self.pretty_break(msg)
        elif isinstance(msg, logic_pb2.MonoidDef):
            self.pretty_monoid_def(msg)
        elif isinstance(msg, logic_pb2.Monoid):
            self.pretty_monoid(msg)
        elif isinstance(msg, logic_pb2.OrMonoid):
            self.pretty_or_monoid(msg)
        elif isinstance(msg, logic_pb2.MinMonoid):
            self.pretty_min_monoid(msg)
        elif isinstance(msg, logic_pb2.MaxMonoid):
            self.pretty_max_monoid(msg)
        elif isinstance(msg, logic_pb2.SumMonoid):
            self.pretty_sum_monoid(msg)
        elif isinstance(msg, logic_pb2.MonusDef):
            self.pretty_monus_def(msg)
        elif isinstance(msg, logic_pb2.Constraint):
            self.pretty_constraint(msg)
        elif isinstance(msg, logic_pb2.Data):
            self.pretty_data(msg)
        elif isinstance(msg, logic_pb2.EDB):
            self.pretty_edb(msg)
        elif isinstance(msg, logic_pb2.BeTreeRelation):
            self.pretty_betree_relation(msg)
        elif isinstance(msg, logic_pb2.BeTreeInfo):
            self.pretty_betree_info(msg)
        elif isinstance(msg, logic_pb2.CSVData):
            self.pretty_csv_data(msg)
        elif isinstance(msg, logic_pb2.CSVLocator):
            self.pretty_csvlocator(msg)
        elif isinstance(msg, logic_pb2.CSVConfig):
            self.pretty_csv_config(msg)
        elif isinstance(msg, logic_pb2.GNFColumn):
            self.pretty_gnf_column(msg)
        elif isinstance(msg, logic_pb2.TargetRelations):
            self.pretty_target_relations(msg)
        elif isinstance(msg, logic_pb2.NamedColumn):
            self.pretty_named_column(msg)
        elif isinstance(msg, logic_pb2.TargetRelation):
            self.pretty_target_relation(msg)
        elif isinstance(msg, logic_pb2.IcebergData):
            self.pretty_iceberg_data(msg)
        elif isinstance(msg, logic_pb2.IcebergLocator):
            self.pretty_iceberg_locator(msg)
        elif isinstance(msg, logic_pb2.IcebergCatalogConfig):
            self.pretty_iceberg_catalog_config(msg)
        elif isinstance(msg, transactions_pb2.Undefine):
            self.pretty_undefine(msg)
        elif isinstance(msg, transactions_pb2.Context):
            self.pretty_context(msg)
        elif isinstance(msg, transactions_pb2.Snapshot):
            self.pretty_snapshot(msg)
        elif isinstance(msg, transactions_pb2.SnapshotMapping):
            self.pretty_snapshot_mapping(msg)
        elif isinstance(msg, transactions_pb2.Read):
            self.pretty_read(msg)
        elif isinstance(msg, transactions_pb2.Demand):
            self.pretty_demand(msg)
        elif isinstance(msg, transactions_pb2.Output):
            self.pretty_output(msg)
        elif isinstance(msg, transactions_pb2.WhatIf):
            self.pretty_what_if(msg)
        elif isinstance(msg, transactions_pb2.Abort):
            self.pretty_abort(msg)
        elif isinstance(msg, transactions_pb2.Export):
            self.pretty_export(msg)
        elif isinstance(msg, transactions_pb2.ExportCSVConfig):
            self.pretty_export_csv_config(msg)
        elif isinstance(msg, transactions_pb2.ExportCSVSource):
            self.pretty_export_csv_source(msg)
        elif isinstance(msg, transactions_pb2.ExportCSVColumn):
            self.pretty_export_csv_column(msg)
        elif isinstance(msg, transactions_pb2.ExportIcebergConfig):
            self.pretty_export_iceberg_config(msg)
        elif isinstance(msg, fragments_pb2.DebugInfo):
            self.pretty_debug_info(msg)
        elif isinstance(msg, logic_pb2.BeTreeConfig):
            self.pretty_be_tree_config(msg)
        elif isinstance(msg, logic_pb2.BeTreeLocator):
            self.pretty_be_tree_locator(msg)
        elif isinstance(msg, logic_pb2.CDCTargets):
            self.pretty_cdc_targets(msg)
        elif isinstance(msg, logic_pb2.DecimalValue):
            self.pretty_decimal_value(msg)
        elif isinstance(msg, logic_pb2.FunctionalDependency):
            self.pretty_functional_dependency(msg)
        elif isinstance(msg, logic_pb2.Int128Value):
            self.pretty_int128_value(msg)
        elif isinstance(msg, logic_pb2.MissingValue):
            self.pretty_missing_value(msg)
        elif isinstance(msg, logic_pb2.PlainTargets):
            self.pretty_plain_targets(msg)
        elif isinstance(msg, logic_pb2.StorageIntegration):
            self.pretty_storage_integration(msg)
        elif isinstance(msg, logic_pb2.UInt128Value):
            self.pretty_u_int128_value(msg)
        elif isinstance(msg, transactions_pb2.ExportCSVColumns):
            self.pretty_export_csv_columns(msg)
        elif isinstance(msg, transactions_pb2.IVMConfig):
            self.pretty_ivm_config(msg)
        # enum: int
        elif isinstance(msg, int):
            self.pretty_maintenance_level(msg)
        else:
            raise ParseError(f"no pretty printer for {type(msg)}")

def pretty(msg: Any, io: IO[str] | None = None, max_width: int = 92) -> str:
    """Pretty print a protobuf message and return the string representation."""
    printer = PrettyPrinter(io, max_width=max_width)
    printer.pretty_transaction(msg)
    printer.newline()
    return printer.get_output()


def pretty_debug(msg: Any, io: IO[str] | None = None, max_width: int = 92) -> str:
    """Pretty print a protobuf message with raw relation IDs and debug info appended as comments."""
    printer = PrettyPrinter(io, max_width=max_width, print_symbolic_relation_ids=False)
    printer.pretty_transaction(msg)
    printer.newline()
    printer.write_debug_info()
    return printer.get_output()
