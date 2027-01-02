// The forms of SLOs, job monitors and synthetic checks: every option of the
// web's SloForm, JobForm and SyntheticForm. What they check and send is in
// monitor_forms.dart.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../monitor_forms.dart';
import '../secrets.dart' show deviceTimeZone;
import '../session.dart';
import 'edit_page.dart';
import 'form_labels.dart';
import 'form_parts.dart';
import 'rule_form_screen.dart' show serviceNames;

/// Opens one of the forms here. True when it was saved.
Future<bool> openMonitorForm(BuildContext context, Widget form) async =>
    await Navigator.of(
      context,
    ).push<bool>(MaterialPageRoute(builder: (_) => form)) ??
    false;

/// What the three forms do the same way.
mixin _MonitorForm<W extends StatefulWidget> on State<W>, Changes<W> {
  bool dirty = false;
  bool submitted = false;

  Map<String, String> errors();
  Future<void> send();

  /// The message of [field], once somebody tried to save.
  String? error(String field, String Function(L, String) text) =>
      switch (submitted ? errors()[field] : null) {
        final word? => text(L.of(context), word),
        null => null,
      };

  void change(VoidCallback what) => setState(() {
    what();
    dirty = true;
  });

  String? get problem =>
      submitted && errors().isNotEmpty ? L.of(context).ruleFormFixErrors : null;

  Future<void> save() async {
    setState(() => submitted = true);
    if (errors().isNotEmpty) {
      showFirstError(context);
      return;
    }
    if (await run(send) != null && mounted) Navigator.of(context).pop(true);
  }
}

class SloFormScreen extends StatefulWidget {
  const SloFormScreen({
    super.key,
    required this.session,
    required this.client,
    this.slo,
  });

  final SessionController session;
  final OpenlogClient client;
  final Slo? slo;

  @override
  State<SloFormScreen> createState() => _SloFormScreenState();
}

class _SloFormScreenState extends State<SloFormScreen>
    with Changes<SloFormScreen>, _MonitorForm<SloFormScreen> {
  late final _d = SloDraft(widget.slo);

  @override
  Map<String, String> errors() => _d.errors();

  @override
  Future<void> send() => switch (widget.slo) {
    final slo? => widget.client.updateSlo(slo.id, _d.toInput()),
    null => widget.client.createSlo(_d.toInput()),
  };

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return EditPage(
      title: widget.slo == null ? l.sloFormCreateTitle : l.sloFormEditTitle,
      dirty: dirty,
      busy: busy,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      action: widget.slo == null ? l.sloFormCreate : l.sloFormSave,
      onSave: save,
      problem: problem,
      children: [
        ValueField(
          key: const Key('slo-name'),
          value: _d.name,
          label: l.sloFormName,
          plain: false,
          maxLength: 200,
          error: error('name', sloIssue),
          onChanged: (v) => change(() => _d.name = v),
        ),
        ValueField(
          key: const Key('slo-service'),
          value: _d.service,
          label: l.sloFormService,
          hint: 'checkout',
          error: error('service', sloIssue),
          suggestions: () => serviceNames(widget.client),
          onChanged: (v) => change(() => _d.service = v),
        ),
        ValueField(
          key: const Key('slo-namespace'),
          value: _d.namespace,
          label: l.sloFormNamespace,
          helper: l.sloFormNamespaceHint,
          onChanged: (v) => change(() => _d.namespace = v),
        ),
        ValueField(
          key: const Key('slo-environment'),
          value: _d.environment,
          label: l.sloFormEnvironment,
          helper: l.sloFormEnvironmentHint,
          onChanged: (v) => change(() => _d.environment = v),
        ),
        ChoiceField<String>(
          key: const Key('slo-sli'),
          label: l.sloFormSliType,
          helper: _d.sli == 'latency'
              ? l.sloHintLatency
              : l.sloHintAvailability,
          value: _d.sli,
          options: [
            ('availability', l.sloSliAvailability),
            ('latency', l.sloSliLatency),
          ],
          onChanged: (v) => change(() => _d.sli = v),
        ),
        if (_d.sli == 'latency')
          ValueField(
            key: const Key('slo-latency'),
            value: _d.latencyMs,
            label: l.sloFormLatencyThreshold,
            error: error('latency', sloIssue),
            keyboard: TextInputType.number,
            onChanged: (v) => change(() => _d.latencyMs = v),
          ),
        ValueField(
          key: const Key('slo-objective'),
          value: _d.objective,
          label: l.sloFormObjective,
          helper: l.sloFormObjectiveHint,
          error: error('objective', sloIssue),
          keyboard: numberKeyboard,
          onChanged: (v) => change(() => _d.objective = v),
        ),
        ChoiceField<int>(
          key: const Key('slo-window'),
          label: l.sloFormWindow,
          value: _d.windowDays,
          options: [for (final d in sloWindows) (d, l.sloWindowDays(d))],
          onChanged: (v) => change(() => _d.windowDays = v),
        ),
        ValueField(
          key: const Key('slo-description'),
          value: _d.description,
          label: l.sloFormDescription,
          plain: false,
          lines: 2,
          maxLength: 2000,
          onChanged: (v) => change(() => _d.description = v),
        ),
      ],
    );
  }
}

