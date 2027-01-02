// Copies of the data of the organization (docs/contracts/api.md "Data export
// and deletion", D-107): ask for one, see how far it is, save it on the phone.
import 'dart:async';

import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../detail.dart';
import '../files.dart';
import '../session.dart';
import '../usage.dart' show formatBytes;
import 'detail_scaffold.dart';
import 'admin_edit_page.dart';
import 'form_parts.dart';
import 'list_scaffold.dart' show relativeTimeOf;
import 'severity.dart';
import 'step_up_sheet.dart';

class OrgExportsController extends DetailController<DataExportList> {
  OrgExportsController(this.client, {this.poll = const Duration(seconds: 5)});

  final OpenlogClient client;

  /// How often to look while one is being made.
  final Duration poll;
  Timer? _timer;
  bool _disposed = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  /// The server does not have the endpoint while exports are switched off.
  @override
  SessionFailure? kindForStatus(int status) =>
      status == 404 ? const SessionFailure('exportsDisabled', '') : null;

  @override
  Future<DataExportList> fetch() async {
    final next = await client.orgExports();
    _timer?.cancel();
    if (!_disposed &&
        next.exports.any(
          (e) =>
              e.status == DataExportStatus.pending ||
              e.status == DataExportStatus.running,
        )) {
      _timer = Timer(poll, refresh);
    }
    return next;
  }

  @override
  void notifyListeners() {
    if (!_disposed) super.notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    _timer?.cancel();
    super.dispose();
  }
}

class DataExportsScreen extends StatefulWidget {
  const DataExportsScreen({
    super.key,
    required this.session,
    required this.client,
    this.save = saveFile,
  });

  final SessionController session;
  final OpenlogClient client;
  final SaveFile save;

  @override
  State<DataExportsScreen> createState() => _DataExportsScreenState();
}

class _DataExportsScreenState extends State<DataExportsScreen>
    with Changes<DataExportsScreen> {
  late final _c = OrgExportsController(widget.client);
  final _signals = <String>{};
  DateTime _from = DateTime.now().subtract(const Duration(days: 1));
  DateTime _to = DateTime.now();

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  bool get _valid => _signals.isEmpty || _from.isBefore(_to);

  Future<void> _request() async {
    final messenger = ScaffoldMessenger.of(context);
    final requested = L.of(context).exportsRequested;
    final done = await run(
      () => widget.client.requestOrgExport(
        // In the order of the contract, whatever was ticked first.
        signals: [
          for (final s in const ['logs', 'traces', 'metrics'])
            if (_signals.contains(s)) s,
        ],
        from: _from,
        to: _to,
      ),
    );
    if (done == null) return;
    messenger.showSnackBar(SnackBar(content: Text(requested)));
    await _c.refresh();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<DataExportList>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: L.of(context).exportsExportTitle,
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, DataExportList list) {
    final l = L.of(context);
    return [
      StepUpNote(session: widget.session),
      Text(l.exportsExportDescription, style: mutedText(context)),
      const SizedBox(height: 12),
      Text(l.exportsSignals, style: Theme.of(context).textTheme.titleSmall),
      for (final s in DataExportSignalsItem.values)
        if (s != DataExportSignalsItem.unknown)
          CheckboxListTile(
            key: Key('export-${s.wire}'),
            contentPadding: EdgeInsets.zero,
            dense: true,
            title: Text(_signalName(l, s)),
            value: _signals.contains(s.wire),
            onChanged: (on) => setState(
              () =>
                  on ?? false ? _signals.add(s.wire) : _signals.remove(s.wire),
            ),
          ),
      if (_signals.isEmpty)
        Text(l.exportsNoTelemetry, style: mutedText(context))
      else ...[
        const SizedBox(height: 8),
        PickedField(
          key: const Key('export-from'),
          label: l.exportsFrom,
          value: dateTimeText(context, _from),
          icon: Icons.event,
          onTap: () async {
            final at = await pickMoment(context, _from);
            if (at != null && mounted) setState(() => _from = at);
          },
        ),
        const SizedBox(height: 12),
        PickedField(
          key: const Key('export-to'),
          label: l.exportsTo,
          value: dateTimeText(context, _to),
          icon: Icons.event,
          helper: _valid ? null : l.exportsRangeInvalid,
          onTap: () async {
            final at = await pickMoment(context, _to);
            if (at != null && mounted) setState(() => _to = at);
          },
        ),
      ],
      const SizedBox(height: 12),
      FormButtons(
        actionKey: const Key('export-request'),
        action: l.exportsRequest,
        busy: busy,
        onAction: _valid && canStepUp(widget.session) ? _request : null,
      ),
      ChangeFailure(failure: failure, session: widget.session),
      const Divider(height: 32),
      if (list.exports.isEmpty)
        Text(l.exportsEmpty)
      else
        for (final e in list.exports)
          ExportRow(
            key: Key('export-row-${e.id}'),
            export: e,
            session: widget.session,
            client: widget.client,
            save: widget.save,
          ),
    ];
  }
}

