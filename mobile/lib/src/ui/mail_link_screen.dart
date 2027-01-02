// A link that openlog sent by e-mail: an invitation, the confirmation of an
// address, or of a domain for single sign-on.
//
// The phone opens such a link in its browser. An app cannot claim the address of
// a server it has never heard of, and a link of its own (openlog://) could be
// read by any other app that claims the same scheme, with the code in it. So
// the link is pasted here.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../session.dart';
import '../sso_sign_in.dart';
import 'form_parts.dart';
import 'sign_in_screen.dart' show defaultDeviceName;

Future<void> openMailLink(BuildContext context, SessionController session) {
  session.clearFailure();
  return Navigator.of(context).push(
    MaterialPageRoute<void>(builder: (_) => MailLinkScreen(session: session)),
  );
}

class MailLinkScreen extends StatefulWidget {
  const MailLinkScreen({super.key, required this.session});

  final SessionController session;

  @override
  State<MailLinkScreen> createState() => _MailLinkScreenState();
}

class _MailLinkScreenState extends State<MailLinkScreen> with Changes {
  final _link = TextEditingController();
  String? _error;

  /// What came of it: a confirmed address or domain.
  String? _done;
  (String, InvitationLookup)? _invitation;

  @override
  void dispose() {
    _link.dispose();
    super.dispose();
  }

