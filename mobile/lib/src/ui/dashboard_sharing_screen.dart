// Giving a dashboard to somebody else: links that open without signing in, and
// reports by e-mail. Both depend on what the organization allows.
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../detail.dart';
import '../device.dart';
import '../session.dart';
import '../time_range.dart';
import 'dashboard_parts.dart';
import 'detail_scaffold.dart';
import 'form_parts.dart';
import 'security_labels.dart' show confirmSecurity, securityMoment;

/// Commas, semicolons, spaces and new lines all end an address.
List<String> parseAddresses(String text) => {
  for (final s in text.split(RegExp(r'[\s,;]+')))
    if (s.isNotEmpty) s,
}.toList();

class _Loaded<T> extends DetailController<T> {
  _Loaded(this.load);

  final Future<T> Function() load;

  @override
  String get forbiddenKind => 'dashboardsForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<T> fetch() => load();
}

// ---- what the organization allows ----

/// The two settings of the whole organization, on a page of their own.
class DashboardOrgSettingsScreen extends StatefulWidget {
  const DashboardOrgSettingsScreen({
    super.key,
    required this.session,
    required this.client,
  });

  final SessionController session;
  final OpenlogClient client;

  @override
  State<DashboardOrgSettingsScreen> createState() =>
      _DashboardOrgSettingsScreenState();
}

class _DashboardOrgSettingsScreenState
    extends State<DashboardOrgSettingsScreen> {
  late final _c = _Loaded(widget.client.dashboardSettings);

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

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return ListenableBuilder(
      listenable: _c,
      builder: (context, _) => DetailScreen<DashboardSettings>(
        controller: _c,
        baseUrl: widget.session.baseUrl ?? '',
        title: l.dashboardSharing,
        builder: (context, s) => [
          Text(l.dashboardsShareHint, style: mutedText(context)),
          const SizedBox(height: 14),
          _ShareSwitch(
            session: widget.session,
            client: widget.client,
            settings: s,
            onSaved: _c.refresh,
          ),
          const SizedBox(height: 28),
          _ReportDomains(
            session: widget.session,
            client: widget.client,
            settings: s,
            onSaved: _c.refresh,
          ),
        ],
      ),
    );
  }
}

/// Turns share links on or off for everybody.
class _ShareSwitch extends StatefulWidget {
  const _ShareSwitch({
    required this.session,
    required this.client,
    required this.settings,
    required this.onSaved,
  });

  final SessionController session;
  final OpenlogClient client;
  final DashboardSettings settings;
  final VoidCallback onSaved;

  @override
  State<_ShareSwitch> createState() => _ShareSwitchState();
}

class _ShareSwitchState extends State<_ShareSwitch> with Changes<_ShareSwitch> {
  Future<void> _set(bool on) async {
    final l = L.of(context);
    // Off ends links that people are using at this moment.
    if (!on &&
        !await confirmSecurity(
          context,
          title: l.dashboardsShareDisable,
          body: l.dashboardsShareDisableHint,
          action: l.dashboardsShareDisableAction,
        )) {
      return;
    }
    final done = await run(
      () => widget.client.updateDashboardSettings(
        shareLinks: on,
        reportDomains: widget.settings.reportDomains,
      ),
    );
    if (done != null) widget.onSaved();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final on = widget.settings.shareLinksEnabled;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (on)
          Text(l.dashboardsShareDisableHint, style: mutedText(context))
        else
          NoteBox(
            warning: true,
            text: [
              l.dashboardsShareDisabled,
              if (!widget.settings.canEdit) l.dashboardsShareAskAdmin,
            ].join('\n'),
          ),
        ChangeFailure(failure: failure, session: widget.session),
        if (widget.settings.canEdit) ...[
          const SizedBox(height: 8),
          Align(
            alignment: Alignment.centerLeft,
            child: on
                ? OutlinedButton(
                    key: const Key('share-disable'),
                    onPressed: busy ? null : () => _set(false),
                    child: Text(l.dashboardsShareDisable),
                  )
                : FilledButton(
                    key: const Key('share-enable'),
                    onPressed: busy ? null : () => _set(true),
                    child: Text(l.dashboardsShareEnable),
                  ),
          ),
        ],
      ],
    );
  }
}