String _signalName(L l, DataExportSignalsItem s) => switch (s) {
  DataExportSignalsItem.logs => l.exportsSignalLogs,
  DataExportSignalsItem.traces => l.exportsSignalTraces,
  DataExportSignalsItem.metrics => l.exportsSignalMetrics,
  _ => s.wire,
};

/// One export, of the organization or of a person, with its download.
class ExportRow extends StatefulWidget {
  const ExportRow({
    super.key,
    required this.export,
    required this.session,
    required this.client,
    this.save = saveFile,
  });

  final DataExport export;
  final SessionController session;
  final OpenlogClient client;
  final SaveFile save;

  @override
  State<ExportRow> createState() => _ExportRowState();
}

class _ExportRowState extends State<ExportRow> with Changes<ExportRow> {
  Future<void> _download() async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    final id = widget.export.id;
    final r = await run(
      () => widget.save(
        'openlog-export-$id.zip',
        'application/zip',
        (out) => widget.client.downloadExport(id, out),
      ),
    );
    if (r == null || r.$1 == SaveResult.cancelled) return;
    messenger.showSnackBar(
      SnackBar(
        content: Text(r.$1 == SaveResult.saved ? l.fileSaved : l.fileNotSaved),
      ),
    );
  }

  String _ago(L l, String at) {
    final t = DateTime.tryParse(at);
    return t == null ? at : relativeTimeOf(l, t);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final e = widget.export;
    final (status, level) = switch (e.status) {
      DataExportStatus.pending => (
        l.exportsStatusPending,
        SeverityLevel.warning,
      ),
      DataExportStatus.running => (
        l.exportsStatusRunning,
        SeverityLevel.warning,
      ),
      DataExportStatus.completed => (
        l.exportsStatusCompleted,
        SeverityLevel.good,
      ),
      DataExportStatus.failed => (
        l.exportsStatusFailed,
        SeverityLevel.critical,
      ),
      DataExportStatus.expired => (
        l.exportsStatusExpired,
        SeverityLevel.unknown,
      ),
      _ => (e.status.wire, SeverityLevel.unknown),
    };
    final until = DateTime.tryParse(e.expiresAt ?? '');
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 8,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Tag(label: status, level: level),
              Text('${l.exportsCreated}: ${_ago(l, e.createdAt)}'),
              if (e.status == DataExportStatus.completed)
                Text(formatBytes(e.sizeBytes)),
            ],
          ),
          if (e.signals.isNotEmpty)
            Text(
              [for (final s in e.signals) _signalName(l, s)].join(', '),
              style: mutedText(context),
            ),
          if (e.truncated) Text(l.exportsTruncated, style: mutedText(context)),
          if (e.status == DataExportStatus.failed && e.error.isNotEmpty)
            Text(
              e.error,
              style: TextStyle(
                color: severityTextColor(context, SeverityLevel.critical),
              ),
            ),
          if (e.downloadAvailable) ...[
            if (until != null)
              Text(
                '${l.exportsExpires}: ${dateTimeText(context, until)}',
                style: mutedText(context),
              ),
            OutlinedButton.icon(
              key: Key('export-download-${e.id}'),
              onPressed: busy ? null : _download,
              icon: busy
                  ? const SizedBox(
                      width: 16,
                      height: 16,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Icon(Icons.download, size: 18),
              label: Text(l.exportsDownload),
            ),
          ],
          ChangeFailure(failure: failure, session: widget.session),
        ],
      ),
    );
  }
}
