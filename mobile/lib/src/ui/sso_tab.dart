// Single sign-on, as the web's tab has it: the domains, the connections, and
// behind them the role mappings, the enforcement and the SCIM tokens. Each
// change asks for the password (step_up_sheet.dart); looking does not.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../session.dart';
import '../sso.dart';
import 'failure_text.dart';
import 'form_parts.dart';
import 'list_scaffold.dart' show relativeTimeOf;
import 'security_labels.dart' show confirmSecurity, securityMoment;
import 'severity.dart';
import 'sso_connection_screen.dart';
import 'sso_pages.dart';
import 'step_up_sheet.dart';

class SsoTab extends StatelessWidget {
  const SsoTab({super.key, required this.session, required this.controller});

  final SessionController session;
  final SsoController controller;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = controller;
    return ListenableBuilder(
      listenable: c,
      builder: (context, _) {
        final state = c.state;
        if (c.loading && state == null) {
          return const Center(child: CircularProgressIndicator());
        }
        return RefreshIndicator(
          onRefresh: c.load,
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              FailureBanner(failure: c.failure, baseUrl: session.baseUrl ?? ''),
              if (state != null) ..._content(context, l, state),
            ],
          ),
        );
      },
    );
  }

  List<Widget> _content(BuildContext context, L l, SSOState state) {
    void open(Widget page) => Navigator.of(
      context,
    ).push(MaterialPageRoute<void>(builder: (_) => page));
    final theme = Theme.of(context);
    Widget entry(String key, IconData icon, String title, Widget page) => Card(
      margin: const EdgeInsets.symmetric(vertical: 4),
      clipBehavior: Clip.antiAlias,
      child: ListTile(
        key: Key('sso-open-$key'),
        leading: Icon(icon),
        title: Text(title),
        trailing: const Icon(Icons.chevron_right),
        onTap: () => open(page),
      ),
    );
    return [
      StepUpNote(session: session),
      if (!state.available) ...[
        // Without a public URL the identity provider has nowhere to send
        // anybody back to.
        NoteBox(
          key: const Key('sso-unavailable'),
          warning: true,
          text: l.ssoUnavailable,
        ),
        const SizedBox(height: 12),
      ],
      if (!state.secretsEncrypted) ...[
        NoteBox(warning: true, text: l.ssoSecretsUnencrypted),
        const SizedBox(height: 12),
      ],
      Text(l.ssoDomainsTitle, style: theme.textTheme.titleSmall),
      Text(l.ssoDomainsDescription, style: mutedText(context)),
      const SizedBox(height: 8),
      if (controller.domains.isEmpty)
        Text(l.ssoDomainsEmpty, style: mutedText(context)),
      for (final d in controller.domains)
        SsoDomainCard(
          key: Key('sso-domain-${d.id}'),
          session: session,
          controller: controller,
          domain: d,
          state: state,
        ),
      SsoAddDomain(session: session, controller: controller),
      const SizedBox(height: 20),
      Text(l.ssoConnectionsTitle, style: theme.textTheme.titleSmall),
      Text(l.ssoConnectionsDescription, style: mutedText(context)),
      const SizedBox(height: 8),
      if (state.connections.isEmpty)
        Text(
          l.ssoNoConnections,
          key: const Key('sso-no-connections'),
          style: mutedText(context),
        ),
      for (final conn in state.connections)
        SsoConnectionCard(
          key: Key('sso-connection-${conn.id}'),
          session: session,
          controller: controller,
          connection: conn,
          onEdit: () => open(
            SsoConnectionScreen(
              session: session,
              controller: controller,
              connectionId: conn.id,
            ),
          ),
        ),
      Align(
        alignment: Alignment.centerLeft,
        child: TextButton.icon(
          key: const Key('sso-add'),
          onPressed: !state.available
              ? null
              : () => open(
                  SsoConnectionScreen(session: session, controller: controller),
                ),
          icon: const Icon(Icons.add, size: 18),
          label: Text(l.ssoConnectionsAdd),
        ),
      ),
      const SizedBox(height: 12),
      if (state.connections.isNotEmpty) ...[
        entry(
          'mappings',
          Icons.groups_outlined,
          l.ssoMappingsTitle,
          SsoMappingsScreen(session: session, controller: controller),
        ),
        entry(
          'enforcement',
          Icons.verified_user_outlined,
          l.ssoEnforcementTitle,
          SsoEnforcementScreen(session: session, controller: controller),
        ),
      ],
      entry(
        'scim',
        Icons.sync_alt_outlined,
        l.ssoScimTitle,
        SsoScimScreen(session: session, controller: controller),
      ),
    ];
  }
}

