// Writing a routing rule: which incidents it is about and which channels they
// reach (web/src/components/alerts/RoutingRulesManager.tsx).
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../alert_rules.dart' show alertSeverities, alertRuleTypes;
import '../api/client.dart';
import '../api/schema.g.dart';
import '../durations.dart';
import '../mute_schedule.dart' show weekDays;
import '../secrets.dart' show deviceTimeZone;
import '../sections.dart';
import '../session.dart';
import '../step_up.dart';
import 'edit_page.dart';
import 'form_labels.dart';
import 'form_parts.dart';
import 'mute_form.dart' show muteOp, weekDayShort;
import 'pick_sheet.dart';
import 'routes_screen.dart' show routeRuleTypeLabel;
import 'rule_form_screen.dart' show serviceNames;
import 'severity.dart';

/// Opens the form for a new routing rule, or for [rule]. True when saved.
Future<bool> openRouteForm(
  BuildContext context, {
  required SessionController session,
  required Sections sections,
  AlertRoutingRule? rule,
}) async {
  final saved = await Navigator.of(context).push<bool>(
    MaterialPageRoute(
      builder: (_) => RouteFormScreen(
        session: session,
        client: sections.client,
        rule: rule,
        // A new one is tried last: it must not jump ahead of the others.
        position: rule?.position ?? sections.routes.items.length,
      ),
    ),
  );
  if (saved ?? false) await sections.routes.refresh();
  return saved ?? false;
}

class _Matcher {
  _Matcher([this.label = '', this.op = 'eq', this.value = '']);

  String label;
  String op;
  String value;
}

class RouteFormScreen extends StatefulWidget {
  const RouteFormScreen({
    super.key,
    required this.session,
    required this.client,
    required this.position,
    this.rule,
  });

  final SessionController session;
  final OpenlogClient client;
  final int position;
  final AlertRoutingRule? rule;

  @override
  State<RouteFormScreen> createState() => _RouteFormScreenState();
}

