// How to switch the system log of a host on. Without it nobody sees logins,
// sudo or accounts there (docs/contracts/security-operations.md §2).
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../l10n/app_localizations.dart';
import '../security_operations.dart';
import 'form_parts.dart';
import 'theme.dart';

class SystemLogHint extends StatelessWidget {
  const SystemLogHint({super.key});

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(l.systemLogHow),
        const SizedBox(height: 6),
        Container(
          padding: const EdgeInsets.fromLTRB(12, 4, 4, 4),
          decoration: BoxDecoration(
            color: theme.colorScheme.surfaceContainerHighest,
            borderRadius: BorderRadius.circular(8),
          ),
          child: Row(
            children: [
              Expanded(
                child: SelectableText(
                  systemLogCommand,
                  style: mono(theme.textTheme.bodySmall),
                ),
              ),
              IconButton(
                key: const Key('system-log-copy'),
                tooltip: l.logDetailCopy,
                icon: const Icon(Icons.copy_outlined, size: 18),
                onPressed: () async {
                  final messenger = ScaffoldMessenger.of(context);
                  await Clipboard.setData(
                    const ClipboardData(text: systemLogCommand),
                  );
                  messenger.showSnackBar(
                    SnackBar(content: Text(l.addDataCopied)),
                  );
                },
              ),
            ],
          ),
        ),
        const SizedBox(height: 6),
        Text(l.systemLogAfter, style: mutedText(context)),
      ],
    );
  }
}