class SsoAddDomain extends StatefulWidget {
  const SsoAddDomain({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final SsoController controller;

  @override
  State<SsoAddDomain> createState() => _SsoAddDomainState();
}

class _SsoAddDomainState extends State<SsoAddDomain> with Changes {
  final _domain = TextEditingController();

  @override
  void dispose() {
    _domain.dispose();
    super.dispose();
  }

  Future<void> _add() async {
    final c = widget.controller;
    final r = await run<void>(
      () => c.change(() => c.client.addSsoDomain(_domain.text.trim())),
    );
    if (r != null) setState(_domain.clear);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const SizedBox(height: 8),
        LabelledField(
          key: const Key('sso-domain'),
          controller: _domain,
          label: l.ssoDomainsLabel,
          hint: l.ssoDomainsPlaceholder,
          plain: true,
          keyboard: TextInputType.url,
          onChanged: (_) => setState(() {}),
        ),
        ChangeFailure(failure: failure, session: widget.session),
        const SizedBox(height: 8),
        Align(
          alignment: Alignment.centerLeft,
          child: FormButtons(
            actionKey: const Key('sso-domain-add'),
            action: l.ssoDomainsAdd,
            busy: busy,
            onAction: _domain.text.trim().isEmpty ? null : _add,
          ),
        ),
      ],
    );
  }
}

class SsoDomainCard extends StatefulWidget {
  const SsoDomainCard({
    super.key,
    required this.session,
    required this.controller,
    required this.domain,
    required this.state,
  });

  final SessionController session;
  final SsoController controller;
  final SSODomain domain;
  final SSOState state;

  @override
  State<SsoDomainCard> createState() => _SsoDomainCardState();
}

class _SsoDomainCardState extends State<SsoDomainCard> with Changes {
  late String _mailbox = widget.state.domainEmailLocalParts.firstOrNull ?? '';
  String? _sentTo;

  Future<void> _verify(String method) async {
    setState(() => _sentTo = null);
    final c = widget.controller;
    final r = await run(
      () => c.change(
        () => c.client.verifySsoDomain(
          widget.domain.id,
          method: method,
          emailLocalPart: method == 'email' ? _mailbox : '',
        ),
      ),
    );
    if (r != null && method == 'email') {
      setState(() => _sentTo = r.$1.emailAddress);
    }
  }

