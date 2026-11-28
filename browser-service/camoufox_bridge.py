#!/usr/bin/env python3
"""
Camoufox Stealth Browser WebSocket Bridge for Jobtex-Finder.

Launches a Camoufox (anti-detect Firefox) browser instance as a WebSocket server
on port 9389. The Node.js BrowserEngine connects via playwright.firefox.connect()
when a domain triggers stealth mode (bot-detection, 403s, empty SPA).

Usage:
  python camoufox_bridge.py [--port 9389] [--headless] [--humanize]

The bridge auto-restarts Camoufox if it crashes, implements health checks,
and logs connection events for the self-learning loop.
"""

import argparse
import asyncio
import json
import logging
import os
import signal
import sys
import time
from pathlib import Path

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [CamoufoxBridge] %(levelname)s %(message)s",
)
log = logging.getLogger("camoufox_bridge")

# State file for the self-learning loop
DATA_DIR = Path(os.environ.get("JOBTEX_DATA_DIR", str(Path(__file__).resolve().parent.parent / "data")))
STATE_FILE = DATA_DIR / "camoufox_bridge_state.json"


def load_state() -> dict:
    try:
        if STATE_FILE.exists():
            return json.loads(STATE_FILE.read_text())
    except Exception:
        pass
    return {"starts": 0, "crashes": 0, "last_start": None, "connections": 0}


def save_state(state: dict):
    try:
        STATE_FILE.parent.mkdir(parents=True, exist_ok=True)
        STATE_FILE.write_text(json.dumps(state, indent=2))
    except Exception:
        pass


async def run_bridge(port: int, headless: bool, humanize: bool):
    """Launch Camoufox as a persistent WebSocket server with auto-restart."""
    state = load_state()
    max_restarts = 10
    restart_delay = 5  # seconds, with exponential backoff

    for attempt in range(max_restarts):
        state["starts"] += 1
        state["last_start"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
        save_state(state)

        log.info(
            "Starting Camoufox WebSocket server on port %d (attempt %d/%d, headless=%s, humanize=%s)",
            port, attempt + 1, max_restarts, headless, humanize,
        )

        try:
            from camoufox.async_api import AsyncCamoufox

            async with AsyncCamoufox(
                headless=headless,
                humanize=humanize,
                geoip=True,
                # Realistic viewport
                screen={"maxWidth": 1920, "maxHeight": 1080},
            ) as browser:
                # Get the WebSocket endpoint
                ws_endpoint = browser.contexts[0].browser.ws_endpoint if hasattr(browser, 'contexts') else None
                
                if ws_endpoint:
                    log.info("Camoufox browser WS endpoint: %s", ws_endpoint)
                    # Write endpoint to file for Node.js to read
                    endpoint_file = Path(__file__).parent / "data" / "camoufox_ws_endpoint.txt"
                    endpoint_file.parent.mkdir(parents=True, exist_ok=True)
                    endpoint_file.write_text(ws_endpoint)
                
                log.info("Camoufox browser launched successfully, keeping alive...")
                
                # Keep the browser alive until killed
                try:
                    while True:
                        await asyncio.sleep(30)
                        # Health check: verify browser is still connected
                        if not browser.contexts:
                            log.warning("No browser contexts remaining, will restart")
                            break
                except asyncio.CancelledError:
                    log.info("Bridge shutdown requested")
                    return

        except ImportError:
            log.error("camoufox package not installed. Run: pip install -U 'camoufox[geoip]'")
            sys.exit(1)
        except Exception as e:
            state["crashes"] += 1
            save_state(state)
            log.error("Camoufox crashed: %s", e, exc_info=True)

        # Exponential backoff
        delay = min(restart_delay * (2 ** attempt), 120)
        log.info("Restarting in %d seconds...", delay)
        await asyncio.sleep(delay)

    log.error("Max restarts (%d) exceeded, giving up", max_restarts)
    sys.exit(1)


def run_server_mode(port: int, headless: bool):
    """
    Run camoufox as a Playwright WebSocket server using `camoufox.server.launch_server`
    with explicit `executable_path` (avoiding GitHub API version checks).
    Captures the emitted ws:// endpoint from stdout and writes it to data/camoufox_ws_endpoint.txt
    so BrowserEngine can connect to it dynamically.
    """
    import re
    import subprocess
    from camoufox.pkgman import INSTALL_DIR

    local_camoufox = Path(__file__).resolve().parent / ".camoufox" / "camoufox.exe"
    if local_camoufox.exists():
        exe_path = str(local_camoufox)
    else:
        exe_path = str(INSTALL_DIR / "camoufox.exe")
        if not os.path.exists(exe_path):
            # Linux/macOS fallback
            exe_path = str(INSTALL_DIR / "camoufox")

    inline_py = (
        "from camoufox.server import launch_server; "
        f"launch_server(executable_path={exe_path!r}, headless={headless!r}, i_know_what_im_doing=True)"
    )
    cmd = [sys.executable, "-u", "-c", inline_py]
    log.info("Starting Camoufox server with %s", exe_path)

    endpoint_file = DATA_DIR / "camoufox_ws_endpoint.txt"
    endpoint_file.parent.mkdir(parents=True, exist_ok=True)

    proc = subprocess.Popen(
        cmd,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        text=True,
        bufsize=1,
    )

    def handle_signal(signum, frame):
        log.info("Received signal %d, shutting down Camoufox", signum)
        proc.terminate()
        sys.exit(0)

    signal.signal(signal.SIGINT, handle_signal)
    signal.signal(signal.SIGTERM, handle_signal)

    if proc.stdout:
        for line in proc.stdout:
            sys.stdout.write(line)
            sys.stdout.flush()
            m = re.search(r"(ws://[^\s]+)", line)
            if m:
                ws_url = m.group(1).strip()
                endpoint_file.write_text(ws_url, encoding="utf-8")
                log.info("Captured Camoufox WS endpoint -> %s (%s)", endpoint_file, ws_url)

    proc.wait()


def main():
    parser = argparse.ArgumentParser(description="Camoufox Stealth Browser Bridge")
    parser.add_argument("--port", type=int, default=9389, help="WebSocket server port")
    parser.add_argument("--headless", action="store_true", default=True, help="Run headless")
    parser.add_argument("--no-headless", dest="headless", action="store_false")
    parser.add_argument("--humanize", action="store_true", default=True, help="Enable human-like mouse movements")
    parser.add_argument("--mode", choices=["api", "server"], default="server",
                        help="'server' uses CLI server mode, 'api' uses Python API")
    args = parser.parse_args()

    if args.mode == "server":
        run_server_mode(args.port, args.headless)
    else:
        asyncio.run(run_bridge(args.port, args.headless, args.humanize))


if __name__ == "__main__":
    main()
