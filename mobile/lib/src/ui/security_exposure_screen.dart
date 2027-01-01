// The open ports that the internet sees, and which of them are meant to be open.
// Names and errors are text from elsewhere, and drawn as text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../security_exposure.dart';
import 'detail_scaffold.dart';
import 'security_labels.dart';
import 'severity.dart';

class SecurityExposureScreen extends StatefulWidget {
  const SecurityExposureScreen({
    super.key,
    required this.client,
    required this.baseUrl,
  });

  final OpenlogClient client;
  final String baseUrl;

  @override
  State<SecurityExposureScreen> createState() => _SecurityExposureScreenState();
}

class _SecurityExposureScreenState extends State<SecurityExposureScreen> {
  late final _controller = SecurityExposureController(widget.client);

  @override
  void initState() {
    super.initState();
    _controller.refresh();
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return ListenableBuilder(
      listenable: _controller,
      builder: (context, _) => DetailScreen<SecurityExposure>(
        controller: _controller,
        baseUrl: widget.baseUrl,
        title: l.exposureTitle,
        builder: (context, x) => [
          Text(
            l.exposureHint(
              x.indexUrl.isEmpty ? 'https://internetdb.shodan.io' : x.indexUrl,
            ),
            style: Theme.of(context).textTheme.bodySmall,
          ),
          const SizedBox(height: 12),
          if (x.results.isEmpty) Text(l.exposureNone),
          for (final a in x.results) _address(context, l, a, x.allowedPorts),
          DetailSection(
            title: l.exposureSettings,
            children: [_ExposureForm(controller: _controller, exposure: x)],
          ),
        ],
      ),
    );
  }

  Widget _address(
    BuildContext context,
    L l,
    SecurityExposedAddress a,
    List<int> allowed,
  ) {
    final theme = Theme.of(context);
    final answered = a.answeredAt;
    return Card(
      key: Key('exposed-${a.address}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            SelectableText(a.address, style: theme.textTheme.titleSmall),
            Text(
              a.name.isEmpty ? l.exposureEntered : a.name,
              style: theme.textTheme.bodySmall,
            ),
            const SizedBox(height: 6),
            if (answered == null)
              Text(l.exposureNotYet, style: theme.textTheme.bodySmall)
            else ...[
              if (a.tags.contains('cdn'))
                Text(l.exposureCdn)
              else if (a.ports.isEmpty)
                Text(l.exposureClosed)
              else
                Wrap(
                  spacing: 6,
                  runSpacing: 4,
                  children: [
                    for (final (port, ok) in exposedPorts(a.ports, allowed))
                      Tag(
                        label: '$port',
                        level: ok
                            ? SeverityLevel.unknown
                            : SeverityLevel.warning,
                      ),
                  ],
                ),
              const SizedBox(height: 4),
              Text(
                l.exposureAnswered(securityMoment(answered)),
                style: theme.textTheme.bodySmall,
              ),
            ],
            if (a.error.isNotEmpty)
              Text(a.error, style: theme.textTheme.bodySmall),
          ],
        ),
      ),
    );
  }
}

class _ExposureForm extends StatefulWidget {
  const _ExposureForm({required this.controller, required this.exposure});

  final SecurityExposureController controller;
  final SecurityExposure exposure;

  @override
  State<_ExposureForm> createState() => _ExposureFormState();
}

class _ExposureFormState extends State<_ExposureForm> {
  late bool _enabled = widget.exposure.enabled;
  late final _ports = TextEditingController(
    text: widget.exposure.allowedPorts.join(', '),
  );
  late final _addresses = TextEditingController(
    text: widget.exposure.addresses.join(', '),
  );
  bool _saving = false;
  String? _error;

  @override
  void dispose() {
    _ports.dispose();
    _addresses.dispose();
    super.dispose();
  }

  Future<void> _save(List<int> ports) async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      await widget.controller.save(
        enabled: _enabled,
        addresses: [
          for (final a in _addresses.text.split(','))
            if (a.trim().isNotEmpty) a.trim(),
        ],
        allowedPorts: ports,
      );
      messenger.showSnackBar(SnackBar(content: Text(l.exposureSaved)));
    } on ApiUnreachable {
      _error = l.exposureNotSaved;
    } on ApiException catch (e) {
      _error = e.message.isEmpty ? l.exposureNotSaved : e.message;
    } on ApiShapeError {
      _error = l.exposureNotSaved;
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final allowed = widget.exposure.allowed;
    final ports = parsePorts(_ports.text);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SwitchListTile(
          key: const Key('exposure-enabled'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.exposureEnabled),
          subtitle: allowed ? null : Text(l.exposureNotAllowed),
          value: _enabled && allowed,
          onChanged: allowed ? (v) => setState(() => _enabled = v) : null,
        ),
        TextField(
          key: const Key('exposure-ports'),
          controller: _ports,
          enabled: allowed,
          keyboardType: TextInputType.text,
          decoration: InputDecoration(
            labelText: l.exposureAllowedPorts,
            helperText: l.exposureAllowedPortsHint,
            helperMaxLines: 3,
            errorText: ports == null ? l.exposureBadPorts : null,
          ),
          onChanged: (_) => setState(() {}),
        ),
        const SizedBox(height: 12),
        TextField(
          key: const Key('exposure-addresses'),
          controller: _addresses,
          enabled: allowed,
          autocorrect: false,
          decoration: InputDecoration(
            labelText: l.exposureAddresses,
            helperText: l.exposureAddressesHint,
            helperMaxLines: 3,
          ),
        ),
        if (_error != null)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Text(
              _error!,
              style: TextStyle(color: Theme.of(context).colorScheme.error),
            ),
          ),
        const SizedBox(height: 12),
        FilledButton(
          key: const Key('exposure-save'),
          onPressed: _saving || !allowed || ports == null
              ? null
              : () => _save(ports),
          child: Text(l.exposureSave),
        ),
      ],
    );
  }
}