  Future<void> _open() async {
    final l = L.of(context);
    final session = widget.session;
    final link = MailLink.parse(_link.text);
    setState(() {
      _done = null;
      _error = link == null ? l.mailLinkUnknown : null;
      failure = null;
    });
    if (link == null) return;
    final signedIn = session.stage == SessionStage.signedIn;
    final server = link.server;
    if (server == null && session.client == null) {
      setState(() => _error = l.mailLinkNeedsServer);
      return;
    }
    final elsewhere =
        server != null && normalizeBaseUrl(server) != session.baseUrl;
    if (elsewhere && signedIn) {
      // Signing somebody out of one server because of a link to another is
      // not what they asked for.
      setState(() => _error = l.mailLinkOtherServer(server));
      return;
    }
    if (elsewhere) {
      setState(() => busy = true);
      await session.useServer(server);
      if (!mounted) return;
      setState(() {
        busy = false;
        failure = session.failure;
      });
      if (session.failure != null) return;
    }
    final client = session.client!;
    switch (link.kind) {
      case MailLinkKind.invitation:
        final r = await run(() => client.lookupInvitation(link.token));
        if (r != null) setState(() => _invitation = (link.token, r.$1));
      case MailLinkKind.verifyEmail:
        final r = await run<void>(() => client.verifyEmail(link.token));
        if (r == null) break;
        setState(() => _done = l.verifyEmailSuccess);
        if (signedIn) await session.reloadMe();
      case MailLinkKind.verifyDomain:
        final r = await run(() async {
          try {
            return await client.verifySsoDomainLink(link.token);
          } on ApiException catch (e) {
            // This one says 400 to a code that is not good any more.
            throw e.status == 400
                ? ApiException(404, code: 'not_found', message: e.message)
                : e;
          }
        });
        if (r != null) {
          setState(() => _done = l.ssoVerifyDomainSuccess(r.$1));
        }
    }
    if (!mounted || failure?.kind != 'detailGone') return;
    setState(() {
      failure = null;
      _error = switch (link.kind) {
        MailLinkKind.invitation => l.inviteInvalid,
        MailLinkKind.verifyEmail => l.verifyEmailInvalid,
        MailLinkKind.verifyDomain => l.ssoVerifyDomainInvalid,
      };
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final invitation = _invitation;
    if (invitation != null) {
      return InvitationScreen(
        session: widget.session,
        token: invitation.$1,
        invitation: invitation.$2,
      );
    }
    return FormPage(
      title: l.mailLinkTitle,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      children: [
        Text(l.mailLinkHint),
        LabelledField(
          key: const Key('mail-link-text'),
          controller: _link,
          label: l.mailLinkLabel,
          error: _error,
          plain: true,
          lines: 2,
          keyboard: TextInputType.url,
          onChanged: (_) => setState(() => _error = null),
        ),
        if (_done case final done?)
          NoteBox(key: const Key('mail-link-done'), text: done),
        FormButtons(
          actionKey: const Key('mail-link-open'),
          action: l.mailLinkContinue,
          busy: busy,
          onAction: _link.text.trim().isEmpty ? null : _open,
          onCancel: () => Navigator.of(context).pop(),
        ),
      ],
    );
  }
}

class InvitationScreen extends StatefulWidget {
  const InvitationScreen({
    super.key,
    required this.session,
    required this.token,
    required this.invitation,
  });

  final SessionController session;
  final String token;
  final InvitationLookup invitation;

  @override
  State<InvitationScreen> createState() => _InvitationScreenState();
}

class _InvitationScreenState extends State<InvitationScreen> {
  final _name = TextEditingController();
  final _password = TextEditingController();
  final _repeat = TextEditingController();
  final _code = TextEditingController();
  final _device = TextEditingController(text: defaultDeviceName());
  bool _busy = false;
  bool _asksCode = false;
  bool _mismatch = false;
  SessionFailure? _failure;

  @override
  void dispose() {
    for (final c in [_name, _password, _repeat, _code, _device]) {
      c.dispose();
    }
    super.dispose();
  }

  int get _min => widget.session.authConfig?.passwordMinLength ?? 8;

  bool get _ready {
    final i = widget.invitation;
    return _device.text.trim().isNotEmpty &&
        (i.userExists
            ? _password.text.isNotEmpty
            : _password.text.length >= _min && _repeat.text.isNotEmpty) &&
        (!_asksCode || _code.text.trim().isNotEmpty);
  }

  Future<void> _join() async {
    if (!widget.invitation.userExists && _password.text != _repeat.text) {
      setState(() => _mismatch = true);
      return;
    }
    setState(() {
      _busy = true;
      _failure = null;
    });
    final failed = await widget.session.acceptInvitation(
      token: widget.token,
      invitation: widget.invitation,
      password: _password.text,
      name: _name.text.trim(),
      code: _asksCode ? _code.text.trim() : '',
      deviceName: _device.text.trim(),
    );
    if (!mounted) return;
    if (failed == null) {
      // The app under this page is that of the organization now.
      Navigator.of(context).popUntil((r) => r.isFirst);
      return;
    }
    setState(() {
      _busy = false;
      if (failed.kind == 'inviteCode') _asksCode = true;
      _failure = failed;
      _code.clear();
    });
  }

  Future<void> _sso() async {
    setState(() => _busy = true);
    await widget.session.signInWithSso(
      email: widget.invitation.email,
      deviceName: _device.text.trim(),
    );
    if (!mounted) return;
    if (widget.session.failure == null &&
        widget.session.stage == SessionStage.signedIn) {
      Navigator.of(context).popUntil((r) => r.isFirst);
      return;
    }
    setState(() {
      _busy = false;
      _failure = widget.session.failure;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final i = widget.invitation;
    final role = switch (i.role) {
      Role.owner => l.roleOwner,
      Role.admin => l.roleAdmin,
      Role.member => l.roleMember,
      _ => l.roleViewer,
    };
    final sso = i.sso;
    final device = LabelledField(
      key: const Key('invite-device'),
      controller: _device,
      label: l.deviceNameLabel,
      helper: l.deviceNameHelp,
      plain: true,
      maxLength: 100,
      onChanged: (_) => setState(() {}),
    );
    return FormPage(
      title: l.inviteTitle(i.organizationName),
      failure: _failure,
      baseUrl: widget.session.baseUrl ?? '',
      children: [
        Text(l.inviteDescription(i.email, role)),
        Text(widget.session.baseUrl ?? '', style: mutedText(context)),
        if (sso != null) ...[
          NoteBox(text: l.ssoLoginInviteClaimed(sso.organizationName, i.email)),
          Text(
            sso.sameOrganization
                ? l.ssoLoginInviteSameOrg
                : l.ssoLoginInviteOtherOrg,
          ),
          if (sso.sameOrganization) ...[
            device,
            FormButtons(
              actionKey: const Key('invite-sso'),
              action: l.ssoLoginButton,
              busy: _busy,
              onAction: _device.text.trim().isEmpty ? null : _sso,
              onCancel: () => Navigator.of(context).pop(),
            ),
          ],
        ] else ...[
          Text(i.userExists ? l.inviteExistingUser : l.inviteNewUser),
          if (!i.userExists)
            LabelledField(
              key: const Key('invite-name'),
              controller: _name,
              label: l.inviteNameLabel,
              maxLength: 200,
              autofillHint: AutofillHints.name,
            ),
          SecretField(
            key: const Key('invite-password'),
            controller: _password,
            label: l.invitePasswordLabel,
            helper: i.userExists ? null : l.passwordHintMin(_min),
            autofillHint: i.userExists
                ? AutofillHints.password
                : AutofillHints.newPassword,
            onChanged: (_) => setState(() => _mismatch = false),
          ),
          if (!i.userExists)
            SecretField(
              key: const Key('invite-repeat'),
              controller: _repeat,
              label: l.inviteConfirmLabel,
              onChanged: (_) => setState(() => _mismatch = false),
            ),
          if (_mismatch)
            Text(
              l.inviteMismatch,
              style: TextStyle(color: Theme.of(context).colorScheme.error),
            ),
          if (_asksCode)
            LabelledField(
              key: const Key('invite-code'),
              controller: _code,
              label: l.blockingCode,
              helper: l.stepUpCodeHint,
              plain: true,
              autofillHint: AutofillHints.oneTimeCode,
              onChanged: (_) => setState(() {}),
            ),
          device,
          FormButtons(
            actionKey: const Key('invite-join'),
            action: l.inviteSubmit,
            busy: _busy,
            onAction: _ready ? _join : null,
            onCancel: () => Navigator.of(context).pop(),
          ),
        ],
      ],
    );
  }
}
