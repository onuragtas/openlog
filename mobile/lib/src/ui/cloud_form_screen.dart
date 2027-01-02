// Writing a cloud connection (web/src/components/cloud/
// CloudConnectionForm.tsx). The catalog of the server says which credentials a
// provider asks for and what it can be read from. A test makes one real call
// before anything is saved, so that a wrong key is found here.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../cloud.dart' show cloudScopeKind;
import '../monitor_forms.dart' show CloudDraft;
import '../session.dart';
import '../step_up.dart';
import 'cloud_screen.dart' show cloudProviderName;
import 'edit_page.dart';
import 'failure_text.dart';
import 'form_labels.dart';
import 'form_parts.dart';
import 'severity.dart';

/// Opens the form for a new connection, or for [connection]. True when saved.
Future<bool> openCloudForm(
  BuildContext context, {
  required SessionController session,
  required OpenlogClient client,
  CloudConnection? connection,
}) async =>
    await Navigator.of(context).push<bool>(
      MaterialPageRoute(
        builder: (_) => CloudFormScreen(
          session: session,
          client: client,
          connection: connection,
        ),
      ),
    ) ??
    false;

class CloudFormScreen extends StatefulWidget {
  const CloudFormScreen({
    super.key,
    required this.session,
    required this.client,
    this.connection,
  });

  final SessionController session;
  final OpenlogClient client;
  final CloudConnection? connection;

  @override
  State<CloudFormScreen> createState() => _CloudFormScreenState();
}