class JobFormScreen extends StatefulWidget {
  const JobFormScreen({
    super.key,
    required this.session,
    required this.client,
    this.monitor,
  });

  final SessionController session;
  final OpenlogClient client;
  final JobMonitor? monitor;

  @override
  State<JobFormScreen> createState() => _JobFormScreenState();
}

class _JobFormScreenState extends State<JobFormScreen>
    with Changes<JobFormScreen>, _MonitorForm<JobFormScreen> {
  late final _d = JobDraft(widget.monitor);

  @override
  void initState() {
    super.initState();
    if (widget.monitor != null) return;
    deviceTimeZone().then((zone) {
      if (mounted && !dirty) setState(() => _d.timeZone = zone);
    });
  }

  @override
  Map<String, String> errors() => _d.errors();

  @override
  Future<void> send() async => switch (widget.monitor) {
    final m? => await widget.client.updateJobMonitor(m.id, _d.toInput()),
    null => await widget.client.createJobMonitor(_d.toInput()),
  };

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return EditPage(
      title: widget.monitor == null ? l.jobFormCreateTitle : l.jobFormEditTitle,
      dirty: dirty,
      busy: busy,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      action: widget.monitor == null ? l.jobFormCreate : l.jobFormSave,
      onSave: save,
      problem: problem,
      children: [
        ValueField(
          key: const Key('job-name'),
          value: _d.name,
          label: l.jobFormName,
          plain: false,
          maxLength: 200,
          error: error('name', jobIssue),
          onChanged: (v) => change(() => _d.name = v),
        ),
        ChoiceField<String>(
          key: const Key('job-kind'),
          label: l.jobFormKind,
          helper: _d.kind == 'interval'
              ? l.jobKindHintInterval
              : l.jobKindHintCron,
          value: _d.kind,
          options: [('cron', l.jobKindCron), ('interval', l.jobKindInterval)],
          onChanged: (v) => change(() => _d.kind = v),
        ),
        if (_d.kind == 'cron') ...[
          ValueField(
            key: const Key('job-cron'),
            value: _d.cron,
            label: l.jobFormCron,
            helper: l.jobFormCronHint,
            code: true,
            maxLength: 200,
            error: error('cron', jobIssue),
            suggestions: () async => cronExamples,
            onChanged: (v) => change(() => _d.cron = v),
          ),
          ValueField(
            key: const Key('job-zone'),
            value: _d.timeZone,
            label: l.jobFormTimeZone,
            helper: l.jobFormTimeZoneHint,
            hint: 'Europe/Istanbul',
            maxLength: 64,
            error: error('timeZone', jobIssue),
            onChanged: (v) => change(() => _d.timeZone = v),
          ),
        ] else
          DurationField(
            key: const Key('job-interval'),
            label: l.jobFormInterval,
            helper: l.jobFormIntervalHint,
            seconds: _d.interval,
            error: error('interval', jobIssue),
            onChanged: (v) => change(() => _d.interval = v),
          ),
        DurationField(
          key: const Key('job-grace'),
          label: l.jobFormGrace,
          helper: l.jobFormGraceHint,
          seconds: _d.grace,
          error: error('grace', jobIssue),
          onChanged: (v) => change(() => _d.grace = v),
        ),
        ValueField(
          key: const Key('job-tags'),
          value: _d.tags,
          label: l.jobFormTags,
          helper: l.jobFormTagsHint,
          hint: 'backup, nightly',
          onChanged: (v) => change(() => _d.tags = v),
        ),
        ValueField(
          key: const Key('job-description'),
          value: _d.description,
          label: l.jobFormDescription,
          helper: l.jobFormDescriptionHint,
          plain: false,
          maxLength: 1000,
          onChanged: (v) => change(() => _d.description = v),
        ),
        SwitchField(
          key: const Key('job-enabled'),
          label: l.jobFormEnabled,
          helper: l.jobFormEnabledHint,
          value: _d.enabled,
          onChanged: (v) => change(() => _d.enabled = v),
        ),
      ],
    );
  }
}

