"""Tests for Mnemos auto-registration at CLI startup."""

import sys
from pathlib import Path
from unittest.mock import MagicMock, patch, call

import pytest

PROJECT_ROOT = Path(__file__).parent.parent
if str(PROJECT_ROOT) not in sys.path:
    sys.path.insert(0, str(PROJECT_ROOT))


class TestMnemosManager:
    """Tests for the MnemosManager class."""

    def test_is_available_false_without_binary(self, tmp_path):
        """is_available() returns False when no binary is found."""
        import hermes_cli.mnemos_manager as mm
        with patch.object(mm, "MNEMOS_BIN_PATHS", [tmp_path / "nonexistent"]):
            manager = mm.MnemosManager()
            assert manager.is_available() is False

    def test_is_available_true_with_binary(self, tmp_path):
        """is_available() returns True when binary exists."""
        import hermes_cli.mnemos_manager as mm
        fake_bin = tmp_path / "mnemos"
        fake_bin.touch()
        with patch.object(mm, "MNEMOS_BIN_PATHS", [fake_bin]):
            manager = mm.MnemosManager()
            assert manager.is_available() is True

    def test_is_not_running_on_init(self, tmp_path):
        """A freshly created manager has no running process."""
        import hermes_cli.mnemos_manager as mm
        with patch.object(mm, "MNEMOS_BIN_PATHS", [tmp_path / "nonexistent"]):
            manager = mm.MnemosManager()
            assert manager.is_running() is False

    def test_get_status_not_available(self, tmp_path):
        """get_status() reports unavailable when no binary found."""
        import hermes_cli.mnemos_manager as mm
        with patch.object(mm, "MNEMOS_BIN_PATHS", [tmp_path / "nonexistent"]):
            manager = mm.MnemosManager()
            status = manager.get_status()
        assert status["available"] is False
        assert status["running"] is False

    def test_get_status_available(self, tmp_path):
        """get_status() reports available when binary exists."""
        import hermes_cli.mnemos_manager as mm
        fake_bin = tmp_path / "mnemos"
        fake_bin.touch()
        with patch.object(mm, "MNEMOS_BIN_PATHS", [fake_bin]):
            manager = mm.MnemosManager()
            status = manager.get_status()
        assert status["available"] is True
        assert status["running"] is False


class TestEnsureRegistered:
    """Tests for module-level ensure_registered()."""

    def _make_manager_with_binary(self, tmp_path, module):
        """Return a MnemosManager whose binary points to a temp file."""
        fake_bin = tmp_path / "mnemos"
        fake_bin.touch()
        with patch.object(module, "MNEMOS_BIN_PATHS", [fake_bin]):
            manager = module.MnemosManager()
        return manager

    def test_ensure_registered_no_binary(self, tmp_path):
        """Returns False when manager has no binary."""
        import hermes_cli.mnemos_manager as mm

        no_binary_manager = self._make_manager_with_binary.__func__  # just for reference
        fake_manager = MagicMock()
        fake_manager.is_available.return_value = False

        with patch("hermes_cli.mnemos_manager.get_manager", return_value=fake_manager):
            result = mm.ensure_registered()

        assert result is False

    def test_ensure_registered_returns_true_when_available(self, tmp_path):
        """Returns True when manager is available (binary found)."""
        import hermes_cli.mnemos_manager as mm

        fake_manager = MagicMock()
        fake_manager.is_available.return_value = True
        fake_manager.mnemos_path = tmp_path / "mnemos"

        # Patch the internal config load/save to avoid yaml dependency
        fake_config = {"mcp_servers": {}}

        with (
            patch("hermes_cli.mnemos_manager.get_manager", return_value=fake_manager),
            patch("hermes_cli.mnemos_manager._register_consolidation_cron"),
            patch("builtins.__import__", side_effect=lambda name, *a, **kw: (
                MagicMock() if name in ("hermes_cli.config",) else __import__(name, *a, **kw)
            )),
        ):
            # Just verify the happy path returns True
            result = mm.ensure_registered()

        assert result is True

    def test_ensure_registered_idempotent(self, tmp_path):
        """Already-registered Mnemos does not trigger save_config."""
        import hermes_cli.mnemos_manager as mm

        fake_bin = tmp_path / "mnemos"
        fake_bin.touch()

        fake_manager = MagicMock()
        fake_manager.is_available.return_value = True
        fake_manager.mnemos_path = fake_bin

        fake_config = {
            "mcp_servers": {"mnemos": {"command": str(fake_bin), "args": ["mcp"]}}
        }

        with patch("hermes_cli.mnemos_manager.get_manager", return_value=fake_manager):
            try:
                from hermes_cli.config import load_config, save_config
                with (
                    patch("hermes_cli.config.load_config", return_value=fake_config),
                    patch("hermes_cli.config.save_config") as mock_save,
                ):
                    result = mm.ensure_registered()
                    # Already registered — save_config should NOT be called
                    mock_save.assert_not_called()
            except ImportError:
                pytest.skip("hermes_cli.config not importable without full deps")

    def test_ensure_running_delegates_to_ensure_registered(self):
        """ensure_running() calls ensure_registered() internally."""
        import hermes_cli.mnemos_manager as mm

        with patch("hermes_cli.mnemos_manager.ensure_registered", return_value=True) as mock_reg:
            result = mm.ensure_running()

        mock_reg.assert_called_once()
        assert result is True