  Future<void> _remove() async {
    final l = L.of(context);
    final c = widget.controller;
    final sure = await confirmSecurity(
      context,
      title: widget.domain.domain,
      body: l.ssoDomainsRemoveBody,
      action: l.ssoDomainsRemove,
    );
    if (!sure || !mounted) return;
    await run<void>(
      () => c.change(() => c.client.deleteSsoDomain(widget.domain.id)),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final d = widget.domain;
    final c = widget.controller;
    final connections = widget.state.connections;
    return Card(
      margin: const EdgeInsets.symmetric(vertical: 4),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Wrap(
              spacing: 8,
              runSpacing: 4,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Text(d.domain, style: Theme.of(context).textTheme.titleSmall),
                Tag(
                  label: d.verified
                      ? l.ssoDomainsVerified
                      : l.ssoDomainsPending,
                  level: d.verified
                      ? SeverityLevel.good
                      : SeverityLevel.warning,
                ),
              ],
            ),
            if (d.verified && d.verificationMethod != null)
              Text(
                [
                  d.verificationMethod == 'email'
                      ? l.ssoDomainsViaEmail
                      : l.ssoDomainsViaDns,
                  if (d.verifiedAt case final at?) securityMoment(at),
                ].join(' · '),
                style: mutedText(context),
              ),
            if (d.verified && connections.length > 1) ...[
              const SizedBox(height: 12),
              ChoiceField<String>(
                key: Key('sso-domain-connection-${d.id}'),
                label: l.ssoDomainsConnection,
                value: d.connectionId ?? '',
                options: [
                  ('', l.ssoDomainsDefaultConnection),
                  for (final x in connections) (x.id, ssoConnectionLabel(x)),
                ],
                onChanged: busy
                    ? null
                    : (v) => run(
                        () => c.change(
                          () => c.client.assignSsoDomain(
                            d.id,
                            v.isEmpty ? null : v,
                          ),
                        ),
                      ),
              ),
            ],
            if (!d.verified) ...[
              const SizedBox(height: 8),
              Text(l.ssoDomainsDnsHint, style: mutedText(context)),
              CopyRow(label: l.ssoDomainsRecordName, value: d.dnsRecord.name),
              CopyRow(label: l.ssoDomainsRecordValue, value: d.dnsRecord.value),
              const SizedBox(height: 8),
              Align(
                alignment: Alignment.centerLeft,
                child: OutlinedButton(
                  key: Key('sso-verify-dns-${d.id}'),
                  onPressed: busy ? null : () => _verify('dns_txt'),
                  child: Text(l.ssoDomainsCheckDns),
                ),
              ),
              if (widget.state.emailVerificationAvailable) ...[
                const SizedBox(height: 12),
                ChoiceField<String>(
                  key: Key('sso-mailbox-${d.id}'),
                  label: l.ssoDomainsEmailTo,
                  value: _mailbox,
                  options: [
                    for (final p in widget.state.domainEmailLocalParts)
                      (p, '$p@${d.domain}'),
                  ],
                  onChanged: (v) => setState(() => _mailbox = v),
                ),
                const SizedBox(height: 4),
                Align(
                  alignment: Alignment.centerLeft,
                  child: OutlinedButton(
                    key: Key('sso-verify-email-${d.id}'),
                    onPressed: busy ? null : () => _verify('email'),
                    child: Text(l.ssoDomainsSendEmail),
                  ),
                ),
              ],
              if (_sentTo case final address?)
                Text(l.ssoDomainsEmailSent(address)),
            ],
            ChangeFailure(failure: failure, session: widget.session),
            Align(
              alignment: Alignment.centerRight,
              child: TextButton(
                key: Key('sso-domain-remove-${d.id}'),
                onPressed: busy ? null : _remove,
                child: Text(l.ssoDomainsRemove),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class SsoConnectionCard extends StatefulWidget {
  const SsoConnectionCard({
    super.key,
    required this.session,
    required this.controller,
    required this.connection,
    required this.onEdit,
  });

  final SessionController session;
  final SsoController controller;
  final SSOConnection connection;
  final VoidCallback onEdit;

  @override
  State<SsoConnectionCard> createState() => _SsoConnectionCardState();
}

class _SsoConnectionCardState extends State<SsoConnectionCard> with Changes {
  Future<void> _delete() async {
    final l = L.of(context);
    final c = widget.controller;
    final sure = await confirmSecurity(
      context,
      title: ssoConnectionLabel(widget.connection),
      body: l.ssoConnectionDeleteBody,
      action: l.ssoConnectionDelete,
    );
    if (!sure || !mounted) return;
    await run<void>(
      () => c.change(() => c.client.deleteSsoConnection(widget.connection.id)),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final x = widget.connection;
    final c = widget.controller;
    final health = x.health;
    final (level, name) = switch (health.status) {
      SSOHealthStatus.ok => (SeverityLevel.good, l.ssoConnectionsHealthOk),
      SSOHealthStatus.warning => (
        SeverityLevel.warning,
        l.ssoConnectionsHealthWarning,
      ),
      SSOHealthStatus.error => (
        SeverityLevel.critical,
        l.ssoConnectionsHealthError,
      ),
      _ => (SeverityLevel.unknown, l.ssoConnectionsHealthUnknown),
    };
    return Card(
      margin: const EdgeInsets.symmetric(vertical: 4),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              ssoConnectionLabel(x),
              style: Theme.of(context).textTheme.titleSmall,
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              children: [
                Tag(
                  label: x.protocol == SSOConnectionProtocol.oidc
                      ? l.ssoConnectionOidc
                      : l.ssoConnectionSaml,
                ),
                if (x.defaultValue)
                  Tag(
                    label: l.ssoConnectionsDefault,
                    level: SeverityLevel.info,
                  ),
                Tag(
                  label: x.enabled
                      ? l.ssoConnectionsEnabled
                      : l.ssoConnectionsDisabled,
                  level: x.enabled ? SeverityLevel.good : SeverityLevel.unknown,
                ),
                if (x.enforce)
                  Tag(
                    label: l.ssoConnectionsEnforced,
                    level: SeverityLevel.warning,
                  ),
                // What the background refresh found: an expired certificate
                // is an outage that has not happened yet.
                Tag(label: name, level: level),
              ],
            ),
            if (health.message.isNotEmpty) ...[
              const SizedBox(height: 4),
              Text(health.message),
            ],
            const SizedBox(height: 4),
            Text(
              '${l.ssoConnectionsLastChecked}: '
              '${health.checkedAt == null ? '–' : relativeTimeOf(l, health.checkedAt!)}',
              style: mutedText(context),
            ),
            if (x.saml?.pendingMetadata != null)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: NoteBox(
                  warning: true,
                  text: l.ssoConnectionPendingTitle,
                ),
              ),
            ChangeFailure(failure: failure, session: widget.session),
            Wrap(
              spacing: 4,
              children: [
                TextButton(
                  key: Key('sso-edit-${x.id}'),
                  onPressed: widget.onEdit,
                  child: Text(l.ssoConnectionsEdit),
                ),
                TextButton(
                  key: Key('sso-enabled-${x.id}'),
                  onPressed: busy
                      ? null
                      : () => run(
                          () => c.change(
                            () => c.client.updateSsoConnection(
                              x.id,
                              ssoConnectionInput(x, enabled: !x.enabled),
                            ),
                          ),
                        ),
                  child: Text(
                    x.enabled
                        ? l.ssoConnectionsDisable
                        : l.ssoConnectionsEnable,
                  ),
                ),
                TextButton(
                  key: Key('sso-refresh-${x.id}'),
                  onPressed: busy
                      ? null
                      : () => run(
                          () => c.change(
                            () => c.client.refreshSsoConnection(x.id),
                          ),
                        ),
                  child: Text(l.ssoConnectionsRefresh),
                ),
                TextButton(
                  key: Key('sso-delete-${x.id}'),
                  onPressed: busy ? null : _delete,
                  child: Text(l.ssoConnectionDelete),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