class SyntheticFormScreen extends StatefulWidget {
  const SyntheticFormScreen({
    super.key,
    required this.session,
    required this.client,
    this.check,
  });

  final SessionController session;
  final OpenlogClient client;
  final SyntheticCheck? check;

  @override
  State<SyntheticFormScreen> createState() => _SyntheticFormScreenState();
}

class _SyntheticFormScreenState extends State<SyntheticFormScreen>
    with Changes<SyntheticFormScreen>, _MonitorForm<SyntheticFormScreen> {
  late final _d = SyntheticDraft(widget.check);

  @override
  Map<String, String> errors() => _d.errors();

  @override
  Future<void> send() => switch (widget.check) {
    final c? => widget.client.updateSyntheticCheck(c.id, _d.toInput()),
    null => widget.client.createSyntheticCheck(_d.toInput()),
  };

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return EditPage(
      title: widget.check == null
          ? l.syntheticFormCreateTitle
          : l.syntheticFormEditTitle,
      dirty: dirty,
      busy: busy,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      action: widget.check == null
          ? l.syntheticFormCreate
          : l.syntheticFormSave,
      onSave: save,
      problem: problem,
      children: [
        ValueField(
          key: const Key('synthetic-name'),
          value: _d.name,
          label: l.syntheticFormName,
          plain: false,
          maxLength: 200,
          error: error('name', syntheticIssue),
          onChanged: (v) => change(() => _d.name = v),
        ),
        ChoiceField<String>(
          key: const Key('synthetic-kind'),
          label: l.syntheticFormType,
          helper: syntheticKindHint(l, _d.kind),
          value: _d.kind,
          options: [
            for (final k in syntheticKinds) (k, syntheticKindName(l, k)),
          ],
          onChanged: (v) => change(() => _d.kind = v),
        ),
        if (_d.kind == 'http') ..._http(l) else ..._target(l),
        DurationField(
          key: const Key('synthetic-interval'),
          label: l.syntheticFormInterval,
          helper: l.syntheticFormIntervalHint,
          seconds: _d.interval,
          error: error('interval', syntheticIssue),
          onChanged: (v) => change(() => _d.interval = v),
        ),
        ValueField(
          key: const Key('synthetic-timeout'),
          value: _d.timeoutMs,
          label: l.syntheticFormTimeout,
          helper: l.syntheticFormTimeoutHint,
          error: error('timeout', syntheticIssue),
          keyboard: TextInputType.number,
          onChanged: (v) => change(() => _d.timeoutMs = v),
        ),
        SwitchField(
          key: const Key('synthetic-enabled'),
          label: l.syntheticFormEnabled,
          helper: l.syntheticFormEnabledHint,
          value: _d.enabled,
          onChanged: (v) => change(() => _d.enabled = v),
        ),
      ],
    );
  }

  /// What a `tcp`, `tls` or `dns` check is about.
  List<Widget> _target(L l) {
    final dns = _d.kind == 'dns';
    return [
      ValueField(
        key: ValueKey('synthetic-target-$dns'),
        value: _d.target,
        label: dns ? l.syntheticFormHostname : l.syntheticFormHostPort,
        helper: dns ? l.syntheticFormHostnameHint : l.syntheticFormHostPortHint,
        hint: dns ? 'shop.example.com' : 'shop.example.com:443',
        maxLength: 512,
        error: error('target', syntheticIssue),
        keyboard: TextInputType.url,
        onChanged: (v) => change(() => _d.target = v),
      ),
      if (dns) ...[
        ChoiceField<String>(
          key: const Key('synthetic-record'),
          label: l.syntheticFormRecordType,
          value: _d.dnsRecord,
          options: [for (final r in dnsRecordTypes) (r, r)],
          onChanged: (v) => change(() => _d.dnsRecord = v),
        ),
        ValueField(
          key: const Key('synthetic-expected'),
          value: _d.dnsExpected,
          label: l.syntheticFormDnsExpected,
          helper: l.syntheticFormDnsExpectedHint,
          hint: '203.0.113.10, 203.0.113.11',
          onChanged: (v) => change(() => _d.dnsExpected = v),
        ),
      ],
      if (_d.kind == 'tls')
        ValueField(
          key: const Key('synthetic-days'),
          value: _d.tlsDays,
          label: l.syntheticFormWarningDays,
          helper: l.syntheticFormWarningDaysHint,
          error: error('tlsDays', syntheticIssue),
          keyboard: TextInputType.number,
          onChanged: (v) => change(() => _d.tlsDays = v),
        ),
    ];
  }

  List<Widget> _http(L l) => [
    ValueField(
      key: const Key('synthetic-url'),
      value: _d.url,
      label: l.syntheticFormUrl,
      hint: 'https://shop.example.com/health',
      maxLength: 2048,
      error: error('url', syntheticIssue),
      keyboard: TextInputType.url,
      onChanged: (v) => change(() => _d.url = v),
    ),
    ChoiceField<String>(
      key: const Key('synthetic-method'),
      label: l.syntheticFormMethod,
      value: _d.method,
      options: [for (final m in httpMethods) (m, m)],
      onChanged: (v) => change(() => _d.method = v),
    ),
    ValueField(
      key: const Key('synthetic-status'),
      value: _d.expectedStatus,
      label: l.syntheticFormExpectedStatus,
      helper: l.syntheticFormExpectedStatusHint,
      hint: '200, 204',
      error: error('expectedStatus', syntheticIssue),
      onChanged: (v) => change(() => _d.expectedStatus = v),
    ),
    // A header can hold a token, so the page is covered in the app switcher.
    SecretShown(
      child: ValueField(
        key: const Key('synthetic-headers'),
        value: _d.headers,
        label: l.syntheticFormHeaders,
        helper: l.syntheticFormHeadersHint,
        hint: 'X-Api-Version: 2',
        code: true,
        lines: 3,
        error: error('headers', syntheticIssue),
        onChanged: (v) => change(() => _d.headers = v),
      ),
    ),
    for (final name in _d.secretHeaders)
      Row(
        key: Key('synthetic-secret-$name'),
        children: [
          Expanded(
            child: Text(
              '$name · ${l.syntheticFormSecretHeaderSet}',
              style: mutedText(context),
            ),
          ),
          TextButton(
            onPressed: () => change(
              () => _d.secretHeaders = [
                for (final n in _d.secretHeaders)
                  if (n != name) n,
              ],
            ),
            child: Text(
              l.syntheticFormSecretHeaderRemove,
              semanticsLabel: l.syntheticFormSecretHeaderRemoveLabel(name),
            ),
          ),
        ],
      ),
    if (_d.sendsBody)
      ValueField(
        key: const Key('synthetic-body'),
        value: _d.body,
        label: l.syntheticFormBody,
        code: true,
        lines: 3,
        maxLength: 65536,
        onChanged: (v) => change(() => _d.body = v),
      ),
    ChoiceField<String>(
      key: const Key('synthetic-assertion'),
      label: l.syntheticFormAssertionType,
      value: _d.assertion,
      options: [
        for (final a in syntheticAssertions) (a, syntheticAssertionName(l, a)),
      ],
      onChanged: (v) => change(() => _d.assertion = v),
    ),
    if (_d.assertion == 'json_path')
      ValueField(
        key: const Key('synthetic-path'),
        value: _d.assertionPath,
        label: l.syntheticFormAssertionPath,
        helper: l.syntheticFormAssertionPathHint,
        hint: 'data.items.0.status',
        code: true,
        maxLength: 1024,
        error: error('assertionPath', syntheticIssue),
        onChanged: (v) => change(() => _d.assertionPath = v),
      ),
    if (_d.assertion != 'none')
      ValueField(
        key: const Key('synthetic-value'),
        value: _d.assertionValue,
        label: l.syntheticFormAssertionValue,
        helper: _d.assertion == 'json_path'
            ? l.syntheticFormAssertionValueHint
            : null,
        maxLength: 1024,
        error: error('assertionValue', syntheticIssue),
        onChanged: (v) => change(() => _d.assertionValue = v),
      ),
  ];
}
