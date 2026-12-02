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
            _t1891 = None
        return None

    def deconstruct_csv_data_columns_optional(self, msg: logic_pb2.CSVData) -> Sequence[logic_pb2.GNFColumn] | None:
        if msg.HasField("relations"):
            return None
        else:
            _t1892 = None
        return msg.columns

    def deconstruct_csv_data_relations_optional(self, msg: logic_pb2.CSVData) -> logic_pb2.TargetRelations | None:
        if msg.HasField("relations"):
            assert msg.relations is not None
            return msg.relations
        else:
            _t1893 = None
        return None

    def deconstruct_export_csv_output_location(self, msg: transactions_pb2.ExportCSVConfig) -> tuple[str, str]:
        return (msg.path, msg.transaction_output_name,)

    def _make_value_int32(self, v: int) -> logic_pb2.Value:
        _t1894 = logic_pb2.Value(int32_value=v)
        return _t1894

    def _make_value_int64(self, v: int) -> logic_pb2.Value:
        _t1895 = logic_pb2.Value(int_value=v)
        return _t1895

    def _make_value_float64(self, v: float) -> logic_pb2.Value:
        _t1896 = logic_pb2.Value(float_value=v)
        return _t1896

    def _make_value_string(self, v: str) -> logic_pb2.Value:
        _t1897 = logic_pb2.Value(string_value=v)
        return _t1897

    def _make_value_boolean(self, v: bool) -> logic_pb2.Value:
        _t1898 = logic_pb2.Value(boolean_value=v)
        return _t1898

    def _make_value_uint128(self, v: logic_pb2.UInt128Value) -> logic_pb2.Value:
        _t1899 = logic_pb2.Value(uint128_value=v)
        return _t1899

    def deconstruct_configure(self, msg: transactions_pb2.Configure) -> list[tuple[str, logic_pb2.Value]]:
        result = []
        if msg.ivm_config.level == transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_AUTO:
            _t1900 = self._make_value_string("auto")
            result.append(("ivm.maintenance_level", _t1900,))
        else:
            if msg.ivm_config.level == transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_ALL:
                _t1901 = self._make_value_string("all")
                result.append(("ivm.maintenance_level", _t1901,))
            else:
                if msg.ivm_config.level == transactions_pb2.MaintenanceLevel.MAINTENANCE_LEVEL_OFF:
                    _t1902 = self._make_value_string("off")
                    result.append(("ivm.maintenance_level", _t1902,))
        _t1903 = self._make_value_int64(msg.semantics_version)
        result.append(("semantics_version", _t1903,))
        for pair in sorted(msg.configuration_values.items()):
            result.append(pair)
        return sorted(result)

    def deconstruct_csv_config(self, msg: logic_pb2.CSVConfig) -> list[tuple[str, logic_pb2.Value]]:
        result = []
        _t1904 = self._make_value_int32(msg.header_row)
        result.append(("csv_header_row", _t1904,))
        _t1905 = self._make_value_int64(msg.skip)
        result.append(("csv_skip", _t1905,))
        if msg.new_line != "":
            _t1906 = self._make_value_string(msg.new_line)
            result.append(("csv_new_line", _t1906,))
        _t1907 = self._make_value_string(msg.delimiter)
        result.append(("csv_delimiter", _t1907,))
        _t1908 = self._make_value_string(msg.quotechar)
        result.append(("csv_quotechar", _t1908,))
        _t1909 = self._make_value_string(msg.escapechar)
        result.append(("csv_escapechar", _t1909,))
        if msg.comment != "":
            _t1910 = self._make_value_string(msg.comment)
            result.append(("csv_comment", _t1910,))
        for missing_string in msg.missing_strings:
            _t1911 = self._make_value_string(missing_string)
            result.append(("csv_missing_strings", _t1911,))
        _t1912 = self._make_value_string(msg.decimal_separator)
        result.append(("csv_decimal_separator", _t1912,))
        _t1913 = self._make_value_string(msg.encoding)
        result.append(("csv_encoding", _t1913,))
        _t1914 = self._make_value_string(msg.compression)
        result.append(("csv_compression", _t1914,))
        if msg.partition_size_mb != 0:
            _t1915 = self._make_value_int64(msg.partition_size_mb)
            result.append(("csv_partition_size_mb", _t1915,))
        return sorted(result)

    def deconstruct_csv_storage_integration_optional(self, msg: logic_pb2.CSVConfig) -> Sequence[tuple[str, logic_pb2.Value]] | None:
        if not msg.HasField("storage_integration"):
            return None
        else:
            _t1916 = None
        assert msg.storage_integration is not None
        si = msg.storage_integration
        result = []
        if si.provider != "":
            _t1917 = self._make_value_string(si.provider)
            result.append(("provider", _t1917,))
        if si.azure_sas_token != "":
            _t1918 = self._make_value_string("***")
            result.append(("azure_sas_token", _t1918,))
        if si.s3_region != "":
            _t1919 = self._make_value_string(si.s3_region)
            result.append(("s3_region", _t1919,))
        if si.s3_access_key_id != "":
            _t1920 = self._make_value_string("***")
            result.append(("s3_access_key_id", _t1920,))
        if si.s3_secret_access_key != "":
            _t1921 = self._make_value_string("***")
            result.append(("s3_secret_access_key", _t1921,))
        return sorted(result)

    def deconstruct_betree_info_config(self, msg: logic_pb2.BeTreeInfo) -> list[tuple[str, logic_pb2.Value]]:
        result = []
        _t1922 = self._make_value_float64(msg.storage_config.epsilon)
        result.append(("betree_config_epsilon", _t1922,))
        _t1923 = self._make_value_int64(msg.storage_config.max_pivots)
        result.append(("betree_config_max_pivots", _t1923,))
        _t1924 = self._make_value_int64(msg.storage_config.max_deltas)
        result.append(("betree_config_max_deltas", _t1924,))
        _t1925 = self._make_value_int64(msg.storage_config.max_leaf)
        result.append(("betree_config_max_leaf", _t1925,))
        if msg.relation_locator.HasField("root_pageid"):
            if msg.relation_locator.root_pageid is not None:
                assert msg.relation_locator.root_pageid is not None
                _t1926 = self._make_value_uint128(msg.relation_locator.root_pageid)
                result.append(("betree_locator_root_pageid", _t1926,))
        if msg.relation_locator.HasField("inline_data"):
            if msg.relation_locator.inline_data is not None:
                assert msg.relation_locator.inline_data is not None
                _t1927 = self._make_value_string(msg.relation_locator.inline_data.decode('utf-8'))
                result.append(("betree_locator_inline_data", _t1927,))
        _t1928 = self._make_value_int64(msg.relation_locator.element_count)
        result.append(("betree_locator_element_count", _t1928,))
        _t1929 = self._make_value_int64(msg.relation_locator.tree_height)
        result.append(("betree_locator_tree_height", _t1929,))
        return sorted(result)

    def deconstruct_export_csv_config(self, msg: transactions_pb2.ExportCSVConfig) -> list[tuple[str, logic_pb2.Value]]:
        result = []
        if msg.partition_size is not None:
            assert msg.partition_size is not None
            _t1930 = self._make_value_int64(msg.partition_size)
            result.append(("partition_size", _t1930,))
        if msg.compression is not None:
            assert msg.compression is not None
            _t1931 = self._make_value_string(msg.compression)
            result.append(("compression", _t1931,))
        if msg.syntax_header_row is not None:
            assert msg.syntax_header_row is not None
            _t1932 = self._make_value_boolean(msg.syntax_header_row)
            result.append(("syntax_header_row", _t1932,))
        if msg.syntax_missing_string is not None:
            assert msg.syntax_missing_string is not None
            _t1933 = self._make_value_string(msg.syntax_missing_string)
            result.append(("syntax_missing_string", _t1933,))
        if msg.syntax_delim is not None:
            assert msg.syntax_delim is not None
            _t1934 = self._make_value_string(msg.syntax_delim)
            result.append(("syntax_delim", _t1934,))
        if msg.syntax_quotechar is not None:
            assert msg.syntax_quotechar is not None
            _t1935 = self._make_value_string(msg.syntax_quotechar)
            result.append(("syntax_quotechar", _t1935,))
        if msg.syntax_escapechar is not None:
            assert msg.syntax_escapechar is not None
            _t1936 = self._make_value_string(msg.syntax_escapechar)
            result.append(("syntax_escapechar", _t1936,))
        return sorted(result)

    def mask_secret_value(self, pair: tuple[str, str]) -> str:
        return "***"

    def deconstruct_iceberg_catalog_config_scope_optional(self, msg: logic_pb2.IcebergCatalogConfig) -> str | None:
        assert msg.scope is not None
        if msg.scope != "":
            assert msg.scope is not None
            return msg.scope
        else:
            _t1937 = None
        return None

    def deconstruct_iceberg_data_columns_optional(self, msg: logic_pb2.IcebergData) -> Sequence[logic_pb2.GNFColumn] | None:
        if msg.HasField("relations"):
            return None
        else:
            _t1938 = None
        return msg.columns

    def deconstruct_iceberg_data_relations_optional(self, msg: logic_pb2.IcebergData) -> logic_pb2.TargetRelations | None:
        if msg.HasField("relations"):
            assert msg.relations is not None
            return msg.relations
        else:
            _t1939 = None
        return None

    def deconstruct_iceberg_data_from_snapshot_optional(self, msg: logic_pb2.IcebergData) -> str | None:
        assert msg.from_snapshot is not None
        if msg.from_snapshot != "":
            assert msg.from_snapshot is not None
            return msg.from_snapshot
        else:
            _t1940 = None
        return None

    def deconstruct_iceberg_data_to_snapshot_optional(self, msg: logic_pb2.IcebergData) -> str | None:
        assert msg.to_snapshot is not None
        if msg.to_snapshot != "":
            assert msg.to_snapshot is not None
            return msg.to_snapshot
        else:
            _t1941 = None
        return None

    def deconstruct_export_iceberg_config_optional(self, msg: transactions_pb2.ExportIcebergConfig) -> Sequence[tuple[str, logic_pb2.Value]] | None:
        result = []
        assert msg.prefix is not None
        if msg.prefix != "":
            assert msg.prefix is not None
            _t1942 = self._make_value_string(msg.prefix)
            result.append(("prefix", _t1942,))
        assert msg.target_file_size_bytes is not None
        if msg.target_file_size_bytes != 0:
            assert msg.target_file_size_bytes is not None
            _t1943 = self._make_value_int64(msg.target_file_size_bytes)
            result.append(("target_file_size_bytes", _t1943,))
        if msg.compression != "":
            _t1944 = self._make_value_string(msg.compression)
            result.append(("compression", _t1944,))
        if len(result) == 0:
            return None
        else:
            _t1945 = None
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
            _t1946 = None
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
        flat875 = self._try_flat(msg, self.pretty_transaction)
        if flat875 is not None:
            assert flat875 is not None
            self.write(flat875)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("configure"):
                _t1732 = _dollar_dollar.configure
            else:
                _t1732 = None
            if _dollar_dollar.HasField("sync"):
                _t1733 = _dollar_dollar.sync
            else:
                _t1733 = None
            fields866 = (_t1732, _t1733, _dollar_dollar.epochs,)
            assert fields866 is not None
            unwrapped_fields867 = fields866
            self.write("(transaction")
            self.indent_sexp()
            field868 = unwrapped_fields867[0]
            if field868 is not None:
                self.newline()
                assert field868 is not None
                opt_val869 = field868
                self.pretty_configure(opt_val869)
            field870 = unwrapped_fields867[1]
            if field870 is not None:
                self.newline()
                assert field870 is not None
                opt_val871 = field870
                self.pretty_sync(opt_val871)
            field872 = unwrapped_fields867[2]
            if not len(field872) == 0:
                self.newline()
                for i874, elem873 in enumerate(field872):
                    if (i874 > 0):
                        self.newline()
                    self.pretty_epoch(elem873)
            self.dedent()
            self.write(")")

    def pretty_configure(self, msg: transactions_pb2.Configure):
        flat878 = self._try_flat(msg, self.pretty_configure)
        if flat878 is not None:
            assert flat878 is not None
            self.write(flat878)
            return None
        else:
            _dollar_dollar = msg
            _t1734 = self.deconstruct_configure(_dollar_dollar)
            fields876 = _t1734
            assert fields876 is not None
            unwrapped_fields877 = fields876
            self.write("(configure")
            self.indent_sexp()
            self.newline()
            self.pretty_config_dict(unwrapped_fields877)
            self.dedent()
            self.write(")")

    def pretty_config_dict(self, msg: Sequence[tuple[str, logic_pb2.Value]]):
        flat882 = self._try_flat(msg, self.pretty_config_dict)
        if flat882 is not None:
            assert flat882 is not None
            self.write(flat882)
            return None
        else:
            fields879 = msg
            self.write("{")
            self.indent()
            if not len(fields879) == 0:
                self.newline()
                for i881, elem880 in enumerate(fields879):
                    if (i881 > 0):
                        self.newline()
                    self.pretty_config_key_value(elem880)
            self.dedent()
            self.write("}")

    def pretty_config_key_value(self, msg: tuple[str, logic_pb2.Value]):
        flat887 = self._try_flat(msg, self.pretty_config_key_value)
        if flat887 is not None:
            assert flat887 is not None
            self.write(flat887)
            return None
        else:
            _dollar_dollar = msg
            fields883 = (_dollar_dollar[0], _dollar_dollar[1],)
            assert fields883 is not None
            unwrapped_fields884 = fields883
            self.write(":")
            field885 = unwrapped_fields884[0]
            self.write(field885)
            self.write(" ")
            field886 = unwrapped_fields884[1]
            self.pretty_raw_value(field886)

    def pretty_raw_value(self, msg: logic_pb2.Value):
        flat913 = self._try_flat(msg, self.pretty_raw_value)
        if flat913 is not None:
            assert flat913 is not None
            self.write(flat913)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("date_value"):
                _t1735 = _dollar_dollar.date_value
            else:
                _t1735 = None
            deconstruct_result911 = _t1735
            if deconstruct_result911 is not None:
                assert deconstruct_result911 is not None
                unwrapped912 = deconstruct_result911
                self.pretty_raw_date(unwrapped912)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("datetime_value"):
                    _t1736 = _dollar_dollar.datetime_value
                else:
                    _t1736 = None
                deconstruct_result909 = _t1736
                if deconstruct_result909 is not None:
                    assert deconstruct_result909 is not None
                    unwrapped910 = deconstruct_result909
                    self.pretty_raw_datetime(unwrapped910)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("string_value"):
                        _t1737 = _dollar_dollar.string_value
                    else:
                        _t1737 = None
                    deconstruct_result907 = _t1737
                    if deconstruct_result907 is not None:
                        assert deconstruct_result907 is not None
                        unwrapped908 = deconstruct_result907
                        self.write(self.format_string_value(unwrapped908))
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("int32_value"):
                            _t1738 = _dollar_dollar.int32_value
                        else:
                            _t1738 = None
                        deconstruct_result905 = _t1738
                        if deconstruct_result905 is not None:
                            assert deconstruct_result905 is not None
                            unwrapped906 = deconstruct_result905
                            self.write((str(unwrapped906) + 'i32'))
                        else:
                            _dollar_dollar = msg
                            if _dollar_dollar.HasField("int_value"):
                                _t1739 = _dollar_dollar.int_value
                            else:
                                _t1739 = None
                            deconstruct_result903 = _t1739
                            if deconstruct_result903 is not None:
                                assert deconstruct_result903 is not None
                                unwrapped904 = deconstruct_result903
                                self.write(str(unwrapped904))
                            else:
                                _dollar_dollar = msg
                                if _dollar_dollar.HasField("float32_value"):
                                    _t1740 = _dollar_dollar.float32_value
                                else:
                                    _t1740 = None
                                deconstruct_result901 = _t1740
                                if deconstruct_result901 is not None:
                                    assert deconstruct_result901 is not None
                                    unwrapped902 = deconstruct_result901
                                    self.write(self.format_float32_literal(unwrapped902))
                                else:
                                    _dollar_dollar = msg
                                    if _dollar_dollar.HasField("float_value"):
                                        _t1741 = _dollar_dollar.float_value
                                    else:
                                        _t1741 = None
                                    deconstruct_result899 = _t1741
                                    if deconstruct_result899 is not None:
                                        assert deconstruct_result899 is not None
                                        unwrapped900 = deconstruct_result899
                                        self.write(str(unwrapped900))
                                    else:
                                        _dollar_dollar = msg
                                        if _dollar_dollar.HasField("uint32_value"):
                                            _t1742 = _dollar_dollar.uint32_value
                                        else:
                                            _t1742 = None
                                        deconstruct_result897 = _t1742
                                        if deconstruct_result897 is not None:
                                            assert deconstruct_result897 is not None
                                            unwrapped898 = deconstruct_result897
                                            self.write((str(unwrapped898) + 'u32'))
                                        else:
                                            _dollar_dollar = msg
                                            if _dollar_dollar.HasField("uint128_value"):
                                                _t1743 = _dollar_dollar.uint128_value
                                            else:
                                                _t1743 = None
                                            deconstruct_result895 = _t1743
                                            if deconstruct_result895 is not None:
                                                assert deconstruct_result895 is not None
                                                unwrapped896 = deconstruct_result895
                                                self.write(self.format_uint128(unwrapped896))
                                            else:
                                                _dollar_dollar = msg
                                                if _dollar_dollar.HasField("int128_value"):
                                                    _t1744 = _dollar_dollar.int128_value
                                                else:
                                                    _t1744 = None
                                                deconstruct_result893 = _t1744
                                                if deconstruct_result893 is not None:
                                                    assert deconstruct_result893 is not None
                                                    unwrapped894 = deconstruct_result893
                                                    self.write(self.format_int128(unwrapped894))
                                                else:
                                                    _dollar_dollar = msg
                                                    if _dollar_dollar.HasField("decimal_value"):
                                                        _t1745 = _dollar_dollar.decimal_value
                                                    else:
                                                        _t1745 = None
                                                    deconstruct_result891 = _t1745
                                                    if deconstruct_result891 is not None:
                                                        assert deconstruct_result891 is not None
                                                        unwrapped892 = deconstruct_result891
                                                        self.write(self.format_decimal(unwrapped892))
                                                    else:
                                                        _dollar_dollar = msg
                                                        if _dollar_dollar.HasField("boolean_value"):
                                                            _t1746 = _dollar_dollar.boolean_value
                                                        else:
                                                            _t1746 = None
                                                        deconstruct_result889 = _t1746
                                                        if deconstruct_result889 is not None:
                                                            assert deconstruct_result889 is not None
                                                            unwrapped890 = deconstruct_result889
                                                            self.pretty_boolean_value(unwrapped890)
                                                        else:
                                                            fields888 = msg
                                                            self.write("missing")

    def pretty_raw_date(self, msg: logic_pb2.DateValue):
        flat919 = self._try_flat(msg, self.pretty_raw_date)
        if flat919 is not None:
            assert flat919 is not None
            self.write(flat919)
            return None
        else:
            _dollar_dollar = msg
            fields914 = (int(_dollar_dollar.year), int(_dollar_dollar.month), int(_dollar_dollar.day),)
            assert fields914 is not None
            unwrapped_fields915 = fields914
            self.write("(date")
            self.indent_sexp()
            self.newline()
            field916 = unwrapped_fields915[0]
            self.write(str(field916))
            self.newline()
            field917 = unwrapped_fields915[1]
            self.write(str(field917))
            self.newline()
            field918 = unwrapped_fields915[2]
            self.write(str(field918))
            self.dedent()
            self.write(")")

    def pretty_raw_datetime(self, msg: logic_pb2.DateTimeValue):
        flat930 = self._try_flat(msg, self.pretty_raw_datetime)
        if flat930 is not None:
            assert flat930 is not None
            self.write(flat930)
            return None
        else:
            _dollar_dollar = msg
            fields920 = (int(_dollar_dollar.year), int(_dollar_dollar.month), int(_dollar_dollar.day), int(_dollar_dollar.hour), int(_dollar_dollar.minute), int(_dollar_dollar.second), int(_dollar_dollar.microsecond),)
            assert fields920 is not None
            unwrapped_fields921 = fields920
            self.write("(datetime")
            self.indent_sexp()
            self.newline()
            field922 = unwrapped_fields921[0]
            self.write(str(field922))
            self.newline()
            field923 = unwrapped_fields921[1]
            self.write(str(field923))
            self.newline()
            field924 = unwrapped_fields921[2]
            self.write(str(field924))
            self.newline()
            field925 = unwrapped_fields921[3]
            self.write(str(field925))
            self.newline()
            field926 = unwrapped_fields921[4]
            self.write(str(field926))
            self.newline()
            field927 = unwrapped_fields921[5]
            self.write(str(field927))
            field928 = unwrapped_fields921[6]
            if field928 is not None:
                self.newline()
                assert field928 is not None
                opt_val929 = field928
                self.write(str(opt_val929))
            self.dedent()
            self.write(")")

    def pretty_boolean_value(self, msg: bool):
        _dollar_dollar = msg
        if _dollar_dollar:
            _t1747 = ()
        else:
            _t1747 = None
        deconstruct_result933 = _t1747
        if deconstruct_result933 is not None:
            assert deconstruct_result933 is not None
            unwrapped934 = deconstruct_result933
            self.write("true")
        else:
            _dollar_dollar = msg
            if not _dollar_dollar:
                _t1748 = ()
            else:
                _t1748 = None
            deconstruct_result931 = _t1748
            if deconstruct_result931 is not None:
                assert deconstruct_result931 is not None
                unwrapped932 = deconstruct_result931
                self.write("false")
            else:
                raise ParseError("No matching rule for boolean_value")

    def pretty_sync(self, msg: transactions_pb2.Sync):
        flat939 = self._try_flat(msg, self.pretty_sync)
        if flat939 is not None:
            assert flat939 is not None
            self.write(flat939)
            return None
        else:
            _dollar_dollar = msg
            fields935 = _dollar_dollar.fragments
            assert fields935 is not None
            unwrapped_fields936 = fields935
            self.write("(sync")
            self.indent_sexp()
            if not len(unwrapped_fields936) == 0:
                self.newline()
                for i938, elem937 in enumerate(unwrapped_fields936):
                    if (i938 > 0):
                        self.newline()
                    self.pretty_fragment_id(elem937)
            self.dedent()
            self.write(")")

    def pretty_fragment_id(self, msg: fragments_pb2.FragmentId):
        flat942 = self._try_flat(msg, self.pretty_fragment_id)
        if flat942 is not None:
            assert flat942 is not None
            self.write(flat942)
            return None
        else:
            _dollar_dollar = msg
            fields940 = self.fragment_id_to_string(_dollar_dollar)
            assert fields940 is not None
            unwrapped_fields941 = fields940
            self.write(":")
            self.write(unwrapped_fields941)

    def pretty_epoch(self, msg: transactions_pb2.Epoch):
        flat949 = self._try_flat(msg, self.pretty_epoch)
        if flat949 is not None:
            assert flat949 is not None
            self.write(flat949)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.writes) == 0:
                _t1749 = _dollar_dollar.writes
            else:
                _t1749 = None
            if not len(_dollar_dollar.reads) == 0:
                _t1750 = _dollar_dollar.reads
            else:
                _t1750 = None
            fields943 = (_t1749, _t1750,)
            assert fields943 is not None
            unwrapped_fields944 = fields943
            self.write("(epoch")
            self.indent_sexp()
            field945 = unwrapped_fields944[0]
            if field945 is not None:
                self.newline()
                assert field945 is not None
                opt_val946 = field945
                self.pretty_epoch_writes(opt_val946)
            field947 = unwrapped_fields944[1]
            if field947 is not None:
                self.newline()
                assert field947 is not None
                opt_val948 = field947
                self.pretty_epoch_reads(opt_val948)
            self.dedent()
            self.write(")")

    def pretty_epoch_writes(self, msg: Sequence[transactions_pb2.Write]):
        flat953 = self._try_flat(msg, self.pretty_epoch_writes)
        if flat953 is not None:
            assert flat953 is not None
            self.write(flat953)
            return None
        else:
            fields950 = msg
            self.write("(writes")
            self.indent_sexp()
            if not len(fields950) == 0:
                self.newline()
                for i952, elem951 in enumerate(fields950):
                    if (i952 > 0):
                        self.newline()
                    self.pretty_write(elem951)
            self.dedent()
            self.write(")")

    def pretty_write(self, msg: transactions_pb2.Write):
        flat962 = self._try_flat(msg, self.pretty_write)
        if flat962 is not None:
            assert flat962 is not None
            self.write(flat962)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("define"):
                _t1751 = _dollar_dollar.define
            else:
                _t1751 = None
            deconstruct_result960 = _t1751
            if deconstruct_result960 is not None:
                assert deconstruct_result960 is not None
                unwrapped961 = deconstruct_result960
                self.pretty_define(unwrapped961)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("undefine"):
                    _t1752 = _dollar_dollar.undefine
                else:
                    _t1752 = None
                deconstruct_result958 = _t1752
                if deconstruct_result958 is not None:
                    assert deconstruct_result958 is not None
                    unwrapped959 = deconstruct_result958
                    self.pretty_undefine(unwrapped959)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("context"):
                        _t1753 = _dollar_dollar.context
                    else:
                        _t1753 = None
                    deconstruct_result956 = _t1753
                    if deconstruct_result956 is not None:
                        assert deconstruct_result956 is not None
                        unwrapped957 = deconstruct_result956
                        self.pretty_context(unwrapped957)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("snapshot"):
                            _t1754 = _dollar_dollar.snapshot
                        else:
                            _t1754 = None
                        deconstruct_result954 = _t1754
                        if deconstruct_result954 is not None:
                            assert deconstruct_result954 is not None
                            unwrapped955 = deconstruct_result954
                            self.pretty_snapshot(unwrapped955)
                        else:
                            raise ParseError("No matching rule for write")

    def pretty_define(self, msg: transactions_pb2.Define):
        flat965 = self._try_flat(msg, self.pretty_define)
        if flat965 is not None:
            assert flat965 is not None
            self.write(flat965)
            return None
        else:
            _dollar_dollar = msg
            fields963 = _dollar_dollar.fragment
            assert fields963 is not None
            unwrapped_fields964 = fields963
            self.write("(define")
            self.indent_sexp()
            self.newline()
            self.pretty_fragment(unwrapped_fields964)
            self.dedent()
            self.write(")")

    def pretty_fragment(self, msg: fragments_pb2.Fragment):
        flat972 = self._try_flat(msg, self.pretty_fragment)
        if flat972 is not None:
            assert flat972 is not None
            self.write(flat972)
            return None
        else:
            _dollar_dollar = msg
            self.start_pretty_fragment(_dollar_dollar)
            fields966 = (_dollar_dollar.id, _dollar_dollar.declarations,)
            assert fields966 is not None
            unwrapped_fields967 = fields966
            self.write("(fragment")
            self.indent_sexp()
            self.newline()
            field968 = unwrapped_fields967[0]
            self.pretty_new_fragment_id(field968)
            field969 = unwrapped_fields967[1]
            if not len(field969) == 0:
                self.newline()
                for i971, elem970 in enumerate(field969):
                    if (i971 > 0):
                        self.newline()
                    self.pretty_declaration(elem970)
            self.dedent()
            self.write(")")

    def pretty_new_fragment_id(self, msg: fragments_pb2.FragmentId):
        flat974 = self._try_flat(msg, self.pretty_new_fragment_id)
        if flat974 is not None:
            assert flat974 is not None
            self.write(flat974)
            return None
        else:
            fields973 = msg
            self.pretty_fragment_id(fields973)

    def pretty_declaration(self, msg: logic_pb2.Declaration):
        flat983 = self._try_flat(msg, self.pretty_declaration)
        if flat983 is not None:
            assert flat983 is not None
            self.write(flat983)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("def"):
                _t1755 = getattr(_dollar_dollar, 'def')
            else:
                _t1755 = None
            deconstruct_result981 = _t1755
            if deconstruct_result981 is not None:
                assert deconstruct_result981 is not None
                unwrapped982 = deconstruct_result981
                self.pretty_def(unwrapped982)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("algorithm"):
                    _t1756 = _dollar_dollar.algorithm
                else:
                    _t1756 = None
                deconstruct_result979 = _t1756
                if deconstruct_result979 is not None:
                    assert deconstruct_result979 is not None
                    unwrapped980 = deconstruct_result979
                    self.pretty_algorithm(unwrapped980)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("constraint"):
                        _t1757 = _dollar_dollar.constraint
                    else:
                        _t1757 = None
                    deconstruct_result977 = _t1757
                    if deconstruct_result977 is not None:
                        assert deconstruct_result977 is not None
                        unwrapped978 = deconstruct_result977
                        self.pretty_constraint(unwrapped978)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("data"):
                            _t1758 = _dollar_dollar.data
                        else:
                            _t1758 = None
                        deconstruct_result975 = _t1758
                        if deconstruct_result975 is not None:
                            assert deconstruct_result975 is not None
                            unwrapped976 = deconstruct_result975
                            self.pretty_data(unwrapped976)
                        else:
                            raise ParseError("No matching rule for declaration")

    def pretty_def(self, msg: logic_pb2.Def):
        flat990 = self._try_flat(msg, self.pretty_def)
        if flat990 is not None:
            assert flat990 is not None
            self.write(flat990)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1759 = _dollar_dollar.attrs
            else:
                _t1759 = None
            fields984 = (_dollar_dollar.name, _dollar_dollar.body, _t1759,)
            assert fields984 is not None
            unwrapped_fields985 = fields984
            self.write("(def")
            self.indent_sexp()
            self.newline()
            field986 = unwrapped_fields985[0]
            self.pretty_relation_id(field986)
            self.newline()
            field987 = unwrapped_fields985[1]
            self.pretty_abstraction(field987)
            field988 = unwrapped_fields985[2]
            if field988 is not None:
                self.newline()
                assert field988 is not None
                opt_val989 = field988
                self.pretty_attrs(opt_val989)
            self.dedent()
            self.write(")")

    def pretty_relation_id(self, msg: logic_pb2.RelationId):
        flat995 = self._try_flat(msg, self.pretty_relation_id)
        if flat995 is not None:
            assert flat995 is not None
            self.write(flat995)
            return None
        else:
            _dollar_dollar = msg
            if self.relation_id_to_string(_dollar_dollar) is not None:
                _t1761 = self.deconstruct_relation_id_string(_dollar_dollar)
                _t1760 = _t1761
            else:
                _t1760 = None
            deconstruct_result993 = _t1760
            if deconstruct_result993 is not None:
                assert deconstruct_result993 is not None
                unwrapped994 = deconstruct_result993
                self.write(":")
                self.write(unwrapped994)
            else:
                _dollar_dollar = msg
                _t1762 = self.deconstruct_relation_id_uint128(_dollar_dollar)
                deconstruct_result991 = _t1762
                if deconstruct_result991 is not None:
                    assert deconstruct_result991 is not None
                    unwrapped992 = deconstruct_result991
                    self.write(self.format_uint128(unwrapped992))
                else:
                    raise ParseError("No matching rule for relation_id")

    def pretty_abstraction(self, msg: logic_pb2.Abstraction):
        flat1000 = self._try_flat(msg, self.pretty_abstraction)
        if flat1000 is not None:
            assert flat1000 is not None
            self.write(flat1000)
            return None
        else:
            _dollar_dollar = msg
            _t1763 = self.deconstruct_bindings(_dollar_dollar)
            fields996 = (_t1763, _dollar_dollar.value,)
            assert fields996 is not None
            unwrapped_fields997 = fields996
            self.write("(")
            self.indent()
            field998 = unwrapped_fields997[0]
            self.pretty_bindings(field998)
            self.newline()
            field999 = unwrapped_fields997[1]
            self.pretty_formula(field999)
            self.dedent()
            self.write(")")

    def pretty_bindings(self, msg: tuple[Sequence[logic_pb2.Binding], Sequence[logic_pb2.Binding]]):
        flat1008 = self._try_flat(msg, self.pretty_bindings)
        if flat1008 is not None:
            assert flat1008 is not None
            self.write(flat1008)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar[1]) == 0:
                _t1764 = _dollar_dollar[1]
            else:
                _t1764 = None
            fields1001 = (_dollar_dollar[0], _t1764,)
            assert fields1001 is not None
            unwrapped_fields1002 = fields1001
            self.write("[")
            self.indent()
            field1003 = unwrapped_fields1002[0]
            for i1005, elem1004 in enumerate(field1003):
                if (i1005 > 0):
                    self.newline()
                self.pretty_binding(elem1004)
            field1006 = unwrapped_fields1002[1]
            if field1006 is not None:
                self.newline()
                assert field1006 is not None
                opt_val1007 = field1006
                self.pretty_value_bindings(opt_val1007)
            self.dedent()
            self.write("]")

    def pretty_binding(self, msg: logic_pb2.Binding):
        flat1013 = self._try_flat(msg, self.pretty_binding)
        if flat1013 is not None:
            assert flat1013 is not None
            self.write(flat1013)
            return None
        else:
            _dollar_dollar = msg
            fields1009 = (_dollar_dollar.var.name, _dollar_dollar.type,)
            assert fields1009 is not None
            unwrapped_fields1010 = fields1009
            field1011 = unwrapped_fields1010[0]
            self.write(field1011)
            self.write("::")
            field1012 = unwrapped_fields1010[1]
            self.pretty_type(field1012)

    def pretty_type(self, msg: logic_pb2.Type):
        flat1044 = self._try_flat(msg, self.pretty_type)
        if flat1044 is not None:
            assert flat1044 is not None
            self.write(flat1044)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("unspecified_type"):
                _t1765 = _dollar_dollar.unspecified_type
            else:
                _t1765 = None
            deconstruct_result1042 = _t1765
            if deconstruct_result1042 is not None:
                assert deconstruct_result1042 is not None
                unwrapped1043 = deconstruct_result1042
                self.pretty_unspecified_type(unwrapped1043)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("string_type"):
                    _t1766 = _dollar_dollar.string_type
                else:
                    _t1766 = None
                deconstruct_result1040 = _t1766
                if deconstruct_result1040 is not None:
                    assert deconstruct_result1040 is not None
                    unwrapped1041 = deconstruct_result1040
                    self.pretty_string_type(unwrapped1041)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("int_type"):
                        _t1767 = _dollar_dollar.int_type
                    else:
                        _t1767 = None
                    deconstruct_result1038 = _t1767
                    if deconstruct_result1038 is not None:
                        assert deconstruct_result1038 is not None
                        unwrapped1039 = deconstruct_result1038
                        self.pretty_int_type(unwrapped1039)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("float_type"):
                            _t1768 = _dollar_dollar.float_type
                        else:
                            _t1768 = None
                        deconstruct_result1036 = _t1768
                        if deconstruct_result1036 is not None:
                            assert deconstruct_result1036 is not None
                            unwrapped1037 = deconstruct_result1036
                            self.pretty_float_type(unwrapped1037)
                        else:
                            _dollar_dollar = msg
                            if _dollar_dollar.HasField("uint128_type"):
                                _t1769 = _dollar_dollar.uint128_type
                            else:
                                _t1769 = None
                            deconstruct_result1034 = _t1769
                            if deconstruct_result1034 is not None:
                                assert deconstruct_result1034 is not None
                                unwrapped1035 = deconstruct_result1034
                                self.pretty_uint128_type(unwrapped1035)
                            else:
                                _dollar_dollar = msg
                                if _dollar_dollar.HasField("int128_type"):
                                    _t1770 = _dollar_dollar.int128_type
                                else:
                                    _t1770 = None
                                deconstruct_result1032 = _t1770
                                if deconstruct_result1032 is not None:
                                    assert deconstruct_result1032 is not None
                                    unwrapped1033 = deconstruct_result1032
                                    self.pretty_int128_type(unwrapped1033)
                                else:
                                    _dollar_dollar = msg
                                    if _dollar_dollar.HasField("date_type"):
                                        _t1771 = _dollar_dollar.date_type
                                    else:
                                        _t1771 = None
                                    deconstruct_result1030 = _t1771
                                    if deconstruct_result1030 is not None:
                                        assert deconstruct_result1030 is not None
                                        unwrapped1031 = deconstruct_result1030
                                        self.pretty_date_type(unwrapped1031)
                                    else:
                                        _dollar_dollar = msg
                                        if _dollar_dollar.HasField("datetime_type"):
                                            _t1772 = _dollar_dollar.datetime_type
                                        else:
                                            _t1772 = None
                                        deconstruct_result1028 = _t1772
                                        if deconstruct_result1028 is not None:
                                            assert deconstruct_result1028 is not None
                                            unwrapped1029 = deconstruct_result1028
                                            self.pretty_datetime_type(unwrapped1029)
                                        else:
                                            _dollar_dollar = msg
                                            if _dollar_dollar.HasField("missing_type"):
                                                _t1773 = _dollar_dollar.missing_type
                                            else:
                                                _t1773 = None
                                            deconstruct_result1026 = _t1773
                                            if deconstruct_result1026 is not None:
                                                assert deconstruct_result1026 is not None
                                                unwrapped1027 = deconstruct_result1026
                                                self.pretty_missing_type(unwrapped1027)
                                            else:
                                                _dollar_dollar = msg
                                                if _dollar_dollar.HasField("decimal_type"):
                                                    _t1774 = _dollar_dollar.decimal_type
                                                else:
                                                    _t1774 = None
                                                deconstruct_result1024 = _t1774
                                                if deconstruct_result1024 is not None:
                                                    assert deconstruct_result1024 is not None
                                                    unwrapped1025 = deconstruct_result1024
                                                    self.pretty_decimal_type(unwrapped1025)
                                                else:
                                                    _dollar_dollar = msg
                                                    if _dollar_dollar.HasField("boolean_type"):
                                                        _t1775 = _dollar_dollar.boolean_type
                                                    else:
                                                        _t1775 = None
                                                    deconstruct_result1022 = _t1775
                                                    if deconstruct_result1022 is not None:
                                                        assert deconstruct_result1022 is not None
                                                        unwrapped1023 = deconstruct_result1022
                                                        self.pretty_boolean_type(unwrapped1023)
                                                    else:
                                                        _dollar_dollar = msg
                                                        if _dollar_dollar.HasField("int32_type"):
                                                            _t1776 = _dollar_dollar.int32_type
                                                        else:
                                                            _t1776 = None
                                                        deconstruct_result1020 = _t1776
                                                        if deconstruct_result1020 is not None:
                                                            assert deconstruct_result1020 is not None
                                                            unwrapped1021 = deconstruct_result1020
                                                            self.pretty_int32_type(unwrapped1021)
                                                        else:
                                                            _dollar_dollar = msg
                                                            if _dollar_dollar.HasField("float32_type"):
                                                                _t1777 = _dollar_dollar.float32_type
                                                            else:
                                                                _t1777 = None
                                                            deconstruct_result1018 = _t1777
                                                            if deconstruct_result1018 is not None:
                                                                assert deconstruct_result1018 is not None
                                                                unwrapped1019 = deconstruct_result1018
                                                                self.pretty_float32_type(unwrapped1019)
                                                            else:
                                                                _dollar_dollar = msg
                                                                if _dollar_dollar.HasField("uint32_type"):
                                                                    _t1778 = _dollar_dollar.uint32_type
                                                                else:
                                                                    _t1778 = None
                                                                deconstruct_result1016 = _t1778
                                                                if deconstruct_result1016 is not None:
                                                                    assert deconstruct_result1016 is not None
                                                                    unwrapped1017 = deconstruct_result1016
                                                                    self.pretty_uint32_type(unwrapped1017)
                                                                else:
                                                                    _dollar_dollar = msg
                                                                    if _dollar_dollar.HasField("fixed_type"):
                                                                        _t1779 = _dollar_dollar.fixed_type
                                                                    else:
                                                                        _t1779 = None
                                                                    deconstruct_result1014 = _t1779
                                                                    if deconstruct_result1014 is not None:
                                                                        assert deconstruct_result1014 is not None
                                                                        unwrapped1015 = deconstruct_result1014
                                                                        self.pretty_fixed_type(unwrapped1015)
                                                                    else:
                                                                        raise ParseError("No matching rule for type")

    def pretty_unspecified_type(self, msg: logic_pb2.UnspecifiedType):
        fields1045 = msg
        self.write("UNKNOWN")

    def pretty_string_type(self, msg: logic_pb2.StringType):
        fields1046 = msg
        self.write("STRING")

    def pretty_int_type(self, msg: logic_pb2.IntType):
        fields1047 = msg
        self.write("INT")

    def pretty_float_type(self, msg: logic_pb2.FloatType):
        fields1048 = msg
        self.write("FLOAT")

    def pretty_uint128_type(self, msg: logic_pb2.UInt128Type):
        fields1049 = msg
        self.write("UINT128")

    def pretty_int128_type(self, msg: logic_pb2.Int128Type):
        fields1050 = msg
        self.write("INT128")

    def pretty_date_type(self, msg: logic_pb2.DateType):
        fields1051 = msg
        self.write("DATE")

    def pretty_datetime_type(self, msg: logic_pb2.DateTimeType):
        fields1052 = msg
        self.write("DATETIME")

    def pretty_missing_type(self, msg: logic_pb2.MissingType):
        fields1053 = msg
        self.write("MISSING")

    def pretty_decimal_type(self, msg: logic_pb2.DecimalType):
        flat1058 = self._try_flat(msg, self.pretty_decimal_type)
        if flat1058 is not None:
            assert flat1058 is not None
            self.write(flat1058)
            return None
        else:
            _dollar_dollar = msg
            fields1054 = (int(_dollar_dollar.precision), int(_dollar_dollar.scale),)
            assert fields1054 is not None
            unwrapped_fields1055 = fields1054
            self.write("(DECIMAL")
            self.indent_sexp()
            self.newline()
            field1056 = unwrapped_fields1055[0]
            self.write(str(field1056))
            self.newline()
            field1057 = unwrapped_fields1055[1]
            self.write(str(field1057))
            self.dedent()
            self.write(")")

    def pretty_boolean_type(self, msg: logic_pb2.BooleanType):
        fields1059 = msg
        self.write("BOOLEAN")

    def pretty_int32_type(self, msg: logic_pb2.Int32Type):
        fields1060 = msg
        self.write("INT32")

    def pretty_float32_type(self, msg: logic_pb2.Float32Type):
        fields1061 = msg
        self.write("FLOAT32")

    def pretty_uint32_type(self, msg: logic_pb2.UInt32Type):
        fields1062 = msg
        self.write("UINT32")

    def pretty_fixed_type(self, msg: logic_pb2.FixedType):
        flat1065 = self._try_flat(msg, self.pretty_fixed_type)
        if flat1065 is not None:
            assert flat1065 is not None
            self.write(flat1065)
            return None
        else:
            _dollar_dollar = msg
            fields1063 = int(_dollar_dollar.length)
            assert fields1063 is not None
            unwrapped_fields1064 = fields1063
            self.write("(FIXED")
            self.indent_sexp()
            self.newline()
            self.write(str(unwrapped_fields1064))
            self.dedent()
            self.write(")")

    def pretty_value_bindings(self, msg: Sequence[logic_pb2.Binding]):
        flat1069 = self._try_flat(msg, self.pretty_value_bindings)
        if flat1069 is not None:
            assert flat1069 is not None
            self.write(flat1069)
            return None
        else:
            fields1066 = msg
            self.write("|")
            if not len(fields1066) == 0:
                self.write(" ")
                for i1068, elem1067 in enumerate(fields1066):
                    if (i1068 > 0):
                        self.newline()
                    self.pretty_binding(elem1067)

    def pretty_formula(self, msg: logic_pb2.Formula):
        flat1096 = self._try_flat(msg, self.pretty_formula)
        if flat1096 is not None:
            assert flat1096 is not None
            self.write(flat1096)
            return None
        else:
            _dollar_dollar = msg
            if (_dollar_dollar.HasField("conjunction") and len(_dollar_dollar.conjunction.args) == 0):
                _t1780 = _dollar_dollar.conjunction
            else:
                _t1780 = None
            deconstruct_result1094 = _t1780
            if deconstruct_result1094 is not None:
                assert deconstruct_result1094 is not None
                unwrapped1095 = deconstruct_result1094
                self.pretty_true(unwrapped1095)
            else:
                _dollar_dollar = msg
                if (_dollar_dollar.HasField("disjunction") and len(_dollar_dollar.disjunction.args) == 0):
                    _t1781 = _dollar_dollar.disjunction
                else:
                    _t1781 = None
                deconstruct_result1092 = _t1781
                if deconstruct_result1092 is not None:
                    assert deconstruct_result1092 is not None
                    unwrapped1093 = deconstruct_result1092
                    self.pretty_false(unwrapped1093)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("exists"):
                        _t1782 = _dollar_dollar.exists
                    else:
                        _t1782 = None
                    deconstruct_result1090 = _t1782
                    if deconstruct_result1090 is not None:
                        assert deconstruct_result1090 is not None
                        unwrapped1091 = deconstruct_result1090
                        self.pretty_exists(unwrapped1091)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("reduce"):
                            _t1783 = _dollar_dollar.reduce
                        else:
                            _t1783 = None
                        deconstruct_result1088 = _t1783
                        if deconstruct_result1088 is not None:
                            assert deconstruct_result1088 is not None
                            unwrapped1089 = deconstruct_result1088
                            self.pretty_reduce(unwrapped1089)
                        else:
                            _dollar_dollar = msg
                            if (_dollar_dollar.HasField("conjunction") and not len(_dollar_dollar.conjunction.args) == 0):
                                _t1784 = _dollar_dollar.conjunction
                            else:
                                _t1784 = None
                            deconstruct_result1086 = _t1784
                            if deconstruct_result1086 is not None:
                                assert deconstruct_result1086 is not None
                                unwrapped1087 = deconstruct_result1086
                                self.pretty_conjunction(unwrapped1087)
                            else:
                                _dollar_dollar = msg
                                if (_dollar_dollar.HasField("disjunction") and not len(_dollar_dollar.disjunction.args) == 0):
                                    _t1785 = _dollar_dollar.disjunction
                                else:
                                    _t1785 = None
                                deconstruct_result1084 = _t1785
                                if deconstruct_result1084 is not None:
                                    assert deconstruct_result1084 is not None
                                    unwrapped1085 = deconstruct_result1084
                                    self.pretty_disjunction(unwrapped1085)
                                else:
                                    _dollar_dollar = msg
                                    if _dollar_dollar.HasField("not"):
                                        _t1786 = getattr(_dollar_dollar, 'not')
                                    else:
                                        _t1786 = None
                                    deconstruct_result1082 = _t1786
                                    if deconstruct_result1082 is not None:
                                        assert deconstruct_result1082 is not None
                                        unwrapped1083 = deconstruct_result1082
                                        self.pretty_not(unwrapped1083)
                                    else:
                                        _dollar_dollar = msg
                                        if _dollar_dollar.HasField("ffi"):
                                            _t1787 = _dollar_dollar.ffi
                                        else:
                                            _t1787 = None
                                        deconstruct_result1080 = _t1787
                                        if deconstruct_result1080 is not None:
                                            assert deconstruct_result1080 is not None
                                            unwrapped1081 = deconstruct_result1080
                                            self.pretty_ffi(unwrapped1081)
                                        else:
                                            _dollar_dollar = msg
                                            if _dollar_dollar.HasField("atom"):
                                                _t1788 = _dollar_dollar.atom
                                            else:
                                                _t1788 = None
                                            deconstruct_result1078 = _t1788
                                            if deconstruct_result1078 is not None:
                                                assert deconstruct_result1078 is not None
                                                unwrapped1079 = deconstruct_result1078
                                                self.pretty_atom(unwrapped1079)
                                            else:
                                                _dollar_dollar = msg
                                                if _dollar_dollar.HasField("pragma"):
                                                    _t1789 = _dollar_dollar.pragma
                                                else:
                                                    _t1789 = None
                                                deconstruct_result1076 = _t1789
                                                if deconstruct_result1076 is not None:
                                                    assert deconstruct_result1076 is not None
                                                    unwrapped1077 = deconstruct_result1076
                                                    self.pretty_pragma(unwrapped1077)
                                                else:
                                                    _dollar_dollar = msg
                                                    if _dollar_dollar.HasField("primitive"):
                                                        _t1790 = _dollar_dollar.primitive
                                                    else:
                                                        _t1790 = None
                                                    deconstruct_result1074 = _t1790
                                                    if deconstruct_result1074 is not None:
                                                        assert deconstruct_result1074 is not None
                                                        unwrapped1075 = deconstruct_result1074
                                                        self.pretty_primitive(unwrapped1075)
                                                    else:
                                                        _dollar_dollar = msg
                                                        if _dollar_dollar.HasField("rel_atom"):
                                                            _t1791 = _dollar_dollar.rel_atom
                                                        else:
                                                            _t1791 = None
                                                        deconstruct_result1072 = _t1791
                                                        if deconstruct_result1072 is not None:
                                                            assert deconstruct_result1072 is not None
                                                            unwrapped1073 = deconstruct_result1072
                                                            self.pretty_rel_atom(unwrapped1073)
                                                        else:
                                                            _dollar_dollar = msg
                                                            if _dollar_dollar.HasField("cast"):
                                                                _t1792 = _dollar_dollar.cast
                                                            else:
                                                                _t1792 = None
                                                            deconstruct_result1070 = _t1792
                                                            if deconstruct_result1070 is not None:
                                                                assert deconstruct_result1070 is not None
                                                                unwrapped1071 = deconstruct_result1070
                                                                self.pretty_cast(unwrapped1071)
                                                            else:
                                                                raise ParseError("No matching rule for formula")

    def pretty_true(self, msg: logic_pb2.Conjunction):
        fields1097 = msg
        self.write("(true)")

    def pretty_false(self, msg: logic_pb2.Disjunction):
        fields1098 = msg
        self.write("(false)")

    def pretty_exists(self, msg: logic_pb2.Exists):
        flat1103 = self._try_flat(msg, self.pretty_exists)
        if flat1103 is not None:
            assert flat1103 is not None
            self.write(flat1103)
            return None
        else:
            _dollar_dollar = msg
            _t1793 = self.deconstruct_bindings(_dollar_dollar.body)
            fields1099 = (_t1793, _dollar_dollar.body.value,)
            assert fields1099 is not None
            unwrapped_fields1100 = fields1099
            self.write("(exists")
            self.indent_sexp()
            self.newline()
            field1101 = unwrapped_fields1100[0]
            self.pretty_bindings(field1101)
            self.newline()
            field1102 = unwrapped_fields1100[1]
            self.pretty_formula(field1102)
            self.dedent()
            self.write(")")

    def pretty_reduce(self, msg: logic_pb2.Reduce):
        flat1109 = self._try_flat(msg, self.pretty_reduce)
        if flat1109 is not None:
            assert flat1109 is not None
            self.write(flat1109)
            return None
        else:
            _dollar_dollar = msg
            fields1104 = (_dollar_dollar.op, _dollar_dollar.body, _dollar_dollar.terms,)
            assert fields1104 is not None
            unwrapped_fields1105 = fields1104
            self.write("(reduce")
            self.indent_sexp()
            self.newline()
            field1106 = unwrapped_fields1105[0]
            self.pretty_abstraction(field1106)
            self.newline()
            field1107 = unwrapped_fields1105[1]
            self.pretty_abstraction(field1107)
            self.newline()
            field1108 = unwrapped_fields1105[2]
            self.pretty_terms(field1108)
            self.dedent()
            self.write(")")

    def pretty_terms(self, msg: Sequence[logic_pb2.Term]):
        flat1113 = self._try_flat(msg, self.pretty_terms)
        if flat1113 is not None:
            assert flat1113 is not None
            self.write(flat1113)
            return None
        else:
            fields1110 = msg
            self.write("(terms")
            self.indent_sexp()
            if not len(fields1110) == 0:
                self.newline()
                for i1112, elem1111 in enumerate(fields1110):
                    if (i1112 > 0):
                        self.newline()
                    self.pretty_term(elem1111)
            self.dedent()
            self.write(")")

    def pretty_term(self, msg: logic_pb2.Term):
        flat1118 = self._try_flat(msg, self.pretty_term)
        if flat1118 is not None:
            assert flat1118 is not None
            self.write(flat1118)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("var"):
                _t1794 = _dollar_dollar.var
            else:
                _t1794 = None
            deconstruct_result1116 = _t1794
            if deconstruct_result1116 is not None:
                assert deconstruct_result1116 is not None
                unwrapped1117 = deconstruct_result1116
                self.pretty_var(unwrapped1117)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("constant"):
                    _t1795 = _dollar_dollar.constant
                else:
                    _t1795 = None
                deconstruct_result1114 = _t1795
                if deconstruct_result1114 is not None:
                    assert deconstruct_result1114 is not None
                    unwrapped1115 = deconstruct_result1114
                    self.pretty_value(unwrapped1115)
                else:
                    raise ParseError("No matching rule for term")

    def pretty_var(self, msg: logic_pb2.Var):
        flat1121 = self._try_flat(msg, self.pretty_var)
        if flat1121 is not None:
            assert flat1121 is not None
            self.write(flat1121)
            return None
        else:
            _dollar_dollar = msg
            fields1119 = _dollar_dollar.name
            assert fields1119 is not None
            unwrapped_fields1120 = fields1119
            self.write(unwrapped_fields1120)

    def pretty_value(self, msg: logic_pb2.Value):
        flat1147 = self._try_flat(msg, self.pretty_value)
        if flat1147 is not None:
            assert flat1147 is not None
            self.write(flat1147)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("date_value"):
                _t1796 = _dollar_dollar.date_value
            else:
                _t1796 = None
            deconstruct_result1145 = _t1796
            if deconstruct_result1145 is not None:
                assert deconstruct_result1145 is not None
                unwrapped1146 = deconstruct_result1145
                self.pretty_date(unwrapped1146)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("datetime_value"):
                    _t1797 = _dollar_dollar.datetime_value
                else:
                    _t1797 = None
                deconstruct_result1143 = _t1797
                if deconstruct_result1143 is not None:
                    assert deconstruct_result1143 is not None
                    unwrapped1144 = deconstruct_result1143
                    self.pretty_datetime(unwrapped1144)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("string_value"):
                        _t1798 = _dollar_dollar.string_value
                    else:
                        _t1798 = None
                    deconstruct_result1141 = _t1798
                    if deconstruct_result1141 is not None:
                        assert deconstruct_result1141 is not None
                        unwrapped1142 = deconstruct_result1141
                        self.write(self.format_string_value(unwrapped1142))
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("int32_value"):
                            _t1799 = _dollar_dollar.int32_value
                        else:
                            _t1799 = None
                        deconstruct_result1139 = _t1799
                        if deconstruct_result1139 is not None:
                            assert deconstruct_result1139 is not None
                            unwrapped1140 = deconstruct_result1139
                            self.write((str(unwrapped1140) + 'i32'))
                        else:
                            _dollar_dollar = msg
                            if _dollar_dollar.HasField("int_value"):
                                _t1800 = _dollar_dollar.int_value
                            else:
                                _t1800 = None
                            deconstruct_result1137 = _t1800
                            if deconstruct_result1137 is not None:
                                assert deconstruct_result1137 is not None
                                unwrapped1138 = deconstruct_result1137
                                self.write(str(unwrapped1138))
                            else:
                                _dollar_dollar = msg
                                if _dollar_dollar.HasField("float32_value"):
                                    _t1801 = _dollar_dollar.float32_value
                                else:
                                    _t1801 = None
                                deconstruct_result1135 = _t1801
                                if deconstruct_result1135 is not None:
                                    assert deconstruct_result1135 is not None
                                    unwrapped1136 = deconstruct_result1135
                                    self.write(self.format_float32_literal(unwrapped1136))
                                else:
                                    _dollar_dollar = msg
                                    if _dollar_dollar.HasField("float_value"):
                                        _t1802 = _dollar_dollar.float_value
                                    else:
                                        _t1802 = None
                                    deconstruct_result1133 = _t1802
                                    if deconstruct_result1133 is not None:
                                        assert deconstruct_result1133 is not None
                                        unwrapped1134 = deconstruct_result1133
                                        self.write(str(unwrapped1134))
                                    else:
                                        _dollar_dollar = msg
                                        if _dollar_dollar.HasField("uint32_value"):
                                            _t1803 = _dollar_dollar.uint32_value
                                        else:
                                            _t1803 = None
                                        deconstruct_result1131 = _t1803
                                        if deconstruct_result1131 is not None:
                                            assert deconstruct_result1131 is not None
                                            unwrapped1132 = deconstruct_result1131
                                            self.write((str(unwrapped1132) + 'u32'))
                                        else:
                                            _dollar_dollar = msg
                                            if _dollar_dollar.HasField("uint128_value"):
                                                _t1804 = _dollar_dollar.uint128_value
                                            else:
                                                _t1804 = None
                                            deconstruct_result1129 = _t1804
                                            if deconstruct_result1129 is not None:
                                                assert deconstruct_result1129 is not None
                                                unwrapped1130 = deconstruct_result1129
                                                self.write(self.format_uint128(unwrapped1130))
                                            else:
                                                _dollar_dollar = msg
                                                if _dollar_dollar.HasField("int128_value"):
                                                    _t1805 = _dollar_dollar.int128_value
                                                else:
                                                    _t1805 = None
                                                deconstruct_result1127 = _t1805
                                                if deconstruct_result1127 is not None:
                                                    assert deconstruct_result1127 is not None
                                                    unwrapped1128 = deconstruct_result1127
                                                    self.write(self.format_int128(unwrapped1128))
                                                else:
                                                    _dollar_dollar = msg
                                                    if _dollar_dollar.HasField("decimal_value"):
                                                        _t1806 = _dollar_dollar.decimal_value
                                                    else:
                                                        _t1806 = None
                                                    deconstruct_result1125 = _t1806
                                                    if deconstruct_result1125 is not None:
                                                        assert deconstruct_result1125 is not None
                                                        unwrapped1126 = deconstruct_result1125
                                                        self.write(self.format_decimal(unwrapped1126))
                                                    else:
                                                        _dollar_dollar = msg
                                                        if _dollar_dollar.HasField("boolean_value"):
                                                            _t1807 = _dollar_dollar.boolean_value
                                                        else:
                                                            _t1807 = None
                                                        deconstruct_result1123 = _t1807
                                                        if deconstruct_result1123 is not None:
                                                            assert deconstruct_result1123 is not None
                                                            unwrapped1124 = deconstruct_result1123
                                                            self.pretty_boolean_value(unwrapped1124)
                                                        else:
                                                            fields1122 = msg
                                                            self.write("missing")

    def pretty_date(self, msg: logic_pb2.DateValue):
        flat1153 = self._try_flat(msg, self.pretty_date)
        if flat1153 is not None:
            assert flat1153 is not None
            self.write(flat1153)
            return None
        else:
            _dollar_dollar = msg
            fields1148 = (int(_dollar_dollar.year), int(_dollar_dollar.month), int(_dollar_dollar.day),)
            assert fields1148 is not None
            unwrapped_fields1149 = fields1148
            self.write("(date")
            self.indent_sexp()
            self.newline()
            field1150 = unwrapped_fields1149[0]
            self.write(str(field1150))
            self.newline()
            field1151 = unwrapped_fields1149[1]
            self.write(str(field1151))
            self.newline()
            field1152 = unwrapped_fields1149[2]
            self.write(str(field1152))
            self.dedent()
            self.write(")")

    def pretty_datetime(self, msg: logic_pb2.DateTimeValue):
        flat1164 = self._try_flat(msg, self.pretty_datetime)
        if flat1164 is not None:
            assert flat1164 is not None
            self.write(flat1164)
            return None
        else:
            _dollar_dollar = msg
            fields1154 = (int(_dollar_dollar.year), int(_dollar_dollar.month), int(_dollar_dollar.day), int(_dollar_dollar.hour), int(_dollar_dollar.minute), int(_dollar_dollar.second), int(_dollar_dollar.microsecond),)
            assert fields1154 is not None
            unwrapped_fields1155 = fields1154
            self.write("(datetime")
            self.indent_sexp()
            self.newline()
            field1156 = unwrapped_fields1155[0]
            self.write(str(field1156))
            self.newline()
            field1157 = unwrapped_fields1155[1]
            self.write(str(field1157))
            self.newline()
            field1158 = unwrapped_fields1155[2]
            self.write(str(field1158))
            self.newline()
            field1159 = unwrapped_fields1155[3]
            self.write(str(field1159))
            self.newline()
            field1160 = unwrapped_fields1155[4]
            self.write(str(field1160))
            self.newline()
            field1161 = unwrapped_fields1155[5]
            self.write(str(field1161))
            field1162 = unwrapped_fields1155[6]
            if field1162 is not None:
                self.newline()
                assert field1162 is not None
                opt_val1163 = field1162
                self.write(str(opt_val1163))
            self.dedent()
            self.write(")")

    def pretty_conjunction(self, msg: logic_pb2.Conjunction):
        flat1169 = self._try_flat(msg, self.pretty_conjunction)
        if flat1169 is not None:
            assert flat1169 is not None
            self.write(flat1169)
            return None
        else:
            _dollar_dollar = msg
            fields1165 = _dollar_dollar.args
            assert fields1165 is not None
            unwrapped_fields1166 = fields1165
            self.write("(and")
            self.indent_sexp()
            if not len(unwrapped_fields1166) == 0:
                self.newline()
                for i1168, elem1167 in enumerate(unwrapped_fields1166):
                    if (i1168 > 0):
                        self.newline()
                    self.pretty_formula(elem1167)
            self.dedent()
            self.write(")")

    def pretty_disjunction(self, msg: logic_pb2.Disjunction):
        flat1174 = self._try_flat(msg, self.pretty_disjunction)
        if flat1174 is not None:
            assert flat1174 is not None
            self.write(flat1174)
            return None
        else:
            _dollar_dollar = msg
            fields1170 = _dollar_dollar.args
            assert fields1170 is not None
            unwrapped_fields1171 = fields1170
            self.write("(or")
            self.indent_sexp()
            if not len(unwrapped_fields1171) == 0:
                self.newline()
                for i1173, elem1172 in enumerate(unwrapped_fields1171):
                    if (i1173 > 0):
                        self.newline()
                    self.pretty_formula(elem1172)
            self.dedent()
            self.write(")")

    def pretty_not(self, msg: logic_pb2.Not):
        flat1177 = self._try_flat(msg, self.pretty_not)
        if flat1177 is not None:
            assert flat1177 is not None
            self.write(flat1177)
            return None
        else:
            _dollar_dollar = msg
            fields1175 = _dollar_dollar.arg
            assert fields1175 is not None
            unwrapped_fields1176 = fields1175
            self.write("(not")
            self.indent_sexp()
            self.newline()
            self.pretty_formula(unwrapped_fields1176)
            self.dedent()
            self.write(")")

    def pretty_ffi(self, msg: logic_pb2.FFI):
        flat1183 = self._try_flat(msg, self.pretty_ffi)
        if flat1183 is not None:
            assert flat1183 is not None
            self.write(flat1183)
            return None
        else:
            _dollar_dollar = msg
            fields1178 = (_dollar_dollar.name, _dollar_dollar.args, _dollar_dollar.terms,)
            assert fields1178 is not None
            unwrapped_fields1179 = fields1178
            self.write("(ffi")
            self.indent_sexp()
            self.newline()
            field1180 = unwrapped_fields1179[0]
            self.pretty_name(field1180)
            self.newline()
            field1181 = unwrapped_fields1179[1]
            self.pretty_ffi_args(field1181)
            self.newline()
            field1182 = unwrapped_fields1179[2]
            self.pretty_terms(field1182)
            self.dedent()
            self.write(")")

    def pretty_name(self, msg: str):
        flat1185 = self._try_flat(msg, self.pretty_name)
        if flat1185 is not None:
            assert flat1185 is not None
            self.write(flat1185)
            return None
        else:
            fields1184 = msg
            self.write(":")
            self.write(fields1184)

    def pretty_ffi_args(self, msg: Sequence[logic_pb2.Abstraction]):
        flat1189 = self._try_flat(msg, self.pretty_ffi_args)
        if flat1189 is not None:
            assert flat1189 is not None
            self.write(flat1189)
            return None
        else:
            fields1186 = msg
            self.write("(args")
            self.indent_sexp()
            if not len(fields1186) == 0:
                self.newline()
                for i1188, elem1187 in enumerate(fields1186):
                    if (i1188 > 0):
                        self.newline()
                    self.pretty_abstraction(elem1187)
            self.dedent()
            self.write(")")

    def pretty_atom(self, msg: logic_pb2.Atom):
        flat1196 = self._try_flat(msg, self.pretty_atom)
        if flat1196 is not None:
            assert flat1196 is not None
            self.write(flat1196)
            return None
        else:
            _dollar_dollar = msg
            fields1190 = (_dollar_dollar.name, _dollar_dollar.terms,)
            assert fields1190 is not None
            unwrapped_fields1191 = fields1190
            self.write("(atom")
            self.indent_sexp()
            self.newline()
            field1192 = unwrapped_fields1191[0]
            self.pretty_relation_id(field1192)
            field1193 = unwrapped_fields1191[1]
            if not len(field1193) == 0:
                self.newline()
                for i1195, elem1194 in enumerate(field1193):
                    if (i1195 > 0):
                        self.newline()
                    self.pretty_term(elem1194)
            self.dedent()
            self.write(")")

    def pretty_pragma(self, msg: logic_pb2.Pragma):
        flat1203 = self._try_flat(msg, self.pretty_pragma)
        if flat1203 is not None:
            assert flat1203 is not None
            self.write(flat1203)
            return None
        else:
            _dollar_dollar = msg
            fields1197 = (_dollar_dollar.name, _dollar_dollar.terms,)
            assert fields1197 is not None
            unwrapped_fields1198 = fields1197
            self.write("(pragma")
            self.indent_sexp()
            self.newline()
            field1199 = unwrapped_fields1198[0]
            self.pretty_name(field1199)
            field1200 = unwrapped_fields1198[1]
            if not len(field1200) == 0:
                self.newline()
                for i1202, elem1201 in enumerate(field1200):
                    if (i1202 > 0):
                        self.newline()
                    self.pretty_term(elem1201)
            self.dedent()
            self.write(")")

    def pretty_primitive(self, msg: logic_pb2.Primitive):
        flat1219 = self._try_flat(msg, self.pretty_primitive)
        if flat1219 is not None:
            assert flat1219 is not None
            self.write(flat1219)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_eq":
                _t1808 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
            else:
                _t1808 = None
            guard_result1218 = _t1808
            if guard_result1218 is not None:
                self.pretty_eq(msg)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.name == "rel_primitive_lt_monotype":
                    _t1809 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
                else:
                    _t1809 = None
                guard_result1217 = _t1809
                if guard_result1217 is not None:
                    self.pretty_lt(msg)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.name == "rel_primitive_lt_eq_monotype":
                        _t1810 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
                    else:
                        _t1810 = None
                    guard_result1216 = _t1810
                    if guard_result1216 is not None:
                        self.pretty_lt_eq(msg)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.name == "rel_primitive_gt_monotype":
                            _t1811 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
                        else:
                            _t1811 = None
                        guard_result1215 = _t1811
                        if guard_result1215 is not None:
                            self.pretty_gt(msg)
                        else:
                            _dollar_dollar = msg
                            if _dollar_dollar.name == "rel_primitive_gt_eq_monotype":
                                _t1812 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
                            else:
                                _t1812 = None
                            guard_result1214 = _t1812
                            if guard_result1214 is not None:
                                self.pretty_gt_eq(msg)
                            else:
                                _dollar_dollar = msg
                                if _dollar_dollar.name == "rel_primitive_add_monotype":
                                    _t1813 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
                                else:
                                    _t1813 = None
                                guard_result1213 = _t1813
                                if guard_result1213 is not None:
                                    self.pretty_add(msg)
                                else:
                                    _dollar_dollar = msg
                                    if _dollar_dollar.name == "rel_primitive_subtract_monotype":
                                        _t1814 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
                                    else:
                                        _t1814 = None
                                    guard_result1212 = _t1814
                                    if guard_result1212 is not None:
                                        self.pretty_minus(msg)
                                    else:
                                        _dollar_dollar = msg
                                        if _dollar_dollar.name == "rel_primitive_multiply_monotype":
                                            _t1815 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
                                        else:
                                            _t1815 = None
                                        guard_result1211 = _t1815
                                        if guard_result1211 is not None:
                                            self.pretty_multiply(msg)
                                        else:
                                            _dollar_dollar = msg
                                            if _dollar_dollar.name == "rel_primitive_divide_monotype":
                                                _t1816 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
                                            else:
                                                _t1816 = None
                                            guard_result1210 = _t1816
                                            if guard_result1210 is not None:
                                                self.pretty_divide(msg)
                                            else:
                                                _dollar_dollar = msg
                                                fields1204 = (_dollar_dollar.name, _dollar_dollar.terms,)
                                                assert fields1204 is not None
                                                unwrapped_fields1205 = fields1204
                                                self.write("(primitive")
                                                self.indent_sexp()
                                                self.newline()
                                                field1206 = unwrapped_fields1205[0]
                                                self.pretty_name(field1206)
                                                field1207 = unwrapped_fields1205[1]
                                                if not len(field1207) == 0:
                                                    self.newline()
                                                    for i1209, elem1208 in enumerate(field1207):
                                                        if (i1209 > 0):
                                                            self.newline()
                                                        self.pretty_rel_term(elem1208)
                                                self.dedent()
                                                self.write(")")

    def pretty_eq(self, msg: logic_pb2.Primitive):
        flat1224 = self._try_flat(msg, self.pretty_eq)
        if flat1224 is not None:
            assert flat1224 is not None
            self.write(flat1224)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_eq":
                _t1817 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
            else:
                _t1817 = None
            fields1220 = _t1817
            assert fields1220 is not None
            unwrapped_fields1221 = fields1220
            self.write("(=")
            self.indent_sexp()
            self.newline()
            field1222 = unwrapped_fields1221[0]
            self.pretty_term(field1222)
            self.newline()
            field1223 = unwrapped_fields1221[1]
            self.pretty_term(field1223)
            self.dedent()
            self.write(")")

    def pretty_lt(self, msg: logic_pb2.Primitive):
        flat1229 = self._try_flat(msg, self.pretty_lt)
        if flat1229 is not None:
            assert flat1229 is not None
            self.write(flat1229)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_lt_monotype":
                _t1818 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
            else:
                _t1818 = None
            fields1225 = _t1818
            assert fields1225 is not None
            unwrapped_fields1226 = fields1225
            self.write("(<")
            self.indent_sexp()
            self.newline()
            field1227 = unwrapped_fields1226[0]
            self.pretty_term(field1227)
            self.newline()
            field1228 = unwrapped_fields1226[1]
            self.pretty_term(field1228)
            self.dedent()
            self.write(")")

    def pretty_lt_eq(self, msg: logic_pb2.Primitive):
        flat1234 = self._try_flat(msg, self.pretty_lt_eq)
        if flat1234 is not None:
            assert flat1234 is not None
            self.write(flat1234)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_lt_eq_monotype":
                _t1819 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
            else:
                _t1819 = None
            fields1230 = _t1819
            assert fields1230 is not None
            unwrapped_fields1231 = fields1230
            self.write("(<=")
            self.indent_sexp()
            self.newline()
            field1232 = unwrapped_fields1231[0]
            self.pretty_term(field1232)
            self.newline()
            field1233 = unwrapped_fields1231[1]
            self.pretty_term(field1233)
            self.dedent()
            self.write(")")

    def pretty_gt(self, msg: logic_pb2.Primitive):
        flat1239 = self._try_flat(msg, self.pretty_gt)
        if flat1239 is not None:
            assert flat1239 is not None
            self.write(flat1239)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_gt_monotype":
                _t1820 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
            else:
                _t1820 = None
            fields1235 = _t1820
            assert fields1235 is not None
            unwrapped_fields1236 = fields1235
            self.write("(>")
            self.indent_sexp()
            self.newline()
            field1237 = unwrapped_fields1236[0]
            self.pretty_term(field1237)
            self.newline()
            field1238 = unwrapped_fields1236[1]
            self.pretty_term(field1238)
            self.dedent()
            self.write(")")

    def pretty_gt_eq(self, msg: logic_pb2.Primitive):
        flat1244 = self._try_flat(msg, self.pretty_gt_eq)
        if flat1244 is not None:
            assert flat1244 is not None
            self.write(flat1244)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_gt_eq_monotype":
                _t1821 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term,)
            else:
                _t1821 = None
            fields1240 = _t1821
            assert fields1240 is not None
            unwrapped_fields1241 = fields1240
            self.write("(>=")
            self.indent_sexp()
            self.newline()
            field1242 = unwrapped_fields1241[0]
            self.pretty_term(field1242)
            self.newline()
            field1243 = unwrapped_fields1241[1]
            self.pretty_term(field1243)
            self.dedent()
            self.write(")")

    def pretty_add(self, msg: logic_pb2.Primitive):
        flat1250 = self._try_flat(msg, self.pretty_add)
        if flat1250 is not None:
            assert flat1250 is not None
            self.write(flat1250)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_add_monotype":
                _t1822 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
            else:
                _t1822 = None
            fields1245 = _t1822
            assert fields1245 is not None
            unwrapped_fields1246 = fields1245
            self.write("(+")
            self.indent_sexp()
            self.newline()
            field1247 = unwrapped_fields1246[0]
            self.pretty_term(field1247)
            self.newline()
            field1248 = unwrapped_fields1246[1]
            self.pretty_term(field1248)
            self.newline()
            field1249 = unwrapped_fields1246[2]
            self.pretty_term(field1249)
            self.dedent()
            self.write(")")

    def pretty_minus(self, msg: logic_pb2.Primitive):
        flat1256 = self._try_flat(msg, self.pretty_minus)
        if flat1256 is not None:
            assert flat1256 is not None
            self.write(flat1256)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_subtract_monotype":
                _t1823 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
            else:
                _t1823 = None
            fields1251 = _t1823
            assert fields1251 is not None
            unwrapped_fields1252 = fields1251
            self.write("(-")
            self.indent_sexp()
            self.newline()
            field1253 = unwrapped_fields1252[0]
            self.pretty_term(field1253)
            self.newline()
            field1254 = unwrapped_fields1252[1]
            self.pretty_term(field1254)
            self.newline()
            field1255 = unwrapped_fields1252[2]
            self.pretty_term(field1255)
            self.dedent()
            self.write(")")

    def pretty_multiply(self, msg: logic_pb2.Primitive):
        flat1262 = self._try_flat(msg, self.pretty_multiply)
        if flat1262 is not None:
            assert flat1262 is not None
            self.write(flat1262)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_multiply_monotype":
                _t1824 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
            else:
                _t1824 = None
            fields1257 = _t1824
            assert fields1257 is not None
            unwrapped_fields1258 = fields1257
            self.write("(*")
            self.indent_sexp()
            self.newline()
            field1259 = unwrapped_fields1258[0]
            self.pretty_term(field1259)
            self.newline()
            field1260 = unwrapped_fields1258[1]
            self.pretty_term(field1260)
            self.newline()
            field1261 = unwrapped_fields1258[2]
            self.pretty_term(field1261)
            self.dedent()
            self.write(")")

    def pretty_divide(self, msg: logic_pb2.Primitive):
        flat1268 = self._try_flat(msg, self.pretty_divide)
        if flat1268 is not None:
            assert flat1268 is not None
            self.write(flat1268)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name == "rel_primitive_divide_monotype":
                _t1825 = (_dollar_dollar.terms[0].term, _dollar_dollar.terms[1].term, _dollar_dollar.terms[2].term,)
            else:
                _t1825 = None
            fields1263 = _t1825
            assert fields1263 is not None
            unwrapped_fields1264 = fields1263
            self.write("(/")
            self.indent_sexp()
            self.newline()
            field1265 = unwrapped_fields1264[0]
            self.pretty_term(field1265)
            self.newline()
            field1266 = unwrapped_fields1264[1]
            self.pretty_term(field1266)
            self.newline()
            field1267 = unwrapped_fields1264[2]
            self.pretty_term(field1267)
            self.dedent()
            self.write(")")

    def pretty_rel_term(self, msg: logic_pb2.RelTerm):
        flat1273 = self._try_flat(msg, self.pretty_rel_term)
        if flat1273 is not None:
            assert flat1273 is not None
            self.write(flat1273)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("specialized_value"):
                _t1826 = _dollar_dollar.specialized_value
            else:
                _t1826 = None
            deconstruct_result1271 = _t1826
            if deconstruct_result1271 is not None:
                assert deconstruct_result1271 is not None
                unwrapped1272 = deconstruct_result1271
                self.pretty_specialized_value(unwrapped1272)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("term"):
                    _t1827 = _dollar_dollar.term
                else:
                    _t1827 = None
                deconstruct_result1269 = _t1827
                if deconstruct_result1269 is not None:
                    assert deconstruct_result1269 is not None
                    unwrapped1270 = deconstruct_result1269
                    self.pretty_term(unwrapped1270)
                else:
                    raise ParseError("No matching rule for rel_term")

    def pretty_specialized_value(self, msg: logic_pb2.Value):
        flat1275 = self._try_flat(msg, self.pretty_specialized_value)
        if flat1275 is not None:
            assert flat1275 is not None
            self.write(flat1275)
            return None
        else:
            fields1274 = msg
            self.write("#")
            self.pretty_raw_value(fields1274)

    def pretty_rel_atom(self, msg: logic_pb2.RelAtom):
        flat1282 = self._try_flat(msg, self.pretty_rel_atom)
        if flat1282 is not None:
            assert flat1282 is not None
            self.write(flat1282)
            return None
        else:
            _dollar_dollar = msg
            fields1276 = (_dollar_dollar.name, _dollar_dollar.terms,)
            assert fields1276 is not None
            unwrapped_fields1277 = fields1276
            self.write("(relatom")
            self.indent_sexp()
            self.newline()
            field1278 = unwrapped_fields1277[0]
            self.pretty_name(field1278)
            field1279 = unwrapped_fields1277[1]
            if not len(field1279) == 0:
                self.newline()
                for i1281, elem1280 in enumerate(field1279):
                    if (i1281 > 0):
                        self.newline()
                    self.pretty_rel_term(elem1280)
            self.dedent()
            self.write(")")

    def pretty_cast(self, msg: logic_pb2.Cast):
        flat1287 = self._try_flat(msg, self.pretty_cast)
        if flat1287 is not None:
            assert flat1287 is not None
            self.write(flat1287)
            return None
        else:
            _dollar_dollar = msg
            fields1283 = (_dollar_dollar.input, _dollar_dollar.result,)
            assert fields1283 is not None
            unwrapped_fields1284 = fields1283
            self.write("(cast")
            self.indent_sexp()
            self.newline()
            field1285 = unwrapped_fields1284[0]
            self.pretty_term(field1285)
            self.newline()
            field1286 = unwrapped_fields1284[1]
            self.pretty_term(field1286)
            self.dedent()
            self.write(")")

    def pretty_attrs(self, msg: Sequence[logic_pb2.Attribute]):
        flat1291 = self._try_flat(msg, self.pretty_attrs)
        if flat1291 is not None:
            assert flat1291 is not None
            self.write(flat1291)
            return None
        else:
            fields1288 = msg
            self.write("(attrs")
            self.indent_sexp()
            if not len(fields1288) == 0:
                self.newline()
                for i1290, elem1289 in enumerate(fields1288):
                    if (i1290 > 0):
                        self.newline()
                    self.pretty_attribute(elem1289)
            self.dedent()
            self.write(")")

    def pretty_attribute(self, msg: logic_pb2.Attribute):
        flat1298 = self._try_flat(msg, self.pretty_attribute)
        if flat1298 is not None:
            assert flat1298 is not None
            self.write(flat1298)
            return None
        else:
            _dollar_dollar = msg
            fields1292 = (_dollar_dollar.name, _dollar_dollar.args,)
            assert fields1292 is not None
            unwrapped_fields1293 = fields1292
            self.write("(attribute")
            self.indent_sexp()
            self.newline()
            field1294 = unwrapped_fields1293[0]
            self.pretty_name(field1294)
            field1295 = unwrapped_fields1293[1]
            if not len(field1295) == 0:
                self.newline()
                for i1297, elem1296 in enumerate(field1295):
                    if (i1297 > 0):
                        self.newline()
                    self.pretty_raw_value(elem1296)
            self.dedent()
            self.write(")")

    def pretty_algorithm(self, msg: logic_pb2.Algorithm):
        flat1307 = self._try_flat(msg, self.pretty_algorithm)
        if flat1307 is not None:
            assert flat1307 is not None
            self.write(flat1307)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1828 = _dollar_dollar.attrs
            else:
                _t1828 = None
            fields1299 = (getattr(_dollar_dollar, 'global'), _dollar_dollar.body, _t1828,)
            assert fields1299 is not None
            unwrapped_fields1300 = fields1299
            self.write("(algorithm")
            self.indent_sexp()
            field1301 = unwrapped_fields1300[0]
            if not len(field1301) == 0:
                self.newline()
                for i1303, elem1302 in enumerate(field1301):
                    if (i1303 > 0):
                        self.newline()
                    self.pretty_relation_id(elem1302)
            self.newline()
            field1304 = unwrapped_fields1300[1]
            self.pretty_script(field1304)
            field1305 = unwrapped_fields1300[2]
            if field1305 is not None:
                self.newline()
                assert field1305 is not None
                opt_val1306 = field1305
                self.pretty_attrs(opt_val1306)
            self.dedent()
            self.write(")")

    def pretty_script(self, msg: logic_pb2.Script):
        flat1312 = self._try_flat(msg, self.pretty_script)
        if flat1312 is not None:
            assert flat1312 is not None
            self.write(flat1312)
            return None
        else:
            _dollar_dollar = msg
            fields1308 = _dollar_dollar.constructs
            assert fields1308 is not None
            unwrapped_fields1309 = fields1308
            self.write("(script")
            self.indent_sexp()
            if not len(unwrapped_fields1309) == 0:
                self.newline()
                for i1311, elem1310 in enumerate(unwrapped_fields1309):
                    if (i1311 > 0):
                        self.newline()
                    self.pretty_construct(elem1310)
            self.dedent()
            self.write(")")

    def pretty_construct(self, msg: logic_pb2.Construct):
        flat1317 = self._try_flat(msg, self.pretty_construct)
        if flat1317 is not None:
            assert flat1317 is not None
            self.write(flat1317)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("loop"):
                _t1829 = _dollar_dollar.loop
            else:
                _t1829 = None
            deconstruct_result1315 = _t1829
            if deconstruct_result1315 is not None:
                assert deconstruct_result1315 is not None
                unwrapped1316 = deconstruct_result1315
                self.pretty_loop(unwrapped1316)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("instruction"):
                    _t1830 = _dollar_dollar.instruction
                else:
                    _t1830 = None
                deconstruct_result1313 = _t1830
                if deconstruct_result1313 is not None:
                    assert deconstruct_result1313 is not None
                    unwrapped1314 = deconstruct_result1313
                    self.pretty_instruction(unwrapped1314)
                else:
                    raise ParseError("No matching rule for construct")

    def pretty_loop(self, msg: logic_pb2.Loop):
        flat1324 = self._try_flat(msg, self.pretty_loop)
        if flat1324 is not None:
            assert flat1324 is not None
            self.write(flat1324)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1831 = _dollar_dollar.attrs
            else:
                _t1831 = None
            fields1318 = (_dollar_dollar.init, _dollar_dollar.body, _t1831,)
            assert fields1318 is not None
            unwrapped_fields1319 = fields1318
            self.write("(loop")
            self.indent_sexp()
            self.newline()
            field1320 = unwrapped_fields1319[0]
            self.pretty_init(field1320)
            self.newline()
            field1321 = unwrapped_fields1319[1]
            self.pretty_script(field1321)
            field1322 = unwrapped_fields1319[2]
            if field1322 is not None:
                self.newline()
                assert field1322 is not None
                opt_val1323 = field1322
                self.pretty_attrs(opt_val1323)
            self.dedent()
            self.write(")")

    def pretty_init(self, msg: Sequence[logic_pb2.Instruction]):
        flat1328 = self._try_flat(msg, self.pretty_init)
        if flat1328 is not None:
            assert flat1328 is not None
            self.write(flat1328)
            return None
        else:
            fields1325 = msg
            self.write("(init")
            self.indent_sexp()
            if not len(fields1325) == 0:
                self.newline()
                for i1327, elem1326 in enumerate(fields1325):
                    if (i1327 > 0):
                        self.newline()
                    self.pretty_instruction(elem1326)
            self.dedent()
            self.write(")")

    def pretty_instruction(self, msg: logic_pb2.Instruction):
        flat1339 = self._try_flat(msg, self.pretty_instruction)
        if flat1339 is not None:
            assert flat1339 is not None
            self.write(flat1339)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("assign"):
                _t1832 = _dollar_dollar.assign
            else:
                _t1832 = None
            deconstruct_result1337 = _t1832
            if deconstruct_result1337 is not None:
                assert deconstruct_result1337 is not None
                unwrapped1338 = deconstruct_result1337
                self.pretty_assign(unwrapped1338)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("upsert"):
                    _t1833 = _dollar_dollar.upsert
                else:
                    _t1833 = None
                deconstruct_result1335 = _t1833
                if deconstruct_result1335 is not None:
                    assert deconstruct_result1335 is not None
                    unwrapped1336 = deconstruct_result1335
                    self.pretty_upsert(unwrapped1336)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("break"):
                        _t1834 = getattr(_dollar_dollar, 'break')
                    else:
                        _t1834 = None
                    deconstruct_result1333 = _t1834
                    if deconstruct_result1333 is not None:
                        assert deconstruct_result1333 is not None
                        unwrapped1334 = deconstruct_result1333
                        self.pretty_break(unwrapped1334)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("monoid_def"):
                            _t1835 = _dollar_dollar.monoid_def
                        else:
                            _t1835 = None
                        deconstruct_result1331 = _t1835
                        if deconstruct_result1331 is not None:
                            assert deconstruct_result1331 is not None
                            unwrapped1332 = deconstruct_result1331
                            self.pretty_monoid_def(unwrapped1332)
                        else:
                            _dollar_dollar = msg
                            if _dollar_dollar.HasField("monus_def"):
                                _t1836 = _dollar_dollar.monus_def
                            else:
                                _t1836 = None
                            deconstruct_result1329 = _t1836
                            if deconstruct_result1329 is not None:
                                assert deconstruct_result1329 is not None
                                unwrapped1330 = deconstruct_result1329
                                self.pretty_monus_def(unwrapped1330)
                            else:
                                raise ParseError("No matching rule for instruction")

    def pretty_assign(self, msg: logic_pb2.Assign):
        flat1346 = self._try_flat(msg, self.pretty_assign)
        if flat1346 is not None:
            assert flat1346 is not None
            self.write(flat1346)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1837 = _dollar_dollar.attrs
            else:
                _t1837 = None
            fields1340 = (_dollar_dollar.name, _dollar_dollar.body, _t1837,)
            assert fields1340 is not None
            unwrapped_fields1341 = fields1340
            self.write("(assign")
            self.indent_sexp()
            self.newline()
            field1342 = unwrapped_fields1341[0]
            self.pretty_relation_id(field1342)
            self.newline()
            field1343 = unwrapped_fields1341[1]
            self.pretty_abstraction(field1343)
            field1344 = unwrapped_fields1341[2]
            if field1344 is not None:
                self.newline()
                assert field1344 is not None
                opt_val1345 = field1344
                self.pretty_attrs(opt_val1345)
            self.dedent()
            self.write(")")

    def pretty_upsert(self, msg: logic_pb2.Upsert):
        flat1353 = self._try_flat(msg, self.pretty_upsert)
        if flat1353 is not None:
            assert flat1353 is not None
            self.write(flat1353)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1838 = _dollar_dollar.attrs
            else:
                _t1838 = None
            fields1347 = (_dollar_dollar.name, (_dollar_dollar.body, _dollar_dollar.value_arity,), _t1838,)
            assert fields1347 is not None
            unwrapped_fields1348 = fields1347
            self.write("(upsert")
            self.indent_sexp()
            self.newline()
            field1349 = unwrapped_fields1348[0]
            self.pretty_relation_id(field1349)
            self.newline()
            field1350 = unwrapped_fields1348[1]
            self.pretty_abstraction_with_arity(field1350)
            field1351 = unwrapped_fields1348[2]
            if field1351 is not None:
                self.newline()
                assert field1351 is not None
                opt_val1352 = field1351
                self.pretty_attrs(opt_val1352)
            self.dedent()
            self.write(")")

    def pretty_abstraction_with_arity(self, msg: tuple[logic_pb2.Abstraction, int]):
        flat1358 = self._try_flat(msg, self.pretty_abstraction_with_arity)
        if flat1358 is not None:
            assert flat1358 is not None
            self.write(flat1358)
            return None
        else:
            _dollar_dollar = msg
            _t1839 = self.deconstruct_bindings_with_arity(_dollar_dollar[0], _dollar_dollar[1])
            fields1354 = (_t1839, _dollar_dollar[0].value,)
            assert fields1354 is not None
            unwrapped_fields1355 = fields1354
            self.write("(")
            self.indent()
            field1356 = unwrapped_fields1355[0]
            self.pretty_bindings(field1356)
            self.newline()
            field1357 = unwrapped_fields1355[1]
            self.pretty_formula(field1357)
            self.dedent()
            self.write(")")

    def pretty_break(self, msg: logic_pb2.Break):
        flat1365 = self._try_flat(msg, self.pretty_break)
        if flat1365 is not None:
            assert flat1365 is not None
            self.write(flat1365)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1840 = _dollar_dollar.attrs
            else:
                _t1840 = None
            fields1359 = (_dollar_dollar.name, _dollar_dollar.body, _t1840,)
            assert fields1359 is not None
            unwrapped_fields1360 = fields1359
            self.write("(break")
            self.indent_sexp()
            self.newline()
            field1361 = unwrapped_fields1360[0]
            self.pretty_relation_id(field1361)
            self.newline()
            field1362 = unwrapped_fields1360[1]
            self.pretty_abstraction(field1362)
            field1363 = unwrapped_fields1360[2]
            if field1363 is not None:
                self.newline()
                assert field1363 is not None
                opt_val1364 = field1363
                self.pretty_attrs(opt_val1364)
            self.dedent()
            self.write(")")

    def pretty_monoid_def(self, msg: logic_pb2.MonoidDef):
        flat1373 = self._try_flat(msg, self.pretty_monoid_def)
        if flat1373 is not None:
            assert flat1373 is not None
            self.write(flat1373)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1841 = _dollar_dollar.attrs
            else:
                _t1841 = None
            fields1366 = (_dollar_dollar.monoid, _dollar_dollar.name, (_dollar_dollar.body, _dollar_dollar.value_arity,), _t1841,)
            assert fields1366 is not None
            unwrapped_fields1367 = fields1366
            self.write("(monoid")
            self.indent_sexp()
            self.newline()
            field1368 = unwrapped_fields1367[0]
            self.pretty_monoid(field1368)
            self.newline()
            field1369 = unwrapped_fields1367[1]
            self.pretty_relation_id(field1369)
            self.newline()
            field1370 = unwrapped_fields1367[2]
            self.pretty_abstraction_with_arity(field1370)
            field1371 = unwrapped_fields1367[3]
            if field1371 is not None:
                self.newline()
                assert field1371 is not None
                opt_val1372 = field1371
                self.pretty_attrs(opt_val1372)
            self.dedent()
            self.write(")")

    def pretty_monoid(self, msg: logic_pb2.Monoid):
        flat1382 = self._try_flat(msg, self.pretty_monoid)
        if flat1382 is not None:
            assert flat1382 is not None
            self.write(flat1382)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("or_monoid"):
                _t1842 = _dollar_dollar.or_monoid
            else:
                _t1842 = None
            deconstruct_result1380 = _t1842
            if deconstruct_result1380 is not None:
                assert deconstruct_result1380 is not None
                unwrapped1381 = deconstruct_result1380
                self.pretty_or_monoid(unwrapped1381)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("min_monoid"):
                    _t1843 = _dollar_dollar.min_monoid
                else:
                    _t1843 = None
                deconstruct_result1378 = _t1843
                if deconstruct_result1378 is not None:
                    assert deconstruct_result1378 is not None
                    unwrapped1379 = deconstruct_result1378
                    self.pretty_min_monoid(unwrapped1379)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("max_monoid"):
                        _t1844 = _dollar_dollar.max_monoid
                    else:
                        _t1844 = None
                    deconstruct_result1376 = _t1844
                    if deconstruct_result1376 is not None:
                        assert deconstruct_result1376 is not None
                        unwrapped1377 = deconstruct_result1376
                        self.pretty_max_monoid(unwrapped1377)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("sum_monoid"):
                            _t1845 = _dollar_dollar.sum_monoid
                        else:
                            _t1845 = None
                        deconstruct_result1374 = _t1845
                        if deconstruct_result1374 is not None:
                            assert deconstruct_result1374 is not None
                            unwrapped1375 = deconstruct_result1374
                            self.pretty_sum_monoid(unwrapped1375)
                        else:
                            raise ParseError("No matching rule for monoid")

    def pretty_or_monoid(self, msg: logic_pb2.OrMonoid):
        fields1383 = msg
        self.write("(or)")

    def pretty_min_monoid(self, msg: logic_pb2.MinMonoid):
        flat1386 = self._try_flat(msg, self.pretty_min_monoid)
        if flat1386 is not None:
            assert flat1386 is not None
            self.write(flat1386)
            return None
        else:
            _dollar_dollar = msg
            fields1384 = _dollar_dollar.type
            assert fields1384 is not None
            unwrapped_fields1385 = fields1384
            self.write("(min")
            self.indent_sexp()
            self.newline()
            self.pretty_type(unwrapped_fields1385)
            self.dedent()
            self.write(")")

    def pretty_max_monoid(self, msg: logic_pb2.MaxMonoid):
        flat1389 = self._try_flat(msg, self.pretty_max_monoid)
        if flat1389 is not None:
            assert flat1389 is not None
            self.write(flat1389)
            return None
        else:
            _dollar_dollar = msg
            fields1387 = _dollar_dollar.type
            assert fields1387 is not None
            unwrapped_fields1388 = fields1387
            self.write("(max")
            self.indent_sexp()
            self.newline()
            self.pretty_type(unwrapped_fields1388)
            self.dedent()
            self.write(")")

    def pretty_sum_monoid(self, msg: logic_pb2.SumMonoid):
        flat1392 = self._try_flat(msg, self.pretty_sum_monoid)
        if flat1392 is not None:
            assert flat1392 is not None
            self.write(flat1392)
            return None
        else:
            _dollar_dollar = msg
            fields1390 = _dollar_dollar.type
            assert fields1390 is not None
            unwrapped_fields1391 = fields1390
            self.write("(sum")
            self.indent_sexp()
            self.newline()
            self.pretty_type(unwrapped_fields1391)
            self.dedent()
            self.write(")")

    def pretty_monus_def(self, msg: logic_pb2.MonusDef):
        flat1400 = self._try_flat(msg, self.pretty_monus_def)
        if flat1400 is not None:
            assert flat1400 is not None
            self.write(flat1400)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.attrs) == 0:
                _t1846 = _dollar_dollar.attrs
            else:
                _t1846 = None
            fields1393 = (_dollar_dollar.monoid, _dollar_dollar.name, (_dollar_dollar.body, _dollar_dollar.value_arity,), _t1846,)
            assert fields1393 is not None
            unwrapped_fields1394 = fields1393
            self.write("(monus")
            self.indent_sexp()
            self.newline()
            field1395 = unwrapped_fields1394[0]
            self.pretty_monoid(field1395)
            self.newline()
            field1396 = unwrapped_fields1394[1]
            self.pretty_relation_id(field1396)
            self.newline()
            field1397 = unwrapped_fields1394[2]
            self.pretty_abstraction_with_arity(field1397)
            field1398 = unwrapped_fields1394[3]
            if field1398 is not None:
                self.newline()
                assert field1398 is not None
                opt_val1399 = field1398
                self.pretty_attrs(opt_val1399)
            self.dedent()
            self.write(")")

    def pretty_constraint(self, msg: logic_pb2.Constraint):
        flat1407 = self._try_flat(msg, self.pretty_constraint)
        if flat1407 is not None:
            assert flat1407 is not None
            self.write(flat1407)
            return None
        else:
            _dollar_dollar = msg
            fields1401 = (_dollar_dollar.name, _dollar_dollar.functional_dependency.guard, _dollar_dollar.functional_dependency.keys, _dollar_dollar.functional_dependency.values,)
            assert fields1401 is not None
            unwrapped_fields1402 = fields1401
            self.write("(functional_dependency")
            self.indent_sexp()
            self.newline()
            field1403 = unwrapped_fields1402[0]
            self.pretty_relation_id(field1403)
            self.newline()
            field1404 = unwrapped_fields1402[1]
            self.pretty_abstraction(field1404)
            self.newline()
            field1405 = unwrapped_fields1402[2]
            self.pretty_functional_dependency_keys(field1405)
            self.newline()
            field1406 = unwrapped_fields1402[3]
            self.pretty_functional_dependency_values(field1406)
            self.dedent()
            self.write(")")

    def pretty_functional_dependency_keys(self, msg: Sequence[logic_pb2.Var]):
        flat1411 = self._try_flat(msg, self.pretty_functional_dependency_keys)
        if flat1411 is not None:
            assert flat1411 is not None
            self.write(flat1411)
            return None
        else:
            fields1408 = msg
            self.write("(keys")
            self.indent_sexp()
            if not len(fields1408) == 0:
                self.newline()
                for i1410, elem1409 in enumerate(fields1408):
                    if (i1410 > 0):
                        self.newline()
                    self.pretty_var(elem1409)
            self.dedent()
            self.write(")")

    def pretty_functional_dependency_values(self, msg: Sequence[logic_pb2.Var]):
        flat1415 = self._try_flat(msg, self.pretty_functional_dependency_values)
        if flat1415 is not None:
            assert flat1415 is not None
            self.write(flat1415)
            return None
        else:
            fields1412 = msg
            self.write("(values")
            self.indent_sexp()
            if not len(fields1412) == 0:
                self.newline()
                for i1414, elem1413 in enumerate(fields1412):
                    if (i1414 > 0):
                        self.newline()
                    self.pretty_var(elem1413)
            self.dedent()
            self.write(")")

    def pretty_data(self, msg: logic_pb2.Data):
        flat1424 = self._try_flat(msg, self.pretty_data)
        if flat1424 is not None:
            assert flat1424 is not None
            self.write(flat1424)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("edb"):
                _t1847 = _dollar_dollar.edb
            else:
                _t1847 = None
            deconstruct_result1422 = _t1847
            if deconstruct_result1422 is not None:
                assert deconstruct_result1422 is not None
                unwrapped1423 = deconstruct_result1422
                self.pretty_edb(unwrapped1423)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("betree_relation"):
                    _t1848 = _dollar_dollar.betree_relation
                else:
                    _t1848 = None
                deconstruct_result1420 = _t1848
                if deconstruct_result1420 is not None:
                    assert deconstruct_result1420 is not None
                    unwrapped1421 = deconstruct_result1420
                    self.pretty_betree_relation(unwrapped1421)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("csv_data"):
                        _t1849 = _dollar_dollar.csv_data
                    else:
                        _t1849 = None
                    deconstruct_result1418 = _t1849
                    if deconstruct_result1418 is not None:
                        assert deconstruct_result1418 is not None
                        unwrapped1419 = deconstruct_result1418
                        self.pretty_csv_data(unwrapped1419)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("iceberg_data"):
                            _t1850 = _dollar_dollar.iceberg_data
                        else:
                            _t1850 = None
                        deconstruct_result1416 = _t1850
                        if deconstruct_result1416 is not None:
                            assert deconstruct_result1416 is not None
                            unwrapped1417 = deconstruct_result1416
                            self.pretty_iceberg_data(unwrapped1417)
                        else:
                            raise ParseError("No matching rule for data")

    def pretty_edb(self, msg: logic_pb2.EDB):
        flat1430 = self._try_flat(msg, self.pretty_edb)
        if flat1430 is not None:
            assert flat1430 is not None
            self.write(flat1430)
            return None
        else:
            _dollar_dollar = msg
            fields1425 = (_dollar_dollar.target_id, _dollar_dollar.path, _dollar_dollar.types,)
            assert fields1425 is not None
            unwrapped_fields1426 = fields1425
            self.write("(edb")
            self.indent_sexp()
            self.newline()
            field1427 = unwrapped_fields1426[0]
            self.pretty_relation_id(field1427)
            self.newline()
            field1428 = unwrapped_fields1426[1]
            self.pretty_edb_path(field1428)
            self.newline()
            field1429 = unwrapped_fields1426[2]
            self.pretty_edb_types(field1429)
            self.dedent()
            self.write(")")

    def pretty_edb_path(self, msg: Sequence[str]):
        flat1434 = self._try_flat(msg, self.pretty_edb_path)
        if flat1434 is not None:
            assert flat1434 is not None
            self.write(flat1434)
            return None
        else:
            fields1431 = msg
            self.write("[")
            self.indent()
            for i1433, elem1432 in enumerate(fields1431):
                if (i1433 > 0):
                    self.newline()
                self.write(self.format_string_value(elem1432))
            self.dedent()
            self.write("]")

    def pretty_edb_types(self, msg: Sequence[logic_pb2.Type]):
        flat1438 = self._try_flat(msg, self.pretty_edb_types)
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
                self.pretty_type(elem1436)
            self.dedent()
            self.write("]")

    def pretty_betree_relation(self, msg: logic_pb2.BeTreeRelation):
        flat1443 = self._try_flat(msg, self.pretty_betree_relation)
        if flat1443 is not None:
            assert flat1443 is not None
            self.write(flat1443)
            return None
        else:
            _dollar_dollar = msg
            fields1439 = (_dollar_dollar.name, _dollar_dollar.relation_info,)
            assert fields1439 is not None
            unwrapped_fields1440 = fields1439
            self.write("(betree_relation")
            self.indent_sexp()
            self.newline()
            field1441 = unwrapped_fields1440[0]
            self.pretty_relation_id(field1441)
            self.newline()
            field1442 = unwrapped_fields1440[1]
            self.pretty_betree_info(field1442)
            self.dedent()
            self.write(")")

    def pretty_betree_info(self, msg: logic_pb2.BeTreeInfo):
        flat1449 = self._try_flat(msg, self.pretty_betree_info)
        if flat1449 is not None:
            assert flat1449 is not None
            self.write(flat1449)
            return None
        else:
            _dollar_dollar = msg
            _t1851 = self.deconstruct_betree_info_config(_dollar_dollar)
            fields1444 = (_dollar_dollar.key_types, _dollar_dollar.value_types, _t1851,)
            assert fields1444 is not None
            unwrapped_fields1445 = fields1444
            self.write("(betree_info")
            self.indent_sexp()
            self.newline()
            field1446 = unwrapped_fields1445[0]
            self.pretty_betree_info_key_types(field1446)
            self.newline()
            field1447 = unwrapped_fields1445[1]
            self.pretty_betree_info_value_types(field1447)
            self.newline()
            field1448 = unwrapped_fields1445[2]
            self.pretty_config_dict(field1448)
            self.dedent()
            self.write(")")

    def pretty_betree_info_key_types(self, msg: Sequence[logic_pb2.Type]):
        flat1453 = self._try_flat(msg, self.pretty_betree_info_key_types)
        if flat1453 is not None:
            assert flat1453 is not None
            self.write(flat1453)
            return None
        else:
            fields1450 = msg
            self.write("(key_types")
            self.indent_sexp()
            if not len(fields1450) == 0:
                self.newline()
                for i1452, elem1451 in enumerate(fields1450):
                    if (i1452 > 0):
                        self.newline()
                    self.pretty_type(elem1451)
            self.dedent()
            self.write(")")

    def pretty_betree_info_value_types(self, msg: Sequence[logic_pb2.Type]):
        flat1457 = self._try_flat(msg, self.pretty_betree_info_value_types)
        if flat1457 is not None:
            assert flat1457 is not None
            self.write(flat1457)
            return None
        else:
            fields1454 = msg
            self.write("(value_types")
            self.indent_sexp()
            if not len(fields1454) == 0:
                self.newline()
                for i1456, elem1455 in enumerate(fields1454):
                    if (i1456 > 0):
                        self.newline()
                    self.pretty_type(elem1455)
            self.dedent()
            self.write(")")

    def pretty_csv_data(self, msg: logic_pb2.CSVData):
        flat1467 = self._try_flat(msg, self.pretty_csv_data)
        if flat1467 is not None:
            assert flat1467 is not None
            self.write(flat1467)
            return None
        else:
            _dollar_dollar = msg
            _t1852 = self.deconstruct_csv_data_columns_optional(_dollar_dollar)
            _t1853 = self.deconstruct_csv_data_relations_optional(_dollar_dollar)
            fields1458 = (_dollar_dollar.locator, _dollar_dollar.config, _t1852, _t1853, _dollar_dollar.asof,)
            assert fields1458 is not None
            unwrapped_fields1459 = fields1458
            self.write("(csv_data")
            self.indent_sexp()
            self.newline()
            field1460 = unwrapped_fields1459[0]
            self.pretty_csvlocator(field1460)
            self.newline()
            field1461 = unwrapped_fields1459[1]
            self.pretty_csv_config(field1461)
            field1462 = unwrapped_fields1459[2]
            if field1462 is not None:
                self.newline()
                assert field1462 is not None
                opt_val1463 = field1462
                self.pretty_gnf_columns(opt_val1463)
            field1464 = unwrapped_fields1459[3]
            if field1464 is not None:
                self.newline()
                assert field1464 is not None
                opt_val1465 = field1464
                self.pretty_target_relations(opt_val1465)
            self.newline()
            field1466 = unwrapped_fields1459[4]
            self.pretty_csv_asof(field1466)
            self.dedent()
            self.write(")")

    def pretty_csvlocator(self, msg: logic_pb2.CSVLocator):
        flat1476 = self._try_flat(msg, self.pretty_csvlocator)
        if flat1476 is not None:
            assert flat1476 is not None
            self.write(flat1476)
            return None
        else:
            _dollar_dollar = msg
            if not len(_dollar_dollar.paths) == 0:
                _t1854 = _dollar_dollar.paths
            else:
                _t1854 = None
            if _dollar_dollar.inline_data.decode('utf-8') != "":
                _t1855 = _dollar_dollar.inline_data.decode('utf-8')
            else:
                _t1855 = None
            if _dollar_dollar.skip_missing_files:
                _t1856 = True
            else:
                _t1856 = None
            fields1468 = (_t1854, _t1855, _t1856,)
            assert fields1468 is not None
            unwrapped_fields1469 = fields1468
            self.write("(csv_locator")
            self.indent_sexp()
            field1470 = unwrapped_fields1469[0]
            if field1470 is not None:
                self.newline()
                assert field1470 is not None
                opt_val1471 = field1470
                self.pretty_csv_locator_paths(opt_val1471)
            field1472 = unwrapped_fields1469[1]
            if field1472 is not None:
                self.newline()
                assert field1472 is not None
                opt_val1473 = field1472
                self.pretty_csv_locator_inline_data(opt_val1473)
            field1474 = unwrapped_fields1469[2]
            if field1474 is not None:
                self.newline()
                assert field1474 is not None
                opt_val1475 = field1474
                self.pretty_csv_locator_skip_missing_files(opt_val1475)
            self.dedent()
            self.write(")")

    def pretty_csv_locator_paths(self, msg: Sequence[str]):
        flat1480 = self._try_flat(msg, self.pretty_csv_locator_paths)
        if flat1480 is not None:
            assert flat1480 is not None
            self.write(flat1480)
            return None
        else:
            fields1477 = msg
            self.write("(paths")
            self.indent_sexp()
            if not len(fields1477) == 0:
                self.newline()
                for i1479, elem1478 in enumerate(fields1477):
                    if (i1479 > 0):
                        self.newline()
                    self.write(self.format_string_value(elem1478))
            self.dedent()
            self.write(")")

    def pretty_csv_locator_inline_data(self, msg: str):
        flat1482 = self._try_flat(msg, self.pretty_csv_locator_inline_data)
        if flat1482 is not None:
            assert flat1482 is not None
            self.write(flat1482)
            return None
        else:
            fields1481 = msg
            self.write("(inline_data")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1481))
            self.dedent()
            self.write(")")

    def pretty_csv_locator_skip_missing_files(self, msg: bool):
        flat1484 = self._try_flat(msg, self.pretty_csv_locator_skip_missing_files)
        if flat1484 is not None:
            assert flat1484 is not None
            self.write(flat1484)
            return None
        else:
            fields1483 = msg
            self.write("(skip_missing_files")
            self.indent_sexp()
            self.newline()
            self.pretty_boolean_value(fields1483)
            self.dedent()
            self.write(")")

    def pretty_csv_config(self, msg: logic_pb2.CSVConfig):
        flat1490 = self._try_flat(msg, self.pretty_csv_config)
        if flat1490 is not None:
            assert flat1490 is not None
            self.write(flat1490)
            return None
        else:
            _dollar_dollar = msg
            _t1857 = self.deconstruct_csv_config(_dollar_dollar)
            _t1858 = self.deconstruct_csv_storage_integration_optional(_dollar_dollar)
            fields1485 = (_t1857, _t1858,)
            assert fields1485 is not None
            unwrapped_fields1486 = fields1485
            self.write("(csv_config")
            self.indent_sexp()
            self.newline()
            field1487 = unwrapped_fields1486[0]
            self.pretty_config_dict(field1487)
            field1488 = unwrapped_fields1486[1]
            if field1488 is not None:
                self.newline()
                assert field1488 is not None
                opt_val1489 = field1488
                self.pretty__storage_integration(opt_val1489)
            self.dedent()
            self.write(")")

    def pretty__storage_integration(self, msg: Sequence[tuple[str, logic_pb2.Value]]):
        flat1492 = self._try_flat(msg, self.pretty__storage_integration)
        if flat1492 is not None:
            assert flat1492 is not None
            self.write(flat1492)
            return None
        else:
            fields1491 = msg
            self.write("(storage_integration")
            self.indent_sexp()
            self.newline()
            self.pretty_config_dict(fields1491)
            self.dedent()
            self.write(")")

    def pretty_gnf_columns(self, msg: Sequence[logic_pb2.GNFColumn]):
        flat1496 = self._try_flat(msg, self.pretty_gnf_columns)
        if flat1496 is not None:
            assert flat1496 is not None
            self.write(flat1496)
            return None
        else:
            fields1493 = msg
            self.write("(columns")
            self.indent_sexp()
            if not len(fields1493) == 0:
                self.newline()
                for i1495, elem1494 in enumerate(fields1493):
                    if (i1495 > 0):
                        self.newline()
                    self.pretty_gnf_column(elem1494)
            self.dedent()
            self.write(")")

    def pretty_gnf_column(self, msg: logic_pb2.GNFColumn):
        flat1505 = self._try_flat(msg, self.pretty_gnf_column)
        if flat1505 is not None:
            assert flat1505 is not None
            self.write(flat1505)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("target_id"):
                _t1859 = _dollar_dollar.target_id
            else:
                _t1859 = None
            fields1497 = (_dollar_dollar.column_path, _t1859, _dollar_dollar.types,)
            assert fields1497 is not None
            unwrapped_fields1498 = fields1497
            self.write("(column")
            self.indent_sexp()
            self.newline()
            field1499 = unwrapped_fields1498[0]
            self.pretty_gnf_column_path(field1499)
            field1500 = unwrapped_fields1498[1]
            if field1500 is not None:
                self.newline()
                assert field1500 is not None
                opt_val1501 = field1500
                self.pretty_relation_id(opt_val1501)
            self.newline()
            self.write("[")
            field1502 = unwrapped_fields1498[2]
            for i1504, elem1503 in enumerate(field1502):
                if (i1504 > 0):
                    self.newline()
                self.pretty_type(elem1503)
            self.write("]")
            self.dedent()
            self.write(")")

    def pretty_gnf_column_path(self, msg: Sequence[str]):
        flat1512 = self._try_flat(msg, self.pretty_gnf_column_path)
        if flat1512 is not None:
            assert flat1512 is not None
            self.write(flat1512)
            return None
        else:
            _dollar_dollar = msg
            if len(_dollar_dollar) == 1:
                _t1860 = _dollar_dollar[0]
            else:
                _t1860 = None
            deconstruct_result1510 = _t1860
            if deconstruct_result1510 is not None:
                assert deconstruct_result1510 is not None
                unwrapped1511 = deconstruct_result1510
                self.write(self.format_string_value(unwrapped1511))
            else:
                _dollar_dollar = msg
                if len(_dollar_dollar) != 1:
                    _t1861 = _dollar_dollar
                else:
                    _t1861 = None
                deconstruct_result1506 = _t1861
                if deconstruct_result1506 is not None:
                    assert deconstruct_result1506 is not None
                    unwrapped1507 = deconstruct_result1506
                    self.write("[")
                    self.indent()
                    for i1509, elem1508 in enumerate(unwrapped1507):
                        if (i1509 > 0):
                            self.newline()
                        self.write(self.format_string_value(elem1508))
                    self.dedent()
                    self.write("]")
                else:
                    raise ParseError("No matching rule for gnf_column_path")

    def pretty_target_relations(self, msg: logic_pb2.TargetRelations):
        flat1519 = self._try_flat(msg, self.pretty_target_relations)
        if flat1519 is not None:
            assert flat1519 is not None
            self.write(flat1519)
            return None
        else:
            _dollar_dollar = msg
            _t1862 = self.deconstruct_relation_keys(_dollar_dollar)
            _t1863 = self.deconstruct_load_errors_optional(_dollar_dollar)
            fields1513 = (_t1862, _dollar_dollar, _t1863,)
            assert fields1513 is not None
            unwrapped_fields1514 = fields1513
            self.write("(relations")
            self.indent_sexp()
            self.newline()
            field1515 = unwrapped_fields1514[0]
            self.pretty_relation_keys(field1515)
            self.newline()
            field1516 = unwrapped_fields1514[1]
            self.pretty_relation_body(field1516)
            field1517 = unwrapped_fields1514[2]
            if field1517 is not None:
                self.newline()
                assert field1517 is not None
                opt_val1518 = field1517
                self.pretty_load_errors(opt_val1518)
            self.dedent()
            self.write(")")

    def pretty_relation_keys(self, msg: tuple[Sequence[logic_pb2.NamedColumn], bool]):
        flat1526 = self._try_flat(msg, self.pretty_relation_keys)
        if flat1526 is not None:
            assert flat1526 is not None
            self.write(flat1526)
            return None
        else:
            _dollar_dollar = msg
            if not _dollar_dollar[1]:
                _t1864 = _dollar_dollar[0]
            else:
                _t1864 = None
            deconstruct_result1522 = _t1864
            if deconstruct_result1522 is not None:
                assert deconstruct_result1522 is not None
                unwrapped1523 = deconstruct_result1522
                self.write("(keys")
                self.indent_sexp()
                if not len(unwrapped1523) == 0:
                    self.newline()
                    for i1525, elem1524 in enumerate(unwrapped1523):
                        if (i1525 > 0):
                            self.newline()
                        self.pretty_named_column(elem1524)
                self.dedent()
                self.write(")")
            else:
                _dollar_dollar = msg
                if _dollar_dollar[1]:
                    _t1865 = ()
                else:
                    _t1865 = None
                deconstruct_result1520 = _t1865
                if deconstruct_result1520 is not None:
                    assert deconstruct_result1520 is not None
                    unwrapped1521 = deconstruct_result1520
                    self.write("(keys")
                    self.newline()
                    self.write("synthetic)")
                else:
                    raise ParseError("No matching rule for relation_keys")

    def pretty_named_column(self, msg: logic_pb2.NamedColumn):
        flat1531 = self._try_flat(msg, self.pretty_named_column)
        if flat1531 is not None:
            assert flat1531 is not None
            self.write(flat1531)
            return None
        else:
            _dollar_dollar = msg
            fields1527 = (_dollar_dollar.name, _dollar_dollar.type,)
            assert fields1527 is not None
            unwrapped_fields1528 = fields1527
            self.write("(column")
            self.indent_sexp()
            self.newline()
            field1529 = unwrapped_fields1528[0]
            self.write(self.format_string_value(field1529))
            self.newline()
            field1530 = unwrapped_fields1528[1]
            self.pretty_type(field1530)
            self.dedent()
            self.write(")")

    def pretty_relation_body(self, msg: logic_pb2.TargetRelations):
        flat1538 = self._try_flat(msg, self.pretty_relation_body)
        if flat1538 is not None:
            assert flat1538 is not None
            self.write(flat1538)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("plain"):
                _t1866 = _dollar_dollar.plain.targets
            else:
                _t1866 = None
            deconstruct_result1536 = _t1866
            if deconstruct_result1536 is not None:
                assert deconstruct_result1536 is not None
                unwrapped1537 = deconstruct_result1536
                self.pretty_non_cdc_relations(unwrapped1537)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("cdc"):
                    _t1867 = (_dollar_dollar.cdc.inserts, _dollar_dollar.cdc.deletes,)
                else:
                    _t1867 = None
                deconstruct_result1532 = _t1867
                if deconstruct_result1532 is not None:
                    assert deconstruct_result1532 is not None
                    unwrapped1533 = deconstruct_result1532
                    field1534 = unwrapped1533[0]
                    self.pretty_cdc_inserts(field1534)
                    self.write(" ")
                    field1535 = unwrapped1533[1]
                    self.pretty_cdc_deletes(field1535)
                else:
                    raise ParseError("No matching rule for relation_body")

    def pretty_non_cdc_relations(self, msg: Sequence[logic_pb2.TargetRelation]):
        flat1542 = self._try_flat(msg, self.pretty_non_cdc_relations)
        if flat1542 is not None:
            assert flat1542 is not None
            self.write(flat1542)
            return None
        else:
            fields1539 = msg
            for i1541, elem1540 in enumerate(fields1539):
                if (i1541 > 0):
                    self.newline()
                self.pretty_target_relation(elem1540)

    def pretty_target_relation(self, msg: logic_pb2.TargetRelation):
        flat1549 = self._try_flat(msg, self.pretty_target_relation)
        if flat1549 is not None:
            assert flat1549 is not None
            self.write(flat1549)
            return None
        else:
            _dollar_dollar = msg
            fields1543 = (_dollar_dollar.target_id, _dollar_dollar.values,)
            assert fields1543 is not None
            unwrapped_fields1544 = fields1543
            self.write("(relation")
            self.indent_sexp()
            self.newline()
            field1545 = unwrapped_fields1544[0]
            self.pretty_relation_id(field1545)
            field1546 = unwrapped_fields1544[1]
            if not len(field1546) == 0:
                self.newline()
                for i1548, elem1547 in enumerate(field1546):
                    if (i1548 > 0):
                        self.newline()
                    self.pretty_named_column(elem1547)
            self.dedent()
            self.write(")")

    def pretty_cdc_inserts(self, msg: Sequence[logic_pb2.TargetRelation]):
        flat1553 = self._try_flat(msg, self.pretty_cdc_inserts)
        if flat1553 is not None:
            assert flat1553 is not None
            self.write(flat1553)
            return None
        else:
            fields1550 = msg
            self.write("(inserts")
            self.indent_sexp()
            if not len(fields1550) == 0:
                self.newline()
                for i1552, elem1551 in enumerate(fields1550):
                    if (i1552 > 0):
                        self.newline()
                    self.pretty_target_relation(elem1551)
            self.dedent()
            self.write(")")

    def pretty_cdc_deletes(self, msg: Sequence[logic_pb2.TargetRelation]):
        flat1557 = self._try_flat(msg, self.pretty_cdc_deletes)
        if flat1557 is not None:
            assert flat1557 is not None
            self.write(flat1557)
            return None
        else:
            fields1554 = msg
            self.write("(deletes")
            self.indent_sexp()
            if not len(fields1554) == 0:
                self.newline()
                for i1556, elem1555 in enumerate(fields1554):
                    if (i1556 > 0):
                        self.newline()
                    self.pretty_target_relation(elem1555)
            self.dedent()
            self.write(")")

    def pretty_load_errors(self, msg: logic_pb2.RelationId):
        flat1559 = self._try_flat(msg, self.pretty_load_errors)
        if flat1559 is not None:
            assert flat1559 is not None
            self.write(flat1559)
            return None
        else:
            fields1558 = msg
            self.write("(load_errors")
            self.indent_sexp()
            self.newline()
            self.pretty_relation_id(fields1558)
            self.dedent()
            self.write(")")

    def pretty_csv_asof(self, msg: str):
        flat1561 = self._try_flat(msg, self.pretty_csv_asof)
        if flat1561 is not None:
            assert flat1561 is not None
            self.write(flat1561)
            return None
        else:
            fields1560 = msg
            self.write("(asof")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1560))
            self.dedent()
            self.write(")")

    def pretty_iceberg_data(self, msg: logic_pb2.IcebergData):
        flat1575 = self._try_flat(msg, self.pretty_iceberg_data)
        if flat1575 is not None:
            assert flat1575 is not None
            self.write(flat1575)
            return None
        else:
            _dollar_dollar = msg
            _t1868 = self.deconstruct_iceberg_data_columns_optional(_dollar_dollar)
            _t1869 = self.deconstruct_iceberg_data_relations_optional(_dollar_dollar)
            _t1870 = self.deconstruct_iceberg_data_from_snapshot_optional(_dollar_dollar)
            _t1871 = self.deconstruct_iceberg_data_to_snapshot_optional(_dollar_dollar)
            fields1562 = (_dollar_dollar.locator, _dollar_dollar.config, _t1868, _t1869, _t1870, _t1871, _dollar_dollar.returns_delta,)
            assert fields1562 is not None
            unwrapped_fields1563 = fields1562
            self.write("(iceberg_data")
            self.indent_sexp()
            self.newline()
            field1564 = unwrapped_fields1563[0]
            self.pretty_iceberg_locator(field1564)
            self.newline()
            field1565 = unwrapped_fields1563[1]
            self.pretty_iceberg_catalog_config(field1565)
            field1566 = unwrapped_fields1563[2]
            if field1566 is not None:
                self.newline()
                assert field1566 is not None
                opt_val1567 = field1566
                self.pretty_gnf_columns(opt_val1567)
            field1568 = unwrapped_fields1563[3]
            if field1568 is not None:
                self.newline()
                assert field1568 is not None
                opt_val1569 = field1568
                self.pretty_target_relations(opt_val1569)
            field1570 = unwrapped_fields1563[4]
            if field1570 is not None:
                self.newline()
                assert field1570 is not None
                opt_val1571 = field1570
                self.pretty_iceberg_from_snapshot(opt_val1571)
            field1572 = unwrapped_fields1563[5]
            if field1572 is not None:
                self.newline()
                assert field1572 is not None
                opt_val1573 = field1572
                self.pretty_iceberg_to_snapshot(opt_val1573)
            self.newline()
            field1574 = unwrapped_fields1563[6]
            self.pretty_boolean_value(field1574)
            self.dedent()
            self.write(")")

    def pretty_iceberg_locator(self, msg: logic_pb2.IcebergLocator):
        flat1581 = self._try_flat(msg, self.pretty_iceberg_locator)
        if flat1581 is not None:
            assert flat1581 is not None
            self.write(flat1581)
            return None
        else:
            _dollar_dollar = msg
            fields1576 = (_dollar_dollar.table_name, _dollar_dollar.namespace, _dollar_dollar.warehouse,)
            assert fields1576 is not None
            unwrapped_fields1577 = fields1576
            self.write("(iceberg_locator")
            self.indent_sexp()
            self.newline()
            field1578 = unwrapped_fields1577[0]
            self.pretty_iceberg_locator_table_name(field1578)
            self.newline()
            field1579 = unwrapped_fields1577[1]
            self.pretty_iceberg_locator_namespace(field1579)
            self.newline()
            field1580 = unwrapped_fields1577[2]
            self.pretty_iceberg_locator_warehouse(field1580)
            self.dedent()
            self.write(")")

    def pretty_iceberg_locator_table_name(self, msg: str):
        flat1583 = self._try_flat(msg, self.pretty_iceberg_locator_table_name)
        if flat1583 is not None:
            assert flat1583 is not None
            self.write(flat1583)
            return None
        else:
            fields1582 = msg
            self.write("(table_name")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1582))
            self.dedent()
            self.write(")")

    def pretty_iceberg_locator_namespace(self, msg: Sequence[str]):
        flat1587 = self._try_flat(msg, self.pretty_iceberg_locator_namespace)
        if flat1587 is not None:
            assert flat1587 is not None
            self.write(flat1587)
            return None
        else:
            fields1584 = msg
            self.write("(namespace")
            self.indent_sexp()
            if not len(fields1584) == 0:
                self.newline()
                for i1586, elem1585 in enumerate(fields1584):
                    if (i1586 > 0):
                        self.newline()
                    self.write(self.format_string_value(elem1585))
            self.dedent()
            self.write(")")

    def pretty_iceberg_locator_warehouse(self, msg: str):
        flat1589 = self._try_flat(msg, self.pretty_iceberg_locator_warehouse)
        if flat1589 is not None:
            assert flat1589 is not None
            self.write(flat1589)
            return None
        else:
            fields1588 = msg
            self.write("(warehouse")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1588))
            self.dedent()
            self.write(")")

    def pretty_iceberg_catalog_config(self, msg: logic_pb2.IcebergCatalogConfig):
        flat1597 = self._try_flat(msg, self.pretty_iceberg_catalog_config)
        if flat1597 is not None:
            assert flat1597 is not None
            self.write(flat1597)
            return None
        else:
            _dollar_dollar = msg
            _t1872 = self.deconstruct_iceberg_catalog_config_scope_optional(_dollar_dollar)
            fields1590 = (_dollar_dollar.catalog_uri, _t1872, sorted(_dollar_dollar.properties.items()), sorted(_dollar_dollar.auth_properties.items()),)
            assert fields1590 is not None
            unwrapped_fields1591 = fields1590
            self.write("(iceberg_catalog_config")
            self.indent_sexp()
            self.newline()
            field1592 = unwrapped_fields1591[0]
            self.pretty_iceberg_catalog_uri(field1592)
            field1593 = unwrapped_fields1591[1]
            if field1593 is not None:
                self.newline()
                assert field1593 is not None
                opt_val1594 = field1593
                self.pretty_iceberg_catalog_config_scope(opt_val1594)
            self.newline()
            field1595 = unwrapped_fields1591[2]
            self.pretty_iceberg_properties(field1595)
            self.newline()
            field1596 = unwrapped_fields1591[3]
            self.pretty_iceberg_auth_properties(field1596)
            self.dedent()
            self.write(")")

    def pretty_iceberg_catalog_uri(self, msg: str):
        flat1599 = self._try_flat(msg, self.pretty_iceberg_catalog_uri)
        if flat1599 is not None:
            assert flat1599 is not None
            self.write(flat1599)
            return None
        else:
            fields1598 = msg
            self.write("(catalog_uri")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1598))
            self.dedent()
            self.write(")")

    def pretty_iceberg_catalog_config_scope(self, msg: str):
        flat1601 = self._try_flat(msg, self.pretty_iceberg_catalog_config_scope)
        if flat1601 is not None:
            assert flat1601 is not None
            self.write(flat1601)
            return None
        else:
            fields1600 = msg
            self.write("(scope")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1600))
            self.dedent()
            self.write(")")

    def pretty_iceberg_properties(self, msg: Sequence[tuple[str, str]]):
        flat1605 = self._try_flat(msg, self.pretty_iceberg_properties)
        if flat1605 is not None:
            assert flat1605 is not None
            self.write(flat1605)
            return None
        else:
            fields1602 = msg
            self.write("(properties")
            self.indent_sexp()
            if not len(fields1602) == 0:
                self.newline()
                for i1604, elem1603 in enumerate(fields1602):
                    if (i1604 > 0):
                        self.newline()
                    self.pretty_iceberg_property_entry(elem1603)
            self.dedent()
            self.write(")")

    def pretty_iceberg_property_entry(self, msg: tuple[str, str]):
        flat1610 = self._try_flat(msg, self.pretty_iceberg_property_entry)
        if flat1610 is not None:
            assert flat1610 is not None
            self.write(flat1610)
            return None
        else:
            _dollar_dollar = msg
            fields1606 = (_dollar_dollar[0], _dollar_dollar[1],)
            assert fields1606 is not None
            unwrapped_fields1607 = fields1606
            self.write("(prop")
            self.indent_sexp()
            self.newline()
            field1608 = unwrapped_fields1607[0]
            self.write(self.format_string_value(field1608))
            self.newline()
            field1609 = unwrapped_fields1607[1]
            self.write(self.format_string_value(field1609))
            self.dedent()
            self.write(")")

    def pretty_iceberg_auth_properties(self, msg: Sequence[tuple[str, str]]):
        flat1614 = self._try_flat(msg, self.pretty_iceberg_auth_properties)
        if flat1614 is not None:
            assert flat1614 is not None
            self.write(flat1614)
            return None
        else:
            fields1611 = msg
            self.write("(auth_properties")
            self.indent_sexp()
            if not len(fields1611) == 0:
                self.newline()
                for i1613, elem1612 in enumerate(fields1611):
                    if (i1613 > 0):
                        self.newline()
                    self.pretty_iceberg_masked_property_entry(elem1612)
            self.dedent()
            self.write(")")

    def pretty_iceberg_masked_property_entry(self, msg: tuple[str, str]):
        flat1619 = self._try_flat(msg, self.pretty_iceberg_masked_property_entry)
        if flat1619 is not None:
            assert flat1619 is not None
            self.write(flat1619)
            return None
        else:
            _dollar_dollar = msg
            _t1873 = self.mask_secret_value(_dollar_dollar)
            fields1615 = (_dollar_dollar[0], _t1873,)
            assert fields1615 is not None
            unwrapped_fields1616 = fields1615
            self.write("(prop")
            self.indent_sexp()
            self.newline()
            field1617 = unwrapped_fields1616[0]
            self.write(self.format_string_value(field1617))
            self.newline()
            field1618 = unwrapped_fields1616[1]
            self.write(self.format_string_value(field1618))
            self.dedent()
            self.write(")")

    def pretty_iceberg_from_snapshot(self, msg: str):
        flat1621 = self._try_flat(msg, self.pretty_iceberg_from_snapshot)
        if flat1621 is not None:
            assert flat1621 is not None
            self.write(flat1621)
            return None
        else:
            fields1620 = msg
            self.write("(from_snapshot")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1620))
            self.dedent()
            self.write(")")

    def pretty_iceberg_to_snapshot(self, msg: str):
        flat1623 = self._try_flat(msg, self.pretty_iceberg_to_snapshot)
        if flat1623 is not None:
            assert flat1623 is not None
            self.write(flat1623)
            return None
        else:
            fields1622 = msg
            self.write("(to_snapshot")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1622))
            self.dedent()
            self.write(")")

    def pretty_undefine(self, msg: transactions_pb2.Undefine):
        flat1626 = self._try_flat(msg, self.pretty_undefine)
        if flat1626 is not None:
            assert flat1626 is not None
            self.write(flat1626)
            return None
        else:
            _dollar_dollar = msg
            fields1624 = _dollar_dollar.fragment_id
            assert fields1624 is not None
            unwrapped_fields1625 = fields1624
            self.write("(undefine")
            self.indent_sexp()
            self.newline()
            self.pretty_fragment_id(unwrapped_fields1625)
            self.dedent()
            self.write(")")

    def pretty_context(self, msg: transactions_pb2.Context):
        flat1631 = self._try_flat(msg, self.pretty_context)
        if flat1631 is not None:
            assert flat1631 is not None
            self.write(flat1631)
            return None
        else:
            _dollar_dollar = msg
            fields1627 = _dollar_dollar.relations
            assert fields1627 is not None
            unwrapped_fields1628 = fields1627
            self.write("(context")
            self.indent_sexp()
            if not len(unwrapped_fields1628) == 0:
                self.newline()
                for i1630, elem1629 in enumerate(unwrapped_fields1628):
                    if (i1630 > 0):
                        self.newline()
                    self.pretty_relation_id(elem1629)
            self.dedent()
            self.write(")")

    def pretty_snapshot(self, msg: transactions_pb2.Snapshot):
        flat1638 = self._try_flat(msg, self.pretty_snapshot)
        if flat1638 is not None:
            assert flat1638 is not None
            self.write(flat1638)
            return None
        else:
            _dollar_dollar = msg
            fields1632 = (_dollar_dollar.prefix, _dollar_dollar.mappings,)
            assert fields1632 is not None
            unwrapped_fields1633 = fields1632
            self.write("(snapshot")
            self.indent_sexp()
            self.newline()
            field1634 = unwrapped_fields1633[0]
            self.pretty_edb_path(field1634)
            field1635 = unwrapped_fields1633[1]
            if not len(field1635) == 0:
                self.newline()
                for i1637, elem1636 in enumerate(field1635):
                    if (i1637 > 0):
                        self.newline()
                    self.pretty_snapshot_mapping(elem1636)
            self.dedent()
            self.write(")")

    def pretty_snapshot_mapping(self, msg: transactions_pb2.SnapshotMapping):
        flat1643 = self._try_flat(msg, self.pretty_snapshot_mapping)
        if flat1643 is not None:
            assert flat1643 is not None
            self.write(flat1643)
            return None
        else:
            _dollar_dollar = msg
            fields1639 = (_dollar_dollar.destination_path, _dollar_dollar.source_relation,)
            assert fields1639 is not None
            unwrapped_fields1640 = fields1639
            field1641 = unwrapped_fields1640[0]
            self.pretty_edb_path(field1641)
            self.write(" ")
            field1642 = unwrapped_fields1640[1]
            self.pretty_relation_id(field1642)

    def pretty_epoch_reads(self, msg: Sequence[transactions_pb2.Read]):
        flat1647 = self._try_flat(msg, self.pretty_epoch_reads)
        if flat1647 is not None:
            assert flat1647 is not None
            self.write(flat1647)
            return None
        else:
            fields1644 = msg
            self.write("(reads")
            self.indent_sexp()
            if not len(fields1644) == 0:
                self.newline()
                for i1646, elem1645 in enumerate(fields1644):
                    if (i1646 > 0):
                        self.newline()
                    self.pretty_read(elem1645)
            self.dedent()
            self.write(")")

    def pretty_read(self, msg: transactions_pb2.Read):
        flat1658 = self._try_flat(msg, self.pretty_read)
        if flat1658 is not None:
            assert flat1658 is not None
            self.write(flat1658)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("demand"):
                _t1874 = _dollar_dollar.demand
            else:
                _t1874 = None
            deconstruct_result1656 = _t1874
            if deconstruct_result1656 is not None:
                assert deconstruct_result1656 is not None
                unwrapped1657 = deconstruct_result1656
                self.pretty_demand(unwrapped1657)
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("output"):
                    _t1875 = _dollar_dollar.output
                else:
                    _t1875 = None
                deconstruct_result1654 = _t1875
                if deconstruct_result1654 is not None:
                    assert deconstruct_result1654 is not None
                    unwrapped1655 = deconstruct_result1654
                    self.pretty_output(unwrapped1655)
                else:
                    _dollar_dollar = msg
                    if _dollar_dollar.HasField("what_if"):
                        _t1876 = _dollar_dollar.what_if
                    else:
                        _t1876 = None
                    deconstruct_result1652 = _t1876
                    if deconstruct_result1652 is not None:
                        assert deconstruct_result1652 is not None
                        unwrapped1653 = deconstruct_result1652
                        self.pretty_what_if(unwrapped1653)
                    else:
                        _dollar_dollar = msg
                        if _dollar_dollar.HasField("abort"):
                            _t1877 = _dollar_dollar.abort
                        else:
                            _t1877 = None
                        deconstruct_result1650 = _t1877
                        if deconstruct_result1650 is not None:
                            assert deconstruct_result1650 is not None
                            unwrapped1651 = deconstruct_result1650
                            self.pretty_abort(unwrapped1651)
                        else:
                            _dollar_dollar = msg
                            if _dollar_dollar.HasField("export"):
                                _t1878 = _dollar_dollar.export
                            else:
                                _t1878 = None
                            deconstruct_result1648 = _t1878
                            if deconstruct_result1648 is not None:
                                assert deconstruct_result1648 is not None
                                unwrapped1649 = deconstruct_result1648
                                self.pretty_export(unwrapped1649)
                            else:
                                raise ParseError("No matching rule for read")

    def pretty_demand(self, msg: transactions_pb2.Demand):
        flat1661 = self._try_flat(msg, self.pretty_demand)
        if flat1661 is not None:
            assert flat1661 is not None
            self.write(flat1661)
            return None
        else:
            _dollar_dollar = msg
            fields1659 = _dollar_dollar.relation_id
            assert fields1659 is not None
            unwrapped_fields1660 = fields1659
            self.write("(demand")
            self.indent_sexp()
            self.newline()
            self.pretty_relation_id(unwrapped_fields1660)
            self.dedent()
            self.write(")")

    def pretty_output(self, msg: transactions_pb2.Output):
        flat1666 = self._try_flat(msg, self.pretty_output)
        if flat1666 is not None:
            assert flat1666 is not None
            self.write(flat1666)
            return None
        else:
            _dollar_dollar = msg
            fields1662 = (_dollar_dollar.name, _dollar_dollar.relation_id,)
            assert fields1662 is not None
            unwrapped_fields1663 = fields1662
            self.write("(output")
            self.indent_sexp()
            self.newline()
            field1664 = unwrapped_fields1663[0]
            self.pretty_name(field1664)
            self.newline()
            field1665 = unwrapped_fields1663[1]
            self.pretty_relation_id(field1665)
            self.dedent()
            self.write(")")

    def pretty_what_if(self, msg: transactions_pb2.WhatIf):
        flat1671 = self._try_flat(msg, self.pretty_what_if)
        if flat1671 is not None:
            assert flat1671 is not None
            self.write(flat1671)
            return None
        else:
            _dollar_dollar = msg
            fields1667 = (_dollar_dollar.branch, _dollar_dollar.epoch,)
            assert fields1667 is not None
            unwrapped_fields1668 = fields1667
            self.write("(what_if")
            self.indent_sexp()
            self.newline()
            field1669 = unwrapped_fields1668[0]
            self.pretty_name(field1669)
            self.newline()
            field1670 = unwrapped_fields1668[1]
            self.pretty_epoch(field1670)
            self.dedent()
            self.write(")")

    def pretty_abort(self, msg: transactions_pb2.Abort):
        flat1677 = self._try_flat(msg, self.pretty_abort)
        if flat1677 is not None:
            assert flat1677 is not None
            self.write(flat1677)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.name != "abort":
                _t1879 = _dollar_dollar.name
            else:
                _t1879 = None
            fields1672 = (_t1879, _dollar_dollar.relation_id,)
            assert fields1672 is not None
            unwrapped_fields1673 = fields1672
            self.write("(abort")
            self.indent_sexp()
            field1674 = unwrapped_fields1673[0]
            if field1674 is not None:
                self.newline()
                assert field1674 is not None
                opt_val1675 = field1674
                self.pretty_name(opt_val1675)
            self.newline()
            field1676 = unwrapped_fields1673[1]
            self.pretty_relation_id(field1676)
            self.dedent()
            self.write(")")

    def pretty_export(self, msg: transactions_pb2.Export):
        flat1682 = self._try_flat(msg, self.pretty_export)
        if flat1682 is not None:
            assert flat1682 is not None
            self.write(flat1682)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("csv_config"):
                _t1880 = _dollar_dollar.csv_config
            else:
                _t1880 = None
            deconstruct_result1680 = _t1880
            if deconstruct_result1680 is not None:
                assert deconstruct_result1680 is not None
                unwrapped1681 = deconstruct_result1680
                self.write("(export")
                self.indent_sexp()
                self.newline()
                self.pretty_export_csv_config(unwrapped1681)
                self.dedent()
                self.write(")")
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("iceberg_config"):
                    _t1881 = _dollar_dollar.iceberg_config
                else:
                    _t1881 = None
                deconstruct_result1678 = _t1881
                if deconstruct_result1678 is not None:
                    assert deconstruct_result1678 is not None
                    unwrapped1679 = deconstruct_result1678
                    self.write("(export_iceberg")
                    self.indent_sexp()
                    self.newline()
                    self.pretty_export_iceberg_config(unwrapped1679)
                    self.dedent()
                    self.write(")")
                else:
                    raise ParseError("No matching rule for export")

    def pretty_export_csv_config(self, msg: transactions_pb2.ExportCSVConfig):
        flat1693 = self._try_flat(msg, self.pretty_export_csv_config)
        if flat1693 is not None:
            assert flat1693 is not None
            self.write(flat1693)
            return None
        else:
            _dollar_dollar = msg
            if len(_dollar_dollar.data_columns) == 0:
                _t1883 = self.deconstruct_export_csv_output_location(_dollar_dollar)
                _t1882 = (_t1883, _dollar_dollar.csv_source, _dollar_dollar.csv_config,)
            else:
                _t1882 = None
            deconstruct_result1688 = _t1882
            if deconstruct_result1688 is not None:
                assert deconstruct_result1688 is not None
                unwrapped1689 = deconstruct_result1688
                self.write("(export_csv_config_v2")
                self.indent_sexp()
                self.newline()
                field1690 = unwrapped1689[0]
                self.pretty_export_csv_output_location(field1690)
                self.newline()
                field1691 = unwrapped1689[1]
                self.pretty_export_csv_source(field1691)
                self.newline()
                field1692 = unwrapped1689[2]
                self.pretty_csv_config(field1692)
                self.dedent()
                self.write(")")
            else:
                _dollar_dollar = msg
                if len(_dollar_dollar.data_columns) != 0:
                    _t1885 = self.deconstruct_export_csv_config(_dollar_dollar)
                    _t1884 = (_dollar_dollar.path, _dollar_dollar.data_columns, _t1885,)
                else:
                    _t1884 = None
                deconstruct_result1683 = _t1884
                if deconstruct_result1683 is not None:
                    assert deconstruct_result1683 is not None
                    unwrapped1684 = deconstruct_result1683
                    self.write("(export_csv_config")
                    self.indent_sexp()
                    self.newline()
                    field1685 = unwrapped1684[0]
                    self.pretty_export_csv_path(field1685)
                    self.newline()
                    field1686 = unwrapped1684[1]
                    self.pretty_export_csv_columns_list(field1686)
                    self.newline()
                    field1687 = unwrapped1684[2]
                    self.pretty_config_dict(field1687)
                    self.dedent()
                    self.write(")")
                else:
                    raise ParseError("No matching rule for export_csv_config")

    def pretty_export_csv_output_location(self, msg: tuple[str, str]):
        flat1698 = self._try_flat(msg, self.pretty_export_csv_output_location)
        if flat1698 is not None:
            assert flat1698 is not None
            self.write(flat1698)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar[0] != "":
                _t1886 = _dollar_dollar[0]
            else:
                _t1886 = None
            deconstruct_result1696 = _t1886
            if deconstruct_result1696 is not None:
                assert deconstruct_result1696 is not None
                unwrapped1697 = deconstruct_result1696
                self.write("(path")
                self.indent_sexp()
                self.newline()
                self.write(self.format_string_value(unwrapped1697))
                self.dedent()
                self.write(")")
            else:
                _dollar_dollar = msg
                if _dollar_dollar[1] != "":
                    _t1887 = _dollar_dollar[1]
                else:
                    _t1887 = None
                deconstruct_result1694 = _t1887
                if deconstruct_result1694 is not None:
                    assert deconstruct_result1694 is not None
                    unwrapped1695 = deconstruct_result1694
                    self.write("(transaction_output_name")
                    self.indent_sexp()
                    self.newline()
                    self.pretty_name(unwrapped1695)
                    self.dedent()
                    self.write(")")
                else:
                    raise ParseError("No matching rule for export_csv_output_location")

    def pretty_export_csv_source(self, msg: transactions_pb2.ExportCSVSource):
        flat1705 = self._try_flat(msg, self.pretty_export_csv_source)
        if flat1705 is not None:
            assert flat1705 is not None
            self.write(flat1705)
            return None
        else:
            _dollar_dollar = msg
            if _dollar_dollar.HasField("gnf_columns"):
                _t1888 = _dollar_dollar.gnf_columns.columns
            else:
                _t1888 = None
            deconstruct_result1701 = _t1888
            if deconstruct_result1701 is not None:
                assert deconstruct_result1701 is not None
                unwrapped1702 = deconstruct_result1701
                self.write("(gnf_columns")
                self.indent_sexp()
                if not len(unwrapped1702) == 0:
                    self.newline()
                    for i1704, elem1703 in enumerate(unwrapped1702):
                        if (i1704 > 0):
                            self.newline()
                        self.pretty_export_csv_column(elem1703)
                self.dedent()
                self.write(")")
            else:
                _dollar_dollar = msg
                if _dollar_dollar.HasField("table_def"):
                    _t1889 = _dollar_dollar.table_def
                else:
                    _t1889 = None
                deconstruct_result1699 = _t1889
                if deconstruct_result1699 is not None:
                    assert deconstruct_result1699 is not None
                    unwrapped1700 = deconstruct_result1699
                    self.write("(table_def")
                    self.indent_sexp()
                    self.newline()
                    self.pretty_relation_id(unwrapped1700)
                    self.dedent()
                    self.write(")")
                else:
                    raise ParseError("No matching rule for export_csv_source")

    def pretty_export_csv_column(self, msg: transactions_pb2.ExportCSVColumn):
        flat1710 = self._try_flat(msg, self.pretty_export_csv_column)
        if flat1710 is not None:
            assert flat1710 is not None
            self.write(flat1710)
            return None
        else:
            _dollar_dollar = msg
            fields1706 = (_dollar_dollar.column_name, _dollar_dollar.column_data,)
            assert fields1706 is not None
            unwrapped_fields1707 = fields1706
            self.write("(column")
            self.indent_sexp()
            self.newline()
            field1708 = unwrapped_fields1707[0]
            self.write(self.format_string_value(field1708))
            self.newline()
            field1709 = unwrapped_fields1707[1]
            self.pretty_relation_id(field1709)
            self.dedent()
            self.write(")")

    def pretty_export_csv_path(self, msg: str):
        flat1712 = self._try_flat(msg, self.pretty_export_csv_path)
        if flat1712 is not None:
            assert flat1712 is not None
            self.write(flat1712)
            return None
        else:
            fields1711 = msg
            self.write("(path")
            self.indent_sexp()
            self.newline()
            self.write(self.format_string_value(fields1711))
            self.dedent()
            self.write(")")

    def pretty_export_csv_columns_list(self, msg: Sequence[transactions_pb2.ExportCSVColumn]):
        flat1716 = self._try_flat(msg, self.pretty_export_csv_columns_list)
        if flat1716 is not None:
            assert flat1716 is not None
            self.write(flat1716)
            return None
        else:
            fields1713 = msg
            self.write("(columns")
            self.indent_sexp()
            if not len(fields1713) == 0:
                self.newline()
                for i1715, elem1714 in enumerate(fields1713):
                    if (i1715 > 0):
                        self.newline()
                    self.pretty_export_csv_column(elem1714)
            self.dedent()
            self.write(")")

    def pretty_export_iceberg_config(self, msg: transactions_pb2.ExportIcebergConfig):
        flat1725 = self._try_flat(msg, self.pretty_export_iceberg_config)
        if flat1725 is not None:
            assert flat1725 is not None
            self.write(flat1725)
            return None
        else:
            _dollar_dollar = msg
            _t1890 = self.deconstruct_export_iceberg_config_optional(_dollar_dollar)
            fields1717 = (_dollar_dollar.locator, _dollar_dollar.config, _dollar_dollar.table_def, sorted(_dollar_dollar.table_properties.items()), _t1890,)
            assert fields1717 is not None
            unwrapped_fields1718 = fields1717
            self.write("(export_iceberg_config")
            self.indent_sexp()
            self.newline()
            field1719 = unwrapped_fields1718[0]
            self.pretty_iceberg_locator(field1719)
            self.newline()
            field1720 = unwrapped_fields1718[1]
            self.pretty_iceberg_catalog_config(field1720)
            self.newline()
            field1721 = unwrapped_fields1718[2]
            self.pretty_export_iceberg_table_def(field1721)
            self.newline()
            field1722 = unwrapped_fields1718[3]
            self.pretty_iceberg_table_properties(field1722)
            field1723 = unwrapped_fields1718[4]
            if field1723 is not None:
                self.newline()
                assert field1723 is not None
                opt_val1724 = field1723
                self.pretty_config_dict(opt_val1724)
            self.dedent()
            self.write(")")

    def pretty_export_iceberg_table_def(self, msg: logic_pb2.RelationId):
        flat1727 = self._try_flat(msg, self.pretty_export_iceberg_table_def)
        if flat1727 is not None:
            assert flat1727 is not None
            self.write(flat1727)
            return None
        else:
            fields1726 = msg
            self.write("(table_def")
            self.indent_sexp()
            self.newline()
            self.pretty_relation_id(fields1726)
            self.dedent()
            self.write(")")

    def pretty_iceberg_table_properties(self, msg: Sequence[tuple[str, str]]):
        flat1731 = self._try_flat(msg, self.pretty_iceberg_table_properties)
        if flat1731 is not None:
            assert flat1731 is not None
            self.write(flat1731)
            return None
        else:
            fields1728 = msg
            self.write("(table_properties")
            self.indent_sexp()
            if not len(fields1728) == 0:
                self.newline()
                for i1730, elem1729 in enumerate(fields1728):
                    if (i1730 > 0):
                        self.newline()
                    self.pretty_iceberg_property_entry(elem1729)
            self.dedent()
            self.write(")")


    # --- Auto-generated printers for uncovered proto types ---

    def pretty_debug_info(self, msg: fragments_pb2.DebugInfo):
        self.write("(debug_info")
        self.indent_sexp()
        for _idx, _rid in enumerate(msg.ids):
            self.newline()
            self.write("(")
            _t1947 = logic_pb2.UInt128Value(low=_rid.id_low, high=_rid.id_high)
            self.pprint_dispatch(_t1947)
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