/// Where reports may go besides the members.
class _ReportDomains extends StatefulWidget {
  const _ReportDomains({
    required this.session,
    required this.client,
    required this.settings,
    required this.onSaved,
  });

  final SessionController session;
  final OpenlogClient client;
  final DashboardSettings settings;
  final VoidCallback onSaved;

  @override
  State<_ReportDomains> createState() => _ReportDomainsState();
}

class _ReportDomainsState extends State<_ReportDomains>
    with Changes<_ReportDomains> {
  late final _text = TextEditingController(text: _stored);

  String get _stored => widget.settings.reportDomains.join(', ');

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final done = await run(
      () => widget.client.updateDashboardSettings(
        shareLinks: widget.settings.shareLinksEnabled,
        reportDomains: parseAddresses(_text.text),
      ),
    );
    if (done == null) return;
    _text.text = done.$1.reportDomains.join(', ');
    widget.onSaved();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        LabelledField(
          key: const Key('report-domains'),
          controller: _text,
          label: l.dashboardsReportsDomains,
          hint: 'example.com, partner.io',
          helper: l.dashboardsReportsDomainsHint,
          plain: true,
          keyboard: TextInputType.url,
          onChanged: (_) => setState(() {}),
        ),
        ChangeFailure(failure: failure, session: widget.session),
        const SizedBox(height: 10),
        Align(
          alignment: Alignment.centerLeft,
          child: OutlinedButton(
            key: const Key('report-domains-save'),
            onPressed: busy || _text.text == _stored ? null : _save,
            child: Text(l.dashboardsReportsSaveDomains),
          ),
        ),
      ],
    );
  }
}

// ---- links ----

const _expiryDays = [1, 7, 30, 90];

class DashboardSharesScreen extends StatefulWidget {
  const DashboardSharesScreen({
    super.key,
    required this.session,
    required this.client,
    required this.dashboard,
    required this.range,
    required this.locked,
  });

  final SessionController session;
  final OpenlogClient client;
  final Dashboard dashboard;

  /// The window the dashboard is shown with now.
  final TimeRange range;

  /// The selected variables, which a link keeps.
  final Map<String, List<String>> locked;

  @override
  State<DashboardSharesScreen> createState() => _DashboardSharesScreenState();
}

typedef _SharePage = ({
  DashboardSettings settings,
  List<DashboardShare> shares,
});

