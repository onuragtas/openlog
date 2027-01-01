import json
import os
import subprocess
import sys
import textwrap
import time

from opentelemetry.sdk._logs import LoggerProvider
from opentelemetry.sdk._logs.export import SimpleLogRecordProcessor

try:
    from opentelemetry.sdk._logs.export import InMemoryLogRecordExporter as InMemoryExporter
except ImportError:  # older SDKs
    from opentelemetry.sdk._logs.export import InMemoryLogExporter as InMemoryExporter

from openlog_agent import packages
from openlog_agent.config import load_config
from openlog_agent.packages import PackageReporter, collect_packages


def test_collect(tmp_path):
    first, second = tmp_path / "a", tmp_path / "b"
    for d in (
        first / "Flask-3.0.0.dist-info",
        first / "typing_extensions-4.12.2.dist-info",
        first / "zope.interface-6.4.post2.dist-info",
        first / "PyYAML-6.0-py3.9-linux-x86_64.egg-info",
        first / "ruamel.yaml.clib-0.2.8.dist-info",
        first / "backports-zoneinfo-0.2.1.dist-info",
        first / "flask",
        first / "not-a-version.dist-info",
        second / "flask-1.0.dist-info",
    ):
        d.mkdir(parents=True)
    got, truncated = collect_packages(
        [str(first), str(second), str(tmp_path / "missing")], {"flask": None, "yaml": None, "os.path": None}
    )
    assert got == [
        ["flask", "3.0.0", 1],
        ["backports-zoneinfo", "0.2.1"],
        ["pyyaml", "6.0"],
        ["ruamel-yaml-clib", "0.2.8"],
        ["typing-extensions", "4.12.2"],
        ["zope-interface", "6.4.post2"],
    ]
    assert not truncated


def test_the_list_is_cut(tmp_path, monkeypatch):
    monkeypatch.setattr(packages, "MAX_PACKAGES", 2)
    for n in ("a", "b", "zz"):
        (tmp_path / f"{n}-1.0.dist-info").mkdir()
    got, truncated = collect_packages([str(tmp_path)], {"zz": None})
    assert got == [["zz", "1.0", 1], ["a", "1.0"]]
    assert truncated


def test_a_huge_directory_is_not_read_to_its_end(tmp_path, monkeypatch):
    monkeypatch.setattr(packages, "MAX_ENTRIES", 3)
    for n in range(10):
        (tmp_path / f"p{n}-1.0.dist-info").mkdir()
    assert len(collect_packages([b"/bytes", str(tmp_path)], {})[0]) == 3


def test_no_thread_does_not_break_the_start(monkeypatch):
    def start(self):
        raise RuntimeError("can't start new thread")

    monkeypatch.setattr(packages.threading.Timer, "start", start)
    errors = []
    PackageReporter(None, errors.append).stop()
    assert len(errors) == 1


def record_of(exporter):
    logs = exporter.get_finished_logs()
    assert len(logs) == 1
    return getattr(logs[0], "log_record", logs[0])


def test_reporter_sends_this_interpreters_packages():
    exporter, errors = InMemoryExporter(), []
    provider = LoggerProvider()
    provider.add_log_record_processor(SimpleLogRecordProcessor(exporter))
    reporter = PackageReporter(provider, errors.append, delay=0.01)
    deadline = time.time() + 10
    while not exporter.get_finished_logs() and time.time() < deadline and not errors:
        time.sleep(0.01)
    reporter.stop()
    assert errors == []
    record = record_of(exporter)
    assert record.event_name == "app.packages"
    assert dict(record.attributes)["app.packages.ecosystem"] == "PyPI"
    names = {p[0]: p for p in json.loads(record.body)}
    assert names["pytest"][2] == 1
    assert "opentelemetry-sdk" in names


def test_stopped_before_it_was_due():
    exporter = InMemoryExporter()
    provider = LoggerProvider()
    provider.add_log_record_processor(SimpleLogRecordProcessor(exporter))
    PackageReporter(provider, lambda e: None, delay=0.2).stop()
    time.sleep(0.4)
    assert exporter.get_finished_logs() == ()


def test_a_forked_worker_reports_too():
    code = """
        import os, time
        from openlog_agent import packages
        packages.DELAY_IN_CHILD = 0.01
        sent = []
        packages._emit = lambda provider, p, truncated: os.write(1, b"list ")
        r = packages.PackageReporter(None, lambda e: os.write(1, repr(e).encode()), delay=0.01)
        time.sleep(0.5)
        pid = os.fork()
        time.sleep(0.5)
        if pid: os.waitpid(pid, 0)
        os._exit(0)
    """
    out = subprocess.run(
        [sys.executable, "-c", textwrap.dedent(code)], capture_output=True, env=dict(os.environ), check=True, timeout=30
    )
    assert out.stdout == b"list list ", out


def test_option():
    assert load_config({})[0].report_packages is True
    assert load_config({"OPENLOG_REPORT_PACKAGES": "false"})[0].report_packages is False
