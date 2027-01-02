// What an operator sees while they look at another organization: whose data it
// is, that every page is recorded there, and the way out.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../session.dart';
import 'nav_drawer.dart';
import 'security_labels.dart' show securityMoment;

/// The web's path of a section, which is what the audit log of the organization
/// names, whichever console was used.
String supportPath(NavId page) => switch (page) {
  NavId.addData => '/add-data',
  _ => '/${page.name}',
};

class SupportBanner extends StatefulWidget {
  const SupportBanner({super.key, required this.session, required this.page});

  final SessionController session;
  final NavId page;

  @override
  State<SupportBanner> createState() => _SupportBannerState();
}

class _SupportBannerState extends State<SupportBanner> {
  bool _leaving = false;

  @override
  void initState() {
    super.initState();
    _record();
  }

  @override
  void didUpdateWidget(SupportBanner old) {
    super.didUpdateWidget(old);
    if (old.page != widget.page) _record();
  }

  Future<void> _record() async {
    final view = widget.session.support;
    if (view == null) return;
    try {
      await widget.session.client?.recordSupportView(
        view.id,
        supportPath(widget.page),
      );
    } on ApiException {
      // The server records the requests of the page anyway.
    } on ApiUnreachable {
      // Then the page has nothing to show either.
    }
  }

  @override
  Widget build(BuildContext context) {
    final view = widget.session.support;
    if (view == null) return const SizedBox.shrink();
    final l = L.of(context);
    final scheme = Theme.of(context).colorScheme;
    return Material(
      key: const Key('support-banner'),
      color: scheme.errorContainer,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 8, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              l.saasSupportBanner(view.orgName, securityMoment(view.expiresAt)),
              style: TextStyle(color: scheme.onErrorContainer),
            ),
            Align(
              alignment: Alignment.centerRight,
              child: TextButton(
                key: const Key('support-exit'),
                onPressed: _leaving
                    ? null
                    : () {
                        setState(() => _leaving = true);
                        widget.session.leaveSupport();
                      },
                child: Text(
                  l.saasSupportExit,
                  style: TextStyle(color: scheme.onErrorContainer),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
