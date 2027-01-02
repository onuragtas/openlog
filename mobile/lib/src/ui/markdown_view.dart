// The text of a dashboard, as it was meant.
import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

import '../markdown.dart';
import 'theme.dart';

class MarkdownView extends StatefulWidget {
  const MarkdownView({super.key, required this.text});

  final String text;

  @override
  State<MarkdownView> createState() => _MarkdownViewState();
}

class _MarkdownViewState extends State<MarkdownView> {
  late var _blocks = parseMarkdown(widget.text);
  final _links = <TapGestureRecognizer>[];

  @override
  void didUpdateWidget(MarkdownView old) {
    super.didUpdateWidget(old);
    if (old.text != widget.text) _blocks = parseMarkdown(widget.text);
  }

  void _dropLinks() {
    for (final r in _links) {
      r.dispose();
    }
    _links.clear();
  }

  @override
  void dispose() {
    _dropLinks();
    super.dispose();
  }

  InlineSpan _span(Inline node, TextStyle style, [Uri? href]) {
    TapGestureRecognizer? tap;
    if (href != null) {
      tap = TapGestureRecognizer()
        ..onTap = () => launchUrl(href, mode: LaunchMode.externalApplication);
      _links.add(tap);
    }
    return switch (node) {
      TextInline(:final text, :final code) => TextSpan(
        text: text,
        style: code
            ? mono(style.copyWith(backgroundColor: colorsOf(context).muted))
            : style,
        recognizer: tap,
      ),
      StyledInline(:final children, :final bold, href: final to) => TextSpan(
        children: [
          for (final c in children)
            _span(
              c,
              to != null
                  ? style.copyWith(
                      color: Theme.of(context).colorScheme.primary,
                      decoration: TextDecoration.underline,
                    )
                  : bold
                  ? style.copyWith(fontWeight: FontWeight.w700)
                  : style.copyWith(fontStyle: FontStyle.italic),
              to ?? href,
            ),
        ],
      ),
    };
  }

  Widget _line(List<Inline> nodes, TextStyle style) =>
      Text.rich(TextSpan(children: [for (final n in nodes) _span(n, style)]));

  @override
  Widget build(BuildContext context) {
    _dropLinks();
    final t = Theme.of(context).textTheme;
    final body = t.bodyMedium ?? const TextStyle();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, b) in _blocks.indexed)
          Padding(
            padding: EdgeInsets.only(top: i == 0 ? 0 : 8),
            child: switch (b.kind) {
              BlockKind.rule => const Divider(),
              BlockKind.code => Container(
                padding: const EdgeInsets.all(8),
                decoration: BoxDecoration(
                  color: colorsOf(context).muted,
                  borderRadius: BorderRadius.circular(Radii.md),
                ),
                child: SingleChildScrollView(
                  scrollDirection: Axis.horizontal,
                  child: Text(b.text, style: mono(t.bodySmall)),
                ),
              ),
              BlockKind.heading => Semantics(
                header: true,
                child: _line(
                  b.lines.first,
                  (b.level == 1
                          ? t.titleLarge
                          : b.level == 2
                          ? t.titleMedium
                          : t.titleSmall) ??
                      body,
                ),
              ),
              BlockKind.paragraph => _line(b.lines.first, body),
              BlockKind.bullets || BlockKind.numbers => Column(
                children: [
                  for (final (n, item) in b.lines.indexed)
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Padding(
                          padding: const EdgeInsets.only(left: 4, right: 8),
                          child: Text(
                            b.kind == BlockKind.bullets ? '•' : '${n + 1}.',
                            style: body,
                          ),
                        ),
                        Expanded(child: _line(item, body)),
                      ],
                    ),
                ],
              ),
            },
          ),
      ],
    );
  }
}