class _DashboardSharesScreenState extends State<DashboardSharesScreen>
    with Changes<DashboardSharesScreen> {
  late final _c = _Loaded<_SharePage>(
    () async => (
      settings: await widget.client.dashboardSettings(),
      shares: (await widget.client.dashboardShares(widget.dashboard.id)).shares,
    ),
  );
  late final _opened = DateTime.now();
  final _label = TextEditingController();
  int _days = 7;
  late bool _fixed = widget.range.absolute;
  late String _relative = widget.range.absolute ? '24h' : widget.range.range;
  DashboardShareCreated? _created;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  @override
  void dispose() {
    _c.dispose();
    _label.dispose();
    super.dispose();
  }

  Future<void> _create() async {
    final made = await run(
      () => widget.client.createDashboardShare(widget.dashboard.id, {
        if (_label.text.trim().isNotEmpty) 'label': _label.text.trim(),
        'expires_at': DateTime.now()
            .toUtc()
            .add(Duration(days: _days))
            .toIso8601String(),
        if (_fixed) ...widget.range.query(_opened) else 'range': _relative,
        'variables': widget.locked,
      }),
    );
    if (made == null) return;
    setState(() {
      _created = made.$1;
      _label.clear();
    });
    await _c.refresh();
  }

  Future<void> _revoke(DashboardShare s) async {
    final l = L.of(context);
    final sure = await confirmSecurity(
      context,
      title: l.dashboardsShareRevokeNamed(_name(l, s)),
      body: l.dashboardsShareRevokeBody,
      action: l.dashboardsShareRevoke,
    );
    if (!sure) return;
    final done = await run(
      () => widget.client.revokeDashboardShare(widget.dashboard.id, s.id),
    );
    if (done != null) await _c.refresh();
  }

  static String _name(L l, DashboardShare s) =>
      s.label.isEmpty ? l.dashboardsShareUnnamed : s.label;

  static String _at(String? time) {
    final t = DateTime.tryParse(time ?? '');
    return t == null ? '–' : securityMoment(t);
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<_SharePage>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: L.of(context).dashboardsShareTitle,
      subtitle: widget.dashboard.name,
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, _SharePage page) {
    final l = L.of(context);
    final settings = page.settings;
    final on = settings.shareLinksEnabled;
    final orgSwitch = _ShareSwitch(
      session: widget.session,
      client: widget.client,
      settings: settings,
      onSaved: _c.refresh,
    );
    return [
      Text(l.dashboardsShareHint, style: mutedText(context)),
      const SizedBox(height: 14),
      if (!on) orgSwitch,
      if (_created case final c?)
        OnceBox(
          key: const Key('share-created'),
          intro: l.dashboardsShareCreated,
          text: '${widget.client.baseUrl}${c.path}',
          after: l.dashboardsShareCopyOnce,
          share: true,
          onClose: () => setState(() => _created = null),
        ),
      if (on && widget.dashboard.canEdit) ..._form(l),
      ChangeFailure(failure: failure, session: widget.session),
      const SizedBox(height: 20),
      Text(
        l.dashboardsShareLinks,
        style: Theme.of(context).textTheme.titleMedium,
      ),
      const SizedBox(height: 6),
      if (page.shares.isEmpty)
        Text(l.dashboardsShareNone, style: mutedText(context)),
      for (final s in page.shares) _share(l, s),
      if (on && settings.canEdit) ...[const SizedBox(height: 28), orgSwitch],
    ];
  }

  List<Widget> _form(L l) {
    final window = widget.range.resolve(_opened);
    final locked = [
      for (final v in widget.dashboard.variables)
        if (widget.locked[v.name] case final values?)
          '${v.label.isEmpty ? v.name : v.label} = ${values.join(', ')}',
    ].join('; ');
    return [
      for (final field in [
        Text(
          l.dashboardsShareCreate,
          style: Theme.of(context).textTheme.titleMedium,
        ),
        LabelledField(
          key: const Key('share-label'),
          controller: _label,
          label: l.dashboardsShareLabel,
          hint: l.dashboardsShareLabelPlaceholder,
          maxLength: 100,
        ),
        ChoiceField<int>(
          key: const Key('share-expiry'),
          label: l.dashboardsShareExpiry,
          value: _days,
          options: [for (final d in _expiryDays) (d, l.dashboardsShareDays(d))],
          onChanged: (d) => setState(() => _days = d),
        ),
        ChoiceField<bool>(
          key: const Key('share-mode'),
          label: l.dashboardsShareRange,
          value: _fixed,
          options: [
            (false, l.dashboardsShareModeRelative),
            (true, l.dashboardsShareModeFixed),
          ],
          onChanged: (v) => setState(() => _fixed = v),
        ),
        if (_fixed)
          Text(
            l.dashboardsShareRangeFixed(
              securityMoment(window.from),
              securityMoment(window.to),
            ),
            style: mutedText(context),
          )
        else
          ChoiceField<String>(
            key: const Key('share-relative'),
            label: l.dashboardsShareRelativeRange,
            value: _relative,
            options: [
              for (final r in {...presetRanges, '30d', _relative})
                (r, l.dashboardsShareRangeRelative(r)),
            ],
            onChanged: (r) => setState(() => _relative = r),
          ),
        Text(
          locked.isEmpty
              ? l.dashboardsShareNoVariables
              : l.dashboardsShareLockedVariables(locked),
          style: mutedText(context),
        ),
        FormButtons(
          actionKey: const Key('share-create'),
          action: l.dashboardsShareCreateButton,
          busy: busy,
          onAction: _create,
        ),
      ]) ...[field, const SizedBox(height: 14)],
    ];
  }

  Widget _share(L l, DashboardShare s) {
    final status = s.revokedAt != null
        ? l.dashboardsShareStatusRevoked
        : s.expiresAt.isAfter(DateTime.now())
        ? l.dashboardsShareStatusActive
        : l.dashboardsShareStatusExpired;
    final active = s.revokedAt == null && s.expiresAt.isAfter(DateTime.now());
    return Card(
      key: Key('share-${s.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: ListTile(
        title: Text('${_name(l, s)} · $status'),
        subtitle: Text(
          [
            if (s.range case final r?)
              l.dashboardsShareRangeRelative(r)
            else
              l.dashboardsShareRangeFixed(_at(s.from), _at(s.to)),
            l.dashboardsShareExpires(securityMoment(s.expiresAt)),
            if (s.lastUsedAt case final t?)
              l.dashboardsShareLastUsed(_at(t))
            else
              l.dashboardsShareNeverUsed,
            if (s.createdByEmail.isNotEmpty) s.createdByEmail,
          ].join(' · '),
        ),
        trailing: active
            ? IconButton(
                key: Key('share-revoke-${s.id}'),
                tooltip: l.dashboardsShareRevokeNamed(_name(l, s)),
                onPressed: busy ? null : () => _revoke(s),
                icon: const Icon(Icons.link_off),
              )
            : null,
      ),
    );
  }
}