class _RouteFormScreenState extends State<RouteFormScreen>
    with Changes<RouteFormScreen> {
  late final _match = widget.rule?.match;
  late final _window = _match?.timeWindow;

  late String _name = widget.rule?.name ?? '';
  late bool _enabled = widget.rule?.enabled ?? true;
  late bool _default = widget.rule?.isDefault ?? false;
  late List<String> _channelIds = widget.rule?.channelIds ?? const [];
  late List<String> _severities = [
    for (final s in _match?.severities ?? const <AlertSeverity>[]) s.wire,
  ];
  late List<String> _types = [
    for (final t in _match?.ruleTypes ?? const <AlertRouteRuleType>[]) t.wire,
  ];
  late String _services = (_match?.services ?? const []).join(', ');
  late final _labels = [
    for (final m in _match?.labels ?? const <AlertRouteMatcher>[])
      _Matcher(m.label, m.op.wire, m.value),
  ];
  late bool _timed = _window != null;
  late String _zone = _window?.timezone ?? 'UTC';
  late List<String> _days = [
    for (final d in _window?.days ?? const []) d.wire as String,
  ];
  late String _start = _window?.startTime ?? '09:00';
  late String _end = _window?.endTime ?? '18:00';

  List<AlertChannel>? _channels;
  bool _dirty = false;
  bool _submitted = false;

  @override
  void initState() {
    super.initState();
    if (_window == null) {
      _days = weekDays.sublist(0, 5);
      deviceTimeZone().then((zone) {
        if (mounted && !_dirty) setState(() => _zone = zone);
      });
    }
    _load();
  }

  Future<void> _load() async {
    final (page, failed) = await attempt(widget.client.alertChannels);
    if (!mounted) return;
    setState(() {
      _channels = page?.channels;
      failure = failed ?? failure;
    });
  }

  void _set(VoidCallback change) => setState(() {
    change();
    _dirty = true;
  });

  Map<String, Object?> _input() => {
    'name': _name.trim(),
    'enabled': _enabled,
    'is_default': _default,
    'position': widget.position,
    'channel_ids': _channelIds,
    // The default route matches every incident, so it has no conditions.
    'match': _default
        ? const <String, Object?>{}
        : {
            'severities': _severities,
            'rule_types': _types,
            'services': commaList(_services),
            'labels': [
              for (final m in _labels)
                if (m.label.trim().isNotEmpty)
                  {'label': m.label.trim(), 'op': m.op, 'value': m.value},
            ],
            'time_window': _timed
                ? {
                    'timezone': _zone.trim(),
                    'days': _days,
                    'start_time': _start,
                    'end_time': _end,
                  }
                : null,
          },
  };

  Future<void> _save() async {
    setState(() => _submitted = true);
    if (_name.trim().isEmpty) {
      showFirstError(context);
      return;
    }
    final id = widget.rule?.id;
    final done = await run(
      () => id == null
          ? widget.client.createAlertRoutingRule(_input())
          : widget.client.updateAlertRoutingRule(id, _input()),
    );
    if (done != null && mounted) Navigator.of(context).pop(true);
  }

  Future<void> _pickTime(String current, ValueChanged<String> set) async {
    final parts = current.split(':');
    final time = await showTimePicker(
      context: context,
      initialTime: TimeOfDay(
        hour: int.tryParse(parts.first) ?? 0,
        minute: int.tryParse(parts.last) ?? 0,
      ),
    );
    if (time == null || !mounted) return;
    String two(int n) => '$n'.padLeft(2, '0');
    _set(() => set('${two(time.hour)}:${two(time.minute)}'));
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final channels = _channels;
    return EditPage(
      title: widget.rule?.name ?? l.routeFormNew,
      dirty: _dirty,
      busy: busy,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      action: widget.rule == null ? l.routeFormCreate : l.routeFormSave,
      onSave: _save,
      children: [
        ValueField(
          key: const Key('route-name'),
          value: _name,
          label: l.routeFormName,
          plain: false,
          maxLength: 200,
          error: _submitted && _name.trim().isEmpty
              ? l.ruleCheckRequired
              : null,
          onChanged: (v) => _set(() => _name = v),
        ),
        SwitchField(
          key: const Key('route-enabled'),
          label: l.routeFormEnabled,
          value: _enabled,
          onChanged: (v) => _set(() => _enabled = v),
        ),
        SwitchField(
          key: const Key('route-default'),
          label: l.routeFormIsDefault,
          value: _default,
          onChanged: (v) => _set(() => _default = v),
        ),
        if (channels == null)
          const LinearProgressIndicator()
        else
          ChipsField<String>(
            id: 'route-channel',
            label: l.routeFormChannels,
            helper: channels.isEmpty ? l.routeFormChannelsHint : null,
            options: [
              for (final c in channels)
                (c.id, '${c.name} · ${channelTypeName(l, c.type.wire)}'),
            ],
            selected: _channelIds,
            onChanged: (v) => _set(() => _channelIds = v),
          ),
        if (!_default)
          FormSection(title: l.routeFormConditions, children: _conditions(l)),
      ],
    );
  }

  List<Widget> _conditions(L l) => [
    ChipsField<String>(
      id: 'route-severity',
      label: l.routeFormSeverities,
      options: [for (final s in alertSeverities) (s, severityName(l, s))],
      selected: _severities,
      onChanged: (v) => _set(() => _severities = v),
    ),
    ChipsField<String>(
      id: 'route-type',
      label: l.routeFormRuleTypes,
      options: [
        for (final t in const [
          ...alertRuleTypes,
          'security_finding',
          'security_digest',
          'system',
        ])
          (t, routeRuleTypeLabel(l, AlertRouteRuleType.fromJson(t, 'type'))),
      ],
      selected: _types,
      onChanged: (v) => _set(() => _types = v),
    ),
    ValueField(
      key: const Key('route-services'),
      value: _services,
      label: l.routeFormServices,
      helper: l.routeFormServicesHint,
      hint: 'checkout, cart',
      onChanged: (v) => _set(() => _services = v),
    ),
    Align(
      alignment: Alignment.centerLeft,
      child: TextButton.icon(
        key: const Key('route-pick-service'),
        onPressed: _addService,
        icon: const Icon(Icons.add, size: 18),
        label: Text(l.routeFormAddService),
      ),
    ),
    Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(l.routeFormLabels, style: Theme.of(context).textTheme.titleSmall),
        for (final (i, m) in _labels.indexed)
          Card(
            key: ObjectKey(m),
            margin: const EdgeInsets.only(top: 8),
            child: Padding(
              padding: const EdgeInsets.fromLTRB(12, 14, 4, 12),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: Column(
                      children: [
                        ValueField(
                          key: Key('route-label-$i'),
                          value: m.label,
                          label: l.routeFormLabelName('${i + 1}'),
                          hint: 'env',
                          onChanged: (v) => _set(() => m.label = v),
                        ),
                        const SizedBox(height: 10),
                        ChoiceField<String>(
                          label: l.routeFormLabelOp('${i + 1}'),
                          value: m.op,
                          options: [
                            for (final o in const ['eq', 'neq', 'contains'])
                              (o, muteOp(l, o)),
                          ],
                          onChanged: (v) => _set(() => m.op = v),
                        ),
                        const SizedBox(height: 10),
                        ValueField(
                          key: Key('route-label-value-$i'),
                          value: m.value,
                          label: l.routeFormLabelValue('${i + 1}'),
                          onChanged: (v) => _set(() => m.value = v),
                        ),
                      ],
                    ),
                  ),
                  IconButton(
                    tooltip: l.routeFormRemoveLabel('${i + 1}'),
                    onPressed: () => _set(() => _labels.remove(m)),
                    icon: const Icon(Icons.close),
                  ),
                ],
              ),
            ),
          ),
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton.icon(
            key: const Key('route-add-label'),
            onPressed: () => _set(() => _labels.add(_Matcher())),
            icon: const Icon(Icons.add, size: 18),
            label: Text(l.routeFormAddLabel),
          ),
        ),
      ],
    ),
    SwitchField(
      key: const Key('route-timed'),
      label: l.routeFormTimeWindowToggle,
      value: _timed,
      onChanged: (v) => _set(() => _timed = v),
    ),
    if (_timed) ...[
      ValueField(
        key: const Key('route-timezone'),
        value: _zone,
        label: l.routeFormTimezone,
        hint: 'Europe/Istanbul',
        onChanged: (v) => _set(() => _zone = v),
      ),
      Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (final (key, label, value, set) in [
            (
              'route-start',
              l.routeFormStartTime,
              _start,
              (String v) => _start = v,
            ),
            ('route-end', l.routeFormEndTime, _end, (String v) => _end = v),
          ])
            Expanded(
              child: ListTile(
                key: Key(key),
                contentPadding: EdgeInsets.zero,
                title: Text(label),
                subtitle: Text(value),
                onTap: () => _pickTime(value, set),
              ),
            ),
        ],
      ),
      Text(l.routeFormEndTimeHint, style: mutedText(context)),
      ChipsField<String>(
        id: 'route-day',
        label: l.routeFormDays,
        options: [for (final d in weekDays) (d, weekDayShort(l, d))],
        selected: _days,
        onChanged: (v) => _set(() => _days = v),
      ),
    ],
  ];

  Future<void> _addService() async {
    final (names, failed) = await attempt(() => serviceNames(widget.client));
    if (!mounted) return;
    if (names == null) {
      setState(() => failure = failed);
      return;
    }
    final name = await pickOne(
      context,
      title: L.of(context).routeFormServices,
      options: names,
    );
    if (name == null || !mounted) return;
    _set(() => _services = {...commaList(_services), name}.join(', '));
  }
}
