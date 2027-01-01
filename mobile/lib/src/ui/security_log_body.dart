// Log lines about logins, sudo and accounts, which are kept longer than other
// logs (docs/contracts/security-operations.md §12, D-185). The lines come from
// the hosts and are only ever shown as text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../security_operations.dart';
import 'form_parts.dart';
import 'list_scaffold.dart';
import 'security_labels.dart';
import 'security_section.dart';
import 'theme.dart';

const _ranges = [1, 7, 30, 90, 365];

class SecurityLogBody extends SecurityTabBody {
  const SecurityLogBody({
    super.key,
    required super.session,
    required super.sections,
    required super.active,
  });

  @override
  State<SecurityLogBody> createState() => _SecurityLogBodyState();
}

class _SecurityLogBodyState extends SecurityTabState<SecurityLogBody> {
  SecurityLogController get _c => widget.sections.securityLog;
  late final _search = TextEditingController(text: _c.query);

  @override
  void loadIfNeeded() {
    if (!_c.loaded && !_c.loadingFirst) _c.refresh();
    // Names the hosts to choose from.
    final learning = widget.sections.securityLearning;
    if (!learning.loaded && !learning.loadingFirst) learning.refresh();
  }

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  void _ask(void Function() change) {
    change();
    _c.refresh();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final learning = widget.sections.securityLearning;
    return ListenableBuilder(
      listenable: Listenable.merge([_c, learning]),
      builder: (context, _) {
        final hosts = hostNames(learning.value, ownId: _c.hostId);
        final keep = _c.keepDays;
        return ListScreen<SecurityLogLinesItem>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: _c.notOffered ? l.serverNotOffered : l.securityLogEmpty,
          search: _c.notOffered
              ? null
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(
                      [
                        l.securityLogIntro,
                        if (keep != null) l.securityLogKeep(keep),
                      ].join(' '),
                      style: mutedText(context),
                    ),
                    const SizedBox(height: 10),
                    LabelledField(
                      key: const Key('security-log-q'),
                      controller: _search,
                      label: l.securityLogSearch,
                      hint: l.securityLogSearchPlaceholder,
                      plain: true,
                      maxLength: 200,
                      onSubmitted: (v) => _ask(() => _c.query = v.trim()),
                    ),
                    const SizedBox(height: 10),
                    ChoiceField<String>(
                      key: const Key('security-log-host'),
                      label: l.containersHost,
                      value: _c.hostId,
                      options: [
                        ('', l.expectedAllHosts),
                        for (final h in hosts.entries) (h.key, h.value),
                      ],
                      onChanged: (v) => _ask(() => _c.hostId = v),
                    ),
                    Wrap(
                      spacing: 8,
                      children: [
                        for (final d in _ranges)
                          ChoiceChip(
                            key: Key('security-log-days-$d'),
                            label: Text(l.securityLogLastDays(d)),
                            selected: _c.days == d,
                            onSelected: (_) => _ask(() => _c.days = d),
                          ),
                      ],
                    ),
                  ],
                ),
          itemBuilder: (context, i) {
            final e = _c.items[i];
            return Padding(
              padding: const EdgeInsets.symmetric(vertical: 6),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Text(
                    [
                      securityMoment(e.at),
                      e.hostName.isEmpty ? e.hostId : e.hostName,
                      if (e.program.isNotEmpty) e.program,
                    ].join(' · '),
                    style: mutedText(context),
                  ),
                  SelectableText(
                    e.text,
                    style: mono(Theme.of(context).textTheme.bodySmall),
                  ),
                ],
              ),
            );
          },
        );
      },
    );
  }
}
