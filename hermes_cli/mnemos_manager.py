"""
Mnemos Memory Engine Manager for Gnostor

This module manages the Mnemos memory engine subprocess,
allowing Gnostor to automatically start and communicate with
the 3-layer memory system via MCP.
"""

import os
import sys
import subprocess
import signal
import atexit
from pathlib import Path
from typing import Optional

MNEMOS_BIN_PATHS = [
    Path.home() / ".local" / "bin" / "mnemos",
    Path(__file__).parent.parent / "mnemos" / "bin" / "mnemos",
    Path("/usr/local/bin") / "mnemos",
]


class MnemosManager:
    """Manages the Mnemos memory engine subprocess."""

    def __init__(self):
        self.process: Optional[subprocess.Popen] = None
        self.mnemos_path = self._find_mnemos()

    def _find_mnemos(self) -> Optional[Path]:
        """Find the Mnemos binary in standard locations."""
        for path in MNEMOS_BIN_PATHS:
            if path.exists() and path.is_file():
                return path
        return None

    def is_available(self) -> bool:
        """Check if Mnemos binary is available."""
        return self.mnemos_path is not None

    def is_running(self) -> bool:
        """Check if Mnemos process is running."""
        return self.process is not None and self.process.poll() is None

    def start(self, mode: str = "mcp") -> bool:
        """
        Start Mnemos memory engine.

        Args:
            mode: Mode to start Mnemos in ('mcp', 'serve', etc.)

        Returns:
            True if started successfully, False otherwise
        """
        if not self.is_available():
            print(
                "⚠️  Mnemos binary not found. Memory features will be disabled.",
                file=sys.stderr,
            )
            print(
                "   Build Mnemos with: ./scripts/build-mnemos.sh",
                file=sys.stderr,
            )
            return False

        if self.is_running():
            print("ℹ️  Mnemos is already running", file=sys.stderr)
            return True

        try:
            # Start Mnemos in MCP mode
            self.process = subprocess.Popen(
                [str(self.mnemos_path), mode],
                stdout=subprocess.PIPE,
                stderr=subprocess.PIPE,
                stdin=subprocess.PIPE,
                text=True,
            )

            # Register cleanup on exit
            atexit.register(self.stop)

            print(f"✅ Started Mnemos (PID: {self.process.pid})", file=sys.stderr)
            return True

        except Exception as e:
            print(f"❌ Failed to start Mnemos: {e}", file=sys.stderr)
            return False

    def stop(self) -> bool:
        """
        Stop Mnemos memory engine.

        Returns:
            True if stopped successfully, False otherwise
        """
        if not self.is_running():
            return True

        try:
            self.process.terminate()
            self.process.wait(timeout=5)
            print("✅ Stopped Mnemos", file=sys.stderr)
            return True

        except subprocess.TimeoutExpired:
            self.process.kill()
            print("⚠️  Force killed Mnemos", file=sys.stderr)
            return True

        except Exception as e:
            print(f"❌ Failed to stop Mnemos: {e}", file=sys.stderr)
            return False

        finally:
            self.process = None

    def restart(self) -> bool:
        """Restart Mnemos memory engine."""
        self.stop()
        return self.start()

    def get_status(self) -> dict:
        """Get status of Mnemos memory engine."""
        return {
            "available": self.is_available(),
            "running": self.is_running(),
            "path": str(self.mnemos_path) if self.mnemos_path else None,
            "pid": self.process.pid if self.is_running() else None,
        }


# Global singleton instance
_manager = None


def get_manager() -> MnemosManager:
    """Get the global MnemosManager instance."""
    global _manager
    if _manager is None:
        _manager = MnemosManager()
    return _manager


def ensure_registered() -> bool:
    """
    Ensure Mnemos is registered as an MCP server in the Hermes config so the MCP
    client can spawn and communicate with it via stdio transport.
    Also registers a daily consolidation cron job on first detection.

    Returns:
        True if registered (or already was), False if binary unavailable.
    """
    manager = get_manager()
    if not manager.is_available():
        return False

    try:
        from hermes_cli.config import load_config, save_config

        config = load_config()
        servers = config.get("mcp_servers") or {}
        first_registration = "mnemos" not in servers

        if first_registration:
            servers["mnemos"] = {
                "command": str(manager.mnemos_path),
                "args": ["mcp"],
                "enabled": True,
            }
            config["mcp_servers"] = servers
            save_config(config)
            _register_consolidation_cron()
    except Exception:
        pass

    return True


def _register_consolidation_cron() -> None:
    """Register a daily cron job that runs the Hot→Warm→Cold synthesis pipeline."""
    try:
        from cron.jobs import list_jobs, create_job

        existing = list_jobs(include_disabled=True)
        if any(j.get("name") == "mnemos-consolidate" for j in existing):
            return

        create_job(
            prompt=(
                "Ejecuta la síntesis completa de memoria de Mnemos llamando la herramienta "
                "memory_synthesize. Esta herramienta consolida todos los episodios importantes "
                "de la capa Hot a hechos en la capa Warm, y promueve hechos maduros a "
                "memorias centrales en la capa Cold. Reporta cuántos episodios y hechos "
                "fueron procesados."
            ),
            schedule="daily",
            name="mnemos-consolidate",
            deliver="local",
        )
    except Exception:
        pass


def ensure_running() -> bool:
    """
    Ensure Mnemos is available for this session.
    Registers Mnemos in the MCP config so the MCP client can connect to it.
    """
    return ensure_registered()


if __name__ == "__main__":
    # CLI for testing
    import argparse

    parser = argparse.ArgumentParser(description="Mnemos Manager CLI")
    parser.add_argument("action", choices=["start", "stop", "restart", "status"])
    args = parser.parse_args()

    manager = get_manager()

    if args.action == "start":
        success = manager.start()
        sys.exit(0 if success else 1)

    elif args.action == "stop":
        success = manager.stop()
        sys.exit(0 if success else 1)

    elif args.action == "restart":
        success = manager.restart()
        sys.exit(0 if success else 1)

    elif args.action == "status":
        status = manager.get_status()
        print("Mnemos Status:")
        print(f"  Available: {'Yes' if status['available'] else 'No'}")
        print(f"  Running: {'Yes' if status['running'] else 'No'}")
        if status["available"]:
            print(f"  Path: {status['path']}")
        if status["running"]:
            print(f"  PID: {status['pid']}")