// ---- reports ----

/// `0` is Sunday, as in the contract.
String _weekday(String locale, int day) =>
    DateFormat.EEEE(locale).format(DateTime.utc(2023, 1, 1 + day));

String _two(int v) => '$v'.padLeft(2, '0');

class DashboardReportsScreen extends StatefulWidget {
  const DashboardReportsScreen({
    super.key,
    required this.session,
    required this.client,
    required this.dashboard,
    required this.locked,
  });

  final SessionController session;
  final OpenlogClient client;
  final Dashboard dashboard;
  final Map<String, List<String>> locked;

  @override
  State<DashboardReportsScreen> createState() => _DashboardReportsScreenState();
}

typedef _ReportPage = ({
  DashboardSettings settings,
  List<DashboardReport> reports,
});

class _DashboardReportsScreenState extends State<DashboardReportsScreen>
    with Changes<DashboardReportsScreen> {
  late final _c = _Loaded<_ReportPage>(
    () async => (
      settings: await widget.client.dashboardSettings(),
      reports: (await widget.client.dashboardReports(
        widget.dashboard.id,
      )).reports,
    ),
  );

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

  Future<void> _edit(DashboardReport? report) async {
    final zone = report?.timezone ?? await deviceTimeZone();
    if (!mounted) return;
    final saved = await Navigator.of(context).push<bool>(
      MaterialPageRoute(
        builder: (_) => ReportFormScreen(
          session: widget.session,
          client: widget.client,
          dashboard: widget.dashboard,
          locked: widget.locked,
          timezone: zone,
          report: report,
        ),
      ),
    );
    if (saved ?? false) await _c.refresh();
  }

  Future<void> _delete(DashboardReport r) async {
    final l = L.of(context);
    final sure = await confirmSecurity(
      context,
      title: l.dashboardsReportsDeleteTitle(_name(r)),
      body: l.dashboardsReportsDeleteBody,
      action: l.dashboardsReportsDelete,
    );
    if (!sure) return;
    final done = await run(
      () => widget.client.deleteDashboardReport(widget.dashboard.id, r.id),
    );
    if (done != null) await _c.refresh();
  }

  String _name(DashboardReport r) =>
      r.name.isEmpty ? widget.dashboard.name : r.name;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<_ReportPage>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: L.of(context).dashboardsReportsTitle,
      subtitle: widget.dashboard.name,
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, _ReportPage page) {
    final l = L.of(context);
    return [
      Text(l.dashboardsReportsHint, style: mutedText(context)),
      const SizedBox(height: 14),
      if (widget.dashboard.canEdit)
        Align(
          alignment: Alignment.centerLeft,
          child: FilledButton.icon(
            key: const Key('report-new'),
            onPressed: () => _edit(null),
            icon: const Icon(Icons.add, size: 18),
            label: Text(l.dashboardsReportsCreate),
          ),
        ),
      ChangeFailure(failure: failure, session: widget.session),
      const SizedBox(height: 10),
      if (page.reports.isEmpty)
        Text(l.dashboardsReportsNone, style: mutedText(context)),
      for (final r in page.reports) _report(l, r),
      if (page.settings.canEdit) ...[
        const SizedBox(height: 28),
        _ReportDomains(
          session: widget.session,
          client: widget.client,
          settings: page.settings,
          onSaved: _c.refresh,
        ),
      ],
    ];
  }

  Widget _report(L l, DashboardReport r) {
    final time = '${_two(r.hour)}:${_two(r.minute)}';
    final next = DateTime.tryParse(r.nextRunAt ?? '');
    final status = switch (r.lastRun?.status) {
      DashboardReportRunStatus.running => l.dashboardsReportsStatusRunning,
      DashboardReportRunStatus.sent => l.dashboardsReportsStatusSent,
      DashboardReportRunStatus.partial => l.dashboardsReportsStatusPartial,
      DashboardReportRunStatus.failed => l.dashboardsReportsStatusFailed,
      DashboardReportRunStatus.skipped => l.dashboardsReportsStatusSkipped,
      _ => null,
    };
    final error = r.lastRun?.error ?? '';
    return Card(
      key: Key('report-${r.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              [
                _name(r),
                if (!r.enabled) l.dashboardsReportsPaused,
                ?status,
              ].join(' · '),
              style: Theme.of(context).textTheme.titleSmall,
            ),
            const SizedBox(height: 4),
            Text(
              [
                if (r.frequency == DashboardReportFrequency.weekly)
                  l.dashboardsReportsScheduleWeekly(
                    _weekday(l.localeName, r.weekday),
                    time,
                    r.timezone,
                  )
                else
                  l.dashboardsReportsScheduleDaily(time, r.timezone),
                l.dashboardsReportsRangeOf(r.range),
                if (next != null) l.dashboardsReportsNext(securityMoment(next)),
              ].join(' · '),
              style: mutedText(context),
            ),
            Text(r.recipients.join(', '), style: mutedText(context)),
            if (error.isNotEmpty)
              Text(
                error,
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            Wrap(
              spacing: 4,
              children: [
                TextButton(
                  key: Key('report-edit-${r.id}'),
                  onPressed: () => _edit(r),
                  child: Text(l.dashboardsReportsEdit),
                ),
                TextButton(
                  key: Key('report-delete-${r.id}'),
                  onPressed: busy ? null : () => _delete(r),
                  child: Text(l.dashboardsReportsDelete),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

const _reportRanges = ['1h', '6h', '24h', '7d', '30d'];

/// One report, new or not. Answers true when it was saved.
class ReportFormScreen extends StatefulWidget {
  const ReportFormScreen({
    super.key,
    required this.session,
    required this.client,
    required this.dashboard,
    required this.locked,
    required this.timezone,
    this.report,
  });

  final SessionController session;
  final OpenlogClient client;
  final Dashboard dashboard;
  final Map<String, List<String>> locked;
  final String timezone;
  final DashboardReport? report;

  @override
  State<ReportFormScreen> createState() => _ReportFormScreenState();
}

class _ReportFormScreenState extends State<ReportFormScreen>
    with Changes<ReportFormScreen> {
  late final _r = widget.report;
  late final _name = TextEditingController(text: _r?.name);
  late final _timezone = TextEditingController(text: widget.timezone);
  late final _recipients = TextEditingController(
    text: (_r?.recipients ?? [?widget.session.me?.user?.email]).join(', '),
  );
  late bool _weekly = _r?.frequency == DashboardReportFrequency.weekly;
  late int _day = _r?.weekday ?? 1;
  late TimeOfDay _time = TimeOfDay(
    hour: _r?.hour ?? 9,
    minute: _r?.minute ?? 0,
  );
  late String _range = _r?.range ?? '24h';
  late String _language =
      _r?.language.wire ?? (L.of(context).localeName == 'tr' ? 'tr' : 'en');
  late bool _enabled = _r?.enabled ?? true;
  bool _lock = true;
  bool _changed = false;

  @override
  void dispose() {
    _name.dispose();
    _timezone.dispose();
    _recipients.dispose();
    super.dispose();
  }

  void _edit([VoidCallback? what]) => setState(() {
    what?.call();
    _changed = true;
  });

  Future<void> _save() async {
    final input = <String, Object?>{
      'name': _name.text.trim(),
      'frequency': _weekly ? 'weekly' : 'daily',
      'weekday': _day,
      'hour': _time.hour,
      'minute': _time.minute,
      'timezone': _timezone.text.trim(),
      'recipients': parseAddresses(_recipients.text),
      'language': _language,
      'range': _range,
      'enabled': _enabled,
      // Without the lock a report keeps what it had.
      'variables': _lock
          ? widget.locked
          : _r?.variables ?? const <String, List<String>>{},
    };
    final (id, report) = (widget.dashboard.id, _r);
    final done = await run(
      () => report == null
          ? widget.client.createDashboardReport(id, input)
          : widget.client.updateDashboardReport(id, report.id, input),
    );
    if (done != null && mounted) Navigator.of(context).pop(true);
  }

  Future<void> _pickTime() async {
    final t = await showTimePicker(context: context, initialTime: _time);
    if (t != null) _edit(() => _time = t);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final report = _r;
    return UnsavedGuard(
      changed: _changed,
      child: FormPage(
        title: report == null
            ? l.dashboardsReportsCreate
            : l.dashboardsReportsEditTitle,
        failure: failure,
        baseUrl: widget.session.baseUrl ?? '',
        children: [
          LabelledField(
            key: const Key('report-name'),
            controller: _name,
            label: l.dashboardsReportsName,
            hint: widget.dashboard.name,
            maxLength: 100,
            onChanged: (_) => _edit(),
          ),
          ChoiceField<bool>(
            key: const Key('report-frequency'),
            label: l.dashboardsReportsFrequency,
            value: _weekly,
            options: [
              (false, l.dashboardsReportsDaily),
              (true, l.dashboardsReportsWeekly),
            ],
            onChanged: (v) => _edit(() {
              _weekly = v;
              if (report == null) _range = v ? '7d' : '24h';
            }),
          ),
          if (_weekly)
            ChoiceField<int>(
              key: const Key('report-weekday'),
              label: l.dashboardsReportsWeekday,
              value: _day,
              options: [
                for (var d = 0; d < 7; d++) (d, _weekday(l.localeName, d)),
              ],
              onChanged: (d) => _edit(() => _day = d),
            ),
          OutlinedButton.icon(
            key: const Key('report-time'),
            onPressed: _pickTime,
            icon: const Icon(Icons.schedule, size: 18),
            label: Text(
              '${l.dashboardsReportsTime}: '
              '${_two(_time.hour)}:${_two(_time.minute)}',
            ),
          ),
          LabelledField(
            key: const Key('report-timezone'),
            controller: _timezone,
            label: l.dashboardsReportsTimezone,
            hint: 'Europe/Istanbul',
            plain: true,
            onChanged: (_) => _edit(),
          ),
          ChoiceField<String>(
            key: const Key('report-range'),
            label: l.dashboardsReportsRange,
            value: _range,
            options: [
              for (final r in {..._reportRanges, _range})
                (r, l.dashboardsReportsRangeOf(r)),
            ],
            onChanged: (r) => _edit(() => _range = r),
          ),
          ChoiceField<String>(
            key: const Key('report-language'),
            label: l.dashboardsReportsLanguage,
            value: _language,
            options: const [('en', 'English'), ('tr', 'Türkçe')],
            onChanged: (v) => _edit(() => _language = v),
          ),
          LabelledField(
            key: const Key('report-recipients'),
            controller: _recipients,
            label: l.dashboardsReportsRecipients,
            helper: widget.dashboard.visibility == DashboardVisibility.private
                ? l.dashboardsReportsRecipientsPrivate
                : l.dashboardsReportsRecipientsHint,
            plain: true,
            lines: 2,
            keyboard: TextInputType.emailAddress,
            onChanged: (_) => _edit(),
          ),
          FormSwitch(
            key: const Key('report-enabled'),
            label: l.dashboardsReportsEnabled,
            value: _enabled,
            onChanged: (v) => _edit(() => _enabled = v),
          ),
          if (widget.dashboard.variables.isNotEmpty)
            FormSwitch(
              key: const Key('report-lock'),
              label: l.dashboardsReportsLockVariables,
              value: _lock,
              onChanged: (v) => _edit(() => _lock = v),
            ),
          FormButtons(
            actionKey: const Key('report-save'),
            action: l.dashboardsReportsSave,
            busy: busy,
            onAction: parseAddresses(_recipients.text).isEmpty ? null : _save,
            onCancel: () => Navigator.of(context).maybePop(),
          ),
        ],
      ),
    );
  }
}
