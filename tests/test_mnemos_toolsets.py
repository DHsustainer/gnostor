"""Tests for Mnemos memory toolsets registration in toolsets.py."""

import sys
from pathlib import Path

import pytest

PROJECT_ROOT = Path(__file__).parent.parent
if str(PROJECT_ROOT) not in sys.path:
    sys.path.insert(0, str(PROJECT_ROOT))

from toolsets import TOOLSETS, get_toolset, resolve_toolset


MEMORY_CORE_TOOLS = [
    "memory_remember",
    "memory_recall",
    "memory_learn",
    "memory_query",
    "memory_consolidate",
    "memory_synthesize",
    "memory_get_identity",
    "memory_update_profile",
    "memory_search",
]

MEMORY_ADVANCED_TOOLS = [
    "memory_forget",
    "memory_define_identity",
    "memory_get_profile",
    "memory_remember_core",
    "memory_recall_core",
    "memory_share",
    "memory_prune",
    "memory_stats",
    "memory_export",
    "memory_import",
]


class TestMemoryToolsets:
    def test_memory_core_toolset_exists(self):
        assert "memory-core" in TOOLSETS

    def test_memory_advanced_toolset_exists(self):
        assert "memory-advanced" in TOOLSETS

    def test_memory_core_contains_essential_tools(self):
        toolset = get_toolset("memory-core")
        assert toolset is not None
        tools = toolset["tools"]
        for tool in MEMORY_CORE_TOOLS:
            assert tool in tools, f"{tool!r} not found in memory-core toolset"

    def test_memory_advanced_contains_management_tools(self):
        toolset = get_toolset("memory-advanced")
        assert toolset is not None
        tools = toolset["tools"]
        for tool in MEMORY_ADVANCED_TOOLS:
            assert tool in tools, f"{tool!r} not found in memory-advanced toolset"

    def test_memory_synthesize_in_core(self):
        toolset = get_toolset("memory-core")
        assert "memory_synthesize" in toolset["tools"]

    def test_hermes_cli_includes_memory_core(self):
        hermes_cli = TOOLSETS.get("hermes-cli")
        assert hermes_cli is not None
        assert "memory-core" in hermes_cli.get("includes", [])

    def test_hermes_cron_includes_memory_core(self):
        hermes_cron = TOOLSETS.get("hermes-cron")
        assert hermes_cron is not None
        assert "memory-core" in hermes_cron.get("includes", [])

    def test_resolve_hermes_cli_includes_memory_tools(self):
        """resolve_toolset('hermes-cli') should include memory tools via includes."""
        resolved = resolve_toolset("hermes-cli")
        for tool in ["memory_remember", "memory_recall", "memory_learn", "memory_search"]:
            assert tool in resolved, f"{tool!r} missing from resolved hermes-cli toolset"

    def test_memory_tools_not_duplicated_in_core_tools(self):
        """Memory tools should NOT be in _HERMES_CORE_TOOLS (they're opt-in via includes)."""
        from toolsets import _HERMES_CORE_TOOLS
        for tool in MEMORY_CORE_TOOLS + MEMORY_ADVANCED_TOOLS:
            assert tool not in _HERMES_CORE_TOOLS, (
                f"{tool!r} was added to _HERMES_CORE_TOOLS — it should stay in memory-core/memory-advanced"
            )
