// What openlog looks up about addresses in findings, and the public lists it
// compares them with (docs/contracts/security.md §13, D-174). The AbuseIPDB
// key goes in and never comes out.
import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../security.dart' show referenceUri;
import '../security_setup.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'form_parts.dart';
import 'list_scaffold.dart' show relativeTimeOf;
import 'security_labels.dart';
import 'severity.dart';

class AddressSettingsScreen extends StatefulWidget {
  const AddressSettingsScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final AddressSettingsController controller;

  @override
  State<AddressSettingsScreen> createState() => _AddressSettingsScreenState();
}

class _AddressSettingsScreenState extends State<AddressSettingsScreen> {
  @override
  void initState() {
    super.initState();
    widget.controller.refresh();
  }

  @override
  void dispose() {
    widget.controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.controller,
    builder: (context, _) => DetailScreen<SecurityAddressSettings>(
      controller: widget.controller,
      baseUrl: widget.session.baseUrl ?? '',
      title: L.of(context).addressSettingsTitle,
      builder: (context, s) => [
        Text(L.of(context).addressSettingsHint, style: mutedText(context)),
        _AddressForm(
          key: ValueKey('${s.lookups}-${s.abuseipdb.keySet}'),
          session: widget.session,
          controller: widget.controller,
          settings: s,
        ),
        DetailSection(
          title: L.of(context).addressSettingsLists,
          children: [
            Text(
              L.of(context).addressSettingsListsHint,
              style: mutedText(context),
            ),
            for (final x in s.lists) _list(context, x),
          ],
        ),
      ],
    ),
  );

  Widget _list(BuildContext context, SecurityAddressSettingsListsItem x) {
    final l = L.of(context);
    final synced = x.syncedAt;
    final home = referenceUri(x.home);
    return Padding(
      key: Key('address-list-${x.list}'),
      padding: const EdgeInsets.only(top: 10),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 6,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              InkWell(
                onTap: home == null
                    ? null
                    : () =>
                          launchUrl(home, mode: LaunchMode.externalApplication),
                child: Text(
                  x.name,
                  style: home == null
                      ? null
                      : TextStyle(
                          color: Theme.of(context).colorScheme.primary,
                          decoration: TextDecoration.underline,
                        ),
                ),
              ),
              Tag(label: addressKindLabel(l, x.kind)),
              if (!x.enabled) Tag(label: l.addressSettingsListOff),
            ],
          ),
          Text(
            [
              x.licence,
              if (x.enabled)
                synced == null
                    ? l.addressSettingsNotSynced
                    : '${l.addressSettingsEntries(x.entries, '${x.entries}')}, '
                          '${relativeTimeOf(l, synced)}',
            ].join(' · '),
            style: mutedText(context),
          ),
          if (x.error.isNotEmpty)
            Text(
              l.addressSettingsListError(x.error),
              style: TextStyle(color: Theme.of(context).colorScheme.error),
            ),
        ],
      ),
    );
  }
}

class _AddressForm extends StatefulWidget {
  const _AddressForm({
    super.key,
    required this.session,
    required this.controller,
    required this.settings,
  });

  final SessionController session;
  final AddressSettingsController controller;
  final SecurityAddressSettings settings;

  @override
  State<_AddressForm> createState() => _AddressFormState();
}

class _AddressFormState extends State<_AddressForm>
    with Changes<_AddressForm>, AutomaticKeepAliveClientMixin {
  /// What was typed stays while the page is scrolled.
  @override
  bool get wantKeepAlive => true;

  SecurityAddressSettings get _s => widget.settings;
  late bool _lookups = _s.lookups;
  final _key = TextEditingController();
  bool _remove = false;

  @override
  void dispose() {
    _key.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    if (_remove &&
        !await confirmSecurity(
          context,
          title: l.addressSettingsKeyRemove,
          body: l.addressSettingsKeyRemoveBody,
          action: l.addressSettingsSave,
        )) {
      return;
    }
    final key = _key.text.trim();
    final r = await run(
      () => widget.controller.client.updateSecurityAddressSettings(
        lookups: _lookups,
        key: _remove
            ? ''
            : key.isEmpty
            ? null
            : key,
      ),
    );
    if (r == null) return;
    setState(() {
      _key.clear();
      _remove = false;
    });
    messenger.showSnackBar(SnackBar(content: Text(l.setupSaved)));
    await widget.controller.refresh();
  }

  @override
  Widget build(BuildContext context) {
    super.build(context);
    final l = L.of(context);
    final muted = mutedText(context);
    final red = TextStyle(color: Theme.of(context).colorScheme.error);
    final a = _s.abuseipdb;
    final setAt = a.keySetAt;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SwitchListTile(
          key: const Key('address-lookups'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.addressSettingsLookups),
          value: _lookups && _s.lookupsAllowed,
          onChanged: _s.lookupsAllowed
              ? (v) => setState(() => _lookups = v)
              : null,
        ),
        if (!_s.lookupsAllowed) Text(l.addressSettingsNotAllowed, style: red),
        const SizedBox(height: 12),
        SecretField(
          key: const Key('address-key'),
          controller: _key,
          label: l.addressSettingsKey,
          helper: l.addressSettingsKeyHint,
          hint: a.keySet ? l.addressSettingsKeyStored : null,
          enabled:
              !_remove && _s.secretsConfigured && _lookups && _s.lookupsAllowed,
        ),
        if (!_s.secretsConfigured)
          Text(l.addressSettingsNoSecretsKey, style: red),
        if (a.keyUnreadable) Text(l.addressSettingsKeyUnreadable, style: red),
        if (a.error.isNotEmpty) Text(a.error, style: red),
        if (a.keySet) ...[
          Text(
            [
              [
                l.addressSettingsKeySetBy(a.keySetByEmail),
                if (setAt != null) securityMoment(setAt),
              ].join(' '),
              l.addressSettingsUsedToday(a.usedToday),
            ].join(' · '),
            style: muted,
          ),
          CheckboxListTile(
            key: const Key('address-key-remove'),
            contentPadding: EdgeInsets.zero,
            controlAffinity: ListTileControlAffinity.leading,
            title: Text(l.addressSettingsKeyRemove),
            value: _remove,
            onChanged: (v) => setState(() {
              _remove = v ?? false;
              if (_remove) _key.clear();
            }),
          ),
        ],
        ChangeFailure(failure: failure, session: widget.session),
        const SizedBox(height: 12),
        FormButtons(
          actionKey: const Key('address-save'),
          action: l.addressSettingsSave,
          busy: busy,
          onAction: _save,
        ),
      ],
    );
  }
}
