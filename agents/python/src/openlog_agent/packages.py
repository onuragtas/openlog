"""The installed distributions, sent once per process start as one OTLP log record (docs/contracts/apm.md §14).

openlog compares them with the known vulnerabilities. Names and versions only, never a path.

Nothing runs while the application starts: the list is read half a minute later on a timer thread, from the names of the
``*.dist-info`` directories and without opening a file. A process that ends before that sends none.
"""

from __future__ import annotations

import itertools
import json
import os
import re
import sys
import threading
import time
from typing import Any, Callable, Dict, Iterable, List, Mapping, Optional, Tuple

from .version import __version__

PACKAGES_EVENT = "app.packages"
DELAY = 30.0
#: in a forked worker: later than its parent, which has the same packages but not the application's modules
DELAY_IN_CHILD = 35.0
MAX_PACKAGES = 4000
#: entries read per directory: the working directory is on the path too, and may hold an application's millions of files
MAX_ENTRIES = 50_000

# "Flask-3.0.0.dist-info", "PyYAML-6.0-py3.9-linux-x86_64.egg-info"
_INFO_DIR = re.compile(
    r"^(?P<name>[A-Za-z0-9][A-Za-z0-9._]*?(?:-[A-Za-z_][A-Za-z0-9._]*)*)-(?P<version>\d[^-]*)(?:-py\d[^/]*)?\.(?:dist|egg)-info$"
)


def _normalize(name: str) -> str:
    return re.sub(r"[-_.]+", "-", name).lower()


def collect_packages(
    paths: Optional[Iterable[str]] = None, modules: Optional[Mapping[str, Any]] = None
) -> Tuple[List[list], bool]:
    """``[name, version]`` or ``[name, version, 1]`` per distribution, and whether the list was cut.

    The 1 says that it is in use. That is only known where the import name is the distribution's (``flask``, not
    ``yaml`` of PyYAML): the exact answer would need every distribution's file list.
    """
    found: Dict[str, list] = {}
    loaded = {_normalize(m) for m in list(sys.modules if modules is None else modules) if "." not in m}
    for path in list(sys.path if paths is None else paths):
        if not isinstance(path, str):  # bytes and Path objects are ignored by the import system as well
            continue
        try:
            with os.scandir(path or ".") as entries:
                names = [e.name for e in itertools.islice(entries, MAX_ENTRIES)]
        except OSError:  # a zip file, or a directory that does not exist
            continue
        for n in names:
            m = _INFO_DIR.match(n)
            if m is None:
                continue
            key = _normalize(m["name"])
            # The first one on the path is the one that is imported.
            if key not in found:
                found[key] = [key, m["version"], 1] if key in loaded else [key, m["version"]]
    out = sorted(found.values(), key=lambda p: (len(p) != 3, p[0]))
    return out[:MAX_PACKAGES], len(out) > MAX_PACKAGES


def _emit(logger_provider: Any, packages: List[list], truncated: bool) -> None:
    from opentelemetry._logs import SeverityNumber  # pylint: disable=import-outside-toplevel

    attributes: Dict[str, Any] = {"app.packages.ecosystem": "PyPI"}
    if truncated:
        attributes["app.packages.truncated"] = True
    now = time.time_ns()
    logger_provider.get_logger("openlog", __version__).emit(
        timestamp=now,
        observed_timestamp=now,
        severity_number=SeverityNumber.INFO,
        body=json.dumps(packages, separators=(",", ":")),
        attributes=attributes,
        event_name=PACKAGES_EVENT,
    )


class PackageReporter:
    """Sends the list after a delay, in this process and in each one that is forked from it."""

    def __init__(self, logger_provider: Any, on_error: Callable[[Exception], None], delay: float = DELAY) -> None:
        self._provider = logger_provider
        self._on_error = on_error
        self._timer: Optional[threading.Timer] = None
        self._stopped = False
        self._schedule(delay)
        if hasattr(os, "register_at_fork"):
            os.register_at_fork(after_in_child=self._after_fork)

    def _schedule(self, delay: float) -> None:
        try:
            self._timer = threading.Timer(delay, self._run)
            self._timer.daemon = True
            self._timer.start()
        except Exception as exc:  # pylint: disable=broad-except
            # No thread to be had, as at a limit of the container: the application starts without this list.
            self._timer = None
            self._on_error(exc)

    def _after_fork(self) -> None:
        if not self._stopped:
            self._schedule(DELAY_IN_CHILD)

    def _run(self) -> None:
        try:
            packages, truncated = collect_packages()
            if packages and not self._stopped:
                _emit(self._provider, packages, truncated)
        except Exception as exc:  # pylint: disable=broad-except
            self._on_error(exc)

    def stop(self) -> None:
        self._stopped = True
        if self._timer is not None:
            self._timer.cancel()
