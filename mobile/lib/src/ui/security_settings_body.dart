// The Settings tab: what is set up once for the security section, each on a
// page of its own. The order is that of the web's settings page.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../security_setup.dart';
import '../step_up.dart';
import 'address_settings_screen.dart';
import 'firewalls_screen.dart';
import 'form_parts.dart';
import 'finding_settings_screen.dart';
import 'security_import_screen.dart';
import 'review_settings_screen.dart';
import 'scanner_permission_screen.dart';
import 'scanner_setup_screen.dart';
import 'security_inbound_section.dart';
import 'security_section.dart';
import 'step_up_sheet.dart';
import 'telegram_links_screen.dart';

class SecuritySettingsBody extends SecurityTabBody {
  const SecuritySettingsBody({
    super.key,
    required super.session,
    required super.sections,
    required super.active,
  });

  @override
  State<SecuritySettingsBody> createState() => _SecuritySettingsBodyState();
}

class _SecuritySettingsBodyState
    extends SecurityTabState<SecuritySettingsBody> {
  /// Whoever operates an installation that is open to others.
  bool _operator = false;
  bool _asked = false;

  @override
  void loadIfNeeded() {
    if (_asked) return;
    _asked = true;
    _ask();
  }

  Future<void> _ask() async {
    final (me, _) = await attempt(widget.sections.client.operatorMe);
    if (mounted && me != null) {
      // Where the operator console is open to phones, both are on its pages.
      setState(
        () => _operator = !me.operator && (me.scannerPermission ?? false),
      );
    }
  }

  void _push(Widget Function() page) => Navigator.of(
    context,
  ).push(MaterialPageRoute<void>(builder: (_) => page()));

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final session = widget.session;
    final sections = widget.sections;
    final client = sections.client;
    Widget entry(
      String key,
      IconData icon,
      String title,
      String hint,
      Widget Function() page,
    ) => Card(
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: ListTile(
        key: Key('security-settings-$key'),
        leading: Icon(icon),
        title: Text(title),
        subtitle: Text(hint, maxLines: 3, overflow: TextOverflow.ellipsis),
        trailing: const Icon(Icons.chevron_right),
        onTap: () => _push(page),
      ),
    );
    return ListView(
      padding: const EdgeInsets.fromLTRB(16, 12, 16, 32),
      children: [
        Text(l.securitySettingsHint, style: mutedText(context)),
        const SizedBox(height: 8),
        StepUpNote(session: session),
        StepUpStatus(session: session),
        entry(
          'notify',
          Icons.notifications_active_outlined,
          l.findingSettingsTitle,
          l.findingSettingsIntro,
          () => FindingSettingsScreen(
            session: session,
            controller: FindingSettingsController(client),
          ),
        ),
        entry(
          'firewalls',
          Icons.block_outlined,
          l.firewallsTitle,
          l.firewallsDescription,
          () => FirewallsScreen(
            session: session,
            controller: FirewallsController(client),
          ),
        ),
        entry(
          'scanner',
          Icons.radar_outlined,
          l.scannerStatusTitle,
          l.scannerStatusDescription,
          () => ScannerSetupScreen(
            session: session,
            client: client,
            controller: sections.securityScanner,
          ),
        ),
        entry(
          'review',
          Icons.auto_awesome_outlined,
          l.reviewSettingsTitle,
          l.reviewSettingsDescription,
          () => ReviewSettingsScreen(
            session: session,
            client: client,
            controller: sections.securityReviewSettings,
          ),
        ),
        entry(
          'notes',
          Icons.sticky_note_2_outlined,
          l.reviewNotesTitle,
          l.reviewNotesDescription,
          () => ReviewNotesScreen(
            session: session,
            controller: ReviewNotesController(client),
          ),
        ),
        entry(
          'inbound',
          Icons.login_outlined,
          l.inboundTitle,
          l.inboundHint,
          () => InboundSettingsScreen(
            session: session,
            controller: sections.securityInbound,
          ),
        ),
        entry(
          'addresses',
          Icons.travel_explore_outlined,
          l.addressSettingsTitle,
          l.addressSettingsHint,
          () => AddressSettingsScreen(
            session: session,
            controller: AddressSettingsController(client),
          ),
        ),
        entry(
          'telegram',
          Icons.send_outlined,
          l.telegramTitle,
          l.telegramHint,
          () => TelegramLinksScreen(
            session: session,
            controller: TelegramLinksController(client),
          ),
        ),
        entry(
          'import',
          Icons.move_to_inbox_outlined,
          l.securityImportTitle,
          l.securityImportHint,
          () => SecurityImportScreen(session: session, client: client),
        ),
        if (_operator)
          entry(
            'scanner-permission',
            Icons.admin_panel_settings_outlined,
            l.scannerPermissionTitle,
            l.scannerPermissionHint,
            () => ScannerPermissionScreen(session: session, client: client),
          ),
      ],
    );
  }
}