class _CloudFormScreenState extends State<CloudFormScreen>
    with Changes<CloudFormScreen> {
  late final _d = CloudDraft(widget.connection);
  CloudProviderCatalog? _catalog;
  final _credentials = <String, TextEditingController>{};
  bool _dirty = false;
  bool _submitted = false;
  bool _testing = false;
  CloudTestResult? _test;
  SessionFailure? _testFailure;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    for (final c in _credentials.values) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _load() async {
    final done = await run(widget.client.cloudProviders);
    if (done != null) setState(() => _catalog = done.$1);
  }

  CloudProvider? get _provider =>
      _catalog?.providers.where((p) => p.id.wire == _d.provider).firstOrNull;

  /// Only what the chosen provider uses: the server refuses the rest.
  Map<String, String> get _typed => {
    for (final f in _provider?.credentials ?? const <CloudCredentialField>[])
      if ((_credentials[f.key]?.text.trim() ?? '').isNotEmpty)
        f.key: _credentials[f.key]!.text.trim(),
  };

  bool get _stored => widget.connection?.credentialsSet ?? false;

  /// The required credentials that are missing. None when the stored ones are
  /// kept, which is what leaving all of them empty means.
  Set<String> get _missing => {
    if (!_stored || _typed.isNotEmpty)
      for (final f in _provider?.credentials ?? const <CloudCredentialField>[])
        if (f.required && !_typed.containsKey(f.key)) f.key,
  };

  void _set(VoidCallback change) => setState(() {
    change();
    _dirty = true;
    _test = null;
    _testFailure = null;
  });

  Future<void> _save() async {
    setState(() => _submitted = true);
    if (_d.errors().isNotEmpty || _missing.isNotEmpty) {
      showFirstError(context);
      return;
    }
    final typed = _typed;
    final input = _d.toInput(typed.isEmpty ? null : typed);
    final done = await run(
      () => switch (widget.connection) {
        final c? => widget.client.updateCloudConnection(c.id, input),
        null => widget.client.createCloudConnection(input),
      },
    );
    if (done != null && mounted) Navigator.of(context).pop(true);
  }

  Future<void> _try() async {
    final typed = _typed;
    setState(() {
      _testing = true;
      _test = null;
      _testFailure = null;
    });
    final (result, failed) = await attempt(
      () => widget.client.testCloudConnection({
        if (typed.isEmpty) 'connection_id': widget.connection!.id,
        'provider': _d.provider,
        'scope': _d.scopeList!.first,
        'credentials': typed.isEmpty ? null : typed,
      }),
    );
    if (!mounted) return;
    setState(() {
      _testing = false;
      _test = result;
      _testFailure = failed;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final catalog = _catalog;
    final title = widget.connection == null
        ? l.cloudFormCreateTitle
        : l.cloudFormEditTitle;
    if (catalog == null) {
      return Scaffold(
        appBar: AppBar(title: Text(title)),
        body: busy
            ? const Center(child: CircularProgressIndicator())
            : Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    ChangeFailure(failure: failure, session: widget.session),
                    TextButton(onPressed: _load, child: Text(l.recordRetry)),
                  ],
                ),
              ),
      );
    }

    final errors = _submitted ? _d.errors() : const <String, String>{};
    String? error(String field) => switch (errors[field]) {
      final word? => cloudIssue(l, word),
      null => null,
    };
    final kind = cloudScopeKind(CloudProviderName.fromJson(_d.provider, 'id'));
    final canTest =
        catalog.testSupported &&
        (_d.scopeList?.isNotEmpty ?? false) &&
        (_typed.isNotEmpty || _stored);

    return EditPage(
      title: title,
      dirty: _dirty,
      busy: busy || _testing,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      action: widget.connection == null ? l.cloudFormCreate : l.cloudFormSave,
      onSave: _save,
      problem: _submitted && (errors.isNotEmpty || _missing.isNotEmpty)
          ? l.ruleFormFixErrors
          : null,
      more: [
        OutlinedButton(
          key: const Key('cloud-test'),
          onPressed: canTest && !_testing && !busy ? _try : null,
          child: Text(_testing ? l.cloudFormTesting : l.cloudFormTest),
        ),
      ],
      children: [
        if (!catalog.secretsConfigured)
          NoteBox(warning: true, text: l.cloudNoSecretsKey),
        if (_test case final t?)
          Text(
            t.ok
                ? l.cloudFormTestOk(cloudScopeName(l, kind).toLowerCase())
                : t.error,
            key: const Key('cloud-test-result'),
            style: TextStyle(
              color: severityTextColor(
                context,
                t.ok ? SeverityLevel.good : SeverityLevel.critical,
              ),
            ),
          ),
        if (_testFailure != null)
          FailureBanner(
            failure: _testFailure,
            baseUrl: widget.session.baseUrl ?? '',
          ),
        ValueField(
          key: const Key('cloud-name'),
          value: _d.name,
          label: l.cloudFormName,
          plain: false,
          maxLength: 200,
          error: error('name'),
          onChanged: (v) => _set(() => _d.name = v),
        ),
        ChoiceField<String>(
          key: const Key('cloud-provider'),
          label: l.cloudFormProvider,
          value: _d.provider,
          options: [
            for (final p in catalog.providers)
              (p.id.wire, cloudProviderName(p.id)),
          ],
          // Services and credentials belong to a provider.
          onChanged: (v) {
            if (v == _d.provider) return;
            _set(() {
              _d
                ..provider = v
                ..services = [];
              for (final c in _credentials.values) {
                c.clear();
              }
            });
          },
        ),
        ValueField(
          key: const Key('cloud-scopes'),
          value: _d.scopes,
          label: cloudScopesName(l, kind),
          helper: l.cloudFormScopesHint,
          hint: switch (_d.provider) {
            'aws' => 'eu-central-1',
            'gcp' => 'my-project',
            _ => '00000000-1111-2222-3333-444444444444',
          },
          code: true,
          lines: 3,
          error: error('scopes'),
          onChanged: (v) => _set(() => _d.scopes = v),
        ),
        ChipsField<String>(
          id: 'cloud-service',
          label: l.cloudFormServices,
          helper: l.cloudFormServicesHint,
          options: [
            for (final s in _provider?.services ?? const [])
              (s.id, cloudServiceName(l, s.id)),
          ],
          selected: _d.services,
          error: error('services'),
          onChanged: (v) => _set(() => _d.services = v),
        ),
        FormSection(
          title: l.cloudFormCredentialsTitle,
          helper: _stored
              ? l.cloudFormCredentialsKept
              : l.cloudFormCredentialsNever,
          children: [
            for (final f
                in _provider?.credentials ?? const <CloudCredentialField>[])
              _credential(l, f),
          ],
        ),
        FormSection(
          title: l.cloudFormLimitsTitle,
          children: [
            DurationField(
              key: const Key('cloud-interval'),
              label: l.cloudFormInterval,
              helper: l.cloudFormIntervalHint,
              seconds: _d.interval,
              error: error('interval'),
              onChanged: (v) => _set(() => _d.interval = v),
            ),
            ValueField(
              key: const Key('cloud-max-metrics'),
              value: _d.maxMetrics,
              label: l.cloudFormMaxMetrics,
              helper: l.cloudFormMaxMetricsHint,
              error: error('maxMetrics'),
              keyboard: TextInputType.number,
              onChanged: (v) => _set(() => _d.maxMetrics = v),
            ),
            ValueField(
              key: const Key('cloud-max-calls'),
              value: _d.maxCalls,
              label: l.cloudFormMaxCalls,
              helper: l.cloudFormMaxCallsHint,
              error: error('maxCalls'),
              keyboard: TextInputType.number,
              onChanged: (v) => _set(() => _d.maxCalls = v),
            ),
            SwitchField(
              key: const Key('cloud-enabled'),
              label: l.cloudFormEnabled,
              helper: l.cloudFormEnabledHint,
              value: _d.enabled,
              onChanged: (v) => _set(() => _d.enabled = v),
            ),
          ],
        ),
      ],
    );
  }

  Widget _credential(L l, CloudCredentialField f) {
    final controller = _credentials.putIfAbsent(
      f.key,
      TextEditingController.new,
    );
    final error = _submitted && _missing.contains(f.key)
        ? l.cloudCheckCredentials
        : null;
    return f.secret
        ? SecretField(
            key: Key('cloud-credential-${f.key}'),
            controller: controller,
            label: cloudCredentialName(l, f.key),
            error: error,
            // A key file has lines, which have to arrive.
            lines: f.key == 'private_key' ? 4 : 1,
            onChanged: (_) => _set(() {}),
          )
        : LabelledField(
            key: Key('cloud-credential-${f.key}'),
            controller: controller,
            label: cloudCredentialName(l, f.key),
            error: error,
            plain: true,
            onChanged: (_) => _set(() {}),
          );
  }
}
